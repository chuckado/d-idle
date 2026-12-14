package bot

import (
	"strings"
	"time"
)

// routineTrip reports a restock-only trip: potions without a sell, stash or identify chore, not an emergency and not a merc errand.
// Only these count against, and are held by, knob town.tripMaxPerHour (card andfix P2).
func routineTrip(plan ChorePlan, emergency bool) bool {
	return !emergency && plan.Potions && !plan.Sell && !plan.Stash && !plan.Identify && !strings.Contains(plan.Reason, "merc")
}

// tripCapHeld says the routine potion trip is refused now: knob town.tripMaxPerHour trips already started in the last game hour.
func (r *Runner) tripCapHeld(plan ChorePlan, emergency bool, now time.Time) bool {
	n := r.e.Tune.Town.TripMaxPerHour
	if n <= 0 || !routineTrip(plan, emergency) {
		return false
	}
	r.obMu.Lock()
	defer r.obMu.Unlock()
	keep := r.ob.tripStarts[:0]
	for _, t := range r.ob.tripStarts {
		if now.Sub(t) < time.Hour {
			keep = append(keep, t)
		}
	}
	r.ob.tripStarts = keep
	if len(keep) < n {
		return false
	}
	if now.Sub(r.ob.tripCapLogged) >= time.Minute {
		r.ob.tripCapLogged = now
		r.e.Log.Info("town trip held", "reason", "cap", "tripReason", plan.Reason, "startedLastHour", len(keep), "cap", n)
	}
	return true
}

// noteRoutineTrip records the start of a routine potion trip for the cap.
func (r *Runner) noteRoutineTrip(plan ChorePlan, emergency bool, now time.Time) {
	if r.e.Tune.Town.TripMaxPerHour <= 0 || !routineTrip(plan, emergency) {
		return
	}
	r.obMu.Lock()
	r.ob.tripStarts = append(r.ob.tripStarts, now)
	r.obMu.Unlock()
}
