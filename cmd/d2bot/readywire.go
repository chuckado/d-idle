package main

import (
	"log/slog"
	"net/http"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/readiness"
	"d2lod-bot/internal/watch"
)

// wireReadiness builds the read-only readiness model (docs/readiness.md): the area table derived from the game tables,
// the shipped check rows, the runner's hero snapshot. It also hands the evaluator to the runner for the risk meter's
// resist gap. nil without game tables or on a table error (logged): the endpoint is then simply absent.
func wireReadiness(runner *bot.Runner, db *data.DB) http.Handler {
	if runner == nil || db == nil {
		return nil
	}
	at, err := readiness.BuildAreaTable(db)
	if err != nil {
		slog.Warn("readiness: no area table", "err", err)
		return nil
	}
	ct, err := readiness.ShippedChecks()
	if err != nil {
		slog.Warn("readiness: bad check table", "err", err)
		return nil
	}
	ev, err := readiness.New(ct, at)
	if err != nil {
		slog.Warn("readiness: " + err.Error())
		return nil
	}
	runner.SetReadiness(ev)
	return readiness.Handler(ev, runner.ReadinessHero)
}

// heroStats is the stats block of /api/hero (the hero stats tile of the watch screen): the resistances, attributes, defence and damage of the
// runner's newest snapshot and the readiness light for the area the hero stands in. Read-only.
func heroStats(runner *bot.Runner) watch.HeroStatsSource {
	if runner == nil {
		return nil
	}
	return func() (watch.HeroStats, bool) {
		h, here, ok := runner.ReadinessHero()
		if !ok {
			return watch.HeroStats{}, false
		}
		s := watch.HeroStats{Resists: watch.HeroResists{Fire: h.Resist.Fire, Cold: h.Resist.Cold, Light: h.Resist.Lightning, Poison: h.Resist.Poison}}
		if sh, ok := runner.Sheet(); ok {
			fillSheetStats(&s, sh)
		}
		if rep, ok := runner.ReadinessHere(); ok {
			s.Readiness = &watch.HeroReadiness{Light: rep.Light, Area: here}
			if len(rep.Reasons) > 0 {
				s.Readiness.Reason = rep.Reasons[0]
			}
		}
		return s, true
	}
}

// fillSheetStats copies the hero sheet into the stats block. A stat the sheet did not read stays nil (absent on the wire), never zero.
// AttackRating follows whatever HeroSheet.AttackRating holds.
func fillSheetStats(s *watch.HeroStats, sh bot.HeroSheet) {
	if sh.HasAttrs {
		s.Attrs = &watch.HeroAttrs{Str: sh.Str, Dex: sh.Dex, Vit: sh.Vit, Energy: sh.Energy}
	}
	if sh.HasDefense {
		s.Defense = &sh.Defense
	}
	if sh.HasDamage {
		s.Damage = &watch.HeroDamage{Min: sh.DmgMin, Max: sh.DmgMax}
	}
	if sh.HasStamina {
		s.Stamina, s.MaxStamina = &sh.Stamina, &sh.MaxStamina
	}
	if sh.HasAttackRating {
		s.AttackRating = &sh.AttackRating
	}
}
