package nav

import (
	"math"
	"testing"

	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/input"
)

// act2summoner: two floors meet at a corner (a diagonal seam, as the Arcane Sanctuary's maze does at (102,503)). The seam
// plan leads the walk to the corner, where the hero cannot cut through, and GoTo used to end stuck there although a pad
// pair on the first floor leads to the second. Both builds walk it (the hop is class-free).
func TestGoToHopsAPadWhenTheSeamWalkIsStuck(t *testing.T) {
	for _, cls := range []string{"Paladin", "Sorceress"} {
		t.Run(cls, func(t *testing.T) {
			g := openField(1000, 1000, 100, 100)
			blockRect(g, d2map.Rect{X: 1040, Y: 1000, W: 60, H: 40}) // north-east of floor A
			blockRect(g, d2map.Rect{X: 1000, Y: 1040, W: 40, H: 60}) // south-west of floor A
			l1 := &simLevel{no: 74, rect: d2map.Rect{X: 1000, Y: 1000, W: 100, H: 100}}
			s := newSim(g, input.Point{X: 1010, Y: 1010}, l1)
			s.reveal = 200
			s.revealRooms()
			pad, twin := input.Point{X: 1020, Y: 1030}, input.Point{X: 1070, Y: 1050}
			s.objects = append(s.objects, d2Unit(41, 192, pad.X, pad.Y), d2Unit(42, 192, twin.X, twin.Y))
			armed := true
			s.onStep = func(s *sim) {
				d := math.Hypot(s.px-float64(pad.X), s.py-float64(pad.Y))
				if d > 6 {
					armed = true
				} else if d < 2 && armed {
					armed = false
					s.px, s.py = float64(twin.X)+0.5, float64(twin.Y)-1+0.5
				}
			}
			goal := input.Point{X: 1085, Y: 1085}
			if err := s.navigator().GoTo(ctxT(t), goal); err != nil {
				t.Fatalf("goto: %v (at %v)", err, s.pos())
			}
			if dist(s.pos(), goal) > 8 {
				t.Fatalf("ended at %v", s.pos())
			}
		})
	}
}
