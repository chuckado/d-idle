package task

import (
	"fmt"

	"d2lod-bot/internal/env"
)

// Route guard and the optional Imbue quest (SME decision EXP after Soaky died three times on the same stretch of the
// Monastery road, docs/sme/play-safety.md). Both are pure functions of the World; a zero knob field disables the rule,
// so a World built without the bot (tests, sims) keeps the old behaviour. The bot fills the knobs from Tuning.Campaign
// and Tuning.Route (defaults 20 and on).

// Monastery road: Tamoe Highland (7), Monastery Gate (26), Outer Cloister (27), Barracks (28), Jail 1 to 3 (29-31), Inner
// Cloister (32), Cathedral (33) and Catacombs 1 to 4 (34-37), the way to Andariel. V: levels.txt ids, same list as the
// progression-normal steps.
const (
	routeFirstArea = 26
	routeLastArea  = 37
	tamoeHighland  = 7
)

// RouteGuarded reports whether a is on the guarded Monastery road.
func RouteGuarded(a Area) bool {
	return a == tamoeHighland || (a >= routeFirstArea && a <= routeLastArea)
}

// CatacombsArea is the Cathedral (33) and Catacombs 1 to 4 (34-37), where the Andariel road ends.
func CatacombsArea(a Area) bool { return a >= 33 && a <= routeLastArea }

// BarracksBeyond is the Barracks (28) and every area past it on the Monastery road (Jail, Inner Cloister, Cathedral,
// Catacombs: 29 to 37): the walk to any of them crosses the Barracks arrival.
func BarracksBeyond(a Area) bool { return a >= Barracks && a <= routeLastArea }

// BarracksWhy says why the Barracks and the areas past it are closed to w ("" = open or no rule): the class level floor,
// then the max life floor while the life is readable (route.barracks*, Normal only).
func BarracksWhy(w World) string {
	if !normalDiff(w) || TryActive() {
		return ""
	}
	if w.BarracksMinLevel > 0 && w.Level < w.BarracksMinLevel {
		return fmt.Sprintf("level %d needed for the Barracks (clvl %d)", w.BarracksMinLevel, w.Level)
	}
	if w.BarracksMinLife > 0 && w.MaxLife > 0 && w.MaxLife < w.BarracksMinLife && !BarracksLifeWaived(w) {
		return fmt.Sprintf("life %d/%d needed for the Barracks (clvl %d)", w.MaxLife, w.BarracksMinLife, w.Level)
	}
	return ""
}

// BarracksLifeWaived: the character is BarracksLifeWaiver levels above the level floor, so the life floor no longer holds
// it back (a build whose life grows slowly must not train forever; docs/probes/tools-trade-2026-11-22.md round 29).
func BarracksLifeWaived(w World) bool {
	return w.BarracksLifeWaiver > 0 && w.BarracksMinLevel > 0 && w.Level >= w.BarracksMinLevel+w.BarracksLifeWaiver &&
		w.BarracksMinLife > 0 && w.MaxLife > 0 && w.MaxLife < w.BarracksMinLife
}

// Tower guard (TOWERGUARD, G1 attempt 17: Soaky, clvl 14 caster, no merc, empty belt, died twice in the Tower Cellar for
// the Countess, a no-reward quest in Normal, docs/plan/plan-v2.md 10.5): the Forgotten Tower (20) and Tower Cellar 1 to
// 5 (21-25). V: levels.txt ids, same as TowerCellar5 = 25 in world.go.
const (
	towerFirstArea = 20
	towerLastArea  = 25
)

// TowerGuarded reports whether a is the Forgotten Tower or one of its cellars.
func TowerGuarded(a Area) bool { return a >= towerFirstArea && a <= towerLastArea }

// AreaGuarded reports whether a is under the Monastery or the tower guard.
func AreaGuarded(a Area) bool { return RouteGuarded(a) || TowerGuarded(a) }

// towerFloor is the clvl the tower needs: 0 when the guard is off or the difficulty is not Normal. A living merc opens
// it at any level with TowerNeedsMerc (the old rule), else lowers the floor to TowerMinLevelMerc (0 = no lowering).
func towerFloor(w World) int {
	if w.TowerMinLevel <= 0 || !normalDiff(w) || TryActive() {
		return 0
	}
	if routeMercOK(w) {
		if w.TowerNeedsMerc {
			return 0
		}
		if w.TowerMinLevelMerc > 0 {
			return min(w.TowerMinLevelMerc, w.TowerMinLevel)
		}
	}
	if towerLifeUnreadable(w) {
		return max(w.TowerMinLevel, w.TowerMinLevelNoLife)
	}
	return w.TowerMinLevel
}

