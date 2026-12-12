package bot

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// Synthetic park check (Neo checklist item 10, docs/probes/park-synthetic-2026-12-10.md). Parked, the hero stands in town with
// the banner text and does not run the queued vault errands (Keep, scroll Identify, old Sell, Equip all go through
// VaultKeep.Run); when the gate opens they run. Two classes.
func TestSynthParkedHeroWaitsInTownAndQueuedErrandsWait(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g := pauseRig(t, class, 2)
		gate := &fakeCapGate{}
		g.r.SetPlayCap(gate)
		vk := &fakeVaultKeep{w: g.w, per: 5}
		g.r.d.VaultKeep = vk
		g.run()
		g.r.Start(reach(10))
		g.waitFor("exploring", func() bool { return g.w.count("explore") > 0 })

		gate.parked.Store(true)
		vk.n.Store(2)       // queued while parked
		vk.trip.Store(true) // even "Keep now" does not send a parked hero out or run the keeper
		g.waitFor("parked in town", func() bool { return g.inTown() && g.r.Status().Activity == "Parked: waiting for you" })
		time.Sleep(300 * time.Millisecond)
		if vk.runs.Load() != 0 || vk.Pending() != 2 {
			t.Fatalf("%v: a queued errand ran while parked (runs %d, pending %d)", class, vk.runs.Load(), vk.Pending())
		}
		if g.r.State() != StateInTown {
			t.Fatalf("%v: parked state %v, want in town", class, g.r.State())
		}

		gate.parked.Store(false) // a tap released the gate
		g.waitFor("queued errand runs", func() bool { return vk.runs.Load() >= 1 && vk.Pending() == 0 })
		g.finish()
	}
}

// A chores trip that runs while parked (potions, repair) must not run the player's queued vault errands in its settle stage:
// they wait for a tap (owner decision 2026-12-10). Sorceress and Paladin; the same trip unparked still runs them.
func TestParkedChoresTripDoesNotRunQueuedVaultErrands(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g := newRig(t)
		g.w.set(func(w *world) { w.class, w.area = class, 1 })
		g.r.poll()
		vk := &fakeVaultKeep{w: g.w, per: 2}
		vk.n.Store(1)
		g.r.d.VaultKeep = vk
		g.r.capParked.Store(true)
		g.r.loop.trip = &trip{plan: ChorePlan{Reason: "pack 85% full"}, returnTo: 2, stage: 2}
		g.r.advanceTrip(context.Background(), g.r.latest(), control{})
		if vk.runs.Load() != 0 || vk.Pending() != 1 {
			t.Fatalf("%v: a queued vault errand ran in a parked chores trip (runs %d)", class, vk.runs.Load())
		}
		g.r.capParked.Store(false)
		g.r.loop.trip = &trip{plan: ChorePlan{Reason: "pack 85% full"}, returnTo: 2, stage: 2}
		g.r.advanceTrip(context.Background(), g.r.latest(), control{})
		if vk.runs.Load() != 1 {
			t.Fatalf("%v: unparked, the errand must run (runs %d)", class, vk.runs.Load())
		}
	}
}
