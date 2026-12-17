package bot

import (
	"fmt"

	"d2lod-bot/internal/d2"
)

// HeroSheet is what the character screen shows beside the resistances: the four attributes and, when the stat list
// carries them, defence and the damage range. A value the snapshot does not hold is reported absent (Has* false), never
// as a zero.
type HeroSheet struct {
	Str, Dex, Vit, Energy int
	HasAttrs              bool
	Defense               int
	HasDefense            bool
	DmgMin, DmgMax        int
	HasDamage             bool
	Stamina, MaxStamina   int
	HasStamina            bool
	AttackRating          int
	HasAttackRating       bool
	// AttackRatingErr is set when stat 19 is present but the dex factor of the class is unknown (no silent fallback);
	// HasAttackRating is then false.
	AttackRatingErr error
}

// ToHitFactorer is the optional Catalog extension that exposes charstats ToHitFactor (data.CharClass.ToHitFactor) by
// class id. The data column exists; the dataCatalog adapter (catalog.go) does not forward it yet, so until it does the
// sheet shows no Attack Rating (absent, not guessed).
type ToHitFactorer interface {
	ToHitFactor(class int) (int, bool)
}

const (
	statToHitPct = 119 // item_tohit_percent, S (d2-sme 2026-12-16)
	dexBase      = 7   // the "-7" of the dex share, as internal/power/hero.go uses it; U against the screen
)

// attackRating derives the screen value: (stat 19 + (dex-7)*factor) * (100+stat 119)/100. Each part is U against the
// Hero screen (card herostatar): that stat 19 excludes the dex share, the dex-7 base, and the ORDER (dex share first,
// then the percent). The factor comes from charstats, never a literal; an unknown class is an error naming it.
func attackRating(p *d2.Player, factor func(class int) (int, bool)) (int, error) {
	f, ok := 0, false
	if factor != nil {
		f, ok = factor(int(p.Class))
	}
	if !ok {
		return 0, fmt.Errorf("attack rating: no to-hit factor for class %v", p.Class)
	}
	ar := int(p.Stats.Get(statToHit)) + (p.Dexterity-dexBase)*f
	if p.Stats.Has(statToHitPct) {
		ar = ar * (100 + int(p.Stats.Get(statToHitPct))) / 100
	}
	return ar, nil
}

// statToHit is stat 19 (to-hit), the id internal/power/hero.go reads; V by code, not a screen comparison.
const statToHit = 19

// Sheet reads the hero's sheet from the newest snapshot; ok is false until the first in-game snapshot.
// Attributes: V live as the player's own fields (the stat vector ids 0 to 3, internal/d2/stats.go); whether they include
// gear is U per backend. Defence: stat 31, U live. Damage: stats 21 and 22 (S: combat/melee.go), a stat of items and
// skills, not the weapon's base damage; present only when the vector holds a maximum above zero.
func (r *Runner) Sheet() (HeroSheet, bool) {
	s := r.latest()
	if s == nil {
		return HeroSheet{}, false
	}
	var factor func(int) (int, bool)
	if tf, ok := r.d.Catalog.(ToHitFactorer); ok {
		factor = tf.ToHitFactor
	}
	return sheetOf(s.Player, factor), true
}

func sheetOf(p *d2.Player, factor func(class int) (int, bool)) HeroSheet {
	h := HeroSheet{Str: p.Strength, Dex: p.Dexterity, Vit: p.Vitality, Energy: p.Energy}
	h.HasAttrs = p.Strength > 0 || p.Dexterity > 0 || p.Vitality > 0 || p.Energy > 0
	if p.Stats.Has(d2.StatArmorClass) {
		h.Defense, h.HasDefense = int(p.Stats.Get(d2.StatArmorClass)), true
	}
	if mx := int(p.Stats.Get(22)); mx > 0 && p.Stats.Has(22) {
		h.DmgMin, h.DmgMax, h.HasDamage = int(p.Stats.Get(21)), mx, true
	}
	// Stamina: stats 10 and 11, 24.8 fixed point (V by code: d2.Player reads them through Stats.Fixed; the live screen
	// value is U). Present only when the vector holds a maximum above zero.
	if p.Stats.Has(d2.StatMaxStamina) && p.MaxStamina > 0 {
		h.Stamina, h.MaxStamina, h.HasStamina = p.Stamina, p.MaxStamina, true
	}
	if p.Stats.Has(statToHit) {
		if ar, err := attackRating(p, factor); err != nil {
			h.AttackRatingErr = err
		} else {
			h.AttackRating, h.HasAttackRating = ar, true
		}
	}
	// NOT read, U: the second Damage row (secondary damage, stats 23/24?) and the second Attack Rating row. No field
	// is added until d2-sme or decomp names the ids; the stat vector may not carry them at all.
	return h
}
