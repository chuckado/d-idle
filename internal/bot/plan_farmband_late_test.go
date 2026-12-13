package bot

import (
	"slices"
	"strings"
	"testing"

	"d2lod-bot/internal/plandata"
)

// At clvl 14-16 the only shipped band area was the Catacombs, so a closed Monastery road (Catacombs excluded by the
// route guard) left the picker on the weak fields (Black Marsh 31 XP/min in the recert run). The gated band
// caster band rows (caster_tamoe_late, caster_tamoe_hold_late, caster_pit1_late, caster_pit2_*late) must take Tamoe, Pit 1 or Pit 2 then, only for a hero that meets its life gate, and never for a class with
// no schedule. Sorceress (caster family) and Barbarian (its own family, own rows).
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
	// Windows per class family. Barbarian: SME note ~/.cache/tick/sme-barb-band-chicken-2026-12-12.md (S: veteran opinion,
	// 65% confidence): Tamoe from clvl 14, Pit 1 from 16, Pit 2 not before about 18. Casters (owner 2026-12-13, ~/.cache/tick/sme-caster-band-2026-12-12.md): Tamoe from 14, Pit 1 from 16 (life 140+), Pit 2 from 18 or 170+ life.
	casterBands := []string{"caster_tamoe_late", "caster_tamoe_hold_late", "caster_pit1_late", "caster_pit2_early_late", "caster_pit2_late"}
	for _, c := range []struct {
		class       string
		low, enough int
		closedAreas []int // what the Catacombs-closed pick may be at clvl 14-16
		banned      []int // never picked at clvl 14-16, however much life
		bandIDs     []string
		openAreas   []int // Catacombs open: a non-band row from this list wins (nil: any non-band row)
	}{
		{"sorceress", 125, 126, []int{7}, nil, casterBands, nil},
		{"necromancer", 125, 126, []int{7}, nil, casterBands, nil},
		{"amazon", 125, 126, []int{7}, nil, casterBands, nil},
		{"barbarian", 167, 168, []int{7}, []int{16}, []string{"barb_tamoe_late", "barb_tamoe_hold_late", "barb_pit1_late", "barb_pit2_late"}, []int{29, 33, 35, 36}},
	} {
		isBand := func(purpose string) bool {
			for _, id := range c.bandIDs {
				if strings.Contains(purpose, "farm band "+id+":") {
					return true
				}
			}
			return false
		}
		for lvl := 14; lvl <= 16; lvl++ {
			o := PickOptions{Class: c.class, FullKit: true, Merc: true, Exclude: closed, Acts: act1}
			o.Hero = &plandata.HeroStats{MaxLife: c.enough}
			got, ok := p.Pick("normal", lvl, o)
			if !ok || !slices.Contains(c.closedAreas, got.Area) {
				t.Errorf("%s clvl %d life %d, Catacombs closed: picked %+v ok=%v, want one of areas %v", c.class, lvl, c.enough, got, ok, c.closedAreas)
			}
			for _, a := range c.banned {
				o.Hero = &plandata.HeroStats{MaxLife: 9999}
				if big, ok := p.Pick("normal", lvl, o); ok && big.Area == a {
					t.Errorf("%s clvl %d: picked banned area %d (%+v)", c.class, lvl, a, big)
				}
			}
			// Catacombs open: the band is a fallback only and must not beat the Catacombs (or the martial Jail) row
			open := PickOptions{Class: c.class, FullKit: true, Merc: true, Acts: act1, Hero: &plandata.HeroStats{MaxLife: c.enough}}
			got, ok = p.Pick("normal", lvl, open)
			if !ok || isBand(got.Purpose) || (c.openAreas != nil && !slices.Contains(c.openAreas, got.Area)) {
				t.Errorf("%s clvl %d life %d, Catacombs open: picked %+v ok=%v, want a non-band row %v", c.class, lvl, c.enough, got, ok, c.openAreas)
			}
			// fail closed: life one short, or no reading at all, never takes the gated band
			for _, h := range []*plandata.HeroStats{{MaxLife: c.low}, nil} {
				o.Hero = h
				if got, ok := p.Pick("normal", lvl, o); !ok || isBand(got.Purpose) {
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

// Paladin has an active v3 level plan, so ApplyFarmBand skips it (its band rows are data only, pinned in plandata).
// Owner decision 2026-12-13 (SME caster note): the caster families walk Tamoe (7) from clvl 14, Pit 1 (12) from 16 with life 140+
// and Pit 2 (16) from 18, or from 16 with life 170+, when the Catacombs are guard-closed. Sorceress (one-class family) and
// Necromancer (caster family) share the data; Barbarian rows stay as shipped.
func TestFarmBandCasterBand(t *testing.T) {
	p, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.ApplyFarmBand(); err != nil {
		t.Fatal(err)
	}
	closed := map[int]bool{}
	for a := 20; a <= 37; a++ { // the recert run's route guards (same set as above)
		closed[a] = true
	}
	act1 := map[int]bool{1: true}
	cases := []struct {
		lvl, life, want int // want 0: no band area (a weak field or nothing)
	}{
		{14, 126, 7}, {15, 300, 7}, {16, 139, 7}, {16, 140, 12}, {16, 169, 12}, {16, 170, 16}, {17, 169, 12}, {17, 170, 16},
		{17, 139, 7}, {18, 140, 16}, {18, 139, 0}, {19, 300, 16}, {14, 125, 0},
	}
	for _, class := range []string{"sorceress", "necromancer", "amazon"} {
		for _, c := range cases {
			o := PickOptions{Class: class, FullKit: true, Merc: true, Exclude: closed, Acts: act1, Hero: &plandata.HeroStats{MaxLife: c.life}}
			got, ok := p.Pick("normal", c.lvl, o)
			if c.want == 0 {
				if ok && (got.Area == 7 || got.Area == 12 || got.Area == 16) {
					t.Errorf("%s clvl %d life %d: picked band area %d, want none", class, c.lvl, c.life, got.Area)
				}
				continue
			}
			if !ok || got.Area != c.want {
				t.Errorf("%s clvl %d life %d: picked %+v ok=%v, want area %d", class, c.lvl, c.life, got, ok, c.want)
			}
		}
	}
	// Barbarian: own life gates (168 / 192 / 216), same picker order: Tamoe 14-15, Pit 1 16-17, Pit 2 18+.
	for _, c := range []struct{ lvl, life, want int }{{14, 168, 7}, {15, 300, 7}, {16, 191, 7}, {16, 192, 12}, {17, 215, 12}, {17, 216, 12}, {18, 216, 16}, {19, 300, 16}} {
		o := PickOptions{Class: "barbarian", FullKit: true, Merc: true, Exclude: closed, Acts: act1, Hero: &plandata.HeroStats{MaxLife: c.life}}
		if got, ok := p.Pick("normal", c.lvl, o); !ok || got.Area != c.want {
			t.Errorf("barbarian clvl %d life %d: picked %+v ok=%v, want area %d", c.lvl, c.life, got, ok, c.want)
		}
	}
}
