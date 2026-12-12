package boss

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrStairsShut: the leave object was clicked and the area did not change. For the Summit stairs that means the hero
// has no Ancients credit (docs/research/decomp72-act5-verify-2026-12-10.md Q4/Q6, V run: clvl >= (difficulty+1) x 20
// at the last kill, killer only, Rite won); no level test on our side, the game's refusal is the answer.
var ErrStairsShut = errors.New("boss: the leave object stayed shut (no credit)")

// LeaveObject is a two-click area object (V run D72 Q5): mode 0 click starts the timed event, mode 2 click warps.
type LeaveObject struct {
	Class    int
	From, To int
	ModeOpen int           // mode that takes the crossing click
	Settle   time.Duration // wait for ModeOpen after the first click (FrameCnt1 50 frames = 2 s, D; margin)
	Cross    time.Duration // wait for the area change after the crossing click
}

// SummitStairs is object 547 "To The Worldstone Keep Level 1" (V objects.txt), Arreat Summit 120 to Keep 128 (V).
var SummitStairs = LeaveObject{Class: 547, From: AreaArreatSummit, To: 128, ModeOpen: 2, Settle: 6 * time.Second, Cross: 8 * time.Second}

// CrossLeaveObject walks to the object, clicks it until it is open and clicks again for the crossing. Both start states
// work: a read mode already ModeOpen (a rejoined game with credit) skips the first click. Already in To is a no-op.
func CrossLeaveObject(ctx context.Context, w World, a Actions, ops ObjectOps, lo LeaveObject) error {
	v, err := w.View(ctx)
	if err != nil {
		return err
	}
	if v.Area == lo.To {
		return nil
	}
	if v.Area != lo.From {
		return fmt.Errorf("%w: object %d is in area %d, hero in %d", ErrLeftArena, lo.Class, lo.From, v.Area)
	}
	if ops == nil {
		return fmt.Errorf("%w: no object capability for object %d", ErrAborted, lo.Class)
	}
	ps, _ := w.Presets(ctx)
	at, ok := presetPos(ps, lo.Class)
	if !ok {
		at = v.Pos
	}
	if mode, err := ops.ObjectMode(ctx, lo.Class, at); err != nil || mode != lo.ModeOpen {
		if err := a.GoTo(ctx, at); err != nil {
			if fe := passFatal(err); fe != nil {
				return fe
			}
		}
		if err := ops.UseObject(ctx, lo.Class, at); err != nil {
			return fmt.Errorf("boss: object %d: %w", lo.Class, err)
		}
		end := w.Now().Add(lo.Settle)
		for {
			if m, err := ops.ObjectMode(ctx, lo.Class, at); err == nil && m == lo.ModeOpen {
				break
			}
			if !w.Now().Before(end) {
				return fmt.Errorf("%w: object %d never reached mode %d", ErrStairsShut, lo.Class, lo.ModeOpen)
			}
			if err := w.Sleep(ctx, 250*time.Millisecond); err != nil {
				return err
			}
		}
	}
	if err := ops.UseObject(ctx, lo.Class, at); err != nil {
		return fmt.Errorf("boss: object %d: %w", lo.Class, err)
	}
	if err := waitArea(ctx, w, lo.To, lo.Cross); err != nil {
		return fmt.Errorf("%w: %v", ErrStairsShut, err)
	}
	return nil
}
