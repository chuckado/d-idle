package nav

import (
	"errors"
	"log/slog"
	"math"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// knownSim is a sim whose whole level is known from the start, like a d2dworld level.
type knownSim struct{ *sim }

func (knownSim) FullyKnown() bool { return true }

func newKnown(t *testing.T, g *d2map.Grid, start input.Point, full bool) (*sim, *Navigator) {
	t.Helper()
	s := newSim(g, start)
	s.reveal = 1000
	s.Update()
	s.reveal = 45
	n := s.navigator()
	tuningOf(n).Nav.ExploreTimeoutSec = 5000
	tuningOf(n).Nav.WalkTimeoutSec = 600
	if full {
		n.w = knownSim{s}
	}
	return s, n
}

// The failing case that motivated roam: with every cell known, plain Explore says "explored" at once.
func TestFullyKnownMapWithoutRoamIsExploredAtOnce(t *testing.T) {
	_, n := newKnown(t, openField(2000, 2000, 120, 120), input.Point{X: 2010, Y: 2010}, false)
	if err := n.Explore(ctxT(t), nil); !errors.Is(err, ErrExplored) {
		t.Fatalf("err = %v, want ErrExplored (Game.exe path must stay as it was)", err)
	}
	if v, m := n.Coverage(); v != 0 || m != 0 {
		t.Fatalf("coverage %d/%d on the unknown-cell path", v, m)
	}
}

// A bot-like loop: explore until something hostile is near, kill it, go on until Explore reports ErrExplored.
func TestRoamVisitsCoverageAndFightsOnFullyKnownMap(t *testing.T) {
	g := openField(2000, 2000, 120, 120)
	blockRect(g, d2map.Rect{X: 2050, Y: 2000, W: 4, H: 90}) // a wall with a gap at the south
	s, n := newKnown(t, g, input.Point{X: 2010, Y: 2010}, true)
	mons := []input.Point{{X: 2100, Y: 2015}, {X: 2030, Y: 2100}, {X: 2110, Y: 2110}, {X: 2080, Y: 2060}}
	for i, m := range mons {
		s.units = append(s.units, d2Unit(uint32(i+1), 100, m.X, m.Y))
	}
	hostile := func() bool {
		for _, u := range s.units {
			if math.Hypot(float64(u.X)-s.px, float64(u.Y)-s.py) < 30 {
				return true
			}
		}
		return false
	}
	kills := 0
	for i := 0; i < 200; i++ {
		err := n.Explore(ctxT(t), hostile)
		if errors.Is(err, ErrExplored) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		for j := 0; j < len(s.units); {
			u := s.units[j]
			if math.Hypot(float64(u.X)-s.px, float64(u.Y)-s.py) < 30 {
				s.units = append(s.units[:j], s.units[j+1:]...)
				kills++
				continue
			}
			j++
		}
		if i == 199 {
			t.Fatal("roam did not terminate")
		}
	}
	v, m := n.Coverage()
	t.Logf("sweep: coverage %d/%d points, kills %d, clicks %d", v, m, kills, len(s.clicks))
	if m < 40 || v < m*9/10 {
		t.Fatalf("coverage %d/%d", v, m)
	}
	if kills != len(mons) || len(s.units) != 0 {
		t.Fatalf("kills %d of %d, %d left", kills, len(mons), len(s.units))
	}
}

// Points behind a wall that cannot be walked to are skipped, not retried forever.
func TestRoamSkipsUnreachableGround(t *testing.T) {
	g := openField(2000, 2000, 100, 60)
	blockRect(g, d2map.Rect{X: 2060, Y: 2000, W: 4, H: 60}) // seals the east half
	_, n := newKnown(t, g, input.Point{X: 2010, Y: 2030}, true)
	if err := n.Explore(ctxT(t), nil); !errors.Is(err, ErrExplored) {
		t.Fatalf("err = %v", err)
	}
	v, m := n.Coverage()
	if m == 0 || v != m {
		t.Fatalf("coverage %d/%d, want all reachable points", v, m)
	}
	if m > 12*9 { // 60x60 reachable ground at spacing 7, not the sealed half
		t.Fatalf("%d points: unreachable ground was sampled", m)
	}
}

func TestDropNearExits(t *testing.T) {
	pts := []input.Point{{X: 10, Y: 10}, {X: 40, Y: 10}, {X: 14, Y: 16}}
	got := dropNearExits(pts, []d2map.Exit{{Dest: 8, Pos: d2map.Point{X: 12, Y: 12}}})
	if len(got) != 1 || got[0].X != 40 {
		t.Fatalf("%v", got)
	}
	if len(dropNearExits(pts, nil)) != 3 {
		t.Fatal("no exits must keep all points")
	}
}

func TestMouthStepWalksAwayFromTheExit(t *testing.T) {
	_, n := newKnown(t, openField(2000, 2000, 120, 120), input.Point{X: 2050, Y: 2050}, true)
	o, err := n.observe()
	if err != nil {
		t.Fatal(err)
	}
	o.lm.Exits = []d2map.Exit{{Dest: 8, Pos: d2map.Point{X: 2048, Y: 2050}}}
	to, ok := n.mouthStep(o)
	if !ok || to.X <= 2060 {
		t.Fatalf("mouth step %v %v: want a point well east of the pos, away from the exit", to, ok)
	}
	n.wantExit = 8
	if _, ok := n.mouthStep(o); ok {
		t.Fatal("the exit we want is not a mouth to flee from")
	}
}

// A wall right behind the character (cave corridor): the straight line away is blocked, the flood finds a way that
// ends farther from the warp (KILLFIX: no step in a cave left the walk heading into the warp and the cave shuttled).
func TestMouthStepFindsAWayAroundAWall(t *testing.T) {
	g := openField(2000, 2000, 120, 120)
	blockRect(g, d2map.Rect{X: 2054, Y: 2030, W: 40, H: 40}) // solid block east of the character and the warp's line
	_, n := newKnown(t, g, input.Point{X: 2050, Y: 2050}, true)
	o, err := n.observe()
	if err != nil {
		t.Fatal(err)
	}
	o.lm.Exits = []d2map.Exit{{Dest: 8, Pos: d2map.Point{X: 2048, Y: 2050}}}
	to, ok := n.mouthStep(o)
	if !ok {
		t.Fatal("no step found")
	}
	if math.Hypot(float64(to.X-2048), float64(to.Y-2050)) < 2+8 {
		t.Fatalf("step %v is not away from the warp", to)
	}
}

func TestNearMouthOnlyWhenGuardedAndNotWanted(t *testing.T) {
	_, n := newKnown(t, openField(2000, 2000, 120, 120), input.Point{X: 2050, Y: 2050}, true)
	o, err := n.observe()
	if err != nil {
		t.Fatal(err)
	}
	o.lm.Exits = []d2map.Exit{{Dest: 8, Pos: d2map.Point{X: 2048, Y: 2050}}}
	p := input.Point{X: 2053, Y: 2050}
	if n.NearMouth(p) {
		t.Fatal("off by default")
	}
	n.SetMouthGuard(true)
	if !n.NearMouth(p) || n.NearMouth(input.Point{X: 2070, Y: 2050}) {
		t.Fatal("within mouthR only")
	}
	n.wantExit = 8
	if n.NearMouth(p) {
		t.Fatal("the wanted exit is not a mouth")
	}
}

// DRILLS14: mouthStep writes its inputs at debug level (a primitive diagnostic, no behaviour change).
func TestMouthStepDebugLines(t *testing.T) {
	_, n := newKnown(t, openField(2000, 2000, 120, 120), input.Point{X: 2050, Y: 2050}, true)
	var buf strings.Builder
	n.log = slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	o, err := n.observe()
	if err != nil {
		t.Fatal(err)
	}
	o.lm.Exits = []d2map.Exit{{Dest: 8, Pos: d2map.Point{X: 2048, Y: 2050}}}
	if _, ok := n.mouthStep(o); !ok {
		t.Fatal("no step")
	}
	for _, want := range []string{"nav mouth check", "exits=1", "nav mouth exit", "dest=8", "skip=false"} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("missing %q in %s", want, buf.String())
		}
	}
}

