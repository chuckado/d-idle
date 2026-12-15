package plandata_test

import (
	"testing"

	"d2lod-bot/internal/leveler"
)

// Owner decision 2026-12-14 (card necrodefault): the summoner table stays the Necromancer default and the Maxroll
// caster table stays opt-in. Evidence, direction only (both CHEATED setup runs): docs/probes/necromancer-compare-2026-12-05.md
// (Andariel arena clvl 18: summoner 7 of 7 valid kills, caster 0 of 6) and docs/probes/necrosolid-2026-12-06.md (summoner 21 of 24
// pooled after two defect fixes; no re-run of the caster table, U).
//
// The owner decisions of 2026-12-14 on the default tables: a class's default is the table a fresh hero runs, an opt-in
// is reachable by name only (levelerBuild). Two builds with different shapes: the Necromancer (default and opt-in in
// the same class, no fresh-table entry) and the Sorceress (an opt-in cold table next to the Fire Ball default).
func TestDefaultTablesAndOptIns(t *testing.T) {
	for _, c := range []struct {
		class, def string
		optIn      []string
	}{
		{"necromancer", "necromancer_summoner_normal30", []string{"necromancer_leveling_normal30"}},
		{"sorceress", leveler.SorceressFireBall, []string{leveler.SorceressNormal30}},
	} {
		if got := leveler.SelectBuild(c.class, 1, nil); got != c.def {
			t.Errorf("%s: a fresh hero runs %q, want %q", c.class, got, c.def)
		}
		for _, o := range c.optIn {
			if _, err := leveler.LoadBuild(o, ""); err != nil {
				t.Errorf("%s: opt-in table %q does not load: %v", c.class, o, err)
			}
			for _, lvl := range []int{1, 12, 30} {
				if got := leveler.SelectBuild(c.class, lvl, nil); got == o {
					t.Errorf("%s: opt-in table %q is chosen without a name at clvl %d", c.class, o, lvl)
				}
			}
		}
	}
	if got := leveler.DefaultBuildName("necromancer"); got != "necromancer_summoner_normal30" {
		t.Errorf("necromancer config default = %q", got)
	}
}
