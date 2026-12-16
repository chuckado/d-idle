package resource

import "fmt"

// TripMethod is how to reach town.
type TripMethod int

const (
	NoTrip TripMethod = iota
	ByPortal
	ByWalk
)

func (m TripMethod) String() string { return [...]string{"none", "portal", "walk"}[m] }

// walkableHome are the act 1 fields from which ToTown can walk back without a scroll: Blood Moor (next to the camp),
// the Den of Evil (a dead end off Blood Moor) and Cold Plains (waypoint, or via Blood Moor). This is Input.NearTown,
// which the trip policy, the fight abort and the pre-engage check read, so it stays the short list (codefix F1).
// V live for Blood Moor; U for the others (found offline 2026-10-29: a poor clvl 4 Soaky fought 25 minutes in the Den).
var walkableHome = map[int]bool{2: true, 8: true, 3: true}

// chainHome adds the fields of the quest route (Stony Field, Dark Wood, Black Marsh, Burial Grounds, the caves) that
// town.walkChainToTown reaches by walking the level chain (BELTFIX3, Gate 1 20261102: 37 virtual minutes without
// potions in Dark Wood). Only the no-healing emergency trip may use it (ChainHome); U: the walk from each area.
//
// g2e F2c adds the levels the route table (nav act1Hints) links to that chain: the holes, the second caves, the
// crypt, the mausoleum, the Forgotten Tower and the second underground passage (Tamoe Highland and the pits stay out:
// kept out by the codefix F1 test) (seed 11 stood
// in area 11, Hole Level 1, with no scroll and no walk home). U: the walk from each of them was never run live.
var chainHome = map[int]bool{4: true, 5: true, 6: true, 9: true, 10: true, 17: true,
	11: true, 13: true, 14: true, 15: true, 18: true, 19: true, 20: true,
	// the Forgotten Tower cellars, the Monastery road and the Catacombs down to level 3: the hero stood in cellar 2 of the Forgotten Tower with no scroll for
	// 20 minutes ("no town portal available", V live 2026-11-25 02:40Z); the nav route graph walks them (V live: Andariel route)
	21: true, 22: true, 23: true, 24: true, 25: true, 26: true, 27: true, 28: true, 29: true, 30: true, 31: true, 32: true}

// Areas 33 to 36 are deliberately NOT in chainHome: their walk out ends at a door that opens only from the other
// side. Cathedral (33): the way up to the Inner Cloister (32) is "door_far_side" (V: 4088 "from 33"
// log lines and a 30 game-minute standoff, earned run seed 6101, docs/probes/portal-supply-2026-12-16.md). Catacombs 1 to 3
// (34 to 36): the chain home goes up through the Cathedral, so the same door ends it (S: derived from the chain,
// never run alone; U that a waypoint walk exists, Catacombs 2 has one). A hero here needs a scroll, a tome charge or an active waypoint (BackToField refuses otherwise).

// NearTownArea reports whether a character without a scroll can still walk home from area (Input.NearTown).
func NearTownArea(area int) bool { return walkableHome[area] }

// ChainHomeArea reports whether area is walkable home through the level chain (NearTownArea fields included).
func ChainHomeArea(area int) bool { return walkableHome[area] || chainHome[area] }

// Trip is the TownTripTrigger result.
type Trip struct {
	Go     bool
	Futile bool // a reason exists but a trip cannot fix it (no gold) and it is not free healing
	Method TripMethod
	Reason string
}

