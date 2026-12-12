package combat

import (
	"d2lod-bot/internal/gear/geartest"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/gear"
)

func TestGearFilterAmazon(t *testing.T) {
	geartest.Need(t)
	h := newHarness(t)
	f := h.f
	f.e.Data = &data.DB{Items: []*data.ItemBase{{Code: "jav"}, {Code: "sbw"}, {Code: "aqv"}, {Code: "buc"}}}
	qty := map[uint32]int32{}
	f.statsFn = func(a uint32) (d2.Stats, error) { return d2.Stats{70: qty[a]}, nil }
	f.GearBuild = "amazon_bow_normal30"
	item := func(cls, body int, addr uint32) d2.Unit {
		return d2.Unit{Addr: addr, Class: cls, Item: &d2.Item{Where: d2.ContEquipment, Body: body}}
	}
	snap := func(items ...d2.Unit) *d2.Snapshot {
		return &d2.Snapshot{Player: &d2.Player{Class: d2.Amazon, Level: 8}, Inventory: &d2.Inventory{Items: items}}
	}
	specs := []SkillSpec{{Name: "Multiple Shot"}, {Name: "Fire Arrow"}, {Name: "Jab"}, {Name: "Attack"}}
	names := func(s []SkillSpec) (o []string) {
		for _, x := range s {
			o = append(o, x.Name)
		}
		return
	}

	qty[1] = 40
	// Javelin + buckler: bow skills are refused (smoke-amazon finding 2), Jab stays.
	s := snap(item(0, d2.BodyRHand, 1), item(3, d2.BodyLHand, 2))
	f.noteGear(s)
	if got := names(f.gearFilter(s.Player, specs)); len(got) != 2 || got[0] != "Jab" || got[1] != "Attack" {
		t.Fatalf("javelin: %v", got)
	}

	// Short bow + arrows: bow skills pass, main attack goes first.
	qty[3] = 300
	s = snap(item(1, d2.BodyRHand, 4), item(2, d2.BodyLHand, 3))
	f.noteGear(s)
	got := names(f.gearFilter(s.Player, specs))
	if len(got) < 3 || got[0] != "Fire Arrow" || f.WeaponProblem() != "" || f.AmmoLow() {
		t.Fatalf("bow: %v problem %q", got, f.WeaponProblem())
	}

	// Empty quiver: weapon problem, no skills, logged once.
	qty[3] = 0
	f.noteGear(s)
	if f.WeaponProblem() == "" || f.gearFilter(s.Player, specs) != nil {
		t.Fatalf("empty quiver should refuse, problem %q", f.WeaponProblem())
	}
	// Unknown gear never refuses.
	f.noteGear(&d2.Snapshot{Player: &d2.Player{Class: d2.Amazon}})
	if len(f.gearFilter(s.Player, specs)) != 4 {
		t.Fatal("no inventory must not filter")
	}
}

// Frenzy, Double Swing and Double Throw come from the skills table (itypea/itypeb, V run decomp80), so the same pair rule
// applies to all three and a class without such rows is unaffected.
func TestDualWieldSkillsNeedAPair(t *testing.T) {
	geartest.Need(t)
	cases := []struct {
		skill string
		e     gear.Equipped
		want  bool
	}{
		{"Frenzy", gear.Equipped{Weapon: "hax", Offhand: "hax"}, true},
		{"Frenzy", gear.Equipped{Weapon: "2hs", Offhand: "hax"}, true},
		{"Frenzy", gear.Equipped{Weapon: "hax"}, false},
		{"Frenzy", gear.Equipped{Weapon: "hax", Offhand: "buc"}, false},
		{"Frenzy", gear.Equipped{}, false},
		{"Double Swing", gear.Equipped{Weapon: "hax", Offhand: "hax"}, true},
		{"Double Swing", gear.Equipped{Weapon: "mpi", Offhand: "kit"}, false},
		{"Double Swing", gear.Equipped{Weapon: "hax"}, false},
		{"Double Throw", gear.Equipped{Weapon: "jav", WeaponQty: 5, Offhand: "jav"}, true},
		{"Double Throw", gear.Equipped{Weapon: "jav", WeaponQty: 5, Offhand: "hax"}, false},
		{"Bash", gear.Equipped{Weapon: "hax", Offhand: "buc"}, true},
		{"Smite", gear.Equipped{Weapon: "hax", Offhand: "buc"}, true},
		{"Fire Bolt", gear.Equipped{}, true},
	}
	for _, c := range cases {
		if ok, why := gear.SkillUsable(c.skill, c.e); ok != c.want {
			t.Errorf("%s %+v = %v (%s)", c.skill, c.e, ok, why)
		}
	}
}

// The fighter drops Double Swing (not just Frenzy) when the pair is missing, for a Barbarian; the Sorceress list is untouched.
func TestGearFilterBarbarianDoubleSwing(t *testing.T) {
	geartest.Need(t)
	h := newHarness(t)
	f := h.f
	f.e.Data = &data.DB{Items: []*data.ItemBase{{Code: "hax"}, {Code: "buc"}, {Code: "sst"}}}
	f.statsFn = func(uint32) (d2.Stats, error) { return d2.Stats{}, nil }
	item := func(cls, body int, addr uint32) d2.Unit {
		return d2.Unit{Addr: addr, Class: cls, Item: &d2.Item{Where: d2.ContEquipment, Body: body}}
	}
	names := func(s []SkillSpec) (o []string) {
		for _, x := range s {
			o = append(o, x.Name)
		}
		return
	}
	run := func(class d2.Class, specs []SkillSpec, items ...d2.Unit) []string {
		s := &d2.Snapshot{Player: &d2.Player{Class: class, Level: 30}, Inventory: &d2.Inventory{Items: items}}
		f.noteGear(s)
		return names(f.gearFilter(s.Player, specs))
	}
	bar := []SkillSpec{{Name: "Frenzy"}, {Name: "Double Swing"}, {Name: "Bash"}}
	if got := run(d2.Barbarian, bar, item(0, d2.BodyRHand, 1), item(1, d2.BodyLHand, 2)); len(got) != 1 || got[0] != "Bash" {
		t.Errorf("axe + buckler: %v", got)
	}
	if got := run(d2.Barbarian, bar, item(0, d2.BodyRHand, 1), item(0, d2.BodyLHand, 2)); len(got) != 3 {
		t.Errorf("two axes: %v", got)
	}
	sor := []SkillSpec{{Name: "Fire Bolt"}, {Name: "Attack"}}
	if got := run(d2.Sorceress, sor, item(2, d2.BodyRHand, 3)); len(got) != 2 {
		t.Errorf("sorceress with a staff: %v", got)
	}
}
