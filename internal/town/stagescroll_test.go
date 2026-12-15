package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/town"
)

// Card stageportalfix: the boss stage kit (Antidotes > 0) holds a spare portal scroll (TPScrollTarget) and buys it before
// the potions beyond the kit column, so a purse that covers one scroll and bulk potions keeps the way home. Without the
// stage kit the poor-character rule (one scroll is enough) and the old order hold. Two builds.
func TestStageKitBuysSpareScrollBeforeBulkPotions(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, anti := range []int{0, 4} {
			r := audit(t, 650, 8, false)
			r.W.Player.Class = class
			r.W.Add("tsc", d2.ContInventory, 9, 3) // the one scroll the staging portal would use
			rep, err := r.T.Chores(context.Background(), town.ChorePlan{Potions: true, Scrolls: true, Antidotes: anti})
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%v antidotes %d: bought %v gold %d", class, anti, rep.Bought, rep.GoldAfter)
			got := rep.Bought["Scroll of Town Portal"]
			if anti > 0 && got != 1 {
				t.Errorf("%v stage kit: %d spare scrolls bought, want 1 (%v)", class, got, rep.Bought)
			}
			if anti == 0 && got != 0 {
				t.Errorf("%v plain plan changed: %d scrolls bought (%v)", class, got, rep.Bought)
			}
		}
	}
}
