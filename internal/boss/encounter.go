package boss

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
)

//go:embed encounters.json
var encountersJSON []byte

// Stage is the staging point of a boss fight: where the hero opens its town portal before the pull and where it walks
// back to when hurt. At "arrival" the point is where the hero stood when the arena was reached (after the door sweep);
// At "point" it is Pos. Area is informational for the run (0 = decided at run time) and checked against the script arena.
type Stage struct {
	Area int    `json:"area"`
	At   string `json:"at"`
	Pos  Pt     `json:"pos"`
	Note string `json:"note"`
	// Alt names a second candidate spot in words (not used by the runner; the lab picks one and moves it to Pos).
	Alt string `json:"alt,omitempty"`
}

// Encounter is the per-boss tactic as data (review boss-fight-review-2026-12-03 G1, G2, G10): no boss or class literal
// in Go reads it, the runner matches rows to scripts by Script.Name.
type Encounter struct {
	Boss string `json:"boss"`
	// Class and Style scope a row to a hero: Class is the combat profile's class key (data, internal/combat/classdata),
	// Style is "melee" (the profile has a melee block) or "caster" (it has none). Empty means any hero. Several rows may
	// share a boss when they differ in scope; the most specific matching row wins (pickEncounter).
	Class   string `json:"class,omitempty"`
	Style   string `json:"style,omitempty"`
	Enabled bool   `json:"enabled"`
	// OnByDefault makes the row effective with knob boss.retreat at 0; with the knob at 1 every enabled row is. The class
	// default lives here, as data, not in Go (user decision 2026-12-03: retreat on for the Paladin only).
	OnByDefault bool  `json:"onByDefault,omitempty"`
	Stage       Stage `json:"stage"`
	// PortalBeforePull: open a town portal at the staging point before the boss is looked for.
	PortalBeforePull bool `json:"portalBeforePull"`
	// Retreat is what a hurt hero does: "portal" walks back to the stage and takes the portal (town heal, potion refill,
	// return, re-engage); "walk-drink" walks back to the stage and drinks. RetreatPct is the life percent under which it
	// fires; MaxTrips caps the portal round trips of one run (the next one falls to the script's own lines).
	Retreat    string `json:"retreat"`
	RetreatPct int    `json:"retreatPct"`
	MaxTrips   int    `json:"maxTrips"`
	// NoRetreatBossPct, above 0, suppresses the row's retreat while the boss is seen under this life percent and the hero is still
	// above ChickenPct (card stageretreat; 25 of 25 RED retreat readings had her at 92 to 100 percent, and seed 6102 retreated at her
	// 12 and 1 percent with the hero at 37). 0 = retreat as before.
	NoRetreatBossPct int `json:"noRetreatBossPct,omitempty"`
	// ChickenPct is the fighter's leave-game line for this fight, distinct from combat.chickenPct. It applies only while
	// a staging portal is open, so leaving the game stays the last resort.
	ChickenPct int `json:"chickenPct"`
	// DrinkPct, when above 0, replaces the script's healing drink line (life percent) for this row; the knob boss.drinkPct wins over it.
	DrinkPct int `json:"drinkPct,omitempty"`
	// NoPotionRetreatPct, above 0, is the life percent under which the hero retreats while it holds no healing potion (it cannot drink,
	// so the portal trip restocks; card andfix P1). It never lowers the line: the row's line and the crowd line still apply.
	NoPotionRetreatPct int `json:"noPotionRetreatPct,omitempty"`
	// OwnExitBudget, above 0, is how many runs of this boss the hero may end itself (town portal, chicken, town trip) before the
	// quest board parks the chunk. 0 = no budget (Blood Raven has her own, knob brAttempts). A row may be a disabled stub:
	// the budget is read without the tactic being on.
	OwnExitBudget int `json:"ownExitBudget,omitempty"`
	// SliceMs shortens the Attack slice so the retreat line is read often enough (one Andariel hit is 17 to 28 percent
	// of a clvl 11 to 20 hero's life, V review G1 arithmetic).
	SliceMs int `json:"sliceMs"`
	// Kite "none" turns the script's kite step off for this fight (a caster without Teleport cannot outrun the boss and
	// every walk is a lost cast, review G4); empty keeps the script's own kite.
	Kite string `json:"kite,omitempty"`
	// CorpseRetrieve: after a death to this boss the hero goes back for its corpse (through the staging portal when it still
	// leads to the arena) instead of writing it off as "killed by a boss" (owner finding 2026-12-04: a real player recovers
	// the body and finishes the kill). Empty or false keeps the old rule.
	CorpseRetrieve bool `json:"corpseRetrieve,omitempty"`
	// StageFirst opens the staging portal at the arrival point BEFORE the door crowd is cleared (default: after it), and runs
	// the outer clear with the retreat line live. PullMinPct is the life percent under which the hero takes one top-up trip
	// through the portal before the pull (0 = none). Both apply only with knob boss.behaviour on (card bossbehaviour).
	// StageAt names the staging room (owner direction 2026-12-04): "arrival" is the room the hero arrives in, the stairs room (the
	// portal opens there first and the crowd is fought from it); "lair_door" is the old order (crowd first, portal after; the
	// sorceress row keeps it). Empty means "lair_door". The point itself is read at run time from where the hero arrived, never a
	// literal coordinate (Stage.At "arrival").
	StageAt string `json:"stageAt,omitempty"`
	// HoldRings are the radii (subtiles around the stage point) of the clear waves with Opts.Rings: the nearest room first, the hero
	// falls back to the stage point between rings (heal, top-up) and only then goes on to the next ring, so the crowd of the next
	// room is met in small groups and never at the lair door (the stairs room, the doorway, the crater room).
	HoldRings  []int `json:"holdRings,omitempty"`
	PullMinPct int   `json:"pullMinPct,omitempty"`
	// Crowd handling (card bossbehaviour, V clips: a clvl 14 hero lost 80 points of life in 20 to 40 s to the crowd at the lair
	// door and the 45 percent line fired at 21): with CrowdN or more living hostiles within CrowdRadius of the hero the retreat
	// line is CrowdRetreatPct instead of RetreatPct (0 = no crowd line). ClearSliceMs is the length of one outer-clear slice
	// (default four fight slices), MaxTopUps the heal trips allowed between waves of the outer clear (they do not use up MaxTrips).
	CrowdN          int `json:"crowdN,omitempty"`
	CrowdRadius     int `json:"crowdRadius,omitempty"`
	CrowdRetreatPct int `json:"crowdRetreatPct,omitempty"`
	ClearSliceMs    int `json:"clearSliceMs,omitempty"`
	MaxTopUps       int `json:"maxTopUps,omitempty"`
	// PullHoldMs is the short hold at the stage point before the pull (card andystage, idea from the Rush script of the Kolbot family, a
	// 3 s hold with a wide clear): with the portal open and the crowd cleared, anything that followed the hero to the stage point is
	// killed there for this long, so the boss is looked for with an empty room behind the hero. 0 = no hold. PullHoldRadius is the clear
	// radius (subtiles around the stage point) and is required when the hold is set. Opts.PullHold (knob boss.pullHold) switches it.
	PullHoldMs     int `json:"pullHoldMs,omitempty"`
	PullHoldRadius int `json:"pullHoldRadius,omitempty"`
	// Cure potions per boss (card bosscure, community sweep 2026-12-05 A28: guides carry 3 to 5 antidotes and drink one on arrival).
	// PreAntidotes is how many are drunk before the first attack (0 = the script's own single drink); CarryAntidotes is the stock
	// the town visits buy before the pull (0 = the gate's own count). The game adds 30 s per drink and the resist does not stack
	// (V read, docs/probes/drink-thresholds-2026-12-05.md), so more than one drink only lengthens the window. Read for any enabled
	// row, with the retreat tactic on or off.
	PreAntidotes   int `json:"preAntidotes,omitempty"`
	CarryAntidotes int `json:"carryAntidotes,omitempty"`
	// MercAntidotes (card mercantidote, Koolo: 4 antidotes for the hero, 8 with a merc) is the share added to the stock while a merc
	// lives and handed to the merc after the restock visit (Opts.MercShare, knob boss.mercShare). 0 = none.
	MercAntidotes int `json:"mercAntidotes,omitempty"`
	// RestockVisit (card stageonce, Koolo: arrive, portal out, restock, portal back, one fixed stand point) runs one restock trip through
	// the staging portal at the arrival, before the crowd and the pull, when the kit is short or the merc is owed its share. The hero
	// returns to the one fixed stand point (the stage point). Opts.Restock (knob boss.restockVisit) switches it.
	RestockVisit bool `json:"restockVisit,omitempty"`
	// PullMinPotions (card sorcstandoff, earned Sorceress seed 2710: the second try entered the lair with 3 healing potions while the
	// board gate wants 6, because the gate is read when the board starts the boss, not at the door) makes the restock visit also go
	// when the healing and rejuvenation potions held are fewer than this. 0 = no potion check at the door.
	PullMinPotions int `json:"pullMinPotions,omitempty"`
	// Modes holds optional per-mode value overrides (encmodes.go, ADR 0035); nil = the row as written for every mode.
	Modes *EncModes `json:"modes,omitempty"`
}

