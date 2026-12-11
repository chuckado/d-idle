package gear

import (
	"strings"
	"testing"
)

// fakeTables swaps in a made-up game (no MPQ needed, so these tests also run in CI): swords and axes are melee, javelins
// are melee and thrown (V run decomp80: comb is under mele), a shield is not.
func fakeTables(t *testing.T) {
	t.Helper()
	once.Do(func() {})
	oldTab, oldErr := tab, loadErr
	tab = table{
		Types: map[string]typeRow{
			"mele": {}, "swor": {Equiv: []string{"mele"}}, "axe": {Equiv: []string{"mele"}},
			"thro": {}, "jave": {Equiv: []string{"thro", "mele"}, Throwable: true},
			"shld": {}, "miss": {}, "bow": {Equiv: []string{"miss"}},
		},
		Bases: map[string]Base{
			"ssd": {Type: "swor"}, "2hs": {Type: "swor", TwoHanded: true}, "hax": {Type: "axe"}, "buc": {Type: "shld"},
			"jav": {Type: "jave", Stackable: true}, "sbw": {Type: "bow"},
		},
		Skills: map[string]skillRow{
			"Fakeswing": {Class: "bar", ItypeA: []string{"mele"}, ItypeB: []string{"mele"}},
			"Fakethrow": {Class: "bar", ItypeA: []string{"thro"}, ItypeB: []string{"thro"}},
			"Fakebash":  {Class: "bar", ItypeA: []string{"mele"}},
			"Fakesmite": {Class: "pal", ItypeA: []string{"shld"}},
		},
	}
	loadErr = nil
	t.Cleanup(func() { tab, loadErr = oldTab, oldErr })
}

func TestSkillUsableNeedsBothHands(t *testing.T) {
	fakeTables(t)
	cases := []struct {
		skill string
		e     Equipped
		want  bool
	}{
		{"Fakeswing", Equipped{Weapon: "ssd", Offhand: "hax"}, true},
		{"Fakeswing", Equipped{Weapon: "2hs", Offhand: "ssd"}, true}, // a two-hand sword is one item type like any other
		{"Fakeswing", Equipped{Weapon: "ssd"}, false},
		{"Fakeswing", Equipped{Weapon: "ssd", Offhand: "buc"}, false},
		{"Fakeswing", Equipped{Weapon: "2hs"}, false},
		{"Fakeswing", Equipped{}, false},
		{"Fakeswing", Equipped{Weapon: "jav", WeaponQty: 3, Offhand: "ssd"}, true}, // javelins are melee too
		{"Fakethrow", Equipped{Weapon: "jav", WeaponQty: 3, Offhand: "jav"}, true},
		{"Fakethrow", Equipped{Weapon: "jav", WeaponQty: 3, Offhand: "ssd"}, false},
		{"Fakethrow", Equipped{Weapon: "jav", WeaponQty: 3}, false},
		{"Fakebash", Equipped{Weapon: "ssd"}, true}, // one-hand skills unaffected
		{"Fakebash", Equipped{Weapon: "ssd", Offhand: "buc"}, true},
		{"Fakesmite", Equipped{Weapon: "ssd", Offhand: "buc"}, true},
		{"Unknown", Equipped{}, true},
	}
	for _, c := range cases {
		ok, why := SkillUsable(c.skill, c.e)
		if ok != c.want {
			t.Errorf("%s %+v = %v (%s)", c.skill, c.e, ok, why)
		}
	}
	if _, why := SkillUsable("Fakeswing", Equipped{Weapon: "ssd", Offhand: "buc"}); why == "" ||
		!strings.Contains(why, "cannot cast Fakeswing") || !strings.Contains(why, "both hands") {
		t.Errorf("message %q", why)
	}
}
