package bot

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/nav"
)

// A waypoint trip to an area the reader says is not activated costs a panel round trip for nothing (V live soak
// 2026-10-29: about 20 s per try): it is skipped, the walk goes exit by exit.
func TestTravelSkipsWaypointKnownInactive(t *testing.T) {
	q := &fakeQuests{}
	q.v.WPs = map[int]bool{4: true}
	g := campaignRig(t, q, 12)
	g.w.set(func(w *world) { w.area = 4 })
	g.r.poll()
	if err := g.r.travelTo(context.Background(), 6); err != nil {
		t.Fatal(err)
	}
	if n := g.w.count("wp "); n != 0 {
		t.Fatalf("waypoint tried %d times: %v", n, g.w.log())
	}
	if g.w.count("exit 5") != 1 || g.w.count("exit 6") != 1 {
		t.Fatalf("calls: %v", g.w.log())
	}
}

func TestTravelUsesActivatedWaypointAndRemembersIt(t *testing.T) {
	q := &fakeQuests{}
	q.v.WPs = map[int]bool{4: true, 6: true}
	g := campaignRig(t, q, 12)
	g.w.set(func(w *world) { w.area = 4 })
	s := g.r.poll()
	if err := g.r.travelTo(context.Background(), 6); err != nil {
		t.Fatal(err)
	}
	if g.w.count("wp 6") != 1 || g.w.count("exit") != 0 {
		t.Fatalf("calls: %v", g.w.log())
	}
	if a, _ := g.r.activeWaypoints(s); !a[4] || !a[6] {
		t.Fatalf("active: %v", a)
	}
}

// Without a reader nothing is known: the trip is tried once, and a failure is not repeated.
func TestFailedWaypointTripIsNotRepeated(t *testing.T) {
	g := newRig(t)
	g.w.set(func(w *world) { w.area = 4 })
	g.mover.wpErr = errors.New("level 6 not reached")
	g.r.poll()
	for i := 0; i < 2; i++ {
		g.w.set(func(w *world) { w.area = 4 })
		g.r.poll()
		if err := g.r.travelTo(context.Background(), 6); err != nil {
			t.Fatal(err)
		}
	}
	if n := g.w.count("wp 6"); n != 1 {
		t.Fatalf("wp 6 tried %d times: %v", n, g.w.log())
	}
}

type toucherMover struct {
	*fakeMover
	touched bool
	calls   int
}

func (m *toucherMover) ActivateWaypointNear(ctx context.Context, d float64) (bool, error) {
	m.calls++
	return m.touched, nil
}

func TestTouchWaypointInPassingOnce(t *testing.T) {
	q := &fakeQuests{}
	q.v.WPs = map[int]bool{}
	g := campaignRig(t, q, 12)
	tm := &toucherMover{fakeMover: g.mover, touched: true}
	g.r.d.Mover = tm
	g.w.set(func(w *world) { w.area = 4 })
	g.r.poll()
	g.r.touchWaypointHere(context.Background())
	if tm.calls != 1 {
		t.Fatalf("calls %d", tm.calls)
	}
	g.r.touchWaypointHere(context.Background()) // known active now: no second look
	if tm.calls != 1 {
		t.Fatalf("calls %d after activation", tm.calls)
	}
	g.w.set(func(w *world) { w.area = 3 })
	g.r.poll()
	tm.touched = false
	g.r.touchWaypointHere(context.Background())
	g.r.touchWaypointHere(context.Background()) // rate limited
	if tm.calls != 2 {
		t.Fatalf("calls %d, want 2 (one per area)", tm.calls)
	}
}

// LevelTo walks to its target with the target hidden from the guard: in the clearing state the guard cancels every
// action that runs outside the published target area (LIVE soak 2026-10-29).
func TestLevelToTravelsWithoutGuardTarget(t *testing.T) {
	g := campaignRig(t, &fakeQuests{}, 12)
	var seen []int
	g.r.d.Mover = &exitSpy{fakeMover: g.mover, r: g.r, seen: &seen}
	g.w.set(func(w *world) { w.area = 1 })
	g.r.poll()
	_ = (taskActs{r: g.r, c: control{goal: &goals.Goal{}}}).LevelTo(context.Background(), 14)
	if len(seen) == 0 {
		t.Fatalf("no exit taken: %v", g.w.log())
	}
	for _, v := range seen {
		if v != 0 {
			t.Fatalf("guard saw target %d during the walk", v)
		}
	}
}

