package bot

import (
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// Knob boss.andarielGateFromPlan: off leaves the world untouched; on reads the class row of actgates.json, tested with the
// Sorceress and a second build (Barbarian: its own level, antidotes). An unknown class is an error that names it.
func TestFillAndarielPlan(t *testing.T) {
	g := campaignRig(t, &fakeQuests{}, 3)
	var off task.World
	g.r.fillAndarielPlan(&off, d2.Sorceress)
	if off.AndarielPlan != (task.AndarielPlan{}) {
		t.Fatalf("knob 0 filled the plan: %+v", off.AndarielPlan)
	}
	g.r.e.Tune.Boss.AndarielGateFromPlan = 1
	for _, c := range []struct {
		class                         d2.Class
		level, merc, potions, antidot int
	}{
		{d2.Sorceress, 18, 18, 6, 0},
		{d2.Barbarian, 16, 15, 6, 3},
	} {
		var w task.World
		g.r.fillAndarielPlan(&w, c.class)
		p := w.AndarielPlan
		if !p.On || p.Err != "" || p.Level != c.level || p.LevelMerc != c.merc || p.Potions != c.potions || p.Antidotes != c.antidot {
			t.Errorf("%v: %+v, want level %d/%d potions %d antidotes %d", c.class, p, c.level, c.merc, c.potions, c.antidot)
		}
	}
	var w task.World
	g.r.fillAndarielPlan(&w, d2.Class(99))
	if !w.AndarielPlan.On || !strings.Contains(w.AndarielPlan.Err, "unknown class") {
		t.Errorf("unknown class: %+v", w.AndarielPlan)
	}
}

// Knob route.catacombsMinHealing (card andfix P4): the Cathedral and Catacombs are not entered with fewer healing potions than the
// knob, the kit relax does not forgive it, a hero already inside is not sent out, and the other areas are untouched. Two builds.
func TestCatacombsEntryNeedsHealing(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, tc := range []struct {
			knob, potions, from, area int
			refused                   bool
		}{
			{0, 0, 0, 33, false}, // knob off: today's behaviour
			{3, 2, 0, 33, true},
			{3, 3, 0, 33, false},
			{3, 2, 0, 37, true},
			{3, 2, 0, 17, false},  // Burial Grounds is not a Catacombs area
			{3, 2, 34, 35, false}, // already inside
		} {
			g := admitRig(t, class, 25, 1, 176, tc.potions, true)
			g.r.e.Tune.Route.CatacombsMinHealing = tc.knob
			g.r.e.Tune.Route.KitRelaxMin = 1 // the relax never lifts this refusal
			s := g.r.latest()
			got := g.r.catacombsEntryWhy(s, tc.area, tc.from)
			if (got != "") != tc.refused || tc.refused && !strings.Contains(got, "catacombs entry needs 3 healing potions") {
				t.Errorf("%v %+v: %q", class, tc, got)
			}
			if tc.refused {
				if why := g.r.areaGuardWhy(s, tc.area); !strings.Contains(why, "catacombs entry") {
					t.Errorf("%v %+v: areaGuardWhy %q", class, tc, why)
				}
				if why := g.r.hopGuardWhy(s, tc.area, 5); !strings.Contains(why, "catacombs entry") {
					t.Errorf("%v %+v: hopGuardWhy %q", class, tc, why)
				}
			}
		}
	}
}

// Knob town.tripMaxPerHour (card andfix P2): routine potion trips are capped per game hour, emergency and sell trips never are.
func TestTripCapHoldsRoutineTripsOnly(t *testing.T) {
	g := admitRig(t, d2.Sorceress, 12, 3, 176, 4, true)
	r := g.r
	t0 := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	routine := ChorePlan{Potions: true, Reason: "[2 healing potions]"}
	sell := ChorePlan{Potions: true, Sell: true, Reason: "[inventory 90% full]"}
	if r.tripCapHeld(routine, false, t0) {
		t.Fatal("cap 0 holds")
	}
	r.e.Tune.Town.TripMaxPerHour = 2
	for i := 0; i < 2; i++ {
		now := t0.Add(time.Duration(i) * 10 * time.Minute)
		if r.tripCapHeld(routine, false, now) {
			t.Fatalf("trip %d held under the cap", i)
		}
		r.noteRoutineTrip(routine, false, now)
		r.noteRoutineTrip(sell, false, now) // never counted
	}
	now := t0.Add(30 * time.Minute)
	if !r.tripCapHeld(routine, false, now) {
		t.Error("third routine trip in the hour not held")
	}
	if r.tripCapHeld(routine, true, now) || r.tripCapHeld(sell, false, now) {
		t.Error("emergency or sell trip held")
	}
	if r.tripCapHeld(routine, false, t0.Add(75*time.Minute)) {
		t.Error("still held after the first trip left the hour window")
	}
}

// The gold floor of P2 needs no new knob: the resource policy already marks a potion trip futile under resource.tripMinGold, the
// healing-floor trigger wants resource.potionTripMinGold and the kit trip wants the price (V code, goal.go choresDue, kitgate.go).
// This pins the first: an empty purse with a potion in hand raises no resource trip, for two builds.
func TestEmptyPurseRaisesNoResourceTrip(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, gold := range []int{5, 500} {
			g := admitRig(t, class, 12, 3, 176, 1, true)
			g.w.set(func(w *world) { w.gold0 = gold })
			g.r.poll()
			plan, _, ok := g.r.choresDue(g.r.latest())
			if got := ok && strings.Contains(plan.Reason, "resource:"); got != (gold == 500) {
				t.Errorf("%v gold %d: due %v (%q)", class, gold, ok, plan.Reason)
			}
		}
	}
}
