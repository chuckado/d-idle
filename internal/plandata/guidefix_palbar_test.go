package plandata_test

import (
	"encoding/json"
	"testing"

	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/plandata"
)

// skillsAt returns the cumulative points per skill after the rows up to and including clvl.
func skillsAt(t *testing.T, name string, clvl int) map[string]int {
	t.Helper()
	b, err := leveler.LoadBuild(name, "")
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]int{}
	for _, r := range b.Rows {
		if r.Clvl > clvl {
			break
		}
		for _, s := range r.Skills {
			have[s.Skill] += s.Points
		}
	}
	return have
}

// guidefix-pal-bar (user decision 2026-11-30): Concentration comes right after the first Hammers (Maxroll and Icy Veins
// cast Hammers only with it up); the Hammer total at clvl 30 is 11 level points plus the 2 Izual points. S, not verified live.
func TestPaladinV2ConcentrationWithHammer(t *testing.T) {
	for clvl, want := range map[int]map[string]int{
		18: {"Blessed Hammer": 1, "Blessed Aim": 0, "Concentration": 0},
		19: {"Blessed Hammer": 1, "Blessed Aim": 1, "Concentration": 0},
		20: {"Blessed Hammer": 1, "Blessed Aim": 1, "Concentration": 1},
		30: {"Blessed Hammer": 13, "Blessed Aim": 1, "Concentration": 1},
	} {
		got := skillsAt(t, leveler.PaladinV2, clvl)
		for sk, n := range want {
			if got[sk] != n {
				t.Errorf("paladin v2 at clvl %d: %s %d, want %d", clvl, sk, got[sk], n)
			}
		}
	}
	// the v1 Zeal table is untouched
	if got := skillsAt(t, "paladin-normal30", 22); got["Concentration"] != 0 || got["Blessed Aim"] != 1 {
		t.Errorf("paladin-normal30 at clvl 22: %v", got)
	}
}

// guidefix-pal-bar, amended by barbshouts (owner approval 2026-12-04): the Barbarian default still follows the Singer
// start (Bash, Axe Mastery, Double Swing from 6), but it now buys the shouts and Frenzy its own combat profile names
// (Howl and Shout as prerequisites by 13, Double Throw at 14, Battle Orders at 24, Frenzy from 25), so no setup write
// is needed. No Increased Stamina or Iron Skin.
func TestBarbarianMeleeSingerRoute(t *testing.T) {
	const table = "barbarian_melee_normal30"
	at30 := skillsAt(t, table, 30)
	for _, sk := range []string{"Increased Stamina", "Iron Skin"} {
		if at30[sk] != 0 {
			t.Errorf("%s: %d points, neither guide buys it before the clvl 30 respec", sk, at30[sk])
		}
	}
	for sk, n := range map[string]int{"Howl": 1, "Shout": 1, "Double Throw": 1, "Battle Orders": 1, "Frenzy": 6} {
		if at30[sk] != n {
			t.Errorf("%s: %d points at clvl 30, want %d", sk, at30[sk], n)
		}
	}
	if g := skillsAt(t, table, 21); g["Shout"] != 1 {
		t.Errorf("Shout at clvl 21: %d, want 1", g["Shout"])
	}
	if g := skillsAt(t, table, 5); g["Bash"] != 1 || g["Axe Mastery"] != 4 || g["Double Swing"] != 0 {
		t.Errorf("clvl 5: %v, want Bash 1, mastery 4 (Den included)", g)
	}
	if g := skillsAt(t, table, 11); g["Double Swing"] != 6 {
		t.Errorf("clvl 11: Double Swing %d, want 6", g["Double Swing"])
	}
	// 0.1.9 spec D4 amended by the SME review and the owner: Battle Orders at 24, Frenzy from 25 (TestBarbarianBattleOrdersAt25AndMainAttack).
	if g := skillsAt(t, table, 29); g["Frenzy"] != 5 || g["Battle Orders"] != 1 {
		t.Errorf("clvl 29: Frenzy %d Battle Orders %d, want 5 and 1", g["Frenzy"], g["Battle Orders"])
	}
	if g := skillsAt(t, "paladin-normal30", 22); g["Blessed Aim"] != 1 {
		t.Errorf("other class table moved: paladin-normal30 clvl 22 %v", g)
	}
	total := 0
	for _, n := range at30 {
		total += n
	}
	if total != 33 {
		t.Errorf("clvl 30 holds %d skill points, want 33 (29 level rows + Den, Radament, Izual x2)", total)
	}
	if at30["Double Swing"] > 20 || at30["Bash"] > 20 {
		t.Errorf("a skill over 20 base points: %v", at30)
	}
}

// Untouched: the Frenzy guide table still buys Frenzy and Battle Orders.
func TestBarbarianFrenzyGuideUntouched(t *testing.T) {
	if g := skillsAt(t, "barbarian_frenzy_guide", 30); g["Frenzy"] < 5 || g["Battle Orders"] != 1 {
		t.Errorf("frenzy guide at 30: %v", g)
	}
}

// SME review 2026-12-10 (S) with the owner decision "Battle Orders first": Battle Orders at 24, Frenzy from 25, Double Swing is the main attack only from clvl 18 (the first
// tier with two weapons; T10 keeps the shield and Bash). Totals at clvl 30 stay; another class' table is untouched.
func TestBarbarianBattleOrdersAt25AndMainAttack(t *testing.T) {
	const table = "barbarian_melee_normal30"
	if g := skillsAt(t, table, 24); g["Frenzy"] != 0 || g["Battle Orders"] != 1 {
		t.Errorf("clvl 24: %v, want Frenzy 0 Battle Orders 1", g)
	}
	if g := skillsAt(t, table, 25); g["Frenzy"] != 1 || g["Battle Orders"] != 1 {
		t.Errorf("clvl 25: %v, want Frenzy 1 Battle Orders 1", g)
	}
	if g := skillsAt(t, table, 30); g["Frenzy"] != 6 || g["Battle Orders"] != 1 {
		t.Errorf("clvl 30: %v, want Frenzy 6 Battle Orders 1", g)
	}
	raw, err := plandata.FS.ReadFile("build-" + table + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var b struct {
		MainAttack []struct {
			FromClvl  int    `json:"from_clvl"`
			UntilClvl int    `json:"until_clvl"`
			Skill     string `json:"skill"`
		} `json:"main_attack"`
	}
	if err := json.Unmarshal(raw, &b); err != nil {
		t.Fatal(err)
	}
	for clvl, want := range map[int]string{1: "Bash", 12: "Bash", 17: "Bash", 18: "Double Swing", 23: "Double Swing", 24: "Double Swing", 25: "Frenzy"} {
		got := ""
		for _, m := range b.MainAttack {
			if clvl >= m.FromClvl && clvl <= m.UntilClvl {
				got = m.Skill
			}
		}
		if got != want {
			t.Errorf("main attack at clvl %d: %q, want %q", clvl, got, want)
		}
	}
	if g := skillsAt(t, "sorceress_fire_normal30", 25); g["Battle Orders"] != 0 {
		t.Errorf("other class table moved: %v", g)
	}
}
