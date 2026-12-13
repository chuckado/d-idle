package bot

import (
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// R11 (card deathrules, owner decision 2026-12-11): at the default tuning every repeat-site ban stays at the base length;
// the 4x and 12x escalation (up to 6 hours) is off. Sorceress and Paladin.
func TestRepeatSiteBanStaysFlatByDefault(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g, _, _ := repeatRig(t)
		g.w.set(func(w *world) { w.class = class })
		for _, off := range []time.Duration{-200, -190, -120, -110, -60, -50} {
			dieAt(g, off*time.Minute, 2)
		}
		if l := g.r.avoid[2].Sub(g.clock.Now()); l > 31*time.Minute {
			t.Errorf("%v: third repeat-site ban lasts %v, want the 30 minute base", class, l)
		}
	}
}
