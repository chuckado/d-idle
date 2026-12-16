package boss

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// Card stageretreat: no row retreat while the boss is nearly dead (seed 6102 retreated at her 12 and 1 percent with the hero at 37).
func TestNoRetreatFromNearlyDeadBoss(t *testing.T) {
	for _, h := range []struct {
		class string
		melee bool
	}{{"paladin", true}, {"sorceress", false}, {"necromancer", false}} {
		e, ok, _ := pickEncounter(NameAndariel, Hero{Class: h.class, Melee: h.melee})
		if !ok || e.NoRetreatBossPct <= 0 {
			t.Fatalf("%s: row missing or noRetreatBossPct unset: %+v", h.class, e)
		}
		for _, c := range []struct {
			boss, hero int
			maxLife    int
			want       bool
		}{
			{12, 37, 100, true},
			{1, 37, 100, true},
			{92, 37, 100, false}, // the RED readings: a healthy boss still retreats
			{100, 37, 100, false},
			{12, e.ChickenPct - 1, 100, false}, // the hero is about to die: the script's lines and the retreat decide
			{12, 37, 0, false},                 // boss never seen
		} {
			r := &runner{}
			r.st.Last = Mon{Mode: 1, MaxLife: c.maxLife, LifePct: c.boss}
			if got := r.bossNearlyDead(&e, c.hero); got != c.want {
				t.Errorf("%s boss %d%% hero %d%% max %d: %v, want %v", h.class, c.boss, c.hero, c.maxLife, got, c.want)
			}
		}
	}
}

func TestNoRetreatBossPctValidation(t *testing.T) {
	e, _, _ := pickEncounter(NameAndariel, Hero{Class: "paladin", Melee: true})
	e.NoRetreatBossPct = 101
	if err := e.Validate(); err == nil || !strings.Contains(err.Error(), "noRetreatBossPct") {
		t.Fatalf("want a range error, have %v", err)
	}
}

// The hero's life is logged per phase before the first hit.
func TestPhaseLifeLogBeforeFirstHit(t *testing.T) {
	for _, h := range []struct {
		name      string
		life, dps int
		melee     bool
	}{{"paladin", 250, 5, true}, {"sorceress", 170, 3, false}} {
		t.Run(h.name, func(t *testing.T) {
			var lines []string
			d := newDuel(h.life, 45, h.dps, h.melee)
			s := andariel()
			s.Kite = nil
			Run(context.Background(), s, d.fake, d, Opts{RetreatForce: true, Log: func(msg string, kv ...any) { lines = append(lines, msg+" "+fmt.Sprint(kv...)) }})
			got := strings.Join(lines, "\n")
			if !strings.Contains(got, "boss phase") || !strings.Contains(got, "heroLife") {
				t.Fatalf("no phase life line: %q", got)
			}
		})
	}
}
