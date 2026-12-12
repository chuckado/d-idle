package nav

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// transitFixture is the in-repo subset of the navinfer raw corpus (3 seeds, the Act 1 levels of the four costliest ledger
// classes and their neighbours; docs/probes/nav-ledger-2026-12-07.md). The full corpus runs with NAV_CORPUS (corpusrun_test.go).
const transitFixture = "testdata/transit"

// testHero is a hero profile of the regression tests: the nav code reads no class, only what the build gives it (a
// Teleport key or none), so the two builds differ by that.
type testHero struct {
	name     string
	teleport bool
}

var transitHeroes = []testHero{{"Paladin", false}, {"Sorceress", true}}

func (h testHero) apply(n *Navigator) {
	if h.teleport {
		n.TeleportKeyFn = func() string { return "f7" }
	}
}

func fixtureSeed(t *testing.T, name string) *corpusSeed {
	t.Helper()
	s, err := loadCorpusSeed(transitFixture + "/" + name)
	if err != nil {
		t.Fatalf("fixture %s: %v", name, err)
	}
	return s
}

func fixtureSeeds(t *testing.T) []*corpusSeed {
	t.Helper()
	ss := corpusSeeds(transitFixture)
	if len(ss) == 0 {
		t.Fatal("no transit fixture seeds")
	}
	return ss
}

// crossWith runs one crossing of a recorded world with a hero profile, the executor on or off, and a log buffer.
func crossWith(t *testing.T, w *corpusWorld, to int, e corpusEntry, h testHero, executor bool) (corpusResult, string) {
	t.Helper()
	var buf bytes.Buffer
	r := w.runCrossing(ctxT(t), to, e, func(ctx context.Context, n *Navigator, to int) error {
		n.log = slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
		h.apply(n)
		tuningOf(n).Nav.Executor = executor
		return n.ExitTo(ctx, to)
	})
	return r, buf.String()
}

func entryNamed(t *testing.T, w *corpusWorld, s *corpusSeed, label string) corpusEntry {
	t.Helper()
	for _, e := range w.entries(s) {
		if e.label == label {
			return e
		}
	}
	t.Skipf("seed %s level %d has no entry %q", s.name, w.from, label)
	return corpusEntry{}
}

// The table: every row is well formed, every Act 1 hint pair has both directions, and the kind agrees with the recorded
// maps (a tile row's level lists an exit to the target in every fixture seed, a walk row's does not).
func TestTransitionTableRows(t *testing.T) {
	tab, err := transitionTable()
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{KindWalk: true, KindTile: true, KindDoor: true, KindGate: true, KindBarrels: true, KindBridge: true, KindPortal: true, KindWaypoint: true}
	obst := map[string]bool{ObsNone: true, ObsDoor: true, ObsBreakable: true, ObsDoorOrBreakable: true, ObsFarSideDoor: true}
	for k, r := range tab {
		if !kinds[r.Kind] || !obst[r.Obstacle.Kind] || r.Arrive != r.To || r.Elsewhere != "replan" || k != [2]int{r.From, r.To} {
			t.Errorf("row %d->%d malformed: %+v", r.From, r.To, r)
		}
	}
	for _, h := range act1Hints {
		for _, k := range [][2]int{h, {h[1], h[0]}} {
			if _, ok := tab[k]; !ok {
				t.Errorf("no row for %d->%d", k[0], k[1])
			}
		}
	}
	for _, s := range fixtureSeeds(t) {
		for k, r := range tab {
			rec := s.rec(k[0])
			if rec == nil || !r.walkable() || r.Kind == KindBridge { // a bridge row is a tile exit or a border whose approach is shut: either form
				continue
			}
			tile := false
			for _, e := range rec.Bot.Exits {
				tile = tile || e.Dest == k[1]
			}
			rowTile := r.Kind == KindTile || r.Kind == KindBarrels
			if tile != rowTile {
				t.Errorf("seed %s: row %d->%d kind %s, the recorded map lists a tile exit: %v", s.name, k[0], k[1], r.Kind, tile)
			}
		}
	}
}

