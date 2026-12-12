package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dinput"
	"d2lod-bot/internal/effcfg"
	"d2lod-bot/internal/faultproxy"
	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/scenario"
	"d2lod-bot/internal/scenario/hero"
	"d2lod-bot/internal/splits/snap"
)

// cmdRun plans, then runs every run in its own lab slot (tools/d2dslot.sh), at most -parallel at once, and aggregates the
// results. It must run ON THE BUILDER (docs/process/proving-ground.md section "Running"); -dry-run prints the commands.
func cmdRun(args []string, w io.Writer) error {
	fs := newFlags("run")
	dir := fs.String("dir", defaultDir, "scenario directory")
	tier := fs.String("tier", "fast", "fast, full or nightly")
	changed := fs.String("changed", "", "changed files (merge gate selection)")
	ids := fs.String("id", "", "ids or id prefixes ending in '.'")
	class := fs.String("class", "", "one class")
	seed := fs.Int64("seed", 0, "one seed")
	out := fs.String("out", "provingground-out", "output directory (results.json, per-run files)")
	parallel := fs.Int("parallel", 2, "lab slots at once (at most 4)")
	dry := fs.Bool("dry-run", false, "print what would run, start nothing")
	slot := fs.String("slot", "tools/d2dslot.sh", "slot wrapper")
	bot := fs.String("bot", os.Getenv("D2BOT_BIN"), "d2bot binary (env D2BOT_BIN)")
	repeat := fs.Int("repeat", 1, "runs per scenario; GREEN needs two thirds of them (3 runs: 2 green), see repeat.go")
	journal := fs.Bool("journal", false, "write the d2dctl command journal of each bot run next to its trace (determinism finder, cmd/d2ddet)")
	override := fs.Bool("exploratory-override", false, "run official.* rows although a guard fails (scratch dir, dirty tree, commit not on origin/main, spent seed, load): the result is relabelled EXPLORATORY and never certifies")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	seedSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "seed" {
			seedSet = true
		}
	})
	scs, err := loadAll(*dir)
	if err != nil {
		return err
	}
	if *ids != "" && !flagSet(fs, "tier") {
		*tier = scenario.TierNightly // naming scenarios selects them whatever their tier
	}
	sel := selectorFrom(*tier, *changed, *ids, *class, *seed, seedSet)
	picked := scenario.Select(scs, sel)
	runs, err := scenario.Expand(picked, sel)
	if err != nil {
		return err
	}
	if off := officialRuns(runs); len(off) > 0 { // certification rows: the guards, one slot, a quiet host (card officialrows)
		if _, err := officialGate(*dir, runs, *override); err != nil {
			return err
		}
		*parallel = 1
		if lim := loadLimit(); !*override && !*dry && load1() > lim {
			return fmt.Errorf("official run refused: host load %.1f is above the limit %.1f (%s overrides it; -exploratory-override relabels the run)", load1(), lim, envLoadLimit)
		}
		if *override {
			os.Setenv(envOverride, "1")
		}
	}
	by := map[string]scenario.Scenario{}
	var results []scenario.Result
	for _, s := range picked {
		by[s.ID] = s
		if s.Pending() {
			results = append(results, scenario.PendingResult(s))
		}
	}
	if len(runs) == 0 && len(results) == 0 {
		return fmt.Errorf("no scenario matches the selection (tier %s, id %q): nothing to run", *tier, *ids)
	}
	if *parallel > scenario.MaxLabSlots {
		*parallel = scenario.MaxLabSlots
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	self, _ := os.Executable()
	var todo []scenario.Run
	var unrun []scenario.Result // blocked before the start: recorded by the runner itself, once the run is real (not a dry run)
	for _, r := range runs {
		s := by[r.ID]
		if why := blockedBefore(s, r); why != "" {
			unrun = append(unrun, scenario.Result{Version: scenario.ResultVersion, Run: r, Status: scenario.Blocked, Reason: why, BudgetMin: s.Budget.VirtualMin})
			continue
		}
		todo = append(todo, r)
	}
	results = append(results, unrun...)
	cmdFor := func(r scenario.Run, outDir string) []string {
		a := execOneCmd(*slot, *dir, *bot, self, r, by[r.ID].Budget.WallMin, outDir, false)
		if *journal {
			a = append(a, "-journal")
		}
		return a
	}
	if *dry {
		fmt.Fprintf(w, "DRY RUN: %d runs would start, %d slots at once, nothing started\n", len(todo), *parallel)
		for _, r := range todo {
			fmt.Fprintln(w, "  "+strings.Join(cmdFor(r, *out), " "))
		}
		for _, r := range results {
			fmt.Fprintf(w, "  not run: %-30s %s %s\n", r.ID+"/"+r.Class, r.Status, r.Reason)
		}
		return nil
	}
	if *bot == "" || os.Getenv("D2D_BIN") == "" {
		return fmt.Errorf("run needs -bot (or D2BOT_BIN) and D2D_BIN (the lab d2d) in the environment")
	}
	// Every run must leave a ledger line (review 2026-11-28 fix 1): count what the spool gains against what was run.
	began, linesBefore, expect := time.Now(), spoolLines(*out), len(unrun)
	for _, res := range unrun {
		shipUnrun(res, by[res.ID], *bot, *out, began)
	}
	var mu sync.Mutex
	slotLog := filepath.Join(*out, slotLogName)
	logSlot := func(ev, id string) {
		mu.Lock()
		defer mu.Unlock()
		if err := appendRaw(slotLog, scenario.SlotLogLine(ev, id, time.Now().UnixNano())); err != nil {
			fmt.Fprintf(os.Stderr, "d2scenario: slot log: %v\n", err)
		}
	}
	runCtx, stopRun := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stopRun()
	sem := make(chan struct{}, *parallel)
	var wg sync.WaitGroup
	for _, r := range todo {
		wg.Add(1)
		sem <- struct{}{}
		go func(r scenario.Run) {
			defer wg.Done()
			defer func() { <-sem }()
			n := max(1, *repeat)
			var reps []scenario.Result
			for k := 0; k < n; k++ {
				o := *out
				if n > 1 {
					o = filepath.Join(*out, fmt.Sprintf("rep%d", k+1))
					_ = os.MkdirAll(o, 0o755)
				}
				a := cmdFor(r, o)
				if runCtx.Err() != nil { // the runner was stopped: the runs not yet started get a BLOCKED row, not a hole
					res := scenario.Result{Version: scenario.ResultVersion, Run: r, Status: scenario.Blocked, Reason: "stopped by request before start (signal to the runner)", BudgetMin: by[r.ID].Budget.VirtualMin}
					shipUnrun(res, by[r.ID], *bot, o, began)
					mu.Lock()
					expect++
					mu.Unlock()
					reps = append(reps, res)
					continue
				}
				c := exec.CommandContext(runCtx, a[0], a[1:]...)
				c.Cancel = func() error { return c.Process.Signal(syscall.SIGTERM) } // the child writes its own stop result
				c.Stdout, c.Stderr = os.Stderr, os.Stderr
				sid := filepath.Join(o, resultName(r))
				c.Env = append(os.Environ(), slotLogEnv+"="+slotLog, slotIDEnv+"="+sid)
				err := c.Run() // exec-one logs its own start once it holds a slot, so a wait for a slot is not busy time
				logSlot("end", sid)
				res, rerr := readResult(filepath.Join(o, resultName(r)))
				if rerr != nil { // the run wrapper died before writing a result: that is a blocked run, never a pass
					res = scenario.Result{Version: scenario.ResultVersion, Run: r, Status: scenario.Blocked, Reason: fmt.Sprintf("no result written (slot or runner failed: %v)", err), BudgetMin: by[r.ID].Budget.VirtualMin}
					shipUnrun(res, by[r.ID], *bot, o, began)
				}
				mu.Lock()
				expect++
				mu.Unlock()
				reps = append(reps, res)
			}
			res := reps[0]
			if n > 1 {
				res = aggregateRepeats(reps, repeatNeed(n))
			}
			mu.Lock()
			results = append(results, res)
			mu.Unlock()
		}(r)
	}
	wg.Wait()
	f, err := os.Create(filepath.Join(*out, "results.json"))
	if err != nil {
		return err
	}
	if err := scenario.WriteJSON(f, results); err != nil {
		return err
	}
	f.Close()
	scenario.Report(w, results)
	recorded := spoolLines(*out) - linesBefore
	fmt.Fprintf(w, "results %d, ledger %d\n", expect, recorded)
	if recorded != expect {
		return exitErr{exitUnrecorded, fmt.Sprintf("NOT RECORDED: %d runs, %d ledger lines (refusals in %s)", expect, recorded, filepath.Join(*out, ledgerRefused))}
	}
	if !scenario.Gate(results) {
		return exitErr{3, "NOT GREEN"}
	}
	return nil
}

