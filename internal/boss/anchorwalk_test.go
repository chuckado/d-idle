package boss

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"d2lod-bot/internal/nav"
)

// stepWalker moves n subtiles toward the target per GoTo and fails (a walk cap) until it is there; stuck makes it fail
// without moving.
type stepWalker struct {
	*fake
	step  int
	stuck bool
	calls int
}

func (s *stepWalker) GoTo(ctx context.Context, p Pt) error {
	s.calls++
	if s.stuck {
		return nav.ErrTimeout
	}
	d := s.pos.Dist(p)
	if d <= s.step {
		s.pos = p
		return nil
	}
	s.pos = Pt{s.pos.X + (p.X-s.pos.X)*s.step/d, s.pos.Y + (p.Y-s.pos.Y)*s.step/d}
	return nav.ErrTimeout
}

// act2summoner: a capped walk that made progress is issued again; one that did not is not retried more than once.
// Class-independent (the walker knows no class); run for a walking and a casting script alike.
func TestGotoAnchorReissuesAProgressingWalk(t *testing.T) {
	for _, class := range []string{"Paladin", "Sorceress"} {
		t.Run(class, func(t *testing.T) {
			f := newFake()
			f.class = class
			f.pos = Pt{448, 448}
			w := &stepWalker{fake: f, step: 120}
			r := &runner{w: f, a: w, s: &Script{}, t0: f.now}
			if err := r.gotoAnchor(context.Background(), Pt{8, 443}); err != nil {
				t.Fatalf("%v after %d walks", err, w.calls)
			}
			if f.pos != (Pt{8, 443}) {
				t.Fatalf("ended at %v", f.pos)
			}
			s2 := &stepWalker{fake: newFake(), stuck: true}
			r2 := &runner{w: s2.fake, a: s2, s: &Script{}, t0: s2.now}
			if err := r2.gotoAnchor(context.Background(), Pt{8, 443}); err == nil || s2.calls > 2 {
				t.Fatalf("stuck walker: err %v after %d walks", err, s2.calls)
			}
		})
	}
}

// A walk that ended in town (pocket escape, nav.ErrLevelChanged) is not issued again toward a point of the old level.
func TestGotoAnchorStopsWhenTheLevelChanged(t *testing.T) {
	f := newFake()
	f.pos = Pt{448, 448}
	w := &levelWalker{fake: f}
	r := &runner{w: f, a: w, s: &Script{}, t0: f.now}
	if err := r.gotoAnchor(context.Background(), Pt{8, 443}); !errors.Is(err, nav.ErrLevelChanged) || w.calls != 1 {
		t.Fatalf("err %v after %d walks", err, w.calls)
	}
}

type levelWalker struct {
	*fake
	calls int
}

func (l *levelWalker) GoTo(ctx context.Context, p Pt) error {
	l.calls++
	l.pos = Pt{l.pos.X - 200, l.pos.Y}
	return fmt.Errorf("%w: 74 -> 40", nav.ErrLevelChanged)
}

// A hop (a teleport pad) that moves the hero away from the anchor in a straight line is still progress: the walk is
// issued again (review M5).
func TestGotoAnchorRetriesAfterAHopAwayFromTheAnchor(t *testing.T) {
	f := newFake()
	f.pos = Pt{100, 443}
	n := 0
	w := &hopWalker{fake: f, fn: func() error {
		n++
		if n == 1 {
			f.pos = Pt{300, 443} // farther from (8,443) than before
			return nav.ErrTimeout
		}
		f.pos = Pt{8, 443}
		return nil
	}}
	r := &runner{w: f, a: w, s: &Script{}, t0: f.now}
	if err := r.gotoAnchor(context.Background(), Pt{8, 443}); err != nil || n != 2 {
		t.Fatalf("err %v after %d walks", err, n)
	}
}

type hopWalker struct {
	*fake
	fn func() error
}

func (h *hopWalker) GoTo(ctx context.Context, p Pt) error { return h.fn() }
