package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// dangerHarness is a harness with real monstats rows for the Fallen and the Zombie and the danger tables of the tests.
func dangerHarness(t *testing.T, class d2.Class, on bool) *harness {
	t.Helper()
	old := dangerTables
	dangerTables = testDangerTables()
	t.Cleanup(func() { dangerTables = old })
	h := newHarness(t)
	h.f.SetHardcore(true) // pins the hardcore exit rule (softcorereflex_test.go has the softcore one)
	cat := testCatalog()
	cat.Monsters[clsFallen] = rowFallen()
	cat.Monsters[clsShaman] = rowZombie()
	h.f.SetCatalog(cat)
	if on {
		h.f.e.Tune.Combat.DangerScore = 1
	}
	h.s.class = class
	return h
}

func dangerSnap(h *harness, life, max int) *d2.Snapshot {
	snap, _ := h.s.snapshot()
	snap.Player.Life, snap.Player.MaxLife = life, max
	return snap
}

// The Neo situation (docs/probes/neo-incident-2026-12-05.md): a hero at 35 percent with six melee Fallen adjacent and no
// potion ready. Today (score off) the count rule sees 6 hostiles (a crowd needs 8) and the 55 percent line has no potion:
// with a scroll the portal is chosen and the cast guard turns it into leaving the game; without one the decision is nothing
// and the hero stands in the pack (the Neo case). With the score on, 6 x 1.33 x 0.8 x 3 damage against 13 life above the
// chicken line is a score over 1: a step away, chosen at once, in both cases. Two classes.
func TestNeoSituationLeavesEarlyWithTheScore(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, on := range []bool{false, true} {
			for _, scroll := range []bool{false, true} {
				h := dangerHarness(t, class, on)
				h.s.noTP = !scroll
				for i := 0; i < 6; i++ {
					h.s.addMon(uint32(10+i), clsFallen, 101+float64(i%3), 99+float64(i%2), 30, 5, 5)
				}
				a := h.f.Safety(dangerSnap(h, 46, 132))
				want := SafetyNone
				if scroll {
					want = Chicken
				}
				if on {
					want = CrowdRetreat
				}
				if a != want {
					t.Errorf("%v score on=%v scroll=%v: %v, want %v", class, on, scroll, a, want)
				}
			}
		}
	}
}

// With a potion ready the same pack gets a drink first; the early drink line (score 60 to 100 percent) drinks at 70
// percent life where the old 55 percent line would not.
func TestDangerDrinksFirstAndEarly(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		h := dangerHarness(t, class, true)
		h.s.stock(itHP1, 0, 3)
		for i := 0; i < 6; i++ {
			h.s.addMon(uint32(10+i), clsFallen, 101+float64(i%3), 99+float64(i%2), 30, 5, 5)
		}
		if a := h.f.Safety(dangerSnap(h, 46, 132)); a != DrinkLife {
			t.Errorf("%v at 35 percent with a potion: %v", class, a)
		}
		// 70 percent: headroom 92 - 33 = 59, damage 19.5: score 0.33, below the early line: nothing, as today
		if a := h.f.Safety(dangerSnap(h, 92, 132)); a != SafetyNone {
			t.Errorf("%v at 70 percent: %v", class, a)
		}
		// 45 percent: headroom 59 - 33 = 26, score 0.75: drinks early (the old line would drink at 55 too: same here)
		// and at 58 percent (headroom 43, score 0.45) the score stays quiet while the old line does too.
		if a := h.f.Safety(dangerSnap(h, 59, 132)); a != DrinkLife {
			t.Errorf("%v at 45 percent: %v", class, a)
		}
	}
}

// A lone Zombie at 60 percent life is fought with the score on, exactly as with it off.
func TestLoneZombieAt60PercentFights(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, on := range []bool{false, true} {
			h := dangerHarness(t, class, on)
			h.s.stock(itHP1, 0, 3)
			h.s.addMon(10, clsShaman, 102, 100, 30, 5, 3)
			if a := h.f.Safety(dangerSnap(h, 79, 132)); a != SafetyNone {
				t.Errorf("%v score on=%v: %v, want a fight", class, on, a)
			}
		}
	}
}

// With a monster that has no damage term the score is unknown and the old rules decide alone (the same answers as off).
func TestDangerFallsBackWhenAMonsterHasNoDamageTerm(t *testing.T) {
	h := dangerHarness(t, d2.Paladin, true)
	h.s.noTP = true
	cat := testCatalog() // the plain test rows carry no damage columns
	h.f.SetCatalog(cat)
	for i := 0; i < 6; i++ {
		h.s.addMon(uint32(10+i), clsFallen, 101+float64(i%3), 99+float64(i%2), 30, 5, 5)
	}
	if a := h.f.Safety(dangerSnap(h, 46, 132)); a != SafetyNone {
		t.Errorf("unknown damage should leave the old decision (nothing), got %v", a)
	}
}
