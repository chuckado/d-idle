package task

import "testing"

// A town trip in the middle of the tomb search returns the hero by portal into the tomb. "Go to the Canyon" must not
// walk out of the tomb again, and the orifice click must be ready there (drill.act2.duriel.stepexec Paladin 11, 2026-12-13).
func TestTombLevelsCountAsTheCanyonSite(t *testing.T) {
	nodes := map[string][]Node{"staff": staffNodes(), "duriel": durielNodes()}
	for name, ns := range nodes {
		for _, area := range []Area{CanyonOfMagi, TalRashaTombFirst, TalRashaTombLast} {
			w := World{Area: area, Items: map[string]int{ItemStaff: 1}, Level: 30, Potions: 10}
			for _, n := range ns {
				switch n.Step.ID {
				case id(QStaff, "to-canyon"), id(QDuriel, "to-canyon"):
					if need, _ := n.Step.Need(w); need {
						t.Errorf("%s: %s still needed in area %d", name, n.Step.ID, area)
					}
				case id(QStaff, "place"), id(QDuriel, "place"):
					if n.Step.Ready != nil {
						if f := n.Step.Ready(w); f != nil {
							t.Errorf("%s: %s not ready in area %d: %s", name, n.Step.ID, area, f.Why)
						}
					}
				}
			}
		}
		w := World{Area: LutGholein, Items: map[string]int{ItemStaff: 1}, Level: 30, Potions: 10}
		for _, n := range ns {
			if n.Step.ID == id(QDuriel, "to-canyon") || n.Step.ID == id(QStaff, "to-canyon") {
				if need, _ := n.Step.Need(w); !need {
					t.Errorf("%s: %s must be needed from town", name, n.Step.ID)
				}
			}
		}
	}
}
