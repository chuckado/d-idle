package combat

import (
	"math"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/resource"
)

func guardMon(hit int) *data.Monster {
	m := &data.Monster{}
	m.A1Max[d2.Normal] = hit
	return m
}

func guardTargets(n int, m *data.Monster, elite bool) []Target {
	hs := make([]Target, n)
	for i := range hs {
		hs[i] = Target{Mon: m, Dist: 3, Elite: elite}
	}
	return hs
}

// portalDecision runs the whole path: build the guard from the hostiles, then decide with the pure survival rule at the
// given life, with a healing potion ready (the fallback when the cast is refused) and no rejuvenation. Mode 1 is the
// guard combat builds (bot.portalGuard graduated); mode 0 is the zero-value guard, the count rule that stays the
// fallback (and what resource callers without damage terms get).
func portalDecision(cls d2.Class, mode, life int, hs []Target) (SafetyAction, SafetyInput) {
	bt, ct := env.DefaultBotTuning(), env.DefaultCombatTuning()
	p := &d2.Player{Class: cls, Difficulty: d2.Normal}
	var belt Belt
	belt.Cols[0] = BeltColumn{PotionHealing, 3, 2, false}
	in := SafetyInput{Life: life, Max: 400, Belt: belt, InFight: true, HasPortal: true, HealReady: true, Tune: ct}
	in.Crowd, in.Adjacent = Crowd(p, hs, float64(ct.CrowdAdjacent))
	in.CastGuard = castGuard(nil, bt, ct, p, hs)
	if mode == 0 {
		in.CastGuard = resource.CastGuard{}
	}
	// no healing potion in the belt for the base decision: it opens a portal (decideBase), the guard may refuse it
	in.Belt = Belt{}
	a := Decide(in)
	return a, in
}

func TestPortalGuardTwoBuilds(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		weak, boss := guardMon(3), guardMon(120)
		cases := []struct {
			name string
			life int
			hs   []Target
			mode int
			want SafetyAction
		}{
			{"3 weak, old rule blocks", 200, guardTargets(3, weak, false), 0, Chicken},
			{"3 weak, new rule allows", 200, guardTargets(3, weak, false), 1, TownPortal},
			{"1 strong boss, old rule allows", 200, guardTargets(1, boss, true), 0, TownPortal},
			{"1 strong boss, new rule blocks", 200, guardTargets(1, boss, true), 1, Chicken},
			{"3 weak at low life, new blocks", 120, guardTargets(3, weak, false), 1, Chicken},
			{"unknown damage, 3 adjacent: old rule", 200, append(guardTargets(2, weak, false), Target{Dist: 3}), 1, Chicken},
			{"unknown damage, 1 adjacent: old rule allows", 200, []Target{{Dist: 3}}, 1, TownPortal},
		}
		for _, c := range cases {
			a, in := portalDecision(cls, c.mode, c.life, c.hs)
			if a != c.want {
				t.Errorf("%v %s: got %v want %v", cls, c.name, a, c.want)
			}
			if b, why := in.castBlocked(); b && why == "" {
				t.Errorf("%v %s: blocked without a reason", cls, c.name)
			}
		}
	}
}

// Mode 1 never allows a cast the old rule blocked unless every adjacent monster has a damage term and the sum is safe.
func TestPortalGuardNeverLooserWithoutTerms(t *testing.T) {
	hs := append(guardTargets(3, guardMon(6), false), Target{Dist: 3})
	_, in := portalDecision(d2.Paladin, 1, 200, hs)
	b, why := in.castBlocked()
	if !b || !strings.Contains(why, "count rule") {
		t.Fatalf("blocked=%v why=%q", b, why)
	}
}

func TestPortalGuardReason(t *testing.T) {
	_, in := portalDecision(d2.Sorceress, 1, 200, guardTargets(1, guardMon(120), true))
	if b, why := in.castBlocked(); !b || !strings.Contains(why, "expected damage") {
		t.Fatalf("blocked=%v why=%q", b, why)
	}
}

func pctDB() *data.DB {
	db := &data.DB{MonLevels: make([]*data.MonLevel, 13)}
	db.MonLevels[12] = &data.MonLevel{Level: 12, DM: [3]int{8, 11, 15}}
	return db
}

// Andariel Normal, copied from the extracted tables: 238 percent of the level 12 DM row (8) is 19 points, not 238.
func TestMonDmgPctSwitch(t *testing.T) {
	andy := &data.Monster{Key: "andariel"}
	andy.A1Max = [3]int{238, 220, 220}
	andy.Level = [3]int{12, 49, 75}
	hs := guardTargets(1, andy, false)
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		p := &d2.Player{Class: cls, Difficulty: d2.Normal}
		bt, ct := env.DefaultBotTuning(), env.DefaultCombatTuning()
		if bt.MonDmgPct != 0 {
			t.Fatalf("%v: the switch must default off", cls)
		}
		old := castGuard(pctDB(), bt, ct, p, hs)
		if want := 238 / 0.7; old.Incoming != want {
			t.Errorf("%v: switch off must keep the flat reading, got %v want %v", cls, old.Incoming, want)
		}
		bt.MonDmgPct = 1
		on := castGuard(pctDB(), bt, ct, p, hs)
		if want := 19 / 0.7; !on.DmgKnown || math.Abs(on.Incoming-want) > 1e-9 {
			t.Errorf("%v: switch on: %+v want incoming %v", cls, on, want)
		}
		if g := castGuard(nil, bt, ct, p, hs); g.DmgKnown {
			t.Errorf("%v: no monlvl table must fall back to the count rule, not read zero or flat", cls)
		}
	}
}

// escapelog: the escape-blocked verdict names the guard and never changes what Decide returns, for two builds.
func TestEscapeBlockedNamesGuardAndLeavesDecideAlone(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		weak := guardMon(3)
		// 3 adjacent with a damage term and mode 0: the count rule blocks the cast, a healing potion is ready
		a, in := portalDecision(cls, 0, 200, guardTargets(3, weak, false))
		if a != Chicken {
			t.Fatalf("%v: setup: %v", cls, a)
		}
		before := Decide(in)
		b, ok := EscapeBlocked(in, DrinkLife)
		if !ok || b.Guard != "meleeCastGuard" || b.Wanted != TownPortal || b.Reason == "" {
			t.Errorf("%v: got %+v ok=%v", cls, b, ok)
		}
		if Decide(in) != before {
			t.Errorf("%v: Decide changed after the verdict", cls)
		}
		if _, ok := EscapeBlocked(in, TownPortal); ok {
			t.Errorf("%v: an escape taken is not blocked", cls)
		}
		in.InFight = false
		if _, ok := EscapeBlocked(in, DrinkLife); ok {
			t.Errorf("%v: no fight, nothing to report", cls)
		}
		// at the chicken line with a ready rejuvenation the rule drinks it instead of leaving
		in2 := SafetyInput{Life: 20, Max: 100, InFight: true, RejuvReady: true, Tune: env.DefaultCombatTuning()}
		in2.Belt.Cols[0] = BeltColumn{PotionRejuv, 1, 2, false}
		if b, ok := EscapeBlocked(in2, Decide(in2)); !ok || b.Guard != "potionFirst" {
			t.Errorf("%v: chicken line: %+v ok=%v", cls, b, ok)
		}
	}
}