type exitSpy struct {
	*fakeMover
	r    *Runner
	seen *[]int
}

func (m *exitSpy) ExitTo(ctx context.Context, l int) error {
	m.r.obMu.Lock()
	*m.seen = append(*m.seen, m.r.ob.targetArea)
	m.r.obMu.Unlock()
	return m.fakeMover.ExitTo(ctx, l)
}

// R2: a walk that fails with a nav timeout (not "no exit") must skip the target, and a repeat must skip it for longer,
// so the planner cannot hand the same bad exit to the next slice. Checked at two character levels.
func TestLevelToSkipsTargetAfterNavTimeout(t *testing.T) {
	for _, lvl := range []int{12, 20} {
		g := campaignRig(t, &fakeQuests{}, lvl)
		g.mover.exitErr = errors.New("leaving for level 3: nav timeout")
		g.w.set(func(w *world) { w.area = 1 })
		g.r.poll()
		acts := taskActs{r: g.r, c: control{goal: &goals.Goal{}}}
		if err := acts.LevelTo(context.Background(), 14); err == nil {
			t.Fatalf("clvl %d: the walk should fail", lvl)
		}
		if len(g.r.targetFails) != 1 {
			t.Fatalf("clvl %d: want exactly the failed target counted, got %v", lvl, g.r.targetFails)
		}
		var target int
		for a := range g.r.targetFails {
			target = a
		}
		first := map[int]time.Time{target: g.r.avoid[target]}
		now := g.r.e.Clock.Now()
		if d := first[target].Sub(now); d < g.r.navSkip()-time.Second {
			t.Errorf("clvl %d: skip %v shorter than navSkip %v", lvl, d, g.r.navSkip())
		}
		if g.r.targetFails[target] != 1 {
			t.Errorf("clvl %d: fail count %d", lvl, g.r.targetFails[target])
		}
		if d2 := g.r.targetFailSkip(target); d2 != 2*g.r.navSkip() {
			t.Errorf("clvl %d: second skip %v, want doubled %v", lvl, d2, 2*g.r.navSkip())
		}
		for i := 0; i < 10; i++ {
			g.r.targetFailSkip(target)
		}
		if d := g.r.targetFailSkip(target); d != 8*g.r.navSkip() {
			t.Errorf("clvl %d: skip must cap at 8x navSkip, got %v", lvl, d)
		}
		g.r.clearTargetFails(target)
		if d := g.r.targetFailSkip(target); d != g.r.navSkip() {
			t.Errorf("clvl %d: a good walk resets the count, got %v", lvl, d)
		}
	}
}

// An area no exit leads to (the Arcane Sanctuary: a portal object links it) is reached by its waypoint when both ends have
// one the reader has not ruled out (card qdmatrix). Without the fallback travelTo fails with "no route from". The fake
// level graph stands in for the Act 2 levels; the rule reads no class.
func TestTravelTakesTheWaypointWhenNoWalkReaches(t *testing.T) {
	q := &fakeQuests{}
	q.v.WPs = map[int]bool{4: true, 6: true}
	g := campaignRig(t, q, 12)
	g.mover.routeFn = func(from, to int) ([]int, error) { return nil, errors.New("no exit to that level") }
	g.w.set(func(w *world) { w.area = 4 })
	g.r.poll()
	if err := g.r.travelTo(context.Background(), 6); err != nil {
		t.Fatal(err)
	}
	if g.w.count("wp 6") != 1 {
		t.Fatalf("calls: %v", g.w.log())
	}
}