// A detour outside the roam walk (a fight, a pickup) marks the points it passes: NotePosition from the bot observer.
func TestNotePositionMarksDetourPoints(t *testing.T) {
	s, n := newKnown(t, openField(2000, 2000, 120, 120), input.Point{X: 2010, Y: 2010}, true)
	_ = n.Explore(ctxT(t), func() bool { return len(s.clicks) > 0 })
	v, ok := n.CoverageView()
	if !ok {
		t.Fatal("no coverage")
	}
	changed := 0
	n.SetOnCoverChange(func() { changed++ })
	// run a line 20 subtiles off the start, as a chase would, without any roam call
	var want []int
	for x := 2010; x <= 2100; x += 2 {
		n.NotePosition(v.Level, input.Point{X: x, Y: 2060})
		n.NotePosition(v.Level, input.Point{X: x, Y: 2060}) // same spot twice: no work, no callback
	}
	n.NotePosition(v.Level+1, input.Point{X: 2000, Y: 2000}) // another level: ignored
	v2, _ := n.CoverageView()
	for i, p := range v2.Pts {
		near := false
		for x := 2010; x <= 2100; x += 2 {
			if max(abs(p.X-x), abs(p.Y-2060)) <= v.Cover {
				near = true
			}
		}
		if near {
			want = append(want, i)
			if p.State != CoverSeen {
				t.Fatalf("point %v near the detour is %s", p, p.State)
			}
		} else if p.State == CoverSeen && v.Pts[i].State != CoverSeen {
			t.Fatalf("point %v far from the detour was marked", p)
		}
	}
	if len(want) == 0 || changed == 0 {
		t.Fatalf("detour touched %d points, %d callbacks", len(want), changed)
	}
	// the roam goes on and walks to no point the detour covered
	n.Explore(ctxT(t), nil)
	if vis, tot := n.Coverage(); vis != tot {
		t.Fatalf("coverage %d/%d", vis, tot)
	}
}