// retreatLine is the life percent under which the hero retreats now: the row's line, raised to the crowd line while a crowd
// stands around the hero.
func (e *Encounter) retreatLine(v View) int {
	line := e.RetreatPct
	if e.CrowdN > 0 && e.CrowdRetreatPct > line && e.crowdAround(v) >= e.CrowdN {
		line = e.CrowdRetreatPct
	}
	if e.NoPotionRetreatPct > line && v.Potions == 0 {
		line = e.NoPotionRetreatPct
	}
	return line
}

func (e *Encounter) crowdRadius() int {
	if e.CrowdRadius <= 0 {
		return 12
	}
	return e.CrowdRadius
}

// crowdAround counts the living hostile non-minion monsters within CrowdRadius (default 12) of the hero that are not the boss.
func (e *Encounter) crowdAround(v View) int {
	r := e.crowdRadius()
	n := 0
	for _, m := range v.Monsters {
		if m.Alive() && m.Hostile && !m.Minion && m.Pos.Dist(v.Pos) <= r && !strings.EqualFold(m.Name, e.Boss) {
			n++
		}
	}
	return n
}

// Hero is what a row is matched against: the combat profile's class key and whether it has a melee block.
type Hero struct {
	Class string
	Melee bool
	// Hardcore reads the winning row through Encounter.ForMode("hardcore") (ADR 0035). A row without a modes.hardcore block is
	// returned unchanged, so a false or true value alike changes nothing until a row carries values.
	Hardcore bool
}

