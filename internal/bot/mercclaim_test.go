package bot

import (
	"context"
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// Card mercplayer: with merc.auto 0 the free Rogue is the player's order. No claim by itself, one claim after the order, the
// order is spent by it; merc.auto 1 claims as before. Both a caster and a melee hero.
func TestRogueClaimIsThePlayersOrderWhenMercAutoIsOff(t *testing.T) {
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

			if g.r.rogueClaimStep(t.Context(), s, control{}) || calls != 0 {
				t.Fatalf("claimed by itself with merc.auto 0 (%d)", calls)
			}
			if !g.r.MercClaimOffer() {
				t.Fatal("no offer: Blood Raven is dead, no merc was seen")
			}
			if !g.r.OrderMercClaim() || g.r.MercClaimOffer() {
				t.Fatal("the order was not taken, or the row stays after it")
			}
			if !g.r.rogueClaimStep(t.Context(), s, control{}) || calls != 1 {
				t.Fatalf("the order did not claim (%d)", calls)
			}
			if MercClaimOrder.Load() {
				t.Error("the order is not spent after the claim")
			}
			g.clock.Sleep(claimBackoff * 2)
			if g.r.rogueClaimStep(t.Context(), s, control{}) || calls != 1 {
				t.Fatalf("claimed again without a new order (%d)", calls)
			}
			// the unlock: merc.auto 1 is the old behaviour
			if err := ApplyOverrides(g.r.e.Tune, map[string]float64{"merc.auto": 1}); err != nil {
				t.Fatal(err)
			}
			if !g.r.rogueClaimStep(t.Context(), s, control{}) || calls != 2 {
				t.Fatalf("merc.auto 1 did not claim (%d)", calls)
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
// errand trip, Town.ToTown), and not before the order, nor with merc.auto 1 (the claim step walks itself then).
func TestMercClaimOrderTakesTheHeroHomeLikeAnErrand(t *testing.T) {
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

// The manual wait is named in the log (rate-limited), and an open order dies when a merc is known first.
func TestRogueClaimManualWaitIsLoggedAndKnownMercClearsTheOrder(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		t.Run(class.String(), func(t *testing.T) {
			MercClaimOrder.Store(false)
			t.Cleanup(func() { MercClaimOrder.Store(false) })
			q := &fakeQuests{}
			q.set(task.QBurial, task.QuestState{Stage: task.StageCleared, Ev: task.EvMemory})
			g := newRig(t)
			buf := &logBuf{}
			g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
			if err := ApplyOverrides(g.r.e.Tune, map[string]float64{"merc.auto": 0}); err != nil {
				t.Fatal(err)
			}
			g.r.d.Task = &TaskDeps{Quests: q, QuestsLive: true, ClaimMerc: func(context.Context) error { return nil }}
			g.w.set(func(w *world) { w.class, w.diff, w.area, w.level = class, 0, 1, 12 })
			s, _ := g.w.snapshot()
			g.r.obMu.Lock()
			g.r.ob.lastSnap = s
			g.r.obMu.Unlock()
			for i := 0; i < 3; i++ {
				g.r.rogueClaimStep(t.Context(), s, control{})
			}
			if n := strings.Count(buf.b.String(), "free rogue claim blocked"); n != 1 || !strings.Contains(buf.b.String(), "player") {
				t.Fatalf("want one named wait line, got %d: %s", n, buf.b.String())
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
