package plandata

import (
	"reflect"
	"strings"
	"testing"
)

func TestFarmBandShipped(t *testing.T) {
	f, err := LoadFarmBand()
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range f.Classes() {
		bs, err := f.Bands("normal", class)
		if err != nil || len(bs) == 0 {
			t.Fatalf("%s: %v %d bands", class, err, len(bs))
		}
	}
}

// Table over clvl 12 to 30 for the default Sorceress and the Paladin: every level is held by some band, the caster
// leaves the five weak Act 1 fields at 13 for the Catacombs (the measured fix) and a gold errand only while gold is short.
func TestFarmBandPickTwoClasses(t *testing.T) {
	f, err := LoadFarmBand()
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range []string{"sorceress", "paladin"} {
		for l := 12; l <= 21; l++ {
			b, ok, err := f.Pick("normal", class, l, nil, false)
			if err != nil || !ok {
				t.Fatalf("%s clvl %d: ok=%v err=%v", class, l, ok, err)
			}
			if l < b.MinLevel || l > b.MaxLevel {
				t.Fatalf("%s clvl %d: band %s holds %d..%d", class, l, b.ID, b.MinLevel, b.MaxLevel)
			}
		}
	}
	for l := 13; l <= 17; l++ {
		b, _, _ := f.Pick("normal", "sorceress", l, nil, false)
		if b.ID != "catacombs" {
			t.Errorf("sorceress clvl %d: band %s, want catacombs", l, b.ID)
		}
	}
	if b, _, _ := f.Pick("normal", "paladin", 13, nil, false); b.ID != "catacombs" {
		t.Errorf("paladin clvl 13: %s", b.ID)
	}
	if b, _, _ := f.Pick("normal", "sorceress", 8, nil, true); !b.LowGold {
		t.Errorf("low gold at 8: %s, want the gold errand", b.ID)
	}
	if b, _, _ := f.Pick("normal", "sorceress", 8, nil, false); b.LowGold {
		t.Error("gold errand picked with gold in hand")
	}
}

func TestFarmBandErrorsNameTheInput(t *testing.T) {
	f, err := LoadFarmBand()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.Pick("normal", "witch", 20, nil, false); err == nil || !strings.Contains(err.Error(), "witch") {
		t.Errorf("unknown class: %v", err)
	}
	if _, _, err := f.Pick("hell", "sorceress", 20, nil, false); err == nil || !strings.Contains(err.Error(), "hell") {
		t.Errorf("unknown difficulty: %v", err)
	}
}

