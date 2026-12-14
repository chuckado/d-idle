package bot

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// Knob boss.andarielGateFromPlan: off leaves the world untouched; on reads the class row of actgates.json, tested with the
// Sorceress and a second build (Barbarian: its own level, antidotes). An unknown class is an error that names it.
func TestFillAndarielPlan(t *testing.T) {
	g := campaignRig(t, &fakeQuests{}, 3)
	var off task.World
	g.r.fillAndarielPlan(&off, d2.Sorceress)
	if off.AndarielPlan != (task.AndarielPlan{}) {
		t.Fatalf("knob 0 filled the plan: %+v", off.AndarielPlan)
	}
	g.r.e.Tune.Boss.AndarielGateFromPlan = 1
	for _, c := range []struct {
		class                         d2.Class
		level, merc, potions, antidot int
	}{
		{d2.Sorceress, 18, 18, 6, 0},
		{d2.Barbarian, 16, 15, 6, 3},
	} {
		var w task.World
		g.r.fillAndarielPlan(&w, c.class)
		p := w.AndarielPlan
		if !p.On || p.Err != "" || p.Level != c.level || p.LevelMerc != c.merc || p.Potions != c.potions || p.Antidotes != c.antidot {
			t.Errorf("%v: %+v, want level %d/%d potions %d antidotes %d", c.class, p, c.level, c.merc, c.potions, c.antidot)
		}
	}
	var w task.World
	g.r.fillAndarielPlan(&w, d2.Class(99))
	if !w.AndarielPlan.On || !strings.Contains(w.AndarielPlan.Err, "unknown class") {
		t.Errorf("unknown class: %+v", w.AndarielPlan)
	}
}
