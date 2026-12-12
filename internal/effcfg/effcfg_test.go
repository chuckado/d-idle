package effcfg

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/scenario"
)

var update = flag.Bool("update", false, "rewrite testdata golden files")

const repo = "../.." // repository root from internal/effcfg

func appConfig(t *testing.T) Config {
	t.Helper()
	c, err := Resolve(Input{Mode: ModeApp, Repo: repo, Getenv: func(string) string { return "" }})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// The app config satisfies every feature of release/features.json (the release gate of docs/process/effective-config.md).
func TestAppConfigSatisfiesFeatures(t *testing.T) {
	f, err := LoadFeatures(filepath.Join(repo, "release", "features.json"))
	if err != nil {
		t.Fatal(err)
	}
	if bad := f.Check(appConfig(t)); len(bad) > 0 {
		t.Fatalf("the app preset does not deliver the advertised features:\n%s", strings.Join(bad, "\n"))
	}
}

// A miss names the feature and the missing knob or flag; the checker fails closed on empty or hollow input.
func TestCheckNamesTheMiss(t *testing.T) {
	f, err := LoadFeatures(filepath.Join(repo, "release", "features.json"))
	if err != nil {
		t.Fatal(err)
	}
	c := appConfig(t)
	c.Knobs["loot.vaultRevealGold"] = KnobValue{Value: 0, Source: SrcDefault}
	c.Engine.Argv = []string{"--toggle", "x", "--item-verbs", "--lab-verbs"}
	c.Knobs["respec.planSwitch"] = KnobValue{Value: 1, Source: SrcDIdle}
	bad := strings.Join(f.Check(c), "\n")
	for _, want := range []string{
		`feature "gold-reveal-identify": knob loot.vaultRevealGold is 0`,
		`feature "gold-reveal-identify": d2d flag --vault-pay is missing`,
		`feature "combat-reads": d2d flag --read-combat is missing`,
		`--lab-verbs, which is never shipped`,
	} {
		if !strings.Contains(bad, want) {
			t.Errorf("missing message %q in:\n%s", want, bad)
		}
	}
	c = appConfig(t)
	c.Knobs["no.such.knob"] = KnobValue{}
	delete(c.Knobs, "quests.autoAll")
	if bad := strings.Join(f.Check(c), "\n"); !strings.Contains(bad, "knob quests.autoAll does not exist") {
		t.Errorf("a vanished knob must fail, got:\n%s", bad)
	}
	// An unlock feature fails when the app config already has it on (it must be locked by default), and names a stale catalog.
	c = appConfig(t)
	c.Knobs["resource.gearDecisions"] = KnobValue{Value: 1, Source: SrcDIdle}
	if bad := strings.Join(f.Check(c), "\n"); !strings.Contains(bad, `feature "gear-decisions": knob resource.gearDecisions is already 1`) {
		t.Errorf("an unlock that is on by default must fail, got:\n%s", bad)
	}
	if got := f.Check(Config{Mode: ModeLab}); len(got) != 1 {
		t.Errorf("features are asserted against the app only, got %v", got)
	}
}

func TestOffItemsFailWhenSwitchedOn(t *testing.T) {
	f, err := LoadFeatures(filepath.Join(repo, "release", "features.json"))
	if err != nil {
		t.Fatal(err)
	}
	c := appConfig(t)
	c.Engine.Argv = append(c.Engine.Argv, "--respec-gold")
	bad := strings.Join(f.Check(c), "\n")
	if !strings.Contains(bad, `feature "respec-gold-half": must stay off`) {
		t.Errorf("an off item switched on must fail, got:\n%s", bad)
	}
}

func TestFeaturesFileFailsClosed(t *testing.T) {
	dir := t.TempDir()
	write := func(s string) string {
		p := filepath.Join(dir, "f.json")
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	for name, body := range map[string]string{
		"empty list":      `{"schema":1,"features":[]}`,
		"no requirement":  `{"schema":1,"features":[{"id":"a","title":"A"}]}`,
		"unknown field":   `{"schema":1,"features":[{"id":"a","title":"A","knob":{"x":1}}]}`,
		"duplicate":       `{"schema":1,"features":[{"id":"a","title":"A","flags":["--x"]},{"id":"a","title":"B","flags":["--y"]}]}`,
		"off without why": `{"schema":1,"features":[{"id":"a","title":"A","flags":["--x"]}],"off":[{"id":"o","title":"O","knobs":{"x":0}}]}`,
		"wrong schema":    `{"schema":9,"features":[{"id":"a","title":"A","flags":["--x"]}]}`,
		"missing file":    "",
	} {
		p := write(body)
		if name == "missing file" {
			p = filepath.Join(dir, "none.json")
		}
		if _, err := LoadFeatures(p); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	f := Features{Schema: 1, Features: []Feature{{ID: "a", Title: "A", Caps: []string{"vault.paygold"}}}}
	if got := f.CheckCaps(nil); len(got) != 1 || !strings.Contains(got[0], "fail closed") {
		t.Errorf("no caps must fail closed: %v", got)
	}
	if got := f.CheckCaps([]string{"item.full"}); len(got) != 1 || !strings.Contains(got[0], "vault.paygold") {
		t.Errorf("missing cap must be named: %v", got)
	}
	if got := f.CheckCaps([]string{"vault.paygold"}); len(got) != 0 {
		t.Errorf("cap present: %v", got)
	}
}

// The hash covers the whole config and a changed dump no longer verifies.
func TestHashBindsTheConfig(t *testing.T) {
	a, b := appConfig(t), appConfig(t)
	if a.Hash == "" || a.Hash != b.Hash || !a.Verify() {
		t.Fatalf("hash not stable: %q %q", a.Hash, b.Hash)
	}
	b.Knobs["loot.vaultEquip"] = KnobValue{Value: 0, Source: SrcDefault}
	if b.Verify() {
		t.Error("an edited dump must not verify")
	}
	b.Hash = b.hash()
	if b.Hash == a.Hash {
		t.Error("a knob change must change the hash")
	}
	lab, err := Resolve(Input{Mode: ModeLab, Repo: repo, Getenv: func(string) string { return "" }})
	if err != nil {
		t.Fatal(err)
	}
	if lab.Hash == a.Hash {
		t.Error("lab and app configs must not hash equal")
	}
	var round Config
	raw, _ := json.Marshal(a)
	if err := json.Unmarshal(raw, &round); err != nil || !round.Verify() {
		t.Errorf("a dump read back must verify: %v", err)
	}
}

// The lab default is unchanged: only the measured-run policy sits over the code defaults, the engine runs lockstep and no
// app preset leaks in. Compared with testdata/lab-default.golden.json; regenerate with -update only on purpose.
func TestLabDefaultGolden(t *testing.T) {
	c, err := Resolve(Input{Mode: ModeLab, Repo: repo, Getenv: func(string) string { return "" }})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := json.MarshalIndent(struct {
		Argv      []string             `json:"argv"`
		Overrides map[string]KnobValue `json:"overrides"`
		Env       map[string]string    `json:"env"`
		Overlay   bool                 `json:"overlay"`
	}{c.Engine.Argv, c.Overrides(), c.Env, c.Overlay}, "", "  ")
	p := filepath.Join("testdata", "lab-default.golden.json")
	if *update {
		if err := os.WriteFile(p, append(got, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(want)) != string(got) {
		t.Errorf("lab default changed; if intended run go test ./internal/effcfg -update\nwant:\n%s\ngot:\n%s", want, got)
	}
}

// Scenario rows of two classes resolve; the row's knobs and needs show up, the measured-run policy sits under them.
func TestScenarioRowsTwoClasses(t *testing.T) {
	scs, err := scenario.LoadDir(filepath.Join(repo, "tools", "provingground", "scenarios"))
	if err != nil {
		t.Fatal(err)
	}
	get := func(string) string { return "" }
	for _, class := range []string{"Sorceress", "Paladin"} {
		c, err := Resolve(Input{Mode: ModeScenario, Row: "vault.reveal-gold", Class: class, Repo: repo, Scenarios: scs, Getenv: get})
		if err != nil {
			t.Fatalf("%s: %v", class, err)
		}
		if k := c.Knobs["loot.vaultRevealGold"]; k.Value != 1 || k.Source != SrcRow {
			t.Errorf("%s: row knob = %+v", class, k)
		}
		if k := c.Knobs["resource.gearDecisions"]; k.Value != 1 || k.Source != SrcMeasured {
			t.Errorf("%s: measured policy = %+v", class, k)
		}
		if got := strings.Join(c.Engine.Argv, " "); got != "--vault-verbs --vault-pay" {
			t.Errorf("%s: bot argv %q", class, got)
		}
		if !strings.Contains(strings.Join(c.Engine.CapsExpected, ","), "vault.paygold") {
			t.Errorf("%s: caps %v", class, c.Engine.CapsExpected)
		}
	}
	if _, err := Resolve(Input{Mode: ModeScenario, Row: "no.such.row", Repo: repo, Scenarios: scs}); err == nil {
		t.Error("an unknown row must fail")
	}
	if _, err := Resolve(Input{Mode: "bogus", Repo: repo}); err == nil {
		t.Error("an unknown mode must fail")
	}
	// D2SCEN_KNOBS is a layer of its own.
	c, err := Resolve(Input{Mode: ModeLab, Repo: repo, Getenv: func(k string) string {
		if k == "D2SCEN_KNOBS" {
			return "loot.vaultKeep=0"
		}
		return ""
	}})
	if err != nil || c.Knobs["loot.vaultKeep"].Source != SrcEnvKnobs {
		t.Errorf("env knob layer: %v %+v", err, c.Knobs["loot.vaultKeep"])
	}
}

func TestResolveFailsClosedOnMissingPin(t *testing.T) {
	if _, err := Resolve(Input{Mode: ModeApp, Repo: t.TempDir()}); err == nil {
		t.Error("no release/fork-pins.json must be an error")
	}
	if _, err := Resolve(Input{Mode: ModeApp, Repo: repo, ConfigFile: filepath.Join(t.TempDir(), "none.json")}); err == nil {
		t.Error("a named config file that cannot be read must be an error")
	}
}

// The app dump lists the earned automations as locked by default, with every knob at its locked value; the lab dump has none.
func TestAppDumpShowsLockedAutomations(t *testing.T) {
	c := appConfig(t)
	if len(c.Unlocks) != 4 {
		t.Fatalf("unlocks: %+v", c.Unlocks)
	}
	for _, u := range c.Unlocks {
		if !u.LockedByDefault || u.Unlock == "" {
			t.Errorf("%+v", u)
		}
		for k, on := range u.Knobs {
			if got := c.Knobs[k]; got.Value == on {
				t.Errorf("%s: knob %s is already %v in the app config", u.ID, k, on)
			}
		}
	}
	lab, err := Resolve(Input{Mode: ModeLab, Repo: repo, Getenv: func(string) string { return "" }})
	if err != nil {
		t.Fatal(err)
	}
	if len(lab.Unlocks) != 0 {
		t.Errorf("lab lists unlocks: %+v", lab.Unlocks)
	}
}

func TestResolveStateLayersSavedTuning(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tuning.json"), []byte(`{"version":1,"data":{"overrides":{"loot.vaultRevealGold":0}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	base, err := Resolve(Input{Mode: ModeApp, Repo: "../.."})
	if err != nil {
		t.Fatal(err)
	}
	c, err := Resolve(Input{Mode: ModeApp, Repo: "../..", StateDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	k := c.Knobs["loot.vaultRevealGold"]
	if k.Value != 0 || k.Source != SrcDash || base.Knobs["loot.vaultKeep"] != c.Knobs["loot.vaultKeep"] {
		t.Fatalf("%+v vs %+v", k, base.Knobs["loot.vaultRevealGold"])
	}
}