func (h Hero) style() string {
	if h.Melee {
		return "melee"
	}
	return "caster"
}

// specificity is 0 for an unscoped row, 1 for a style row, 2 for a class row, -1 when the row does not fit the hero.
// A row naming both fits only when both match and ranks highest (3).
func (e Encounter) specificity(h Hero) int {
	n := 0
	if e.Style != "" {
		if e.Style != h.style() {
			return -1
		}
		n++
	}
	if e.Class != "" {
		if e.Class != h.Class {
			return -1
		}
		n += 2
	}
	return n
}

// Validate checks an enabled row; stubs may be partial.
func (e Encounter) Validate() error {
	if e.Boss == "" {
		return fmt.Errorf("encounter: row without a boss name")
	}
	if e.Stage.At != "arrival" && e.Stage.At != "point" {
		return fmt.Errorf("encounter %s: stage.at %q (want arrival or point)", e.Boss, e.Stage.At)
	}
	switch e.Style {
	case "", "melee", "caster":
	default:
		return fmt.Errorf("encounter %s: style %q (want melee, caster or empty)", e.Boss, e.Style)
	}
	switch e.Kite {
	case "", "none":
	default:
		return fmt.Errorf("encounter %s: kite %q (want none or empty)", e.Boss, e.Kite)
	}
	if e.PreAntidotes < 0 || e.PreAntidotes > 9 || e.CarryAntidotes < 0 || e.CarryAntidotes > 12 || e.PreAntidotes > e.CarryAntidotes && e.CarryAntidotes > 0 {
		return fmt.Errorf("encounter %s: preAntidotes %d / carryAntidotes %d out of range", e.Boss, e.PreAntidotes, e.CarryAntidotes)
	}
	if e.PullMinPotions < 0 || e.PullMinPotions > 16 || e.PullMinPotions > 0 && !e.RestockVisit {
		return fmt.Errorf("encounter %s: pullMinPotions %d (want 0 to 16, and restockVisit on)", e.Boss, e.PullMinPotions)
	}
	if e.MercAntidotes < 0 || e.MercAntidotes > 8 || e.MercAntidotes > 0 && e.CarryAntidotes <= 0 || e.RestockVisit && e.CarryAntidotes <= 0 {
		return fmt.Errorf("encounter %s: mercAntidotes %d / restockVisit need carryAntidotes > 0 (have %d)", e.Boss, e.MercAntidotes, e.CarryAntidotes)
	}
	if !e.Enabled {
		return nil
	}
	switch e.Retreat {
	case "portal":
		if e.MaxTrips < 1 {
			return fmt.Errorf("encounter %s: retreat portal needs maxTrips >= 1", e.Boss)
		}
		if !e.PortalBeforePull {
			return fmt.Errorf("encounter %s: retreat portal needs portalBeforePull", e.Boss)
		}
	case "walk-drink":
	default:
		return fmt.Errorf("encounter %s: retreat %q (want portal or walk-drink)", e.Boss, e.Retreat)
	}
	switch e.StageAt {
	case "", "arrival", "lair_door":
	default:
		return fmt.Errorf("encounter %s: stageAt %q (want arrival or lair_door)", e.Boss, e.StageAt)
	}
	for i, r := range e.HoldRings {
		if r <= 0 || i > 0 && r <= e.HoldRings[i-1] {
			return fmt.Errorf("encounter %s: holdRings must be positive and rising", e.Boss)
		}
	}
	if e.NoRetreatBossPct < 0 || e.NoRetreatBossPct > 100 {
		return fmt.Errorf("encounter %s: noRetreatBossPct %d out of range", e.Boss, e.NoRetreatBossPct)
	}
	if e.NoPotionRetreatPct < 0 || e.NoPotionRetreatPct > 100 {
		return fmt.Errorf("encounter %s: noPotionRetreatPct %d out of range", e.Boss, e.NoPotionRetreatPct)
	}
	if e.CrowdRetreatPct < 0 || e.CrowdRetreatPct > 100 || e.CrowdN < 0 || e.MaxTopUps < 0 || e.ClearSliceMs < 0 {
		return fmt.Errorf("encounter %s: crowd fields out of range", e.Boss)
	}
	if e.PullHoldMs < 0 || e.PullHoldMs > 0 && e.PullHoldRadius <= 0 || e.PullHoldRadius < 0 {
		return fmt.Errorf("encounter %s: pullHoldMs %d needs pullHoldRadius > 0 (have %d)", e.Boss, e.PullHoldMs, e.PullHoldRadius)
	}
	if e.PullMinPct < 0 || e.PullMinPct > 100 {
		return fmt.Errorf("encounter %s: pullMinPct %d (want 0 to 100)", e.Boss, e.PullMinPct)
	}
	if e.RetreatPct <= 0 || e.ChickenPct <= 0 || e.ChickenPct >= e.RetreatPct {
		return fmt.Errorf("encounter %s: want 0 < chickenPct < retreatPct, have %d, %d", e.Boss, e.ChickenPct, e.RetreatPct)
	}
	return nil
}

