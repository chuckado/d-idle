package bot

import (
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// The leveling loop claims Kashya's free Rogue once Blood Raven is dead (ADR 0006), for every class, once per backoff.
func TestRogueClaimAfterBloodRaven(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, tc := range []struct {
			name  string
			stage task.Stage
			diff  d2.Difficulty
			area  int
			known bool
			want  int
		}{
			{"cleared", task.StageCleared, 0, 1, false, 1},
			{"blood raven alive", task.StageStarted, 0, 1, false, 0},
			{"nightmare", task.StageCleared, 1, 1, false, 0},
			{"in the field", task.StageCleared, 0, 2, false, 0},
			{"merc known", task.StageCleared, 0, 1, true, 0},
		} {
			t.Run(class.String()+"/"+tc.name, func(t *testing.T) {
				q := &fakeQuests{}
				q.set(task.QBurial, task.QuestState{Stage: tc.stage, Ev: task.EvMemory})
				g := newRig(t)
				calls := 0
				g.r.d.Task = &TaskDeps{Quests: q, QuestsLive: true, ClaimMerc: func(context.Context) error { calls++; return nil }}
				g.w.set(func(w *world) { w.class, w.diff, w.area, w.level = class, tc.diff, tc.area, 12 })
				g.r.merc.known = tc.known
				s, _ := g.w.snapshot()
				g.r.obMu.Lock()
				g.r.ob.lastSnap = s
				g.r.obMu.Unlock()
				if got := g.r.rogueClaimStep(t.Context(), s, control{}); got != (tc.want == 1) || calls != tc.want {
					t.Fatalf("acted %v, claims %d, want %d", got, calls, tc.want)
				}
				if tc.want == 1 {
					if g.r.rogueClaimStep(t.Context(), s, control{}) || calls != 1 {
						t.Fatalf("retried inside the backoff: %d", calls)
					}
					g.clock.Sleep(claimBackoff + time.Second)
					g.r.rogueClaimStep(t.Context(), s, control{})
					if calls != 2 {
						t.Fatalf("no retry after the backoff: %d", calls)
					}
				}
			})
		}
	}
}

// A gate that stops the claim is named in the log, once per gate and backoff (Mac soak run F: silent for 38 minutes).
func TestRogueClaimNamesItsGate(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(class.String(), func(t *testing.T) {
			g := newRig(t)
			buf := &logBuf{}
			g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
			g.r.d.Task = &TaskDeps{Quests: &fakeQuests{}, QuestsLive: false, ClaimMerc: func(context.Context) error { return nil }}
			g.w.set(func(w *world) { w.class, w.area, w.level = class, 1, 12 })
			s, _ := g.w.snapshot()
			g.r.obMu.Lock()
			g.r.ob.lastSnap = s
			g.r.obMu.Unlock()
			for i := 0; i < 3; i++ {
				if g.r.rogueClaimStep(t.Context(), s, control{}) {
					t.Fatal("acted without a readable quest word")
				}
			}
			if n := strings.Count(buf.b.String(), "free rogue claim blocked"); n != 1 || !strings.Contains(buf.b.String(), "unreadable") {
				t.Fatalf("want one named gate line, got %d: %s", n, buf.b.String())
			}
		})
	}
}
