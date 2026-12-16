package bot

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// Owner 2026-12-14: the free Rogue is a quest reward, so merc.auto 0 does not hold it back. The claim runs by itself once,
// the player's order stays harmless (and is spent), and a known merc ends it (no double hire). Sorceress and Paladin.
func TestRogueClaimRunsEvenWhenMercAutoIsOff(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(class.String(), func(t *testing.T) {
			MercClaimOrder.Store(false)
			t.Cleanup(func() { MercClaimOrder.Store(false) })
			q := &fakeQuests{}
			q.set(task.QBurial, task.QuestState{Stage: task.StageCleared, Ev: task.EvMemory})
			g := newRig(t)
			if err := ApplyOverrides(g.r.e.Tune, map[string]float64{"merc.auto": 0}); err != nil {
				t.Fatal(err)
			}
			calls := 0
			g.r.d.Task = &TaskDeps{Quests: q, QuestsLive: true, ClaimMerc: func(context.Context) error { calls++; return nil }}
			g.w.set(func(w *world) { w.class, w.diff, w.area, w.level = class, 0, 1, 12 })
			s, _ := g.w.snapshot()
			g.r.obMu.Lock()
			g.r.ob.lastSnap = s
			g.r.obMu.Unlock()

			if !g.r.MercClaimOffer() {
				t.Fatal("no offer row: Blood Raven is dead, no merc was seen")
			}
			if !g.r.rogueClaimStep(t.Context(), s, control{}) || calls != 1 {
				t.Fatalf("no automatic claim with merc.auto 0 (%d)", calls)
			}
			g.clock.Sleep(claimBackoff * 2)
			g.r.merc.known = true // the Rogue is employed now: no second claim, no order left open
			MercClaimOrder.Store(true)
			if g.r.rogueClaimStep(t.Context(), s, control{}) || calls != 1 || MercClaimOrder.Load() {
				t.Fatalf("claimed again with a merc known (%d)", calls)
			}
			if g.r.OrderMercClaim() || g.r.MercClaimOffer() {
				t.Fatal("offer or order after the claim")
			}
		})
	}
}

// The claim is an act the player orders: with merc.enabled 0 (and merc.auto 0) no order means no claim, and the player's
// order is honoured anyway, once. Red on the merge's main guard alone, which returned on merc.enabled 0 before any order.
func TestRogueClaimOrderOverridesMercEnabledOff(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(class.String(), func(t *testing.T) {
			MercClaimOrder.Store(false)
			t.Cleanup(func() { MercClaimOrder.Store(false) })
			q := &fakeQuests{}
			q.set(task.QBurial, task.QuestState{Stage: task.StageCleared, Ev: task.EvMemory})
			g := newRig(t)
			if err := ApplyOverrides(g.r.e.Tune, map[string]float64{"merc.enabled": 0, "merc.auto": 0}); err != nil {
				t.Fatal(err)
			}
			calls := 0
			g.r.d.Task = &TaskDeps{Quests: q, QuestsLive: true, ClaimMerc: func(context.Context) error { calls++; return nil }}
			g.w.set(func(w *world) { w.class, w.diff, w.area, w.level = class, 0, 1, 12 })
			s, _ := g.w.snapshot()
			g.r.obMu.Lock()
			g.r.ob.lastSnap = s
			g.r.obMu.Unlock()

			if g.r.rogueClaimStep(t.Context(), s, control{}) || calls != 0 {
				t.Fatalf("no order, merc.enabled 0: claimed (%d)", calls)
			}
			if !g.r.OrderMercClaim() {
				t.Fatal("the order was not taken")
			}
			if !g.r.rogueClaimStep(t.Context(), s, control{}) || calls != 1 {
				t.Fatalf("the player's order was not honoured with merc.enabled 0 (%d)", calls)
			}
			if MercClaimOrder.Load() {
				t.Error("the order is not spent after the claim")
			}
			g.clock.Sleep(claimBackoff * 2)
			if g.r.rogueClaimStep(t.Context(), s, control{}) || calls != 1 {
				t.Fatalf("claimed again without a new order (%d)", calls)
			}
		})
	}
}

