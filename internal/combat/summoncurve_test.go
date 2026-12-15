package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// Card kolbotskills: the wanted Raise Skeleton and Raise Skeletal Mage count follows the game's step curve (one per level
// below 4, then level/3 + 2; S: Kolbot SkillData.js:402 and 480) instead of one per level up to a guessed cap. Two
// Necromancer builds carry it; the Druid's groups and a Necromancer revive row keep one per level.
func TestWishForStep3(t *testing.T) {
	for _, tc := range []struct{ level, max, want int }{
		{1, 12, 1}, {3, 12, 3}, {4, 12, 3}, {5, 12, 3}, {6, 12, 4}, {9, 12, 5}, {20, 12, 8}, {30, 12, 12}, {45, 12, 12}, {8, 4, 4},
	} {
		if got := wishFor("step3", tc.level, tc.max); got != tc.want {
			t.Errorf("step3 level %d max %d: %d, want %d", tc.level, tc.max, got, tc.want)
		}
	}
	for _, tc := range []struct{ level, max, want int }{{1, 5, 1}, {9, 5, 5}, {20, 12, 12}} {
		if got := wishFor("", tc.level, tc.max); got != tc.want {
			t.Errorf("linear level %d max %d: %d, want %d", tc.level, tc.max, got, tc.want)
		}
	}
}

func TestNecroSkeletonRowsUseTheStepCurve(t *testing.T) {
	for _, build := range []Build{"", "summoner"} {
		pr, err := LookupProfile(d2.Necromancer, build)
		if err != nil {
			t.Fatal(err)
		}
		seen := 0
		for _, r := range pr.Necro.Summons {
			switch r.Kind {
			case "skeleton", "mage":
				seen++
				if r.Curve != "step3" {
					t.Errorf("%s: %s row has curve %q, want step3", pr.ProfileID(), r.Name, r.Curve)
				}
				if got := wantMinions(r, 20); got > 8 {
					t.Errorf("%s: %s wants %d at skill level 20, the game holds 8", pr.ProfileID(), r.Name, got)
				}
			case "revive":
				if r.Curve != "" {
					t.Errorf("%s: revive row has curve %q", pr.ProfileID(), r.Curve)
				}
			}
		}
		if seen != 2 {
			t.Errorf("%s: %d skeleton and mage rows, want 2", pr.ProfileID(), seen)
		}
	}
	dr, err := LookupProfile(d2.Druid, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range dr.Minions.Groups {
		if g.Curve != "" {
			t.Errorf("druid group %s has curve %q", g.Name, g.Curve)
		}
	}
}

func TestUnknownCurveIsRefused(t *testing.T) {
	if validCurve("step4") || !validCurve("step3") || !validCurve("") {
		t.Fatal("validCurve wrong")
	}
	err := validateMinions([]Profile{{Class: "druid", Minions: &MinionParams{Groups: []MinionGroup{{Name: "x", Skills: []string{"Raven"}, Max: 5, Curve: "step4", Source: "U x"}}}}})
	if err == nil {
		t.Fatal("unknown curve accepted")
	}
}

// Card necrocaps2: each necromancer summon cap is the game's petmax at the hard-point cap (V: skills.txt lines 72, 82, 97:
// Raise Skeleton and Raise Skeletal Mage 2+lvl/3, Revive lvl, level 30 = hard 20 + 10 gear, an owner decision of 2026-12-15 and not a Skills.txt field), read once into the profile. Both necromancer
// builds carry it; a non-necromancer profile has no necro block to carry a stale cap.
func TestNecroSummonCapsAreSkillsTxt(t *testing.T) {
	want := map[string]int{"skeleton": wishFor("step3", 30, 99), "mage": wishFor("step3", 30, 99), "revive": 30}
	for _, build := range []Build{"", "summoner"} {
		pr, err := LookupProfile(d2.Necromancer, build)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range pr.Necro.Summons {
			if r.Max != want[r.Kind] {
				t.Errorf("%s: %s max %d, want %d", pr.ProfileID(), r.Name, r.Max, want[r.Kind])
			}
			if r.Source[0] != 'V' {
				t.Errorf("%s: %s source %q is not V", pr.ProfileID(), r.Name, r.Source)
			}
		}
	}
	dr, err := LookupProfile(d2.Druid, "")
	if err != nil {
		t.Fatal(err)
	}
	if dr.Necro != nil {
		t.Errorf("druid profile has a necro block")
	}
}
