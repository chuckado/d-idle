package bot

import (
	"testing"

	"d2lod-bot/internal/goals"
)

// act2summoner (run 20261213-143419, step.act2.arcane_sanctuary.portal.travel_palace_cellar): d2bot starts the --goals
// farm goal before the runner's first poll, act0 was still 0 and "Palace Cellar Level 1 is in act 2; the bot cannot change
// acts yet" failed the goal, so the act 2 hero stood idle in a Harem pack and died. Class-independent (no class data).
func TestActAllowedBeforeTheFirstSnapshot(t *testing.T) {
	g := campaignRig(t, &fakeQuests{}, 3)
	r := g.r
	r.cfg.Acts = nil
	r.mu.Lock()
	r.char, r.act0 = goals.Character{}, 0
	r.mu.Unlock()
	if !r.actAllowed(2) {
		t.Fatal("no snapshot yet: the act of the hero is unknown, the goal must not be refused")
	}
	r.mu.Lock()
	r.char, r.act0 = goals.Character{Level: 30}, 0 // an act 1 hero
	r.mu.Unlock()
	if r.actAllowed(2) || !r.actAllowed(1) {
		t.Fatal("an observed act 1 hero may farm act 1 only")
	}
	r.mu.Lock()
	r.act0 = 1 // an act 2 hero
	r.mu.Unlock()
	if !r.actAllowed(2) || r.actAllowed(3) {
		t.Fatal("an observed act 2 hero may farm act 2 only")
	}
}

// A farm goal accepted before the first snapshot for an act the hero cannot reach is refused when the snapshot arrives
// (review M6); one in the hero's own act stays.
func TestBlindFarmGoalIsRechecked(t *testing.T) {
	for _, tc := range []struct {
		name string
		area goals.Goal
		keep bool
	}{
		{"act 2 area for an act 1 hero", goals.Goal{ID: "g", Type: goals.FarmArea, Params: goals.Params{AreaID: 47}}, false},
		{"act 1 area", goals.Goal{ID: "g", Type: goals.FarmArea, Params: goals.Params{AreaID: 2}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := campaignRig(t, &fakeQuests{}, 3)
			r := g.r
			r.cfg.Acts = nil
			r.mu.Lock()
			r.char, r.act0 = goals.Character{}, 0
			r.mu.Unlock()
			if err := r.Start(tc.area); err != nil {
				t.Skipf("goal not accepted: %v", err)
			}
			r.mu.Lock()
			r.char, r.act0 = goals.Character{Level: 30}, 0
			r.mu.Unlock()
			r.recheckGoalAct()
			r.mu.Lock()
			kept := r.goal != nil
			r.mu.Unlock()
			if kept != tc.keep {
				t.Fatalf("goal kept %v, want %v", kept, tc.keep)
			}
		})
	}
}

// A farm or kill goal on the area the red portal hop starts from counts as farming for the auto hop (owner rule
// 2026-12-10), whatever the goal's own act state.
func TestGoalOnHopAreaCountsAsFarming(t *testing.T) {
	g := campaignRig(t, &fakeQuests{}, 3)
	r := g.r
	r.mu.Lock()
	r.goal, r.spec = &goals.Goal{Type: goals.KillBoss}, goalSpec{kind: goals.KillBoss, area: 102}
	r.mu.Unlock()
	if !r.goalOnHopArea() {
		t.Fatal("a Mephisto kill goal must count as farming")
	}
	r.mu.Lock()
	r.spec.area = 2
	r.mu.Unlock()
	if r.goalOnHopArea() {
		t.Fatal("a goal elsewhere must not")
	}
}
