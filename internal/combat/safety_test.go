package combat

import (
	"testing"

	"d2lod-bot/internal/env"
)

// Card portalearly: in a fight a scroll beats the potion below combat.portalEarlyPct. The rule reads no class; two life
// bars (Sorceress-sized and Paladin-sized) stand in for the two builds.
func TestPortalEarly(t *testing.T) {
	var hp Belt
	hp.Cols[0] = BeltColumn{PotionHealing, 3, 4, false}
	for _, b := range []struct {
		name string
		max  int
	}{{"sorceress", 300}, {"paladin", 900}} {
		for _, soft := range []bool{false, true} {
			mk := func(pctLife int, portal bool, mod func(*SafetyInput)) SafetyInput {
				in := SafetyInput{Life: b.max * pctLife / 100, Max: b.max, Belt: hp, InFight: true, HasPortal: portal, HealReady: true,
					Softcore: soft, Tune: env.DefaultCombatTuning()}
				if mod != nil {
					mod(&in)
				}
				return in
			}
			off := func(in *SafetyInput) { in.Tune.PortalEarlyPct = 0 }
			staged := func(in *SafetyInput) { in.Staged = true }
			blocked := func(in *SafetyInput) { in.Adjacent = 8 }
			for _, c := range []struct {
				name string
				in   SafetyInput
				want SafetyAction
			}{
				{"39 with scroll and potion: portal", mk(39, true, nil), TownPortal},
				{"41 with scroll: drink", mk(41, true, nil), DrinkLife},
				{"39 no scroll: drink", mk(39, false, nil), DrinkLife},
				{"39 exposed cast: guard downgrades to drink", mk(39, true, blocked), DrinkLife},
				{"39 staged: unchanged drink", mk(39, true, staged), DrinkLife},
				{"39 knob 0: old drink", mk(39, true, off), DrinkLife},
			} {
				if got := Decide(c.in); got != c.want {
					t.Errorf("%s soft=%v %s: got %v want %v", b.name, soft, c.name, got, c.want)
				}
			}
		}
	}
	if d := env.DefaultCombatTuning(); d.PortalEarlyPct != 40 {
		t.Errorf("default %d want 40", d.PortalEarlyPct)
	}
}
