package bot

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

type errandRig struct {
	g     *rig
	calls *int
}

func (e errandRig) toTown() int {
	e.g.w.mu.Lock()
	defer e.g.w.mu.Unlock()
	n := 0
	for _, c := range e.g.w.calls {
		if c == "totown" {
			n++
		}
	}
	return n
}

func newErrandRig(t *testing.T, class d2.Class, stage task.Stage, diff d2.Difficulty, area, level int) (errandRig, *d2.Snapshot) {
	t.Helper()
	MercClaimOrder.Store(false)
	t.Cleanup(func() { MercClaimOrder.Store(false) })
	q := &fakeQuests{}
	q.set(task.QBurial, task.QuestState{Stage: stage, Ev: task.EvMemory})
	g := newRig(t)
	calls := 0
	g.r.d.Task = &TaskDeps{Quests: q, QuestsLive: true, ClaimMerc: func(context.Context) error { calls++; return nil }}
	g.w.set(func(w *world) { w.class, w.diff, w.area, w.level = class, diff, area, level })
	s, _ := g.w.snapshot()
	g.r.obMu.Lock()
	g.r.ob.lastSnap = s
	g.r.obMu.Unlock()
	return errandRig{g, &calls}, s
}

// An untended Act 1 hero in the field goes home once for the free Rogue: at once below merc.claimErrandClvl, after
// merc.claimErrandWaitMin virtual minutes above it, never twice inside the gap. Sorceress and Paladin.
func TestRogueErrandTripBoundedByLevelAndWait(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(class.String()+"/low level", func(t *testing.T) {
			e, s := newErrandRig(t, class, task.StageCleared, 0, 2, 12)
			if !e.g.r.errandTripStep(t.Context(), s, control{}) || e.toTown() != 1 {
				t.Fatalf("a low hero did not go home (%d)", e.toTown())
			}
			e.g.clock.Sleep(time.Minute)
			if e.g.r.errandTripStep(t.Context(), s, control{}) || e.toTown() != 1 {
				t.Fatalf("a second trip inside the gap (%d)", e.toTown())
			}
			e.g.clock.Sleep(claimErrandGap)
			if !e.g.r.errandTripStep(t.Context(), s, control{}) || e.toTown() != 2 {
				t.Fatalf("no trip after the gap (%d)", e.toTown())
			}
		})
		t.Run(class.String()+"/high level waits", func(t *testing.T) {
			e, s := newErrandRig(t, class, task.StageCleared, 0, 2, 30)
			if e.g.r.errandTripStep(t.Context(), s, control{}) || e.toTown() != 0 {
				t.Fatal("a strong hero left at once")
			}
			e.g.clock.Sleep(time.Duration(e.g.r.e.Tune.Merc.ClaimErrandWaitMin)*time.Minute + time.Second)
			if !e.g.r.errandTripStep(t.Context(), s, control{}) || e.toTown() != 1 {
				t.Fatalf("no trip after the wait (%d)", e.toTown())
			}
		})
		for _, tc := range []struct {
			name  string
			stage task.Stage
			diff  d2.Difficulty
			area  int
			known bool
		}{
			{"blood raven alive", task.StageStarted, 0, 2, false},
			{"nightmare", task.StageCleared, 1, 2, false},
			{"act 2", task.StageCleared, 0, 45, false},
			{"merc known", task.StageCleared, 0, 2, true},
		} {
			t.Run(class.String()+"/none "+tc.name, func(t *testing.T) {
				e, s := newErrandRig(t, class, tc.stage, tc.diff, tc.area, 12)
				e.g.r.merc.known = tc.known
				e.g.clock.Sleep(time.Hour)
				if e.g.r.errandTripStep(t.Context(), s, control{}) || e.toTown() != 0 {
					t.Fatal("a trip home without an open claim")
				}
			})
		}
		t.Run(class.String()+"/knobs off", func(t *testing.T) {
			e, s := newErrandRig(t, class, task.StageCleared, 0, 2, 12)
			if err := ApplyOverrides(e.g.r.e.Tune, map[string]float64{"merc.claimErrandClvl": 0, "merc.claimErrandWaitMin": 0}); err != nil {
				t.Fatal(err)
			}
			e.g.clock.Sleep(10 * time.Hour)
			if e.g.r.errandTripStep(t.Context(), s, control{}) || e.toTown() != 0 {
				t.Fatal("a trip with both triggers off")
			}
		})
	}
}

// A town trip for chores walks the hero out again in one action, so the claim runs inside the trip (mercChore) on the first
// visit to the Rogue Encampment after the quest word allows it, and not in another act's town.
func TestRogueClaimInsideTownTrip(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, tc := range []struct {
			name string
			area int
			want int
		}{{"encampment", areaRogueEncampment, 1}, {"lut gholein", 40, 0}} {
			t.Run(class.String()+"/"+tc.name, func(t *testing.T) {
				e, s := newErrandRig(t, class, task.StageCleared, 0, tc.area, 14)
				e.g.r.mercChore(t.Context(), s)
				if *e.calls != tc.want {
					t.Fatalf("claims %d, want %d", *e.calls, tc.want)
				}
			})
		}
	}
}
