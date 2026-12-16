package resource

import "testing"

// portalsupply2: the Cathedral and the Catacombs 1 to 3 end at a far-side door, so they are no walk home; Stony Field is.
func TestChainHomeAreaFarSideDoor(t *testing.T) {
	for _, area := range []int{33, 34, 35, 36} {
		if ChainHomeArea(area) {
			t.Errorf("area %d: chain home, want false", area)
		}
	}
	for _, area := range []int{4, 32} {
		if !ChainHomeArea(area) {
			t.Errorf("area %d: not chain home, want true", area)
		}
	}
}
