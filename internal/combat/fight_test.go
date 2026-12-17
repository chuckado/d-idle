package combat

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
)

// A runner (monstats Run column, data) in the pack holds the melee back-off; the same pack of walkers still backs off.
// Two builds: the default Paladin and the Blizzard Paladin.
func TestMeleeGuardHoldsAgainstRunners(t *testing.T) {
	for _, build := range []Build{"", BuildBlizzard} {
		for _, run := range []int{0, 3} {
			h, g := newHandGame(t)
			cat := palCatalog()
			m := *cat.Monsters[clsFallen]
			m.Run = run
			cat.Monsters[clsFallen] = &m
			h.f.SetCatalog(cat)
			g.p.LeftSkill = 106
			g.aura = 102
			h.s.life = 50
			for i := 0; i < 5; i++ {
				h.s.addMon(uint32(10+i), clsFallen, 101+float64(i%3), 101+float64(i/3), 400, 0, 0)
			}
			snap, _ := g.snap()
			moved, err := h.f.meleeGuard(context.Background(), snap, ProfileFor(d2.Paladin, build).Melee, newFightState())
			if err != nil || moved != (run == 0) {
				t.Errorf("build %q run %d: moved=%v err=%v", build, run, moved, err)
			}
		}
	}
}