// towerLifeUnreadable: the life rule is on, no merc is alive and max life is not readable (0), so the old, higher
// no-life floor stands (TowerMinLevelNoLife) instead of the life-checked one.
func towerLifeUnreadable(w World) bool {
	return w.TowerMinLife > 0 && w.MaxLife <= 0 && !routeMercOK(w)
}

// TowerLevelWhy says why the tower is closed on level grounds ("" = open): clvl below towerFloor, or without a merc
// max life below TowerMinLife (`no merc, life 149 < 150`). A fallback floor says so (`max life unreadable`).
func TowerLevelWhy(w World) string {
	if TryActive() {
		return ""
	}
	f := towerFloor(w)
	if f == 0 {
		return ""
	}
	if w.Level < f {
		why := levelWhy(w, f)
		if towerLifeUnreadable(w) {
			why += " (max life unreadable, fallback floor)"
		}
		return why
	}
	if w.TowerMinLife > 0 && w.MaxLife > 0 && w.MaxLife < w.TowerMinLife && !routeMercOK(w) {
		return fmt.Sprintf("no merc, life %d < %d", w.MaxLife, w.TowerMinLife)
	}
	return ""
}

// TowerLifeNote is the extra word of the tower floor log line while the floor is the fallback ("" otherwise).
func TowerLifeNote(w World) string {
	if towerFloor(w) > 0 && towerLifeUnreadable(w) {
		return " (max life unreadable, fallback floor)"
	}
	return ""
}

// levelWhy words a level verdict: `no merc, clvl 14 < 16` or, with a living merc, `clvl 13 < 14 (with merc)`.
func levelWhy(w World, f int) string {
	if routeMercOK(w) {
		return fmt.Sprintf("clvl %d < %d (with merc)", w.Level, f)
	}
	return fmt.Sprintf("no merc, clvl %d < %d", w.Level, f)
}

// MercState is the merc word of the floor log lines: alive, dead (the reader knows it died) or none (no merc, unknown).
func MercState(w World) string {
	switch {
	case routeMercOK(w):
		return "alive"
	case w.MercKnown:
		return "dead"
	}
	return "none"
}

// FloorLine is the log line of the effective floor of one guard: `route guard: monastery floor=16 (merc=none)`.
func FloorLine(gate string, floor int, w World) string {
	return fmt.Sprintf("route guard: %s floor=%d (merc=%s)", gate, floor, MercState(w))
}

// MonasteryFloor, TowerFloor and AndarielFloor are the effective floors of the three guards for w (0 = guard off or
// not Normal); the bot logs them with FloorLine.
func MonasteryFloor(w World) int { return routeFloor(w) }
func TowerFloor(w World) int     { return towerFloor(w) }
func AndarielFloor(w World) int {
	if !normalDiff(w) {
		return 0
	}
	return max(andarielFloor(w), routeFloor(w))
}

// TowerKitWhy is the supply the tower needs on top (same kit as the Monastery road); "" = complete or guard off.
func TowerKitWhy(w World) string {
	if w.TowerMinLevel <= 0 || !normalDiff(w) {
		return ""
	}
	return kitWhyFor(w, routeHealing, towerManaNeed(w))
}

// towerManaNeed is the mana potions the tower kit wants: TowerKitMana (the bot sets it only for a class with a mana
// column in the belt plan), else the road's count for a caster, else none.
func towerManaNeed(w World) int {
	switch {
	case w.TowerKitMana > 0:
		return w.TowerKitMana
	case w.Caster:
		return routeMana
	}
	return 0
}

// TowerWhy is the full tower verdict: "" = open, else level or kit.
func TowerWhy(w World) string {
	if why := TowerLevelWhy(w); why != "" {
		return why
	}
	return TowerKitWhy(w)
}

// TowerSkipWhy says why the optional Forgotten Tower quest is skipped ("" = do it): level grounds only, a thin kit is a
// chores trip, not a skip.
func TowerSkipWhy(w World) string { return TowerLevelWhy(w) }