// ...and a waypoint trip that fails is not repeated, and then the walk error stands.
func TestFailedWaypointFallbackIsNotRepeated(t *testing.T) {
	q := &fakeQuests{}
	q.v.WPs = map[int]bool{4: true}
	g := campaignRig(t, q, 12)
	g.mover.routeFn = func(from, to int) ([]int, error) { return nil, errors.New("no exit to that level") }
	g.mover.wpErr = errors.New("level 6 not reached")
	g.w.set(func(w *world) { w.area = 4 })
	g.r.poll()
	for i := 0; i < 2; i++ {
		if err := g.r.travelTo(context.Background(), 6); err == nil {
			t.Fatal("travelled with no route and a failing waypoint")
		}
	}
	if n := g.w.count("wp 6"); n != 1 {
		t.Fatalf("wp 6 tried %d times: %v", n, g.w.log())
	}
}

// A hero standing in a dungeon (no waypoint there) with no walk to a waypoint-only target leaves by town portal first;
// the town's waypoint then takes the trip (drill.act2.duriel.stepexec: "no route from Ancient Tunnels (65) to Canyon of
// the Magi (46)" parked the chunk). The rule reads no class.
func TestTravelLeavesADungeonByTownPortalForAWaypointOnlyTarget(t *testing.T) {
	q := &fakeQuests{}
	q.v.WPs = map[int]bool{1: true, 6: true}
	g := campaignRig(t, q, 12)
	g.r.d.Plan.Waypoints[6], g.r.d.Plan.Waypoints[1] = true, true
	g.mover.routeFn = func(from, to int) ([]int, error) { return nil, errors.New("no exit to that level") }
	g.w.set(func(w *world) {
		w.area = 8
		w.items = append(w.items, d2.Unit{ID: 900, Type: d2.TypeItem, Class: 5, Item: &d2.Item{Where: d2.ContInventory}}) // a portal source
	})
	g.r.poll()
	if err := g.r.travelTo(context.Background(), 6); err != nil {
		t.Fatalf("%v: %s", err, g.w.log())
	}
	log := g.w.log()
	if g.w.count("totown") != 1 || g.w.count("wp 6") != 1 || strings.Index(log, "totown") > strings.Index(log, "wp 6") {
		t.Fatalf("calls: %s", log)
	}
}

// A hero that stands where only a waypoint leaves (no walk to the target) and whose target has no waypoint takes the
// waypoint of the level with the shortest known walk to it (V run 20261213-145031, Arcane Sanctuary to Halls of the Dead 3).
func TestTravelTakesAHubWaypointWhenTargetHasNone(t *testing.T) {
	q := &fakeQuests{}
	q.v.WPs = map[int]bool{4: true, 3: true, 1: true}
	g := campaignRig(t, q, 12)
	if g.r.d.Plan.Waypoints[2] || !g.r.d.Plan.Waypoints[3] || !g.r.d.Plan.Waypoints[4] {
		t.Skip("rig plan has other waypoints")
	}
	g.mover.routeFn = func(from, to int) ([]int, error) {
		switch from {
		case 3:
			return []int{9, 13}, nil
		case 1:
			return []int{2, 5, 9, 13}, nil
		}
		if from == to {
			return nil, nil
		}
		return nil, errors.New("no exit to that level")
	}
	g.w.set(func(w *world) { w.area = 4 })
	g.r.poll()
	_ = g.r.travelTo(context.Background(), 13)
	if g.w.count("wp 1") != 0 || g.w.count("wp 3") != 1 {
		t.Fatalf("calls: %v", g.w.log())
	}
}

func hubRig(t *testing.T, wps map[int]bool) *rig {
	t.Helper()
	q := &fakeQuests{}
	q.v.WPs = wps
	g := campaignRig(t, q, 12)
	if g.r.d.Plan.Waypoints[2] || !g.r.d.Plan.Waypoints[3] || !g.r.d.Plan.Waypoints[4] {
		t.Skip("rig plan has other waypoints")
	}
	g.mover.routeFn = func(from, to int) ([]int, error) {
		switch from {
		case 3:
			return []int{9, 13}, nil
		case 1:
			return []int{2, 5, 9, 13}, nil
		case 2:
			return []int{5, 9, 13}, nil
		case 5:
			return []int{9, 13}, nil
		case 9:
			return []int{13}, nil
		}
		if from == to {
			return nil, nil
		}
		return nil, errors.New("no exit to that level")
	}
	g.w.set(func(w *world) { w.area = 4 })
	g.r.poll()
	return g
}

