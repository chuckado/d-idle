package plandata

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
)

// The hire window price of a hireling seller by act, difficulty and character level (docs/research/merc-hire-price-correction-2026-12-11.md).

//go:embed hireprice.json
var hirePriceJSON []byte

type hireBand struct {
	Band int   `json:"band"`
	Gold []int `json:"gold"`
}

var (
	hirePriceOnce sync.Once
	hirePriceData map[string]map[string]hireBand
)

func hirePriceTable() map[string]map[string]hireBand {
	hirePriceOnce.Do(func() {
		var f struct {
			Acts map[string]map[string]hireBand `json:"acts"`
		}
		if err := json.Unmarshal(hirePriceJSON, &f); err != nil {
			panic("plandata: bad embedded hireprice.json: " + err.Error())
		}
		hirePriceData = f.Acts
	})
	return hirePriceData
}

// HirePriceRange is the cheapest and dearest price any row of the seller of act (1, 2, 3 or 5) can show a hero of
// level clvl in difficulty ("normal", "nightmare", "hell"; "" is normal). The cheapest is the cheapest row at the
// lowest offered level, the dearest the dearest row at the highest (clvl-1). An unknown act or difficulty is an error.
func HirePriceRange(act int, diff string, clvl int) (lo, hi int, err error) {
	if diff == "" {
		diff = "normal"
	}
	b, ok := hirePriceTable()[strconv.Itoa(act)][diff]
	if !ok || len(b.Gold) == 0 {
		return 0, 0, fmt.Errorf("plandata: no hire price row for act %d difficulty %q", act, diff)
	}
	price := func(gold, offered int) int {
		d := max(0, offered-b.Band)
		return max(gold, gold*(15*d+100)/100)
	}
	lo = -1
	for _, g := range b.Gold {
		lo = func(a, b int) int {
			if a < 0 {
				return b
			}
			return min(a, b)
		}(lo, price(g, max(2, clvl-5)))
		hi = max(hi, price(g, max(2, clvl-1)))
	}
	return lo, hi, nil
}
