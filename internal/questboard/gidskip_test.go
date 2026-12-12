package questboard

import (
	"testing"
	"time"
)

const blade = "blade_old_religion"

// Owner decision 2026-12-10: the Gidbinn leg is optional and not on the Mephisto path, so the board never starts it by
// itself, not even with quests.autoAll (the d.idle app preset). The Start tap stays the player's.
func gidRig(t *testing.T, class string) *autoRig {
	o := opts(0)
	o.All = true
	a := newAutoRig(t, class, 30, o)
	f := a.f
	f.DiffIdx = 0
	for _, q := range a.b.Quests() {
		if q.Act < 3 {
			f.DoneQuest[q.ID] = TierMemory
		}
	}
	return a
}

func TestGidbinnLegIsNeverAutoStarted(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := gidRig(t, bd.class)
			if st := a.chunk(blade, "gidbinn").State; st != Ready {
				t.Fatalf("blade chunk state %v, want it offered (Ready) so the player can tap Start", st)
			}
			for i := 0; i < 8; i++ {
				a.c.add(time.Hour)
				act := a.tickAuto(calm)
				if act.Kind == AutoStarted && act.Quest == blade {
					t.Fatalf("tick %d auto-started the Gidbinn leg: %+v", i, act)
				}
				if act.Kind == AutoStarted {
					a.f.DoneQuest[act.Quest] = TierMemory
				}
				if act.Kind == "" {
					t.Logf("tick %d: nothing", i)
				}
			}
		})
	}
}

func TestGidbinnLegStillStartsByHand(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := gidRig(t, bd.class)
			if err := a.x.Accept(blade, "gidbinn"); err != nil {
				t.Fatalf("the player's Start tap was refused: %v", err)
			}
			if st := a.chunk(blade, "gidbinn").State; st != Accepted {
				t.Fatalf("state %v after the tap, want Accepted", st)
			}
		})
	}
}
