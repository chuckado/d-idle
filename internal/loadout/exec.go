package loadout

import (
	"fmt"
	"slices"

	"d2lod-bot/internal/delivery"
)

// Situation is the combat state the word predicates read (card wordsexec). The Fighter fills it from what it already
// reads each tick; it knows no class and no skill. A field the Fighter could not read keeps its "unknown" value, and a
// predicate on an unknown value does not hold: a word only ever narrows.
type Situation struct {
	LifePct int // hero life percent, -1 unknown
	ManaPct int // hero mana percent, -1 unknown

	// Fight is false outside a fight (no fresh target, no hostile list): every fight predicate is then false.
	Fight          bool
	Target         bool    // a current target
	TargetDist     float64 // subtiles from the hero
	TargetChampion bool
	TargetBoss     bool // named unique or boss
	TargetElite    bool // unique, champion or minion of a unique
	CastsOnTarget  int  // attack casts at the current target so far
	Crowd          int  // hostiles close around the hero (the crowd radius of the safety rules)
	Nearest        float64
	NearestKnown   bool // at least one hostile, Nearest is its distance
}

// Unknown is the situation with nothing read: no word holds.
func Unknown() Situation { return Situation{LifePct: -1, ManaPct: -1} }

// evals are the engine code of the active predicates; TestActivePredicatesHaveEvaluators keeps them in step.
var evals = map[string]func(c delivery.Cond, s Situation) bool{
	"targetIs": func(c delivery.Cond, s Situation) bool {
		if !s.Fight || !s.Target {
			return false
		}
		for _, k := range c.Kinds {
			if (k == "champion" && s.TargetChampion) || (k == "boss" && s.TargetBoss) || (k == "elite" && s.TargetElite) {
				return true
			}
		}
		return false
	},
	"crowdAtLeast":       func(c delivery.Cond, s Situation) bool { return s.Fight && s.Crowd >= c.N },
	"heroLifeBelowPct":   func(c delivery.Cond, s Situation) bool { return s.LifePct >= 0 && s.LifePct < c.N },
	"castsOnTargetBelow": func(c delivery.Cond, s Situation) bool { return s.Fight && s.Target && s.CastsOnTarget < c.N },
	"manaAbovePct":       func(c delivery.Cond, s Situation) bool { return s.ManaPct >= 0 && s.ManaPct > c.N },
	"enemyWithin": func(c delivery.Cond, s Situation) bool {
		return s.Fight && s.NearestKnown && s.Nearest <= float64(c.N)
	},
	"targetDistAbove": func(c delivery.Cond, s Situation) bool {
		return s.Fight && s.Target && s.TargetDist > float64(c.N)
	},
}

// Holds evaluates one condition. A predicate without engine code never holds.
func Holds(c delivery.Cond, s Situation) bool {
	ev, ok := evals[c.Pred]
	return ok && slices.Contains(activePredicates, c.Pred) && ev(c, s)
}

// Eligible reports whether a slot applies in s: every condition holds (a slot without conditions always applies).
func Eligible(sl delivery.Slot, s Situation) bool {
	_, failed := FirstFailing(sl, s)
	return !failed
}

// FirstFailing returns the first condition of the slot that does not hold in s (the executor and the editor's preview
// share it, so the preview names the word that kept a row out).
func FirstFailing(sl delivery.Slot, s Situation) (delivery.Cond, bool) {
	for _, c := range sl.Conds {
		if !Holds(c, s) {
			return c, true
		}
	}
	return delivery.Cond{}, false
}

// Narrow returns the rotation without the slots whose conditions do not hold in s; the order of the rest is kept, so
// the first applicable slot still fires. A rotation without conditions is returned as it is.
func Narrow(r delivery.Rotation, s Situation) delivery.Rotation {
	if !slices.ContainsFunc(r.Slots, func(sl delivery.Slot) bool { return len(sl.Conds) > 0 }) {
		return r
	}
	out := delivery.Rotation{Slots: make([]delivery.Slot, 0, len(r.Slots))}
	for _, sl := range r.Slots {
		if Eligible(sl, s) {
			out.Slots = append(out.Slots, sl)
		}
	}
	return out
}

// fallbackProblem is no_fallback: an own list with attack slots must keep one without a word, so a fight in which no
// word holds still has an attack. The basic attack row of the editor is such a slot.
func fallbackProblem(f *File, caps *Caps) []Problem {
	attacks, plain := 0, 0
	for _, s := range f.Slots {
		if u, _ := caps.Use(s.Skill); u.Role != delivery.RoleAttack {
			continue
		}
		attacks++
		if len(s.When) == 0 {
			plain++
		}
	}
	if attacks == 0 || plain > 0 {
		return nil
	}
	return []Problem{{CodeNoFallback, -1, fmt.Sprintf("all %d attack slots have a word: keep one without", attacks)}}
}
