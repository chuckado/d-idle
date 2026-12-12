package boss

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestAllActsHoldsAct3(t *testing.T) {
	if n := len(AllActs()); n != 7+4+3+6 {
		t.Fatalf("AllActs has %d scripts", n)
	}
	if len(All()) != 7 {
		t.Fatal("All() must keep its Acts 1+2 contract")
	}
	for _, n := range append(CouncilNames(), NameMephisto) {
		if _, ok := AllActs()[n]; !ok {
			t.Errorf("missing %s", n)
		}
	}
}

func TestRunCouncilKillsAllThreeAndLootsFlail(t *testing.T) {
	f := newFake()
	f.level = 26
	f.lootN = 1
	f.addBoss(Mon{Class: ClassCouncil1, UniqueNo: 26, Name: "Ismail Vilehand", Pos: Pt{300, 300}}, AreaTravincal, 60)
	f.addBoss(Mon{Class: ClassCouncil2, UniqueNo: 27, Name: "Bremm Sparkfist", Pos: Pt{306, 300}}, AreaTravincal, 60)
	f.addBoss(Mon{Class: ClassCouncil1, UniqueNo: 29, Name: "Wyand Voidbringer", Pos: Pt{300, 306}}, AreaTravincal, 60)
	res, err := RunCouncil(context.Background(), f, f, Opts{})
	if err != nil || !res.Killed {
		t.Fatalf("res %+v err %v log %v", res, err, f.log)
	}
	for _, m := range f.mons {
		if m.Alive() {
			t.Errorf("class %d still alive", m.Class)
		}
	}
	if f.log[0] != "travel 83" {
		t.Fatalf("first %v", f.log[0])
	}
	if len(f.loots) == 0 || f.loots[0].Quest[0] != "Khalim's Flail" {
		t.Fatalf("loot spec %+v", f.loots)
	}
}

func TestRunCouncilToleratesMissingMembers(t *testing.T) {
	f := newFake()
	f.level = 26
	f.addBoss(Mon{Class: ClassCouncil1, UniqueNo: 26, Name: "Ismail Vilehand", Pos: Pt{300, 300}}, AreaTravincal, 60)
	res, err := RunCouncil(context.Background(), f, f, Opts{})
	if err != nil || !res.Killed {
		t.Fatalf("res %+v err %v", res, err)
	}
	if len(res.Notes) < 2 {
		t.Fatalf("expected a note per missing member: %v", res.Notes)
	}
}

func TestRunCouncilRequiresFirstMember(t *testing.T) {
	f := newFake()
	f.level = 26
	f.area = AreaTravincal
	if _, err := RunCouncil(context.Background(), f, f, Opts{}); err == nil {
		t.Fatal("no members at all must fail")
	}
}

func TestCouncilFloor(t *testing.T) {
	f := newFake()
	f.level = 20
	if _, err := RunCouncil(context.Background(), f, f, Opts{}); !errors.Is(err, ErrTooWeak) {
		t.Fatalf("want ErrTooWeak, got %v", err)
	}
}

func TestMephistoRoute(t *testing.T) {
	f := newFake()
	f.level, f.potions = 30, 5
	f.addBoss(Mon{Class: ClassMephisto, Name: NameMephisto, UniqueNo: -1, Pos: Pt{400, 400}}, AreaDurance3, 90)
	f.lootN = 1
	res, err := Run(context.Background(), AllActs()[NameMephisto], f, f, Opts{})
	if err != nil || !res.Killed {
		t.Fatalf("res %+v err %v log %v", res, err, f.log)
	}
	if f.log[0] != "travel 101" || f.log[1] != "exit 102" {
		t.Fatalf("route %v", f.log[:2])
	}
	if len(f.loots) != 1 || f.loots[0].Quest[0] != "Mephisto's Soulstone" {
		t.Fatalf("loot %+v", f.loots)
	}
}

func TestMephistoFloor(t *testing.T) {
	f := newFake()
	f.level = 27
	if _, err := Run(context.Background(), mephisto(), f, f, Opts{}); !errors.Is(err, ErrTooWeak) {
		t.Fatalf("want ErrTooWeak, got %v", err)
	}
}

