package bot

import "testing"

// The schedule changes a class without an active v3 plan (the default Sorceress) and never one that has it (Paladin).
func TestApplyFarmBandTwoClasses(t *testing.T) {
	off, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	on, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	if err := on.ApplyFarmBand(); err != nil {
		t.Fatal(err)
	}
	pal := on.ClassSteps["normal"]["paladin"]
	if len(pal) != len(off.ClassSteps["normal"]["paladin"]) || len(pal) == 0 {
		t.Fatalf("paladin steps changed: %d -> %d", len(off.ClassSteps["normal"]["paladin"]), len(pal))
	}
	for i, s := range pal {
		if s != off.ClassSteps["normal"]["paladin"][i] {
			t.Fatalf("paladin step %d changed", i)
		}
	}
	o := PickOptions{Margin: 0, Slack: 0, Class: "sorceress", FullKit: true, Merc: true}
	// clvl 15: the shipped caster rows send her to the weak fields, the schedule to the Catacombs.
	got, ok := on.Pick("normal", 15, o)
	if !ok || (got.Area != 36 && got.Area != 35 && got.Area != 34) {
		t.Fatalf("scheduled sorceress clvl 15: %+v ok=%v", got, ok)
	}
	if _, has := off.ClassSteps["normal"]["sorceress"]; has {
		t.Fatal("sorceress already has a v3 plan: this test no longer shows the change")
	}
	if _, ok := on.ClassSteps["normal"]["sorceress"]; !ok {
		t.Fatal("no sorceress steps applied")
	}
	// Act 1 comes only from the bands; Act 2 and later rows stay as shipped.
	late := 0
	for _, s := range on.ClassSteps["normal"]["sorceress"] {
		if on.Areas[s.Area].Act > 1 {
			late++
		} else if s.Area == 17 || s.Area == 18 {
			t.Fatalf("shipped Act 1 step %d kept next to the bands", s.Area)
		}
	}
	if late == 0 {
		t.Fatal("no Act 2 rows kept")
	}
	if got, ok := on.Pick("normal", 24, o); !ok || on.Areas[got.Area].Act < 2 {
		t.Fatalf("sorceress clvl 24: %+v ok=%v", got, ok)
	}
}

// An unknown class gets no rows once the schedule is applied (it used to walk the shared progression rows, the
// Sorceress ones); a known class still does. Two known classes plus one unknown.
func TestStepsForUnknownClassNoFallback(t *testing.T) {
	p, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.ApplyFarmBand(); err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"sorceress", "paladin"} {
		if len(p.stepsFor("normal", c)) == 0 {
			t.Errorf("%s: no steps", c)
		}
	}
	for _, c := range []string{"warlock", ""} {
		if st := p.stepsFor("normal", c); len(st) != 0 {
			t.Errorf("class %q: %d steps, want none (no fallback to another class)", c, len(st))
		}
		if _, ok := p.Pick("normal", 15, PickOptions{Class: c, FullKit: true, Merc: true}); ok {
			t.Errorf("class %q: Pick found a step", c)
		}
	}
}
