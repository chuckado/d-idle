package main

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/merc"
	"d2lod-bot/internal/quest"
)

// Matrix row 4 (docs, act2-matrix-2026-12-12): the packaged app starts with merc.auto 0 and the Andariel unlock lays
// merc.auto 1, but nothing lays merc.autoHire, so in Lut Gholein the bot must never open Greiz's hire window or hire a
// Desert Mercenary by itself, before or after the unlock, whatever the gold. Hiring is the player's. The tuning is the one
// the app builds (tuningFor), not a hand-set knob, so a preset that started laying merc.autoHire fails here.
func TestAct2AppNeverHiresGreizByItself(t *testing.T) {
	for _, profile := range []string{"optimal", "relaxed"} {
		for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
			g := gateAt(t, t.TempDir(), "Anna", nil)
			for _, unlocked := range []bool{false, true} {
				if unlocked {
					ms := &quest.MapSource{Ev: quest.EvSave}
					ms.Set(0, quest.AndarielQuest, 0x0001)
					if _, err := g.Observe(quest.NewReader(ms), false, time.Now()); err != nil {
						t.Fatal(err)
					}
				}
				tn := tuningFor(t, profile, g)
				if (tn.Merc.Auto == 1) != unlocked {
					t.Fatalf("%s unlocked=%v: merc.auto %d", profile, unlocked, tn.Merc.Auto)
				}
				w, _, _ := testWire(t, &fakeReader{st: merc.MercState{Known: true}}, nil)
				w.e.Tune = &tn
				h := &fakeHirer{rows: desertRows, paid: 400}
				w.hirer = h
				s := lutSnap(20000)
				s.Player.Class = cls
				if got := w.HireStep(context.Background(), s); got != "" || len(h.hired) != 0 || h.closed != 0 {
					t.Errorf("%s %v unlocked=%v: the bot hired or opened the window by itself: %q hired %v closed %d",
						profile, cls, unlocked, got, h.hired, h.closed)
				}
			}
		}
	}
}
