package scenario

import (
	_ "embed"
	"errors"
	"testing"

	"d2lod-bot/internal/buildlint"
	"d2lod-bot/internal/gear"
	"d2lod-bot/internal/gear/geartest"
)

//go:embed testdata/tier_attack_allowlist.json
var tierAttackAllow []byte

// Every shipped tier of every class can cast its build's main attack; the known violations are allowlisted with a reason
// (same mechanism as buildlint), so a NEW one fails and a fixed one must leave the list.
func TestTierMainAttackCastable(t *testing.T) {
	geartest.Need(t)
	allow, err := buildlint.ParseAllow(tierAttackAllow)
	if err != nil {
		t.Fatal(err)
	}
	var vs []buildlint.Violation
	for _, class := range []string{"Amazon", "Barbarian", "Necromancer", "Paladin", "Sorceress"} {
		f, err := LoadGearTierFile(class)
		if err != nil {
			t.Fatal(err)
		}
		for tier := range f.Tiers {
			if err := CheckTierMainAttack(class, tier); err != nil {
				if errors.Is(err, ErrNoMainAttack) {
					continue
				}
				if !errors.Is(err, ErrTierCannotCast) {
					t.Fatalf("%s/%s: %v", class, tier, err)
				}
				skill := err.Error()
				vs = append(vs, buildlint.Violation{Build: class + "/" + tier, Rule: "K1", Key: mainSkill(t, class, tier), Detail: skill})
			}
		}
	}
	fresh, stale := buildlint.Filter(vs, allow)
	for _, v := range fresh {
		t.Errorf("new violation: %s", v.Detail)
	}
	for _, a := range stale {
		t.Errorf("stale allowlist entry %s %s %s: the kit no longer breaks it, remove the entry", a.Build, a.Rule, a.Key)
	}
}

func mainSkill(t *testing.T, class, tier string) string {
	t.Helper()
	tr, _, err := ResolveGearTier(class+"/"+tier, class)
	if err != nil {
		t.Fatal(err)
	}
	m, err := gear.MainAttackAt(gear.DefaultBuild(class), tr.Clvl)
	if err != nil {
		t.Fatal(err)
	}
	return m.Skill
}

// A Barbarian kit with a shield or one weapon under a two-hand main attack is a named error; two one-handers pass; the
// Sorceress kits (not dual wield) are unaffected.
func TestCheckTierMainAttackNamedError(t *testing.T) {
	geartest.Need(t)
	for _, tier := range []string{"T24", "T30"} {
		err := CheckTierMainAttack("Barbarian", tier)
		if !errors.Is(err, ErrTierCannotCast) {
			t.Errorf("Barbarian/%s: %v, want ErrTierCannotCast", tier, err)
		}
	}
	for _, tier := range []string{"T14", "T18"} { // not a dual-wield class: unaffected
		if err := CheckTierMainAttack("Amazon", tier); err != nil && !errors.Is(err, ErrNoMainAttack) {
			t.Errorf("Amazon/%s: %v", tier, err)
		}
	}
	if err := CheckTierMainAttack("Sorceress", "T18"); !errors.Is(err, ErrNoMainAttack) {
		t.Errorf("Sorceress/T18: %v, want ErrNoMainAttack (no default build)", err)
	}
	if err := CheckTierMainAttack("Druid", "T18"); err == nil {
		t.Error("an unknown class must be an error")
	}
}
