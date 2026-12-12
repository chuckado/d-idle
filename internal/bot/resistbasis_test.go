package bot

import (
	"reflect"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/readiness"
)

// d2d hands Player.Resist as the char panel value. markShown sets the player's "shown" marker when the field exists
// (the fix names it ResistShown); on a tree without it the player is plain, the double count is visible.
func markShown(p *d2.Player) {
	if f := reflect.ValueOf(p).Elem().FieldByName("ResistShown"); f.IsValid() {
		f.SetBool(true)
	}
}

// A Nightmare hero showing +10 on all four (raw 50) sits exactly on the Nightmare warn line (10): no resist gap, for
// two classes. The readiness model must take the numbers as shown (ResistWithPenalty), not add the -40 again.
func TestReadinessHeroShownResistNoDoubleCount(t *testing.T) {
	ct, err := readiness.ShippedChecks()
	if err != nil {
		t.Fatal(err)
	}
	ev, err := readiness.New(ct, &readiness.AreaTable{})
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g := newRig(t)
		p := &d2.Player{Area: 1, Level: 40, Class: class, Difficulty: d2.Nightmare, Life: 500, MaxLife: 500,
			Resist: d2.Resists{Fire: 10, Cold: 10, Lightning: 10, Poison: 10}}
		markShown(p)
		g.r.obMu.Lock()
		g.r.ob.lastSnap = &d2.Snapshot{State: d2.StateInGame, Player: p}
		g.r.obMu.Unlock()
		h, _, ok := g.r.ReadinessHero()
		if !ok {
			t.Fatalf("%v: no hero", class)
		}
		if gap, err := ev.ResistGap(h); err != nil || gap != 0 {
			t.Errorf("%v: resist gap %d (err %v), want 0: shown +10 at the warn line 10 was penalised twice", class, gap, err)
		}
	}
}
