package skilltree

import (
	"strings"
	"testing"

	"d2lod-bot/internal/data"
)

// Fake tables for two classes: the builder holds no class, so both go through the same code.
func fixture() Tables {
	sk := []*data.Skill{
		{ID: 36, Key: "Fire Bolt", Name: "Fire Bolt", Class: "sor", Page: 1, Row: 1, Column: 2, ReqLevel: 1, MaxLevel: 20, Mana: 5, LvlMana: 1, ManaShift: 7, MinMana: 1, ShortKey: "sd36", LongKey: "ld36"},
		{ID: 41, Key: "Warmth", Name: "Warmth", Class: "sor", Page: 1, Row: 1, Column: 1, ReqLevel: 1, MaxLevel: 20, Passive: true},
		{ID: 47, Key: "Fire Ball", Name: "Fire Ball", Class: "sor", Page: 1, Row: 5, Column: 2, ReqLevel: 18, MaxLevel: 20, ReqSkills: [3]string{"Fire Bolt"}, Mana: 10, ManaShift: 8, EDmgSymPerCalc: "skill('Fire Bolt'.blvl)"},
		{ID: 40, Key: "Frozen Armor", Name: "Frozen Armor", Class: "sor", Page: 3, Row: 2, Column: 2, ReqLevel: 1, MaxLevel: 20},
		{ID: 97, Key: "Sacrifice", Name: "Sacrifice", Class: "pal", Page: 1, Row: 1, Column: 1, ReqLevel: 1, MaxLevel: 20},
		{ID: 107, Key: "Charge", Name: "Charge", Class: "pal", Page: 1, Row: 5, Column: 3, ReqLevel: 24, MaxLevel: 1, ReqSkills: [3]string{"Sacrifice"}},
		{ID: 98, Key: "Smite", Name: "Smite", Class: "pal", Page: 1, Row: 2, Column: 2, ReqLevel: 6, MaxLevel: 20, ReqSkills: [3]string{"Sacrifice"}},
		{ID: 0, Key: "attack", Class: ""},
	}
	return Tables{Skills: sk, Text: func(k string) string {
		return map[string]string{"sd36": "short fire", "ld36": "long fire"}[k]
	}}
}

func node(v View, name string) Node {
	for _, t := range v.Trees {
		for _, n := range t.Nodes {
			if n.Name == name {
				return n
			}
		}
	}
	return Node{}
}

func TestTwoClasses(t *testing.T) {
	tb := fixture()
	sor := Build(tb, Hero{ClassCode: "sor", ClassName: "Sorceress", Level: 20, Unspent: 2, Points: map[int]Points{36: {Base: 5, Bonus: 1}, 41: {Bonus: 2}}}, nil)
	if !sor.Available || len(sor.Trees) != 2 || sor.Trees[0].Tab != 1 || sor.Trees[1].Tab != 3 {
		t.Fatalf("sor trees: %+v", sor)
	}
	if sor.Spent != 5 || sor.Trees[0].Spent != 5 || sor.Unspent != 2 {
		t.Errorf("totals: spent %d tree %d unspent %d", sor.Spent, sor.Trees[0].Spent, sor.Unspent)
	}
	fb := node(sor, "Fire Bolt")
	if fb.State != "learned" || fb.Level != 6 || fb.Short != "short fire" || fb.Long != "long fire" || fb.ManaNow == nil || fb.ManaNext == nil || *fb.ManaNow >= *fb.ManaNext {
		t.Errorf("fire bolt: %+v", fb)
	}
	if w := node(sor, "Warmth"); w.State != "bonus" || w.ManaNow != nil || w.ManaNext != nil {
		t.Errorf("warmth: %+v", w)
	}
	ball := node(sor, "Fire Ball")
	if !ball.CanAdd || ball.State != "learnable" || len(ball.Prereqs) != 1 || !ball.Prereqs[0].Have || len(ball.Synergy) != 1 || ball.Synergy[0] != "Fire Bolt" {
		t.Errorf("fire ball: %+v", ball)
	}
	if ball.ManaNow != nil {
		t.Error("an unlearned skill has no current mana cost")
	}

	pal := Build(tb, Hero{ClassCode: "pal", ClassName: "Paladin", Level: 10, Unspent: 0, Points: map[int]Points{97: {Base: 1}}}, nil)
	if len(pal.Trees) != 1 || len(pal.Trees[0].Nodes) != 3 || node(pal, "Fire Bolt").ID != 0 {
		t.Fatalf("pal trees: %+v", pal.Trees)
	}
	if s := node(pal, "Smite"); s.CanAdd || s.Why != WhyNoPoints || s.State != "learnable" {
		t.Errorf("smite with no points: %+v", s)
	}
	if c := node(pal, "Charge"); c.State != "locked" || c.Why != "needs character level 24" {
		t.Errorf("charge: %+v", c)
	}
}

