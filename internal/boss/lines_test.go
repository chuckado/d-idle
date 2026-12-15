package boss

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// oldLiterals are the values the scripts carried as Go literals before card bossliterals (dumped from the scripts at
// origin/main 2026-12-07, V by the dump test of that card). The resolved data rows must equal them: the move to data
// changed no value.
var oldLiterals = map[string]Lines{
	"Andariel":               {ChickenPct: 12, DrinkPct: 50, EscapePct: 30, MinPotions: 3},
	"Baal":                   {ChickenPct: 12, DrinkPct: 50, EscapePct: 30, MinPotions: 5, RouteMinLifePct: 50},
	"Blood Raven":            {DrinkPct: 45, EscapePct: 25, MaxRetreats: 2, RetreatPct: 40},
	"Diablo":                 {ChickenPct: 12, DrinkPct: 50, EscapePct: 30, MinPotions: 5, RouteMinLifePct: 50},
	"Duriel":                 {ChickenPct: 12, DrinkPct: 50, EscapePct: 30},
	"Eldritch the Rectifier": {ChickenPct: 12, DrinkPct: 50, EscapePct: 30, MinPotions: 3},
	"Hephasto the Armorer":   {ChickenPct: 12, DrinkPct: 50, EscapePct: 30, MinPotions: 3},
	"High Council":           {ChickenPct: 12, DrinkPct: 50, EscapePct: 30, MinPotions: 3},
	"High Council 2":         {ChickenPct: 12, DrinkPct: 50, EscapePct: 30, MinPotions: 3},
	"High Council 3":         {ChickenPct: 12, DrinkPct: 50, EscapePct: 30, MinPotions: 3},
	"Izual":                  {ChickenPct: 12, DrinkPct: 50, EscapePct: 30, MinPotions: 4, RouteMinLifePct: 50},
	"Korlic":                 {ChickenPct: 12, DrinkPct: 55, EscapePct: 25, MinPotions: 6, RouteMinLifePct: 60},
	"Madawc":                 {ChickenPct: 12, DrinkPct: 55, EscapePct: 25, MinPotions: 6, RouteMinLifePct: 60},
	"Mephisto":               {ChickenPct: 12, DrinkPct: 50, EscapePct: 30, MinPotions: 4, RouteMinLifePct: 50},
	"Nihlathak":              {ChickenPct: 12, DrinkPct: 50, EscapePct: 30, MinPotions: 4, RouteMinLifePct: 50},
	"Pindleskin":             {ChickenPct: 12, DrinkPct: 50, EscapePct: 30, MinPotions: 3},
	"Radament":               {DrinkPct: 45, EscapePct: 25},
	"Shenk the Overseer":     {ChickenPct: 12, DrinkPct: 50, EscapePct: 30, MinPotions: 3},
	"Talic":                  {ChickenPct: 12, DrinkPct: 55, EscapePct: 25, MinPotions: 6, RouteMinLifePct: 60},
	"The Countess":           {DrinkPct: 40, EscapePct: 25, MinPotions: 2, RouteMinLifePct: 40},
	"The Smith":              {DrinkPct: 45, EscapePct: 25, MinPotions: 1},
	"The Summoner":           {DrinkPct: 45, EscapePct: 25},
}

func allScripts() map[string]*Script {
	all := map[string]*Script{}
	for _, m := range []map[string]*Script{All(), AllActs(), FarmScripts(), Act1(), Act2(), Act3(), Act4(), Act5()} {
		for _, s := range m {
			all[s.Name] = s
		}
	}
	for _, c := range []int{ClassTalic, ClassMadawc, ClassKorlic} {
		s := ancientByClass(c)
		all[s.Name] = s
	}
	return all
}

func TestScriptLinesEqualOldLiterals(t *testing.T) {
	all := allScripts()
	if len(all) != len(oldLiterals) {
		t.Fatalf("%d scripts, %d golden rows", len(all), len(oldLiterals))
	}
	for name, want := range oldLiterals {
		s := all[name]
		if s == nil {
			t.Errorf("no script %q", name)
			continue
		}
		got := Lines{s.EscapePct, s.ChickenPct, s.DrinkPct, s.RetreatPct, s.MaxRetreats, s.MinPotions, s.RouteMinLifePct}
		if got != want {
			t.Errorf("%s: script lines %+v, want the old literals %+v", name, got, want)
		}
		if row, err := ScriptLines(name); err != nil || row != want {
			t.Errorf("%s: data row %+v err %v, want %+v", name, row, err, want)
		}
	}
	if _, err := ScriptLines("No Such Boss"); err == nil {
		t.Error("an unknown script name must be an error, not a default row")
	}
}

// The wave loop took 50 and 12 as literals; they now come from Baal's row.
func TestWaveDefaultsFromBaalRow(t *testing.T) {
	o := (WaveOpts{}).withDefaults()
	if o.DrinkPct != 50 || o.ChickenPct != 12 {
		t.Errorf("wave defaults drink %d chicken %d, want 50 and 12", o.DrinkPct, o.ChickenPct)
	}
}

// The class rows of encounters.json (data already) stay what they were for the two reference builds.
func TestEncounterRowsPaladinSorceress(t *testing.T) {
	type row struct{ chicken, retreat, crowdRetreat, pullMinPct, pullMinPotions int }
	for _, tc := range []struct {
		hero Hero
		want row
	}{
		{Hero{Class: "paladin", Melee: true}, row{10, 45, 45, 80, 6}},
		{Hero{Class: "sorceress"}, row{10, 40, 45, 0, 6}},
	} {
		e, ok, err := pickEncounter("Andariel", tc.hero)
		if err != nil || !ok {
			t.Fatalf("%s: ok=%v err=%v", tc.hero.Class, ok, err)
		}
		got := row{e.ChickenPct, e.RetreatPct, e.CrowdRetreatPct, e.PullMinPct, e.PullMinPotions}
		if got != tc.want {
			t.Errorf("%s: %+v, want %+v", tc.hero.Class, got, tc.want)
		}
	}
}

// No boss script may carry a chicken, retreat, drink, escape or potion-floor number as a Go literal again (ADR 0035):
// the values live in scriptlines.json and encounters.json.
func TestNoSafetyLiteralsInBossCode(t *testing.T) {
	bad := regexp.MustCompile(`\b(ChickenPct|EscapePct|DrinkPct|RetreatPct|MaxRetreats|MinPotions|RouteMinLifePct|PullMinPct|PullMinPotions)\s*(:|=)\s*[0-9]`)
	files, _ := filepath.Glob("*.go")
	more, _ := filepath.Glob("../../cmd/d2bot/boss*.go")
	for _, f := range append(files, more...) {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			if c := strings.Index(line, "//"); c >= 0 {
				line = line[:c]
			}
			if bad.MatchString(line) {
				t.Errorf("%s:%d: safety line as a literal, move it to scriptlines.json: %s", f, i+1, strings.TrimSpace(line))
			}
		}
	}
}
