package combat

import (
	"context"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// pinSnap is a hero ringed by eight monsters at contact distance.
func pinSnap(h *harness) (*d2.Snapshot, []Target) {
	for i := 0; i < 8; i++ {
		dx, dy := []float64{1, 1, 0, -1, -1, -1, 0, 1}[i], []float64{0, 1, 1, 1, 0, -1, -1, -1}[i]
		h.s.addMon(uint32(10+i), clsFallen, 100+dx, 100+dy, 40, 1, 0)
	}
	snap, _ := h.s.snapshot()
	return snap, Hostiles(snap, h.f.hostileCtx(snap.Player))
}

func TestPinFightSwingsWhenWedged(t *testing.T) {
	h := newHarness(t)
	snap, cand := pinSnap(h)
	st := newFightState()
	st.lastCastAt = h.f.now().Add(-pinIdleSec * time.Second)
	handled, err := h.f.pinFight(snap, cand, st)
	if err != nil || !handled {
		t.Fatalf("handled=%v err=%v: a wedged hero must swing at once", handled, err)
	}
	if st.casts != 1 || st.forced != 1 {
		t.Fatalf("casts=%d forced=%d", st.casts, st.forced)
	}
}

func TestPinFightWaitsForTheIdleWindow(t *testing.T) {
	h := newHarness(t)
	snap, cand := pinSnap(h)
	st := newFightState()
	st.lastCastAt = h.f.now().Add(-2 * time.Second)
	if handled, _ := h.f.pinFight(snap, cand, st); handled {
		t.Fatal("2 s without an attack is not wedged")
	}
}

func TestPinFightNeedsContact(t *testing.T) {
	h := newHarness(t)
	h.s.addMon(10, clsFallen, 108, 100, 40, 1, 0)
	snap, _ := h.s.snapshot()
	cand := Hostiles(snap, h.f.hostileCtx(snap.Player))
	st := newFightState()
	st.lastCastAt = h.f.now().Add(-30 * time.Second)
	if handled, _ := h.f.pinFight(snap, cand, st); handled {
		t.Fatal("a far monster is not a pin")
	}
}

// Without mana the free basic attack still swings (build-independent: no skill of the class is named).
func TestPinFightNoManaStillSwings(t *testing.T) {
	h := newHarness(t)
	h.s.mana = 0
	snap, cand := pinSnap(h)
	st := newFightState()
	st.lastCastAt = h.f.now().Add(-6 * time.Second)
	if handled, err := h.f.pinFight(snap, cand, st); err != nil || !handled {
		t.Fatalf("handled=%v err=%v", handled, err)
	}
}

// The fight loop calls pinFight: a ring of contact hostiles that the other branches never attack (the sim hero cannot
// hurt them: no swing lands, no cast is taken for them) still gets swung at once the idle window has passed.
func TestPinFightWiredIntoClear(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		// A 30 s cast gap stands in for any wedge: every normal branch waits, so only pinFight can swing.
		h := newHarness(t, func(tu *env.Tuning) { tu.Combat.CastGapMs, tu.Combat.CastPerSkill = 30000, 0 })
		h.s.mana = 0
		h.s.class = class
		buf := logTo(h)
		h.s.addMon(10, clsFallen, 101, 100, 400, 0, 0)
		h.f.Clear(context.Background(), ClearOpts{Timeout: 12 * time.Second})
		if !strings.Contains(buf.String(), "pinfight") {
			t.Errorf("%v: no pinfight decision\n%s", class, buf.String())
		}
	}
}