// exitUnrecorded is the exit code of a run set whose results and ledger lines differ. It wins over 3 (not green): a
// verdict nobody can find again is worth less than a red one.
const exitUnrecorded = 4

func resultName(r scenario.Run) string {
	return strings.NewReplacer("/", "_", " ", "_").Replace(r.Key()) + ".json"
}

func readResult(path string) (scenario.Result, error) {
	var r scenario.Result
	return r, readJSON(path, &r)
}

// blockedBefore names a reason when the run cannot start at all.
func blockedBefore(s scenario.Scenario, r scenario.Run) string {
	for _, n := range s.Needs {
		if n == "sandbox-d2d-binary" && os.Getenv("D2D_BIN_SANDBOX") == "" {
			return "needs the shipped sandbox d2d build: set D2D_BIN_SANDBOX"
		}
	}
	if s.Build == "sandbox" && s.Pre.Start == scenario.StartField {
		return "a field start warps the hero with a lab verb and hands the lab d2d to the bot; the shipped build refuses the gated verbs, so its field state cannot be set up (use a town start, or the lab build)"
	}
	su, err := scenario.BuildSetup(s, r.Class, r.Seed)
	if err != nil {
		return err.Error()
	}
	if len(su.Unsupported) > 0 {
		return "setup not buildable: " + strings.Join(su.Unsupported, "; ")
	}
	return ""
}

// cmdExecOne is one run inside a slot (D2D_SOCK, D2D_BOT_ADDR, D2D_SLOT_DIR from tools/d2dslot.sh).
func cmdExecOne(args []string) error {
	fs := newFlags("exec-one")
	dir := fs.String("dir", defaultDir, "scenario directory")
	id := fs.String("id", "", "scenario id")
	class := fs.String("class", "", "class")
	seed := fs.Int64("seed", 0, "seed")
	out := fs.String("out", "", "output directory")
	bot := fs.String("bot", "", "d2bot binary")
	journal := fs.Bool("journal", false, "write the d2dctl journal of the bot run")
	override := fs.Bool("exploratory-override", false, "official.* rows only: run although a guard fails; the result is relabelled EXPLORATORY")
	if _, err := parseArgs(fs, args); err != nil {
		return err
	}
	scs, err := loadAll(*dir)
	if err != nil {
		return err
	}
	s, err := findScenario(scs, *id)
	if err != nil {
		return err
	}
	r := scenario.Run{ID: s.ID, Class: *class, Seed: *seed}
	var ol officialLabel
	if scenario.IsOfficial(s.ID) {
		gates, err := officialGate(*dir, []scenario.Run{r}, *override || os.Getenv(envOverride) == "1")
		if err != nil {
			return err
		}
		ol = gates[r.Key()]
	}
	loadStart := load1()
	var stopSig context.CancelFunc
	stopCtx, stopSig = signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stopSig()
	start := time.Now()
	logSlotStart(start)
	if *journal {
		os.Setenv(journalEnv, filepath.Join(*out, strings.TrimSuffix(resultName(r), ".json")+".jnl"))
	}
	var staged scenario.StagedSave
	res := execOne(s, r, *out, *bot, &staged)
	if *journal {
		res.Journal = os.Getenv(journalEnv)
	}
	res.Version, res.Run = scenario.ResultVersion, r
	if len(res.Tags) == 0 { // a run blocked before the setup was built still carries the scenario's provenance tags
		if su, err := scenario.BuildSetup(s, *class, *seed); err == nil {
			res.Tags = su.Tags
		}
	}
	if staged.Key != "" { // the hero's own provenance replaces the static tag (a played clone is EARNED, a created save CHEATED)
		scenario.ApplyStaged(&res, staged)
	}
	if res.Status == "" { // not blocked by the infrastructure: judge the observed state
		if res.State == nil {
			res = withVerdict(res, blocked("no state was observed"))
		} else {
			res.Asserts = scenario.Evaluate(s.Assert, *res.State)
			res.Asserts = append(res.Asserts, loadInvariantPolicy().invariantAsserts(s.ID, res.State.Invariants)...)
			res.Status, res.Reason = scenario.Verdict(res.Asserts)
		}
	}
	res.BudgetMin = s.Budget.VirtualMin
	res.WallSec = int(time.Since(start).Seconds())
	res.Prov = collectProv(*bot)
	res.Basis = runBasis(s, r, *dir)
	res.Prov.Pace = scenario.PaceOf(res.VirtualMin, res.WallSec)
	res.Prov.Parallel = slotParallel()
	if s.Budget.StopOn != "" { // VOID against FAIL, then the official record (card officialrows)
		lb, _ := os.ReadFile(res.Trace)
		res = scenario.ClassifyMeasured(res, s, lb)
	}
	if res.Official != nil || scenario.IsOfficial(s.ID) {
		finishOfficial(&res, s, ol, loadStart)
	}
	if res.State != nil {
		res.Digest = scenario.DigestState(*res.State)
	}
	res.AssertDigest = scenario.AssertDigest(res)
	res.ConfigHash, res.ConfigDump = writeEffectiveConfig(s, r, *dir, *out)
	b, _ := json.MarshalIndent(res, "", " ")
	if err := os.WriteFile(filepath.Join(*out, resultName(r)), b, 0o644); err != nil {
		return err
	}
	shipLedger(res, s.Tier, *out, start) // a refusal is counted by `run` (results against ledger lines)
	return nil
}

// blockedCause is blocked for a prep reason; a preflight refusal carries the cause that keeps it BLOCKED (never VOID, the
// seed is not spent).
func blockedCause(why string) scenario.Result {
	if rest, ok := strings.CutPrefix(why, preflightPrefix); ok {
		r := blocked("%s", rest)
		r.Cause = scenario.CausePreflight
		return r
	}
	return blocked("%s", why)
}

func blocked(why string, a ...any) scenario.Result {
	return scenario.Result{Status: scenario.Blocked, Reason: fmt.Sprintf(why, a...)}
}

