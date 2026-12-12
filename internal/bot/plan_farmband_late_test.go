package bot

import (
	"strings"
	"testing"

	"d2lod-bot/internal/plandata"
)

// At clvl 14-16 the only shipped band area was the Catacombs, so a closed Monastery road (Catacombs excluded by the
// route guard) left the picker on the weak fields (Black Marsh 31 XP/min in the recert run). The gated band
// tamoe_pit2_late must take Tamoe or Pit 2 then, only for a hero that meets its life gate, and never for a class with
// no schedule. Sorceress (caster family) and Barbarian (martial family).
func TestFarmBandLateTamoePit2(t *testing.T) {
	p, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.ApplyFarmBand(); err != nil {
		t.Fatal(err)
	}
	// the route guards of the recert run excluded areas 20-37 (Tower Cellar, Monastery road, Catacombs) and Act 2 is not open
	closed := map[int]bool{}
	for a := 20; a <= 37; a++ {
		closed[a] = true
	}
	act1 := map[int]bool{1: true}
	for _, c := range []struct {
		class       string
		low, enough int
	}{{"sorceress", 125, 126}, {"barbarian", 167, 168}} {
		for lvl := 14; lvl <= 16; lvl++ {
			o := PickOptions{Class: c.class, FullKit: true, Merc: true, Exclude: closed, Acts: act1}
			o.Hero = &plandata.HeroStats{MaxLife: c.enough}
			got, ok := p.Pick("normal", lvl, o)
			if !ok || (got.Area != 7 && got.Area != 16) {
				t.Errorf("%s clvl %d life %d, Catacombs closed: picked %+v ok=%v, want Tamoe (7) or Pit 2 (16)", c.class, lvl, c.enough, got, ok)
			}
			// Catacombs open: the band is a fallback only and must not beat the Catacombs (or the martial Jail) row
			open := PickOptions{Class: c.class, FullKit: true, Merc: true, Acts: act1, Hero: &plandata.HeroStats{MaxLife: c.enough}}
			if got, ok := p.Pick("normal", lvl, open); !ok || strings.Contains(got.Purpose, "tamoe_pit2_late") {
				t.Errorf("%s clvl %d life %d, Catacombs open: picked %+v ok=%v, want a non-band row", c.class, lvl, c.enough, got, ok)
			}
			// fail closed: life one short, or no reading at all, never takes the gated band
			for _, h := range []*plandata.HeroStats{{MaxLife: c.low}, nil} {
				o.Hero = h
				if got, ok := p.Pick("normal", lvl, o); !ok || strings.Contains(got.Purpose, "tamoe_pit2_late") {
					t.Errorf("%s clvl %d hero %+v: picked %+v ok=%v, want a non-band row", c.class, lvl, h, got, ok)
				}
			}
		}
	}
	// an unknown class still gets nothing
	if _, ok := p.Pick("normal", 15, PickOptions{Class: "warlock", FullKit: true, Hero: &plandata.HeroStats{MaxLife: 999}}); ok {
		t.Error("unknown class picked a step")
	}
}

// A fallback band with no step covering its first level must be dropped, not appended last (a last row beats all others).
func TestStepsOptFallbackWithoutCoverIsDropped(t *testing.T) {
	for _, class := range []string{"sorceress", "barbarian"} {
		p := gatedPlan(class) // plain step area 1 covers clvl 31-45
		p.Gated["normal"][class][0].Fallback = true
		p.Gated["normal"][class][0].Gates = plandata.Gates{MinLife: 1}
		p.Gated["normal"][class][0].EnterLvl, p.Gated["normal"][class][0].LeaveLvl = 50, 60
		o := PickOptions{Class: class, Hero: &plandata.HeroStats{MaxLife: 100}}
		if got := p.stepsOpt("normal", o); len(got) != 1 || got[0].Area != 1 {
			t.Errorf("%s: steps %+v, want only the area 1 step", class, got)
		}
		p.Gated["normal"][class][0].EnterLvl = 40 // covered by 31-45: placed before it
		if got := p.stepsOpt("normal", o); len(got) != 2 || got[0].Area != 2 {
			t.Errorf("%s: covered fallback steps %+v, want the band first", class, got)
		}
	}
}

// Without the flag the ordering is the old rule: before the first step entering above the band's level, else last.
func TestStepsOptPlainGatedOrderUnchanged(t *testing.T) {
	enters := []int{1, 10, 20, 30}
	for _, class := range []string{"sorceress", "barbarian"} {
		for _, at := range []int{0, 5, 10, 15, 20, 29, 30, 40} {
			base := []Step{}
			for i, e := range enters {
				base = append(base, Step{Area: 100 + i, EnterLvl: e, LeaveLvl: e + 9})
			}
			p := &Plan{Steps: map[string][]Step{}, ClassSteps: map[string]map[string][]Step{"normal": {class: base}},
				Gated: map[string]map[string][]gatedStep{"normal": {class: {{ID: "g", Gates: plandata.Gates{MinLife: 1}, Step: Step{Area: 2, EnterLvl: at, LeaveLvl: at + 5}}}}}}
			want := len(base) // old rule
			for i, s := range base {
				if s.EnterLvl > at {
					want = i
					break
				}
			}
			got := p.stepsOpt("normal", PickOptions{Class: class, Hero: &plandata.HeroStats{MaxLife: 100}})
			if len(got) != len(base)+1 || got[want].Area != 2 {
				t.Errorf("%s band at %d: band index want %d, steps %+v", class, at, want, got)
			}
		}
	}
}