// A hub the hero never touched is skipped (the panel click would do nothing): the next hub is taken at once.
func TestHubSkipsAnInactiveWaypoint(t *testing.T) {
	g := hubRig(t, map[int]bool{4: true, 1: true}) // 3 (the shorter hub) is not active
	if err := g.r.travelTo(context.Background(), 13); err != nil {
		t.Fatalf("travel: %v", err)
	}
	if g.w.count("wp 3") != 0 || g.w.count("wp 1") != 1 {
		t.Fatalf("calls: %v", g.w.log())
	}
}

// A hub whose trip fails is followed by the next candidate inside the same travelTo call, and a walk fault is
// remembered only briefly (nav.ErrNoWaypoint keeps the long memory).
func TestHubFailureTriesTheNextHub(t *testing.T) {
	g := hubRig(t, map[int]bool{4: true, 3: true, 1: true})
	g.mover.wpFail = map[int]error{3: errors.New("stuck at {33 41}")}
	if err := g.r.travelTo(context.Background(), 13); err != nil {
		t.Fatalf("travel: %v", err)
	}
	if g.w.count("wp 3") != 1 || g.w.count("wp 1") != 1 {
		t.Fatalf("calls: %v", g.w.log())
	}
	now := g.r.e.Clock.Now()
	k := wpKey{0, 3}
	if f := g.r.loop.wp.failed[k]; !f.After(now) || f.After(now.Add(wpFailedShort+time.Second)) {
		t.Fatalf("walk fault memory %v from %v", f, now)
	}
	g.r.noteWpFailed(g.r.latest(), 3, nav.ErrNoWaypoint)
	if f := g.r.loop.wp.failed[k]; f.Before(now.Add(wpFailedFor - time.Second)) {
		t.Fatalf("dead row memory too short: %v", f)
	}
}

// LevelTo's reachability pre-check knows the hub route: it must not ban a target travelTo reaches (review M3).
func TestUnreachableKnowsTheHubRoute(t *testing.T) {
	g := hubRig(t, map[int]bool{4: true, 3: true, 1: true})
	snap, _ := g.w.snapshot()
	if why := g.r.unreachable(context.Background(), snap, 13); why != "" {
		t.Fatalf("hub route refused: %s", why)
	}
	g.r.loop.wp.failed[wpKey{0, 3}] = g.r.e.Clock.Now().Add(time.Hour)
	g.r.loop.wp.failed[wpKey{0, 1}] = g.r.e.Clock.Now().Add(time.Hour)
	if why := g.r.unreachable(context.Background(), snap, 13); why == "" {
		t.Fatal("every hub failed lately: no route")
	}
}

// A hero in a level without a waypoint and a target without one leaves by town portal when the act town has a walk to it
// (review M7: a tomb to Halls of the Dead 3).
func TestTravelTownPortalForATargetWithoutWaypoint(t *testing.T) {
	q := &fakeQuests{}
	g := campaignRig(t, q, 12)
	g.mover.routeFn = func(from, to int) ([]int, error) {
		if from == 1 && to == 13 {
			return []int{13}, nil
		}
		return nil, errors.New("no exit to that level")
	}
	g.w.set(func(w *world) {
		w.area = 8
		w.items = append(w.items, d2.Unit{ID: 900, Type: d2.TypeItem, Class: 5, Item: &d2.Item{Where: d2.ContInventory}})
	})
	g.r.poll()
	if err := g.r.travelTo(context.Background(), 13); err != nil {
		t.Fatalf("%v: %s", err, g.w.log())
	}
	if g.w.count("totown") != 1 {
		t.Fatalf("calls: %s", g.w.log())
	}
}
