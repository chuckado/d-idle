package main

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/quest"
	"d2lod-bot/internal/task"
)

// stairsWorld is the Durance stairs after the orb break: mode 0, then mode 1 (the mist hit), then mode 2 at openAfter.
// V decomp74: about 219 frames at 25 fps. A click in mode 0 or 1 does nothing; in mode 2 it leaves Travincal.
type stairsWorld struct {
	snap      *d2.Snapshot
	t         time.Time
	start     time.Time
	openAfter time.Duration
	clicks    []int // mode at each click
}

func (w *stairsWorld) Now() time.Time { return w.t }
func (w *stairsWorld) Sleep(d time.Duration) {
	w.t = w.t.Add(d)
	el := w.t.Sub(w.start)
	m := 0
	switch {
	case el >= w.openAfter:
		m = 2
	case el >= w.openAfter-time.Second:
		m = 1
	}
	o := w.snap.Objects[0]
	o.Mode = m
	w.snap.Objects = []d2.Unit{o}
}

type stairsIn struct {
	input.Controller
	w *stairsWorld
}

func (s *stairsIn) CloseAll() error { return nil }
func (s *stairsIn) Interact(input.Target) error {
	m := s.w.snap.Objects[0].Mode
	s.w.clicks = append(s.w.clicks, m)
	if m == 2 {
		p := *s.w.snap.Player
		p.Area = 100
		s.w.snap.Player = &p
	}
	return nil
}

func TestObjSpecsDuranceStairsIsALeave(t *testing.T) {
	spec, ok := objSpecs["Durance stairs"]
	if !ok || spec.class != quest.ObjDuranceStairs || spec.kind != objLeave {
		t.Fatalf("spec %+v ok %v", spec, ok)
	}
	if objOperableMode[quest.ObjDuranceStairs] != 2 {
		t.Fatal("the stairs must wait for mode 2")
	}
}

// The click is made only once the stairs reach mode 2 (about 8.8 s after the orb break), then the area changes. Class
// free: the same for a Paladin and a Sorceress. A click while the stairs are shut would be silent (no message).
func TestDuranceStairsWaitForModeTwo(t *testing.T) {
	for _, cl := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(cl.String(), func(t *testing.T) {
			now := time.Unix(0, 0)
			snap := &d2.Snapshot{Player: &d2.Player{Class: cl, Area: 83, X: 102, Y: 100},
				Objects: []d2.Unit{{Type: d2.TypeObject, Class: quest.ObjDuranceStairs, ID: 9, X: 100, Y: 100}}}
			w := &stairsWorld{snap: snap, t: now, start: now, openAfter: 220 * 40 * time.Millisecond}
			o := objectAdapter{e: &env.Env{Read: cainReader{snap: &snap}, Clock: w, In: &stairsIn{w: w}},
				goUnit: func(context.Context, int, uint32) error { return nil }}
			if err := o.Interact(context.Background(), "Durance stairs"); err != nil {
				t.Fatalf("err %v", err)
			}
			if len(w.clicks) != 1 || w.clicks[0] != 2 {
				t.Fatalf("clicks at modes %v, want one at mode 2", w.clicks)
			}
			if w.snap.Player.Area != 100 {
				t.Fatalf("area %d", w.snap.Player.Area)
			}
		})
	}
}

// Stairs that never open: a retryable not-found with no click, not a silent success.
func TestDuranceStairsNeverOpenIsRetryable(t *testing.T) {
	now := time.Unix(0, 0)
	snap := &d2.Snapshot{Player: &d2.Player{Class: d2.Paladin, Area: 83, X: 102, Y: 100},
		Objects: []d2.Unit{{Type: d2.TypeObject, Class: quest.ObjDuranceStairs, ID: 9, X: 100, Y: 100}}}
	w := &stairsWorld{snap: snap, t: now, start: now, openAfter: time.Hour}
	o := objectAdapter{e: &env.Env{Read: cainReader{snap: &snap}, Clock: w, In: &stairsIn{w: w}},
		goUnit: func(context.Context, int, uint32) error { return nil }}
	err := o.Interact(context.Background(), "Durance stairs")
	if task.Classify(err) != task.KindNotFound || len(w.clicks) != 0 {
		t.Fatalf("err %v kind %v clicks %v", err, task.Classify(err), w.clicks)
	}
}