var (
	encOnce sync.Once
	encAll  []Encounter
	encRows map[string]Encounter
	encErr  error
)

// Encounters returns the unscoped rows (no class, no style) by boss name.
func Encounters() (map[string]Encounter, error) {
	encOnce.Do(func() {
		var f struct {
			Encounters []Encounter `json:"encounters"`
		}
		if encErr = json.Unmarshal(encountersJSON, &f); encErr != nil {
			return
		}
		encRows = map[string]Encounter{}
		seen := map[[3]string]bool{}
		for _, e := range f.Encounters {
			if encErr = e.Validate(); encErr != nil {
				return
			}
			if e.Modes != nil && e.Modes.Hardcore != nil {
				if _, encErr = e.ForMode("hardcore"); encErr != nil {
					return
				}
			}
			k := [3]string{e.Boss, e.Class, e.Style}
			if seen[k] {
				encErr = fmt.Errorf("encounter %s: two rows with class %q style %q", e.Boss, e.Class, e.Style)
				return
			}
			seen[k] = true
			encAll = append(encAll, e)
			if e.Class == "" && e.Style == "" {
				encRows[e.Boss] = e
			}
		}
	})
	return encRows, encErr
}

// Stager is the optional Actions extension for a staging portal. OpenPortal casts a town portal at the current position
// and stays; PortalTrip enters it, heals and refills in town and returns through it to the same spot. A script run
// whose Actions lacks it ignores the encounter row (today's behaviour). Adapter owner: the town and task layers (U).
type Stager interface {
	OpenPortal(ctx context.Context) error
	PortalTrip(ctx context.Context) error
}

