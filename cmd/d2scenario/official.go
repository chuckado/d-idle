package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/scenario"
)

// Certification rows (card officialrows, internal/scenario/official.go). The runner side: the guards, the stop on the boss
// kill, the record in the result.
const (
	// envOverride is set by `run -exploratory-override` for its exec-one children; the flag is the only documented way in.
	envOverride = "D2SCEN_EXPLORATORY_OVERRIDE"
	// envLoadLimit overrides the default load limit (0.75 per CPU) an official batch refuses to start above.
	envLoadLimit = "D2SCEN_LOAD_LIMIT"
	// preflightPrefix marks a prep BLOCKED reason that is a refusal before the run (the seed is not spent).
	preflightPrefix = "preflight: "
)

// gitRepoState asks git about the tree of dir. Failures leave the field empty or false: a guard never passes on a guess.
func gitRepoState(dir string) scenario.RepoState {
	git := func(a ...string) (string, error) {
		c := exec.Command("git", append([]string{"-C", dir}, a...)...)
		var o bytes.Buffer
		c.Stdout = &o
		err := c.Run()
		return strings.TrimSpace(o.String()), err
	}
	var st scenario.RepoState
	root, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return st
	}
	st.Root = root
	st.Head, _ = git("rev-parse", "HEAD")
	if out, err := git("status", "--porcelain"); err != nil {
		st.Dirty = []string{"git status failed"}
	} else if out != "" {
		st.Dirty = strings.Split(out, "\n")
	}
	if _, err := git("rev-parse", "--verify", "-q", "origin/main"); err != nil {
		st.Note = "origin/main not found, run git fetch"
	} else if _, err := git("merge-base", "--is-ancestor", "HEAD", "origin/main"); err == nil {
		st.OnMain = true
	}
	return st
}

// officialRuns are the runs of the selection whose scenario is an official row.
func officialRuns(runs []scenario.Run) []scenario.Run {
	var out []scenario.Run
	for _, r := range runs {
		if scenario.IsOfficial(r.ID) {
			out = append(out, r)
		}
	}
	return out
}

// officialGate applies the guards of internal/scenario/officialguard.go to every official run and returns the label of each
// (by run key). A refusal is an error naming every guard that failed.
func officialGate(dir string, runs []scenario.Run, override bool) (map[string]officialLabel, error) {
	st := gitRepoState(dir)
	problems := scenario.OfficialGuard(dir, st)
	held := scenario.ReadHeldOut(st.Root)
	out := map[string]officialLabel{}
	for _, r := range officialRuns(runs) {
		reg := scenario.SeedRegisterOf(held, r.Seed)
		label, why, err := scenario.OfficialLabel(problems, override, reg)
		if err != nil {
			return nil, fmt.Errorf("%s/%s/%d: %w", r.ID, r.Class, r.Seed, err)
		}
		out[r.Key()] = officialLabel{Label: label, Why: why, Register: reg, State: st}
	}
	return out, nil
}

type officialLabel struct {
	Label, Why, Register string
	State                scenario.RepoState
}

// loadLimit is the load an official batch refuses to start above.
func loadLimit() float64 {
	if v, err := strconv.ParseFloat(os.Getenv(envLoadLimit), 64); err == nil && v > 0 {
		return v
	}
	return 0.75 * float64(runtime.NumCPU())
}

func load1() float64 {
	b, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return 0
	}
	f := strings.Fields(string(b))
	if len(f) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(f[0], 64)
	return v
}