func TestCanAddReasons(t *testing.T) {
	tb := fixture()
	by := map[string]*data.Skill{}
	for _, s := range tb.Skills {
		by[strings.ToLower(s.Key)] = s
	}
	cases := []struct {
		skill string
		h     Hero
		ok    bool
		why   string
	}{
		{"Fire Ball", Hero{Level: 30, Unspent: 1}, false, "needs Fire Bolt"},
		{"Fire Ball", Hero{Level: 17, Unspent: 1, Points: map[int]Points{36: {Base: 1}}}, false, "needs character level 18"},
		{"Fire Ball", Hero{Level: 18, Unspent: 0, Points: map[int]Points{36: {Base: 1}}}, false, WhyNoPoints},
		{"Fire Ball", Hero{Level: 18, Unspent: 1, Points: map[int]Points{36: {Bonus: 3}}}, false, "needs Fire Bolt"}, // bonus points do not satisfy a prerequisite (U)
		{"Fire Ball", Hero{Level: 18, Unspent: 1, Points: map[int]Points{36: {Base: 1}}}, true, ""},
		{"Charge", Hero{Level: 40, Unspent: 3, Points: map[int]Points{97: {Base: 1}, 107: {Base: 1}}}, false, WhyMax},
		{"Smite", Hero{Level: 6, Unspent: 1, Points: map[int]Points{97: {Base: 1}}}, true, ""},
	}
	for i, c := range cases {
		ok, why := CanAdd(by[strings.ToLower(c.skill)], c.h, by)
		if ok != c.ok || why != c.why {
			t.Errorf("case %d %s: got %v %q want %v %q", i, c.skill, ok, why, c.ok, c.why)
		}
	}
}

func TestUnavailable(t *testing.T) {
	tb := fixture()
	for _, code := range []string{"", "zzz"} {
		v := Build(tb, Hero{ClassCode: code}, nil)
		if v.Available || len(v.Trees) != 0 || v.Schema != Schema {
			t.Errorf("code %q: %+v", code, v)
		}
	}
}

