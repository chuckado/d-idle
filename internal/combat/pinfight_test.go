package combat

import (
	"testing"
	"time"

	"d2lod-bot/internal/d2"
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
