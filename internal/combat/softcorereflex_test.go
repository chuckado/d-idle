package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

// Softcore boss-room reflex (card earnedreflex, owner decision 2026-12-14): at the chicken line a ready potion, else a
// town portal, else the fight goes on while a potion is on cooldown; the game is left only with neither. Hardcore keeps
// leaving at the line. Two difficulties stand in for the build axis: the rule reads no class.
func TestSoftcoreReflexLadder(t *testing.T) {
	var hp Belt
	hp.Cols[0] = BeltColumn{PotionHealing, 3, 4, false}
	for _, diff := range []d2.Difficulty{d2.Normal, d2.Hell} {
		tn := env.DefaultCombatTuning()
		line := tn.ChickenPct
		if diff == d2.Hell {
			line = tn.ChickenHellPct
		}
		mk := func(soft bool, b Belt, portal, ready bool) SafetyInput {
			return SafetyInput{Life: line, Max: 100, Diff: diff, Belt: b, InFight: true, HasPortal: portal, HealReady: ready,
				Softcore: soft, Tune: tn}
		}
		for _, c := range []struct {
			name string
			in   SafetyInput
			want SafetyAction
		}{
			{"softcore potion ready", mk(true, hp, true, true), DrinkLife},
			{"softcore potion cooling, portal", mk(true, hp, true, false), TownPortal},
			{"softcore potion cooling, no portal: fight on", mk(true, hp, false, false), SafetyNone},
			{"softcore portal only", mk(true, Belt{}, true, false), TownPortal},
			{"softcore neither: leave", mk(true, Belt{}, false, false), Chicken},
			{"hardcore potion ready still leaves", mk(false, hp, true, true), Chicken},
			{"hardcore neither leaves", mk(false, Belt{}, false, false), Chicken},
		} {
			if got := Decide(c.in); got != c.want {
				t.Errorf("diff %v %s: got %v want %v", diff, c.name, got, c.want)
			}
		}
	}
}
