package boss

import (
	"context"
	"errors"
	"testing"
	"time"
)

// The seal executor is class-agnostic (the class enters through Actions); the two rows give the Paladin a slower and
// the Sorceress a faster kill, as fake boss life against 30 damage per Attack call.
var sealClassRows = []struct {
	name string
	hp   int
}{
	{"Paladin", 5000},
	{"Sorceress", 3700},
}

func makeVizierTough(o *objFake, hp int) {
	inner := o.onUse
	o.onUse = func(o *objFake, class int) {
		inner(o, class)
		for _, m := range o.mons {
			if m.UniqueNo == uniqueVizier && m.hp == 60 {
				m.hp = hp
			}
		}
	}
}

func TestOpenSealsBossSurvivesFirstRetryIsRetriedUntilDead(t *testing.T) {
	for _, r := range sealClassRows {
		t.Run(r.name, func(t *testing.T) {
			o := chaos(true, true, true)
			makeVizierTough(o, r.hp)
			res, err := OpenSeals(context.Background(), o, o, o, SealOpts{})
			if err != nil || !res.Diablo || len(res.Unkilled) != 0 || len(res.Bosses) != 3 {
				t.Fatalf("res %+v err %v", res, err)
			}
		})
	}
}

func TestOpenSealsBossNeverDiesReturnsSealBossAlive(t *testing.T) {
	for _, r := range sealClassRows {
		t.Run(r.name, func(t *testing.T) {
			o := chaos(true, true, true)
			makeVizierTough(o, 1<<30)
			t0 := o.Now()
			res, err := OpenSeals(context.Background(), o, o, o, SealOpts{DiabloWait: time.Hour})
			if !errors.Is(err, ErrSealBossAlive) || !errors.Is(err, ErrBossNotFound) {
				t.Fatalf("want ErrSealBossAlive (a retryable ErrBossNotFound), got %v", err)
			}
			if len(res.Unkilled) != 1 || res.Unkilled[0] != "Grand Vizier of Chaos" || len(res.Bosses) != 2 {
				t.Fatalf("unkilled %v bosses %v", res.Unkilled, res.Bosses)
			}
			// four fights of 3 min at most (first pass + 3 rounds); a DiabloWait poll would add the full hour
			if el := o.Now().Sub(t0); el > 30*time.Minute {
				t.Fatalf("waited %v: the Diablo poll must not run while a boss is alive", el)
			}
		})
	}
}

func TestOpenSealsBossNotSeenIsNotConfirmed(t *testing.T) {
	for _, r := range sealClassRows {
		t.Run(r.name, func(t *testing.T) {
			o := chaos(true, true, true)
			inner := o.onUse
			o.onUse = func(o *objFake, class int) {
				inner(o, class)
				for _, m := range o.mons {
					if m.UniqueNo == uniqueSeis {
						m.area = 0 // never in the monster list
					}
					if m.Class == ClassDiablo {
						m.area = 0 // the game releases him only when all three died
					}
				}
			}
			res, err := OpenSeals(context.Background(), o, o, o, SealOpts{})
			if !errors.Is(err, ErrSealBossAlive) {
				t.Fatalf("want ErrSealBossAlive, got %v", err)
			}
			if len(res.Unkilled) != 1 || res.Unkilled[0] != "Lord De Seis" {
				t.Fatalf("unkilled %v", res.Unkilled)
			}
		})
	}
}

// clickLate opens a seal only on its second click, like a boss seal without a free flash spot (D73 Q13).
type clickLate struct {
	*objFake
	class, clicks int
}

func (c *clickLate) UseObject(ctx context.Context, class int, at Pt) error {
	if class != c.class {
		return c.objFake.UseObject(ctx, class, at)
	}
	c.clicks++
	if c.clicks < 2 {
		c.logf("use %d", class)
		return nil
	}
	return c.objFake.UseObject(ctx, class, at)
}

func TestOpenSealClearsAroundBeforeRetry(t *testing.T) {
	for _, r := range sealClassRows {
		t.Run(r.name, func(t *testing.T) {
			o := chaos(true, true, true)
			c := &clickLate{objFake: o, class: SealSeis}
			if _, err := OpenSeals(context.Background(), o, o, c, SealOpts{}); err != nil {
				t.Fatal(err)
			}
			first, between := -1, false
			for i, l := range o.log {
				switch {
				case l == "use 394" && first < 0:
					first = i
				case l == "use 394":
					between = i > first+1 && o.log[i-1] == "clear 30"
				}
			}
			if first < 0 || !between {
				t.Fatalf("no ClearAround between the two clicks: %v", o.log)
			}
		})
	}
}

// A boss that died unseen still counts in the game (D73 Q15): Diablo shows up, so the run goes on.
func TestOpenSealsBossDiedUnseenButDiabloIsHereContinues(t *testing.T) {
	for _, r := range sealClassRows {
		t.Run(r.name, func(t *testing.T) {
			o := chaos(true, true, true)
			inner := o.onUse
			o.onUse = func(o *objFake, class int) {
				inner(o, class)
				for _, m := range o.mons {
					if m.UniqueNo == uniqueSeis {
						m.area = 0
					}
				}
			}
			res, err := OpenSeals(context.Background(), o, o, o, SealOpts{})
			if err != nil || !res.Diablo || len(res.Unkilled) != 1 {
				t.Fatalf("res %+v err %v", res, err)
			}
		})
	}
}

// A rerun with every seal open must not presume the boss dead: it finds it and fights it.
func TestOpenSealsRerunFightsLivingBossOfOpenSeals(t *testing.T) {
	for _, r := range sealClassRows {
		t.Run(r.name, func(t *testing.T) {
			o := chaos(true, true, true)
			o.onUse = nil
			for _, c := range []int{SealVizier1, SealVizier2, SealSeis, SealInfector1, SealInfector2} {
				o.modes[c] = 1
			}
			for _, u := range []struct {
				no   int
				name string
			}{{uniqueVizier, "Grand Vizier of Chaos"}, {uniqueSeis, "Lord De Seis"}, {uniqueInfector, "Infector of Souls"}} {
				o.addBoss(Mon{Class: 330, UniqueNo: u.no, Name: u.name, Pos: Pt{7660, 5300}}, AreaChaosSanctuary, 60)
			}
			dead := 0
			o.onAttack = func(f *fake, m *fmon) {
				if m.hp <= 30 {
					if dead++; dead == 3 {
						f.addBoss(Mon{Class: ClassDiablo, UniqueNo: -1, Name: NameDiablo, Pos: Pt{7791, 5293}}, AreaChaosSanctuary, 90)
					}
				}
			}
			res, err := OpenSeals(context.Background(), o, o, o, SealOpts{})
			if err != nil || !res.Diablo || len(res.Bosses) != 3 {
				t.Fatalf("res %+v err %v", res, err)
			}
		})
	}
}