func TestSidestepOnModeDetect(t *testing.T) {
	h := SidestepOnMode(modeAttacking2, 18)
	boss := &Mon{Class: ClassMephisto, Mode: modeAttacking2, Pos: Pt{110, 100}, LifePct: 100}
	c := Ctx{V: View{Pos: Pt{100, 100}}, Boss: boss}
	if !h.Detect(c) {
		t.Fatal("should fire in Attacking2 within range")
	}
	boss.Mode = 5
	if h.Detect(c) {
		t.Fatal("other modes must not fire")
	}
	boss.Mode, boss.Pos = modeAttacking2, Pt{200, 100}
	if h.Detect(c) {
		t.Fatal("out of range must not fire")
	}
	if h.Do.Kind != RespStepAway {
		t.Fatalf("response %v", h.Do.Kind)
	}
}

func TestMephistoMoatOnlyWithTeleport(t *testing.T) {
	m := mephisto()
	n := 0
	for _, sp := range m.Stand {
		if sp.NeedsTeleport {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("moat points %d", n)
	}
}

// V run (decomp68, decomp74): Travincal spawns classes 345, 345, 346. A script for a class that never spawns idles to
// its timeout, so the roster must be exactly those three and a run must end with no "not counted" note.
func TestCouncilRosterMatchesSpawnedClasses(t *testing.T) {
	want := [3]int{345, 345, 346}
	if councilRoster != want {
		t.Fatalf("roster %v want %v", councilRoster, want)
	}
	for _, n := range CouncilNames() {
		c := Act3()[n].Match.Class
		if c != 345 && c != 346 {
			t.Errorf("%s matches class %d, which does not spawn", n, c)
		}
	}
}

func TestRunCouncilKillsSpawnedRosterWithoutIdling(t *testing.T) {
	for _, tc := range []struct {
		name     string
		level    int
		teleport bool
	}{{"paladin", 26, false}, {"sorceress", 30, true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFake()
			f.level = tc.level
			f.lootN = 1
			f.addBoss(Mon{Class: 345, UniqueNo: 26, Name: "a", Pos: Pt{300, 300}}, AreaTravincal, 60)
			f.addBoss(Mon{Class: 345, UniqueNo: 27, Name: "b", Pos: Pt{306, 300}}, AreaTravincal, 60)
			f.addBoss(Mon{Class: 346, UniqueNo: 28, Name: "c", Pos: Pt{300, 306}}, AreaTravincal, 60)
			res, err := RunCouncil(context.Background(), f, f, Opts{CanTeleport: tc.teleport})
			if err != nil || !res.Killed {
				t.Fatalf("res %+v err %v", res, err)
			}
			for _, m := range f.mons {
				if m.Alive() {
					t.Errorf("class %d still alive", m.Class)
				}
			}
			for _, n := range res.Notes {
				if strings.Contains(n, "not counted") {
					t.Errorf("a script found nothing to kill: %v", n)
				}
			}
		})
	}
}

// A company unit (no super unique number) and a leader of the same class are both alive, company listed first: the
// leader must be picked, for both Council classes (V: leaders are SU 26/29 class 345, SU 27 class 346).
func TestCouncilPicksLeaderOverCompany(t *testing.T) {
	for _, tc := range []struct {
		name  string
		class int
		su    int
	}{{NameCouncil, ClassCouncil1, 26}, {NameCouncil2, ClassCouncil1, 29}, {NameCouncil3, ClassCouncil2, 27}} {
		r := &runner{s: Act3()[tc.name]}
		v := View{Monsters: []Mon{
			{ID: 1, Class: tc.class, UniqueNo: -1, Mode: 2},
			{ID: 2, Class: tc.class, UniqueNo: tc.su, Name: "Leader", Mode: 2},
		}}
		m, ok := r.find(v)
		if !ok || m.ID != 2 {
			t.Fatalf("%s: picked %+v ok=%v, want the leader (ID 2)", tc.name, m, ok)
		}
		v.Monsters[1].Mode = 12 // leader dead: the company unit is still a valid fallback
		if m, _ := r.find(v); m.ID != 1 {
			t.Fatalf("%s: dead leader hid the live company unit: %+v", tc.name, m)
		}
	}
}
