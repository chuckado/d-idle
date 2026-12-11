package plandata_test

import (
	"testing"

	"d2lod-bot/internal/leveler"
)

// guidefix-ama-ass (user decision 2026-11-30, docs/research/guides-amazon-assassin-2026-11-30.md): only the
// consensus changes: no Energy in the bow table (A2), Burst of Speed (Quickness) at 5 points by clvl 11 (S1).

func skillPoints(t *testing.T, name, skill string, upToClvl int) int {
	t.Helper()
	b, err := leveler.LoadBuild(name, "")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, r := range b.Rows {
		if r.Clvl > upToClvl {
			break
		}
		for _, s := range r.Skills {
			if s.Skill == skill {
				n += s.Points
			}
		}
	}
	return n
}

func TestAmazonBowNoEnergy(t *testing.T) {
	b, err := leveler.LoadBuild("amazon_bow_normal30", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range b.Rows {
		if r.Attr[3] != 0 {
			t.Errorf("clvl %d buys %d Energy", r.Clvl, r.Attr[3])
		}
		sum := 0
		for _, a := range r.Attr {
			sum += a
		}
		if sum != 5 {
			t.Errorf("clvl %d spends %d stat points, want 5", r.Clvl, sum)
		}
		if r.Clvl >= 14 && r.Clvl <= 16 && r.Attr[2] != 5 {
			t.Errorf("clvl %d vitality %d, want 5", r.Clvl, r.Attr[2])
		}
	}
}

func TestAssassinBurstOfSpeedFivePointsBy11(t *testing.T) {
	const tbl = "assassin_fireblast_normal30"
	if got := skillPoints(t, tbl, "Quickness", 6); got != 1 {
		t.Errorf("Quickness at clvl 6: %d, want 1", got)
	}
	if got := skillPoints(t, tbl, "Quickness", 11); got != 5 {
		t.Errorf("Quickness by clvl 11: %d, want 5", got)
	}
	if got := skillPoints(t, tbl, "Quickness", 30); got != 5 {
		t.Errorf("Quickness by clvl 30: %d, want 5", got)
	}
	if got := skillPoints(t, tbl, "Fire Trauma", 11); got != 5 {
		t.Errorf("Fire Blast by clvl 11: %d, want 5", got)
	}
	// reqlevel 12 and the game.exe per-skill cap (clvl >= reqlevel + points held, decomp71 V) allow 19 at clvl 30; the
	// twentieth point of the old guide is not buyable, so clvl 30 puts it into Fire Trauma (8).
	if got := skillPoints(t, tbl, "Wake of Fire Sentry", 30); got != 19 {
		t.Errorf("Wake of Fire by clvl 30: %d, want 19", got)
	}
}

// Untouched: the javelin Amazon and the Sorceress tables keep their shape.
func TestGuidefixLeavesOtherTables(t *testing.T) {
	if got := skillPoints(t, "amazon_javelin_normal30", "Lightning Bolt", 30); got < 15 {
		t.Errorf("javelin Lightning Bolt %d, table must be unchanged", got)
	}
	if got := skillPoints(t, "sorceress_normal30", "Blizzard", 30); got == 0 {
		t.Errorf("sorceress_normal30 lost Blizzard")
	}
}