// TownTripTrigger decides, outside a fight, whether a trip to town is worth its time (about 60-90 s).
//
// Reasons: healing potions at or below TripHPMin; casters at or below TripMPMin mana potions or mana-starved (rest to
// the cast budget exceeds the timeout); no way to regenerate life and life below TripHealPct (the healer is free). Potion reasons are
// futile when gold is below TripMinGold, or when the last trip ended with gold within FutileStep of now (it could not fix it).
func TownTripTrigger(in Input, t Tuning) Trip {
	if in.InTown {
		return Trip{Reason: "already in town"}
	}
	if in.Hostiles > 0 {
		return Trip{Reason: "fight on (AbortFight handles emergencies)"}
	}
	method := NoTrip
	switch {
	case in.HasTP:
		method = ByPortal
	case in.NearTown:
		method = ByWalk
	case in.ChainHome && in.Belt.HP+in.Belt.RV+in.Belt.PackHP+in.Belt.PackRV == 0:
		method = ByWalk // no healing potion at all: the long walk beats fighting on (Gate 1 20261102)
	}
	var potion, heal string
	if in.Belt.HP <= t.TripHPMin {
		potion = "healing potions low"
	}
	if in.manaNeed() >= 2 && in.Belt.MP <= t.TripMPMin {
		rest := in.RestSecs(ManaTarget(in, t))
		starved := in.ManaPct() < t.RestStartManaPct && rest > float64(t.RestMaxSec)
		// With a swing to fall back on the hero fights on while the pool refills: a trip (about TripTownSec of
		// farming time and a scroll) only wins when the rest is longer than the trip. A walk home costs no scroll: unchanged.
		if starved && method == ByPortal && t.TripTownSec > 0 && in.hasFallbackAttack(t) && rest <= float64(t.TripTownSec) {
			starved = false
		}
		if starved && in.Belt.MP == 0 {
			// The healer refills mana as well as life and is free, so a starved caster with no mana potion gets
			// the heal even when too poor to buy anything (live: Soaky "out of mana: backing off" for 10 minutes).
			heal = "mana-starved, free heal"
		}
		if starved || in.Belt.MP == 0 && in.Belt.HP <= t.TripHPMin+1 {
			if potion != "" {
				potion += " and mana-starved"
			} else {
				potion = "mana-starved caster out of mana potions"
			}
		}
	}
	if potion == "" && heal == "" {
		potion = packBufferLow(in) // the spares ran down before the road guard or the belt would notice
	}
	lifeHeal := false
	if in.LifeRegen <= 0 && in.LifePct() < t.TripHealPct {
		lifeHeal = heal == "" // a mana-starved heal also wants the healer: that one still portals
		heal = "life low, cannot regenerate, free heal"
	}
	// Poor and already went to town twice for nothing: the free heal alone no longer justifies a trip while the
	// life is above the never-engage line (the flee<->town loop of the Booti soak, V from the log).
	if potion == "" && heal != "" && in.IdleTrips >= 2 && in.LifePct() >= t.MinEngageLifePct {
		return Trip{Reason: "heal-only trip suppressed after idle trips"}
	}
	if potion == "" && heal == "" {
		return Trip{Reason: "nothing needed"}
	}
	// Potion policy A: a trip that only wants the free life heal burns a portal scroll (about 94 gold) for life the
	// hero can walk home with or drink. Above HealPortalPct it walks near town and otherwise carries on; the potion
	// reasons and the low-life portal stay as they were.
	if potion == "" && lifeHeal && t.HealPortalPct > 0 && in.LifePct() >= t.HealPortalPct && method == ByPortal {
		if !in.NearTown {
			return Trip{Reason: "heal-only trip: life above the portal line, no scroll for a free heal"}
		}
		method = ByWalk
	}
	futile := false
	if potion != "" {
		if in.Gold < t.TripMinGold {
			futile = true
		} else if in.LastTripGold >= 0 && in.Gold-in.LastTripGold < t.FutileStep {
			futile = true
		}
	}
	reason := potion
	if heal != "" {
		reason = heal
		if potion != "" && !futile {
			reason = potion + "; " + heal
		}
		futile = false // the heal is free, so the trip is never wasted
	}
	if futile {
		return Trip{Futile: true, Method: method, Reason: reason + " (futile: not enough gold)"}
	}
	if method == NoTrip {
		return Trip{Reason: reason + " (no portal, town too far)"}
	}
	return Trip{Go: true, Method: method, Reason: reason}
}

// packBufferLow names the spare potions that ran below their low-water mark ("" = none): the trip that tops them up comes
// before the belt is thin and before the route guard closes the road (card roadmanasupply: the guard line printed from
// the first drink to the next shop visit).
func packBufferLow(in Input) string {
	switch {
	case in.LowMP > 0 && in.HaveMP < in.LowMP:
		return fmt.Sprintf("pack buffer low (mana %d/%d)", in.HaveMP, in.LowMP)
	case in.LowHP > 0 && in.HaveHP < in.LowHP:
		return fmt.Sprintf("pack buffer low (healing %d/%d)", in.HaveHP, in.LowHP)
	}
	return ""
}
