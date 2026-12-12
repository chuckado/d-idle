package points

import (
	"context"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

// relaunchRig wires an allocFake desk to a fake clock and counts verbs. While down is set, Fresh returns no player
// (the game is relaunching); nilAfterVerb makes it go down the moment a verb is sent and come back after upAfter reads.
type relaunchRig struct {
	f                 *allocFake
	d                 *Desk
	now               time.Time
	down              bool
	verbs, sleeps     int
	nilAfterVerb      bool
	nilReads, upAfter int
}

func newRelaunchRig(t *testing.T, class d2.Class) *relaunchRig {
	r := &relaunchRig{f: newAllocFake(class), now: time.Unix(1000, 0)}
	r.d = r.f.desk(t, "")
	stat, skill := r.d.c.SpendStat, r.d.c.SpendSkill
	verb := func() {
		r.verbs++
		if r.nilAfterVerb {
			r.down, r.nilReads = true, 0
		}
	}
	r.d.c.SpendStat = func(ctx context.Context, id int) error { verb(); return stat(ctx, id) }
	r.d.c.SpendSkill = func(ctx context.Context, i int) error { verb(); return skill(ctx, i) }
	r.d.c.Now = func() time.Time { return r.now }
	r.d.c.Sleep = func(_ context.Context, w time.Duration) error {
		r.sleeps++
		r.now = r.now.Add(w)
		return nil
	}
	r.d.c.Fresh = func(context.Context) (*d2.Player, error) {
		if r.down {
			r.nilReads++
			if r.upAfter > 0 && r.nilReads > r.upAfter {
				r.down = false
			} else {
				return nil, nil
			}
		}
		q := r.f.p
		return &q, nil
	}
	return r
}

func TestSpendNilThenValidSpendsOnce(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		r := newRelaunchRig(t, class)
		r.f.p.StatPoints = 3
		r.nilAfterVerb, r.upAfter = true, 3
		rep := r.d.SpendStat(context.Background(), "vit")
		if !rep.OK || r.verbs != 1 {
			t.Fatalf("%v: want one verb and ok, got verbs=%d %+v", class, r.verbs, rep)
		}
	}
}

func TestSpendNilForeverIsReadFailedAndOneVerb(t *testing.T) {
	r := newRelaunchRig(t, d2.Sorceress)
	r.f.p.StatPoints, r.f.p.SkillPoints = 3, 3
	r.nilAfterVerb = true
	if rep := r.d.SpendStat(context.Background(), "vit"); rep.Code != "read_failed" || r.verbs != 1 {
		t.Fatalf("stat: verbs=%d %+v", r.verbs, rep)
	}
	if r.now.Sub(time.Unix(1000, 0)) < 5*time.Second {
		t.Fatalf("the read-back window must outlast a relaunch, waited %v", r.now.Sub(time.Unix(1000, 0)))
	}
	if rep := r.d.SpendStat(context.Background(), "vit"); rep.Code != CodeNotReady || r.verbs != 1 {
		t.Fatalf("next call while down must send nothing: verbs=%d %+v", r.verbs, rep)
	}
}

func TestNotReadySendsNoVerb(t *testing.T) {
	r := newRelaunchRig(t, d2.Sorceress)
	r.f.p.StatPoints, r.f.p.SkillPoints = 1, 1
	r.down = true
	if rep := r.d.SpendStat(context.Background(), "vit"); rep.Code != CodeNotReady {
		t.Fatalf("stat: %+v", rep)
	}
	id := r.d.c.T.Skills[0].ID
	for _, s := range r.d.c.T.Skills {
		if s.Name == "Fire Bolt" {
			id = s.ID
		}
	}
	if rep := r.d.SpendSkill(context.Background(), id, false); rep.Code != CodeNotReady {
		t.Fatalf("skill: %+v", rep)
	}
	if r.verbs != 0 {
		t.Fatalf("verbs sent into a relaunching game: %d", r.verbs)
	}
}

