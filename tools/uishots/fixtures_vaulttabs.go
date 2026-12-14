package main

import (
	"log"

	vaultdata "d2lod-bot/data/vault"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
)

// The vault page with tabs (card tabui, loot.vaultTabs on): the same real VaultAPI over a store whose tabs are the starter tabs
// of data/vault/tabs.json (Main, t1, t2, t3), with the first `placed` records of the frozen drop set laid on Main and then t1 in
// reading order and the rest on the shelf (the Old vault). States:
//
//	tabs        40 records, 32 placed: Main holds most of them, t1 a few, the shelf the rest
//	tabs-shelf  40 records, none placed: the migration (everything on the shelf)
//	tabs-full   all 40 placed and Main nearly full (the tab bar's "full" mark)
//
// The footprints are a fixture table (S: the game's item table is read in the bot, never here); nothing here is evidence about the
// real sizes.

// tabFootprints are the cell sizes of the bases vaultItem makes.
var tabFootprints = map[string][2]int{"cap": {2, 2}, "wsp": {1, 3}, "lrg": {2, 3}, "lgl": {2, 2}, "rin": {1, 1}, "amu": {1, 1},
	"bow": {2, 3}, "hax": {1, 3}, "vbt": {2, 2}, "jew": {1, 1}, "r10": {1, 1}, "r23": {1, 1}}

func tabFootprint(code string) (int, int, bool) {
	f, ok := tabFootprints[code]
	return f[0], f[1], ok
}

// tabsConfig is data/vault/tabs.json (the embedded copy the bot uses).
func tabsConfig() *vaultplace.Config {
	c, err := vaultplace.Parse(vaultdata.Tabs)
	if err != nil {
		log.Fatalf("uishots: vault tabs table: %v", err)
	}
	return c
}

// tabsOptions turns loot.vaultTabs on for a fixture store.
func tabsOptions(o vault.Options) vault.Options {
	var starters []vault.Tab
	for _, t := range tabsConfig().StartTabs() {
		starters = append(starters, vault.Tab{ID: t.ID, Kind: t.Kind, Name: t.Name, Cols: t.Cols, Rows: t.Rows})
	}
	o.Tabs = func() bool { return true }
	o.Footprint = tabFootprint
	o.StarterTabs = starters
	return o
}

// placeFixture lays the first n records on Main, then t1, each at the first free rectangle in reading order; a record that
// fits neither stays on the shelf.
func placeFixture(s *vault.Store, ids []string, n int) {
	cfg := tabsConfig()
	type grid struct {
		id         string
		cols, rows int
		used       map[[2]int]bool
	}
	var gs []*grid
	for _, t := range cfg.StartTabs()[:2] {
		gs = append(gs, &grid{id: t.ID, cols: t.Cols, rows: t.Rows, used: map[[2]int]bool{}})
	}
	for i, id := range ids {
		if i >= n {
			return
		}
		r, ok := s.Get(id)
		if !ok {
			continue
		}
		w, h, ok := tabFootprint(r.Code)
		if !ok {
			continue
		}
	next:
		for _, g := range gs {
			for y := 0; y+h <= g.rows; y++ {
				for x := 0; x+w <= g.cols; x++ {
					free := true
					for dy := 0; dy < h && free; dy++ {
						for dx := 0; dx < w; dx++ {
							if g.used[[2]int{x + dx, y + dy}] {
								free = false
								break
							}
						}
					}
					if !free {
						continue
					}
					if err := s.Place(id, vault.At{Tab: g.id, X: x, Y: y, W: w, H: h}, s.Version()); err != nil {
						log.Fatalf("uishots: vault tabs place %s: %v", id, err)
					}
					for dy := 0; dy < h; dy++ {
						for dx := 0; dx < w; dx++ {
							g.used[[2]int{x + dx, y + dy}] = true
						}
					}
					break next
				}
			}
		}
	}
}
