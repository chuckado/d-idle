package nav

import (
	"compress/gzip"
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// Maggot Lair Level 2 (area 63), the live debug grid 5 of the level (FIXTURE capture 2026-12-14, lab run of
// drill.act2.shaft.stepexec, Sorceress seed 11, bot env D2BOT_GRIDCAPTURE; the map is the engine's own). The hero arrives in a
// sealed room (rows 207..238, x 167..193) whose only openings are the stairs back up to level 62 at (175,205) and a shut door
// (class 230, preset at (165,220), the grid shows its cells (164..166, 222..223) as wall). The gate to level 64 at (120,75) lies in
// the rest of the level. V live (run 20261213-215109, 3 of 3 reps): doorOnTheWay only took a door nearer to the goal than the
// hero, this one is not, so the pocket rule stepped toward the nearest connected cell, the walk left through the stairs, and the
// hero bounced between 62 and 63 for the whole budget.
func maggot63Rows(t *testing.T) []string {
	t.Helper()
	f, err := os.Open("testdata/maggot63.grid.gz")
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
	return strings.Split(strings.TrimSpace(string(data)), "\n")[1:] // line 0 is the capture header
}

// A sealed arrival room: the shut door in its wall is opened although it lies farther from the gate than the hero. Both classes
// (the geometry knows none). Must fail before the fix (no door is used; live the walk took the stairs and the level changed to 62).
func TestExitToOpensTheDoorOfASealedArrivalRoom(t *testing.T) {
	rows := maggot63Rows(t)
	const ox, oy = 1000, 1000
	at := func(x, y int) input.Point { return input.Point{X: ox + x, Y: oy + y} }
	w := len(rows[0])
	for _, cls := range []string{"Paladin", "Sorceress"} {
		t.Run(cls, func(t *testing.T) {
			g := d2map.NewGrid()
			cells := make([]uint16, w*len(rows))
			for y, r := range rows {
				for x, c := range r {
					if c == '#' {
						cells[y*w+x] = 1
					}
				}
			}
			g.SetBlock(d2map.Rect{X: ox, Y: oy, W: w, H: len(rows)}, cells)
			l63 := &simLevel{no: 63, rect: d2map.Rect{X: ox, Y: oy, W: w, H: len(rows)}}
			gate, up := at(120, 75), at(175, 205)
			l64 := &simLevel{no: 64, rect: d2map.Rect{X: gate.X - 2, Y: gate.Y - 6, W: 5, H: 13}}
			l62 := &simLevel{no: 62, rect: d2map.Rect{X: up.X - 3, Y: up.Y - 8, W: 7, H: 8}}
			s := newSim(g, at(176, 212), l64, l62, l63)
			s.reveal = 1000
			s.Update()
			s.reveal = 45
			door := at(165, 220)
			l63.lm.Presets = []d2map.Preset{{Kind: d2map.PresetObject, ID: 230, Pos: d2map.Point{X: door.X, Y: door.Y}}}
			l63.lm.Adjacent = nil
			l63.lm.Exits = []d2map.Exit{{Dest: 64, Pos: d2map.Point{X: gate.X, Y: gate.Y}}, {Dest: 62, Pos: d2map.Point{X: up.X, Y: up.Y}}}
			opened := 0
			s.onInteract = func(s *sim, tg input.Target) error {
				if dist(tg.Pos, door) < 8 {
					opened++
					openDoor(s, d2map.Rect{X: door.X - 2, Y: door.Y + 1, W: 5, H: 4})
				}
				return nil
			}
			n := s.navigator()
			n.doorFn = func(class int) bool { return class == 230 }
			n.exploreFn = func(context.Context, func() bool, *input.Point) error { return ErrExplored }
			n.stayLevel, n.arrival = 63, true
			n.w = fkSim{s}
			var logbuf strings.Builder
			n.log = slog.New(slog.NewTextHandler(&logbuf, nil))
			err := n.ExitTo(ctxT(t), 64)
			// The walk beyond the door is not asserted to the end: the corridor joins the next room through a diagonal seam
			// (a corner touch, (140,221) to (141,222)) that the sim refuses to cut, U whether the engine does (the live rerun
			// shows). What the fix owes: the door used once, the hero out of the pocket and never through the stairs to 62.
			if opened != 1 || s.cur().no == 62 || s.pos().X >= door.X-1 {
				t.Fatalf("%s: ExitTo %v, level %d at %v, door used %d times\n%s", cls, err, s.cur().no, s.pos(), opened, logbuf.String())
			}
		})
	}
}
