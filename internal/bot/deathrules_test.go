package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/supply"
)

// healingByProfile answers each supply profile with its own healing minimum, so a test sees which profile a caller asked for.
type healingByProfile struct {
	Townsman
	healing map[string]int
}

func (p healingByProfile) SupplyPlan(_ *d2.Snapshot, profile string, _ int) (supply.Plan, error) {
	return supply.Plan{Lines: []supply.PlanLine{{Line: supply.Healing, Min: p.healing[profile]}}}, nil
}

// R2 (card deathrules, owner decision 2026-12-11): the road guards never ask for the Andariel kit profile; the shop still does.
// A hero within two levels of Andariel's floor was held to 5 healing potions on the road instead of 3.
func TestRoadGateIgnoresTheAndarielKit(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g := newRig(t)
		g.r.e.Tune.Town.Plan = 2
		g.r.d.Town = healingByProfile{Townsman: g.r.d.Town, healing: map[string]int{"monastery_road": 3, "andariel": 5}}
		g.w.set(func(w *world) { w.class, w.level = class, 17 })
		g.r.poll()
		s := g.r.latest()
		if !g.r.andarielKitOn(s) {
			t.Fatalf("%v: setup: the Andariel kit is not on at clvl 17", class)
		}
		if got := g.r.guardWorld(s).KitPlan.Healing; got != 3 {
			t.Errorf("%v: the road gate asks %d healing potions, want the road profile's 3", class, got)
		}
		if got := g.r.kitPlanOf(s).Healing; got != 5 {
			t.Errorf("%v: the shop plan asks %d healing potions, want the boss kit's 5", class, got)
		}
	}
}