// rowSHA256 is the hash of the row as the runner loaded it (the JSON of the struct, stable across formatting).
func rowSHA256(s scenario.Scenario) string {
	b, _ := json.Marshal(s)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// finishOfficial fills the record of a result of an official row (or a row with stop_on) once its verdict is final: the
// label and hashes, the seed register, the host and the clock. start is the load at the run start.
func finishOfficial(res *scenario.Result, s scenario.Scenario, ol officialLabel, loadStart float64) {
	rec := res.Official
	if rec == nil {
		rec = &scenario.OfficialRecord{}
	}
	rec.Label, rec.Why, rec.SeedRegister = ol.Label, ol.Why, ol.Register
	if rec.Label == "" && scenario.IsOfficial(s.ID) {
		rec.Label = scenario.LabelExploratory
	}
	rec.Verdict = res.Status
	rec.SeedSpent = res.Status == scenario.Green || res.Status == scenario.Red
	rec.CodeCommit, rec.CodeOnMain = ol.State.Head, ol.State.OnMain
	if !scenario.IsOfficial(s.ID) {
		// A stop_on row that is not official.* never ran the official gate: ol is zero, so the blank label is right (the
		// official axis is empty, see scenario.OfficialAxis) but code_on_main false would read as an off-main build. Take it
		// from the run label's own basis, and say where the real label lives. The json shape is unchanged.
		if b := res.Basis; b != nil {
			rec.CodeOnMain = b.OnMain
		}
		if rec.Why == "" {
			rec.Why = "not an official row: the run label is the ledger run_label (label_basis has its facts)"
		}
	}
	rec.RowSHA256 = rowSHA256(s)
	rec.EngineCommit = os.Getenv("D2D_ENGINE_COMMIT")
	rec.GameData = os.Getenv("D2D_DATA_VERSION")
	if p := res.Prov; p != nil {
		rec.BotSHA256, rec.BotCommit, rec.D2DSHA256 = p.BotSHA256, p.BotCommit, p.D2DSHA256
		rec.Speedup, rec.Parallel = p.Pace, p.Parallel
	}
	rec.LoadStart, rec.LoadEnd = loadStart, load1()
	if t := scenario.GearTierOf(res.Tags); t != "" {
		rec.Kit = t
		if gt, _, err := scenario.ResolveGearTier(t, res.Class); err == nil {
			b, _ := json.Marshal(gt)
			h := sha256.Sum256(b)
			rec.Kit = t + "@" + hex.EncodeToString(h[:6])
		}
	}
	res.Official = rec
	if rec.Label == scenario.LabelOfficial { // a certification whose build is unnamed cannot be compared with the next one
		if m := officialMissing(rec); len(m) > 0 {
			rec.Label, rec.Why = scenario.LabelExploratory, "the record lacks "+strings.Join(m, ", ")
		}
	}
}

// officialMissing lists record fields an OFFICIAL label cannot do without: a certification whose build is unnamed cannot be
// compared with the next one (finding 13). The caller relabels such a result EXPLORATORY.
func officialMissing(rec *scenario.OfficialRecord) []string {
	var m []string
	for k, v := range map[string]string{"code_commit": rec.CodeCommit, "bot_sha256": rec.BotSHA256, "d2d_sha256": rec.D2DSHA256,
		"engine_commit (D2D_ENGINE_COMMIT)": rec.EngineCommit, "game_data (D2D_DATA_VERSION)": rec.GameData} {
		if v == "" {
			m = append(m, k)
		}
	}
	sort.Strings(m)
	return m
}

// killStop decides when a run with budget.stop_on boss_killed ends: the first line of the kill, then StopGrace virtual
// seconds on the bot's own virtual clock (the vtMs of its journal lines), or three times the grace in wall seconds when no
// line carries one (the lab's offchain stopwatch, 90 s, as Go).
type killStop struct {
	boss     string
	graceMs  int64
	wallWait time.Duration
	lastVt   int64
	killVt   int64
	killWall time.Time
	killed   bool
	fired    bool
}

var vtMsRe = regexp.MustCompile(`"vtMs":(\d+)`)

func newKillStop(boss string, graceS int) *killStop {
	return &killStop{boss: strings.ToLower(boss), graceMs: int64(graceS) * 1000, wallWait: time.Duration(graceS) * 3 * time.Second}
}

// Feed reads one log line; now is the wall time of the read. It reports true once, when the run should stop.
func (k *killStop) Feed(line []byte, now time.Time) bool {
	if m := vtMsRe.FindSubmatch(line); m != nil {
		v, _ := strconv.ParseInt(string(m[1]), 10, 64)
		if v > k.lastVt {
			k.lastVt = v
		}
	}
	if !k.killed {
		if scenario.IsBossDeathLine(line, k.boss) {
			k.killed, k.killVt, k.killWall = true, k.lastVt, now
		}
		return false
	}
	return k.due(now)
}

// due is true once, when the grace has passed in virtual time or in wall time.
func (k *killStop) due(now time.Time) bool {
	if !k.killed || k.fired {
		return false
	}
	if k.killVt > 0 && k.lastVt >= k.killVt+k.graceMs || now.Sub(k.killWall) >= k.wallWait {
		k.fired = true
		return true
	}
	return false
}

// stopper decides from the bot log when a run with budget.stop_on ends (killStop for boss_killed, clvlStop for level_at_least).
type stopper interface {
	Feed(line []byte, now time.Time) bool
	due(now time.Time) bool
	didFire() bool
}

func (k *killStop) didFire() bool { return k.fired }

// killWatch tails the bot log into a stopper and stops the bot when it fires.
type killWatch struct {
	trace string
	ks    stopper
	stop  func()
	mu    sync.Mutex
	off   int64
	part  []byte
	quit  chan struct{}
	done  chan struct{}
}

func newKillWatch(trace string, ks stopper, stop func()) *killWatch {
	return &killWatch{trace: trace, ks: ks, stop: stop, quit: make(chan struct{}), done: make(chan struct{})}
}

func (w *killWatch) Start() {
	go func() {
		defer close(w.done)
		t := time.NewTicker(300 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-w.quit:
				return
			case <-t.C:
				w.Poll()
			}
		}
	}()
}

