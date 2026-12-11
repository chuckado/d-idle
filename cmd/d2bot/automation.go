package main

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"d2lod-bot/internal/apppreset"
	"d2lod-bot/internal/automation"
	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/quest"
	"d2lod-bot/internal/saves"
)

// Earned automation (ADR 0036, docs/automation-unlocks.md). The packaged app starts a hero with gear decisions, the gear score
// and quest auto-start OFF; the unlock gate lays them when the hero (or the account) earned them and the hero's switch is On.
// Lab and measured runs (D2BOT_RUN, D2BOT_GEAR=bot) never use the gate: they keep their own stand-in knobs.

// automationWanted: the app preset is in force (ladder on, d.idle overlay) and this is not a lab or measured run.
func automationWanted(o options) bool {
	return o.ladder.on && o.ladder.overlayDir != "" && os.Getenv("D2BOT_RUN") == "" && os.Getenv("D2BOT_GEAR") != "bot"
}

// newAutomationGate builds the gate of this hero: the account ledger lives in the data dir, the switches with the hero's state.
func newAutomationGate(o options, stateDir string) (*automation.Gate, error) {
	cat, err := automation.Shipped()
	if err != nil {
		return nil, err
	}
	root := o.layout.Root
	if root == "" {
		root = o.data
	}
	led := &automation.Ledger{Path: filepath.Join(root, automation.LedgerFile)}
	name := d2dCharName(o)
	return automation.NewGate(cat, led, func() string { return name }, filepath.Join(stateDir, "automation.json"), nil), nil
}

// automationPost lays the active automations' knobs on every tuning the Tuner builds. A knob the config file names wins,
// and so does a knob the player set on the dashboard (playerSet): an automation fills only what nobody chose.
func automationPost(g *automation.Gate, cfg bot.Config) bot.AutoPost {
	if g == nil {
		return nil
	}
	return func(t *env.Tuning, playerSet func(string) bool) {
		for k, v := range g.Knobs() {
			// cfg carries the app preset, so a preset default of this very key (merc.auto 0) is not "the config file named it".
			if v0, set := cfg.Tuning[k]; (set && !presetDefault(k, v0)) || playerSet(k) {
				continue
			}
			_ = bot.ApplyOverrides(t, map[string]float64{k: v})
		}
	}
}

// presetDefault says the value is exactly what the app preset lays for the key, so an earned automation may replace it.
func presetDefault(k string, v float64) bool {
	p, ok := apppreset.DIdleTuning[k]
	return ok && p == v
}

// scanSaves records the feats of every character save in dir (heroes played before this feature, or on another start of the
// app), so the account count does not wait for each hero to be loaded again. Quiet on a missing dir.
func scanSaves(g *automation.Gate, dir string, now time.Time, log *slog.Logger) {
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".d2s") {
			continue
		}
		p, err := saves.ProgressFile(filepath.Join(dir, n))
		if err != nil {
			continue
		}
		hero := strings.TrimSuffix(n, ".d2s")
		added, err := g.ObserveAs(hero, quest.NewReader(quest.SaveSource{P: p}), p.Hardcore, now)
		if err != nil {
			log.Warn("account feats", "hero", hero, "err", err)
		}
		for _, f := range added {
			log.Info("feat recorded", "hero", hero, "feat", f.Key())
		}
	}
}

// watchFeats re-reads the hero's quest words (memory first, the save as the fallback) and records a new feat; when the set of
// active automations changed it rebuilds the tuning so the knobs follow at once. Stops with ctx.
func watchFeats(ctx context.Context, g *automation.Gate, rd *saveQuestReader, dir string, tuner *bot.Tuner, mode bot.Mode, ov map[string]float64, log *slog.Logger, every time.Duration) {
	last := g.Signature()
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		scanSaves(g, dir, time.Now(), log)
		if _, err := g.Observe(rd.reader(), false, time.Now()); err != nil {
			log.Warn("account feats", "err", err)
		}
		if sig := g.Signature(); sig != last {
			last = sig
			if err := tuner.SetMode(mode, ov); err != nil {
				log.Warn("automation: tuning not rebuilt", "err", err)
			}
			log.Info("automation changed", "active", sig)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