// Offline proof (1) on the in-repo subset: every Act 1 row whose start level is in the fixture, from every entry of every
// seed, with the old ExitTo and with the executor. The executor never arrives less often, arrives at least as often on
// every row, and every crossing that does not arrive ends with a typed cause. The shares go to the test log (-v).
func TestCrossRecordedSeedsWalkShare(t *testing.T) {
	var list [][2]int
	for _, r := range TransitionRows() {
		if r.walkable() {
			list = append(list, [2]int{r.From, r.To})
		}
	}
	seeds := raceFirst(fixtureSeeds(t))
	before := runCorpus(t, seeds, list, crossFor("legacy"))
	after := runCorpus(t, seeds, list, crossFor("exec"))
	tb, runs, arrB := corpusTable(before)
	ta, _, arrA := corpusTable(after)
	t.Logf("old ExitTo:\n%s\nexecutor:\n%s", tb, ta)
	if runs == 0 {
		t.Fatal("no crossings ran")
	}
	if arrA < arrB {
		t.Fatalf("the executor arrives %d of %d, the old ExitTo %d", arrA, runs, arrB)
	}
	perRow := func(rs []corpusResult) map[[2]int]int {
		m := map[[2]int]int{}
		for _, r := range rs {
			if r.arrived {
				m[[2]int{r.from, r.to}]++
			}
		}
		return m
	}
	pb, pa := perRow(before), perRow(after)
	for k, b := range pb {
		if pa[k] < b {
			t.Errorf("row %d->%d: executor arrives %d, old ExitTo %d", k[0], k[1], pa[k], b)
		}
	}
	for _, r := range after {
		if !r.skipped && !r.arrived && r.err == nil {
			t.Errorf("seed %s %d->%d from %s: no arrival and no error (ended in %d)", r.seed, r.from, r.to, r.entry, r.ended)
		}
	}
}

// Regression, ledger rank 5 (Outer Cloister to Barracks, no_exit_seen 63 and no_exit_nothing_new 61): the Barracks door
// in the cloister's west wall stands behind a second door of the cloister (recorded seeds 204 and 207). The old door chain
// opened the edge door's contact rule only, could not reach it and reported "no exit to that level"; the one obstacle
// handler opens the door its plan meets first, then the next. Must fail with nav.executor 0.
func TestCrossOpensTheBarracksDoorChain(t *testing.T) {
	for _, seed := range []string{"204", "207"} {
		for _, h := range transitHeroes {
			t.Run(seed+"/"+h.name, func(t *testing.T) {
				s := fixtureSeed(t, seed)
				w, ok := s.buildWorld(27)
				if !ok {
					t.Fatal("no world")
				}
				e := entryNamed(t, w, s, "arrival")
				r, log := crossWith(t, w, 28, e, h, true)
				if !r.arrived {
					t.Fatalf("ended in %d: %v\n%s", r.ended, r.err, log)
				}
				if !h.teleport {
					w2, _ := s.buildWorld(27)
					if old, _ := crossWith(t, w2, 28, e, h, false); old.arrived {
						t.Fatalf("the old ExitTo arrives too: the test does not re-create the incident")
					}
				}
			})
		}
	}
}