func TestMercClaimOfferNeedsBloodRavenAndNoMerc(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, tc := range []struct {
			name  string
			stage task.Stage
			diff  d2.Difficulty
			known bool
			want  bool
		}{
			{"cleared", task.StageCleared, 0, false, true},
			{"blood raven alive", task.StageStarted, 0, false, false},
			{"nightmare", task.StageCleared, 1, false, false},
			{"merc known", task.StageCleared, 0, true, false},
		} {
			t.Run(class.String()+"/"+tc.name, func(t *testing.T) {
				MercClaimOrder.Store(false)
				q := &fakeQuests{}
				q.set(task.QBurial, task.QuestState{Stage: tc.stage, Ev: task.EvMemory})
				g := newRig(t)
				if err := ApplyOverrides(g.r.e.Tune, map[string]float64{"merc.auto": 0}); err != nil {
					t.Fatal(err)
				}
				g.r.d.Task = &TaskDeps{Quests: q, QuestsLive: true, ClaimMerc: func(context.Context) error { return nil }}
				g.w.set(func(w *world) { w.class, w.diff, w.area, w.level = class, tc.diff, 1, 12 })
				g.r.merc.known = tc.known
				s, _ := g.w.snapshot()
				g.r.obMu.Lock()
				g.r.ob.lastSnap = s
				g.r.obMu.Unlock()
				if got := g.r.MercClaimOffer(); got != tc.want {
					t.Fatalf("offer %v, want %v", got, tc.want)
				}
				if got := g.r.OrderMercClaim(); got != tc.want {
					t.Fatalf("order %v, want %v", got, tc.want)
				}
				MercClaimOrder.Store(false)
			})
		}
	}
}

// The claim order is a town errand like the player's other orders: in the field the hero goes home at a safe moment (the
// errand trip, Town.ToTown), and not before the order, nor with merc.auto 1 (the claim step walks itself then). The automatic errand (rogueerrand_test.go) is off here.
func TestMercClaimOrderTakesTheHeroHomeLikeAnErrand(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(class.String(), func(t *testing.T) {
			MercClaimOrder.Store(false)
			t.Cleanup(func() { MercClaimOrder.Store(false) })
			q := &fakeQuests{}
			q.set(task.QBurial, task.QuestState{Stage: task.StageCleared, Ev: task.EvMemory})
			g := newRig(t)
			if err := ApplyOverrides(g.r.e.Tune, map[string]float64{"merc.auto": 0, "merc.claimErrandClvl": 0, "merc.claimErrandWaitMin": 0}); err != nil {
				t.Fatal(err)
			}
			g.r.d.Task = &TaskDeps{Quests: q, QuestsLive: true, ClaimMerc: func(context.Context) error { return nil }}
			g.w.set(func(w *world) { w.class, w.diff, w.area, w.level = class, 0, 2, 12 })
			s, _ := g.w.snapshot()
			g.r.obMu.Lock()
			g.r.ob.lastSnap = s
			g.r.obMu.Unlock()
			toTown := func() int {
				g.w.mu.Lock()
				defer g.w.mu.Unlock()
				n := 0
				for _, c := range g.w.calls {
					if c == "totown" {
						n++
					}
				}
				return n
			}
			if g.r.errandTripStep(t.Context(), s, control{}) || toTown() != 0 {
				t.Fatal("a trip home without an order")
			}
			if !g.r.OrderMercClaim() {
				t.Fatal("order refused")
			}
			if !g.r.errandTripStep(t.Context(), s, control{}) || toTown() != 1 {
				t.Fatalf("the order did not take the hero home (%d)", toTown())
			}
		})
	}
}

// merc.autoHire 0 (the default) silences the legacy hire chore, merc.autoHire 1 brings it back, for two classes.
func TestLegacyHireChoreFollowsAutoHire(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		rg := newRig(t)
		rg.r.d.Town = &mercTownFake{fakeTown: rg.town, hireOK: true}
		s := townSnap(areaLutGholein, 1000)
		s.Player.Class = class
		rg.r.resInput(s)
		rg.r.e.Clock.Sleep(mercGoneAfter)
		if got := rg.r.mercWanted(s); got != "" {
			t.Fatalf("%v: hire wanted with merc.autoHire 0: %q", class, got)
		}
		rg.r.e.Tune.Merc.AutoHire = 1
		if got := rg.r.mercWanted(s); got != "hire" {
			t.Fatalf("%v: no hire with merc.autoHire 1: %q", class, got)
		}
	}
}