// Every skill has its own cell, tiles stay inside the board, and every prerequisite line starts and ends on the edge
// midpoint of its two tiles (the page draws these numbers and measures nothing).
func TestLayoutAndLinks(t *testing.T) {
	tb := fixture()
	for _, c := range []struct{ code, name string }{{"sor", "Sorceress"}, {"pal", "Paladin"}} {
		v := Build(tb, Hero{ClassCode: c.code, ClassName: c.name, Level: 30, Unspent: 1, Points: map[int]Points{36: {Base: 1}, 97: {Base: 1}}}, nil)
		for _, tr := range v.Trees {
			cells := map[[2]int]string{}
			byID := map[int]Node{}
			for _, n := range tr.Nodes {
				k := [2]int{n.Row, n.Col}
				if o, dup := cells[k]; dup {
					t.Errorf("%s: %s and %s share cell %v", c.code, o, n.Name, k)
				}
				cells[k] = n.Name
				byID[n.ID] = n
				if n.X < 0 || n.Y < 0 || n.X+n.W > tr.W || n.Y+n.H > tr.H || n.Row < 1 || n.Row > Rows || n.Col < 1 || n.Col > Cols {
					t.Errorf("%s: %s outside the board: %+v", c.code, n.Name, n)
				}
			}
			for _, l := range tr.Links {
				a, b := byID[l.From], byID[l.To]
				mids := func(n Node) [4][2]int { // top, bottom, left, right edge midpoints
					return [4][2]int{{n.X + n.W/2, n.Y}, {n.X + n.W/2, n.Y + n.H}, {n.X, n.Y + n.H/2}, {n.X + n.W, n.Y + n.H/2}}
				}
				in := func(p [2]int, n Node) bool {
					for _, m := range mids(n) {
						if m == p {
							return true
						}
					}
					return false
				}
				if !in([2]int{l.X1, l.Y1}, a) || !in([2]int{l.X2, l.Y2}, b) {
					t.Errorf("%s: link %s -> %s is not edge midpoint to edge midpoint: %+v", c.code, a.Name, b.Name, l)
				}
			}
		}
	}
	v := Build(tb, Hero{ClassCode: "pal", Level: 30, Points: map[int]Points{97: {Base: 1}}}, nil)
	if l := v.Trees[0].Links; len(l) != 2 || !l[0].Have || l[0].Y1 >= l[0].Y2 {
		t.Errorf("links: %+v", l)
	}
}

// Kind comes from the skills.txt flags alone. Flags below are the rows of the real 1.14d skills.txt (V: read from an
// extracted table: Might, Holy Fire, Vigor, Resist Fire aura=1; Warmth, Cold Mastery, Skeleton Mastery passive=1;
// Sacrifice, Zeal, Fire Bolt, Frozen Armor, Raise Skeleton neither).
func TestKindOfRealFlags(t *testing.T) {
	rows := []struct {
		s    data.Skill
		want string
	}{
		{data.Skill{Key: "Might", Class: "pal", Aura: true}, KindAura},
		{data.Skill{Key: "Holy Fire", Class: "pal", Aura: true}, KindAura},
		{data.Skill{Key: "Vigor", Class: "pal", Aura: true}, KindAura},
		{data.Skill{Key: "Resist Fire", Class: "pal", Aura: true}, KindAura},
		{data.Skill{Key: "Sacrifice", Class: "pal"}, KindActive},
		{data.Skill{Key: "Zeal", Class: "pal"}, KindActive},
		{data.Skill{Key: "Fire Bolt", Class: "sor"}, KindActive},
		{data.Skill{Key: "Frozen Armor", Class: "sor"}, KindActive},
		{data.Skill{Key: "Warmth", Class: "sor", Passive: true}, KindPassive},
		{data.Skill{Key: "Cold Mastery", Class: "sor", Passive: true}, KindPassive},
		{data.Skill{Key: "Skeleton Mastery", Class: "nec", Passive: true}, KindPassive},
		{data.Skill{Key: "Raise Skeleton", Class: "nec"}, KindActive},
	}
	for _, r := range rows {
		if got := KindOf(&r.s); got != r.want {
			t.Errorf("%s: kind %q, want %q", r.s.Key, got, r.want)
		}
	}
	// Build carries it onto the node, for the fixture's Sorceress.
	v := Build(fixture(), Hero{ClassCode: "sor", ClassName: "Sorceress", Level: 5}, nil)
	if node(v, "Warmth").Kind != KindPassive || node(v, "Fire Bolt").Kind != KindActive {
		t.Errorf("node kinds: %+v %+v", node(v, "Warmth"), node(v, "Fire Bolt"))
	}
}

