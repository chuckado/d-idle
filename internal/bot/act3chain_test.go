package bot

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/task"
)

type chainCatalog struct{ fakeCatalog }

func (chainCatalog) Item(class int) (ItemMeta, bool) {
	switch class {
	case 910:
		return ItemMeta{Name: "Horadric Cube", Code: "box"}, true
	case 911:
		return ItemMeta{Name: "The Gidbinn", Code: "g33"}, true
	case 912:
		return ItemMeta{Name: "Decoy Dagger", Code: "d33"}, true
	}
	return fakeCatalog{}.Item(class)
}

// V read decomp77 B6: the game keeps the Cube in the pack, the stash or its own slot; all three count as held.
func TestScanQuestItemsReadsTheCubeFromStashAndCubeSlot(t *testing.T) {
	r := &Runner{d: Deps{Catalog: chainCatalog{}}}
	for _, hero := range []string{"Paladin", "Sorceress"} {
		for _, where := range []d2.Container{d2.ContInventory, d2.ContStash, d2.ContCube} {
			snap := &d2.Snapshot{Inventory: &d2.Inventory{Items: []d2.Unit{{Class: 910, Item: &d2.Item{Where: where}}}}}
			out := map[string]int{}
			r.scanQuestItems(snap, out)
			if out[task.ItemCube] != 1 {
				t.Errorf("%s: Cube in container %v reads %v", hero, where, out)
			}
		}
	}
}

// V read decomp77 Q9: g33 is the Gidbinn Ormus takes; d33 is the decoy dagger and must not read as the Gidbinn.
func TestScanQuestItemsReadsTheGidbinnAsG33(t *testing.T) {
	r := &Runner{d: Deps{Catalog: chainCatalog{}}}
	for _, hero := range []string{"Paladin", "Sorceress"} {
		snap := &d2.Snapshot{Inventory: &d2.Inventory{Items: []d2.Unit{
			{Class: 911, Item: &d2.Item{Where: d2.ContInventory}}, {Class: 912, Item: &d2.Item{Where: d2.ContInventory}}}}}
		out := map[string]int{}
		r.scanQuestItems(snap, out)
		if out[task.ItemGidbinnRaw] != 1 {
			t.Errorf("%s: g33 and d33 read as %v, want exactly the g33", hero, out)
		}
	}
}

// radiusLoot records the pick-up radius it was asked for.
type radiusLoot struct {
	fakeLoot
	radius []int
}

func (l *radiusLoot) PickUp(ctx context.Context, o PickOpts) (PickReport, error) {
	l.radius = append(l.radius, o.Radius)
	return PickReport{}, nil
}

// V read decomp77 B3: the Flail lies where the first Council member died, and the three leaders fight about 25 subtiles
// apart; the pick-up after the last kill must reach further than the default radius 30 or the Flail (never dropped
// again in that game) is stranded. Other quest items keep the default.
func TestPickUpFlailUsesAWiderRadius(t *testing.T) {
	for _, hero := range []string{"Paladin", "Sorceress"} {
		g := newRig(t)
		l := &radiusLoot{fakeLoot: fakeLoot{w: g.w}}
		g.r.d.Loot = l
		g.r.d.Catalog = chainCatalog{}
		acts := taskActs{r: g.r}
		_ = acts.PickUp(context.Background(), task.ItemFlail)
		_ = acts.PickUp(context.Background(), task.ItemHeart)
		if len(l.radius) != 2 || l.radius[0] <= 30 || l.radius[1] != 30 {
			t.Errorf("%s: radii %v, want flail > 30 and the heart 30", hero, l.radius)
		}
	}
}

// The board's Gidbinn hand-in must name the same NPC as the handler's turn-in step and the talk table (V read decomp77 Q7:
// the game takes the item from Ormus, not Hratli).
func TestGidbinnBoardHandInIsTheHandlersNPC(t *testing.T) {
	b, err := questboard.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range b.Quests() {
		if q.ID != task.QBlade {
			continue
		}
		for _, c := range q.Chunks {
			if c.Giver == nil || c.Giver.NPC != task.NPCOrmus {
				t.Fatalf("chunk %s hand-in giver %+v, want %s", c.ID, c.Giver, task.NPCOrmus)
			}
			_, ok := handInNode(q, c)
			if !ok {
				t.Fatalf("chunk %s: handInStep %q names no turn-in step of the handler", c.ID, c.HandInStep)
			}
		}
		return
	}
	t.Fatal("blade_old_religion not on the board")
}
