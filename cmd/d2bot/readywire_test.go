package main

import (
	"testing"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/watch"
)

func TestFillSheetStats(t *testing.T) {
	cases := []struct {
		name  string
		sh    bot.HeroSheet
		stam  bool
		maxSt int
		ar    bool
	}{
		{"sorceress with", bot.HeroSheet{Stamina: 90, MaxStamina: 120, HasStamina: true, AttackRating: 19, HasAttackRating: true}, true, 120, true},
		{"sorceress without", bot.HeroSheet{HasAttrs: true, Str: 10}, false, 0, false},
		{"paladin with", bot.HeroSheet{Stamina: 200, MaxStamina: 200, HasStamina: true, AttackRating: 350, HasAttackRating: true}, true, 200, true},
		{"paladin without", bot.HeroSheet{HasDefense: true, Defense: 5}, false, 0, false},
		{"stamina only", bot.HeroSheet{Stamina: 1, MaxStamina: 2, HasStamina: true}, true, 2, false},
	}
	for _, c := range cases {
		var s watch.HeroStats
		fillSheetStats(&s, c.sh)
		if (s.Stamina != nil) != c.stam || (s.MaxStamina != nil) != c.stam {
			t.Fatalf("%s: stamina presence %v/%v, want %v", c.name, s.Stamina != nil, s.MaxStamina != nil, c.stam)
		}
		if c.stam && (*s.Stamina != c.sh.Stamina || *s.MaxStamina != c.maxSt) {
			t.Fatalf("%s: stamina %d/%d", c.name, *s.Stamina, *s.MaxStamina)
		}
		if (s.AttackRating != nil) != c.ar || (c.ar && *s.AttackRating != c.sh.AttackRating) {
			t.Fatalf("%s: attack rating %v", c.name, s.AttackRating)
		}
	}
}