// execOne does prep, bot and observation for one run. Every infrastructure failure is BLOCKED, never GREEN or RED: a
// red verdict is only ever a failed assertion on observed state.
func execOne(s scenario.Scenario, r scenario.Run, out, bot string, staged *scenario.StagedSave) scenario.Result {
	su, err := scenario.BuildSetup(s, r.Class, r.Seed)
	if err != nil {
		return blocked("%v", err)
	}
	if len(su.Unsupported) > 0 {
		return blocked("setup not buildable: %s", strings.Join(su.Unsupported, "; "))
	}
	cidx, _ := scenario.ClassIndex(r.Class)
	hero := scenario.HeroName(s.ID, r.Class, r.Seed)
	inst := instanceID(r) // the bot wants [a-z0-9-]{1,16}
	work := filepath.Join(os.Getenv("D2D_SLOT_DIR"), "pg-"+inst)
	if os.Getenv("D2D_SLOT_DIR") == "" {
		work = filepath.Join(os.TempDir(), "pg-"+inst)
	}
	_ = os.RemoveAll(work)
	data := filepath.Join(work, "data")
	instDir := filepath.Join(data, "instances", inst)
	home, state := filepath.Join(instDir, "d2d"), filepath.Join(instDir, "state")
	for _, d := range []string{home, state} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return blocked("%v", err)
		}
	}
	spec := d2dinput.Spec{Name: hero, Class: cidx, Seed: r.Seed}
	if su.FromSave != "" { // a copy of the corpus set goes into the slot's private data dir before the d2d starts (never the original)
		corpus, err := scenario.CorpusFromEnv()
		if err != nil {
			return blocked("%v", err)
		}
		st, err := scenario.StageHeroSet(corpus, su.FromSave, d2dSaveDir(home))
		if err != nil {
			return blocked("%v", err)
		}
		if !strings.EqualFold(st.Class, r.Class) {
			return blocked("hero save set %q holds a %s hero, the run is %s", st.Key, st.Class, r.Class)
		}
		if su.Gear != nil && st.Setup != scenario.SetupEarned {
			return blocked("a staged gear run starts from an EARNED save; set %q is %s (%s): re-kitting a hero that was already written would hide its writes", st.Key, st.Setup, st.Provenance)
		}
		*staged = st
		hero = st.Hero
		spec = d2dinput.Spec{Name: hero, Class: -1} // load the existing hero, like the observer
	}
	sock := os.Getenv("D2D_SOCK")
	if sock == "" {
		sock = filepath.Join(work, "d2d.sock")
	}
	ledger := filepath.Join(instDir, "setup-ledger.jsonl")
	trace := filepath.Join(out, strings.TrimSuffix(resultName(r), ".json")+".bot.log")

	// 1. SETUP on a lab d2d (lab verbs on), every verb ledgered with its reason before it is sent.
	bin, gamedata := os.Getenv("D2D_BIN"), os.Getenv("D2D_DATA")
	prep := &d2dinput.Process{Bin: bin, Data: gamedata, Sock: sock, ConfigDir: filepath.Join(home, "config"), DataDir: filepath.Join(home, "data"),
		Nice: 10, ExtraArgs: scenario.SetupD2DArgs(s.Needs, su.VaultVerbs)}
	ctx, cancel := context.WithTimeout(stopCtx, time.Duration(s.Budget.WallMin+15)*time.Minute)
	defer cancel()
	if err := prep.Start(ctx, spec); err != nil {
		return blocked("prep d2d start: %v", err)
	}
	if err := prep.WaitInGame(ctx, 3*time.Minute); err != nil {
		_ = prep.Stop()
		return blocked("prep d2d not in game: %v", err)
	}
	c := prep.Controller().C
	tabs, err := heroTables(gamedata, data)
	if err != nil {
		_ = prep.Stop()
		return blocked("%v", err)
	}
	seeded, why := prepHero(ctx, c, s, r, su, tabs, prepPaths{ledger: ledger, data: data, state: state, gamedata: gamedata, hero: hero})
	if why != "" {
		_ = prep.Stop()
		return blockedCause(why)
	}
	if scenario.IsOfficial(s.ID) || su.FromSave != "" { // target-reachable preflight, before the run start (finding 4)
		if why := preflightTargets(ctx, c, s, su.FromSave); why != "" {
			_ = prep.Stop()
			return blockedCause(why)
		}
	}
	if err := writeBoardAndTuning(state, hero, su); err != nil {
		_ = prep.Stop()
		return blocked("board record: %v", err)
	}
	if err := writeBotConfig(data, su); err != nil {
		_ = prep.Stop()
		return blocked("bot config: %v", err)
	}
	res := scenario.Result{Tags: su.Tags, Trace: trace}
	if su.Gear != nil {
		yes := true
		res.WornStart, res.WornStartOK = seeded.Worn, &yes
	}

	if su.Field {
		return runField(ctx, s, r, res, prep, c, bot, data, sock, inst, trace, seeded, su.VaultVerbs)
	}
	if err := prep.SaveExit(ctx); err != nil {
		return blocked("prep save: %v", err)
	}
	if err := applySaveEditFile(d2dSaveDir(home), hero, su, ledger); err != nil { // between the two games, before the mtime baseline below
		return blocked("save edit: %v", err)
	}
	before := newestSave(home)

	// 2. The real bot plays on a d2d WITHOUT lab verbs: gated debug verbs are refused, so no gameplay write after the start.
	botBin := bot
	d2dBot := bin
	if s.Build == "sandbox" {
		d2dBot = os.Getenv("D2D_BIN_SANDBOX")
	}
	runID := strings.TrimSuffix(resultName(r), ".json")
	cpath := strings.TrimSuffix(trace, ".bot.log") + ".cheats.jsonl"
	_ = os.Remove(cpath) // one run, one ledger (a -repeat run overwrites its trace too)
	cl, lerr := startRunLedger(cpath, ledger, runID, inst, hero, time.Now())
	if lerr != nil {
		return blocked("run ledger %s: %v", cpath, lerr)
	}
	// The command journal says what the bot sent and the d2d accepted: a refusal text is not the only way to a write.
	jnl := os.Getenv(journalEnv)
	if jnl == "" {
		jnl = strings.TrimSuffix(trace, ".bot.log") + ".jnl"
		os.Setenv(journalEnv, jnl) // exec-one runs one scenario per process; runBot inherits it
	}
	_ = os.Remove(jnl) // one run, one journal (a -repeat run overwrites its trace too)
	// Automatic split capture and the optional stop after a split (splitwatch.go); the bot runs under bctx so the watcher can stop it.
	bctx, stopBot := context.WithCancel(ctx)
	defer stopBot()
	var sw *splitWatch
	if staged.Key != "" {
		if corpus, err := scenario.CorpusFromEnv(); err == nil {
			res.ResumedFrom = strings.TrimSuffix(resumedFrom(corpus, staged.Key), "/")
		}
	}
	if os.Getenv(envSplitCapture) != "0" {
		label := runLabel(su.Tags, *staged)
		root, why := snapRoot()
		if label == "unlabelled" || label == "" {
			fmt.Fprintf(os.Stderr, "d2scenario: split capture off: the run has no setup label\n")
		} else {
			fmt.Fprintf(os.Stderr, "d2scenario: split capture on, label %s, root %s (%s)\n", label, root, why)
			m := snap.Meta{Run: runID, Class: r.Class, Hero: hero, Label: label, Seed: r.Seed, ForkPin: filepath.Base(bin),
				BotCommit: os.Getenv("D2LOD_BOT_COMMIT"), ResumedFrom: res.ResumedFrom}
			sw = newSplitWatch(trace, d2dSaveDir(home), root, m, os.Getenv(envStopSplit), stopBot, os.Stderr)
			sw.Start()
		}
	}
	var kw *killWatch
	if s.Budget.StopOn == scenario.StopOnBossKilled {
		boss, _ := s.BossAssert()
		kw = newKillWatch(trace, newKillStop(boss.Code, s.Budget.StopGrace()), stopBot)
		kw.Start()
	}
	var cs *clvlStop
	if s.Budget.StopOn == scenario.StopOnLevel {
		la, _ := s.LevelAssert()
		cs = newClvlStop(la.Min)
		kw = newKillWatch(trace, cs, stopBot)
		kw.Start()
	}
	refused, taps, tapsAt, berr := runBot(bctx, s, r, botBin, d2dBot, gamedata, data, home, sock, inst, hero, trace, false, seeded, su.VaultVerbs)
	stoppedAt := ""
	if sw != nil {
		sw.Finish()
		stoppedAt = sw.Stopped
	}
	bossStopped := false
	if kw != nil {
		kw.Finish()
		bossStopped = kw.Fired()
	}
	res.Taps, res.TapsAt = taps, tapsAt
	nref := refused
	accepted, jok := journalWriteVerbs(jnl)
	if jok {
		lerr = recordAccepted(cl, runID, inst, hero, accepted, time.Now())
	}
	if lerr != nil {
		refused = -1
	} else if refused, lerr = endRunLedger(cl, runID, inst, hero, nref, time.Now()); lerr != nil {
		refused = -1 // a count the ledger cannot back is unknown, never 0
	}
	if !jok {
		refused = -1 // no journal, no proof that nothing was accepted: unknown, never 0
	}
	if tf, err := os.OpenFile(trace, os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
		_, _ = fmt.Fprintln(tf, runLedgerLine(cpath, runID, refused, nref))
		tf.Close()
	}
	if ctx.Err() != nil && stoppedAt == "" { // an external stop (SIGTERM, SIGINT or the wall cap): a result is still written (stop.go)
		return stopResult(ctx, stopCtx, trace, refused, res)
	}
	if why := botFailure(trace); why != "" {
		return withVerdict(res, blocked("the bot exited with an error, it did not play: %s", why))
	}
	if stoppedAt != "" { // stopped on purpose after a captured split: a result is still written (results.json, splits compare)
		lb, _ := os.ReadFile(trace)
		res.VirtualMin = lastVirtualMin(lb)
		res.Cause = scenario.CauseHarness
		return withVerdict(res, blocked("stopped by request after split %s (%s): not judged", stoppedAt, envStopSplit))
	}
	if why := cutReason(trace); why != "" && !needsPay(s.Needs) && !bossStopped { // a real-time run (no lockstep clock) is bounded by its wall minutes, not a virtual length
		return withVerdict(res, blocked("%s", why))
	}
	if !after(newestSave(home), before) {
		res.State = &scenario.State{Version: scenario.StateVersion, Source: "none", WritesAfterStart: refused}
		return withVerdict(res, blocked("the bot run left no newer save (bot exit: %v): nothing to observe", berr))
	}
	res.VirtualMin = s.Budget.VirtualMin // the bot stops on the virtual clock (D2DSOAK_HOURS), so a normal exit is the full budget
	if bossStopped {                     // the run ended itself on the boss kill (budget.stop_on): the minutes it played, from its pace lines
		lb, _ := os.ReadFile(trace)
		res.VirtualMin = lastVirtualMin(lb)
	}
	if cs != nil { // a level stop: the minutes come from the bot's own clock at the minute line that read the level, never the cap
		res.Leveling = cs.record()
		if cs.didFire() {
			res.VirtualMin = res.Leveling.MinToTarget
		}
	}
	if s.Budget.StopOn == scenario.StopOnBossKilled || seeded.Entry != nil {
		res.Official = &scenario.OfficialRecord{Entry: seeded.Entry}
		if bossStopped {
			res.Official.StoppedOn = fmt.Sprintf("%s + %d s", s.Budget.StopOn, s.Budget.StopGrace())
		}
	}

	// 3. Observe: a read-only d2d loads the saved hero; the facts are read from the game, not from logs.
	obs := &d2dinput.Process{Bin: bin, Data: gamedata, Sock: sock, ConfigDir: filepath.Join(home, "config"), DataDir: filepath.Join(home, "data"),
		Nice: 10, ExtraArgs: []string{"--lockstep", "--toggle", "autoloot=off,autoparty=off"}}
	if err := obs.Start(ctx, d2dinput.Spec{Name: hero, Class: -1}); err != nil {
		return withVerdict(res, blocked("observer start: %v", err))
	}
	defer obs.Stop()
	if err := obs.WaitInGame(ctx, 3*time.Minute); err != nil {
		return withVerdict(res, blocked("observer not in game: %v", err))
	}
	st := observe(ctx, obs.Controller().C, refused, false)
	st.Source = "d2d-observer-reload"
	checkWornEnd(&res, su, st)
	addTrail(&st, trace)
	addRunFacts(&st, s, r, trace)
	addBoardFacts(&st, s, trace)
	addVaultFacts(&st, s, data, hero, trace, seeded)
	res.State = &st
	return withVerdict(res, scenario.Result{})
}

