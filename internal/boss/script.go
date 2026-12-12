package boss

import (
	"context"
	"strings"
	"time"
)

// Match identifies the boss in the monster list. Any matching field is enough: Class for plain uniques (Andariel
// 156, Blood Raven 267), UniqueNo or Name for super uniques (Countess, Smith: the base class is shared with
// ordinary monsters, so prefer UniqueNo/Name there). Zero Class and negative UniqueNo are "unset".
type Match struct {
	Class    int
	UniqueNo int // -1 = unset
	Name     string
	// ClassOnly: the class belongs to this boss alone (monstats), so a monster of it without a name is the boss. V lab
	// drill.act2.summoner: the d2d lists the Summoner (class 250) with an empty name and the run never found him.
	ClassOnly bool
	// Prefer lists super unique numbers that win over other matches of the same class (Council leaders vs company).
	Prefer []int
}

// Preferred reports whether m is one of the Prefer super uniques.
func (x Match) Preferred(m Mon) bool {
	if m.UniqueNo < 0 {
		return false
	}
	for _, n := range x.Prefer {
		if n == m.UniqueNo {
			return true
		}
	}
	return false
}

// Is reports whether m is the boss.
func (x Match) Is(m Mon) bool {
	if x.Class > 0 && m.Class == x.Class && (m.Name != "" || x.Name == "" || x.ClassOnly) {
		return true
	}
	if x.UniqueNo >= 0 && m.UniqueNo == x.UniqueNo && m.UniqueNo >= 0 {
		return true
	}
	return x.Name != "" && strings.EqualFold(m.Name, x.Name)
}

// Anchor says where the fight happens. Preferred source is a preset (works for random layouts); Hint is a fixed
// world coordinate from Kolbot used only as a cross-check and as a last-resort walk target (S, U for 1.14d).
type Anchor struct {
	Preset   *PresetRef
	Also     []*PresetRef // tried in order when Preset is absent from the level
	Hint     *Pt
	Boss     bool // the boss unit itself is the anchor: no preset, wait/explore until it is in the monster list
	HintSlop int  // subtiles the resolved stand may differ from Hint before a note is recorded (default 60)
	// Teleport: the arena is islands over a void (Arcane Sanctuary), so walking cannot reach the anchor; when the
	// Actions value also implements Teleporter, hop there first and let GoTo cover the last stretch.
	Teleport bool
}

// Teleporter is the optional Actions extension for Teleport characters (nav.Navigator.TeleportTo).
type Teleporter interface {
	TeleportTo(ctx context.Context, p Pt) error
}

// PresetRef selects a preset and the stand point derived from it.
type PresetRef struct {
	Kind, ID int
	// Name matches a monster preset by its name when the ID differs between sources (the fork's layout read names the
	// superunique preset; the Kolbot ID is S): "The Countess" equals "Countess" and "countess".
	Name     string
	Off      Pt        // stand = preset.Pos + Off when no variant matches
	Variants []Variant // layouts told apart by the preset's X (Countess chest: 12565 / 12526)
}

// Variant maps one observed preset X to a stand point (absolute, from Kolbot, S).
type Variant struct {
	AtX   int
	Stand Pt
}

// StandPoint is a position used while fighting. Rel points are offsets from the boss spawn position (the first
// place the boss was seen), so they do not depend on the level's world origin; absolute ones are Kolbot values.
type StandPoint struct {
	Name          string
	Pos           Pt
	Rel           bool
	NeedsTeleport bool // docs/progression/bosses.md section 4: skipped when the character cannot teleport
}

// OuterClear is the pre-fight sweep around the arrival point.
type OuterClear struct {
	Radius int
	Budget time.Duration
	// MinHostiles > 0: sweep only when at least this many hostile monsters stand within Radius of the arrival point; fewer is no
	// crowd and the boss is looked for at once. MinLifePct > 0: sweep only at or above this life percent (a hurt hero walks on to
	// the retreat rules instead of starting a 90 s fight at the door).
	MinHostiles, MinLifePct int
}

// Lure pulls the boss towards the position the fight started from before attacking.
type Lure struct {
	Dist int           // wait until the boss is within this many subtiles
	Wait time.Duration // give up luring after this long (stationary bosses never come)
}

