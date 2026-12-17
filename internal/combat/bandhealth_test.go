package combat

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

func TestBandDefaultRowKeepsKnobs(t *testing.T) {
	d := env.DefaultCombatTuning()
	for _, diff := range []d2.Difficulty{d2.Normal, d2.Nightmare, d2.Hell} {
		for _, lvl := range []int{1, 8, 16, 24, 99} {
			got, err := BandedTuning(d, lvl, diff)
			if err != nil || got != d {
				t.Fatalf("clvl %d diff %v: err %v, tuning changed", lvl, diff, err)
			}
		}
	}
	if d.DrinkLifePct != 55 || d.DrinkRejuvPct != 35 || d.ChickenPct != 25 || d.ChickenHellPct != 30 || d.PortalEarlyPct != 40 {
		t.Fatalf("today's knobs moved: %+v", d)
	}
}

func TestBandUnknownInputErrors(t *testing.T) {
	for _, c := range []struct {
		lvl  int
		diff d2.Difficulty
		want string
	}{{0, d2.Normal, "clvl 0"}, {100, d2.Hell, "clvl 100"}, {-3, d2.Normal, "clvl -3"}, {10, d2.Difficulty(7), "difficulty 7"}} {
		if _, err := BandedTuning(env.DefaultCombatTuning(), c.lvl, c.diff); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("clvl %d diff %d: err %v, want %q", c.lvl, int(c.diff), err, c.want)
		}
	}
}

func TestBandSpecificBeatsDefault(t *testing.T) {
	tb, err := ParseBandTable([]byte(`{"rows":[
		{"name":"d","minLevel":1,"maxLevel":99,"difficulty":"any"},
		{"name":"lowN","minLevel":1,"maxLevel":10,"difficulty":"normal","drinkLifePct":70,"chickenPct":15}]}`))
	if err != nil {
		t.Fatal(err)
	}
	// Two builds: the Sorceress (small life bar, raised line is the point) and a Paladin (big bar); the table is by
	// level and difficulty only, so both read the same row and nothing in it names a class.
	for _, c := range []struct {
		build string
		clvl  int
	}{{"sorceress", 8}, {"paladin", 8}} {
		r, _ := tb.Lookup(c.clvl, d2.Normal)
		got := r.Apply(env.DefaultCombatTuning())
		if got.DrinkLifePct != 70 || got.ChickenPct != 15 || got.DrinkRejuvPct != 35 {
			t.Errorf("%s: %+v", c.build, got)
		}
		if r, _ := tb.Lookup(c.clvl, d2.Hell); r.Name != "d" {
			t.Errorf("%s hell took row %q", c.build, r.Name)
		}
	}
	if r, _ := tb.Lookup(11, d2.Normal); r.Name != "d" {
		t.Errorf("clvl 11 took %q", r.Name)
	}
}

func TestBandParseRejects(t *testing.T) {
	d := `{"name":"d","minLevel":1,"maxLevel":99,"difficulty":"any"}`
	for name, row := range map[string]string{
		"difficulty": `{"name":"x","minLevel":1,"maxLevel":5,"difficulty":"easy"}`,
		"range":      `{"name":"x","minLevel":9,"maxLevel":5,"difficulty":"hell"}`,
		"percent":    `{"name":"x","minLevel":1,"maxLevel":5,"difficulty":"hell","chickenPct":150}`,
		"overlap":    `{"name":"x","minLevel":1,"maxLevel":5,"difficulty":"hell"},{"name":"y","minLevel":5,"maxLevel":9,"difficulty":"hell"}`,
	} {
		if _, err := ParseBandTable([]byte(`{"rows":[` + d + `,` + row + `]}`)); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if _, err := ParseBandTable([]byte(`{"rows":[]}`)); err == nil {
		t.Error("no default row accepted")
	}
}
