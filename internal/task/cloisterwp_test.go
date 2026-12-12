package task_test

import (
	"context"
	"strings"
	"testing"

	"d2lod-bot/internal/task"
	"d2lod-bot/internal/task/sim"
)

// driveCloister runs the Normal Act 1 campaign of a clvl 28 hero (a Sorceress-like caster or a Paladin-like melee build row)
// through the Tools of the Trade chunk.
func driveCloister(t *testing.T, caster bool, mut func(g *sim.Game)) *sim.Game {
	t.Helper()
	g := sim.New(true)
	g.SetLevel(28)
	g.XPStep = 0
	g.W.Potions, g.W.HasTP, g.W.InTown = 10, true, true
	g.W.Caster, g.W.ImbueUseful = caster, !caster
	g.W.RouteMinLevel, g.W.RouteMinLevelMerc = 0, 0
	g.MarkDone(task.QDen)
	mut(g)
	ex := task.NewExecutor(g, g)
	c := task.NormalAct1(task.Act1Options{SkipTower: true})
	for i := 0; i < 80; i++ {
		if _, err := ex.Tick(context.Background(), c); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

func logIdx(g *sim.Game, prefix string) int {
	for i, l := range g.Log {
		if strings.HasPrefix(l, prefix) {
			return i
		}
	}
	return -1
}

var cloisterBuilds = []struct {
	name   string
	caster bool
}{{"sorceress", true}, {"paladin", false}}

// The Tools chunk activates the Outer Cloister waypoint before the Barracks trip and the Jail 1 then Inner Cloister waypoints
// after the Smith (design option C, docs/research/barracks-and-waypoints-design-2026-12-11.md).
func TestToolsChunkActivatesCloisterWaypoints(t *testing.T) {
	for _, tc := range cloisterBuilds {
		g := driveCloister(t, tc.caster, func(*sim.Game) {})
		outer, barracks, kill := logIdx(g, "wp:27"), logIdx(g, "travel:28"), logIdx(g, "kill:The Smith")
		jail, inner := logIdx(g, "wp:29"), logIdx(g, "wp:32")
		if outer < 0 || barracks < outer || kill < barracks || jail < kill || inner < jail {
			t.Errorf("%s: wp27 %d, barracks %d, smith %d, wp29 %d, wp32 %d (log %v)", tc.name, outer, barracks, kill, jail, inner, g.Log)
		}
	}
}

// A waypoint that is already active removes its step.
func TestActiveCloisterWaypointRemovesItsStep(t *testing.T) {
	for _, tc := range cloisterBuilds {
		g := driveCloister(t, tc.caster, func(g *sim.Game) { g.W.WPs[task.InnerCloister] = true })
		if logIdx(g, "wp:32") >= 0 {
			t.Errorf("%s: active Inner Cloister waypoint was activated again: %v", tc.name, g.Log)
		}
		if logIdx(g, "wp:29") < 0 || logIdx(g, "wp:27") < 0 {
			t.Errorf("%s: the other waypoints were skipped: %v", tc.name, g.Log)
		}
	}
}

// A waypoint step that keeps failing is skipped; the chunk (Smith, Malus, the later waypoints) goes on.
func TestFailingCloisterWaypointSkipsOnlyItsStep(t *testing.T) {
	for _, tc := range cloisterBuilds {
		g := driveCloister(t, tc.caster, func(g *sim.Game) {
			for _, k := range []string{"wp:27", "wp:29"} {
				for i := 0; i < 10; i++ {
					g.Fail[k] = append(g.Fail[k], context.DeadlineExceeded)
				}
			}
		})
		if logIdx(g, "kill:The Smith") < 0 || logIdx(g, "interact:Malus stand") < 0 || logIdx(g, "wp:32") < 0 {
			t.Errorf("%s: chunk stopped after a failed waypoint: %v", tc.name, g.Log)
		}
	}
}