func (w *killWatch) Finish() { close(w.quit); <-w.done; w.Poll() }

// Fired reports whether the run ended itself on the kill.
func (w *killWatch) Fired() bool { w.mu.Lock(); defer w.mu.Unlock(); return w.ks.didFire() }

// Poll reads the lines the log gained and feeds them; with no new line it still lets the wall fallback fire.
func (w *killWatch) Poll() {
	w.mu.Lock()
	defer w.mu.Unlock()
	fire := false
	if f, err := os.Open(w.trace); err == nil {
		_, _ = f.Seek(w.off, io.SeekStart)
		b, _ := io.ReadAll(f)
		f.Close()
		w.off += int64(len(b))
		b = append(w.part, b...)
		w.part = nil
		for len(b) > 0 {
			i := bytes.IndexByte(b, '\n')
			if i < 0 {
				w.part = append([]byte(nil), b...)
				break
			}
			fire = w.ks.Feed(b[:i], time.Now()) || fire
			b = b[i+1:]
		}
	}
	if fire || w.ks.due(time.Now()) {
		w.stop()
	}
}

// cmdWitness lists the rows without a witness (report-only: it always exits 0).
func cmdWitness(args []string, w io.Writer) error {
	fs := newFlags("witness")
	dir := fs.String("dir", defaultDir, "scenario directory")
	list := fs.Bool("list", false, "print every row id, not only the count")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	scs, err := loadAll(*dir)
	if err != nil {
		return err
	}
	with, without := scenario.WitnessReport(scs)
	fmt.Fprintf(w, "rows with a witness (seen RED on a known-bad commit or arm): %d\nrows without one: %d (report-only, no CI failure yet)\n", len(with), len(without))
	if *list {
		for _, id := range without {
			fmt.Fprintln(w, "  no witness: "+id)
		}
	}
	return nil
}

// entryGame is the part of the d2d control client the entry state uses (a test double stands in for it).
type entryGame interface {
	Do(ctx context.Context, line string) (*d2dctl.Reply, error)
	State(ctx context.Context) (d2dctl.State, *d2dctl.Reply, error)
}

