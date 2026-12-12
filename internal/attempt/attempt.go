// Package attempt classifies the end of one boss attempt into the three classes of the owner's reading of the pass rule
// (docs/journal.md, "Attempt classes"; design: docs/research/boss-kill-quality-and-leveler-2026-12-04.md section 2): a KILL, a
// BEHAVIOUR failure (counts against the build), a POWER shortfall (counts against the gate row) or VOID (rerun the seed).
// Pure and stdlib only, so the bot that writes the line and the reducer that reads old logs share one rule.
// A class of power must be shown positively; every ambiguous end is behaviour or void, never power.
package attempt

import (
	"slices"
	"strings"
)

// Classes.
const (
	Kill      = "kill"
	Behaviour = "behaviour"
	Power     = "power"
	Void      = "void"
)

// Causes (the closed set of the owner's brief). Detail narrows NeverStarted (gate, park, hold) and Misfire (cast, retreat, heal).
const (
	NeverStarted = "never_started"
	Nav          = "nav"
	LeftRoute    = "left_route"
	Stall        = "stall"
	Misfire      = "misfire"
	Harness      = "harness"
	DiedCorrect  = "died_behaving_correctly" // the only cause of class Power
)

// Paths of a boss kill or attempt: a board boss run, or the leveler's plain clear.
const (
	PathBoard   = "board"
	PathLeveler = "leveler"
)

// Phases of the boss runner that the rule reads (internal/boss/run.go phase names; V: grep of `phase("`).
const (
	phaseAttack  = "attack"
	phaseRetreat = "retreat"
	phaseLimit   = "retreat-limit"
)

// Input is what the end of a boss run shows.
type Input struct {
	Killed    bool
	Err       string   // the run's error text, "" when none
	Phases    []string // the runner's phases in order (boss.Result.Phases)
	OwnExit   bool     // the run was cut by the hero's own safety exit (portal, chicken, trip due): a counted behaviour miss
	Cancelled bool     // the run was cancelled from outside (a drink, a re-plan), not ended by itself
}

// Result is the class with its cause and a one-line reason.
type Result struct {
	Class, Cause, Detail, Why string
}

// Valid reports whether class, cause and detail are in the closed sets.
func Valid(class, cause, detail string) bool {
	switch class {
	case Kill:
		return cause == "" && detail == ""
	case Power:
		return cause == DiedCorrect && detail == ""
	case Behaviour, Void:
	default:
		return false
	}
	switch cause {
	case NeverStarted:
		return class == Behaviour && slices.Contains([]string{"gate", "park", "hold"}, detail)
	case Misfire:
		return class == Behaviour && slices.Contains([]string{"cast", "retreat", "heal"}, detail)
	case Nav, LeftRoute, Stall:
		return class == Behaviour
	case Harness:
		return class == Void
	}
	return false
}

// Classify applies the rule. Order: kill, outside cancel (void), then the error text, then the death rule.
func Classify(in Input) Result {
	has := func(p string) bool { return slices.Contains(in.Phases, p) }
	switch {
	case in.Killed:
		return Result{Class: Kill}
	case in.OwnExit:
		return Result{Class: Behaviour, Cause: Misfire, Detail: "retreat", Why: "the hero's own safety exit ended the run"}
	case in.Cancelled:
		return Result{Class: Void, Cause: Harness, Why: "cancelled from outside the run"}
	}
	e := strings.ToLower(in.Err)
	has2 := func(s ...string) bool {
		for _, x := range s {
			if strings.Contains(e, x) {
				return true
			}
		}
		return false
	}
	switch {
	case has2("nav:", "no path", "cut_off", "no exit"):
		return Result{Class: Behaviour, Cause: Nav, Why: "the arena was not reachable"}
	case has2("level below the script"):
		return Result{Class: Behaviour, Cause: NeverStarted, Detail: "gate", Why: "level below the script floor"}
	case has2("left the route or arena", "boss vanished alive", "boss not found"):
		return Result{Class: Behaviour, Cause: LeftRoute, Why: "left the route or lost the boss"}
	case has2("timed out"):
		return Result{Class: Behaviour, Cause: Stall, Why: "the run timed out without a kill"}
	case has2("aborted by a hazard"):
		return Result{Class: Behaviour, Cause: Misfire, Detail: "cast", Why: "a hazard rule aborted the run"}
	case has2("escaped to town"):
		return Result{Class: Behaviour, Cause: Misfire, Detail: "retreat", Why: "the safety portal ended the run"}
	case has2("character died", "left the game"):
		return death(in, has, has2("left the game"))
	case e == "":
		return Result{Class: Void, Cause: Harness, Why: "no kill and no error"}
	}
	return Result{Class: Void, Cause: Harness, Why: "unclassified error: " + trunc(in.Err, 80)}
}

// death is the rule of the owner's design doc section 2.3. Power only when every check held on this attempt: retreat fired
// and a trip completed (an attack phase after it), the hero was acting (an attack phase before the retreat), and for a left
// game the trips were all used. A run that never fired its retreat reads behaviour whether the rule was off or not crossed:
// the two cannot be told apart from the phases and neither is shown to be power. The "started where the rule says" check is
// not read here (U: Result has no staged flag); the staged runs carry the stage phase before any retreat.
func death(in Input, has func(string) bool, left bool) Result {
	if len(in.Phases) == 0 {
		return Result{Class: Void, Cause: Harness, Why: "death with no phase record: not shown to be correct behaviour"}
	}
	fired := slices.IndexFunc(in.Phases, func(p string) bool { return strings.HasSuffix(p, phaseRetreat) && p != phaseLimit })
	if fired < 0 {
		return Result{Class: Behaviour, Cause: Misfire, Detail: "retreat", Why: "died and the retreat rule never fired (off, or its line was never crossed: a rule change can move this)"}
	}
	acted := slices.Contains(in.Phases[:fired], phaseAttack)
	back := slices.Contains(in.Phases[fired+1:], phaseAttack)
	switch {
	case !acted:
		return Result{Class: Behaviour, Cause: Stall, Why: "the hero was not fighting before the retreat"}
	case !back:
		return Result{Class: Behaviour, Cause: Misfire, Detail: "heal", Why: "retreat fired and no completed trip came back to the fight"}
	case left && !has(phaseLimit):
		return Result{Class: Behaviour, Cause: Misfire, Detail: "retreat", Why: "left the game with retreat trips still unused"}
	}
	return Result{Class: Power, Cause: DiedCorrect, Why: "retreat fired, a trip completed, the hero kept fighting, and it still died"}
}

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
