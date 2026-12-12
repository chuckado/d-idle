package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/decide"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/ladder"
	"d2lod-bot/internal/watch"
)

// fakeEnableFirsts is fakeEnable on the catalogue with the Codex point, as Runner.SetLadderFirsts makes it.
func fakeEnableFirsts(t *testing.T, clk *watch.SimClock) enableFunc {
	return func(dir, profile string, wire bot.LadderWire) (*ladder.Ladder, error) {
		cat, err := decide.Shipped()
		if err != nil {
			return nil, err
		}
		tbl, err := decide.ShippedFirsts()
		if err != nil {
			return nil, err
		}
		if cat, err = cat.WithFirsts(tbl); err != nil {
			return nil, err
		}
		st, err := decide.New(cat, profile, clk)
		if err != nil {
			return nil, err
		}
		sink, src, err := wire(st, cat, clk)
		if err != nil {
			return nil, err
		}
		l, err := ladder.New(ladder.Config{Cat: cat, Store: st, Clock: clk, Sink: sink, Answers: src})
		if err != nil {
			return nil, err
		}
		ladder.Install(l)
		t.Cleanup(func() { ladder.Install(nil) })
		return l, nil
	}
}

// The manager's events reach the return screen, the tally strip and the Codex through feedHub, in d.idle mode, with the
// class unknown until the first status poll (the firsts wait for it).
func TestFeedHubFunLoop(t *testing.T) {
	for _, c := range []struct {
		class   string
		overlay bool
	}{{"Sorceress", true}, {"Paladin", true}, {"Sorceress", false}, {"Paladin", false}} {
		class := c.class
		t.Run(fmt.Sprintf("%s/overlay=%v", class, c.overlay), func(t *testing.T) {
			ov := t.TempDir()
			if err := os.MkdirAll(filepath.Join(ov, "excel"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(ov, "excel", "Misc.txt"), []byte("code\tname\nzmk\tMark\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			m := goalManager(t) // dirs first: cleanup is LIFO, so the stop below runs before they are removed
			var knobCalls []map[string]*float64
			lo := ladderOptions{on: true, watch: true, viewAddr: "127.0.0.1:0", answerAddr: "127.0.0.1:0",
				currencyDir: filepath.Join(t.TempDir(), "currency"),
				knobs:       func(o map[string]*float64) error { knobCalls = append(knobCalls, o); return nil }}
			if c.overlay {
				lo.overlayDir = ov
			}
			status := func() goals.Status {
				return goals.Status{State: goals.RunnerRunning, Character: goals.Character{Class: class, Level: 5, Area: "Blood Moor", AreaID: 2}}
			}
			state := t.TempDir()
			ctx, cancel := context.WithCancel(context.Background())
			t.Cleanup(cancel) // registered after every dir: runs before their removal
			rig, err := startLadder(ctx, lo, "", state, fakeEnableFirsts(t, &watch.SimClock{}), m, status, func() string { return "Blood Moor" }, nil)
			if err != nil || rig == nil || rig.Fun == nil {
				t.Fatalf("%v %v", rig, err)
			}
			t.Cleanup(func() { cancel(); rig.Wait() })
			view := "http://" + rig.Served.View.String()
			m.Handle(goals.Event{Type: goals.EvAreaChange, Area: "Blood Moor", AreaID: 2})
			for i := 0; i < 25; i++ {
				m.Handle(goals.Event{Type: goals.EvKill, Monster: "Fallen", XP: 10})
			}
			m.Handle(goals.Event{Type: goals.EvAreaChange, Area: "Rogue Encampment", AreaID: 1})
			var tv watch.TallyView
			var cv watch.CodexView
			deadline := time.Now().Add(8 * time.Second)
			for time.Now().Before(deadline) {
				httpDo(t, "GET", view+"/api/tally", nil, &tv)
				httpDo(t, "GET", view+"/api/codex", nil, &cv)
				if tv.Balance == 13 && cv.Filled >= 2 {
					break
				}
				time.Sleep(200 * time.Millisecond)
			}
			// 25 kills 1, Fallen first 5, Blood Moor first 5, expedition 2
			if !tv.Enabled || tv.Balance != 13 || cv.Filled < 2 {
				t.Fatalf("tally %+v, codex filled %d (%q), wiring errors %v", tv, cv.Filled, cv.Line, rig.Fun.Errors())
			}
			var d watch.ReturnData
			if code := httpDo(t, "GET", view+"/api/return?hours=1", nil, &d); code != 200 || len(d.Trips) != 1 || d.Trips[0].Kills != 25 {
				t.Errorf("return screen: %d %+v", code, d.Trips)
			}
			if code := httpDo(t, "GET", view+"/watch/return", nil, nil); code != 200 {
				t.Errorf("/watch/return: %d", code)
			}
			// the policy sheet: the hero's class picks the rows, a change goes through the answer listener and the knob path
			answer := "http://" + rig.Served.Answer.String()
			var pv watch.PolicyView
			if code := httpDo(t, "GET", view+"/api/policy", nil, &pv); code != 200 || pv.Class != strings.ToLower(class) || len(pv.Rows) != 7 { // six rows and the risk dial (card questionsui); hidden rows still take POSTs
				t.Fatalf("policy sheet: %d %q rows %d", code, pv.Class, len(pv.Rows))
			}
			if code := httpDo(t, "POST", view+"/api/policy", map[string]string{"row": "repair", "option": "never"}, nil); code != 405 {
				t.Errorf("POST on the viewer: %d", code)
			}
			if code := httpDo(t, "POST", answer+"/api/policy", map[string]string{"row": "repair", "option": "never"}, nil); code != 200 {
				t.Errorf("policy change: %d", code)
			}
			if code := httpDo(t, "POST", answer+"/api/policy", map[string]string{"row": "belt", "option": "half"}, nil); code != 200 || len(knobCalls) == 0 || *knobCalls[len(knobCalls)-1]["town.beltFillPct"] != 50 {
				t.Errorf("knob option: %d %v", code, knobCalls)
			}
			// the Paladin's class start (Aggressive) reached the knob path when the hero's class showed up; the Sorceress stays on Balanced
			if want := map[string]int{"Paladin": 2, "Sorceress": 1}[class]; want != 0 && len(knobCalls) != want {
				t.Errorf("%s: %d knob calls, want %d (class start + belt)", class, len(knobCalls), want)
			}
			if code := httpDo(t, "GET", view+"/api/policy", nil, &pv); code != 200 {
				t.Fatal(code)
			}
			for _, r := range pv.Rows {
				if r.ID == "repair" && r.Current != "never" {
					t.Errorf("row %s = %s", r.ID, r.Current)
				}
				if r.ID == "belt" {
					t.Errorf("belt is hidden from the page")
				}
			}
		})
	}
}

// Without -watch, with a scripted player, or in vanilla mode the parts stay off and the catalogue stays the shipped one.
func TestUseFirstsOnlyForAPerson(t *testing.T) {
	if err := useFirsts(ladderOptions{on: true, watch: true, profile: "cautious"}, nil); err != nil {
		t.Fatal(err) // a nil runner would panic if it were used
	}
	if err := useFirsts(ladderOptions{on: true}, nil); err != nil {
		t.Fatal(err)
	}
	useFun(nil, nil, "run")
	useFun(&ladderRig{}, nil, "run")
	if len(townNames()) != 5 || !townNames()["Rogue Encampment"] {
		t.Errorf("towns: %v", townNames())
	}
}
