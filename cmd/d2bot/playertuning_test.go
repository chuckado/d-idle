package main

import (
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/bot"
)

// TASK-183: the player preset reaches the tuning only with the ladder on, and a key the config sets wins.
func TestPlayerTuningPreset(t *testing.T) {
	for _, class := range []string{"optimal", "relaxed"} {
		cfg := bot.Config{Profile: class}
		off, _, err := withPlayerTuning(cfg, ladderOptions{}).BuildTuning()
		if err != nil {
			t.Fatal(err)
		}
		if off.Resource.RecoveryEndOnKit != 0 {
			t.Fatalf("%s: gate/soak defaults changed without the ladder: %+v", class, off.Resource)
		}
		cfg.Tuning = map[string]float64{"resource.recoveryStallMin": 15}
		on, _, err := withPlayerTuning(cfg, ladderOptions{on: true}).BuildTuning()
		if err != nil {
			t.Fatal(err)
		}
		r := on.Resource
		if r.RecoveryEndOnKit != 1 || r.RecoveryStallGold != 50 || r.PovertySellMin != 8 || r.RecoveryStallMin != 15 {
			t.Fatalf("%s: player preset wrong (config key must win): %+v", class, r)
		}
		if cfg.Tuning["resource.recoveryEndOnKit"] != 0 {
			t.Fatalf("%s: the caller's config map was changed", class)
		}
	}
}

// The d.idle app (user decision 2026-12-08): with the overlay on, the player preset turns items.ladderRunewords on and
// d2dConfig turns that into both engine flags; without the overlay, or with the config saying 0, it stays off.
func TestDIdleTuningLadderRunewords(t *testing.T) {
	for _, class := range []string{"optimal", "relaxed"} {
		cfg := bot.Config{Profile: class}
		for _, c := range []struct {
			name string
			l    ladderOptions
			cfg  map[string]float64
			want int
		}{
			{"overlay", ladderOptions{on: true, overlayDir: "/ov"}, nil, 1},
			{"no overlay", ladderOptions{on: true}, nil, 1},
			{"no ladder", ladderOptions{overlayDir: "/ov"}, nil, 1},
			{"config wins", ladderOptions{on: true, overlayDir: "/ov"}, map[string]float64{"items.ladderRunewords": 0}, 0},
		} {
			cfg.Tuning = c.cfg
			tune, _, err := withPlayerTuning(cfg, c.l).BuildTuning()
			if err != nil {
				t.Fatal(err)
			}
			if tune.Items.LadderRunewords != c.want {
				t.Errorf("%s/%s: items.ladderRunewords %d, want %d", class, c.name, tune.Items.LadderRunewords, c.want)
			}
			if c.name != "overlay" {
				continue
			}
			var o options
			o.managed = true
			o.d2d.overlay = "/ov"
			got := strings.Join(d2dConfig(o, slog.New(slog.DiscardHandler), &tune, nil, "/home").ExtraArgs, " ")
			if !strings.Contains(got, "--overlay-dir /ov") || !strings.Contains(got, "--ladder-runewords") || strings.Count(got, "--ladder-runewords") != 1 {
				t.Errorf("%s: d2d args %q lack the overlay or the ladder runewords flag", class, got)
			}
		}
	}
}

// The d.idle app preset also turns on the finished Vault and Return features, so the Vault page offers Gold and the
// advice section shows; without the overlay (lab, Proving Ground) the code defaults stay.
func TestDIdleTuningVaultFeatures(t *testing.T) {
	for _, class := range []string{"optimal", "relaxed"} {
		cfg := bot.Config{Profile: class}
		on, _, err := withPlayerTuning(cfg, ladderOptions{on: true, overlayDir: "/ov"}).BuildTuning()
		if err != nil {
			t.Fatal(err)
		}
		if on.Loot.VaultKeep != 1 || on.Loot.VaultRevealGold != 1 || on.Loot.VaultEquip != 1 || on.Loot.VaultSellPrompt != 1 || on.Items.Advisor != 1 {
			t.Errorf("%s: app preset lacks the vault features: %+v %+v", class, on.Loot, on.Items)
		}
		off, _, err := withPlayerTuning(cfg, ladderOptions{on: true}).BuildTuning()
		if err != nil {
			t.Fatal(err)
		}
		if off.Loot.VaultRevealGold != 0 || off.Items.Advisor != 0 {
			t.Errorf("%s: lab defaults shifted without the overlay", class)
		}
	}
}

// Card appprog (user decision 2026-12-08) as changed by ADR 0036: the app preset turns on the points plan for both classes
// but not gear decisions, the gear score or the quest board's own starts (earned unlocks, automation_test.go); the lab and Proving Ground defaults (no overlay) stay what the code
// says, and the app preset never carries a route, combat, boss or gate knob.
func TestDIdleTuningProgression(t *testing.T) {
	for _, class := range []string{"optimal", "relaxed"} {
		cfg := bot.Config{Profile: class}
		base, _, err := cfg.BuildTuning()
		if err != nil {
			t.Fatal(err)
		}
		on, _, err := withPlayerTuning(cfg, ladderOptions{on: true, overlayDir: "/ov"}).BuildTuning()
		if err != nil {
			t.Fatal(err)
		}
		// ADR 0036: points are automatic, gear decisions, the gear score and quest auto-start are locked until earned.
		if on.Resource.PointsDecisions != 1 || on.Quests.Board != 1 {
			t.Errorf("%s: app preset lacks the points plan or the board: %+v %+v", class, on.Resource, on.Quests)
		}
		if on.Resource.GearDecisions != base.Resource.GearDecisions || on.Leveler.GearScore != base.Leveler.GearScore || on.Quests.AutoAll != base.Quests.AutoAll ||
			on.Quests.AutoGapMin != base.Quests.AutoGapMin || on.Quests.AutoDayCap != base.Quests.AutoDayCap {
			t.Errorf("%s: the app preset turns on an earned automation: %+v %+v %+v", class, on.Resource, on.Leveler, on.Quests)
		}
		for _, lab := range []ladderOptions{{}, {on: true}, {overlayDir: "/ov"}} {
			got, _, err := withPlayerTuning(cfg, lab).BuildTuning()
			if err != nil {
				t.Fatal(err)
			}
			if got.Resource.GearDecisions != base.Resource.GearDecisions || got.Resource.PointsDecisions != base.Resource.PointsDecisions ||
				got.Leveler != base.Leveler || got.Quests != base.Quests || got.Boss != base.Boss || got.Combat != base.Combat || got.Route != base.Route {
				t.Errorf("%s: lab defaults shifted for %+v", class, lab)
			}
		}
	}
	for k := range dIdleTuning {
		for _, bad := range []string{"route.", "combat.", "boss.", "nav."} {
			if strings.HasPrefix(k, bad) {
				t.Errorf("app preset carries the measured-run knob %s", k)
			}
		}
	}
}