// TowerLine is the log line of the tower verdict: `route guard: blocked tower (why)`, "" when the guard is off or open.
func TowerLine(w World) string {
	if why := TowerWhy(w); why != "" {
		return "route guard: blocked tower (" + why + ")"
	}
	return ""
}

// Route kit: the supplies the road needs on top of the level or merc condition (U: judgment).
const (
	routeHealing = 4
	routePortals = 2
	routeMana    = 2
)

// RouteKitMana is the mana potions the road guard asks of a caster when no supply plan answers (the shop buys the same).
const RouteKitMana = routeMana

func routeMercOK(w World) bool { return w.HasMerc || (w.MercKnown && w.MercAlive) }

// routeFloor is the clvl the road needs: 0 when the guard is off or the difficulty is not Normal; with a living merc
// RouteMinLevelMerc (0 = any level, the old rule), else RouteMinLevel.
func routeFloor(w World) int {
	if w.RouteMinLevel <= 0 || !normalDiff(w) || TryActive() {
		return 0
	}
	if routeMercOK(w) {
		return min(w.RouteMinLevelMerc, w.RouteMinLevel)
	}
	return w.RouteMinLevel
}

// RouteLevel is the level side of the road guard in numbers, for a status line that must not parse RouteLevelWhy.
type RouteLevel struct {
	Level     int  // the hero's clvl
	Floor     int  // the floor that applies now (merc or no merc)
	MercFloor int  // the floor with a living merc; 0 = any level
	Merc      bool // a merc is alive
}

// RouteLevelClosed reports the numbers behind RouteLevelWhy: ok is true while the road is closed on level grounds.
func RouteLevelClosed(w World) (RouteLevel, bool) {
	f := routeFloor(w)
	if w.Level >= f {
		return RouteLevel{}, false
	}
	return RouteLevel{Level: w.Level, Floor: f, MercFloor: min(w.RouteMinLevelMerc, w.RouteMinLevel), Merc: routeMercOK(w)}, true
}

// RouteLevelWhy says why the road is closed on level grounds ("" = open): clvl below routeFloor.
func RouteLevelWhy(w World) string {
	if f := routeFloor(w); w.Level < f {
		return levelWhy(w, f)
	}
	return ""
}

// RouteKitWhy says what supply the road lacks ("" = complete or guard off). A chores trip fixes it.
func RouteKitWhy(w World) string {
	if w.RouteMinLevel <= 0 || !normalDiff(w) {
		return ""
	}
	return kitWhy(w)
}

func kitWhy(w World) string {
	n := 0
	if w.Caster {
		n = routeMana
	}
	return kitWhyFor(w, routeHealing, n)
}

// kitWhyFor is the kit check with the healing and mana counts given (mana 0 = not needed).
func kitWhyFor(w World, healing, mana int) string { return kitWhyAt(w, healing, mana, false) }

// kitWhyAt is kitWhyFor, with the potion floors halved when mid is set (a hero already on the road).
func kitWhyAt(w World, healing, mana int, mid bool) string {
	if w.BeltTrigger {
		return beltTriggerWhy(w)
	}
	portals := routePortals
	if k := w.KitPlan; k != nil { // the plan's minima, clamped to what the hero can carry (an impossible line never blocks)
		healing, mana, portals = KitHealingFloor(w), k.Mana, k.Portals
	}
	if mid {
		healing, mana = max(1, healing/2), mana/2
	}
	mana = fitMana(w, mana)
	switch {
	case w.Potions < healing:
		return fmt.Sprintf("%d healing potions < %d", w.Potions, healing)
	case !w.HasTP:
		return "no town portal"
	case w.TPKnown && w.TPCharges < portals:
		return fmt.Sprintf("%d portal charges < %d", w.TPCharges, portals)
	case mana > 0 && w.ManaPotions < mana:
		return fmt.Sprintf("%d mana potions < %d (caster)", w.ManaPotions, mana)
	}
	return ""
}

// beltTriggerWhy is the kit check under town.beltTrigger: the hero is held for a town trip only when the belt and pack
// hold no healing potion and it could buy one (clvl 3, gold above 500, a tome); portal charges and the mana potion count
// no longer close a road. "" = enough.
func beltTriggerWhy(w World) string {
	switch {
	case w.Potions < 1 && env.BeltTriggerReady(w.Level, w.Gold, w.HasTP):
		return "no healing potion"
	case !w.HasTP:
		return "no town portal"
	}
	return ""
}