// Knobs: spacing and cover follow the tuning, cover is clamped to spacing, and the view reports them.
func TestRoamKnobsReachTheView(t *testing.T) {
	for _, sp := range []float64{7, 16} {
		s, n := newKnown(t, openField(2000, 2000, 120, 120), input.Point{X: 2010, Y: 2010}, true)
		tuningOf(n).Nav.RoamSpacing, tuningOf(n).Nav.RoamCover = sp, 40
		_ = n.Explore(ctxT(t), func() bool { return len(s.clicks) > 0 })
		v, ok := n.CoverageView()
		if !ok || v.Spacing != int(sp) || v.Cover != int(sp) {
			t.Fatalf("spacing %v: view %+v", sp, v)
		}
	}
}

// Roam memory is per level and per game: A -> B -> A keeps A's seen points, two levels are independent, and a new game
// (new LevelMap values) starts empty. Nav has no class data, so the Paladin and the Sorceress behave the same.
func TestRoamMemoryPerLevelAndGame(t *testing.T) {
	_, n := newKnown(t, openField(2000, 2000, 120, 120), input.Point{X: 2010, Y: 2010}, true)
	o, err := n.observe()
	if err != nil {
		t.Fatal(err)
	}
	mk := func(no int, lm *d2map.LevelMap) *coverage {
		pts := []input.Point{{X: 1, Y: 1}, {X: 40, Y: 1}}
		return &coverage{lm: lm, level: no, spacing: 16, cover: 10, pts: pts, seen: make([]bool, 2), failed: make([]bool, 2)}
	}
	a, b := &d2map.LevelMap{No: 2, Grid: o.lm.Grid}, &d2map.LevelMap{No: 3, Grid: o.lm.Grid}
	n.covs = map[int]*coverage{2: mk(2, a), 3: mk(3, b)}
	n.selectCov(a)
	n.NotePosition(2, input.Point{X: 1, Y: 1})
	n.selectCov(b) // B: nothing seen, A untouched
	if v, _ := n.CoverageView(); v.Level != 3 || v.Pts[0].State != CoverUnseen {
		t.Fatalf("level B shows %+v", v)
	}
	n.NotePosition(2, input.Point{X: 40, Y: 1}) // a note for another level than the current one is ignored
	n.selectCov(a)                              // back in A: the seen point is still seen, the overlay payload shows it
	v, ok := n.CoverageView()
	if !ok || v.Level != 2 || v.Pts[0].State != CoverSeen || v.Pts[1].State != CoverUnseen {
		t.Fatalf("A after re-entry: %+v", v)
	}
	a2 := &d2map.LevelMap{No: 2, Grid: o.lm.Grid} // new game: same level number, new map value
	n.selectCov(a2)
	if _, ok := n.CoverageView(); ok || n.covs[2] != nil {
		t.Fatal("a new game kept the old coverage")
	}
	if n.covs[3] == nil {
		t.Fatal("level B memory dropped by A's reset")
	}
}

