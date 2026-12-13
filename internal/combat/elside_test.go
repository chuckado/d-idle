package combat

import (
	"context"
	"math"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/resource"
)

func elRow(key string, e ...data.MonElem) *data.Monster {
	m := &data.Monster{Key: key}
	copy(m.Elem[:], e)
	return m
}

func TestElSideHitPoisonAndLightning(t *testing.T) {
	p := &d2.Player{Difficulty: d2.Hell}
	// slot 2 carries only its own type and chance: its numbers are slot 1's (V run, el-slot-numbers Q2)
	m := elRow("clawviper", data.MonElem{Type: "ltng", Pct: 100, Min: 10, Max: 20}, data.MonElem{Type: "pois", Pct: 50})
	life, mana, err := ElSideHit(m, p)
	if err != nil {
		t.Fatal(err)
	}
	want := 15.0*(1-float64(elemResist("ltng", p))/100) + 0.5*15*(1-float64(elemResist("pois", p))/100)
	if math.Abs(life-want) > 1e-9 || mana != 0 || want <= 15 {
		t.Fatalf("life %v mana %v want %v", life, mana, want)
	}
	p.Resist.Lightning = 75
	if l2, _, _ := ElSideHit(m, p); l2 >= life {
		t.Fatalf("lightning resist did not lower the loss: %v vs %v", l2, life)
	}
}

func TestElSideRowsRules(t *testing.T) {
	if rows, err := resource.ElSideRows(elRow("x", data.MonElem{Type: "pois", Pct: 0, Min: 5, Max: 5})); err != nil || len(rows) != 0 {
		t.Fatalf("chance 0 must never roll: %v %v", rows, err)
	}
	if _, err := resource.ElSideRows(elRow("batwing", data.MonElem{Type: "bogus", Pct: 10, Min: 1, Max: 2})); err == nil {
		t.Fatal("unknown type must be an error")
	}
	if _, _, err := ElSideHit(nil, &d2.Player{}); err == nil {
		t.Fatal("nil row must be an error")
	}
}

func TestManaDrainRowFiresTheWatch(t *testing.T) {
	spec := elRow("specter", data.MonElem{Type: "mana", Pct: 100, Min: 20, Max: 40})
	for _, tc := range []struct {
		name  string
		class d2.Class
		mon   *data.Monster
		want  bool
	}{
		{"sorceress mana row", d2.Sorceress, spec, true},
		{"sorceress poison row", d2.Sorceress, elRow("g", data.MonElem{Type: "pois", Pct: 100, Min: 5, Max: 9}), false},
		{"barbarian mana row (no mana user)", d2.Barbarian, spec, false},
		{"necromancer mana row", d2.Necromancer, spec, true},
	} {
		h := newHarness(t)
		h.f.Leave = func(ctx context.Context) error { return nil }
		snap, _ := h.s.snapshot()
		p := snap.Player
		p.Difficulty, p.Level, p.Class, p.MaxMana = d2.Hell, 80, tc.class, 100
		if got := h.f.manaBurnClose(p, []Target{{Mon: tc.mon, Dist: 3}}); got != tc.want {
			t.Errorf("%s: watch %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSimElSideLosesLifeAndMana(t *testing.T) {
	rows, _ := resource.ElSideRows(elRow("w", data.MonElem{Type: "mana", Pct: 100, Min: 10, Max: 10}, data.MonElem{Type: "pois", Pct: 100}))
	life, mana := resource.ElSideLoss(rows, nil)
	if life != 10 || mana != 10 {
		t.Fatalf("life %v mana %v", life, mana)
	}
}
