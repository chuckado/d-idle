package plandata

import "testing"

// The ranges of the correction doc's table (V run there: hrr_model over the hireling.txt rows).
func TestHirePriceRangeDocTable(t *testing.T) {
	cases := []struct {
		act    int
		diff   string
		clvl   int
		lo, hi int
	}{
		{1, "normal", 10, 130, 285}, {1, "normal", 20, 280, 510},
		{2, "normal", 10, 350, 350}, {2, "normal", 12, 350, 455}, {2, "normal", 15, 402, 612}, {2, "normal", 20, 665, 875},
		{3, "normal", 10, 1000, 1500}, {3, "normal", 20, 1000, 2400}, {3, "normal", 30, 2500, 4650},
		{5, "normal", 20, 9000, 9000}, {5, "normal", 30, 9000, 10350},
		{2, "nightmare", 30, 7900, 7900}, {1, "nightmare", 30, 6000, 7500},
	}
	for _, c := range cases {
		lo, hi, err := HirePriceRange(c.act, c.diff, c.clvl)
		if err != nil || lo != c.lo || hi != c.hi {
			t.Errorf("act %d %s clvl %d: got %d-%d err %v, want %d-%d", c.act, c.diff, c.clvl, lo, hi, err, c.lo, c.hi)
		}
	}
	if _, _, err := HirePriceRange(4, "normal", 10); err == nil {
		t.Error("act 4 has no seller row: want an error")
	}
}
