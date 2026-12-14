package boss

import (
	"context"
	"errors"
	"testing"
	"time"
)

// yduel is a duel whose fighter takes the row's retreat line (RetreatYielder) and ends a slice on it.
type yduel struct {
	*duel
	crowd int // adds around the hero, as the fighter counts them
	lines int // YieldBelow calls
}

func (d *yduel) YieldBelow(line func(lifePct int, crowd func(radius int) int) bool) func() {
	d.lines++
	d.stepHook = func() bool { return line(d.life*100/d.max, func(int) int { return d.crowd }) }
	return func() { d.stepHook = nil }
}

// The yield line is the row's own retreat line, raised by its crowd line, and only while a trip is left: Paladin and Sorceress
// rows (card sorcstandoff).
func TestYieldLineFollowsTheRow(t *testing.T) {
	for _, c := range []struct {
		class         string
		melee         bool
		life, crowd   int
		tripsUsed     int
		want          bool
		wantForcedAct bool
	}{
		{"paladin", true, 60, 8, 0, false, false}, // card andfix P1: the crowd line no longer fires at 60
		{"paladin", true, 44, 8, 0, true, true},
		{"paladin", true, 60, 2, 0, false, false},
		{"paladin", true, 40, 0, 0, true, true},
		{"paladin", true, 40, 0, 5, false, false}, // trips used up: the script's own lines decide
		{"sorceress", false, 60, 8, 0, false, false},
		{"sorceress", false, 44, 8, 0, true, true},
		{"sorceress", false, 60, 2, 0, false, false},
		{"sorceress", false, 35, 0, 0, true, true},
		{"sorceress", false, 35, 0, 3, false, false},
	} {
		d := newDuel(200, 1, 1, c.melee)
		d.class = c.class
		e, ok, err := pickEncounter(NameAndariel, Hero{Class: c.class, Melee: c.melee})
		if !ok || err != nil {
			t.Fatalf("%s: no row (%v)", c.class, err)
		}
		r := &runner{s: andariel(), w: d.fake, a: d, o: Opts{Behaviour: true}.withDefaults(), enc: &e, portal: true, trips: c.tripsUsed}
		r.st.cd = map[string]time.Time{}
		got := r.yieldLine(c.life, func(int) int { return c.crowd })
		if got != c.want {
			t.Errorf("%s life %d crowd %d trips %d: yield %v, want %v", c.class, c.life, c.crowd, c.tripsUsed, got, c.want)
		}
		// the runner acts on the fighter's word even when its own view has the hero above the line (healed by a potion since)
		d.life = d.max
		acted, err := r.stageRetreat(context.Background(), View{Life: d.max, Max: d.max})
		if err != nil || acted != c.wantForcedAct {
			t.Errorf("%s life %d crowd %d: stageRetreat after the yield acted %v (%v), want %v", c.class, c.life, c.crowd, acted, err, c.wantForcedAct)
		}
		if r.yielded {
			t.Errorf("%s: yield flag not cleared", c.class)
		}
	}
}

// A lockstep lab runs ten game seconds in one wall slice: without the yield the hero dies inside a slice and the retreat line is
// never read under it (V earned seed 2710: death; a bigger pool reaches the leave line first); with it the slice ends on the line and the runner takes its portal. Two builds.
func TestYieldEndsALongSliceInTime(t *testing.T) {
	for _, c := range []struct {
		class string
		melee bool
		life  int
		dps   int
	}{
		{"paladin", true, 250, 12},
		{"sorceress", false, 170, 8},
	} {
		for _, yield := range []bool{false, true} {
			d := newDuel(c.life, 45, c.dps, c.melee)
			d.class, d.scale = c.class, 10
			s := andariel()
			s.Kite = nil
			var acts Actions = d
			yd := &yduel{duel: d}
			if yield {
				acts = yd
			}
			res, err := Run(context.Background(), s, d.fake, acts, Opts{RetreatForce: true, Behaviour: true})
			if !yield {
				if d.trips != 0 || !errors.Is(err, ErrDead) && !errors.Is(err, ErrChicken) {
					t.Errorf("%s no yield: trips %d err %v, want the run lost inside the slice (death or leave)", c.class, d.trips, err)
				}
				continue
			}
			if yd.lines == 0 || d.trips == 0 || !has(res, "stage-retreat") {
				t.Errorf("%s yield: lines %d trips %d phases %v err %v", c.class, yd.lines, d.trips, res.Phases, err)
			}
			if d.did("yield") == 0 {
				t.Errorf("%s yield: no slice ended on the line: %v", c.class, d.log)
			}
		}
	}
}

// The restock visit at the door also goes for healing potions under the row's pullMinPotions (card sorcstandoff: the earned
// Sorceress entered with 3 while the gate wants 6); a full belt and a full antidote kit go straight on. Two builds.
func TestRestockVisitTopsUpPotionsAtTheDoor(t *testing.T) {
	for _, class := range []string{"paladin", "sorceress"} {
		for _, pots := range []int{3, 6} {
			d := newDuel(250, 1, 12, class == "paladin")
			d.class, d.pos, d.antidotes, d.potions = class, Pt{181, 342}, 8, pots
			s := andariel()
			s.Kite = nil
			res, err := Run(context.Background(), s, d.fake, d, Opts{RetreatForce: true, Behaviour: true, Restock: true})
			if err != nil {
				t.Fatalf("%s %d: %v %v", class, pots, err, d.log)
			}
			if want := pots < 6; has(res, "restock-visit") != want {
				t.Errorf("%s potions %d: restock-visit %v, want %v (%v)", class, pots, has(res, "restock-visit"), want, res.Phases)
			}
		}
	}
}
