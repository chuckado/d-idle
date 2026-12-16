package watch

import (
	"strings"
	"testing"
)

// The plain summary of the Fighting page (card uifighting) for a Sorceress and a Paladin: casts, support, movement, what is not learned,
// where the list comes from; no lane names, ids or developer words.
func TestLoadoutSummary(t *testing.T) {
	alive := true
	for _, tc := range []struct {
		name string
		v    LoadoutView
		want []string
	}{
		{"sorceress", LoadoutView{Class: "sorceress", Follow: "example", Origin: "example", Survival: "It always drinks.",
			Slots: []LoadoutRow{{Skill: "Frozen Armor", Lane: "aura", State: "usable"}, {Skill: "Blizzard", Lane: "cast", State: "not-learned"},
				{Skill: "Frost Nova", Lane: "cast", State: "usable"}, {Skill: "Fire Bolt", Lane: "cast", State: "usable"}, {Skill: "Teleport", Lane: "move", State: "usable"}}},
			[]string{"Fights with Frost Nova and Fire Bolt.", "Auras: Frozen Armor.", "Moves with Teleport.",
				"Not learned yet: Blizzard.", "Ready-made list; Advanced makes it yours.", "It always drinks.", "Mercenary: not read yet.", "Gear: not read yet."}},
		{"paladin own", LoadoutView{Class: "paladin", Follow: "", Origin: "own", Slots: []LoadoutRow{{Skill: "Zeal", Lane: "cast", State: "usable"},
			{Skill: "Might", Lane: "aura", State: "usable"}, {Skill: "Holy Fire", Lane: "aura", State: "usable"}, {Skill: "Prayer", Lane: "aura", State: "usable"}},
			Merc: &LoadoutMerc{Name: "Guard", Type: "Desert Mercenary", Level: 14, Alive: &alive}, Gear: &LoadoutGear{Weapon: "Zeal Sword", Armor: "Quilted Armor", Tier: "2"}},
			[]string{"Fights with Zeal.", "Auras: Might, Holy Fire and Prayer.", "Your own list.", "Mercenary: Guard, Desert Mercenary, level 14, alive.", "Gear: Zeal Sword (weapon), Quilted Armor (armor), gear tier 2."}},
		{"plain attack", LoadoutView{Class: "necromancer", Ceiling: "A necromancer cannot have a list of its own yet.", Slots: []LoadoutRow{{Skill: "Attack", Lane: "cast", State: "usable"}}, Merc: &LoadoutMerc{None: true}, Gear: &LoadoutGear{Weapon: "Short Sword"}},
			[]string{"Fights with its plain attack.", "A necromancer cannot have a list of its own yet.", "Mercenary: none hired.", "Gear: Short Sword (weapon)."}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := withSummary(tc.v).Summary
			if strings.Join(got, "|") != strings.Join(tc.want, "|") {
				t.Fatalf("summary\n got %q\nwant %q", got, tc.want)
			}
			for _, l := range got {
				if strings.Contains(strings.ToLower(l), "lane") {
					t.Errorf("developer word in %q", l)
				}
			}
		})
	}
}
