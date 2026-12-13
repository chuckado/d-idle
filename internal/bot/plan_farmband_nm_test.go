package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/plandata"
)

type heroCase struct{ res, poison, life int } // res and poison are DISPLAYED (d2d Player.Resist)

// Card past30b: the gated Nightmare farm bands of the two one-class families (sorceress, paladin). Each class is
// picked at clvl 31 and 36 (no gated row yet: the shipped rows decide), and at 41, 44 with a hero that meets the gates
// and one that does not (the shipped row of the previous band).
func TestFarmBandNightmareGated(t *testing.T) {
	p, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.ApplyFarmBand(); err != nil {
		t.Fatal(err)
	}
	opt := func(class string, h *heroCase) PickOptions {
		o := PickOptions{Class: class, FullKit: true, Merc: true}
		if h != nil {
			o.Hero = &plandata.HeroStats{Fire: h.res, Cold: h.res, Lightning: h.res, Poison: h.poison, MaxLife: h.life}
		}
		return o
	}
	for _, c := range []struct {
		class string
		life  int // life per clvl the family's floor uses
	}{{"sorceress", 10}, {"paladin", 13}} {
		for _, l := range []int{31, 36} {
			gotNil, _ := p.Pick("nightmare", l, opt(c.class, nil))
			got, _ := p.Pick("nightmare", l, opt(c.class, &heroCase{res: 75, poison: 75, life: 9999}))
			if gotNil != got {
				t.Errorf("%s clvl %d: a strong hero changed the pick %v -> %v (no gated row holds this level)", c.class, l, gotNil.Name, got.Name)
			}
		}
		weak := &heroCase{res: -11, poison: -40, life: c.life * 41}
		a1 := &heroCase{res: -10, poison: -40, life: c.life * 41}
		base41, _ := p.Pick("nightmare", 41, opt(c.class, weak))
		if base41.Area == 7 || base41.Area == 13 {
			t.Errorf("%s clvl 41 below the floor took the gated row: %s", c.class, base41.Name)
		}
		if st, _ := p.Pick("nightmare", 41, opt(c.class, a1)); st.Area != 7 && st.Area != 13 {
			t.Errorf("%s clvl 41 meeting the Act 1 floor: got %s, want Tamoe or Cave 2", c.class, st.Name)
		}
		if st, _ := p.Pick("nightmare", 41, opt(c.class, nil)); st.Area == 7 || st.Area == 13 {
			t.Errorf("%s clvl 41 with no reading took a gated row", c.class)
		}
		// Past the band window the shipped ungated row of the later order decides (Ancient Tunnels at 44).
		if st, _ := p.Pick("nightmare", 44, opt(c.class, a1)); st.Area != 65 {
			t.Errorf("%s clvl 44: got %s, want the shipped row Ancient Tunnels", c.class, st.Name)
		}
		// Life floor: resists fine, life one short at clvl 41.
		short := &heroCase{res: -10, poison: -40, life: c.life*40 - 1}
		if st, _ := p.Pick("nightmare", 41, opt(c.class, short)); st.Area == 7 || st.Area == 13 {
			t.Errorf("%s clvl 41 one life short of the floor took the gated row", c.class)
		}
	}
	// A class outside the two families keeps the shipped Nightmare rows.
	strong := &heroCase{res: 75, poison: 75, life: 9999}
	for _, class := range []string{"necromancer", "barbarian"} {
		if st, _ := p.Pick("nightmare", 44, opt(class, strong)); st.Area == 7 || st.Area == 13 {
			t.Errorf("%s took a band meant for sorceress and paladin: %s", class, st.Name)
		}
	}
}

// d2d reports the DISPLAYED resist: raw 30 plus the Nightmare penalty -40 is -10, which meets the -10 floor; raw 29
// reads -11 and misses; one poison point short (-41) and one resist missing on a single element also miss.
func TestFarmBandNightmareGatedDisplayedSnapshot(t *testing.T) {
	p, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.ApplyFarmBand(); err != nil {
		t.Fatal(err)
	}
	snap := func(life, fire, cold, light, poison int) *d2.Snapshot {
		return &d2.Snapshot{Player: &d2.Player{MaxLife: life, Resist: d2.Resists{Fire: fire, Cold: cold, Lightning: light, Poison: poison}}}
	}
	const pen = -40
	for _, c := range []struct {
		class string
		life  int
	}{{"sorceress", 10}, {"paladin", 13}} {
		pick := func(s *d2.Snapshot) int {
			st, _ := p.Pick("nightmare", 41, PickOptions{Class: c.class, FullKit: true, Merc: true, Hero: farmHero(s)})
			return st.Area
		}
		gated := func(a int) bool { return a == 7 || a == 13 }
		l := c.life * 41
		if !gated(pick(snap(l, 30+pen, 30+pen, 30+pen, 0+pen))) {
			t.Errorf("%s: raw 30 (displayed -10) on all three, no poison gear: gated row not taken", c.class)
		}
		if gated(pick(snap(l, 29+pen, 30+pen, 30+pen, pen))) {
			t.Errorf("%s: displayed -11 fire took the gated row", c.class)
		}
		if gated(pick(snap(l, -10, -10, -10, -41))) {
			t.Errorf("%s: displayed poison -41 took the gated row", c.class)
		}
	}
}
