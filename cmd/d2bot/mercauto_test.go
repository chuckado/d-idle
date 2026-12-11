package main

import (
	"context"
	"d2lod-bot/internal/quest"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/merc"
	"d2lod-bot/internal/watch"
)

func setMercAuto(t *testing.T, w *mercWire, on float64, more ...any) {
	t.Helper()
	m := map[string]float64{"merc.auto": on}
	for i := 0; i+1 < len(more); i += 2 {
		m[more[i].(string)] = more[i+1].(float64)
	}
	if err := bot.ApplyOverrides(w.e.Tune, m); err != nil {
		t.Fatal(err)
	}
}

// Card mercplayer: merc.auto 0 means the bot never revives, hires or detours for gold by itself; merc.auto 1 is the old
// behaviour. Caster and melee hero.
func TestMercAutoOffNothingActsByItself(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		rd := &fakeReader{st: merc.MercState{Known: true, Owned: true, Level: 10}} // dead, price 750
		rev := &fakeReviver{paid: 750}
		w, _, _ := testWire(t, rd, rev)
		setMercAuto(t, w, 0)
		s := townSnap(9000, true)
		s.Player.Class = cls
		w.e.Read = snapOnly{s: s}
		inner := &planRec{}
		mt := &mercTown{Townsman: inner, w: w}
		if _, err := mt.Chores(context.Background(), bot.ChorePlan{Potions: true}); err != nil {
			t.Fatal(err)
		}
		if rev.calls != 0 {
			t.Fatalf("%v: revived by itself with merc.auto 0", cls)
		}
		if h := inner.got.Revive; h != nil && h.ReviveDue(s) {
			t.Fatalf("%v: the revive hook is due with merc.auto 0", cls)
		}
		if w.ReviveFirst(context.Background(), s) != "" || w.ReviveStep(context.Background(), s) != "" {
			t.Fatalf("%v: a revive step acted", cls)
		}
		if w.GoldFarm(townSnap(10, true)) {
			t.Errorf("%v: the gold farm detour is on for a merc nobody asked to revive", cls)
		}
		setMercAuto(t, w, 1)
		if got := w.ReviveFirst(context.Background(), s); got != "merc revived" || rev.calls != 1 {
			t.Fatalf("%v: merc.auto 1 did not revive: %q calls %d", cls, got, rev.calls)
		}
	}
}

func TestMercAutoOffNoHireByItself(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		w, _, _ := testWire(t, &fakeReader{st: merc.MercState{Known: true}}, nil)
		h := &fakeHirer{rows: desertRows, paid: 402}
		w.hirer = h
		s := lutSnap(5000)
		s.Player.Class = cls
		// merc.autoHire 0 (the default): neither merc.auto 0 nor merc.auto 1 hires; hiring stays the player's.
		for _, auto := range []float64{0, 1} {
			setMercAuto(t, w, auto, "merc.autoHire", 0.0)
			if got := w.HireStep(context.Background(), s); got != "" || len(h.hired) != 0 {
				t.Fatalf("%v: hired by itself with merc.auto %v and merc.autoHire 0: %q %v", cls, auto, got, h.hired)
			}
		}
		setMercAuto(t, w, 1, "merc.autoHire", 1.0)
		if got := w.HireStep(context.Background(), s); got != "merc hired" {
			t.Fatalf("%v: merc.autoHire 1 did not hire: %q", cls, got)
		}
	}
}

// merc.autoHire gates the rehire the same way (the ratio-3 rehire fixture of mercrehire_test.go), and leaves revive to merc.auto.
func TestMercAutoHireGatesRehireNotRevive(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		w, _, _ := testWire(t, &fakeReader{st: deadBare()}, &fakeReviver{paid: 1080})
		w.knobs.RehireRatio = 3
		h := &fakeHirer{rows: rehireRows, paid: 350}
		w.rehirer = h
		setMercAuto(t, w, 1, "merc.autoHire", 0.0)
		if got := w.ReviveStep(context.Background(), rehireSnap(cls, 3000)); got != "merc revived" || len(h.hired) != 0 {
			t.Fatalf("%v: rehired by itself with merc.autoHire 0: %q %v", cls, got, h.hired)
		}
		w, _, _ = testWire(t, &fakeReader{st: deadBare()}, &fakeReviver{paid: 1080})
		w.knobs.RehireRatio = 3
		w.rehirer = &fakeHirer{rows: rehireRows, paid: 350}
		setMercAuto(t, w, 1, "merc.autoHire", 1.0)
		if got := w.ReviveStep(context.Background(), rehireSnap(cls, 3000)); got != "merc rehired" {
			t.Fatalf("%v: merc.autoHire 1 did not rehire: %q", cls, got)
		}
	}
}