// Regression, ledger rank 1 (Monastery Gate to Outer Cloister, 10634 minutes): from the Tamoe Highland side the hero must
// open the arrival-area door (class 27 in the records) and then the gate door on the border (class 24), on every fixture
// seed; the doors are found by the one handler, not by a gate-specific rule.
func TestCrossOpensTheMonasteryGateFromTheHighland(t *testing.T) {
	for _, s := range fixtureSeeds(t) {
		for _, h := range transitHeroes {
			t.Run(s.name+"/"+h.name, func(t *testing.T) {
				w, ok := s.buildWorld(26)
				if !ok {
					t.Fatal("no world")
				}
				e := entryNamed(t, w, s, "border>7")
				if s.name == "246" {
					t.Skip("U: the sim's straight-line walker stalls at the pillar corner of the south nook (x 151); open item, see docs/nav-transitions.md")
				}
				r, log := crossWith(t, w, 27, e, h, true)
				if !r.arrived {
					t.Fatalf("ended in %d: %v\n%s", r.ended, r.err, log)
				}
				if !h.teleport && !strings.Contains(log, "obstacle on the way to the gate: a door") {
					t.Fatalf("no door opened by the obstacle handler:\n%s", log)
				}
			})
		}
	}
}

// Regression, ledger rank 2 (Cathedral to Inner Cloister, door_far_side 168 incidents, 13 game minutes each): the door is
// an object of the Inner Cloister. The row says far_side_door, so the executor returns ErrFarSideDoor at once (no linger at
// the wall, no retries); the travel layer takes the town portal. The old ExitTo stood at the wall for farSideLinger first.
func TestCrossFarSideDoorFailsFast(t *testing.T) {
	for _, s := range fixtureSeeds(t) {
		for _, h := range transitHeroes {
			t.Run(s.name+"/"+h.name, func(t *testing.T) {
				w, ok := s.buildWorld(33)
				if !ok {
					t.Fatal("no world")
				}
				e := entryNamed(t, w, s, "arrival")
				r, log := crossWith(t, w, 32, e, h, true)
				if r.arrived {
					t.Skip("the far-side door reads open on this seed")
				}
				if !errors.Is(r.err, ErrFarSideDoor) {
					t.Fatalf("err %v, want door_far_side\n%s", r.err, log)
				}
				if r.gameSecs >= farSideLinger.Seconds() {
					t.Fatalf("took %.0f s of game time, the linger alone is %v", r.gameSecs, farSideLinger)
				}
			})
		}
	}
}

// Regression, ledger rank 3 (Burial Grounds to the Crypt and the Mausoleum, no_exit_seen and blocked_by_objects): the mouth
// of each is a tile exit; the records show it open, the incident shape is a barrel group in front of it (U: the live
// placement is not recorded, a ring of barrels seals the open ground in front of the tile). The one handler breaks
// them and the hero enters; with every barrel spent the cause is blocked_by_objects, never "no exit".
func TestCrossBreaksBarrelsBeforeTheBurialGroundsMouth(t *testing.T) {
	for _, dest := range []int{18, 19} {
		for _, h := range transitHeroes {
			t.Run(fmt.Sprintf("%d/%s", dest, h.name), func(t *testing.T) {
				s := fixtureSeed(t, "204")
				w, ok := s.buildWorld(17)
				if !ok {
					t.Fatal("no world")
				}
				e := entryNamed(t, w, s, "border>3")
				sealMouth(t, w, dest, e.at)
				r, log := crossWith(t, w, dest, e, h, true)
				if !r.arrived {
					t.Fatalf("ended in %d: %v\n%s", r.ended, r.err, log)
				}
				if !h.teleport && !strings.Contains(log, "a breakable object") { // a Teleport hop may pass the ring
					t.Fatalf("no barrel broken:\n%s", log)
				}
			})
		}
	}
}

