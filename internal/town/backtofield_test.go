package town_test

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town"
)

// portalsupply2 (seed 6101): a hero with no scroll and an empty tome must not take the standing portal into the Cathedral
// (33), whose way out is a far-side door. One scroll or one tome charge lets it go. Sorceress and Paladin kits.
func TestBackToFieldNoWayHome(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, arm := range []string{"none", "empty tome", "scroll", "tome charge"} {
			r := newRig(t)
			r.W.Player.Class = class
			r.W.Player.Gold = 11
			r.W.Player.Area, r.W.PortalLevel = 1, 33
			switch arm {
			case "empty tome":
				tome := r.W.Add("tbk", d2.ContInventory, 8, 3)
				r.W.Stats[tome.Addr] = d2.Stats{70: 0}
			case "scroll":
				r.W.Add("tsc", d2.ContInventory, 0, 0)
			case "tome charge":
				tome := r.W.Add("tbk", d2.ContInventory, 8, 3)
				r.W.Stats[tome.Addr] = d2.Stats{70: 1}
			}
			r.W.AddObject(59, r.W.Player.X+10, r.W.Player.Y)
			err := r.T.BackToField(context.Background(), 33)
			if arm == "none" || arm == "empty tome" {
				if !errors.Is(err, town.ErrNoWayHome) || r.W.Player.Area != 1 || len(r.Mv.Calls) != 0 {
					t.Errorf("class %v arm %q: err %v area %d calls %v, want ErrNoWayHome in town", class, arm, err, r.W.Player.Area, r.Mv.Calls)
				}
				continue
			}
			if err != nil || r.W.Player.Area != 33 {
				t.Errorf("class %v arm %q: err %v area %d, want area 33", class, arm, err, r.W.Player.Area)
			}
		}
	}
}

// A field with a real walk home (Stony Field) is entered without a scroll.
func TestBackToFieldWalkableHomeNeedsNoScroll(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		r := newRig(t)
		r.W.Player.Class = class
		r.W.Player.Area, r.W.PortalLevel = 1, 4
		r.W.AddObject(59, r.W.Player.X+10, r.W.Player.Y)
		if err := r.T.BackToField(context.Background(), 4); err != nil || r.W.Player.Area != 4 {
			t.Errorf("class %v: err %v area %d", class, err, r.W.Player.Area)
		}
	}
}
