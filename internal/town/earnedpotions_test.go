package town_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/resource"
	"d2lod-bot/internal/town"
)

// potionVisit runs one potion visit for a hero of class/clvl with an empty belt and one scroll, and returns the report.
// Akara sells only the Minor potions (the vendor read of the Andariel probes, docs/probes/recert-stall-diagnosis-2026-12-11.md).
func potionVisit(t *testing.T, class d2.Class, build string, clvl, gold int) town.ChoreReport {
	t.Helper()
	r := audit(t, gold, clvl, false)
	r.W.Player.Class = class
	r.T.SetBuild(build)
	r.W.Stock(r.Akara, "hp1", "mp1", "tsc", "isc", "tbk", "ibk")
	r.W.Add("tsc", d2.ContInventory, 9, 3)
	rep, err := r.T.Chores(context.Background(), town.ChorePlan{Potions: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%v clvl %d gold %d -> %d bought %v", class, clvl, gold, rep.GoldAfter, rep.Bought)
	return rep
}

// A build that opens its mana skills at clvl 23 buys no mana potion before it (data: belt_mana_from_clvl of the build
// table); the same Paladin class with no build, and the Sorceress, keep today's rules.
func TestPaladinBuysNoManaBeforeItsManaSkills(t *testing.T) {
	const build = "paladin_v2_sac"
	if n := boughtLike(potionVisit(t, d2.Paladin, build, 16, 1000), "Mana"); n != 0 {
		t.Errorf("paladin clvl 16 bought %d mana potions", n)
	}
	tu := resource.DefaultTuning()
	if !resource.ManaBuyFor(1, build, 24, tu).Allow || resource.ManaBuyFor(1, build, 22, tu).Allow {
		t.Errorf("mana rule must open at the build's belt_mana_from_clvl (23)")
	}
	if n := boughtLike(potionVisit(t, d2.Sorceress, "", 16, 1000), "Mana"); n == 0 {
		t.Errorf("sorceress bought no mana")
	}
}

// The gold flow of one visit (the offline stand-in for the Andariel spiral, gold 22 to 26 at the end): the share cap
// keeps gold for the scroll and the repair, and never takes the kit floor.
func TestPotionSpendCapKeepsGold(t *testing.T) {
	spend := func(class d2.Class, build string, gold, pct int) int {
		r := audit(t, gold, 16, false)
		r.W.Add("vbl", d2.ContEquipment, 0, 0).Item.Body = d2.BodyBelt // 16 slots: the fill wants a dozen potions
		r.W.Player.Class = class
		r.T.SetBuild(build)
		r.Env.Tune.Town.PotionSpendPct = pct
		r.W.Stock(r.Akara, "hp1", "mp1", "tsc", "isc", "tbk", "ibk")
		r.W.Add("tsc", d2.ContInventory, 9, 3)
		rep, err := r.T.Chores(context.Background(), town.ChorePlan{Potions: true})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%v gold %d cap %d%% -> spent %d bought %v", class, gold, pct, gold-rep.GoldAfter, rep.Bought)
		return gold - rep.GoldAfter
	}
	for _, c := range []struct {
		class d2.Class
		b     string
	}{{d2.Sorceress, ""}, {d2.Paladin, "paladin_v2_sac"}} {
		for _, gold := range []int{100, 200, 400} {
			off, on := spend(c.class, c.b, gold, 0), spend(c.class, c.b, gold, 70)
			if on > off {
				t.Errorf("%v gold %d: cap on spent %d, off %d", c.class, gold, on, off)
			}
			// the kit floor (3 healing, 2 mana: 150 gold) may exceed the share; nothing above it may
			if on > max(gold*70/100, 150) {
				t.Errorf("%v gold %d: cap spent %d", c.class, gold, on)
			}
		}
	}
}
