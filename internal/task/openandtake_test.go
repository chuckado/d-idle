package task

import (
	"context"
	"testing"
)

// openFake records the calls of an openAndTake step; the part lies on the floor (the chest is already open) until taken.
type openFake struct {
	Actions
	log     []string
	onFloor bool
	chest   bool // the chest is closed and drops the part when clicked
}

func (f *openFake) Interact(_ context.Context, o string) error {
	f.log = append(f.log, "interact:"+o)
	if f.chest {
		f.chest, f.onFloor = false, true
	}
	return nil
}

func (f *openFake) PickUp(_ context.Context, item string) error {
	f.log = append(f.log, "pickup:"+item)
	if !f.onFloor {
		return Errorf(KindNotFound, "no %s", item)
	}
	f.onFloor = false
	return nil
}

// V run decomp77 (decomp77-chest.txt): a second click on an opened chest drops nothing, so a part left on the floor by an
// earlier try is taken first and the chest is clicked only when nothing lies there. Two builds: the step is class free.
func TestOpenAndTakeTakesTheFloorPartBeforeClicking(t *testing.T) {
	for _, hero := range []string{"Paladin", "Sorceress"} {
		f := &openFake{onFloor: true}
		s := openAndTake("q/object", "Khalim's Heart chest", "Khalim's Heart", func(World) bool { return false }, func(World) bool { return true })
		if err := s.Do(context.Background(), f); err != nil {
			t.Fatalf("%s: %v", hero, err)
		}
		for _, l := range f.log {
			if l == "interact:Khalim's Heart chest" {
				t.Fatalf("%s: clicked the opened chest again: %v", hero, f.log)
			}
		}
		if f.onFloor {
			t.Fatalf("%s: part left on the floor", hero)
		}
	}
}

// A closed chest is still clicked, and the part it drops is taken.
func TestOpenAndTakeClicksAClosedChest(t *testing.T) {
	for _, hero := range []string{"Paladin", "Sorceress"} {
		f := &openFake{chest: true}
		s := openAndTake("q/object", "Khalim's Eye chest", "Khalim's Eye", func(World) bool { return false }, func(World) bool { return true })
		if err := s.Do(context.Background(), f); err != nil {
			t.Fatalf("%s: %v (%v)", hero, err, f.log)
		}
		if f.onFloor || f.chest {
			t.Fatalf("%s: %v", hero, f.log)
		}
	}
}
