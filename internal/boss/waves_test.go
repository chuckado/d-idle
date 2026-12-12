package boss

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Two hero shapes: the wave rules do not depend on the build, the rows pin that (View.Class and Melee only travel through).
var waveHeroes = []struct {
	name, class string
	melee       bool
}{{"Paladin", "Paladin", true}, {"Sorceress", "Sorceress", false}}

// baalWalkWorld is a throne where, after the last wave dies, Baal becomes class 559 (walking to the portal), vanishes from
// the snapshot after walkFor and opens the Chamber portal portalLag later (V decomp72 B3, Q11, Q12).
type baalWalkWorld struct {
	*objFake
	converted, gone time.Time
	walkFor         time.Duration
	portalLag       time.Duration
	attacked559     bool
}

func newBaalWalk(class string, melee bool, walkFor, portalLag time.Duration) *baalWalkWorld {
	o := throne([][]int{{101}})
	o.class, o.melee = class, melee
	w := &baalWalkWorld{objFake: o, walkFor: walkFor, portalLag: portalLag}
	f := o.fake
	f.onAttack = func(f *fake, m *fmon) {
		if m.hp > 30 || w.converted != (time.Time{}) {
			return
		}
		for _, x := range f.mons {
			if x != m && x.Class != ClassBaalThrone && x.Alive() && x.area == AreaThrone {
				return
			}
		}
		w.converted = f.now.Add(10 * time.Second) // the lull before the change
	}
	o.presets = []Preset{{Kind: PresetObject, ID: objBaalPortal, Pos: Pt{15090, 5010}}}
	o.onUse = func(o *objFake, class int) {
		if class == objBaalPortal && w.gone != (time.Time{}) && !o.now.Before(w.gone.Add(w.portalLag)) {
			o.area = AreaWorldstoneChamb
			o.addBoss(Mon{Class: ClassBaal, UniqueNo: -1, Pos: Pt{15134, 5900}}, AreaWorldstoneChamb, 90)
		}
	}
	o.lootN = 1
	return w
}

func (w *baalWalkWorld) step() {
	f := w.fake
	if w.converted != (time.Time{}) && !f.now.Before(w.converted) && w.gone == (time.Time{}) {
		w.gone = w.converted.Add(w.walkFor)
		for _, m := range f.mons {
			if m.Class == ClassBaalThrone {
				m.Class = ClassBaalToStairs
			}
		}
	}
	if w.gone != (time.Time{}) && !f.now.Before(w.gone) {
		for _, m := range f.mons {
			if m.Class == ClassBaalToStairs {
				m.area = 0
			}
		}
	}
}

func (w *baalWalkWorld) View(ctx context.Context) (View, error) {
	w.step()
	return w.objFake.View(ctx)
}

func (w *baalWalkWorld) Attack(ctx context.Context, id uint32, d time.Duration) error {
	for _, m := range w.mons {
		if m.ID == id && m.Class == ClassBaalToStairs {
			w.attacked559 = true
		}
	}
	return w.objFake.Attack(ctx, id, d)
}

// Baal as class 559 is not a foe: the loop waits for him to leave and never attacks him (he cannot be killed).
func TestRunWavesWalkingBaalIsWaitedFor(t *testing.T) {
	for _, h := range waveHeroes {
		t.Run(h.name, func(t *testing.T) {
			w := newBaalWalk(h.class, h.melee, 8*time.Second, 0)
			res, err := RunWaves(context.Background(), w, w, WaveOpts{})
			if err != nil || !res.BaalGone {
				t.Fatalf("res %+v err %v", res, err)
			}
			if w.attacked559 {
				t.Fatal("the loop attacked Baal in his walking form (class 559)")
			}
			if w.gone == (time.Time{}) || w.now.Before(w.gone) {
				t.Fatalf("the loop ended at %v while Baal (559) was still listed until %v", w.now, w.gone)
			}
		})
	}
}

// The portal ignores clicks until Baal has walked in: one click and a 10 s wait is not enough, the click is retried.
func TestRunBaalRetriesThePortalClickUntilItOpens(t *testing.T) {
	for _, h := range waveHeroes {
		t.Run(h.name, func(t *testing.T) {
			w := newBaalWalk(h.class, h.melee, 4*time.Second, 14*time.Second)
			res, err := RunBaal(context.Background(), w, w, w, WaveOpts{}, Opts{})
			if err != nil || !res.Killed {
				t.Fatalf("res %+v err %v uses %v", res, err, w.uses)
			}
			if len(w.uses) < 2 {
				t.Fatalf("portal clicked %d times, want a retry", len(w.uses))
			}
		})
	}
}