func TestAutoAllocStatNoDoubleSpendAcrossRelaunch(t *testing.T) {
	r := newRelaunchRig(t, d2.Sorceress)
	r.f.p.StatPoints = 2
	r.f.builds["sor_a"] = []string{"+vit", "+vit"}
	r.d.SetBuild("sor_a", false)
	r.nilAfterVerb = true
	if got := r.d.AutoAllocOnce(context.Background()); got != "" || r.verbs != 1 {
		t.Fatalf("tick 1: got %q verbs=%d", got, r.verbs)
	}
	if got := r.d.AutoAllocOnce(context.Background()); got != "" || r.verbs != 1 {
		t.Fatalf("tick 2 (still down): got %q verbs=%d", got, r.verbs)
	}
	r.down, r.nilAfterVerb = false, false
	if got := r.d.AutoAllocOnce(context.Background()); got != "stat vit" || r.verbs != 2 || r.f.p.StatPoints != 0 {
		t.Fatalf("tick 3: got %q verbs=%d left=%d", got, r.verbs, r.f.p.StatPoints)
	}
}

func TestAutoAllocSkillNoDoubleSpendAcrossRelaunch(t *testing.T) {
	r := newRelaunchRig(t, d2.Paladin)
	r.f.p.SkillPoints = 2
	r.f.builds["pal_a"] = []string{"Sacrifice", "Might"}
	r.d.SetBuild("pal_a", false)
	r.nilAfterVerb = true
	if got := r.d.AutoAllocOnce(context.Background()); got != "" || r.verbs != 1 {
		t.Fatalf("tick 1: got %q verbs=%d", got, r.verbs)
	}
	if got := r.d.AutoAllocOnce(context.Background()); got != "" || r.verbs != 1 {
		t.Fatalf("tick 2: got %q verbs=%d", got, r.verbs)
	}
}

// staleRig gives the desk a cached player frozen at three points while the live game is reached through Fresh.
func staleRig(t *testing.T) (*relaunchRig, context.Context) {
	r := newRelaunchRig(t, d2.Sorceress)
	r.f.p.StatPoints = 3
	stale := r.f.p
	r.d.c.Player = func() *d2.Player { q := stale; return &q }
	r.nilAfterVerb = true
	if rep := r.d.SpendStat(context.Background(), "vit"); rep.Code != "read_failed" || r.verbs != 1 {
		t.Fatalf("setup: verbs=%d %+v", r.verbs, rep)
	}
	r.down, r.nilAfterVerb = false, false
	return r, context.Background()
}

func TestSpendAfterReadFailedLandedVerbNotRepeated(t *testing.T) {
	r, ctx := staleRig(t) // the fake applied the verb: the live game shows 2 points, the cache still 3
	if rep := r.d.SpendStat(ctx, "vit"); r.verbs != 1 {
		t.Fatalf("a point already spent must not be sent again: verbs=%d %+v", r.verbs, rep)
	}
}

func TestSpendAfterReadFailedLostVerbRetriedOnce(t *testing.T) {
	r, ctx := staleRig(t)
	r.f.p.StatPoints = 3 // the verb was lost: the live game still shows the point
	if rep := r.d.SpendStat(ctx, "vit"); !rep.OK || r.verbs != 2 {
		t.Fatalf("a pending point is retried once: verbs=%d %+v", r.verbs, rep)
	}
}

func TestFreshErrorInWindowRetriesUntilDeadline(t *testing.T) {
	r := newRelaunchRig(t, d2.Sorceress)
	r.f.p.StatPoints = 3
	reads := 0
	ok := r.d.c.Fresh
	r.d.c.Fresh = func(ctx context.Context) (*d2.Player, error) {
		reads++
		if r.verbs > 0 {
			return nil, context.DeadlineExceeded
		}
		return ok(ctx)
	}
	rep := r.d.SpendStat(context.Background(), "vit")
	if rep.Code != "read_failed" || reads < 10 || r.now.Sub(time.Unix(1000, 0)) < readBackWindow {
		t.Fatalf("an error must not end the window early: reads=%d waited=%v %+v", reads, r.now.Sub(time.Unix(1000, 0)), rep)
	}
}
