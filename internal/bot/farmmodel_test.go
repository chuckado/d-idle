package bot

import (
	"testing"

	"d2lod-bot/internal/admit"
	"d2lod-bot/internal/levelplan"
)

// farmModelRates is the offline expectation of one field for a hero of level clvl: XP per minute (areaxp.csv, V run populations, I clear
// time) and gold per minute (kills per minute x 0.131 piles x (3.5 x mlvl - 0.5) coins, xp-gold-trace.md Q7). S: the bot kills slower than the
// time model (about a third, recert-stall-diagnosis section 1), so read the ratios, not the absolute numbers.
func farmModelRates(row levelplan.AreaXP, clvl, mlvl int) (xp, gold float64) {
	return row.PerMin(clvl), row.KillsPerMin() * 0.131 * (3.5*float64(mlvl) - 0.5)
}

// bestOpenField is the best XP per minute among the class's plan fields the kit floor opens for a hero with healing potions, and its gold.
func bestOpenField(t *testing.T, p *Plan, tab levelplan.Table, k admit.KitFloorRow, class string, clvl, healing int) (area int, xp, gold float64) {
	t.Helper()
	ml := func(a int) int { return normalMLvl[a] }
	var fields []int
	seen := map[int]bool{}
	for _, st := range p.stepsFor("normal", class) {
		if !p.IsTown(st.Area) && p.Act(st.Area) == 1 && !seen[st.Area] {
			seen[st.Area] = true
			fields = append(fields, st.Area)
		}
	}
	for _, a := range fields {
		row, ok := tab[a]
		if !ok || ml(a) == 0 || !k.Open(healing, clvl, a, fields, ml) {
			continue
		}
		// only fields the hero may enter by the plan (entry level), the same filter Pick applies
		entered := false
		for _, st := range p.stepsFor("normal", class) {
			if st.Area == a && st.EnterLvl <= clvl {
				entered = true
			}
		}
		if !entered {
			continue
		}
		if x, g := farmModelRates(row, clvl, ml(a)); x > xp {
			area, xp, gold = a, x, g
		}
	}
	return
}

// A hero with 0 or 1 healing potions at clvl 14 to 17 (the recert drain: six Sorceress heroes, 40 to 80 XP per virtual minute) was held in the
// first field. The kit floor tier for a hero that far above a field's monsters opens the better fields: the best open field pays several times
// more XP and gold per minute, for the Sorceress rows and the Paladin level plan alike, and nothing changes below clvl 14.
func TestKitFloorFarTierLiftsTheThinKitFarm(t *testing.T) {
	p, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	tab, err := levelplan.LoadTable()
	if err != nil {
		t.Fatal(err)
	}
	rs, err := admit.Load()
	if err != nil {
		t.Fatal(err)
	}
	after := rs.KitFloor
	before := after
	before.Tiers = nil
	for _, tr := range after.Tiers {
		if tr.PotionsAtLeast > 0 {
			before.Tiers = append(before.Tiers, tr)
		}
	}
	for _, class := range []string{"sorceress", "paladin"} {
		for clvl := 8; clvl <= 17; clvl++ {
			a0, x0, g0 := bestOpenField(t, p, tab, before, class, clvl, 0)
			a1, x1, g1 := bestOpenField(t, p, tab, after, class, clvl, 0)
			t.Logf("%-9s clvl %2d, 0 potions: before area %2d %6.1f XP/min %5.1f gold/min; after area %2d %6.1f XP/min %5.1f gold/min", class, clvl, a0, x0, g0, a1, x1, g1)
			if x1 < x0 || g1 < g0 {
				t.Errorf("%s clvl %d: the new tier made the best open field worse (%.1f -> %.1f XP/min)", class, clvl, x0, x1)
			}
			if clvl < 14 && a0 != a1 {
				t.Errorf("%s clvl %d: area changed %d -> %d below the tier's level", class, clvl, a0, a1)
			}
			if clvl >= 15 && (x1 < 5*x0 || g1 < 3*g0) {
				t.Errorf("%s clvl %d: after %.1f XP and %.1f gold per min, before %.1f and %.1f: want at least 5x XP and 3x gold", class, clvl, x1, g1, x0, g0)
			}
		}
	}
}