// FightTuner is the optional Actions extension that lets a row replace the fighter's own leave-game line for the
// duration of the fight (G1). The returned func restores it.
type FightTuner interface {
	BossSurvival(chickenPct int) (restore func())
}

// pickEncounter returns the row of the boss that fits the hero best (class over style over unscoped). The winner decides
// even when it is disabled: a disabled scoped row switches the tactic off for that hero instead of falling through.
func pickEncounter(boss string, h Hero) (Encounter, bool, error) {
	if _, err := Encounters(); err != nil {
		return Encounter{}, false, err
	}
	best, bestN := Encounter{}, -1
	for _, e := range encAll {
		if !strings.EqualFold(e.Boss, boss) {
			continue
		}
		if n := e.specificity(h); n > bestN {
			best, bestN = e, n
		}
	}
	if bestN >= 0 && h.Hardcore {
		m, err := best.ForMode("hardcore")
		if err != nil {
			return Encounter{}, false, err
		}
		best = m
	}
	return best, bestN >= 0, nil
}

// CureFor returns the antidotes the picked enabled row of the boss drinks before the pull and the stock the town buys for it;
// ok is false without an enabled row (the caller keeps its own default, never a class guess).
func CureFor(bossName string, h Hero) (pre, carry int, ok bool) {
	e, found, err := pickEncounter(bossName, h)
	if err != nil || !found || !e.Enabled || (e.PreAntidotes == 0 && e.CarryAntidotes == 0) {
		return 0, 0, false
	}
	return e.PreAntidotes, e.CarryAntidotes, true
}

// StockFor is the antidote stock the town visits buy for the boss: the row's carry count plus its merc share while a merc lives
// (card mercantidote). ok is false without an enabled row; share reports the merc part.
func StockFor(bossName string, h Hero, mercAlive bool) (stock, share int, ok bool) {
	e, found, err := pickEncounter(bossName, h)
	if err != nil || !found || !e.Enabled || e.CarryAntidotes == 0 {
		return 0, 0, false
	}
	if mercAlive {
		share = e.MercAntidotes
	}
	return e.CarryAntidotes + share, share, true
}

