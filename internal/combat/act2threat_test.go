package combat

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

// Act 2 rows: the runner status is the monstats Run column, not an AI name (card act2threat).
func TestRunsFromRunColumn(t *testing.T) {
	for name, c := range map[string]struct {
		m    *data.Monster
		want bool
	}{
		"panther woman": {&data.Monster{Key: "panthermagic", AI: "PantherWoman", Velocity: 5, Run: 10}, true},
		"claw viper":    {&data.Monster{Key: "clawviper1", AI: "ClawViper", Velocity: 6, Run: 9}, true},
		"zombie":        {&data.Monster{Key: "zombie1", AI: "Zombie", Run: 3}, true},
		"fallen":        {&data.Monster{Key: "fallen1", AI: "Fallen", Velocity: 5}, false},
		"flyer":         {&data.Monster{Key: "vulture1", AI: "Vulture", Flying: true}, true},
	} {
		if got := Runs(c.m); got != c.want {
			t.Errorf("%s: Runs %v", name, got)
		}
	}
}

// A vampire row lists no damage in monstats: the fireball and meteor records give the peak, in points.
func TestShooterPeakRecords(t *testing.T) {
	missiles := map[string]*data.Missile{"vampirefireball": {Name: "vampirefireball", MaxDamage: 0}, "potion": {Name: "potion", MaxDamage: 24}}
	skills := map[string]*data.Skill{"vampirefireball": {Key: "vampirefireball", FiresMissile: true, EMax: 90, EType: "fire"},
		"unholybolt": {Key: "unholybolt", FiresMissile: true, MaxDam: 40}, "blink": {Key: "blink", MaxDam: 999}}
	mf := func(n string) *data.Missile { return missiles[strings.ToLower(n)] }
	sf := func(n string) *data.Skill { return skills[strings.ToLower(n)] }

	vamp := &data.Monster{Key: "vampire1", Ranged: true, Missiles: []string{"vampirefireball"}, SkillNames: []string{"vampirefireball", "blink"}}
	phys, elem, err := ShooterPeakRecords(mf, sf, vamp)
	if err != nil || phys != 0 || elem != 90 {
		t.Fatalf("vampire %d %d %v", phys, elem, err)
	}
	pot := &data.Monster{Key: "pot", Ranged: true, Missiles: []string{"potion"}, SkillNames: []string{"unholybolt"}}
	if phys, elem, err = ShooterPeakRecords(mf, sf, pot); err != nil || phys != 40 || elem != 0 {
		t.Fatalf("pot %d %d %v", phys, elem, err)
	}
	if _, _, err = ShooterPeakRecords(mf, sf, &data.Monster{Key: "odd", Missiles: []string{"nope"}}); err == nil || !strings.Contains(err.Error(), `"odd"`) {
		t.Fatalf("unknown row must name the monster: %v", err)
	}
}

// ShooterPeakPct reads the percent columns and the records; an Andariel-like row keeps its column result; the
// peak depends on the monster and difficulty only, so it is the same for every build.
func TestShooterPeakPctWithRecords(t *testing.T) {
	db := pctDB()
	m := &data.Monster{Key: "mage", Ranged: true, Level: [3]int{12, 12, 12}}
	m.A1Max = [3]int{100, 100, 100}
	if p, u := ShooterPeakPct(db, m, d2.Normal); p != 8 || u {
		t.Fatalf("columns: %d %v", p, u)
	}
	if p, _ := ShooterPeakPct(db, m, d2.Hell); p != 15 {
		t.Fatalf("hell %d", p)
	}
}