// readWornAgainst reads the worn set of an `items` answer and says how it differs from the tier table.
func readWornAgainst(g *scenario.GearPlan, items []d2dctl.Item) ([]scenario.WornRead, []string) {
	w := wornRead(items)
	return w, g.Tier.CompareWorn(w)
}

// checkWornEnd compares the worn set read at the end of a gear-tier run (the observer reload) with the table and records
// whether it still matches, with the differences. Not read: nothing is claimed (WornEndOK stays nil).
func checkWornEnd(res *scenario.Result, su scenario.Setup, st scenario.State) {
	if su.Gear == nil || !slices.Contains(st.Has, "items") {
		return
	}
	d := su.Gear.Tier.CompareWorn(st.Worn)
	ok := len(d) == 0
	res.WornEnd, res.WornEndOK, res.WornDiff = st.Worn, &ok, d
}

// prepPaths are the files and names the prep half writes to.
type prepPaths struct{ ledger, data, state, gamedata, hero string }

// prepHero is the prep half of execOne on a d2d that is in game: capabilities, the setup verbs, the played profile's
// points, the seeds, a settle step and the self-check. It returns the BLOCKED reason ("" when the hero is the declared
// one). It talks to the game through the control client only, so `d2scenario smoke` runs it against a fake d2d.
func prepHero(ctx context.Context, c *d2dctl.Client, s scenario.Scenario, r scenario.Run, su scenario.Setup, tabs hero.Tables, p prepPaths) (seedOut, string) {
	if caps, err := c.Caps(ctx); err != nil {
		return seedOut{}, fmt.Sprintf("caps: %v", err)
	} else if miss := missingCaps(s.Needs, caps); len(miss) > 0 {
		return seedOut{}, fmt.Sprintf("the lab d2d lacks %s (the scenario needs them)", strings.Join(miss, ", "))
	}
	if err := applySetup(ctx, c, su, p.ledger); err != nil {
		return seedOut{}, fmt.Sprintf("setup: %v", err)
	}
	if err := spendPoints(ctx, c, s, r.Class, su, tabs, p.ledger); err != nil {
		return seedOut{}, fmt.Sprintf("hero points: %v", err)
	}
	if err := summonMinions(ctx, c, s, r.Class, su, tabs, p.ledger); err != nil {
		return seedOut{}, fmt.Sprintf("summon: %v", err)
	}
	var entry *scenario.EntryRecord
	if su.Gear != nil { // the tier is only for a hero at or above its level: a staged hero's level is known only now
		sv, _, err := c.State(ctx)
		if err != nil {
			return seedOut{}, fmt.Sprintf("gear tier %s: hero level unreadable: %v", su.Gear.Label, err)
		}
		if err := scenario.CheckGearLevel(su.Gear.Tier, su.Gear.Label, sv.Level); err != nil {
			return seedOut{}, err.Error()
		}
		if scenario.IsOfficial(s.ID) { // a certification enters the boss segment at the gate's own level and purse (finding 2)
			var why string
			if entry, why = applyEntryState(ctx, c, su.Gear, sv, p.ledger); why != "" {
				return seedOut{}, preflightPrefix + why
			}
		}
	}
	seeded, err := applySeeds(ctx, c, su, p.ledger, p.data, gameChain(p.data, p.gamedata), p.hero)
	if err != nil {
		return seedOut{}, fmt.Sprintf("seeding: %v", err)
	}
	seeded.Entry = entry
	if err := seedEther(p.state, su.Ether); err != nil {
		return seedOut{}, fmt.Sprintf("ether seed: %v", err)
	}
	if su.FullLife { // the points and the gear raise the maximum after the first fill: fill again, or the hero starts at 30 percent (card arenagates, V ledger order)
		if err := fillAgain(ctx, c, p.ledger); err != nil {
			return seedOut{}, fmt.Sprintf("life after the points and gear: %v", err)
		}
	}
	if su.FullLife && s.Pre.HeroProfile == scenario.HeroPlayed && su.FromSave == "" { // after the last fill, the maxima a played level-up gives (card palexp)
		if err := grantLevelMana(ctx, c, s, r.Class, tabs, p.ledger); err != nil {
			return seedOut{}, fmt.Sprintf("mana and life of the level: %v", err)
		}
	}
	if err := hurtLast(ctx, c, su, p.ledger); err != nil {
		return seedOut{}, fmt.Sprintf("life percentage: %v", err)
	}
	if _, err := c.Step(ctx, 50); err != nil {
		return seedOut{}, fmt.Sprintf("settle: %v", err)
	}
	if su.Gear != nil { // the worn set read back from the game must be the table, not only what the equip verb said
		items, _, err := c.Items(ctx)
		if err != nil {
			return seedOut{}, fmt.Sprintf("gear tier %s: worn read: %v", su.Gear.Label, err)
		}
		var d []string
		if seeded.Worn, d = readWornAgainst(su.Gear, items); len(d) > 0 {
			return seeded, fmt.Sprintf("gear tier %s: the worn set differs from the table at the run start: %s", su.Gear.Label, strings.Join(d, "; "))
		}
	}
	if su.FromSave != "" {
		// The hero is whatever the staged save holds (its level, points and gear; the class was checked at staging):
		// there is no declared hero to compare with. V: the first clone run was BLOCKED on "level want 1 got 20".
		return seeded, ""
	}
	if failed := prepSelfCheck(ctx, c, s, r.Class, p.ledger, tabs); failed != "" { // design 6.2: refuse a hero that is not the declared one
		return seedOut{}, fmt.Sprintf("selfcheck: %s (rows in %s)", failed, p.ledger)
	}
	return seeded, ""
}

// instanceID is a stable, valid bot instance id for one run: "pg-" and 12 hex digits of the run key.
func instanceID(r scenario.Run) string {
	h := sha256.Sum256([]byte(r.Key()))
	return "pg-" + hex.EncodeToString(h[:6])
}

// botFailure returns the error text when the bot's own log ends in an "exit" error line (infrastructure: the run did not
// play, so a verdict on the state would be about nothing).
func botFailure(trace string) string {
	b, err := os.ReadFile(trace)
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.Contains(l, `"level":"ERROR","msg":"exit"`) {
			var e struct {
				Err string `json:"err"`
			}
			_ = json.Unmarshal([]byte(l), &e)
			return e.Err
		}
	}
	return ""
}

func after(a, b time.Time) bool { return a.After(b) }

// withVerdict fills Status and Reason: from a blocked infrastructure result when given, else from the assertions.
func withVerdict(res, b scenario.Result) scenario.Result {
	if b.Status != "" {
		res.Status, res.Reason = b.Status, b.Reason
		return res
	}
	return res
}

// newestSave returns the newest .d2s mtime under dir (zero when none).
// d2dSaveDir is where the d2d of an instance home keeps its saves: XDG_CONFIG_HOME (Process.ConfigDir, home/config)
// plus d2d/save (V: the canary container's live save sits at <home>/config/d2d/save/<hero>.d2s, read by `d2bot ops save
// check`; cmd/d2bot classForStart reads the same path). A set staged anywhere else is not found, and the d2d started
// with class -1 has no hero to load (card paladinlate: the first staging went to XDG_DATA_HOME).
func d2dSaveDir(home string) string { return filepath.Join(home, "config", "d2d", "save") }

func newestSave(dir string) time.Time {
	var t time.Time
	_ = filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() && strings.HasSuffix(p, ".d2s") && fi.ModTime().After(t) {
			t = fi.ModTime()
		}
		return nil
	})
	return t
}

