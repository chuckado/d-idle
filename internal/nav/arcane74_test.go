package nav

import (
	"compress/gzip"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// arcane74Grid is the Arcane Sanctuary (area 74) as the lab d2d serves it on arrival at the waypoint: 900 by 900 subtiles,
// read-only `debug grid 5`, hero at (448,448) (FIXTURE capture 2026-12-13, run 20261213-151542 family, bot env
// D2BOT_GRIDCAPTURE; CHEATED setup hero, the map is the engine's own and is not a gameplay value). '.' open, '#' blocked.
func arcane74Grid(t *testing.T) (*d2map.Grid, d2map.Rect) {
	t.Helper()
	f, err := os.Open("testdata/arcane74.grid.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")[1:] // line 0 is the capture header
	w := len(rows[0])
	g := d2map.NewGrid()
	cells := make([]uint16, w*len(rows))
	for y, r := range rows {
		for x, c := range r {
			if c == '#' {
				cells[y*w+x] = 1
			}
		}
	}
	rect := d2map.Rect{X: 0, Y: 0, W: w, H: len(rows)}
	g.SetBlock(rect, cells)
	return g, rect
}

// act2summoner: from the waypoint platform a casting hero reaches the Summoner's end by hops (the data allows it; the live
// Sorceress ran out of mana after one hop, the kit has 35 mana and Teleport costs 24). A walking hero follows the plan to a
// diagonal seam (two floors that touch at a corner, both orthogonal neighbours blocked) and stops there: the sim, like the
// live engine (stalls at (102,503) in runs 20261213-144314 and the lab night 2026-11-28), does not cut a blocked corner.
func TestArcane74WaypointPlatformToTheWestEnd(t *testing.T) {
	g, rect := arcane74Grid(t)
	goal := input.Point{X: 8, Y: 443}
	newRun := func() (*sim, *Navigator) {
		s := newSim(g, input.Point{X: 448, Y: 448}, &simLevel{no: 74, rect: rect})
		s.reveal = 900 // the lab engine serves the whole level at once (known 810000 of 810000 cells)
		s.revealRooms()
		return s, s.navigator()
	}
	t.Run("Sorceress", func(t *testing.T) {
		s, n := newRun()
		n.TeleportKey = "f2"
		if err := n.TeleportTo(ctxT(t), goal.X, goal.Y); err != nil {
			t.Fatalf("%v (at %v)", err, s.pos())
		}
		if d := dist(s.pos(), goal); d > 12 {
			t.Fatalf("ended %.0f away at %v", d, s.pos())
		}
	})
	t.Run("Paladin", func(t *testing.T) {
		s, n := newRun()
		var err error
		for i := 0; i < 8; i++ { // GoTo is capped per call (nav.walkTimeoutSec); boss.gotoAnchor re-issues it
			if err = n.GoTo(ctxT(t), goal); err == nil || !errors.Is(err, ErrTimeout) {
				break
			}
		}
		if err == nil {
			return // a future planner that avoids the seams: fine
		}
		p := s.pos()
		blocked := func(x, y int) bool { return !g.Walkable(x, y) }
		seam := false
		for dx := -1; dx <= 1; dx += 2 {
			for dy := -1; dy <= 1; dy += 2 {
				if g.Walkable(p.X+dx, p.Y+dy) && blocked(p.X+dx, p.Y) && blocked(p.X, p.Y+dy) {
					seam = true
				}
			}
		}
		if !seam || dist(p, goal) < 30 {
			t.Fatalf("stopped at %v (%v), not at a diagonal seam", p, err)
		}
	})
}
