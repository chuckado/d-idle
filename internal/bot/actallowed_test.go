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
