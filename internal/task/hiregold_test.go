package task

import (
	"testing"

	"d2lod-bot/internal/env"
)

// The hire gold knobs default to 0 (derived from the real price by act, difficulty and level); a value above 0 wins.
func TestHireGoldKnobDefaultsDerive(t *testing.T) {
	c := env.DefaultCampaignTuning()
	if c.HireGoldAct2 != 0 || c.HireGoldAct3 != 0 || c.HireGoldAct5 != 0 {
		t.Fatalf("defaults %d/%d/%d, want 0/0/0", c.HireGoldAct2, c.HireGoldAct3, c.HireGoldAct5)
	}
	if got := hireGold(World{MercHireGold: [3]int{1234, 0, 0}, Level: 20, Difficulty: "normal"}, 0); got != 1234 {
		t.Errorf("knob override: got %d, want 1234", got)
	}
}

// The gates are the real Normal prices (docs/research/merc-hire-price-correction-2026-12-11.md), not constants: for two
// classes (the price depends on the level, not the class) at clvl 10, 14 and 20.
func TestHireGoldIsTheRealPrice(t *testing.T) {
	// act index 0 = Act 2 Desert, 1 = Act 3 Iron Wolf; hi = the dearest row at the level
	cases := []struct{ i, clvl, hi int }{
		{0, 10, 350}, {0, 14, 560}, {0, 20, 875},
		{1, 10, 1500}, {1, 14, 1500}, {1, 20, 2400},
	}
	for _, class := range []string{"Sorceress", "Paladin"} {
		for _, c := range cases {
			w := World{Level: c.clvl, Difficulty: "normal"}
			if got := hireGold(w, c.i); got != c.hi {
				t.Errorf("%s act idx %d clvl %d: hireGold %d, want %d", class, c.i, c.clvl, got, c.hi)
			}
			w.Gold = c.hi - 1
			if hireAffordable(w, c.i) {
				t.Errorf("%s act idx %d clvl %d: %d gold must not afford the dearest row %d", class, c.i, c.clvl, w.Gold, c.hi)
			}
			w.Gold = c.hi
			if !hireAffordable(w, c.i) {
				t.Errorf("%s act idx %d clvl %d: %d gold must afford it", class, c.i, c.clvl, w.Gold)
			}
		}
	}
}

func hireAffordable(w World, i int) bool { return w.Gold >= hireGold(w, i) }

// The hire steps' Ready gate at the real prices; compiles on the old constants too (1000/1500/20000) and fails there.
func TestHireStepReadyAtRealPrice(t *testing.T) {
	cases := []struct {
		name  string
		nodes func() []Node
		act   int
		clvl  int
		gold  int
		ready bool
	}{
		{"act2 clvl10 gold 400 affords the 350 Desert row", mercNodes, 2, 10, 400, true},
		{"act2 clvl20 gold 874 is short of 875", mercNodes, 2, 20, 874, false},
		{"act3 clvl20 gold 1600 is short of the 2400 Iron Wolf row", merc3Nodes, 3, 20, 1600, false},
		{"act3 clvl10 gold 1500 affords the dearest row", merc3Nodes, 3, 10, 1500, true},
		{"act5 clvl20 gold 9500 affords the 9000 Barbarian", merc5Nodes, 5, 20, 9500, true},
	}
	for _, caster := range []bool{true, false} { // a Sorceress and a Paladin: the price is level-only
		for _, c := range cases {
			w := World{Act: c.act, Caster: caster, Difficulty: "normal", InTown: true, Level: c.clvl, Gold: c.gold, Items: map[string]int{}}
			f := c.nodes()[0].Step.Ready(w)
			if (f == nil) != c.ready {
				t.Errorf("caster %v: %s: Ready fault %v, want ready=%v", caster, c.name, f, c.ready)
			}
		}
	}
}
