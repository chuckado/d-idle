package boss

import "testing"

// The Duriel aura rule reacts at full life, inside the reach only, whatever the class standing there.
func TestDurielColdAuraIgnoresLife(t *testing.T) {
	for _, class := range []string{"Sorceress", "Paladin"} { // the rule reads no class; both builds see the same view
		t.Run(class, func(t *testing.T) {
			var h Hazard
			for _, x := range duriel().Hazards {
				if x.Name == "cold-aura" {
					h = x
				}
			}
			if h.Detect == nil {
				t.Fatal("duriel has no cold-aura hazard")
			}
			boss := &Mon{Class: ClassDuriel, Name: NameDuriel, Hostile: true, LifePct: 100, Mode: 2, Pos: Pt{100, 100}}
			if !boss.Alive() {
				t.Fatal("fixture boss not alive")
			}
			at := func(x int) bool {
				v := View{Pos: Pt{x, 100}, Life: 100, Max: 100}
				return h.Detect(Ctx{V: v, Boss: boss})
			}
			if !at(105) {
				t.Error("full life inside reach: want step away")
			}
			if at(100 + durielAuraReach + 1) {
				t.Error("outside reach: want no step")
			}
		})
	}
}
