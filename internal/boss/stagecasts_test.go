package boss

import (
	"context"
	"strings"
	"testing"
)

// castWorld reports a portal cast count in the View (the fake leaves it 0 = not counted).
type castWorld struct {
	*fake
	casts int
}

func (w castWorld) View(ctx context.Context) (View, error) {
	v, err := w.fake.View(ctx)
	v.TPCasts = w.casts
	return v, err
}

// Card stageportalfix: the staging cast must not use the last cast (it is the way home). 0 casts: no portal source at all;
// 1: skipped with a note; 2: staged. Two builds (Paladin, Sorceress).
func TestStageUpKeepsTheLastCast(t *testing.T) {
	for _, c := range []struct {
		class string
		melee bool
		casts int
		has   bool
		stage bool
		note  string
	}{
		{"sorceress", false, 0, false, false, "staging portal skipped (stager"},
		{"sorceress", false, 1, true, false, "staging portal skipped (one cast left)"},
		{"sorceress", false, 2, true, true, ""},
		{"paladin", true, 0, false, false, "staging portal skipped (stager"},
		{"paladin", true, 1, true, false, "staging portal skipped (one cast left)"},
		{"paladin", true, 2, true, true, ""},
	} {
		d := newDuel(250, 1, 12, c.melee)
		d.class, d.hasTP = c.class, c.has
		s := andariel()
		s.Kite = nil
		res, err := Run(context.Background(), s, castWorld{d.fake, c.casts}, d, Opts{RetreatForce: true})
		if err != nil {
			t.Fatalf("%s %d: %v %v", c.class, c.casts, err, d.log)
		}
		if got := d.did("open-portal") > 0; got != c.stage {
			t.Errorf("%s with %d casts: staged %v, want %v (%v)", c.class, c.casts, got, c.stage, res.Notes)
		}
		if c.note != "" && !strings.Contains(strings.Join(res.Notes, "|"), c.note) {
			t.Errorf("%s with %d casts: no note %q in %v", c.class, c.casts, c.note, res.Notes)
		}
	}
}