// Lock order: covMu is a leaf. The roam's done callback (the bot's, which takes the bot's obMu while the observer
// holds obMu and calls NotePosition, which takes covMu) must never run with covMu held, or the two goroutines deadlock
// (sandbox hang 2026-11-11). done() probes the mutex: TryLock fails if the roam still holds it.
func TestRoamNeverCallsDoneUnderCovMu(t *testing.T) {
	s, n := newKnown(t, openField(2000, 2000, 120, 120), input.Point{X: 2010, Y: 2010}, true)
	calls := 0
	finished := make(chan error, 1)
	go func() {
		finished <- n.Explore(ctxT(t), func() bool {
			calls++
			if !n.covMu.TryLock() {
				t.Error("done() ran with covMu held")
				return true
			}
			n.covMu.Unlock()
			return calls > 400 || len(s.clicks) > 200
		})
	}()
	select {
	case <-finished:
	case <-time.After(60 * time.Second):
		t.Fatal("roam did not finish: lock inversion?")
	}
	if calls == 0 {
		t.Fatal("done() was never called")
	}
}

// A way that opens after the coverage points were made (Tyrael's door after Duriel dies, decomp-tyrael-door-2026-12-12,
// drill run tyrbot-1: "roam: done visited 12 points 12" on every try) must get coverage points of its own. Must fail
// without the rebuild: the second roam reports ErrExplored at once and the far half stays unvisited.
func TestRoamCoversGroundThatOpensLater(t *testing.T) {
	g := openField(2000, 2000, 100, 60)
	wall := d2map.Rect{X: 2060, Y: 2000, W: 4, H: 60}
	blockRect(g, wall)
	s, n := newKnown(t, g, input.Point{X: 2010, Y: 2030}, true)
	if err := n.Explore(ctxT(t), nil); !errors.Is(err, ErrExplored) {
		t.Fatalf("sealed: err = %v", err)
	}
	_, before := n.Coverage()
	open := make([]uint16, wall.W*wall.H) // the door opens: the game's collision and what the navigator knows
	g.SetBlock(wall, open)
	s.Current().Grid.SetBlock(wall, open)
	n.invalidate() // the real world swaps the Grid on refresh, which changes the field key
	far := func() bool {
		p, err := n.in.Pos()
		return err == nil && p.X > 2070
	}
	if err := n.Explore(ctxT(t), far); err != nil {
		t.Fatalf("opened: err = %v, want the walk to reach the far half", err)
	}
	if _, after := n.Coverage(); after <= before {
		t.Fatalf("points %d then %d, want more once the wall is gone", before, after)
	}
}