func TestFarmBandValidator(t *testing.T) {
	good := `{"schema":"farmband/1","families":{"a":["x"]},"difficulties":{"normal":{"a":{"bands":[{"id":"b","areas":[2],"minLevel":1,"maxLevel":4,"tag":"V","why":"w"}]}}}}`
	if _, err := ParseFarmBand([]byte(good), nil); err != nil {
		t.Fatal(err)
	}
	for name, mut := range map[string]string{
		"schema":      strings.Replace(good, "farmband/1", "farmband/2", 1),
		"levels":      strings.Replace(good, `"maxLevel":4`, `"maxLevel":0`, 1),
		"tag":         strings.Replace(good, `"tag":"V"`, `"tag":"R"`, 1),
		"family":      strings.Replace(good, `"normal":{"a"`, `"normal":{"zz"`, 1),
		"area":        strings.Replace(good, `[2]`, `[9999]`, 1),
		"unknown key": strings.Replace(good, `"why":"w"`, `"why":"w","x":1`, 1),
	} {
		if _, err := ParseFarmBand([]byte(mut), func(id int) bool { return id < 1000 }); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// The Barbarian has its own family: the picker must never hand it the martial rows (0.1.9 spec D1 option B). The held band per
// clvl is the behaviour (later row wins), so it is pinned for the Barbarian, and Paladin and Sorceress are pinned unchanged.
func TestFarmBandBarbarianOwnFamily(t *testing.T) {
	f, err := LoadFarmBand()
	if err != nil {
		t.Fatal(err)
	}
	if fam, err := f.Family("barbarian"); err != nil || fam != "barbarian" {
		t.Fatalf("barbarian family = %q, %v; want its own family, not martial", fam, err)
	}
	if fam, _ := f.Family("paladin"); fam != "paladin" {
		t.Fatalf("paladin family = %q, want its own family (past30c)", fam)
	}
	want := map[int]string{1: "blood_moor", 3: "blood_moor", 4: "cold_plains", 5: "cold_plains", 6: "caves", 7: "stony_field", 8: "stony_field",
		9: "dark_wood", 10: "tamoe", 12: "tamoe", 13: "jail", 14: "catacombs", 15: "catacombs"}
	for l, id := range want {
		b, ok, err := f.Pick("normal", "barbarian", l, nil, false)
		if err != nil || !ok || b.ID != id {
			t.Errorf("barbarian clvl %d: band %q ok=%v err=%v, want %s", l, b.ID, ok, err, id)
		}
	}
	// the other classes keep their rows: Paladin holds stony_field at clvl 5 (the shipped row), Sorceress the caster rows.
	if b, _, _ := f.Pick("normal", "paladin", 5, nil, false); b.ID != "stony_field" {
		t.Errorf("paladin clvl 5: %s, want stony_field unchanged", b.ID)
	}
	if b, _, _ := f.Pick("normal", "paladin", 7, nil, false); b.ID != "black_marsh" {
		t.Errorf("paladin clvl 7: %s, want black_marsh unchanged", b.ID)
	}
	if b, _, _ := f.Pick("normal", "sorceress", 8, nil, false); b.ID != "stony_field" {
		t.Errorf("sorceress clvl 8: %s, want stony_field unchanged", b.ID)
	}
	// no fallback: the barbarian bands are not the martial bands.
	// 16 shipped barbarian rows + the four late fallback rows (barb_tamoe_late, barb_pit1_late, barb_pit2_late, barb_tamoe_hold_late)
	bb, _ := f.Bands("normal", "barbarian")
	mb, _ := f.Bands("normal", "paladin")
	if len(bb) == 0 || len(bb) != 20 || (len(mb) > 0 && bb[3].ID == mb[3].ID && bb[3].MinLevel == mb[3].MinLevel) {
		t.Errorf("barbarian rows: %d, same as martial at index 3", len(bb))
	}
}

// Owner decisions 2026-12-13: every class family carries the SME late band (Tamoe 14, Pit 1 16, Pit 2 18); casters, Paladin
// and the martial family share the caster rows, the Barbarian keeps its own life gates with non-overlapping windows (an
// overlapping window lets the earlier-listed Tamoe row beat Pit 1). The old tamoe_pit2_late row is retired.
func TestFarmBandLateRowsPerFamily(t *testing.T) {
	f, err := LoadFarmBand()
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		id      string
		areas   []int
		lo, hi  int
		minLife int
	}
	caster := []row{{"caster_tamoe_late", []int{7}, 14, 15, 126}, {"caster_pit2_late", []int{16}, 18, 21, 140},
		{"caster_pit2_early_late", []int{16}, 16, 17, 170}, {"caster_pit1_late", []int{12}, 16, 17, 140}, {"caster_tamoe_hold_late", []int{7}, 16, 17, 126}}
	barb := []row{{"barb_tamoe_late", []int{7}, 14, 15, 168}, {"barb_pit1_late", []int{12}, 16, 17, 192}, {"barb_pit2_late", []int{16}, 18, 21, 216},
		{"barb_tamoe_hold_late", []int{7}, 16, 17, 168}}
	want := map[string][]row{"sorceress": caster, "necromancer": caster, "paladin": caster, "amazon": caster, "assassin": caster, "druid": caster, "barbarian": barb}
	for class, rows := range want {
		bs, err := f.Bands("normal", class)
		if err != nil {
			t.Fatal(err)
		}
		var got []row
		for _, b := range bs {
			if b.Fallback {
				life := 0
				if b.Gates != nil {
					life = b.Gates.MinLife
				}
				got = append(got, row{b.ID, b.Areas, b.MinLevel, b.MaxLevel, life})
			}
		}
		if !reflect.DeepEqual(got, rows) {
			t.Errorf("%s fallback rows:\n got %+v\nwant %+v", class, got, rows)
		}
	}
}