// applyEntryState is the entry-state rule of a certification (finding 2): the staged clone must be at or near the tier's
// entry level (else BLOCKED, nothing written), and its purse is written down to the tier's gold_max (`debug stat 14`, a
// ledgered SETUP write that is part of the tier, so the label stays SETUP-EQUIPPED) and read back. It returns the record
// and "" or the refusal.
func applyEntryState(ctx context.Context, g entryGame, plan *scenario.GearPlan, sv d2dctl.State, ledger string) (*scenario.EntryRecord, string) {
	m := sv.M["merc"]
	merc := m != "" && m != "-"
	if why := plan.EntryCheck(sv.Level, merc); len(why) > 0 {
		return nil, "entry state: " + strings.Join(why, "; ")
	}
	e := plan.Entry
	rec := &scenario.EntryRecord{Clvl: sv.Level, GoldBefore: sv.Gold, GoldAfter: sv.Gold, Merc: merc, Tier: plan.Label}
	if want := e.GoldTarget(sv.Gold); want < sv.Gold {
		line := fmt.Sprintf("debug stat 14 %d", want)
		l := ledgerLine{Time: time.Now().Format(time.RFC3339), Verb: line,
			Reason: fmt.Sprintf("entry state of %s: purse down from %d to gold_max %d (inside SETUP-EQUIPPED, review 2026-12-04 finding 2)", plan.Label, sv.Gold, want)}
		rep, err := g.Do(ctx, line)
		if rep != nil {
			l.Reply = strings.Join(append([]string{rep.Rest}, rep.Lines...), " | ")
		}
		if lf, ferr := os.OpenFile(ledger, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); ferr == nil {
			_ = json.NewEncoder(lf).Encode(l)
			lf.Close()
		}
		if err != nil {
			return nil, fmt.Sprintf("entry state: the purse write failed: %v", err)
		}
		after, _, err := g.State(ctx)
		if err != nil || after.Gold > e.GoldMax {
			return nil, fmt.Sprintf("entry state: the purse is still above gold_max %d after the write (read %d, err %v)", e.GoldMax, after.Gold, err)
		}
		rec.GoldAfter = after.Gold
	}
	return rec, ""
}

// preflightTargets is the target-reachable preflight (finding 4): before the run start every boss_killed and quest_bits
// target of the row is checked against the staged hero's quest words, and an official row needs the corpus set's recipe.
// It returns a BLOCKED reason (with the preflight prefix) or "".
func preflightTargets(ctx context.Context, c *d2dctl.Client, s scenario.Scenario, fromSave string) string {
	var hs *scenario.HeroSet
	if scenario.IsOfficial(s.ID) && fromSave != "" { // the from-town form has no clone and so no recipe
		corpus, err := scenario.CorpusFromEnv()
		if err != nil {
			return preflightPrefix + err.Error()
		}
		set, err := scenario.LoadHeroSet(corpus, fromSave)
		if err != nil {
			return preflightPrefix + err.Error()
		}
		hs = &set
	}
	return preflightReason(s, hs, readQuestWords(ctx, c))
}

// preflightReason is the pure part: the recipe of the set (official rows) and the quest words against the targets.
func preflightReason(s scenario.Scenario, hs *scenario.HeroSet, quests map[int]uint16) string {
	if hs != nil {
		if miss := hs.CheckOfficialRecipe(); len(miss) > 0 {
			return preflightPrefix + fmt.Sprintf("hero save set %q has no recorded %s (an official clone records its recipe, docs/process/test-heroes.md)", hs.Key, strings.Join(miss, ", "))
		}
	}
	if quests == nil {
		return preflightPrefix + "the quest words of the staged hero could not be read"
	}
	done, unknown := scenario.TargetsDone(s.Assert, quests)
	if len(done) > 0 {
		return preflightPrefix + scenario.TargetDoneReason(done)
	}
	if len(unknown) > 0 && scenario.IsOfficial(s.ID) {
		return preflightPrefix + "no quest word known for boss " + strings.Join(unknown, ", ")
	}
	return ""
}
