package plandata

import (
	"reflect"
	"testing"
)

// A band with raw gates only (the Normal minLife bandfix rows) keeps the pre-past30c semantics: a zero minimum is a
// real floor, so a hero with a negative resist fails it. Only a band with Displayed floors reads a zero raw minimum
// as unset (the displayed unit may be negative).
func TestFarmBandRawGateZeroIsFloor(t *testing.T) {
	f, err := LoadFarmBand()
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range []string{"sorceress", "paladin"} {
		bs, err := f.Bands("normal", class)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, b := range bs {
			g := b.Gates
			if g == nil || g.Displayed != nil || g.MinLife == 0 {
				continue
			}
			n++
			hero := HeroStats{Fire: -10, Cold: 0, Lightning: 0, Poison: 0, MaxLife: g.MinLife + 100}
			if g.Met(&hero) {
				t.Errorf("%s band %s: negative resist with life above the gate passed a raw gate", class, b.ID)
			}
			hero.Fire = 0
			if !g.Met(&hero) {
				t.Errorf("%s band %s: zero resists with enough life failed", class, b.ID)
			}
		}
		if n == 0 {
			t.Errorf("%s: no raw gated Normal band found", class)
		}
	}
	// displayed gates keep a zero raw minimum as unset, so the Nightmare floors still work with negative readings
	g := &Gates{MinLife: 300, Displayed: &DisplayedFloors{Fire: -10, Cold: -10, Lightning: -10, Poison: -40}}
	if !g.Met(&HeroStats{Fire: -10, Cold: -10, Lightning: -10, Poison: -40, MaxLife: 300}) {
		t.Error("displayed floors at the limit failed")
	}
}

// The sorceress and paladin Normal rows are copies of the caster and martial rows (past30c); they may diverge only on
// purpose, so a change to one family must be mirrored here.
func TestFarmBandNormalCopiesDoNotDrift(t *testing.T) {
	f, err := LoadFarmBand()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ copyOf, src string }{{"sorceress", "necromancer"}, {"paladin", "amazon"}} {
		got, err := f.Bands("normal", c.copyOf)
		if err != nil {
			t.Fatal(err)
		}
		want, err := f.Bands("normal", c.src)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("normal %s rows differ from the %s family rows (%d vs %d rows)", c.copyOf, c.src, len(got), len(want))
		}
	}
}
