package plandata

import "testing"

func gatedFile(t *testing.T) *FarmBand {
	t.Helper()
	f := &FarmBand{Families: map[string][]string{"caster": {"sorceress"}, "melee": {"paladin"}},
		Difficulties: map[string]map[string]familyBands{"normal": {
			"caster": {Bands: gatedBands()}, "melee": {Bands: gatedBands()}}}}
	return f
}

func gatedBands() []Band {
	return []Band{
		{ID: "base", Areas: []int{1}, MinLevel: 31, MaxLevel: 45, Tag: "U", Why: "x"},
		{ID: "gated", Areas: []int{2}, MinLevel: 31, MaxLevel: 45, Tag: "U", Why: "x", Gates: &Gates{MinFire: 50, MinLife: 300}},
	}
}

func TestFarmBandGatesTwoClasses(t *testing.T) {
	f := gatedFile(t)
	for _, class := range []string{"sorceress", "paladin"} {
		pick := func(h *HeroStats) string {
			b, ok, err := f.PickWith("normal", class, 35, nil, false, h)
			if err != nil || !ok {
				t.Fatalf("%s: ok=%v err=%v", class, ok, err)
			}
			return b.ID
		}
		if got := pick(&HeroStats{Fire: 49, MaxLife: 400}); got != "base" {
			t.Errorf("%s fire 49 < 50: picked %s, want base", class, got)
		}
		if got := pick(&HeroStats{Fire: 50, MaxLife: 299}); got != "base" {
			t.Errorf("%s life 299 < 300: picked %s, want base", class, got)
		}
		if got := pick(&HeroStats{Fire: 50, MaxLife: 300}); got != "gated" {
			t.Errorf("%s gates met: picked %s, want gated", class, got)
		}
		if got := pick(nil); got != "base" {
			t.Errorf("%s unknown stats: picked %s, want base (fail closed)", class, got)
		}
		if b, _, _ := f.Pick("normal", class, 35, nil, false); b.ID != "base" {
			t.Errorf("%s Pick without stats picked %s, want base", class, b.ID)
		}
	}
}

func TestFarmBandNoGatesUnchanged(t *testing.T) {
	f := gatedFile(t)
	f.Difficulties["normal"]["caster"] = familyBands{Bands: gatedBands()[:1]}
	for _, h := range []*HeroStats{nil, {}} {
		if b, ok, _ := f.PickWith("normal", "sorceress", 35, nil, false, h); !ok || b.ID != "base" {
			t.Errorf("ungated band with stats %v: %v %v", h, b.ID, ok)
		}
	}
}

func TestFarmBandGatesValidate(t *testing.T) {
	b := Band{ID: "g", Areas: []int{1}, MinLevel: 1, MaxLevel: 9, Tag: "U", Why: "x", Gates: &Gates{}}
	if err := b.validate(nil); err == nil {
		t.Error("empty gates accepted")
	}
	b.Gates = &Gates{MinCold: -1}
	if err := b.validate(nil); err == nil {
		t.Error("negative gate accepted")
	}
}

// Compiles on code without gates: the old loader rejects the unknown field, the new one parses it and Pick (no hero
// stats) skips the gated band.
func TestFarmBandGatesFromJSONLowResistNotTaken(t *testing.T) {
	const js = `{"schema":"farmband/1","families":{"caster":["sorceress"]},"difficulties":{"normal":{"caster":{"bands":[
	{"id":"base","areas":[1],"minLevel":31,"maxLevel":45,"tag":"U","why":"x"},
	{"id":"gated","areas":[2],"minLevel":31,"maxLevel":45,"tag":"U","why":"x","gates":{"minFire":75}}]}}}}`
	f, err := ParseFarmBand([]byte(js), nil)
	if err != nil {
		t.Fatalf("gates object not accepted: %v", err)
	}
	b, ok, err := f.Pick("normal", "sorceress", 35, nil, false)
	if err != nil || !ok || b.ID != "base" {
		t.Fatalf("hero without 75 fire res got band %q ok=%v err=%v, want base", b.ID, ok, err)
	}
}

func TestFarmBandDisplayedFloors(t *testing.T) {
	g := &Gates{Displayed: &DisplayedFloors{Fire: -10, Cold: -10, Lightning: -10, Poison: -40}}
	for _, c := range []struct {
		h    HeroStats
		want bool
	}{{HeroStats{Fire: -10, Cold: -10, Lightning: -10, Poison: -40}, true}, {HeroStats{Fire: -11, Cold: -10, Lightning: -10, Poison: -40}, false},
		{HeroStats{Fire: 0, Cold: 0, Lightning: 0, Poison: -41}, false}} {
		if got := g.Met(&c.h); got != c.want {
			t.Errorf("%+v: Met = %v, want %v", c.h, got, c.want)
		}
	}
	b := Band{ID: "g", Areas: []int{1}, MinLevel: 1, MaxLevel: 9, Tag: "U", Why: "x", Gates: &Gates{Displayed: &DisplayedFloors{Fire: -101}}}
	if err := b.validate(nil); err == nil {
		t.Error("displayed floor -101 accepted")
	}
}
