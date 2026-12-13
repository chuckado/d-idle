package bot

import (
	"testing"
	"time"

	"d2lod-bot/internal/task"
)

// R1 (card deathrules, owner decision 2026-12-11): at the default tuning a road floor the hero cannot hold for 5 game minutes
// forgives one potion (it was 30). Melee and caster worlds.
func TestRelaxKitDefaultForgivesAfterFiveMinutes(t *testing.T) {
	for name, caster := range map[string]bool{"paladin": false, "sorceress": true} {
		g := newRig(t)
		world := func() task.World {
			return task.World{Caster: caster, Potions: 4, KitPlan: &task.KitPlan{Healing: 6, HealingSlack: 1, Portals: 1}}
		}
		w := world()
		g.r.relaxKit(&w)
		g.clock.Sleep(4 * time.Minute)
		w = world()
		g.r.relaxKit(&w)
		if w.KitPlan.Relax != 0 {
			t.Fatalf("%s: relaxed after 4 minutes", name)
		}
		g.clock.Sleep(2 * time.Minute)
		w = world()
		g.r.relaxKit(&w)
		if w.KitPlan.Relax != 1 || task.KitHealingFloor(w) != 4 {
			t.Fatalf("%s: after 6 short minutes relax=%d floor=%d, want 1 and 4", name, w.KitPlan.Relax, task.KitHealingFloor(w))
		}
	}
}
