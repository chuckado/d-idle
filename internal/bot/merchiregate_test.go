package bot

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// The legacy hire chore waits for the real Desert price at the hero's level, never below the knob floor (400): the flat 400
// was short from clvl 12 (docs/research/merc-hire-price-correction-2026-12-11.md).
func TestMercHireGateFollowsRealPrice(t *testing.T) {
	cases := []struct{ clvl, want int }{{10, 400}, {14, 560}, {20, 875}}
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, c := range cases {
			p := &d2.Player{Class: class, Level: c.clvl}
			if got := mercHireGate(400, p); got != c.want {
				t.Errorf("%v clvl %d: gate %d, want %d", class, c.clvl, got, c.want)
			}
		}
	}
	if got := mercHireGate(2000, &d2.Player{Level: 20}); got != 2000 {
		t.Errorf("a knob above the price wins: got %d", got)
	}
}