// Two classes through the same code: tab names come from charstats keys and the string table, never from the code.
func TestTabNames(t *testing.T) {
	tb := fixture()
	strs := map[string]string{
		"StrSklTabItem15": "+%d to Fire Skills", "StrSklTabItem14": "+%d to Lightning Skills", "StrSklTabItem13": "+%d to Cold Skills",
		"StrSklTabItem6": "+%d to Summoning Skills", "StrSklTabItem9": "+%d to Summoning Skills", "StrSklTabItem5": "+%d to Offensive Auras", "StrSklTabItem4": "+%d to Defensive Auras",
	}
	tb.Text = func(k string) string {
		if v, ok := strs[k]; ok {
			return v
		}
		return k
	}
	tb.TabKeys = TabKeysOf([]*data.CharClass{
		{Code: "sor", StrSkillTab: [3]string{"StrSklTabItem15", "StrSklTabItem14", "StrSklTabItem13"}},
		{Code: "pal", StrSkillTab: [3]string{"StrSklTabItem6", "StrSklTabItem5", "StrSklTabItem4"}},
		{Code: "nec", StrSkillTab: [3]string{"x", "y", "StrSklTabItem9"}},
	})
	sor := Build(tb, Hero{ClassCode: "sor", ClassName: "Sorceress", Level: 20}, nil)
	if sor.Trees[0].Name != "Fire Skills" || sor.Trees[1].Tab != 3 || sor.Trees[1].Name != "Cold Skills" {
		t.Errorf("sor names: %+v", sor.Trees)
	}
	pal := Build(tb, Hero{ClassCode: "pal", ClassName: "Paladin", Level: 20}, nil)
	// Paladin page 1 comes from the override row (the key says Summoning); the other pages keep table names.
	if pal.Trees[0].Name != "Combat Skills" {
		t.Errorf("pal names: %+v", pal.Trees)
	}
	// No keys, an unknown key or text outside the "+%d to X" wording: empty, never the raw key.
	tb.TabKeys = map[string][3]string{"sor": {"nokey", "", "StrSklTabItem14"}}
	sor = Build(tb, Hero{ClassCode: "sor", ClassName: "Sorceress", Level: 20}, nil)
	if sor.Trees[0].Name != "" || sor.Trees[1].Name != "Lightning Skills" {
		t.Errorf("unreadable keys must leave the name empty: %+v", sor.Trees)
	}
	tb.TabKeys = nil
	if Build(tb, Hero{ClassCode: "pal", ClassName: "Paladin", Level: 20}, nil).Trees[0].Name != "" {
		t.Error("no TabKeys, no name")
	}
}

func TestTabOverride(t *testing.T) {
	text := func(k string) string {
		if k == "x" {
			return "+%d to Summoning Skills"
		}
		return k
	}
	keys := map[string][3]string{"pal": {"x", "x", "x"}, "nec": {"x", "x", "x"}, "dru": {"x", "x", "x"}}
	tb := Tables{Text: text, TabKeys: keys}
	if got := tabName(tb, "pal", 1, text); got != "Combat Skills" {
		t.Errorf("pal page 1 must be the override: %q", got)
	}
	for _, c := range [][2]any{{"pal", 2}, {"pal", 3}, {"nec", 3}, {"dru", 1}} {
		if got := tabName(tb, c[0].(string), c[1].(int), text); got != "Summoning Skills" {
			t.Errorf("%v: %q", c, got)
		}
	}
	if err := CheckTabs(keys); err != nil {
		t.Error(err)
	}
	if err := CheckTabs(map[string][3]string{"sor": {}}); err == nil || !strings.Contains(err.Error(), "pal") {
		t.Errorf("unknown class must error naming it: %v", err)
	}
	if checkOverrides([]TabOverride{{"zzz", 1, "n", "s"}}, keys) == nil || checkOverrides([]TabOverride{{"pal", 4, "n", "s"}}, keys) == nil {
		t.Error("bad rows must error")
	}
}
