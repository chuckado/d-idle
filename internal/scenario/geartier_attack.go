package scenario

import (
	"errors"
	"fmt"

	"d2lod-bot/internal/gear"
)

// ErrTierCannotCast is wrapped by CheckTierMainAttack: the tier's weapons cannot cast the build's main attack at the
// tier's level (a Barbarian kit with a shield under Double Swing or Frenzy, V run decomp80: the game refuses it and swings
// plain Attack). The rule is the gear tables' (skills.txt itypea/itypeb), no skill or class lives in Go.
var ErrTierCannotCast = errors.New("gear tier cannot cast its main attack")

// ErrNoMainAttack is wrapped when the class has no default build, so there is no main attack to check (not a violation).
var ErrNoMainAttack = errors.New("no main attack to check")

// CheckTierMainAttack checks the right and left hand of class/tier against the main attack of the class's default build at
// the tier's clvl. Item types only (no ammo: tiers carry no quantities). Needs the gear tables.
func CheckTierMainAttack(class, tier string) error {
	t, label, err := ResolveGearTier(class+"/"+tier, class)
	if err != nil {
		return err
	}
	build := gear.DefaultBuild(class)
	if build == "" {
		return fmt.Errorf("gear tier %s: class %q has no default build to read the main attack from: %w", label, class, ErrNoMainAttack)
	}
	m, err := gear.MainAttackAt(build, t.Clvl)
	if err != nil {
		return fmt.Errorf("gear tier %s: %w", label, err)
	}
	var e gear.Equipped
	for _, it := range t.Items {
		switch it.Slot {
		case "rhand":
			e.Weapon = it.Code
		case "lhand":
			e.Offhand = it.Code
		}
	}
	if ok, why := gear.SkillHandsOK(m.Skill, e); !ok {
		return fmt.Errorf("%w: %s at clvl %d (%s): %s", ErrTierCannotCast, label, t.Clvl, m.Skill, why)
	}
	return nil
}
