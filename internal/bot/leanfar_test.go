package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// Owner decision 2026-12-11 (recert time budget, seed 6112: 575 minutes in Blood Moor at clvl 13+): a lean hero (no town portal, few
// potions) from clvl 13 may leave the first field for areas the kitFloor tier row opens (monsters farBelow levels under it);
// below clvl 13 it stays on the first field. Two classes.
func TestLeanHeroFarmsFarBelowAreasFromLevel13(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, tc := range []struct {
			level int
			more  bool
		}{{12, false}, {13, true}, {16, true}} {
			g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) { tu.Route.EarlyRoute = 1 })
			g.r.mlvlFn = func(area int, _ d2.Difficulty) int { return normalMLvl[area] }
			g.w.set(func(w *world) {
				w.class, w.level, w.area, w.life, w.maxL = class, tc.level, 1, 176, 176
				var keep []d2.Unit
				for _, u := range w.items {
					if u.Class != 1 && u.Class != 5 {
						keep = append(keep, u)
					}
				}
				w.items = keep
				for i := 0; i < 2; i++ {
					w.items = append(w.items, d2.Unit{ID: uint32(700 + i), Type: d2.TypeItem, Class: 1, Item: &d2.Item{Where: d2.ContBelt}})
				}
			})
			g.r.poll()
			s := g.r.latest()
			if !g.r.leanHero(s) {
				t.Fatalf("%v clvl %d: the rig hero is not lean", class, tc.level)
			}
			first := g.r.firstFieldArea(s)
			a, ok := g.r.homeBandArea(s, "normal", first, nil)
			if tc.more && (!ok || a == first) {
				t.Errorf("%v clvl %d: homeBandArea %d %v, want an area beyond the first field %d", class, tc.level, a, ok, first)
			}
			if !tc.more && ok {
				t.Errorf("%v clvl %d: homeBandArea %d, want the first field only", class, tc.level, a)
			}
			if tc.more && !g.r.homeReach(s, first)[6] {
				t.Errorf("%v clvl %d: area 6 (monster level 6, at most clvl-6) is not in reach", class, tc.level)
			}
			if n := len(g.r.homeReach(s, first)); tc.more != (n > 1) {
				t.Errorf("%v clvl %d: homeReach has %d areas, more=%v", class, tc.level, n, tc.more)
			}
		}
	}
}
