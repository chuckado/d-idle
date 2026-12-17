package env

import "testing"

func TestPackStock(t *testing.T) {
	lt := DefaultLootTuning()
	cases := []struct {
		class  string
		level  int
		hp, mp int
	}{
		{"sor", 1, 4, 3}, {"sor", 10, 4, 5}, {"sor", 20, 5, 6},
		{"pal", 1, 4, 2}, {"pal", 10, 5, 3}, {"pal", 20, 6, 4},
		{"", 20, 4, 2},    // no class: the default row
		{"ama", 20, 4, 2}, // a class without rows: the default row, not the Sorceress
		{"pal", 0, 4, 2},  // under the first row: the default row
	}
	for _, c := range cases {
		if h, m := lt.PackStock(c.class, c.level); h != c.hp || m != c.mp {
			t.Errorf("%s L%d: got %d/%d want %d/%d", c.class, c.level, h, m, c.hp, c.mp)
		}
	}
	lt.PotionBuffer, lt.PotionBufferMana = 0, 0
	if h, m := lt.PackStock("pal", 20); h != 0 || m != 0 {
		t.Errorf("knobs at 0 must switch the stock off, got %d/%d", h, m)
	}
}

func TestPackStockRowsFitPack(t *testing.T) {
	// 40 pack cells, FreeCellsKeep free, one cell per potion (U: the pack also holds scrolls, charms and finds).
	keep := DefaultLootTuning().FreeCellsKeep
	for _, r := range PackStockRows {
		if r.Healing+r.Mana > 40-keep-20 {
			t.Errorf("row %+v leaves under 20 cells for everything else", r)
		}
	}
}
