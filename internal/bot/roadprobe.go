package bot

import (
	"fmt"
	"math"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// Probe lines for the Monastery road (docs/research/barracks-and-waypoints-design-2026-12-11.md, step 0). Logging only:
// nothing here reads a result back into a decision. Every line is rate limited by probeOnce (once per key per game).
//
//	waypoint: touch skipped area=27 reason=hostile within 30
//	waypoint: active area=27 at clvl=14 potions=5 gold=420
//	road: entry area=28 name=Barracks verdict=open branch=leave(halved) why= clvl=16 potions=1 mana=2 gold=300 tome=1 life=120/120 merc=alive
//	road: chicken area=28 name=Barracks life=23% potions=1 top=12/Zombie dist=4 merc=alive entry=open/leave(halved)
//	road: death area=28 name=Barracks life=0% potions=1 top=12/Zombie dist=4 merc=alive entry=open/leave(halved)

// roadArea is the Monastery road: Black Marsh and the guarded areas (Tamoe Highland, Monastery Gate to the Catacombs).
func roadArea(a int) bool { return a == 6 || task.RouteGuarded(task.Area(a)) }

// probeOnce reports true the first time key is asked for in this game (the observer's game counter resets it).
func (r *Runner) probeOnce(key string) bool {
	r.obMu.Lock()
	g := r.ob.newGames
	r.obMu.Unlock()
	r.probeMu.Lock()
	defer r.probeMu.Unlock()
	if r.probeSeen == nil || r.probeGame != g {
		r.probeSeen, r.probeGame = map[string]bool{}, g
	}
	if r.probeSeen[key] {
		return false
	}
	r.probeSeen[key] = true
	return true
}

// probeWaypointSkip logs why an opportunistic waypoint touch in area did nothing, once per area per game.
func (r *Runner) probeWaypointSkip(area int, reason string) {
	if r.probeOnce(fmt.Sprintf("wpskip/%d", area)) {
		r.e.Log.Info(fmt.Sprintf("waypoint: touch skipped area=%d reason=%s", area, reason), "name", r.areaName(area))
	}
}

// probeWaypointActive logs a waypoint this runner just activated with the hero's state at that moment.
func (r *Runner) probeWaypointActive(s *d2.Snapshot, area int) {
	if s == nil || s.Player == nil || !r.probeOnce(fmt.Sprintf("wpactive/%d", area)) {
		return
	}
	k := r.kitOf(s)
	r.e.Log.Info(fmt.Sprintf("waypoint: active area=%d at clvl=%d potions=%d gold=%d", area, s.Player.Level, k.BeltHP+k.PackHP, s.Player.Gold),
		"name", r.areaName(area))
}

// probeRoadEntry logs the kit and the guard verdict when a walk first asks to enter guarded area h in this game.
// branch names which verdict decided: full (areaGuardWhy), leave(halved) (hero already in a field: areaLeaveWhy) or
// try (the Try override lifts the Barracks floor). why is "" when the hop is open.
func (r *Runner) probeRoadEntry(s *d2.Snapshot, h, cur int, why string) {
	if s == nil || s.Player == nil || h < 26 || !roadArea(h) {
		return
	}
	verdict := "open"
	if why != "" {
		verdict = "closed"
	}
	if !r.probeOnce(fmt.Sprintf("entry/%d/%s", h, verdict)) {
		return
	}
	branch := "full"
	if cur != 0 && !r.d.Plan.IsTown(cur) {
		branch = "leave(halved)"
	}
	if task.TryActive() {
		branch += "+try"
	}
	p, k := s.Player, r.kitOf(s)
	r.probeMu.Lock()
	if r.probeEntry == nil {
		r.probeEntry = map[int]string{}
	}
	r.probeEntry[h] = verdict + "/" + branch
	r.probeMu.Unlock()
	r.e.Log.Info(fmt.Sprintf("road: entry area=%d name=%s verdict=%s branch=%s why=%q clvl=%d potions=%d mana=%d gold=%d tome=%d life=%d/%d merc=%s",
		h, r.areaName(h), verdict, branch, why, p.Level, k.BeltHP+k.PackHP, k.BeltMP, p.Gold, k.TownPortals, p.Life, p.MaxLife, mercWord(s)))
}

// probeRoadExit logs one line for a chicken or a death on the road: life, potions, the nearest hostile, the merc and the
// entry verdict that let the hero in. kind is "chicken" or "death".
func (r *Runner) probeRoadExit(kind string, s *d2.Snapshot) {
	if s == nil || s.Player == nil || !roadArea(s.Player.Area) {
		return
	}
	p, k := s.Player, r.kitOf(s)
	pct := 0
	if p.MaxLife > 0 {
		pct = p.Life * 100 / p.MaxLife
	}
	top, best := "none", math.MaxFloat64
	hostile := r.hostiles(s)
	for i := range s.Monsters {
		u := &s.Monsters[i]
		if d := math.Hypot(float64(u.X-p.X), float64(u.Y-p.Y)); hostile(u) && d < best {
			m, _ := r.monsterMeta(u.Class)
			top, best = fmt.Sprintf("%d/%s/class%d dist=%d", u.ID, m.Name, u.Class, int(d)), d
		}
	}
	r.probeMu.Lock()
	entry := r.probeEntry[p.Area]
	r.probeMu.Unlock()
	if entry == "" {
		entry = "unseen"
	}
	r.e.Log.Info(fmt.Sprintf("road: %s area=%d name=%s life=%d%% potions=%d top=%s merc=%s entry=%s",
		kind, p.Area, r.areaName(p.Area), pct, k.BeltHP+k.PackHP, top, mercWord(s), entry))
}

// probeDeath is probeRoadExit for a death: the autopsy already holds the kit, the nearest hostiles and the merc state
// from the last living snapshot (a is that record). Called from recordDeath with obMu held: it reads the autopsy, never the observer.
func (r *Runner) probeDeath(rec DeathRecord, a aliveInfo) {
	if !roadArea(rec.Area) {
		return
	}
	top := "none"
	if len(a.near) > 0 {
		n := a.near[0]
		top = fmt.Sprintf("%s/class%d dist=%d", n.Name, n.Class, n.Dist)
	}
	if a.killer != nil {
		top = fmt.Sprintf("%d/%s killer=%q", a.killer.ID, a.killerName, rec.Killer)
	}
	merc := "unknown"
	if a.merc != nil {
		merc = map[bool]string{true: "alive", false: "dead"}[*a.merc]
	}
	guard := ""
	if rec.Autopsy != nil {
		guard = rec.Autopsy.RouteGuard
	}
	r.probeMu.Lock()
	entry := r.probeEntry[rec.Area]
	r.probeMu.Unlock()
	if entry == "" {
		entry = "unseen"
	}
	r.e.Log.Info(fmt.Sprintf("road: death area=%d name=%s potions=%d top=%s merc=%s entry=%s guard=%q",
		rec.Area, rec.AreaName, a.kit.BeltHP+a.kit.PackHP, top, merc, entry, guard))
}