// MercFeeder is the optional Actions extension that hands the merc n antidotes (the hero's cursor onto the merc, as with potions).
type MercFeeder interface {
	FeedMerc(ctx context.Context, antidotes int) error
}

// RetreatOn reports whether the staged retreat runs for the boss and hero: the picked row is enabled and either the knob
// forces every row on (force) or the row is on by default.
func RetreatOn(boss string, h Hero, force bool) bool {
	e, ok, err := pickEncounter(boss, h)
	return err == nil && ok && e.Enabled && (force || e.OnByDefault)
}

// CorpseRetrieveOn reports whether the picked row of the boss (killer name, matched case-insensitively) asks the hero to
// recover its corpse after dying to it. The row must be enabled; it does not depend on the retreat being on (a hero that
// died with the retreat off still wants its body back).
func CorpseRetrieveOn(bossName string, h Hero) bool {
	e, ok, err := pickEncounter(bossName, h)
	return err == nil && ok && e.Enabled && e.CorpseRetrieve
}

// CorpseRetrieveAt is CorpseRetrieveOn for a death inside the arena of a boss row (any killer: the crowd at the lair door
// kills as often as the boss does, V clips of card bossbehaviour): the hero's row for the boss whose stage area is area.
func CorpseRetrieveAt(area int, h Hero) bool {
	if area <= 0 {
		return false
	}
	if _, err := Encounters(); err != nil {
		return false
	}
	seen := map[string]bool{}
	for _, e := range encAll {
		if e.Stage.Area != area || seen[e.Boss] {
			continue
		}
		seen[e.Boss] = true
		if r, ok, err := pickEncounter(e.Boss, h); err == nil && ok && r.Enabled && r.CorpseRetrieve {
			return true
		}
	}
	return false
}

// encounter picks the enabled row for the script and hero, nil when none; a broken data file is noted and ignored.
func (r *runner) encounter(h Hero) *Encounter {
	e, ok, err := pickEncounter(r.s.Name, h)
	if err != nil {
		r.note("encounter data: %v", err)
		return nil
	}
	if !ok || !e.Enabled || !(r.o.RetreatForce || e.OnByDefault) {
		return nil
	}
	if e.Stage.Area != 0 && e.Stage.Area != r.s.Arena {
		r.note("encounter %s: stage area %d is not the arena %d, ignored", e.Boss, e.Stage.Area, r.s.Arena)
		return nil
	}
	return &e
}

// pickEncounter reads the row once, before the order of the staging steps is decided.
func (r *runner) pickEncounter(ctx context.Context) error {
	v, err := r.w.View(ctx)
	if err != nil {
		return err
	}
	r.enc = r.encounter(Hero{Class: v.Class, Melee: v.Melee, Hardcore: v.Hardcore})
	r.encPicked = true
	return nil
}