// The dead merc's row: only while the bot leaves him to the player, one Revive verb on the desk's own route, no row for
// a merc that lives, none while a request runs; no hire row exists (no route to post).
func TestDeadRow(t *testing.T) {
	view := func(v merc.PlayerView) func() (merc.PlayerView, *mercWire) {
		return func() (merc.PlayerView, *mercWire) { return v, &mercWire{} }
	}
	yes, no := func() bool { return true }, func() bool { return false }
	dead := merc.PlayerView{State: "dead", Price: 750, Gold: 900, Need: 750, Button: merc.Button{Action: merc.ActionRequest, Enabled: true}}
	if _, ok := mercDeadNeed(no, view(dead)); ok {
		t.Error("a row after the unlock (merc.auto 1)")
	}
	if _, ok := mercDeadNeed(nil, view(dead)); ok {
		t.Error("a row without a source")
	}
	if _, ok := mercDeadNeed(yes, func() (merc.PlayerView, *mercWire) { return dead, nil }); ok {
		t.Error("a row while the desk is off")
	}
	n, ok := mercDeadNeed(yes, view(dead))
	if !ok || n.ID != "merc:dead" || len(n.Actions) != 1 || n.Actions[0].Post != "/api/merc/revive" || !strings.Contains(n.Text, "750") {
		t.Fatalf("row %+v", n)
	}
	for _, p := range watch.MercPostRoutes {
		if p == n.Actions[0].Post {
			goto mounted
		}
	}
	t.Errorf("%s is not a mounted merc route", n.Actions[0].Post)
mounted:
	alive := dead
	alive.State = "alive"
	if _, ok := mercDeadNeed(yes, view(alive)); ok {
		t.Error("a row for a living merc")
	}
	busy := dead
	busy.Request = &merc.PlayerRequest{State: merc.ReqQueued}
	if _, ok := mercDeadNeed(yes, view(busy)); ok {
		t.Error("a row while a request is queued")
	}
	poor := dead
	poor.Gold, poor.Button = 300, merc.Button{Action: merc.ActionNone, Reason: "not enough gold"}
	n, ok = mercDeadNeed(yes, view(poor))
	if !ok || len(n.Actions) != 0 || !strings.Contains(n.Sub, "450 more gold") {
		t.Fatalf("poor row %+v", n)
	}
}

// The player's Revive order works with merc.auto 0, and the purse share does not apply to it.
func TestPlayerReviveStillWorksWithMercAutoOff(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		r := newPlayerRig(t, class, 1000, deadMerc) // price 750 is 75 percent of the purse
		setMercAuto(t, r.w, 0, "merc.revivePursePct", 50.0)
		api := mercAPIAdapter{}
		if _, err := api.Request(); err != nil {
			t.Fatalf("%v: %v", class, err)
		}
		r.hero.Player.Area = 1
		out := r.gear.RunPending(context.Background())
		if r.rev.calls != 1 || len(out) != 1 || !strings.Contains(out[0], "merc revived") {
			t.Fatalf("%v: calls %d out %v", class, r.rev.calls, out)
		}
		latestMerc.Store(nil)
	}
}

// The automatic revive keeps to merc.revivePursePct of the gold held (the 22 revives for 19k gold of #2820).
func TestAutoReviveStaysWithinThePurseShare(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		rd := &fakeReader{st: merc.MercState{Known: true, Owned: true, Level: 10}} // price 750
		rev := &fakeReviver{paid: 750}
		w, _, _ := testWire(t, rd, rev)
		setMercAuto(t, w, 1, "merc.revivePursePct", 50.0)
		s := townSnap(1000, true)
		s.Player.Class = cls
		if got := w.ReviveStep(context.Background(), s); !strings.Contains(got, merc.ReasonPurse) || rev.calls != 0 {
			t.Fatalf("%v: 750 of 1000 gold is over half the purse: %q calls %d", cls, got, rev.calls)
		}
		s = townSnap(1500, true)
		s.Player.Class = cls
		if got := w.ReviveStep(context.Background(), s); got != "merc revived" || rev.calls != 1 {
			t.Fatalf("%v: 750 of 1500 is within half: %q calls %d", cls, got, rev.calls)
		}
	}
}

func TestClaimRowAndRoute(t *testing.T) {
	if _, ok := mercClaimNeed(nil); ok {
		t.Error("a row without a source")
	}
	if _, ok := mercClaimNeed(func() bool { return false }); ok {
		t.Error("a row while the Rogue is not on offer")
	}
	n, ok := mercClaimNeed(func() bool { return true })
	if !ok || n.ID != "merc:claim" || len(n.Actions) != 1 || n.Actions[0].Post != "/api/merc/claim" {
		t.Fatalf("row %+v", n)
	}
	found := false
	for _, p := range watch.MercPostRoutes {
		found = found || p == n.Actions[0].Post
	}
	if !found {
		t.Errorf("the row posts %s, which is not a mounted merc route", n.Actions[0].Post)
	}
	// the route refuses while the runner says the Rogue is not on offer, and orders it when it is
	mercClaimFn.Store(nil)
	if _, err := (mercAPIAdapter{}).Claim(); err == nil {
		t.Error("claim accepted with no runner")
	}
	no, yes := func() bool { return false }, func() bool { return true }
	mercClaimFn.Store(&no)
	if _, err := (mercAPIAdapter{}).Claim(); err == nil {
		t.Error("claim accepted while not on offer")
	}
	mercClaimFn.Store(&yes)
	if _, err := (mercAPIAdapter{}).Claim(); err != nil {
		t.Errorf("claim refused: %v", err)
	}
	mercClaimFn.Store(nil)
}

// The app starts every hero with merc.auto 0 (the preset); the Andariel kill lays merc.auto 1 and the purse share over it,
// for two builds standing for two classes.
func TestAppStartsManualAndAndarielLaysMercCare(t *testing.T) {
	for _, profile := range []string{"optimal", "relaxed"} {
		g := gateAt(t, t.TempDir(), "Anna", nil)
		tn := tuningFor(t, profile, g)
		if tn.Merc.Auto != 0 || tn.Merc.RevivePursePct != 0 {
			t.Fatalf("%s: a fresh hero in the app has merc.auto %d", profile, tn.Merc.Auto)
		}
		ms := &quest.MapSource{Ev: quest.EvSave}
		ms.Set(0, quest.AndarielQuest, 0x0001)
		if _, err := g.Observe(quest.NewReader(ms), false, time.Now()); err != nil {
			t.Fatal(err)
		}
		tn = tuningFor(t, profile, g)
		if tn.Merc.Auto != 1 || tn.Merc.RevivePursePct != 50 {
			t.Fatalf("%s: after Andariel merc.auto %d purse %d", profile, tn.Merc.Auto, tn.Merc.RevivePursePct)
		}
	}
}