// An unreadable quest word is still named as the gate with merc.auto 0, and a known merc clears an open order.
func TestRogueClaimGateIsNamedAndKnownMercClearsTheOrder(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(class.String(), func(t *testing.T) {
			MercClaimOrder.Store(false)
			t.Cleanup(func() { MercClaimOrder.Store(false) })
			g := newRig(t)
			buf := &logBuf{}
			g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
			if err := ApplyOverrides(g.r.e.Tune, map[string]float64{"merc.auto": 0}); err != nil {
				t.Fatal(err)
			}
			g.r.d.Task = &TaskDeps{Quests: &fakeQuests{}, QuestsLive: false, ClaimMerc: func(context.Context) error { return nil }}
			g.w.set(func(w *world) { w.class, w.diff, w.area, w.level = class, 0, 1, 12 })
			s, _ := g.w.snapshot()
			g.r.obMu.Lock()
			g.r.ob.lastSnap = s
			g.r.obMu.Unlock()
			for i := 0; i < 3; i++ {
				g.r.rogueClaimStep(t.Context(), s, control{})
			}
			if n := strings.Count(buf.b.String(), "free rogue claim blocked"); n != 1 || !strings.Contains(buf.b.String(), "unreadable") {
				t.Fatalf("want one named gate line, got %d: %s", n, buf.b.String())
			}
			MercClaimOrder.Store(true)
			g.r.merc.known = true
			g.r.rogueClaimStep(t.Context(), s, control{})
			if MercClaimOrder.Load() {
				t.Error("the claim order stays set after a merc became known")
			}
		})
	}
}

// A hero without a merc whose board no longer offers Blood Raven walks to her itself (seed 6104 of the 2026-12-16
// Andariel arm: dropped as optional after two parks, clvl 18 with no merc), for every class, once per backoff.
func TestMercDebtStepKillsBloodRaven(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, tc := range []struct {
			name  string
			stage task.Stage
			diff  d2.Difficulty
			known bool
			live  bool
			level int
			want  int
		}{
			{"owed", task.StageStarted, 0, false, true, 12, 1},
			{"too low", task.StageStarted, 0, false, true, 3, 0},
			{"already cleared", task.StageCleared, 0, false, true, 12, 0},
			{"merc known", task.StageStarted, 0, true, true, 12, 0},
			{"nightmare", task.StageStarted, 1, false, true, 12, 0},
			{"word unreadable", task.StageStarted, 0, false, false, 12, 0},
		} {
			t.Run(class.String()+"/"+tc.name, func(t *testing.T) {
				q := &fakeQuests{}
				q.set(task.QBurial, task.QuestState{Stage: tc.stage, Ev: task.EvMemory})
				g := newRig(t)
				runs, lvl := 0, tc.level
				g.r.loop.brWorldFn = func(context.Context) (task.World, error) { return brWorld(lvl), nil }
				g.r.d.Task = &TaskDeps{Quests: q, QuestsLive: tc.live, Boss: func(context.Context, string) error { runs++; return errors.New("boss run ended") }}
				g.w.set(func(w *world) { w.class, w.diff, w.area, w.level = class, tc.diff, areaBurialGround, tc.level })
				g.r.merc.known = tc.known
				s, _ := g.w.snapshot()
				g.r.obMu.Lock()
				g.r.ob.lastSnap = s
				g.r.obMu.Unlock()
				acts := taskActs{r: g.r}
				done, err := acts.mercDebtStep(t.Context(), s)
				if done != (tc.want == 1) || (err != nil) != (tc.want == 1) || runs != tc.want {
					t.Fatalf("done %v err %v runs %d, want %d", done, err, runs, tc.want)
				}
				if tc.want == 1 {
					if done, _ := acts.mercDebtStep(t.Context(), s); done || runs != 1 {
						t.Fatalf("retried inside the backoff: %d", runs)
					}
					g.clock.Sleep(claimBackoff + time.Second)
					lvl += 2 // a failed attempt waits for a level
					if done, _ := acts.mercDebtStep(t.Context(), s); !done || runs != 2 {
						t.Fatalf("no retry after the backoff: %d", runs)
					}
				}
			})
		}
	}
}
