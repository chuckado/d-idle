package bot

import (
	"context"
	"errors"
	"fmt"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/nav"
)

// Waypoint bookkeeping and the opportunistic activation (NAVSTALL). A waypoint only works after the character touched
// it; the save reader knows the state of earlier sessions, the runner remembers what it touched itself.

// WaypointToucher is the optional Mover capability behind the opportunistic activation (nav.ActivateWaypointNear).
type WaypointToucher interface {
	ActivateWaypointNear(ctx context.Context, maxDist float64) (bool, error)
}

// WaypointDrainer is the optional Mover capability that reports waypoints the navigator touched on its own
// (the town's waypoint-to-town trip, nav.DrainActivated).
type WaypointDrainer interface{ DrainActivated() []int }

// drainTouched moves what the navigator touched into the runner's memory.
func (r *Runner) drainTouched(s *d2.Snapshot) {
	if dr, ok := r.d.Mover.(WaypointDrainer); ok && s != nil && s.Player != nil {
		if a := dr.DrainActivated(); len(a) > 0 {
			r.markTouched(s, a...)
		}
	}
}

const (
	wpTouchMaxDist = 70               // subtiles: only a waypoint this close is worth a detour
	wpTouchGap     = 20 * time.Second // between two looks at the same area
	wpFailedFor    = 10 * time.Minute // a waypoint trip that failed is not repeated for this long
	wpFailedShort  = 45 * time.Second // a walk or panel fault on the way to the waypoint: one retry after the walk cooldown
	wpHubTries     = 3                // hub waypoints tried inside one wpHub call
	wpTouchTries   = 3                // failed touches per area and difficulty before the bot stops trying
)

type wpKey struct{ diff, area int }

// wpState is loopState's waypoint memory; it survives new games (activation belongs to the character).
type wpState struct {
	touched map[wpKey]bool      // touched by this runner
	failed  map[wpKey]time.Time // a waypoint trip to this area failed: not before this time
	tries   map[wpKey]int       // failed opportunistic touches
	next    map[wpKey]time.Time // earliest next look
}

func (w *wpState) init() {
	if w.touched == nil {
		w.touched, w.failed, w.tries, w.next = map[wpKey]bool{}, map[wpKey]time.Time{}, map[wpKey]int{}, map[wpKey]time.Time{}
	}
}

// noteWpFailed remembers a failed waypoint trip. Only nav.ErrNoWaypoint (the click did nothing: the waypoint is not
// active) closes the row for wpFailedFor; a walk or panel fault gets the short memory, so one pocket stall on the way to
// the Lut Gholein waypoint does not make a working waypoint unusable for ten minutes.
func (r *Runner) noteWpFailed(s *d2.Snapshot, area int, err error) {
	r.loop.wp.init()
	d := wpFailedShort
	if errors.Is(err, nav.ErrNoWaypoint) {
		d = wpFailedFor
	}
	r.loop.wp.failed[wpKey{diffOf(s), area}] = r.e.Clock.Now().Add(d)
}

func diffOf(s *d2.Snapshot) int {
	if s == nil || s.Player == nil {
		return 0
	}
	return int(s.Player.Difficulty)
}

// activeWaypoints returns the areas whose waypoint is known active and whether the bot has a reader for that at all.
func (r *Runner) activeWaypoints(s *d2.Snapshot) (map[int]bool, bool) {
	out := map[int]bool{}
	known := false
	r.drainTouched(s)
	if td := r.d.Task; td != nil && td.Quests != nil {
		if v, ok := td.Quests.Read(diffOf(s)); ok {
			known = true
			for a, on := range v.WPs {
				if on {
					out[a] = true
				}
			}
		}
	}
	r.syncTaskGame()
	r.loop.task.mu.Lock()
	for a, on := range r.loop.task.wp {
		if on {
			out[a] = true
		}
	}
	r.loop.task.mu.Unlock()
	r.loop.wp.init()
	for k := range r.loop.wp.touched {
		if k.diff == diffOf(s) {
			out[k.area] = true
		}
	}
	return out, known
}

func (r *Runner) markTouched(s *d2.Snapshot, areas ...int) {
	r.loop.wp.init()
	for _, a := range areas {
		k := wpKey{diffOf(s), a}
		fresh := !r.loop.wp.touched[k]
		r.loop.wp.touched[k] = true
		delete(r.loop.wp.failed, k)
		if fresh {
			r.probeWaypointActive(s, a)
		}
		if h := r.wpHook; fresh && h != nil && k.diff == 0 {
			h(a, r.areaName(a))
		}
	}
}

// SetWaypointHook registers fn to hear of every waypoint this runner touches for the first time in Normal (area id and
// name; the save reader's older state is not reported). Call it before the runner starts; fn runs on the loop goroutine
// and must not block. The watch wiring uses it for the tally and the Codex (docs/codex.md).
func (r *Runner) SetWaypointHook(fn func(areaID int, name string)) { r.wpHook = fn }

// wpTripWorthTrying: false when a waypoint trip to area would only burn a panel round trip (about 20 s: the click on
// a never touched waypoint does nothing, V live i4 soak 2026-10-29) because it is known to be inactive or failed lately.
func (r *Runner) wpTripWorthTrying(s *d2.Snapshot, area int, active map[int]bool, known bool) bool {
	r.loop.wp.init()
	if r.e.Clock.Now().Before(r.loop.wp.failed[wpKey{diffOf(s), area}]) {
		return false
	}
	return !known || active[area] || r.d.Plan.IsTown(area)
}

// touchWaypointHere activates the waypoint of the area the character stands in when it is close, nothing hostile is
// near and the waypoint is not known active. Cheap when there is nothing to do: one map lookup and a rate limit.
func (r *Runner) touchWaypointHere(ctx context.Context) {
	tc, ok := r.d.Mover.(WaypointToucher)
	s := r.latest()
	if !ok || s == nil || s.Player.InTown() || !r.d.Plan.Waypoints[s.Player.Area] {
		return
	}
	area, key := s.Player.Area, wpKey{diffOf(s), s.Player.Area}
	r.loop.wp.init()
	now := r.e.Clock.Now()
	if r.loop.wp.tries[key] >= wpTouchTries {
		r.probeWaypointSkip(area, "touch tries used up")
		return
	}
	if now.Before(r.loop.wp.next[key]) {
		return
	}
	if active, _ := r.activeWaypoints(s); active[area] {
		return
	}
	if n := r.hostileNear(s, r.e.Tune.Bot.ClearRadius); n > 0 {
		r.probeWaypointSkip(area, fmt.Sprintf("hostile within %d (%d)", r.e.Tune.Bot.ClearRadius, n))
		return
	}
	r.loop.wp.next[key] = now.Add(wpTouchGap)
	touched, err := tc.ActivateWaypointNear(ctx, wpTouchMaxDist)
	switch {
	case err != nil:
		if ctx.Err() == nil {
			r.loop.wp.tries[key]++
			r.e.Log.Info("waypoint activation failed", "area", area, "name", r.areaName(area), "err", err)
		}
	case !touched:
		r.probeWaypointSkip(area, fmt.Sprintf("waypoint not within %d", wpTouchMaxDist))
	case touched:
		r.markTouched(s, area)
		r.e.Log.Info(fmt.Sprintf("wp: activated %d", area), "name", r.areaName(area), "how", "in passing")
	}
}
