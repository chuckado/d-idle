package boss

import (
	"context"
	"errors"
	"testing"
	"time"
)

// stairsOps models object 547 by the D72 V run: mode 0 click starts a 2 s event that makes mode 2; a mode 2 click warps
// only with credit (killer at clvl >= (difficulty+1) x 20); a refused click does nothing.
type stairsOps struct {
	*objFake
	credit   bool
	clickAt  time.Time
	started  bool
	startMod int
}

func (s *stairsOps) mode() int {
	if s.started && s.modes[547] == 1 && !s.now.Before(s.clickAt.Add(2*time.Second)) {
		s.modes[547] = 2
	}
	return s.modes[547]
}

func (s *stairsOps) ObjectMode(ctx context.Context, class int, at Pt) (int, error) {
	if class == 547 {
		return s.mode(), nil
	}
	return s.objFake.ObjectMode(ctx, class, at)
}

func (s *stairsOps) UseObject(ctx context.Context, class int, at Pt) error {
	if class != 547 {
		return s.objFake.UseObject(ctx, class, at)
	}
	s.logf("use 547")
	s.uses = append(s.uses, 547)
	switch s.mode() {
	case 0:
		s.modes[547], s.started, s.clickAt = 1, true, s.now
	case 2:
		if s.credit {
			s.arrive(128)
		}
	}
	return nil
}

func stairsWorld(class string, diff, level int, credit bool) *stairsOps {
	o := ancientsWorld()
	o.class, o.diff, o.level = class, diff, level
	o.presets = append(o.presets, Preset{Kind: PresetObject, ID: 547, Pos: Pt{210, 210}})
	return &stairsOps{objFake: o, credit: credit}
}

func TestAncientsKillThenStairsCrossing(t *testing.T) {
	for _, c := range []struct {
		class     string
		diff, lvl int
	}{{"paladin", 0, 25}, {"sorceress", 0, 25}, {"paladin", 1, 41}, {"sorceress", 2, 61}} {
		s := stairsWorld(c.class, c.diff, c.lvl, true)
		r := &Act45Runner{Runner: Runner{W: s, A: s}, Ops: s}
		if err := r.KillBoss(context.Background(), NameAncients); err != nil {
			t.Fatalf("%s diff %d: %v log %v", c.class, c.diff, err, s.log)
		}
		if s.area != 128 || !r.Last.Killed {
			t.Fatalf("%s diff %d: area %d last %+v", c.class, c.diff, s.area, r.Last)
		}
		n := 0
		for _, u := range s.uses {
			if u == 547 {
				n++
			}
		}
		if n != 2 {
			t.Fatalf("%s: stairs clicked %d times, want 2 (uses %v)", c.class, n, s.uses)
		}
	}
}

func TestAncientsKillStairsRefusedWithoutCredit(t *testing.T) {
	for _, class := range []string{"paladin", "sorceress"} {
		s := stairsWorld(class, 0, 25, false)
		r := &Act45Runner{Runner: Runner{W: s, A: s}, Ops: s}
		err := r.KillBoss(context.Background(), NameAncients)
		if err == nil {
			t.Fatalf("%s: a refused stairs must be an error, area %d", class, s.area)
		}
		if s.area != AreaArreatSummit {
			t.Fatalf("%s: area %d", class, s.area)
		}
		if !errors.Is(err, ErrStairsShut) {
			t.Fatalf("%s: err %v", class, err)
		}
	}
}

func TestCrossLeaveObjectAlreadyOpenTakesOneClick(t *testing.T) {
	s := stairsWorld("paladin", 0, 25, true)
	s.area = AreaArreatSummit
	s.modes[547] = 2 // a rejoined game with credit
	if err := CrossLeaveObject(context.Background(), s, s, s, SummitStairs); err != nil {
		t.Fatal(err)
	}
	if len(s.uses) != 1 || s.area != 128 {
		t.Fatalf("uses %v area %d", s.uses, s.area)
	}
	if err := CrossLeaveObject(context.Background(), s, s, s, SummitStairs); err != nil || len(s.uses) != 1 {
		t.Fatalf("second call must be a no-op: %v %v", err, s.uses)
	}
}