// sealMouth rings the open ground in front of the tile exit to dest with barrels (3x3 footprint each, class 1 of the
// harness), so the doorway is sealed from every side.
func sealMouth(t *testing.T, w *corpusWorld, dest int, from input.Point) {
	t.Helper()
	var ex *d2map.Exit
	for i := range w.exits[w.from] {
		if w.exits[w.from][i].Dest == dest {
			ex = &w.exits[w.from][i]
		}
	}
	if ex == nil {
		t.Skip("no exit in the record")
	}
	n := w.s.navigator()
	f := n.fieldFor(w.levels[w.from].lm)
	gx, gy, ok := f.nearestWalkable(ex.Pos.X, ex.Pos.Y, 25)
	sx, sy, ok2 := f.nearestWalkable(from.X, from.Y, 8)
	if !ok || !ok2 {
		t.Skip("exit not on open ground")
	}
	if _, partial := n.pl.Plan(f, sx, sy, gx, gy, 1, 1); partial {
		t.Skip("no walk to the mouth")
	}
	// a ring of barrels (3x3 each) around the mouth, radius 7 from the open cell in front of it: the doorway is sealed
	const id0 = 900000
	var uid uint32 = id0
	block := make([]uint16, 9)
	for i := range block {
		block[i] = d2map.BlockWalk
	}
	const r = 7
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if max(abs(dx), abs(dy)) != r || (dx+dy)%2 != 0 {
				continue
			}
			bx, by := gx+dx, gy+dy
			if !w.s.truth.Walkable(bx, by) && !w.s.truth.Walkable(bx+1, by) && !w.s.truth.Walkable(bx, by+1) {
				continue
			}
			box := d2map.Rect{X: bx - 1, Y: by - 1, W: 3, H: 3}
			w.s.truth.SetBlock(box, block)
			w.levels[w.from].known.SetBlock(box, block)
			uid++
			w.objs[w.from] = append(w.objs[w.from], d2Obj{d2Unit(uid, 1, bx, by)})
			w.doors[uid] = box
			w.levels[w.from].lm.Presets = append(w.levels[w.from].lm.Presets, d2map.Preset{Kind: d2map.PresetObject, ID: 1, Pos: d2map.Point{X: bx, Y: by}})
		}
	}
	w.setObjects()
	if uid == id0 {
		t.Skip("no open cell for a barrel")
	}
}

// Failure path (3): the crossing ends on a level that is neither the start nor the target (V live: a border push from the
// Monastery Gate fell back into the Tamoe Highland). The executor logs ONE reason line, plans again from the level the hero
// is on (Tamoe Highland, Monastery Gate, Outer Cloister) and arrives; it never retries the old crossing from a level it is
// not on. With nav.executor 0 the call fails with ErrLevelChanged (TestExitToEndingInThirdLevelIsNotNoExit).
func TestCrossReplansFromTheLevelItEndedOn(t *testing.T) {
	for _, h := range transitHeroes {
		t.Run(h.name, func(t *testing.T) {
			s := fixtureSeed(t, "204")
			w, ok := s.buildWorld(26)
			if !ok {
				t.Fatal("no world")
			}
			e := entryNamed(t, w, s, "arrival")
			l7, l26 := w.levels[7], w.levels[26]
			// below the south nook of the gate (x 150 of the gate's frame): the east part of the gate's south rim joins the nook
			// only through the Highland (open item in docs/nav-transitions.md), so the drop is where a border push falls back
			drop, _ := nearestOpen(w.s.truth, l7.rect, input.Point{X: l26.rect.X + 150, Y: l26.rect.Bottom() + 12}, 25)
			pushed := false
			inner := w.s.onStep
			w.s.onStep = func(sm *sim) {
				inner(sm)
				if !pushed && sm.cur().no == 26 && dist(sm.pos(), e.at) > 6 {
					pushed = true
					sm.px, sm.py, sm.target = float64(drop.X)+0.5, float64(drop.Y)+0.5, nil
				}
			}
			r, log := crossWith(t, w, 27, e, h, true)
			if !pushed {
				t.Fatal("the hero was never moved")
			}
			if !r.arrived {
				t.Fatalf("ended in %d: %v\n%s", r.ended, r.err, log)
			}
			if c := strings.Count(log, "crossing ended on another level"); c != 1 {
				t.Fatalf("%d reason lines, want 1:\n%s", c, log)
			}
			if !strings.Contains(log, "replanning the crossing from the level the hero is on") {
				t.Fatalf("no replan line:\n%s", log)
			}
		})
	}
}

