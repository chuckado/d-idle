package bot

import (
	"encoding/json"
	"reflect"
	"testing"

	"d2lod-bot/internal/plandata"
)

// gatedOverride is the shipped schedule plus one gated Act 1 band for both families at clvl 90-99 (above every shipped
// row). It compiles on code without the runtime wiring: the hero reading is passed through PickOptions.Hero by
// reflection, so on old code the reading is simply not delivered.
func gatedOverride(t *testing.T) []byte {
	t.Helper()
	raw, err := plandata.FS.ReadFile("farmband.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, fam := range doc["difficulties"].(map[string]any)["normal"].(map[string]any) {
		m := fam.(map[string]any)
		m["bands"] = append(m["bands"].([]any), map[string]any{"id": "gated_rt", "areas": []int{2}, "minLevel": 90, "maxLevel": 99,
			"gates": map[string]int{"minFire": 50, "minLife": 300}, "tag": "U", "why": "runtime gate test"})
	}
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func withHero(o PickOptions, fire, life int) PickOptions {
	f := reflect.ValueOf(&o).Elem().FieldByName("Hero")
	if f.IsValid() {
		f.Set(reflect.ValueOf(&plandata.HeroStats{Fire: fire, MaxLife: life}))
	}
	return o
}

func TestFarmGatesRuntimeTakenOnlyWhenMet(t *testing.T) {
	plandata.FarmBandOverride = gatedOverride(t)
	defer func() { plandata.FarmBandOverride = nil }()
	p, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.ApplyFarmBand(); err != nil {
		t.Fatal(err)
	}
	// Sorceress has no v3 plan (the schedule applies); Paladin keeps its own plan, so the gated band is a Sorceress case
	// and the Paladin must be unchanged either way.
	base := PickOptions{Class: "sorceress", FullKit: true, Merc: true}
	if st, ok := p.Pick("normal", 95, withHero(base, 49, 400)); ok && st.Area == 2 {
		t.Errorf("sorceress below the gate took the gated band")
	}
	if st, ok := p.Pick("normal", 95, withHero(base, 50, 300)); !ok || st.Area != 2 {
		t.Errorf("sorceress meeting the gate: got %+v ok=%v, want the gated band (area 2)", st, ok)
	}
	pal := PickOptions{Class: "paladin", FullKit: true, Merc: true}
	if st, ok := p.Pick("normal", 95, withHero(pal, 50, 300)); ok && st.Area == 2 {
		t.Errorf("paladin has its own plan and must not take the schedule band")
	}
}