func TestRunBaalGivesUpOnThePortalAfterThirtySeconds(t *testing.T) {
	w := newBaalWalk("Paladin", true, 4*time.Second, time.Hour)
	_, err := RunBaal(context.Background(), w, w, w, WaveOpts{}, Opts{})
	if !errors.Is(err, ErrLeftArena) {
		t.Fatalf("err %v", err)
	}
	if n := len(w.uses); n < 10 || n > 20 {
		t.Fatalf("portal clicked %d times in 30 s at one per 2 s", n)
	}
}

// The game's block set (V run decomp72 Q9): octagonal distance < 64 from Baal at (15090, 5014).
func TestBlocksWaveBoundary(t *testing.T) {
	b := ThroneBaalSpot
	for _, c := range []struct {
		dx, dy int
		want   bool
	}{{63, 0, true}, {64, 0, false}, {-63, 0, true}, {0, -63, true}, {0, 64, false}, {42, 42, true}, {43, 43, false}, {50, 28, false}, {50, 26, true}} {
		if got := blocksWave(Pt{b.X + c.dx, b.Y + c.dy}); got != c.want {
			t.Errorf("blocksWave(%+d,%+d) = %v, want %v", c.dx, c.dy, got, c.want)
		}
	}
}

// A straggler 60 subtiles east of Baal is outside the throne rectangle but blocks the next wave: it is fought.
func TestRunWavesFightsAStragglerOutsideTheRectangle(t *testing.T) {
	for _, h := range waveHeroes {
		t.Run(h.name, func(t *testing.T) {
			o := throne([][]int{{101}})
			o.class, o.melee = h.class, h.melee
			f := o.fake
			f.addBoss(Mon{Class: 102, UniqueNo: -1, Pos: Pt{ThroneBaalSpot.X + 60, ThroneBaalSpot.Y}}, AreaThrone, 40)
			if InThrone(Pt{ThroneBaalSpot.X + 60, ThroneBaalSpot.Y}) {
				t.Fatal("test setup: the straggler must be outside the rectangle")
			}
			res, err := RunWaves(context.Background(), o, o, WaveOpts{Timeout: 5 * time.Minute})
			if err != nil || !res.BaalGone {
				t.Fatalf("res %+v err %v", res, err)
			}
		})
	}
}

// An ally (not hostile) next to Baal never counts.
func TestRunWavesNeverAttacksAnAllyInTheBlockSet(t *testing.T) {
	o := throne([][]int{{101}})
	ally := o.fake.addBoss(Mon{Class: 103, UniqueNo: -1, Pos: Pt{ThroneBaalSpot.X + 10, ThroneBaalSpot.Y + 30}}, AreaThrone, 40)
	ally.Hostile = false
	// the fake counts the ally as alive, so Baal stays and the loop stalls: only the attack log matters here
	if _, err := RunWaves(context.Background(), o, o, WaveOpts{Timeout: 5 * time.Minute}); !errors.Is(err, ErrWaveStalled) {
		t.Fatal(err)
	}
	if o.did("attack "+itoa(int(ally.ID))) != 0 {
		t.Fatal("attacked an ally")
	}
}

// Baal in view, nothing to fight, no wave: raise after StallAfter (60 s) instead of waiting for the total timeout.
func TestRunWavesRaisesWhenTheWaveStalls(t *testing.T) {
	for _, h := range waveHeroes {
		t.Run(h.name, func(t *testing.T) {
			o := throne([][]int{{101}})
			o.class, o.melee = h.class, h.melee
			o.fake.onAttack = nil // the next wave never comes
			for _, m := range o.mons {
				if m.Class == 101 {
					m.Mode = 12
				}
			}
			t0 := o.now
			res, err := RunWaves(context.Background(), o, o, WaveOpts{Timeout: 10 * time.Minute})
			if !errors.Is(err, ErrWaveStalled) || !errors.Is(err, ErrTimeout) {
				t.Fatalf("want ErrWaveStalled (wrapping ErrTimeout), got %v", err)
			}
			if d := o.now.Sub(t0); d < 60*time.Second || d > 90*time.Second {
				t.Fatalf("raised after %v, want about 60 s", d)
			}
			if len(res.Notes) == 0 {
				t.Fatal("no note")
			}
		})
	}
}