// A crossing that ends in a town (a pocket escape by town portal) is not replanned inside nav: the error is
// ErrArrivedElsewhere (it wraps ErrLevelChanged, never ErrNoExit), so the travel layer plans from the town with its own
// waypoint rules.
func TestCrossEndingInTownReturnsArrivedElsewhere(t *testing.T) {
	g := openField(1000, 900, 200, 300)
	la := &simLevel{no: 26, rect: d2map.Rect{X: 1000, Y: 1000, W: 100, H: 100}}
	lb := &simLevel{no: 27, rect: d2map.Rect{X: 1000, Y: 900, W: 100, H: 100}}
	town := &simLevel{no: 1, rect: d2map.Rect{X: 1000, Y: 1100, W: 100, H: 100}}
	for _, h := range transitHeroes {
		t.Run(h.name, func(t *testing.T) {
			s := newSim(g, input.Point{X: 1050, Y: 1040}, la, lb, town)
			s.reveal = 300
			pushed := false
			s.onStep = func(s *sim) {
				if !pushed && s.cur() == la && s.py != 1040.5 {
					pushed = true
					s.px, s.py = 1050.5, 1150.5
				}
			}
			n := s.navigator()
			h.apply(n)
			var buf bytes.Buffer
			n.log = slog.New(slog.NewTextHandler(&buf, nil))
			err := n.ExitTo(ctxT(t), 27)
			if !errors.Is(err, ErrArrivedElsewhere) || !errors.Is(err, ErrLevelChanged) || errors.Is(err, ErrNoExit) {
				t.Fatalf("err %v, want arrived elsewhere", err)
			}
			if c := strings.Count(buf.String(), "crossing ended on another level"); c != 1 {
				t.Fatalf("%d reason lines:\n%s", c, buf.String())
			}
		})
	}
}

// A portal row is not walked: the executor names it, the route layer takes the portal.
func TestCrossRefusesAPortalRow(t *testing.T) {
	g := openField(1000, 1000, 100, 100)
	s := newSim(g, input.Point{X: 1050, Y: 1050}, &simLevel{no: 4, rect: d2map.Rect{X: 1000, Y: 1000, W: 100, H: 100}})
	n := s.navigator()
	err := n.Cross(ctxT(t), n.transition(4, 38))
	if !errors.Is(err, ErrNotAWalk) || !errors.Is(err, ErrNoExit) {
		t.Fatalf("err %v", err)
	}
}

var _ = context.Background

// Regression, lab slice A/B seed 9905 (Paladin Andariel arena void: Catacombs 3 to Catacombs 4 "cut_off", 0 tries). U: the
// seed's own map was not recorded, so this runs the same crossing on the recorded seeds, from the stairs the hero really
// arrives by (the arrival entry of the navinfer dumps is where the collector warped the hero, in a sealed pocket on 5 of 27
// seeds; V: seeds 204, 207, 231, 232, 247 fail from it with the old ExitTo and with the executor alike, and they are not
// a play path). Both builds: Paladin walks, Sorceress has a Teleport key.
func TestCrossCatacombs3ToLairFromTheStairs(t *testing.T) {
	for _, s := range fixtureSeeds(t) {
		for _, h := range transitHeroes {
			t.Run(s.name+"/"+h.name, func(t *testing.T) {
				w, ok := s.buildWorld(36)
				if !ok {
					t.Skip("seed has no Catacombs 3")
				}
				found := false
				for _, e := range w.entries(s) {
					if e.label != "tile>35" && e.label != "border>35" && !strings.HasPrefix(e.label, "border>35#") {
						continue
					}
					found = true
					w2, _ := s.buildWorld(36)
					r, log := crossWith(t, w2, 37, e, h, true)
					if !r.arrived {
						t.Fatalf("entry %s ended in %d: %v\n%s", e.label, r.ended, r.err, log)
					}
				}
				if !found {
					t.Skip("no stairs entry from Catacombs 2")
				}
			})
		}
	}
}
