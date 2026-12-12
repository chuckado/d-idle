package main

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/quest"
)

// V run decomp77 B8: the Brain chest (406) lives only in Flayer Dungeon 3 (91). A hero in Swampy Pit 3 (90) must get a named
// error at once and no walk, not three looks and a whole-level search. The same for the other relic chests; two builds
// (the table is data, the check does not depend on the class).
func TestFindNearFailsNamedInTheWrongLevel(t *testing.T) {
	for _, hero := range []string{"Paladin", "Sorceress"} {
		for class, wrong := range map[int]int{quest.ObjRelicChestA: 92, quest.ObjRelicChestB: 90, quest.ObjRelicChestC: 84} {
			snap := &d2.Snapshot{Player: &d2.Player{Area: wrong, X: 10, Y: 10}}
			var walks []input.Point
			o := objectAdapter{e: &env.Env{Read: cainReader{snap: &snap}, Clock: cainClock{}},
				goTo: func(_ context.Context, p input.Point) error { walks = append(walks, p); return nil }}
			_, err := o.findNear(context.Background(), class, nil)
			if !errors.Is(err, errObjectWrongLevel) || len(walks) != 0 {
				t.Errorf("%s class %d level %d: err %v walks %v", hero, class, wrong, err, walks)
			}
		}
	}
}

// In the right level the search runs as before (a class not in the snapshot still ends "not found", not "wrong level").
func TestFindNearSearchesTheRightLevel(t *testing.T) {
	snap := &d2.Snapshot{Player: &d2.Player{Area: 91, X: 10, Y: 10},
		Objects: []d2.Unit{{Type: d2.TypeObject, Class: quest.ObjRelicChestB, X: 12, Y: 12}}}
	o := objectAdapter{e: &env.Env{Read: cainReader{snap: &snap}, Clock: cainClock{}}}
	u, err := o.findNear(context.Background(), quest.ObjRelicChestB, nil)
	if err != nil || u == nil {
		t.Fatalf("%v", err)
	}
}
