package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/scenario"
)

func gitIn(t *testing.T, dir string, a ...string) {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, a...)...)
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", a, err, out)
	}
}

// A repo with one commit that origin/main points at: every guard holds; a dirty file, a new commit and a scratch dir each
// fail one.
func TestOfficialGuardOnARealRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q")
	scen := filepath.Join(repo, "scen")
	if err := os.MkdirAll(scen, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scen, "official.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-qm", "one")
	gitIn(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	if p := scenario.OfficialGuard(scen, gitRepoState(scen)); len(p) != 0 {
		t.Fatalf("clean and on main: %v", p)
	}
	scratch := t.TempDir()
	if p := scenario.OfficialGuard(scratch, gitRepoState(scen)); len(p) != 1 || !strings.Contains(p[0], "outside the repo") {
		t.Errorf("scratch dir: %v", p)
	}
	if err := os.WriteFile(filepath.Join(scen, "new.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if p := scenario.OfficialGuard(scen, gitRepoState(scen)); len(p) != 1 || !strings.Contains(p[0], "dirty") {
		t.Errorf("an untracked file: %v", p)
	}
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-qm", "two")
	if p := scenario.OfficialGuard(scen, gitRepoState(scen)); len(p) != 1 || !strings.Contains(p[0], "not on origin/main") {
		t.Errorf("a commit ahead of origin/main: %v", p)
	}
}

// run refuses an official row from a directory outside the repo (a copy of official.json in a scratch dir), before it plans
// anything; the override turns the refusal into an EXPLORATORY label.
func TestRunRefusesOfficialRowFromScratchDir(t *testing.T) {
	scratch := t.TempDir()
	b, err := os.ReadFile("../../tools/provingground/scenarios/official.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scratch, "official.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err = cmdRun([]string{"-dir", scratch, "-id", "official.paladin-andariel-t10", "-seed", "1001", "-dry-run", "-out", t.TempDir()}, &out)
	if err == nil || !strings.Contains(err.Error(), "official row refused") || !strings.Contains(err.Error(), "-exploratory-override") {
		t.Fatalf("scratch dir: %v", err)
	}
	t.Setenv(envOverride, "") // the flag, not the environment
	out.Reset()
	if err := cmdRun([]string{"-dir", scratch, "-id", "official.paladin-andariel-t10", "-seed", "1001", "-dry-run", "-exploratory-override", "-out", t.TempDir()}, &out); err != nil {
		t.Fatalf("override: %v", err)
	}
	if !strings.Contains(out.String(), "DRY RUN") {
		t.Errorf("dry run output: %s", out.String())
	}
	os.Unsetenv(envOverride)
}

func TestFinishOfficialRecord(t *testing.T) {
	row := scenario.Scenario{ID: "official.x", Budget: scenario.Budget{StopOn: scenario.StopOnBossKilled}}
	t.Setenv("D2D_ENGINE_COMMIT", "abc123")
	t.Setenv("D2D_DATA_VERSION", "1.14d")
	mk := func(status string) scenario.Result {
		return scenario.Result{Status: status, Tags: []string{scenario.SetupEquipped, "gear_tier=Paladin/T10"}, Run: scenario.Run{Class: "Paladin", Seed: 1001},
			Prov: &scenario.Provenance{BotSHA256: "b", BotCommit: "bc", D2DSHA256: "d", Pace: 12.5, Parallel: 1}}
	}
	ol := officialLabel{Label: scenario.LabelOfficial, Register: scenario.SeedHeldOut, State: scenario.RepoState{Head: "head", OnMain: true}}
	for status, spent := range map[string]bool{scenario.Green: true, scenario.Red: true, scenario.Void: false, scenario.Blocked: false} {
		r := mk(status)
		finishOfficial(&r, row, ol, 1.5)
		o := r.Official
		if o == nil || o.Verdict != status || o.SeedSpent != spent || o.Label != scenario.LabelOfficial {
			t.Errorf("%s: %+v", status, o)
		}
		if o.CodeCommit != "head" || !o.CodeOnMain || o.BotSHA256 != "b" || o.D2DSHA256 != "d" || o.EngineCommit != "abc123" ||
			o.GameData != "1.14d" || o.Speedup != 12.5 || o.LoadStart != 1.5 || !strings.HasPrefix(o.Kit, "Paladin/T10@") || o.RowSHA256 == "" {
			t.Errorf("%s record: %+v", status, o)
		}
	}
	// a record that cannot name the build is not a certification
	t.Setenv("D2D_ENGINE_COMMIT", "")
	r := mk(scenario.Green)
	finishOfficial(&r, row, ol, 0)
	if r.Official.Label != scenario.LabelExploratory || !strings.Contains(r.Official.Why, "engine_commit") {
		t.Errorf("missing engine commit: %+v", r.Official)
	}
}

func TestFinishOfficialNonOfficialRow(t *testing.T) {
	row := scenario.Scenario{ID: "level.fresh-x", Budget: scenario.Budget{StopOn: scenario.StopOnBossKilled}}
	r := scenario.Result{Status: scenario.Green, Basis: &scenario.RunBasis{OnMain: true}}
	finishOfficial(&r, row, officialLabel{}, 0)
	o := r.Official
	if o.Label != "" || !o.CodeOnMain || !strings.Contains(o.Why, "ledger run_label") {
		t.Errorf("non-official row: %+v", o)
	}
	if scenario.OfficialAxis(r) != "" {
		t.Errorf("a non-official row has no official axis: %q", scenario.OfficialAxis(r))
	}
	r2 := scenario.Result{Status: scenario.Green, Basis: &scenario.RunBasis{OnMain: false}}
	finishOfficial(&r2, row, officialLabel{}, 0)
	if r2.Official.CodeOnMain {
		t.Errorf("off-main basis must stay false: %+v", r2.Official)
	}
}

func ks(boss string) *killStop { return newKillStop(boss, 90) }

func TestKillStopVirtualGrace(t *testing.T) {
	k, t0 := ks("Andariel"), time.Unix(1000, 0)
	feed := func(l string, dt time.Duration) bool { return k.Feed([]byte(l), t0.Add(dt)) }
	if feed(`{"msg":"tick","vtMs":1000000}`, 0) || feed(`{"msg":"combat kill","monster":"Fallen","vtMs":1010000}`, time.Second) {
		t.Fatal("another monster's kill does not stop the run")
	}
	if feed(`{"msg":"combat kill","monster":"Andariel","vtMs":1020000}`, 2*time.Second) {
		t.Fatal("the kill line itself does not stop")
	}
	if feed(`{"msg":"tick","vtMs":1089000}`, 3*time.Second) {
		t.Fatal("89 virtual seconds is inside the grace")
	}
	if !feed(`{"msg":"tick","vtMs":1110000}`, 4*time.Second) {
		t.Fatal("90 virtual seconds after the kill stops the run")
	}
	if feed(`{"msg":"tick","vtMs":1200000}`, 5*time.Second) {
		t.Fatal("it fires once")
	}
}

func TestKillStopWallFallbackAndNoKill(t *testing.T) {
	k, t0 := ks("andariel"), time.Unix(1000, 0)
	for i := 0; i < 5; i++ {
		if k.Feed([]byte(`{"msg":"tick","vtMs":5}`), t0.Add(time.Duration(i)*time.Hour)) {
			t.Fatal("no kill, no stop, however long")
		}
	}
	if k.due(t0.Add(100 * time.Hour)) {
		t.Fatal("due without a kill")
	}
	k.Feed([]byte(`{"msg":"combat kill","monster":"Andariel"}`), t0) // no vtMs line at all: the wall fallback
	if k.due(t0.Add(269 * time.Second)) {
		t.Fatal("before 3 x the grace in wall seconds")
	}
	if !k.due(t0.Add(270 * time.Second)) {
		t.Fatal("the wall fallback fires")
	}
}

func TestKillWatchTailsTheLog(t *testing.T) {
	trace := filepath.Join(t.TempDir(), "x.bot.log")
	if err := os.WriteFile(trace, []byte(`{"msg":"tick","vtMs":1000}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stopped := make(chan struct{}, 1)
	w := newKillWatch(trace, newKillStop("Andariel", 1), func() { stopped <- struct{}{} })
	w.Poll()
	f, _ := os.OpenFile(trace, os.O_APPEND|os.O_WRONLY, 0o644)
	_, _ = f.WriteString(`{"msg":"combat kill","monster":"Andariel","vtMs":2000}` + "\n" + `{"msg":"tick","vtMs":3500}` + "\n")
	f.Close()
	w.Poll()
	select {
	case <-stopped:
	default:
		t.Fatal("the watcher did not stop the bot")
	}
	if !w.Fired() {
		t.Error("Fired")
	}
}

type fakeEntry struct {
	st     d2dctl.State
	lines  []string
	failDo error
	stick  bool // the purse write has no effect
}

func (f *fakeEntry) Do(_ context.Context, line string) (*d2dctl.Reply, error) {
	f.lines = append(f.lines, line)
	if f.failDo != nil {
		return nil, f.failDo
	}
	if !f.stick {
		var n int
		for _, c := range line[len("debug stat 14 "):] {
			n = n*10 + int(c-'0')
		}
		f.st.Gold = n
	}
	return &d2dctl.Reply{}, nil
}
func (f *fakeEntry) State(context.Context) (d2dctl.State, *d2dctl.Reply, error) {
	return f.st, nil, nil
}

func entryPlan(t *testing.T, class, tier string) *scenario.GearPlan {
	t.Helper()
	gt, label, err := scenario.ResolveGearTier(class+"/"+tier, class)
	if err != nil {
		t.Fatal(err)
	}
	return &scenario.GearPlan{Label: label, Tier: gt, Entry: gt.Entry}
}

func state(level, gold int, merc string) d2dctl.State {
	st := d2dctl.State{Level: level, Gold: gold}
	st.M = map[string]string{"merc": merc}
	return st
}

func TestApplyEntryStateBothClasses(t *testing.T) {
	for class, tier := range map[string]string{"Paladin": "T10", "Sorceress": "T18"} {
		plan := entryPlan(t, class, tier)
		e := plan.Entry
		ledger := filepath.Join(t.TempDir(), "setup-ledger.jsonl")
		g := &fakeEntry{st: state(e.Clvl, e.GoldMax*90, "5,5:RG")}
		rec, why := applyEntryState(context.Background(), g, plan, g.st, ledger)
		if why != "" || rec.GoldBefore != e.GoldMax*90 || rec.GoldAfter != e.GoldMax || rec.Clvl != e.Clvl || !rec.Merc {
			t.Fatalf("%s: %q %+v", class, why, rec)
		}
		if len(g.lines) != 1 || !strings.HasPrefix(g.lines[0], "debug stat 14 ") {
			t.Errorf("%s verbs: %v", class, g.lines)
		}
		b, _ := os.ReadFile(ledger)
		if !strings.Contains(string(b), "entry state of "+plan.Label) {
			t.Errorf("%s: the write is ledgered with its reason: %s", class, b)
		}
		// a poor clone is not topped up
		g = &fakeEntry{st: state(e.Clvl, 10, "5,5:RG")}
		if rec, why := applyEntryState(context.Background(), g, plan, g.st, ledger); why != "" || rec.GoldAfter != 10 || len(g.lines) != 0 {
			t.Errorf("%s poor clone: %q %+v %v", class, why, rec, g.lines)
		}
		// too high a level: refused, nothing written
		g = &fakeEntry{st: state(e.Clvl+e.ClvlMargin+3, e.GoldMax*90, "5,5:RG")}
		if _, why := applyEntryState(context.Background(), g, plan, g.st, ledger); !strings.Contains(why, "above the gate") || len(g.lines) != 0 {
			t.Errorf("%s level: %q %v", class, why, g.lines)
		}
		// no merc
		g = &fakeEntry{st: state(e.Clvl, 1, "-")}
		if _, why := applyEntryState(context.Background(), g, plan, g.st, ledger); !strings.Contains(why, "no merc") {
			t.Errorf("%s merc: %q", class, why)
		}
		// the write does not take, or fails
		g = &fakeEntry{st: state(e.Clvl, e.GoldMax*90, "x:RG"), stick: true}
		if _, why := applyEntryState(context.Background(), g, plan, g.st, ledger); !strings.Contains(why, "still above gold_max") {
			t.Errorf("%s stuck purse: %q", class, why)
		}
		g = &fakeEntry{st: state(e.Clvl, e.GoldMax*90, "x:RG"), failDo: errors.New("refused")}
		if _, why := applyEntryState(context.Background(), g, plan, g.st, ledger); !strings.Contains(why, "write failed") {
			t.Errorf("%s failed write: %q", class, why)
		}
	}
}

func TestPreflightReason(t *testing.T) {
	zero := 0
	hs := &scenario.HeroSet{Key: "k", ForBoss: "Andariel", QuestWords: map[string]uint16{"6": 0}, Clvl: 15, Gold: &zero, Stats: map[string]int{"str": 1}, Merc: &zero, SourceRun: "r"}
	row := scenario.Scenario{ID: "official.x", Assert: []scenario.Assert{{Kind: scenario.ABossKilled, Code: "Andariel"}}}
	if why := preflightReason(row, hs, map[int]uint16{6: 0}); why != "" {
		t.Errorf("fresh target: %q", why)
	}
	why := preflightReason(row, hs, map[int]uint16{6: 1})
	if !strings.HasPrefix(why, preflightPrefix) || !strings.Contains(why, "target already done in the clone") {
		t.Errorf("done target: %q", why)
	}
	if why := preflightReason(row, &scenario.HeroSet{Key: "k"}, map[int]uint16{}); !strings.Contains(why, "no recorded") {
		t.Errorf("incomplete recipe: %q", why)
	}
	if why := preflightReason(row, hs, nil); !strings.Contains(why, "could not be read") {
		t.Errorf("unread words: %q", why)
	}
	plain := scenario.Scenario{ID: "loadout.x", Assert: []scenario.Assert{{Kind: scenario.ABossKilled, Code: "Nobody"}}}
	if why := preflightReason(plain, nil, map[int]uint16{}); why != "" {
		t.Errorf("an unknown boss only stops an official row: %q", why)
	}
	// BLOCKED carries the preflight cause so it is never turned into VOID, and the seed stays fresh
	r := blockedCause(preflightReason(row, hs, map[int]uint16{6: 1}))
	if r.Status != scenario.Blocked || r.Cause != scenario.CausePreflight || strings.HasPrefix(r.Reason, preflightPrefix) {
		t.Errorf("%+v", r)
	}
	if c := scenario.ClassifyMeasured(r, scenario.Scenario{ID: "official.x", Budget: scenario.Budget{StopOn: scenario.StopOnBossKilled}, Assert: row.Assert}, nil); c.Status != scenario.Blocked {
		t.Errorf("preflight stays BLOCKED: %s", c.Status)
	}
}

func TestStopResultCauses(t *testing.T) {
	tr := filepath.Join(t.TempDir(), "x.bot.log")
	if err := os.WriteFile(tr, []byte(`{"msg":"pace","virtual":60000000000}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	row := scenario.Scenario{ID: "official.x", Budget: scenario.Budget{StopOn: scenario.StopOnBossKilled}, Assert: []scenario.Assert{{Kind: scenario.ABossKilled, Code: "Andariel"}}}
	sig, cancel := context.WithCancel(context.Background())
	cancel()
	res := stopResult(sig, sig, tr, 0, scenario.Result{}) // SIGTERM to the runner, at game minute 1
	if res.Cause != scenario.CauseSignal || res.VirtualMin != 1 {
		t.Fatalf("%+v", res)
	}
	if c := scenario.ClassifyMeasured(res, row, nil); c.Status != scenario.Void || !strings.Contains(c.Reason, "game minute 1") {
		t.Errorf("SIGTERM at game minute 1: %s %s", c.Status, c.Reason)
	}
	run, stop := context.WithTimeout(context.Background(), time.Nanosecond)
	defer stop()
	<-run.Done()
	res = stopResult(run, context.Background(), tr, 0, scenario.Result{})
	if res.Cause != scenario.CauseWallCap {
		t.Errorf("wall cap: %+v", res)
	}
	if c := scenario.ClassifyMeasured(res, row, nil); c.Status != scenario.Void {
		t.Errorf("wall cap: %s", c.Status)
	}
}

func TestWitnessCommand(t *testing.T) {
	var out bytes.Buffer
	if err := cmdWitness([]string{"-dir", "../../tools/provingground/scenarios"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "rows without one:") || !strings.Contains(out.String(), "report-only") {
		t.Errorf("%s", out.String())
	}
}

// The label basis reads the seed register from the git root of the checkout the runner runs in (the lab host too): a
// listed seed registers, an unlisted four-digit seed does not, and a tree with no git root registers nothing.
func TestRunBasisSeedRegisterFromCheckout(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q")
	sd := filepath.Join(repo, "data", "seeds")
	if err := os.MkdirAll(filepath.Join(sd, "heldout.d"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(sd, "heldout.json"), []byte(`{"seeds":[101]}`), 0o644)
	os.WriteFile(filepath.Join(sd, "heldout.d", "x.json"), []byte(`{"x":{"seeds":{"Paladin":[4000],"Sorceress":[4100]}}}`), 0o644)
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-qm", "one")
	gitIn(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	for seed, want := range map[int64]bool{101: true, 4000: true, 4100: true, 4001: false, 1500: false} {
		b := runBasis(scenario.Scenario{}, scenario.Run{Seed: seed}, repo)
		if b.SeedRegistered != want || !b.TreeClean || !b.OnMain {
			t.Errorf("seed %d: %+v", seed, b)
		}
	}
	bare := t.TempDir() // a rsync mirror without .git
	if b := runBasis(scenario.Scenario{}, scenario.Run{Seed: 101}, bare); b.SeedRegistered || b.TreeClean {
		t.Errorf("no git root: %+v", b)
	}
}

func TestKillStopCountsKilltime(t *testing.T) {
	k, t0 := ks("Andariel"), time.Unix(1000, 0)
	k.Feed([]byte(`{"msg":"killtime","monster":"Duriel","vtMs":1000}`), t0)
	if k.killed {
		t.Fatal("another monster's killtime does not count")
	}
	k.Feed([]byte(`{"msg":"killtime","monster":"Andariel","vtMs":2000}`), t0)
	if !k.killed {
		t.Fatal("a minion or merc kill (killtime only) starts the grace")
	}
}

// A minion class's official row must declare read.minions (the d2d is started with --read-combat only then): without it the
// army census falls back to the snapshot, the upkeep reads no minion alive and the hero fights alone (card necroofficial,
// seeds 9763-9771 read RED 0 of 9). Checked for every shipped official row of any class, from the combat profile, no class names.
func TestOfficialRowsDeclareReadMinionsFromTheProfile(t *testing.T) {
	scs, err := scenario.LoadDir("../../tools/provingground/scenarios")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, sc := range scs {
		if !strings.HasPrefix(sc.ID, "official.") {
			continue
		}
		for _, class := range sc.Matrix.Classes {
			want, err := arenaNeeds(class, sc.Trigger.Build)
			if err != nil {
				t.Fatalf("%s: %v", sc.ID, err)
			}
			seen[class] = true
			if got := slices.Contains(sc.Needs, d2dctl.CapReadMinions); got != (len(want) > 0) {
				t.Errorf("%s (%s): needs read.minions = %v, the combat profile says %v", sc.ID, class, got, len(want) > 0)
			}
		}
	}
	if !seen["Necromancer"] || !seen["Sorceress"] {
		t.Errorf("the check must cover a minion class and a plain caster, saw %v", seen)
	}
}
