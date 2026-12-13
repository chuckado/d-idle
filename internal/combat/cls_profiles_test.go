package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// Card cls1: the stance of a melee build is its own data. The War Cry Barbarian stands in the pack (the nova needs the
// monsters on top of the hero, S docs/probes/sme-other-classes-review-2026-11-27.md Barbarian change 3), the Frenzy
// Barbarian keeps the single-target numbers; the Druid's two builds lead with different schools at the same level.
func TestBuildsOfOneClassCarryTheirOwnStance(t *testing.T) {
	war, frenzy := ProfileFor(d2.Barbarian, "warcry"), ProfileFor(d2.Barbarian, "frenzy")
	if war == nil || frenzy == nil || war.Melee == nil || frenzy.Melee == nil {
		t.Fatal("barbarian warcry and frenzy profiles need a melee block")
	}
	if war.Melee.Surround <= frenzy.Melee.Surround || war.Melee.SurroundLifePct >= frenzy.Melee.SurroundLifePct {
		t.Errorf("warcry backs out of a surround at %d monsters under %d%% life, frenzy at %d under %d%%: the nova build must hold longer",
			war.Melee.Surround, war.Melee.SurroundLifePct, frenzy.Melee.Surround, frenzy.Melee.SurroundLifePct)
	}
	all := func(string) bool { return true }
	fire, tornado := ProfileFor(d2.Druid, "fire"), ProfileFor(d2.Druid, "tornado")
	if fire == nil || tornado == nil {
		t.Fatal("druid fire and tornado profiles are missing")
	}
	if fire.Melee != nil || tornado.Melee != nil {
		t.Error("a druid caster profile carries a melee block")
	}
	f, w := fire.AttackNames(24, all), tornado.AttackNames(24, all)
	if len(f) == 0 || len(w) == 0 || f[0] == w[0] {
		t.Errorf("druid builds lead with the same attack at clvl 24: fire %v, tornado %v", f, w)
	}
}

// 0.1.9 Barbarian default: Bash alone until clvl 11, Double Swing from 12 once learned, Frenzy from 24 once learned. The
// Sorceress and the Paladin keep their own lists (build flexibility: two classes).
func TestBarbarianDefaultAttackBands(t *testing.T) {
	has := func(names ...string) func(string) bool {
		return func(n string) bool {
			for _, x := range names {
				if x == n {
					return true
				}
			}
			return false
		}
	}
	b := ProfileFor(d2.Barbarian, BuildBlizzard)
	if o := b.AttackNames(11, has("Bash", "Double Swing")); len(o) == 0 || o[0] != "Bash" {
		t.Errorf("barbarian clvl 11: %v, want Bash first", o)
	}
	for _, n := range b.AttackNames(11, has("Bash", "Double Swing")) {
		if n == "Double Swing" {
			t.Errorf("barbarian clvl 11 ranks Double Swing: %v", b.AttackNames(11, has("Bash", "Double Swing")))
		}
	}
	if o := b.AttackNames(17, has("Bash", "Double Swing")); len(o) == 0 || o[0] != "Bash" {
		t.Errorf("barbarian clvl 17: %v, want Bash first (the shield kit cannot cast Double Swing)", o)
	}
	if o := b.AttackNames(18, has("Bash", "Double Swing")); len(o) == 0 || o[0] != "Double Swing" {
		t.Errorf("barbarian clvl 18: %v, want Double Swing first", o)
	}
	if o := ProfileFor(d2.Sorceress, BuildBlizzard).AttackNames(18, has("Bash", "Double Swing")); len(o) != 0 && (o[0] == "Double Swing") {
		t.Errorf("sorceress ranks Double Swing: %v", o)
	}
	if o := b.AttackNames(24, has("Bash", "Double Swing", "Frenzy")); len(o) == 0 || o[0] != "Frenzy" {
		t.Errorf("barbarian clvl 24: %v, want Frenzy first", o)
	}
	if o := b.AttackNames(24, has("Bash", "Double Swing")); len(o) == 0 || o[0] != "Double Swing" {
		t.Errorf("barbarian clvl 24 without Frenzy: %v, want Double Swing first", o)
	}
	if o := ProfileFor(d2.Sorceress, BuildBlizzard).AttackNames(30, has("Blizzard")); len(o) == 0 || o[0] != "Blizzard" {
		t.Errorf("sorceress %v", o)
	}
	if o := ProfileFor(d2.Paladin, BuildBlizzard); o == nil || o.Class != "paladin" {
		t.Errorf("paladin profile %v", o)
	}
}
