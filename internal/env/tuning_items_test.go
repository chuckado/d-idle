package env

import (
	"strings"
	"testing"

	"d2lod-bot/internal/advisor"
	"d2lod-bot/internal/plandata"
)

// Owner go 2026-12-16: items.ladderRunewords defaults to 1, and the struct default agrees with the knob table.
func TestLadderRunewordsDefaultsOn(t *testing.T) {
	if DefaultItemsTuning().LadderRunewords != 1 {
		t.Errorf("struct default %d, want 1", DefaultItemsTuning().LadderRunewords)
	}
	for _, k := range itemsKnobs() {
		if k.Key == "items.ladderRunewords" {
			if k.Default != 1 {
				t.Errorf("knob default %v, want 1", k.Default)
			}
			return
		}
	}
	t.Error("knob items.ladderRunewords missing")
}

// With the knob at its default the advisor shows the ladder rows for both builds; forced off it shows none; an unknown
// class is an error, not a Sorceress fallback.
func TestLadderRunewordsAdvisedOnTwoBuilds(t *testing.T) {
	st := advisor.Stock{Runes: map[string]int{"r07": 1, "r10": 1, "r09": 1, "r11": 1}} // Spirit: Tal Thul Ort Amn
	for _, class := range []string{"sorceress", "paladin"} {
		on, err := advisor.Lines(st, advisor.Options{Class: class, Ladder: DefaultItemsTuning().LadderRunewords != 0})
		if err != nil || !strings.Contains(strings.Join(on, "\n"), "Spirit") {
			t.Errorf("%s knob on: %v %v", class, on, err)
		}
		off, _ := advisor.Lines(st, advisor.Options{Class: class})
		if strings.Contains(strings.Join(off, "\n"), "Spirit") {
			t.Errorf("%s knob off: %v", class, off)
		}
		words, err := plandata.LadderRunewords(class)
		if err != nil || len(words) == 0 {
			t.Errorf("%s plandata: %v %v", class, words, err)
		}
	}
	if _, err := plandata.LadderRunewords("barbarian"); err == nil {
		t.Error("unknown class must error")
	}
}