type ledgerLine struct {
	Time   string `json:"time"`
	Verb   string `json:"verb"`
	Reason string `json:"reason"`
	Reply  string `json:"reply,omitempty"`
}

func applySetup(ctx context.Context, c *d2dctl.Client, su scenario.Setup, ledger string) error {
	lf, err := os.OpenFile(ledger, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer lf.Close()
	enc := json.NewEncoder(lf)
	for _, v := range su.Verbs {
		l := ledgerLine{Time: time.Now().Format(time.RFC3339), Verb: v.Line, Reason: v.Reason}
		rep, err := c.Do(ctx, v.Line)
		if rep != nil {
			l.Reply = strings.Join(append([]string{rep.Rest}, rep.Lines...), " | ")
		}
		_ = enc.Encode(l)
		if err != nil {
			return fmt.Errorf("%s: %w", v.Line, err)
		}
	}
	if su.FullLife {
		if err := fillLife(ctx, c, enc); err != nil {
			return err
		}
	}
	return nil // the requested life percentage is applied last, by hurtLast (it was applied here and the later fills undid it)
}

// fillAgain is the second full-life write, after the points and the gear (ledgered like the first).
func fillAgain(ctx context.Context, c *d2dctl.Client, ledger string) error {
	lf, err := os.OpenFile(ledger, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer lf.Close()
	enc := json.NewEncoder(lf)
	if err := fillLife(ctx, c, enc); err != nil {
		return err
	}
	// mana too: the energy points and the gear raise the maximum after the level verbs (U until a live read of the reply)
	sv, _, err := c.State(ctx)
	if err != nil || sv.Mana.Max <= 0 || sv.Mana.Cur >= sv.Mana.Max {
		return nil
	}
	line := fmt.Sprintf("debug stat 8 %d", sv.Mana.Max*256)
	l := ledgerLine{Time: time.Now().Format(time.RFC3339), Verb: line, Reason: fmt.Sprintf("SETUP: mana to full (%d of %d)", sv.Mana.Max, sv.Mana.Max)}
	rep, err := c.Do(ctx, line)
	if rep != nil {
		l.Reply = rep.Rest
	}
	_ = enc.Encode(l)
	return err
}

// fillLife writes the current life to the maximum (`debug stat 6`, 24.8 fixed point), a ledgered SETUP verb: the level
// and gear verbs leave the life of the old level.
func fillLife(ctx context.Context, c *d2dctl.Client, enc *json.Encoder) error {
	sv, _, err := c.State(ctx)
	if err != nil || sv.Life.Max <= 0 {
		return fmt.Errorf("life setup: no life read (%v)", err)
	}
	line := fmt.Sprintf("debug stat 6 %d", sv.Life.Max*256)
	l := ledgerLine{Time: time.Now().Format(time.RFC3339), Verb: line, Reason: fmt.Sprintf("SETUP: life to full (%d of %d)", sv.Life.Max, sv.Life.Max)}
	rep, err := c.Do(ctx, line)
	if rep != nil {
		l.Reply = rep.Rest
	}
	_ = enc.Encode(l)
	return err
}

// lifePctSlack is how far the life read back after hurtLast may be from the requested percentage (maximum life moves by a
// point or two while the state settles).
const lifePctSlack = 4

// hurtLast brings the hero to the requested life percentage as the LAST setup write and reads it back. Defect (card
// dangerscore, V nest-fight rows 2026-12-05: 35 percent requested, 73 to 75 read at the start): the cut was made inside
// applySetup, before the points, the gear and the second full-life fill (fillAgain, grantLevelMana), which set the
// life to the maximum again. A read-back that is not within lifePctSlack is a setup failure, not a silent hero at the
// wrong life.
func hurtLast(ctx context.Context, c *d2dctl.Client, su scenario.Setup, ledger string) error {
	if su.LifePct <= 0 {
		return nil
	}
	lf, err := os.OpenFile(ledger, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer lf.Close()
	said, err := hurtTo(ctx, c, su.LifePct, json.NewEncoder(lf))
	if err != nil {
		return err
	}
	var got int
	var cur, max int
	for try := 0; try < 3; try++ { // the game's hurt path may land on the next frame: step once before reading
		if _, err := c.Step(ctx, 2); err != nil {
			return err
		}
		sv, _, err := c.State(ctx)
		if err != nil || sv.Life.Max <= 0 {
			return fmt.Errorf("life read back: %v", err)
		}
		cur, max = sv.Life.Cur, sv.Life.Max
		if got = cur * 100 / max; got >= su.LifePct-lifePctSlack && got <= su.LifePct+lifePctSlack {
			return nil
		}
	}
	return fmt.Errorf("asked for %d%% life, read %d%% (%d of %d) after %q", su.LifePct, got, cur, max, said)
}

// hurtTo brings the hero to pct percent of maximum life with `debug hit` (the game's own hurt path, V docs/forkcheats.md),
// a ledgered SETUP verb whose damage is computed from the live life.
func hurtTo(ctx context.Context, c *d2dctl.Client, pct int, enc *json.Encoder) (string, error) {
	sv, _, err := c.State(ctx)
	if err != nil || sv.Life.Max <= 0 {
		return "", fmt.Errorf("life setup: no life read (%v)", err)
	}
	dmg := sv.Life.Cur - sv.Life.Max*pct/100
	if dmg <= 0 {
		return "", nil
	}
	line := fmt.Sprintf("debug hit %d", dmg)
	l := ledgerLine{Time: time.Now().Format(time.RFC3339), Verb: line, Reason: fmt.Sprintf("SETUP: life to %d%% (%d of %d)", pct, sv.Life.Max*pct/100, sv.Life.Max)}
	rep, err := c.Do(ctx, line)
	if rep != nil {
		l.Reply = strings.Join(append([]string{rep.Rest}, rep.Lines...), " | ")
	}
	_ = enc.Encode(l)
	return line + " -> " + l.Reply, err
}

// writeBoardAndTuning writes the player's accepted chunk with the real plan store and the knob overrides.
func writeBoardAndTuning(state, hero string, su scenario.Setup) error {
	su.Tuning = envKnobs(su.Tuning, os.Getenv("D2SCEN_KNOBS"))
	if len(su.Tuning) > 0 {
		b, _ := json.Marshal(map[string]any{"version": 1, "data": map[string]any{"overrides": su.Tuning}})
		if err := os.WriteFile(filepath.Join(state, "tuning.json"), b, 0o644); err != nil {
			return err
		}
	}
	if su.Board == nil {
		return nil
	}
	b, err := questboard.Load()
	if err != nil {
		return err
	}
	dir := filepath.Join(state, "quests") // cmd/d2bot questStoreDir
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	st, err := questboard.Open(b, dir, hero)
	if err != nil {
		return err
	}
	if err := st.Accept(su.Board.Quest, su.Board.Chunk, 0, "train"); err != nil {
		return err
	}
	// The store refuses a second concurrent chunk; a plan file that holds two is the state under test.
	for _, q := range su.BoardAlso {
		if err := st.AcceptIf(q.Quest, q.Chunk, 0, "train", func(questboard.Record) bool { return true }); err != nil {
			return err
		}
	}
	return nil
}

// journalEnv is the variable cmd/d2bot (internal/d2denv) reads to write the d2dctl command journal; exec-one sets it for
// the bot it starts (runBot inherits the environment) when run -journal asks for it.
const journalEnv = "D2DCTL_JOURNAL"

// tapEveryVirtual is the virtual-second grid of the board tapper (was: 20 wall s, then every 5 wall s).
const tapEveryVirtual = 30

// runBot starts the real bot like tools/survival/abrun.sh does and returns how many gated writes the d2d refused (the
// bot tried a write after the start; the CRUTCH RULE line) and the bot's exit error.
func runBot(ctx context.Context, s scenario.Scenario, r scenario.Run, bot, d2dBin, gamedata, data, home, sock, inst, hero, trace string, attach bool, seeded seedOut, vaultVerbs bool) (int, []string, []float64, error) {
	f, err := os.Create(trace)
	if err != nil {
		return -1, nil, nil, err
	}
	defer f.Close()
	hours := strconv.FormatFloat(s.Budget.VirtualMin/60, 'f', -1, 64)
	args := []string{"--backend", "d2d", "--char", hero, "--seed", strconv.FormatInt(r.Seed, 10),
		"--toggle", "autoloot=off,autoparty=off", "--d2d-linkwait", "60s", "--gamedir", gamedata, "--data", data,
		"--d2d-sock", sock, "--addr", os.Getenv("D2D_BOT_ADDR"), "--goals", s.Trigger.Goals,
		"--run-for", strconv.Itoa(s.Budget.WallMin) + "m"}
	if attach {
		args = append(args, "--attach", "--d2d-attach")
	} else {
		args = append(args, "--managed", "--d2d-class", "-1", "--d2d-args", strings.Join(botD2dArgs(s.Needs, vaultVerbs), " "))
	}
	var tap *tapper
	var scriptedTaps string
	var apiRun, sampler func(context.Context)
	if s.Trigger.Driver == scenario.DriverBoardTaps || len(s.Trigger.API) > 0 || scenario.NeedsBoardSamples(s) || scenario.NeedsVault(s) {
		tokFile := filepath.Join(data, "wtoken")
		tok, err := newWatchToken(tokFile)
		if err != nil {
			return -1, nil, nil, err
		}
		slot, _ := strconv.Atoi(os.Getenv("D2D_SLOT"))
		vp := 9300 + slot*10 // the L3 harness's port plan; the answer route is the next port
		view, ans := fmt.Sprintf("127.0.0.1:%d", vp), fmt.Sprintf("127.0.0.1:%d", vp+1)
		args = append(args, "--ladder", "--watch", "--watch-addr", view, "--watch-answer-addr", ans, "--watch-token-file", tokFile)
		tlog, _ := os.Create(strings.TrimSuffix(trace, ".bot.log") + ".taps.log")
		if tlog != nil {
			defer tlog.Close()
		} else {
			tlog = os.Stderr
		}
		if s.Trigger.Driver == scenario.DriverBoardTaps {
			if os.Getenv("D2SCEN_SCRIPTED_TAPS") == "1" {
				// card pgtaps: the bot taps by itself on its stepping goroutine (lockstep d2d only); the HTTP tapper stays the default
				scriptedTaps = strings.TrimSuffix(trace, ".bot.log") + ".tapscript.json"
				b, _ := json.Marshal(scenario.TapScript{Quest: s.TappedQuest(), Chunks: s.Trigger.TapChunks, EveryS: tapEveryVirtual})
				if err := os.WriteFile(scriptedTaps, b, 0o644); err != nil {
					return -1, nil, nil, err
				}
				args = append(args, "--scripted-taps", scriptedTaps)
			} else {
				tap = newTapper("http://"+view, "http://"+ans, tok, s.TappedQuest(), s.Trigger.TapChunks, tlog)
				skip, err := tapSkipFromEnv()
				if err != nil {
					return -1, nil, nil, err
				}
				tap.optionalParks = skip
				fmt.Fprintf(tlog, "tap: D2SCEN_TAPSKIP effective %d (optional quests given up after that many parks; 0 = never)\n", skip)
				tap.try = s.Trigger.TapTry
				tap.retryEvery = float64(s.Trigger.TapRetryMin) * 60
			}
		}
		sp, rp := boardFiles(trace)
		if len(s.Trigger.API) > 0 {
			apiRun = func(c context.Context) {
				replies := runAPICalls(c, "http://"+ans, "http://"+view, tok, s.Trigger.API, seeded.VaultIDs, tlog)
				if b, err := json.Marshal(replies); err == nil {
					_ = os.WriteFile(rp, b, 0o644)
				}
			}
		}
		if f, err := os.Create(sp); err == nil {
			defer f.Close()
			sampler = func(c context.Context) { sampleBoard(c, "http://"+view, tok, 15*time.Second, f) }
		}
		if scenario.NeedsVault(s) {
			inner := sampler
			sampler = func(c context.Context) {
				go sampleVault(c, "http://"+view, tok, 10*time.Second, vaultSampleFile(trace))
				if inner != nil {
					inner(c)
					return
				}
				<-c.Done()
			}
		}
	}
	tctx, stopTap := context.WithCancel(ctx)
	defer stopTap()
	done := make(chan struct{})
	sdone := make(chan struct{})
	go func() {
		defer close(sdone)
		if sampler != nil {
			sampler(tctx)
		}
	}()
	go func() {
		defer close(done)
		if apiRun != nil {
			apiRun(tctx)
		}
		if tap != nil {
			go tap.RunResume(tctx, playCapResumeEvery(), 250*time.Millisecond)
			// The watch server comes up with the bot; the board is evaluated on a grid of the bot's virtual clock.
			tap.RunVirtual(tctx, tapEveryVirtual, 250*time.Millisecond, 90*time.Second)
		}
	}()
	runLeg := func(c context.Context, hrs, release string) error {
		cmd := exec.CommandContext(c, "nice", append([]string{"-n", "10", bot}, args...)...)
		cmd.Env = append(os.Environ(), "D2BOT_INSTANCE="+inst, "D2DSOAK_HOURS="+hrs, "D2D_BIN="+d2dBin, "D2D_DATA="+gamedata)
		if release != "" {
			cmd.Env = append(cmd.Env, "D2BOT_RELEASE_ID="+release)
		}
		cmd.Stdout, cmd.Stderr = f, f
		// a stop is the bot's own save and quit (SIGTERM), as a restart of the service would do; only a hang is killed
		cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
		cmd.WaitDelay = 90 * time.Second
		return cmd.Run()
	}
	if at := s.Trigger.RestartAtS; at > 0 && !attach {
		// trigger.restart_at_s: the bot process is stopped once and started again on the same hero and state directory
		// (the plan file lives there), with the rest of the virtual budget. The game restarts with it (managed mode).
		leg, stopLeg := context.WithTimeout(ctx, time.Duration(at)*time.Second)
		rel1, rel2 := "", ""
		if s.Trigger.RestartNewRelease {
			rel1, rel2 = "scenario-release-1", "scenario-release-2"
		}
		err = runLeg(leg, hours, rel1)
		stopLeg()
		if j := os.Getenv(journalEnv); j != "" {
			_ = os.Rename(j, j+".leg1") // the second leg's journal starts empty: keep the first leg's for the write count
		}
		if ctx.Err() == nil {
			b, _ := os.ReadFile(trace)
			rest := restHours(s.Budget.VirtualMin, lastVirtualMin(b))
			_, _ = fmt.Fprintf(f, "\nd2scenario: bot restarted after %d s (virtual %.1f min done)\n", at, lastVirtualMin(b))
			err = runLeg(ctx, rest, rel2)
		}
	} else {
		err = runLeg(ctx, hours, "")
	}
	stopTap()
	<-done
	<-sdone
	b, _ := os.ReadFile(trace)
	var taps []string
	var tapsAt []float64
	if tap != nil {
		taps, tapsAt = tap.Taps, tap.TapsAt
	}
	if scriptedTaps != "" {
		taps, tapsAt = readScriptedTaps(scriptedTaps + ".taps.json")
	}
	return strings.Count(string(b), "err lab verbs off"), taps, tapsAt, err
}

// writeBotConfig writes the bot's config file (<data>/config.json, the default of d2bot --config, S cmd/d2bot/main.go) with
// the leveler build (trigger.build), the acts (trigger.acts) and the mode (trigger.mode hardcore) the scenario selects. None: no file, the bot keeps its defaults.
func writeBotConfig(data string, su scenario.Setup) error {
	if su.Build == "" && len(su.Acts) == 0 && !su.Hardcore {
		return nil
	}
	cfg := map[string]any{}
	if su.Build != "" {
		cfg["levelerBuild"] = su.Build
	}
	if len(su.Acts) > 0 {
		cfg["acts"] = su.Acts
	}
	if su.Hardcore {
		cfg["hardcore"] = true
	}
	b, _ := json.Marshal(cfg)
	return os.WriteFile(filepath.Join(data, "config.json"), b, 0o644)
}

// addRunFacts adds what the assertions on skill points and bot log lines need: the hero's class and the log lines that
// match a log_line assertion (S: the bot's own log, with a place in the run by a linear map of its wall clock).
func addRunFacts(st *scenario.State, s scenario.Scenario, r scenario.Run, trace string) {
	st.Class = r.Class
	b, err := os.ReadFile(trace)
	if err != nil {
		return
	}
	if h := invariantCounts(b); len(h) > 0 {
		st.Invariants = h
	}
	if lines, ok := scenario.CollectLog(s.Assert, b, s.Budget.VirtualMin); ok {
		st.Has = append(st.Has, "log")
		st.LogLines = lines
	}
}

// addTrail sets the area-change count from the bot's log (S: the bot's own `zone entry` lines).
func addTrail(st *scenario.State, trace string) {
	b, err := os.ReadFile(trace)
	if err != nil {
		return
	}
	if trail, ok := scenario.CountZoneEntries(b); ok {
		n := scenario.AreaChangeCount(trail)
		st.AreaChanges, st.AreaTrail = &n, trail
	}
}

// runField is the field start: the lab d2d (verbs on) was warped by the setup and is now handed to the bot with
// --attach; afterwards the same d2d is read. The write count is unknown (verbs stay on), so no_writes is UNOBSERVED.
func runField(ctx context.Context, s scenario.Scenario, r scenario.Run, res scenario.Result, prep *d2dinput.Process, c *d2dctl.Client, bot, data, sock, inst, trace string, seeded seedOut, vaultVerbs bool) scenario.Result {
	hero := scenario.HeroName(s.ID, r.Class, r.Seed)
	_ = c.Close() // the d2d takes one control client: the bot gets it, then we take it back
	// The lab d2d has its verbs on, so nothing refuses a bot write: the bot's command journal says what it sent (card bsm10).
	jnl := os.Getenv(journalEnv)
	if jnl == "" {
		jnl = strings.TrimSuffix(trace, ".bot.log") + ".jnl"
		os.Setenv(journalEnv, jnl) // exec-one runs one scenario per process; runBot inherits it
	}
	botSock := sock
	var fp *faultproxy.Proxy
	faultSet := faultsFor(s)
	if faultSet != "" { // lab soak only: the bot talks to the fault proxy, the observer below to the game directly
		var err error
		if fp, err = startFaults(faultSet, sock, filepath.Join(filepath.Dir(sock), "fault-"+inst+".sock")); err != nil {
			_ = prep.Stop()
			return withVerdict(res, blocked("fault proxy: %v", err))
		}
		botSock = fp.Listen
	}
	_, taps, tapsAt, berr := runBot(ctx, s, r, bot, os.Getenv("D2D_BIN"), os.Getenv("D2D_DATA"), data, "", botSock, inst, hero, trace, true, seeded, vaultVerbs)
	if fp != nil {
		res.Faults = faultReport(faultSet, fp, strings.TrimSuffix(trace, ".bot.log")+".faults.jsonl")
	}
	res.Taps, res.TapsAt = taps, tapsAt
	if why := botFailure(trace); why != "" {
		_ = prep.Stop()
		return withVerdict(res, blocked("the bot exited with an error, it did not play: %s", why))
	}
	if why := cutReason(trace); why != "" {
		_ = prep.Stop()
		return withVerdict(res, blocked("%s", why))
	}
	cc := d2dctl.New(sock, d2dctl.Options{})
	writes := -1
	if n, ok := journalWrites(jnl); ok {
		writes = n
	}
	st := observe(ctx, cc, writes, true)
	st.Source = "d2d-live-attach"
	addTrail(&st, trace)
	addRunFacts(&st, s, r, trace)
	addBoardFacts(&st, s, trace)
	addVaultFacts(&st, s, data, hero, trace, seeded)
	res.State = &st
	res.VirtualMin = s.Budget.VirtualMin
	_ = prep.Stop()
	if berr != nil && len(st.Items) == 0 && st.Area == nil {
		return withVerdict(res, blocked("bot run failed and nothing could be observed: %v", berr))
	}
	return res
}

// observe reads the facts of a loaded hero. Item places: loc 1 body, loc 2 belt, panel "stash" the stash, the rest the
// pack (U: the "panel" attribute value for the stash was not seen live).
// readQuestWords reads the hero's quest words from the game (`debug quest list`, records 0 to 15, and `debug quest words`,
// records 16 to 47); nil when neither verb answered.
func readQuestWords(ctx context.Context, c *d2dctl.Client) map[int]uint16 {
	var q map[int]uint16
	if rep, err := c.Do(ctx, "debug quest list"); err == nil {
		q = map[int]uint16{}
		for _, l := range rep.Lines {
			f := strings.Fields(l)
			if len(f) < 2 {
				continue
			}
			rec, e1 := strconv.Atoi(f[0])
			w, e2 := strconv.ParseUint(strings.TrimPrefix(f[1], "0x"), 16, 16)
			if e1 == nil && e2 == nil {
				q[rec] = uint16(w)
			}
		}
	}
	if rep, err := c.Do(ctx, "debug quest words"); err == nil { // records 16 to 47 (devp23 labverbs; see questWords)
		if w := questWords(rep.Lines, rep.Rest); w != nil {
			if q == nil {
				q = map[int]uint16{}
			}
			mergeQuestWords(q, w)
		}
	}
	return q
}

func observe(ctx context.Context, c *d2dctl.Client, writes int, live bool) scenario.State {
	st := scenario.State{Version: scenario.StateVersion, WritesAfterStart: writes}
	if sv, _, err := c.State(ctx); err == nil {
		l, g := sv.Level, sv.Gold
		st.Level, st.Gold = &l, &g
		if sv.Life.Max > 0 {
			p := 100 * sv.Life.Cur / sv.Life.Max
			st.LifePct = &p
		}
		if v, ok := sv.Int("rskill"); ok {
			st.RightSkill = &v
		}
		if v, ok := sv.Int("lskill"); ok {
			st.LeftSkill = &v
		}
		if m, ok := sv.M["merc"]; ok {
			st.Merc = &m
		}
	}
	if li, err := c.Level(ctx); err == nil {
		a := li.ID
		st.Area = &a
	}
	if _, stash, err := c.Gold(ctx); err == nil {
		st.Stash = &stash
	}
	if items, _, err := c.Items(ctx); err == nil {
		st.Has = append(st.Has, "items")
		for _, it := range items {
			where := "pack"
			switch {
			case it.Loc() == 1:
				where = "body"
			case it.Loc() == 2:
				where = "belt"
			case strings.Contains(it.Attrs["panel"], "stash"):
				where = "stash"
			}
			st.Items = append(st.Items, scenario.StateItem{Code: it.Code, Where: where})
		}
		st.Worn = wornRead(items)
	}
	if ps, err := c.Portals(ctx); err == nil {
		st.Has = append(st.Has, "portals")
		for _, p := range ps.Items {
			st.Portals = append(st.Portals, scenario.StatePortal{Which: p.Which, Level: p.Level})
		}
	}
	if gs, err := c.Ground(ctx); err == nil && live { // the floor of the level the hero stands in: only a live observation means it
		st.Has = append(st.Has, "ground")
		for _, g := range gs.Items {
			if !g.IsGold() {
				st.Items = append(st.Items, scenario.StateItem{Code: g.Code, Where: "ground"})
			}
		}
	}
	if rep, err := c.Do(ctx, "dump player,stats,skills"); err == nil {
		st.Stats = pointStats(rep.Lines, rep.Rest)
		st.SkillLevels = skillLevels(rep.Lines, rep.Rest)
	}
	if q := readQuestWords(ctx, c); q != nil {
		st.Quests = q
	}
	if m, err := c.Minions(ctx); err == nil {
		n := 0
		for _, x := range m.Minions {
			if x.Here {
				n++
			}
		}
		st.Minions = &n
	}
	if l, err := c.CombatLog(ctx, 300); err == nil && l.Enabled {
		if ss, err := c.SkillState(ctx); err == nil {
			names := map[int]string{}
			for _, r := range ss.Skills {
				names[r.ID] = r.Name
			}
			st.HeroCasts = map[string]int{}
			for _, e := range l.Events {
				if e.Kind == "cast" && e.ByHero {
					st.HeroCasts[names[e.Skill]]++
				}
			}
		}
	}
	if rep, err := c.Do(ctx, "debug objects"); err == nil {
		st.Has = append(st.Has, "objects")
		for _, l := range rep.Lines { // columns: index x y kind class locked state (V docs/probes/search-for-cain-l0)
			f := strings.Fields(l)
			if len(f) >= 7 {
				if cl, e := strconv.Atoi(f[4]); e == nil {
					st.Objects = append(st.Objects, scenario.StateObject{Class: cl, State: f[len(f)-1]})
				}
			}
		}
	}
	return st
}

// pointStats reads the hero's points out of `dump player,stats,skills` (V dump_head_late.json: player.stat_pts and
// skill_pts, stats.base str/dex/vit/ene, skills.base_levels). nil when the dump is not there (stock d2d) or unreadable.
func pointStats(lines []string, rest string) map[string]int {
	d, ok := readPointDump(lines, rest)
	if !ok {
		return nil
	}
	out := map[string]int{}
	for _, k := range []string{"str", "dex", "vit", "ene"} {
		if v, ok := d.Stats.Base[k]; ok {
			out[k] = v
		}
	}
	if d.Player.StatPts != nil {
		out["statpts"] = *d.Player.StatPts
	}
	if d.Player.SkillPts != nil {
		out["skillpts"] = *d.Player.SkillPts
	}
	if d.Skills.Levels != nil {
		sum := 0
		for _, n := range d.Skills.Levels {
			sum += n
		}
		out["skillsspent"] = sum
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// skillLevels is the dump's skills.base_levels (class order), nil when the dump has none.
func skillLevels(lines []string, rest string) []int {
	if d, ok := readPointDump(lines, rest); ok {
		return d.Skills.Levels
	}
	return nil
}

type pointDump struct {
	Player struct {
		StatPts  *int `json:"stat_pts"`
		SkillPts *int `json:"skill_pts"`
	} `json:"player"`
	Stats struct {
		Base map[string]int `json:"base"`
	} `json:"stats"`
	Skills struct {
		Levels []int `json:"base_levels"`
	} `json:"skills"`
}

// readPointDump decodes the first non-empty line of a `dump player,stats,skills` reply.
func readPointDump(lines []string, rest string) (pointDump, bool) {
	line := strings.TrimSpace(rest)
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			line = l
			break
		}
	}
	var d pointDump
	return d, json.Unmarshal([]byte(line), &d) == nil
}

// needsPay: see scenario.NeedsPay (the argument builders moved to internal/scenario/d2dargs.go so the effective-config tool reads them).
func needsPay(needs []string) bool { return scenario.NeedsPay(needs) }

// botD2dArgs are the d2d arguments of the bot phase (scenario.BotD2DArgs).
func botD2dArgs(needs []string, vaultVerbs bool) []string {
	return scenario.BotD2DArgs(needs, vaultVerbs)
}

// missingCaps lists the d2d capabilities in needs (the fork's names: item.*, ground.*, vault.*) that caps does not list.
// Other needs (a build, an input module) are not d2d capabilities and are checked elsewhere.
func missingCaps(needs, caps []string) []string {
	var out []string
	for _, n := range needs {
		if (strings.HasPrefix(n, "item.") || strings.HasPrefix(n, "ground.") || strings.HasPrefix(n, "vault.") || strings.HasPrefix(n, "read.")) && !d2dctl.HasCap(caps, n) {
			out = append(out, n)
		}
	}
	return out
}

// envKnobs: see scenario.EnvKnobs.
func envKnobs(base map[string]any, spec string) map[string]any { return scenario.EnvKnobs(base, spec) }

// readScriptedTaps reads the taps the bot made itself (d2bot --scripted-taps writes <script>.taps.json); none when the file is missing.
func readScriptedTaps(path string) (taps []string, at []float64) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil
	}
	var recs []scenario.TapRec
	if json.Unmarshal(b, &recs) != nil {
		return nil, nil
	}
	for _, r := range recs {
		taps, at = append(taps, r.Tap), append(at, r.At)
	}
	return taps, at
}

// grantLevelMana gives the played hero the maximum mana and life its level implies. The level is a raw stat write, which
// grants no per-level gain (card palexp; V clip frames: max mana 15 at clvl 14 to 20 where a played Paladin has about
// 34; life lacks the same 2 per level): each verb adds (level-1) x charstats gain to the maximum read back and fills the
// current value to it, all ledgered SETUP writes. Tables without gains (the smoke stand-in) leave the maxima alone.
func grantLevelMana(ctx context.Context, c *d2dctl.Client, s scenario.Scenario, class string, tabs hero.Tables, ledger string) error {
	g, ok := tabs.(hero.Gainer)
	if !ok {
		return nil
	}
	qm, ok := g.ManaPerLevel(class)
	if !ok {
		return fmt.Errorf("class %q is not in charstats", class)
	}
	ql, _ := g.LifePerLevel(class)
	sv, _, err := c.State(ctx)
	if err != nil || sv.Mana.Max <= 0 || sv.Life.Max <= 0 {
		return fmt.Errorf("no mana or life read (%v)", err)
	}
	lf, err := os.OpenFile(ledger, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer lf.Close()
	enc := json.NewEncoder(lf)
	for _, st := range []struct {
		what         string
		maxID, curID int
		have, q      int
	}{{"mana", 9, 8, sv.Mana.Max, qm}, {"life", 7, 6, sv.Life.Max, ql}} {
		add := hero.LevelGain(s.Pre.Level, st.q)
		if add == 0 {
			continue
		}
		want := st.have + add
		for _, v := range []struct{ line, why string }{
			{fmt.Sprintf("debug stat %d %d", st.maxID, want*256), fmt.Sprintf("SETUP: maximum %s of clvl %d: %d plus %d a played level-up gives (charstats %s per level %d quarter points)", st.what, s.Pre.Level, st.have, add, st.what, st.q)},
			{fmt.Sprintf("debug stat %d %d", st.curID, want*256), fmt.Sprintf("SETUP: %s to full (%d of %d)", st.what, want, want)},
		} {
			l := ledgerLine{Time: time.Now().Format(time.RFC3339), Verb: v.line, Reason: v.why}
			rep, err := c.Do(ctx, v.line)
			if rep != nil {
				l.Reply = rep.Rest
			}
			_ = enc.Encode(l)
			if err != nil {
				return fmt.Errorf("%s: %w", v.line, err)
			}
		}
	}
	return nil
}

// runBasis records what the display label needs beyond the result itself (internal/scenario/runlabel.go): the effective
// equip policy (a measured run's bot decides gear unless the row sets resource.gearDecisions to 0), whether the seed is in
// a register and the state of the tree the runner came from. Git failures leave the tree not clean, never clean by guess.
func runBasis(s scenario.Scenario, r scenario.Run, dir string) *scenario.RunBasis {
	knobs := map[string]any{}
	for k, v := range s.Trigger.Knobs {
		knobs[k] = v
	}
	knobs = envKnobs(knobs, os.Getenv("D2SCEN_KNOBS"))
	st := gitRepoState(dir)
	// The register is read from the checkout the runner runs in (git root of dir), so a lab host with a real checkout
	// finds it. A mirror without .git (the Mac and Windows labs) carries MIRROR_FACTS.json from its dispatcher instead
	// (docs/process/run-labels.md); with neither there are no register bytes and the run is Unverified.
	var reg []byte
	clean, onMain, source, note := st.Root != "" && len(st.Dirty) == 0, st.OnMain, "git", ""
	switch {
	case st.Root != "":
		reg = scenario.ReadHeldOut(st.Root)
	default:
		if root := scenario.FindMirrorRoot(dir); root != "" {
			mb := scenario.ReadMirrorBasis(root)
			reg, clean, onMain, source, note = mb.Register, mb.TreeClean, mb.OnMain, "mirror", mb.Note
		}
	}
	return &scenario.RunBasis{
		GearDecisions:  scenario.KnobOn(knobs, scenario.KnobGearDecisions, true),
		GearScore:      scenario.KnobOn(knobs, scenario.KnobGearScore, false),
		SeedRegistered: scenario.SeedRegistered(reg, r.Seed),
		TreeClean:      clean,
		OnMain:         onMain,
		Source:         source,
		Note:           note,
	}
}

// writeEffectiveConfig resolves the row's effective configuration (internal/effcfg), writes the dump beside the result and
// returns its hash and path. It never fails the run: when it cannot resolve, the hash is empty and the path field says why.
func writeEffectiveConfig(s scenario.Scenario, r scenario.Run, dir, out string) (hash, dump string) {
	repo := dir
	for i := 0; i < 6; i++ {
		if _, err := os.Stat(filepath.Join(repo, "release", "fork-pins.json")); err == nil {
			break
		}
		repo = filepath.Join(repo, "..")
	}
	scs, err := scenario.LoadDir(dir)
	if err == nil {
		var c effcfg.Config
		if c, err = effcfg.Resolve(effcfg.Input{Mode: effcfg.ModeScenario, Row: s.ID, Class: r.Class, Repo: repo, Scenarios: scs}); err == nil {
			b, _ := json.MarshalIndent(c, "", " ")
			p := filepath.Join(out, strings.TrimSuffix(resultName(r), ".json")+".effcfg.json")
			if err = os.WriteFile(p, b, 0o644); err == nil {
				return c.Hash, p
			}
		}
	}
	return "", "unresolved: " + err.Error()
}

// applySaveEditFile applies pre.save_edit to <hero>.d2s in the save folder: the file is read, edited by
// scenario.ApplySaveEdit and replaced atomically, then one ledger line per write is appended. The ledger line comes
// first when the edit fails, so an attempt is visible too. No game is running: SaveExit has returned.
func applySaveEditFile(dir, hero string, su scenario.Setup, ledger string) error {
	if su.SaveEdit == nil {
		return nil
	}
	lf, err := os.OpenFile(ledger, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer lf.Close()
	enc := json.NewEncoder(lf)
	path := filepath.Join(dir, hero+".d2s")
	b, err := os.ReadFile(path)
	if err == nil {
		var out []byte
		if out, err = scenario.ApplySaveEdit(b, *su.SaveEdit); err == nil {
			tmp := path + ".saveedit.tmp"
			if err = os.WriteFile(tmp, out, 0o644); err == nil {
				err = os.Rename(tmp, path)
			}
		}
	}
	now := time.Now().Format(time.RFC3339)
	for _, l := range su.SaveEdit.Lines() {
		line := ledgerLine{Time: now, Verb: l, Reason: su.SaveEditReason}
		if err != nil {
			line.Reply = "FAILED: " + err.Error()
		}
		_ = enc.Encode(line)
	}
	return err
}