// restockVisit is the one staged restock trip at the arrival (card stageonce, mercantidote): with the portal open it goes to town
// when the antidote stock is short of the row's carry count (plus the merc share while a merc lives) or the life is under the
// pull line, hands the merc its share, and walks back to the one fixed stand point. It does not use up a retreat trip.
func (r *runner) restockVisit(ctx context.Context) error {
	e := r.enc
	if e == nil || !r.portal || !r.o.Restock || !e.RestockVisit {
		return nil
	}
	sg, ok := r.a.(Stager)
	if !ok {
		return nil
	}
	v, err := r.w.View(ctx)
	if err != nil {
		return err
	}
	share := 0
	if v.MercAlive && r.o.MercShare {
		share = e.MercAntidotes
	}
	want := e.CarryAntidotes + share
	potsShort := e.PullMinPotions > 0 && v.Potions < e.PullMinPotions
	if v.Antidotes >= want && (e.PullMinPct <= 0 || v.LifePct() >= e.PullMinPct) && !potsShort {
		return nil
	}
	r.phase("restock-visit")
	r.note("restock visit: %d antidotes of %d (merc share %d), life %d%%, potions %d of %d", v.Antidotes, want, share, v.LifePct(), v.Potions, e.PullMinPotions)
	if err := sg.PortalTrip(ctx); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		r.note("restock trip: %v", err)
		return passFatal(err)
	}
	if share > 0 {
		if mf, ok := r.a.(MercFeeder); ok {
			if err := mf.FeedMerc(ctx, share); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				r.note("feed merc: %v", err)
			}
		}
	}
	if p := r.stagePoint(); r.w != nil {
		if v2, err := r.w.View(ctx); err == nil && v2.Pos.Dist(p) > 6 {
			if err := r.a.GoTo(ctx, p); err != nil {
				r.note("stand point goto: %v", err)
			}
		}
	}
	return nil
}

func (r *runner) stagePoint() Pt {
	if r.enc.Stage.At == "point" {
		return r.enc.Stage.Pos
	}
	return r.st.Arrival
}

// stageUp opens the staging portal before the pull.
func (r *runner) stageUp(ctx context.Context) error {
	v, err := r.w.View(ctx)
	if err != nil {
		return err
	}
	if !r.encPicked {
		r.enc = r.encounter(Hero{Class: v.Class, Melee: v.Melee})
	}
	if r.enc == nil || !r.enc.PortalBeforePull {
		return nil
	}
	sg, ok := r.a.(Stager)
	if !ok || !v.HasTP || r.s.NoTP {
		r.note("staging portal skipped (stager %v, portal %v)", ok, v.HasTP)
		return nil
	}
	if v.TPCasts == 1 {
		// the staging cast would use the only one and the way home would be gone (Andariel recert, 19 trips ended no-portal)
		r.note("staging portal skipped (one cast left)")
		return nil
	}
	r.phase("stage")
	if p := r.stagePoint(); v.Pos.Dist(p) > 6 {
		if err := r.a.GoTo(ctx, p); err != nil {
			r.note("stage goto: %v", err)
		}
	}
	if err := sg.OpenPortal(ctx); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		r.note("staging portal: %v", err)
		return passFatal(err)
	}
	r.portal = true
	return nil
}

// RetreatYielder is the optional Actions extension that hands the fighter the row's retreat line for the staged fight (card
// sorcstandoff). The fighter asks line at every tick with the hero's life percent and a counter of the hostiles (the boss left
// out) within a radius; a true answer ends the attack or clear slice at once, so the runner reads its retreat line in game time
// and not only between slices (V earned Sorceress seed 2710: a 1 s wall slice ran 11 s of game time in the lockstep lab, life went
// 70 to 42 percent inside one slice and 42 to 0 inside the next, the 40 percent line was never read under it). The returned func
// removes the line.
type RetreatYielder interface {
	YieldBelow(line func(lifePct int, crowd func(radius int) int) bool) (restore func())
}

// tune applies the row's fighter line for this fight; the caller defers the returned restore.
func (r *runner) tune() func() {
	if r.enc == nil || !r.portal || r.enc.ChickenPct <= 0 {
		return func() {}
	}
	undo := []func(){}
	if t, ok := r.a.(FightTuner); ok {
		undo = append(undo, t.BossSurvival(r.enc.ChickenPct))
	}
	if y, ok := r.a.(RetreatYielder); ok && r.o.Behaviour {
		undo = append(undo, y.YieldBelow(r.yieldLine))
	}
	return func() {
		for i := len(undo) - 1; i >= 0; i-- {
			undo[i]()
		}
	}
}

