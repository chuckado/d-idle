package bot

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

func TestSheetOf(t *testing.T) {
	// nothing read: every value absent, never a zero shown as a value
	h := sheetOf(&d2.Player{}, nil)
	if h.HasAttrs || h.HasDefense || h.HasDamage {
		t.Fatalf("empty player: %+v", h)
	}
	p := &d2.Player{Strength: 38, Dexterity: 25, Vitality: 30, Energy: 20, Stats: d2.Stats{31: 214, 21: 4, 22: 9}}
	h = sheetOf(p, nil)
	if !h.HasAttrs || h.Str != 38 || h.Energy != 20 || !h.HasDefense || h.Defense != 214 || !h.HasDamage || h.DmgMin != 4 || h.DmgMax != 9 {
		t.Fatalf("full player: %+v", h)
	}
	// a stat list with max damage 0 carries no damage
	if sheetOf(&d2.Player{Stats: d2.Stats{21: 0, 22: 0}}, nil).HasDamage {
		t.Fatal("zero damage reported")
	}
}

// fake charstats factors: Sorceress and Paladin differ, as in charstats ToHitFactor.
func fakeFactor(class int) (int, bool) {
	f, ok := map[int]int{int(d2.Sorceress): 2, int(d2.Paladin): 5}[class]
	return f, ok
}

func TestSheetStaminaAR(t *testing.T) {
	for name, c := range map[string]struct {
		p    *d2.Player
		want int
	}{
		// 25 + (30-7)*2 = 71
		"sorceress": {&d2.Player{Class: d2.Sorceress, Dexterity: 30, Stats: d2.Stats{10: 90 << 8, 11: 100 << 8, 19: 25}}, 71},
		// (120 + (50-7)*5) = 335, +20 percent = 402
		"paladin": {&d2.Player{Class: d2.Paladin, Dexterity: 50, Stats: d2.Stats{10: 150 << 8, 11: 160 << 8, 19: 120, 119: 20}}, 402},
	} {
		p := c.p
		p.Stamina, p.MaxStamina = p.Stats.Fixed(d2.StatStamina), p.Stats.Fixed(d2.StatMaxStamina)
		h := sheetOf(p, fakeFactor)
		if !h.HasStamina || h.MaxStamina != p.Stats.Fixed(11) || !h.HasAttackRating || h.AttackRating != c.want {
			t.Fatalf("%s: %+v want AR %d", name, h, c.want)
		}
	}
	// stat 19 absent: no AR even with stat 119
	if h := sheetOf(&d2.Player{Class: d2.Paladin, Dexterity: 50, Stats: d2.Stats{119: 20}}, fakeFactor); h.HasAttackRating || h.AttackRatingErr != nil {
		t.Fatalf("absent 19: %+v", h)
	}
	// unknown class errors naming it, no fallback
	h := sheetOf(&d2.Player{Class: d2.Necromancer, Dexterity: 30, Stats: d2.Stats{19: 25}}, fakeFactor)
	if h.HasAttackRating || h.AttackRatingErr == nil || !strings.Contains(h.AttackRatingErr.Error(), "Necromancer") {
		t.Fatalf("unknown class: %+v", h)
	}
	// no factor source at all (catalog without the extension): absent, with the error
	if h := sheetOf(&d2.Player{Class: d2.Paladin, Stats: d2.Stats{19: 25}}, nil); h.HasAttackRating || h.AttackRatingErr == nil {
		t.Fatalf("nil factor: %+v", h)
	}
	if h := sheetOf(&d2.Player{}, nil); h.HasStamina || h.HasAttackRating {
		t.Fatalf("absent stats shown: %+v", h)
	}
}

func TestCatalogToHitFactor(t *testing.T) {
	cat := NewDataCatalog(&data.DB{Classes: []*data.CharClass{{Name: "Amazon", ToHitFactor: 5}, {Name: "Sorceress", ToHitFactor: 2}}})
	tf, ok := cat.(ToHitFactorer)
	if !ok {
		t.Fatal("dataCatalog does not implement ToHitFactorer")
	}
	if f, ok := tf.ToHitFactor(int(d2.Sorceress)); !ok || f != 2 {
		t.Fatalf("sorceress: %d %v", f, ok)
	}
	for _, c := range []int{-1, 2, 99} {
		if _, ok := tf.ToHitFactor(c); ok {
			t.Fatalf("class %d reported ok", c)
		}
	}
	if _, ok := NewDataCatalog(nil).(ToHitFactorer).ToHitFactor(0); ok {
		t.Fatal("nil db reported ok")
	}
}
