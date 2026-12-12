package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// R3 (card deathrules, owner decision 2026-12-11): the lean loop (no town portal, few potions: first field only, no entry below
// 60 percent life) ends at clvl 13. Seed 6112 spent 575 minutes in Blood Moor at clvl 13+. Sorceress and Paladin.
func TestLeanLoopEndsAtLevel13(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, tc := range []struct {
			level int
			lean  bool
		}{{12, true}, {13, false}, {16, false}} {
			g := newRig(t, func(c *Config, d *Deps, tu *env.Tuning) { tu.Route.EarlyRoute = 1 })
			g.w.set(func(w *world) {
				w.class, w.level, w.area, w.life, w.maxL = class, tc.level, 2, 90, 176
				var keep []d2.Unit
				for _, u := range w.items {
					if u.Class != 1 && u.Class != 5 { // no potions, no town portal tome
						keep = append(keep, u)
					}
				}
				w.items = keep
			})
			g.r.poll()
			s := g.r.latest()
			if got := g.r.leanHero(s); got != tc.lean {
				t.Errorf("%v clvl %d: lean %v, want %v", class, tc.level, got, tc.lean)
			}
			if blocked := g.r.leanEntryWhy(s, 4) != ""; blocked != tc.lean {
				t.Errorf("%v clvl %d: entry held %v, want %v", class, tc.level, blocked, tc.lean)
			}
		}
	}
}
