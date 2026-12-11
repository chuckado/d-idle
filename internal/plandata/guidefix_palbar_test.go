package plandata_test

import (
	"testing"

	"d2lod-bot/internal/leveler"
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
// (Howl and Shout as prerequisites by 13, Double Throw at 14, Battle Orders at 30, Frenzy from 24), so no setup write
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
	// 0.1.9 spec D4: two one-handers from clvl 24 (Frenzy reqlevel 24, 6th point at 29), Battle Orders waits to clvl 30.
	if g := skillsAt(t, table, 24); g["Frenzy"] != 1 || g["Battle Orders"] != 0 {
		t.Errorf("clvl 24: Frenzy %d Battle Orders %d, want 1 and 0", g["Frenzy"], g["Battle Orders"])
	}
	if g := skillsAt(t, table, 29); g["Frenzy"] != 6 || g["Battle Orders"] != 0 {
		t.Errorf("clvl 29: Frenzy %d Battle Orders %d, want 6 and 0", g["Frenzy"], g["Battle Orders"])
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
