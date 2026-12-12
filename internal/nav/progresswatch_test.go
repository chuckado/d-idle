package nav

import (
	"testing"
	"time"
)

var t0 = time.Unix(1000, 0)

func tick(w *Watch, s Sample, secs int) Action {
	s.Now = t0.Add(time.Duration(secs) * time.Second)
	return w.Step(s)
}

func TestLadderBlacklistsStuckPathEnd(t *testing.T) {
	w := NewWatch(DefaultWatchConfig())
	s := Sample{HasPath: true, PathEnd: [2]int{5, 7}}
	tick(w, s, 0)
	if a := tick(w, s, 2); a != ActNone {
		t.Fatalf("early: %v", a)
	}
	if a := tick(w, s, 5); a != ActBlacklistTile || !w.Blacklisted(s.PathEnd) {
		t.Fatalf("want blacklist, got %v", a)
	}
	if a := tick(w, s, 6); a != ActNone {
		t.Fatalf("repeat: %v", a)
	}
}

func TestLadderNoPathStepOnceThenRestart(t *testing.T) {
	w := NewWatch(DefaultWatchConfig())
	s := Sample{}
	tick(w, s, 0)
	if a := tick(w, s, 4); a != ActRandomStep {
		t.Fatalf("got %v", a)
	}
	if a := tick(w, s, 10); a != ActNone {
		t.Fatalf("second step: %v", a)
	}
	if a := tick(w, s, 181); a != ActRestart {
		t.Fatalf("got %v", a)
	}
}

func TestLadderCursorDrop(t *testing.T) {
	w := NewWatch(DefaultWatchConfig())
	s := Sample{CursorItem: true, Moved: true}
	tick(w, s, 0)
	if a := tick(w, s, 89); a != ActNone {
		t.Fatalf("early: %v", a)
	}
	if a := tick(w, s, 91); a != ActDropCursor {
		t.Fatalf("got %v", a)
	}
}

func TestLadderExemptActivityNeverStalls(t *testing.T) {
	w := NewWatch(DefaultWatchConfig())
	s := Sample{Activity: "shop"}
	for sec := 0; sec <= 600; sec += 10 {
		if a := tick(w, s, sec); a != ActNone {
			t.Fatalf("t=%d: %v", sec, a)
		}
	}
}

// Wall plus eight monsters: no attacks, life falling, hostiles adjacent.
func TestLadderWedgedByEightMonstersFightsInPlaceOnce(t *testing.T) {
	cfg := DefaultWatchConfig()
	w := NewWatch(cfg)
	s := Sample{HasPath: true, PathEnd: [2]int{1, 1}, LifeFalling: true, Adjacent: 8}
	var fired int
	var firedAt int
	for sec := 0; sec <= 30; sec++ {
		if a := tick(w, s, sec); a == ActFightInPlace {
			fired++
			if firedAt == 0 {
				firedAt = sec
			}
			s.InFight = true // the caller enters the fight; it must not nest
			s.Attacks = 1
		}
	}
	bound := int(cfg.FightAfter/time.Second) + 1
	if fired != 1 || firedAt > bound {
		t.Fatalf("fired %d times, first at %ds (bound %ds)", fired, firedAt, bound)
	}
}

func TestLadderNoNestedFight(t *testing.T) {
	w := NewWatch(DefaultWatchConfig())
	s := Sample{LifeFalling: true, Adjacent: 8, InFight: true}
	for sec := 0; sec <= 20; sec++ {
		if a := tick(w, s, sec); a == ActFightInPlace {
			t.Fatalf("nested fight order at %ds", sec)
		}
	}
}

func TestLadderAttackingIsNotWedged(t *testing.T) {
	w := NewWatch(DefaultWatchConfig())
	s := Sample{LifeFalling: true, Adjacent: 8, Attacks: 2, Moved: true}
	for sec := 0; sec <= 20; sec++ {
		if a := tick(w, s, sec); a != ActNone {
			t.Fatalf("t=%d: %v", sec, a)
		}
	}
}
