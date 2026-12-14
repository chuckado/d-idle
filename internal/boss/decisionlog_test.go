package boss

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// Card andlog: every stage retreat and potion abort writes one `boss decision` line with both life percentages and the potion
// counts. Two builds (Paladin-shaped and Sorceress-shaped hero).
func TestBossDecisionLines(t *testing.T) {
	for _, h := range []struct {
		name      string
		life, dps int
		melee     bool
	}{{"paladin", 250, 5, true}, {"sorceress", 170, 3, false}} {
		t.Run(h.name, func(t *testing.T) {
			var lines []string
			o := Opts{RetreatForce: true, Log: func(msg string, kv ...any) { lines = append(lines, msg+" "+fmt.Sprint(kv...)) }}
			d := newDuel(h.life, 45, h.dps, h.melee)
			s := andariel()
			s.Kite = nil
			Run(context.Background(), s, d.fake, d, o)
			got := strings.Join(lines, "\n")
			for _, w := range []string{"boss decision", "kind retreat", "bossLife", "heroLife", "potions", "antidotes"} {
				if !strings.Contains(got, strings.ReplaceAll(w, " ", "")) && !strings.Contains(got, w) {
					t.Errorf("no %q in %q", w, got)
				}
			}
		})
		t.Run(h.name+" abort", func(t *testing.T) {
			var lines []string
			d := newDuel(h.life, 45, h.dps, h.melee)
			d.potions = 0
			d.area = 1 // not in the arena: the approach checks the kit
			s := andariel()
			s.MinPotions = 3
			_, err := Run(context.Background(), s, d.fake, d, Opts{Log: func(msg string, kv ...any) { lines = append(lines, msg+" "+fmt.Sprint(kv...)) }})
			if err == nil || len(lines) != 1 || !strings.Contains(lines[0], "abort") || !strings.Contains(lines[0], "potions 0 < need") {
				t.Fatalf("err %v lines %v", err, lines)
			}
		})
	}
}