// yieldLine answers the fighter: true when the row's portal retreat would fire now (the line, raised by the crowd line while a
// crowd stands around the hero) and a trip is left. It remembers the answer, so the next stageRetreat acts on it even when its own
// view reads the crowd a step later (no slice that ends and then does nothing).
func (r *runner) yieldLine(lifePct int, crowd func(radius int) int) bool {
	e := r.enc
	if e == nil || e.Retreat != "portal" || e.RetreatPct <= 0 || !r.portal || r.trips >= e.MaxTrips {
		return false
	}
	if _, ok := r.a.(Stager); !ok {
		return false
	}
	line := e.RetreatPct
	if e.CrowdN > 0 && e.CrowdRetreatPct > line && crowd != nil && crowd(e.crowdRadius()) >= e.CrowdN {
		line = e.CrowdRetreatPct
	}
	if lifePct < line && !r.bossNearlyDead(e, lifePct) {
		r.yielded = true
		return true
	}
	return false
}

func (r *runner) slice() time.Duration {
	if r.enc != nil && r.portal && r.enc.SliceMs > 0 {
		if d := time.Duration(r.enc.SliceMs) * time.Millisecond; d < r.o.Slice {
			return d
		}
	}
	return r.o.Slice
}

// stageRetreat is the retreat line of the row. It reports whether it acted; a false return leaves the decision to the
// script's own lines (escape, drink, chicken), which stay as the last resort once the trips are used up.
func (r *runner) stageRetreat(ctx context.Context, v View) (bool, error) {
	e := r.enc
	if e == nil || e.RetreatPct <= 0 {
		return false, nil
	}
	line := e.RetreatPct
	if r.o.Behaviour {
		line = e.retreatLine(v)
	}
	forced := r.yielded && e.Retreat == "portal" // the fighter ended its slice on this line (yieldLine)
	r.yielded = false
	if v.LifePct() >= line && !forced {
		return false, nil
	}
	if r.bossNearlyDead(e, v.LifePct()) {
		r.decide("hold", fmt.Sprintf("no retreat: boss under %d%%", e.NoRetreatBossPct), v)
		return false, nil
	}
	switch e.Retreat {
	case "portal":
		sg, ok := r.a.(Stager)
		if !ok || !r.portal || r.trips >= e.MaxTrips {
			return false, nil
		}
		r.trips++
		r.phase("stage-retreat")
		r.note("retreat %d/%d at %d%% life: back to the staging portal", r.trips, e.MaxTrips, v.LifePct())
		r.decide("retreat", fmt.Sprintf("stage line %d%% (forced %v), trip %d/%d", line, forced, r.trips, e.MaxTrips), v)
		if err := r.a.GoTo(ctx, r.stagePoint()); err != nil {
			r.note("stage goto: %v", err)
		}
		if err := sg.PortalTrip(ctx); err != nil {
			if ctx.Err() != nil {
				return true, ctx.Err()
			}
			r.note("portal trip: %v", err)
			return true, passFatal(err)
		}
		return true, nil
	case "walk-drink":
		if v.Potions == 0 || r.trips >= e.MaxTrips || !r.cool("stage-drink", 20*time.Second) {
			return false, nil
		}
		r.trips++
		r.phase("stage-retreat")
		r.decide("walk-drink", fmt.Sprintf("stage line %d%%, trip %d/%d", line, r.trips, e.MaxTrips), v)
		if err := r.a.GoTo(ctx, r.stagePoint()); err != nil {
			r.note("stage goto: %v", err)
		}
		return true, r.drink(ctx, v)
	}
	return false, nil
}

// noKite reports that the encounter row turns the script kite off.
func (r *runner) noKite() bool { return r.enc != nil && r.enc.Kite == "none" }

// OwnExitBudget returns the own-exit budget of the boss's unscoped row (0 = none).
func OwnExitBudget(name string) int {
	rows, err := Encounters()
	if err != nil {
		return 0
	}
	for _, e := range rows {
		if strings.EqualFold(e.Boss, name) {
			return e.OwnExitBudget
		}
	}
	return 0
}