// fitMana lowers the mana potion floor to what a small pool can use: potions worth ManaKitBarPct of max mana, rounded up,
// at least 1, never above the floor given. The flat floor stays when the class has no percent or max mana or the potion
// size is unknown.
func fitMana(w World, mana int) int {
	if mana <= 0 || w.ManaKitBarPct <= 0 || w.MaxMana <= 0 || w.ManaPotRestore <= 0 {
		return mana
	}
	need := (w.MaxMana*w.ManaKitBarPct + 100*w.ManaPotRestore - 1) / (100 * w.ManaPotRestore)
	return min(mana, max(1, need))
}

// RouteWhy is the full verdict: "" = the road is open, else the reason (level or kit).
func RouteWhy(w World) string {
	if why := RouteLevelWhy(w); why != "" {
		return why
	}
	return RouteKitWhy(w)
}

// RouteLeaveWhy is RouteWhy for a hero that already stands on the guarded road: the level grounds are the same, the
// potion floors are halved. The guard closes the road to a hero that sets out with a thin kit; a hero that drank one
// potion on the way (4 to 3) must not turn round at every crowd, the portal then fails the crowd rule and the walk home
// loops (V live, act1.tools.malus Paladin 11: "guard: leaving guarded area 27 first (3 healing potions < 4)", chunk
// parked after three tries). U: the halving is judgment.
func RouteLeaveWhy(w World) string {
	if why := RouteLevelWhy(w); why != "" {
		return why
	}
	if w.RouteMinLevel <= 0 || !normalDiff(w) {
		return ""
	}
	n := 0
	if w.Caster {
		n = routeMana
	}
	return kitWhyAt(w, routeHealing, n, true)
}

// TowerLeaveWhy is TowerWhy for a hero that already stands in the tower (areas 20-25): the level grounds are the same,
// the potion floors are halved like RouteLeaveWhy. With the strict verdict a Paladin that left town with the floor and
// drank two on the way down was sent home from Tower Cellar 3 at every visit (V lab 2026-12-06, job
// 20261206-152559-270820-b52af1: "guard: leaving guarded area 23 first (2 healing potions < 5)").
func TowerLeaveWhy(w World) string {
	if why := TowerLevelWhy(w); why != "" {
		return why
	}
	return TowerKitLeaveWhy(w)
}

// TowerKitLeaveWhy is the kit part of TowerLeaveWhy: TowerKitWhy with the potion floors halved ("" = enough or guard off).
func TowerKitLeaveWhy(w World) string {
	if w.TowerMinLevel <= 0 || !normalDiff(w) {
		return ""
	}
	return kitWhyAt(w, routeHealing, towerManaNeed(w), true)
}

// KitHealingFloor is the healing floor the road guards compare against for w (the plan's clamped minimum less its slack
// and the self-heal relax, or the constant), before the mid-route halving.
func KitHealingFloor(w World) int {
	if k := w.KitPlan; k != nil {
		return max(k.Healing-k.HealingSlack-k.Relax, 1)
	}
	return routeHealing
}

// RouteLine is the log line of the guard verdict: `route guard: blocked monastery (why)` or `route guard: open`.
func RouteLine(w World) string {
	if w.RouteMinLevel <= 0 {
		return "route guard: off"
	}
	if why := RouteWhy(w); why != "" {
		return "route guard: blocked monastery (" + why + ")"
	}
	return "route guard: open"
}

// ImbueSkipWhy says why the optional Imbue quest (Tools of the Trade: Barracks Malus and the Charsi imbue) is skipped
// ("" = do it). Never for non-melee classes (Sorceress, Necromancer, Druid, Amazon: World.ImbueUseful false); melee
// classes only from ImbueMinLevel and, with ImbueNeedsMerc, with a living merc.
func ImbueSkipWhy(w World) string {
	if w.ImbueMinLevel <= 0 || !normalDiff(w) {
		return ""
	}
	switch {
	case !w.ImbueUseful:
		return "class has no use for the imbue"
	case w.Level < w.ImbueMinLevel:
		return fmt.Sprintf("clvl %d < %d", w.Level, w.ImbueMinLevel)
	case w.ImbueNeedsMerc && !routeMercOK(w):
		return "no merc"
	}
	return ""
}
