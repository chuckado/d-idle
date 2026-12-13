package agency

import (
	"testing"

	"d2lod-bot/internal/data"
)

// TestSkillCapPerLevel: the pth point needs clvl >= reqlevel + p - 1 (game.exe, V run decomp71), for a Paladin skill
// and a Sorceress skill, in both Validate (a whole allocation) and CanAdd (one more point).
func TestSkillCapPerLevel(t *testing.T) {
	r := Rules{Skills: map[string]data.Skill{
		"Blessed Hammer": {ReqLevel: 18},
		"Fire Ball":      {ReqLevel: 18},
	}}
	for _, c := range []struct {
		skill     string
		pts, clvl int
		ok        bool
	}{
		{"Blessed Hammer", 1, 18, true}, {"Blessed Hammer", 2, 18, false}, {"Blessed Hammer", 2, 19, true},
		{"Fire Ball", 9, 25, false}, {"Fire Ball", 9, 26, true},
	} {
		a := Allocation{Clvl: c.clvl, QuestSkillPts: 12, Skills: map[string]int{c.skill: c.pts}}
		bad := false
		for _, p := range Validate(a, r) {
			bad = bad || p.Code == "req_level"
		}
		if bad == c.ok {
			t.Errorf("Validate %s %d points at clvl %d: req_level problem %v, want ok=%v", c.skill, c.pts, c.clvl, bad, c.ok)
		}
		before := Allocation{Clvl: c.clvl, QuestSkillPts: 12, Skills: map[string]int{c.skill: c.pts - 1}}
		if ok, why := CanAdd(before, r, c.skill); ok != c.ok {
			t.Errorf("CanAdd %s point %d at clvl %d: %v %q, want %v", c.skill, c.pts, c.clvl, ok, why, c.ok)
		}
	}
}