// Kite sidesteps between standing points while the boss is close.
type Kite struct {
	Range int           // act when the boss is closer than this
	Every time.Duration // minimum time between steps
	Away  int           // fallback: step this far straight away from the boss when no point fits
}

// RespKind is what a hazard makes the runner do.
type RespKind int

const (
	RespNone RespKind = iota
	RespAntidote
	RespStepAway
	RespClearAdds
	RespRetreat // walk back to where the fight started and drink
	RespDrink
	RespEscape // town portal
	RespAbort  // ErrAborted
)

// Response is one hazard reaction with its parameters.
type Response struct {
	Kind   RespKind
	Radius int           // StepAway: distance; ClearAdds: radius
	Budget time.Duration // ClearAdds: time cap
}

// Ctx is what a hazard sees.
type Ctx struct {
	V      View
	Boss   *Mon // nil before the boss was located
	St     *State
	Script *Script
}

// Hazard is a detector plus a response (docs/progression/bosses.md section 3). Evaluated each loop in list order,
// first one that fires and is off cooldown wins.
type Hazard struct {
	Name     string
	Detect   func(c Ctx) bool
	Do       Response
	Cooldown time.Duration
}

// ExitPlan is what happens after the kill and the loot.
type ExitPlan int

const (
	ExitStay ExitPlan = iota // the task layer decides (next step walks or portals)
	ExitTown                 // ToTown
)

// Hooks are optional callbacks for the integration. OnPhase and OnKill were removed (wiring2): nothing set them, and
// the run's phases and kill already come back in Result (Phases, Killed) where cmd/d2bot logs them.
type Hooks struct {
	BeforeAttack func(ctx context.Context, v View, b Mon) error // buffs (no script opens with Static Field: fixstatic)
}

// MercWatcher is the optional Actions extension that switches the fighter's merc watch (the merc-down leave rule) for a run
// whose script sets MercWatchOff. The returned func restores it.
type MercWatcher interface {
	MercWatch(on bool) (restore func())
}

// Script is one boss as data plus the shared runner (Run).
type Script struct {
	Name     string // task.BossXxx display name
	Act      int
	WP       int   // waypoint area the run starts from (0 = none)
	Route    []int // areas after the WP, crossed with ExitTo in order
	Arena    int   // final area
	Match    Match
	Anchor   Anchor
	Stand    []StandPoint
	Lure     *Lure
	Kite     *Kite
	Hazards  []Hazard
	MinLevel [3]int // clvl floor per difficulty; below it the run refuses (ErrTooWeak)
	Timeout  time.Duration
	// ExploreBudget overrides Opts.Explore for this script (the Barracks are big: V live, 90 s was not enough for the Smith).
	ExploreBudget time.Duration

	EscapePct        int  // life below this with no potions: town portal
	ChickenPct       int  // life below this: leave the game
	DrinkPct         int  // life below this: drink a healing potion (the script's own line, on top of combat's)
	PreAntidoteBelow int  // drink an antidote before the first attack when poison resist is below this and one exists
	NoTP             bool // Ancients style: never portal out
	// MercWatchOff turns the fighter's merc-down leave rule off from the arrival in the arena to the end of the run (MercWatcher):
	// a dead merc does not end the boss fight (Kolbot's Andariel script switches its merc watch off; owner direction 2026-12-06).
	MercWatchOff    bool
	MinPotions      int // approach refuses (ErrAborted) when the character carries fewer healing potions
	RouteMinLifePct int // after each route hop, life below this escapes (deep levels without a waypoint)
	// OuterClear kills the monsters around the arrival point before the boss is looked for (Blood Raven's outer skeletons
	// and zombies, SME section 3). Zero Radius = off.
	OuterClear OuterClear
	// RetreatPct: life below this with a potion left walks back to the arrival point (the entry, the nearest chokepoint
	// the script knows) and drinks. The MaxRetreats-th retreat of one run is a town portal instead, which ends the attempt.
	// 0 = off.
	RetreatPct, MaxRetreats int

	PostKillWait time.Duration // let minions show up before looting (prior-art 02: 2 s)
	PostClear    int           // radius cleared around the corpse before looting, 0 = none
	Loot         LootSpec      // Center is filled in with the boss position
	Exit         ExitPlan
}
