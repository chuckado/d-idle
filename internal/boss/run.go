package boss

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"d2lod-bot/internal/nav"
)

// Opts tunes one run. Zero values take the defaults below.
type Opts struct {
	Poll        time.Duration // loop period (default 250 ms, the prior-art 02 locate poll)
	Slice       time.Duration // one Attack call (default 3 s)
	LocatePolls int           // polls for the boss at each step (default 16)
	Explore     time.Duration // exploration budget when the boss is still unseen (default 90 s)
	CanTeleport bool          // allow StandPoint.NeedsTeleport points
	// CanTeleportFn, if set, is asked at each use instead of CanTeleport: Teleport may be learned after the runner was built.
	CanTeleportFn func() bool
	Exit          *ExitPlan // overrides Script.Exit
	Hooks         Hooks
	// AndarielMinLevel overrides the Normal clvl floor of the Andariel script (Tuning.Boss.AndarielMinLevel); 0 = the script's own.
	AndarielMinLevel int
	// MaxRetreats overrides Script.MaxRetreats when above 0 (Tuning.Boss.BRMaxRetreats).
	MaxRetreats int
	// DrinkPct overrides the healing drink line of every boss fight when above 0 (Tuning.Boss.DrinkPct, knob boss.drinkPct).
	DrinkPct int
	// PreAntidotes is how many antidotes are drunk in a row before the first attack (Tuning.Boss.PreAntidotes, knob boss.preAntidotes):
	// 0 = the script's own single drink under PreAntidoteBelow, -1 = none. The game adds each drink's 30 s to the running state (V read, docs/probes/drink-thresholds-2026-12-05.md).
	PreAntidotes int
	// FloorOff, if set and true, skips the clvl floor of the script: the owner's one-shot try anyway (ADR 0030 amended 2026-11-24).
	FloorOff func() bool
	// RetreatForce (knob boss.retreat 1) turns every enabled encounter row on; without it only rows with onByDefault run.
	RetreatForce bool
	// Behaviour (knob boss.behaviour, default on) turns on the player-like order of card bossbehaviour for rows that ask for it:
	// the staging portal before the door crowd (Encounter.StageAt), the top-up trip before the pull (PullMinPct) and the
	// retreat line during the outer clear. Off is the order of before that card (outer clear, then the portal).
	Behaviour bool
	// Rings (knob boss.holdRings) clears the outer crowd in the rings of Encounter.HoldRings with a fall back to the stage point
	// between rings; off keeps the single sweep of Script.OuterClear.
	Rings bool
	// PullHold (knob boss.pullHold, default on) runs the row's short hold at the stage point before the boss is looked for
	// (Encounter.PullHoldMs); it needs the staging portal open and Behaviour on.
	PullHold bool
	// Restock (knob boss.restockVisit, default on) runs the row's one restock visit at the arrival portal (Encounter.RestockVisit, card
	// stageonce); MercShare (knob boss.mercShare, default on) adds the merc's antidote share to the stock and feeds it (card mercantidote).
	Restock, MercShare bool
	// Log, if set, receives one structured line per retreat, chicken, escape and potion abort (decision, docs/research/andariel-retreat-loop-diagnosis-2026-12-14.md). Logging only.
	Log func(msg string, kv ...any)
}

func (o Opts) canTeleport() bool {
	if o.CanTeleportFn != nil {
		return o.CanTeleportFn()
	}
	return o.CanTeleport
}

func (o Opts) withDefaults() Opts {
	if o.Poll <= 0 {
		o.Poll = 250 * time.Millisecond
	}
	if o.Slice <= 0 {
		o.Slice = 3 * time.Second
	}
	if o.LocatePolls <= 0 {
		o.LocatePolls = 16
	}
	if o.Explore <= 0 {
		o.Explore = 90 * time.Second
	}
	return o
}

// State is the per-run memory hazards and phases read.
type State struct {
	Arrival  Pt // where the player stood when the arena was reached
	Spawn    Pt // where the boss was first seen
	Stand    Pt // resolved anchor stand point (zero when none)
	Last     Mon
	standIdx int
	retreats int // RetreatPct retreats so far in this run
	lastKite time.Time
	cd       map[string]time.Time
}

// Result says what a run did.
type Result struct {
	Killed bool
	// BossMaxLife is the boss's max life in points when first seen (0 = not read), logged as the HP calibration of a script.
	BossMaxLife int
	Boss        string
	Loot        int
	Phases      []string
	Notes       []string
	Elapsed     time.Duration
}

type runner struct {
	s   *Script
	w   World
	a   Actions
	o   Opts
	st  State
	res Result
	t0  time.Time
	cur string

	encPicked bool       // enc was read before the staging order was decided
	enc       *Encounter // the boss's encounter row, nil = none (encounter.go)
	portal    bool       // the staging portal is open
	trips     int        // portal trips of this run
	heroPct   int        // hero life percent at the last view seen by seeHero; valid when heroSeen
	heroSeen  bool
	yielded   bool // the fighter ended a slice on the row's retreat line (yieldLine); the next stageRetreat acts on it
}

// Run executes the script from wherever the character is: in town, on the route, or already in the arena.
func Run(ctx context.Context, s *Script, w World, a Actions, o Opts) (Result, error) {
	r := &runner{s: s, w: w, a: a, o: o.withDefaults(), t0: w.Now()}
	r.st.cd = map[string]time.Time{}
	r.res.Boss = s.Name
	err := r.run(ctx)
	r.res.Elapsed = w.Now().Sub(r.t0)
	return r.res, err
}

// decide logs one boss-stage decision with both life percentages and the potion counts (logging only, nothing reads it):
// `boss decision boss=<name> kind=<retreat|walk-drink|chicken|escape|abort> reason=<why> bossLife=<pct|-1> heroLife=<pct> potions=<n> antidotes=<n>`.
func (r *runner) decide(kind, reason string, v View) {
	if r.o.Log == nil {
		return
	}
	bl := -1 // -1: the boss was not seen yet
	if r.st.Last.MaxLife > 0 || r.st.Last.LifePct > 0 {
		bl = r.st.Last.LifePct
	}
	r.o.Log("boss decision", "boss", r.s.Name, "kind", kind, "reason", reason, "bossLife", bl, "heroLife", v.LifePct(), "potions", v.Potions, "antidotes", v.Antidotes, "trips", r.trips)
}

func (r *runner) phase(name string) {
	if r.cur == name {
		return
	}
	r.cur = name
	r.res.Phases = append(r.res.Phases, name)
	if r.o.Log != nil && r.heroSeen && !r.bossHit() {
		// Why the hero is low at the first hit: its life at each phase before the boss was touched (card stageretreat).
		r.o.Log("boss phase", "boss", r.s.Name, "phase", name, "heroLife", r.heroPct, "bossHit", false)
	}
}

// seeHero remembers the hero's life for the phase line.
func (r *runner) seeHero(v View) {
	r.heroPct, r.heroSeen = v.LifePct(), true
}

// bossHit reports that the boss has been seen below full life, so the fight proper has begun.
func (r *runner) bossHit() bool {
	return r.st.Last.MaxLife > 0 && r.st.Last.LifePct < 100
}

// bossNearlyDead reports that the row's retreat is not worth taking: the boss is seen at under e.NoRetreatBossPct and the hero is
// still above the row's chicken line. A retreat resets nothing but the hero's potions and time, and a boss at 12 or 1 percent
// (seed 6102) is one or two hits from dead. The script's own drink, escape and chicken lines stay live.
func (r *runner) bossNearlyDead(e *Encounter, heroPct int) bool {
	if e.NoRetreatBossPct <= 0 || r.st.Last.MaxLife <= 0 || !r.st.Last.Alive() {
		return false
	}
	return r.st.Last.LifePct < e.NoRetreatBossPct && heroPct >= e.ChickenPct
}

func (r *runner) note(f string, args ...any) {
	r.res.Notes = append(r.res.Notes, fmt.Sprintf(f, args...))
}

func (r *runner) run(ctx context.Context) error {
	v, err := r.w.View(ctx)
	if err != nil {
		return err
	}
	if v.Dead {
		return ErrDead
	}
	if f := r.floor(v.Difficulty); f > 0 && v.Level < f && !(r.o.FloorOff != nil && r.o.FloorOff()) {
		return fmt.Errorf("%w: %s needs clvl %d, have %d", ErrTooWeak, r.s.Name, f, v.Level)
	}
	if err := r.approach(ctx, v); err != nil {
		return err
	}
	v, err = r.w.View(ctx)
	if err != nil {
		return err
	}
	r.st.Arrival = v.Pos
	if mw, ok := r.a.(MercWatcher); ok && r.s.MercWatchOff {
		defer mw.MercWatch(false)()
	}
	if r.o.Behaviour {
		if err := r.pickEncounter(ctx); err != nil {
			return err
		}
	}
	if r.stageFirst() {
		// the portal before the door crowd, a top-up trip when the walk down hurt, the crowd fought with the retreat line live
		if err := r.stageUp(ctx); err != nil {
			return err
		}
		if err := r.restockVisit(ctx); err != nil {
			return err
		}
		if err := r.topUp(ctx); err != nil {
			return err
		}
		if err := r.clearOuter(ctx); err != nil {
			return err
		}
	} else {
		if err := r.clearOuter(ctx); err != nil {
			return err
		}
		if err := r.stageUp(ctx); err != nil {
			return err
		}
		if err := r.restockVisit(ctx); err != nil {
			return err
		}
	}
	if err := r.pullHold(ctx); err != nil {
		return err
	}
	boss, err := r.locate(ctx)
	if err != nil {
		return err
	}
	r.st.Spawn, r.st.Last = boss.Pos, boss
	r.res.BossMaxLife = boss.MaxLife
	if boss.Alive() {
		if err := r.fight(ctx); err != nil {
			return err
		}
	}
	return r.finish(ctx)
}

// clearOuter sweeps the monsters around the arrival point before the boss is looked for (Script.OuterClear). A failed
// sweep is not a failed run; only the combat sentinels pass.
func (r *runner) clearOuter(ctx context.Context) error {
	oc := r.s.OuterClear
	if oc.Radius <= 0 {
		return nil
	}
	budget := oc.Budget
	if budget <= 0 {
		budget = 40 * time.Second
	}
	ringsOn := r.o.Rings && r.o.Behaviour && r.enc != nil && r.portal && len(r.enc.HoldRings) > 0
	if (oc.MinHostiles > 0 || oc.MinLifePct > 0) && !ringsOn {
		// with the ring clear the gate is off: the crowd of the next room is not in the unit list from the arrival room (V clips of
		// card bossbehaviour round 2: "stage,stage-heal,locate" with no outer clear at all), and the top-up already holds the life line
		v, err := r.w.View(ctx)
		if err != nil {
			return err
		}
		if oc.MinLifePct > 0 && v.LifePct() < oc.MinLifePct {
			r.note("outer clear skipped: life %d%% < %d%%", v.LifePct(), oc.MinLifePct)
			return nil
		}
		n := 0
		for _, m := range v.Monsters {
			if m.Alive() && m.Hostile && !m.Minion && m.Pos.Dist(r.st.Arrival) <= oc.Radius {
				n++
			}
		}
		if oc.MinHostiles > 0 && n < oc.MinHostiles {
			return nil
		}
		r.note("outer clear: %d hostiles within %d of the arrival", n, oc.Radius)
	}
	r.phase("outer-clear")
	if r.enc != nil && r.portal && r.o.Behaviour {
		return r.clearOuterStaged(ctx, oc, budget)
	}
	if err := r.a.ClearAround(ctx, r.st.Arrival, oc.Radius, budget); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return passFatal(err)
	}
	return nil
}

// clearOuterStaged is the outer clear with the staging portal open: the fighter runs in staged mode (no escape of its own, the
// row's leave line) and the clear is cut into slices so the retreat line of the row is read between them (a trip through the
// portal heals and returns, then the sweep goes on). A slice that ends early means nothing is left to clear.
func (r *runner) clearOuterStaged(ctx context.Context, oc OuterClear, budget time.Duration) error {
	defer r.tune()()
	end := r.w.Now().Add(budget)
	step := 4 * r.slice()
	if r.enc.ClearSliceMs > 0 {
		step = time.Duration(r.enc.ClearSliceMs) * time.Millisecond
	}
	if r.o.Rings && len(r.enc.HoldRings) > 0 {
		return r.clearRings(ctx, oc, step)
	}
	topUps := 0
	for r.w.Now().Before(end) {
		if err := ctx.Err(); err != nil {
			return err
		}
		v, err := r.w.View(ctx)
		if err != nil {
			return err
		}
		r.seeHero(v)
		if v.Dead {
			return ErrDead
		}
		if acted, err := r.stageRetreat(ctx, v); err != nil {
			return err
		} else if acted {
			continue
		}
		if done, err := r.waveTopUp(ctx, v, &topUps); err != nil {
			return err
		} else if done {
			continue
		}
		t0 := r.w.Now()
		if err := r.a.ClearAround(ctx, r.st.Arrival, oc.Radius, step); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return passFatal(err)
		}
		if r.w.Now().Sub(t0) < step*3/4 {
			// nothing left to clear: one last look at the life line, the crowd may have taken the hero under it
			v, err := r.w.View(ctx)
			if err != nil {
				return err
			}
			r.seeHero(v)
			if v.Dead {
				return ErrDead
			}
			if acted, err := r.stageRetreat(ctx, v); err != nil {
				return err
			} else if acted {
				continue
			}
			if done, err := r.waveTopUp(ctx, v, &topUps); err != nil {
				return err
			} else if done {
				return nil // the wave is cleared and the hero is healed: on to the boss
			}
			return nil
		}
	}
	return nil
}

// pullHold is the short hold at the stage point before the pull (Encounter.PullHoldMs): the retreat line is read first, then the
// hero clears around the stage point for the row's time, so followers die at the portal and not at the boss. It does nothing
// without the open portal, the behaviour switch, the knob or a row that asks for it.
func (r *runner) pullHold(ctx context.Context) error {
	e := r.enc
	if e == nil || !r.o.PullHold || !r.o.Behaviour || !r.portal || e.PullHoldMs <= 0 {
		return nil
	}
	v, err := r.w.View(ctx)
	if err != nil {
		return err
	}
	r.seeHero(v)
	if v.Dead {
		return ErrDead
	}
	if acted, err := r.stageRetreat(ctx, v); err != nil || acted {
		return err
	}
	r.phase("pull-hold")
	defer r.tune()()
	if err := r.a.ClearAround(ctx, r.stagePoint(), e.PullHoldRadius, time.Duration(e.PullHoldMs)*time.Millisecond); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return passFatal(err)
	}
	return nil
}

// waveTopUp: between waves (nobody close), life under the row's PullMinPct and heal trips left (MaxTopUps): one trip through the
// portal. It reports whether it went.
func (r *runner) waveTopUp(ctx context.Context, v View, used *int) (bool, error) {
	e := r.enc
	if e == nil || e.MaxTopUps <= 0 || *used >= e.MaxTopUps || e.PullMinPct <= 0 || v.LifePct() >= e.PullMinPct || e.crowdAround(v) != 0 {
		return false, nil
	}
	sg, ok := r.a.(Stager)
	if !ok {
		return false, nil
	}
	*used++
	r.phase("stage-heal")
	r.note("top-up between waves at %d%% life (%d of %d)", v.LifePct(), *used, e.MaxTopUps)
	if err := sg.PortalTrip(ctx); err != nil {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		r.note("top-up trip: %v", err)
		return false, passFatal(err)
	}
	return true, nil
}

// stageFirst: the row asks for the portal before the door crowd and the behaviour switch is on.
func (r *runner) stageFirst() bool {
	return r.o.Behaviour && r.enc != nil && r.enc.StageAt == "arrival"
}

// topUp is the pre-pull heal: with the portal open and the life under the row's PullMinPct, one trip through the portal
// (town heal, potion refill, return) before the door crowd or the boss is touched. It does not use up a retreat trip.
func (r *runner) topUp(ctx context.Context) error {
	e := r.enc
	if e == nil || !r.portal || e.PullMinPct <= 0 {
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
	if v.LifePct() >= e.PullMinPct {
		return nil
	}
	r.phase("stage-heal")
	r.note("top-up before the pull at %d%% life (row line %d%%)", v.LifePct(), e.PullMinPct)
	if err := sg.PortalTrip(ctx); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		r.note("top-up trip: %v", err)
		return passFatal(err)
	}
	return nil
}

// retreat walks back to the arrival point and drinks. The MaxRetreats-th call leaves instead (town portal, else chicken):
// a second retreat in one attempt means the fight is lost at this level and a same-level retry would only burn potions.
func (r *runner) retreat(ctx context.Context, v View) error {
	r.st.retreats++
	max := r.s.MaxRetreats
	if r.o.MaxRetreats > 0 {
		max = r.o.MaxRetreats
	}
	if max > 0 && r.st.retreats >= max {
		r.note("retreat %d/%d: leaving the fight", r.st.retreats, max)
		r.decide("retreat", fmt.Sprintf("retreat limit %d/%d, leaving", r.st.retreats, max), v)
		r.phase("retreat-limit")
		return r.escape(ctx, v)
	}
	r.phase("retreat")
	r.note("retreat %d: back to the entry %d,%d", r.st.retreats, r.st.Arrival.X, r.st.Arrival.Y)
	r.decide("retreat", fmt.Sprintf("life %d%% < script line %d%%", v.LifePct(), r.s.RetreatPct), v)
	if err := r.a.GoTo(ctx, r.st.Arrival); err != nil {
		r.note("retreat: %v", err)
	}
	return r.drink(ctx, v)
}

func clampDiff(d int) int {
	if d < 0 {
		return 0
	}
	if d > 2 {
		return 2
	}
	return d
}

// approach brings the character into the arena: Travel to the WP when it is on no leg of the chain, then ExitTo
// along the route.
func (r *runner) approach(ctx context.Context, v View) error {
	s := r.s
	if v.Area == s.Arena {
		return nil
	}
	r.phase("approach")
	if need := v.PotionFloor(s.MinPotions); s.MinPotions > 0 && v.Potions < need {
		r.decide("abort", fmt.Sprintf("potions %d < need %d", v.Potions, need), v)
		return fmt.Errorf("%w: %s needs %d potions, have %d", ErrAborted, s.Name, need, v.Potions)
	}
	chain := s.Route
	if s.WP > 0 {
		chain = append([]int{s.WP}, s.Route...)
	}
	idx := -1
	for i, a := range chain {
		if a == v.Area {
			idx = i
		}
	}
	if idx < 0 {
		first := s.Arena
		if s.WP > 0 {
			first = s.WP
		}
		if err := r.a.Travel(ctx, first); err != nil {
			return r.routeFail(ctx, fmt.Errorf("boss: travel to %d: %w", first, err))
		}
		nv, err := r.w.View(ctx)
		if err != nil {
			return err
		}
		if nv.Area == s.Arena {
			return nil
		}
		if nv.Area != first {
			return fmt.Errorf("%w: wanted area %d, in %d", ErrLeftArena, first, nv.Area)
		}
		idx = 0
	}
	for i := idx + 1; i < len(chain); i++ {
		if r.overdue() {
			return r.routeFail(ctx, ErrTimeout)
		}
		if err := r.a.ExitTo(ctx, chain[i]); err != nil {
			return r.routeFail(ctx, fmt.Errorf("boss: exit to %d: %w", chain[i], err))
		}
		nv, err := r.w.View(ctx)
		if err != nil {
			return err
		}
		if nv.Dead {
			return ErrDead
		}
		if nv.Area != chain[i] {
			return fmt.Errorf("%w: wanted area %d, in %d", ErrLeftArena, chain[i], nv.Area)
		}
		if s.RouteMinLifePct > 0 && nv.LifePct() < s.RouteMinLifePct {
			r.note("route life %d%% in area %d", nv.LifePct(), nv.Area)
			return r.escape(ctx, nv)
		}
	}
	return nil
}

// overdue is true once approach and locate together used the script's whole time budget (the fight has its own).
func (r *runner) overdue() bool {
	t := r.s.Timeout
	if t <= 0 {
		t = 10 * time.Minute
	}
	return !r.w.Now().Before(r.t0.Add(t))
}

// routeFail turns a failed hop into an abort to town when the character is inside the dungeon and can leave: a
// stuck walker deep in a level with no waypoint is worse off than a retry from town. The original error is kept.
func (r *runner) routeFail(ctx context.Context, cause error) error {
	if ctx.Err() != nil || errors.Is(cause, ErrDead) {
		return cause
	}
	v, err := r.w.View(ctx)
	if err != nil || v.Dead || v.Area == r.s.WP || v.Area <= 0 || !v.HasTP || r.s.NoTP {
		return cause
	}
	inRoute := v.Area == r.s.Arena
	for _, a := range r.s.Route {
		inRoute = inRoute || a == v.Area
	}
	if !inRoute {
		return cause
	}
	if terr := r.a.ToTown(ctx); terr != nil {
		r.note("abort to town failed: %v", terr)
		return cause
	}
	r.note("route failed in area %d, went to town: %v", v.Area, cause)
	return cause
}

func (r *runner) find(v View) (Mon, bool) {
	var alive, dead, deadPref *Mon
	for i := range v.Monsters {
		m := &v.Monsters[i]
		if !r.s.Match.Is(*m) {
			continue
		}
		pref := r.s.Match.Preferred(*m)
		switch {
		case m.Alive() && pref:
			return *m, true
		case m.Alive():
			if alive == nil {
				alive = m
			}
		case pref:
			deadPref = m
		default:
			dead = m
		}
	}
	switch {
	case alive != nil:
		return *alive, true
	case deadPref != nil:
		return *deadPref, true
	case dead != nil:
		return *dead, true
	}
	return Mon{}, false
}

func (r *runner) poll(ctx context.Context, n int) (Mon, bool, error) {
	for i := 0; i < n; i++ {
		v, err := r.w.View(ctx)
		if err != nil {
			return Mon{}, false, err
		}
		if v.Dead {
			return Mon{}, false, ErrDead
		}
		if v.Area != r.s.Arena {
			return Mon{}, false, ErrLeftArena
		}
		if m, ok := r.find(v); ok {
			return m, true, nil
		}
		if i < n-1 {
			if err := r.w.Sleep(ctx, r.o.Poll); err != nil {
				return Mon{}, false, err
			}
		}
	}
	return Mon{}, false, nil
}

// anchorWalkRetries and anchorProgress: one GoTo is capped (nav.walkTimeoutSec, 120 s) and a long maze path, the Arcane
// Sanctuary from the waypoint to the Summoner, needs more than one. A walk that failed but brought the hero at least
// anchorProgress subtiles nearer is issued again, up to anchorWalkRetries more times, until the run itself is overdue.
const (
	anchorWalkRetries = 8
	anchorProgress    = 30
)

// gotoAnchor walks to p, re-issuing the walk while each failed attempt still moved the hero (act2summoner, run
// 20261213-144314: the Paladin walk in area 74 ran into the 2 minute cap and the run gave up on the Summoner). The
// retry stops when the hero left the level (a pocket escape to town ends in nav.ErrLevelChanged: p means nothing there),
// on an error that no walk fixes (dead, aborted, not in game) and when the walk did not move the hero at all. Moved
// counts in any direction: a pad hop or a way round an arm of the maze can end farther from p in a straight line
// (review 2026-12-13 M5); anchorWalkRetries bounds it.
func (r *runner) gotoAnchor(ctx context.Context, p Pt) error {
	v0, _ := r.w.View(ctx)
	err := r.a.GoTo(ctx, p)
	for i := 0; err != nil && i < anchorWalkRetries && ctx.Err() == nil && !r.overdue(); i++ {
		if errors.Is(err, nav.ErrLevelChanged) || errors.Is(err, nav.ErrDead) || errors.Is(err, nav.ErrAborted) || errors.Is(err, nav.ErrNotInGame) {
			break
		}
		v, verr := r.w.View(ctx)
		if verr != nil || v.Dead || v.Area != v0.Area || v.Pos.Dist(v0.Pos) < anchorProgress {
			break
		}
		v0 = v
		err = r.a.GoTo(ctx, p)
	}
	return err
}

// locate finds the boss: look, walk to the preset stand point, look, walk to the hint, look, explore, look.
func (r *runner) locate(ctx context.Context) (Mon, error) {
	r.phase("locate")
	var anchorErr error // the walk to the spawn point failed (not cancelled): "not found" then means "unreachable"
	var anchorAt Pt
	try := func(n int) (Mon, bool, error) { return r.poll(ctx, n) }
	if m, ok, err := try(1); err != nil || ok {
		return m, err
	}
	an := r.s.Anchor
	if an.Preset == nil {
		_, _ = r.w.Presets(ctx) // diagnostics only: the adapter logs the level's monster presets (V live need: where is the Smith)
	}
	if an.Preset != nil {
		ps, err := r.w.Presets(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return Mon{}, ctx.Err()
			}
			r.note("presets: %v", err)
		}
		p, ok := resolvePreset(an.Preset, ps)
		for i := 0; !ok && i < len(an.Also); i++ {
			p, ok = resolvePreset(an.Also[i], ps)
		}
		if ok {
			r.st.Stand = p
			r.checkHint(p)
			if tp, ok := r.a.(Teleporter); ok && an.Teleport {
				if err := tp.TeleportTo(ctx, p); err != nil {
					r.note("teleport to anchor: %v", err)
				}
			}
			if err := r.gotoAnchor(ctx, p); err != nil {
				r.note("goto anchor: %v", err)
				if ctx.Err() == nil {
					anchorErr, anchorAt = err, p
				}
			}
			if m, ok, err := try(r.o.LocatePolls); err != nil || ok {
				return m, err
			}
		} else {
			r.note("preset %d/%d not found", an.Preset.Kind, an.Preset.ID)
		}
	}
	if r.overdue() {
		return Mon{}, ErrTimeout
	}
	if an.Hint != nil {
		if err := r.a.GoTo(ctx, *an.Hint); err != nil {
			r.note("goto hint: %v", err)
		}
		if m, ok, err := try(r.o.LocatePolls / 2); err != nil || ok {
			return m, err
		}
	}
	if r.overdue() {
		return Mon{}, ErrTimeout
	}
	var found Mon
	seen := false
	stop := func() bool {
		v, err := r.w.View(ctx)
		if err != nil {
			return true
		}
		found, seen = r.find(v)
		return seen
	}
	if err := r.a.Explore(ctx, r.exploreBudget(), stop); err != nil && ctx.Err() != nil {
		return Mon{}, ctx.Err()
	}
	if seen {
		return found, nil
	}
	if an.Preset == nil {
		_, _ = r.w.Presets(ctx) // diagnostics: presets revealed by the exploration
	}
	if m, ok, err := try(r.o.LocatePolls); err != nil || ok {
		return m, err
	}
	if v, err := r.w.View(ctx); err == nil {
		r.note("monsters in view: %s", monsterSummary(v.Monsters))
	}
	if anchorErr != nil {
		return Mon{}, fmt.Errorf("%w: its spawn point %v could not be reached (%v)", ErrBossNotFound, anchorAt, anchorErr)
	}
	return Mon{}, ErrBossNotFound
}

// monsterSummary lists the distinct class, unique number and name of the monsters in view (at most 16), so a "boss not
// found" says what stood there instead (V need: the Smith of the Barracks, lab run 2026-11-23).
func monsterSummary(ms []Mon) string {
	seen := map[string]int{}
	var order []string
	for _, m := range ms {
		k := fmt.Sprintf("%d/%d/%q", m.Class, m.UniqueNo, m.Name)
		if seen[k] == 0 {
			order = append(order, k)
		}
		seen[k]++
	}
	if len(order) > 16 {
		order = order[:16]
	}
	for i, k := range order {
		order[i] = fmt.Sprintf("%s x%d", k, seen[k])
	}
	return strings.Join(order, ", ")
}

func (r *runner) checkHint(p Pt) {
	h := r.s.Anchor.Hint
	if h == nil {
		return
	}
	slop := r.s.Anchor.HintSlop
	if slop <= 0 {
		slop = 60
	}
	if d := p.Dist(*h); d > slop {
		r.note("preset stand %v is %d from the Kolbot hint %v (layout or origin differs)", p, d, *h)
	}
}

func resolvePreset(ref *PresetRef, ps []Preset) (Pt, bool) {
	for _, p := range ps {
		if p.Kind != ref.Kind || (p.ID != ref.ID && !(ref.Name != "" && sameName(p.Name, ref.Name))) {
			continue
		}
		for _, v := range ref.Variants {
			if abs(p.Pos.X-v.AtX) <= 2 {
				return v.Stand, true
			}
		}
		return Pt{p.Pos.X + ref.Off.X, p.Pos.Y + ref.Off.Y}, true
	}
	return Pt{}, false
}

// sameName compares monster names ignoring case, spaces and a leading "the".
func sameName(a, b string) bool {
	norm := func(x string) string {
		x = strings.ToLower(strings.Join(strings.Fields(x), ""))
		return strings.TrimPrefix(x, "the")
	}
	return a != "" && b != "" && norm(a) == norm(b)
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func (r *runner) cool(name string, d time.Duration) bool {
	now := r.w.Now()
	if t, ok := r.st.cd[name]; ok && now.Before(t) {
		return false
	}
	r.st.cd[name] = now.Add(d)
	return true
}

func (r *runner) escape(ctx context.Context, v View) error {
	r.decide("escape", fmt.Sprintf("hasTP %v noTP %v", v.HasTP, r.s.NoTP), v)
	if r.s.NoTP || !v.HasTP {
		if err := r.a.Chicken(ctx); err != nil {
			return err
		}
		return ErrChicken
	}
	if err := r.a.ToTown(ctx); err != nil {
		return err
	}
	return ErrEscaped
}

func (r *runner) fight(ctx context.Context) error {
	s := r.s
	timeout := s.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	deadline := r.w.Now().Add(timeout)
	var lureEnd time.Time
	if s.Lure != nil {
		lureEnd = r.w.Now().Add(s.Lure.Wait)
	}
	missed, fails, buffed, chases := 0, 0, false, 0
	defer r.tune()()
	lured := s.Lure == nil
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !r.w.Now().Before(deadline) {
			return ErrTimeout
		}
		v, err := r.w.View(ctx)
		if err != nil {
			return err
		}
		r.seeHero(v)
		if v.Dead {
			return ErrDead
		}
		if v.Area != s.Arena {
			return ErrLeftArena
		}
		boss, ok := r.find(v)
		if !ok {
			// A killed boss may disappear from the table at once: treat a boss last seen nearly dead as dead.
			if missed++; missed >= 3 {
				if r.st.Last.LifePct <= 10 {
					return nil
				}
				// Out of the client's unit list is not dead: walk to where she was last seen, a few times.
				if chases < 3 && r.st.Last.Pos != (Pt{}) {
					chases++
					r.note("boss left the unit list; walking to its last position %d,%d (%d)", r.st.Last.Pos.X, r.st.Last.Pos.Y, chases)
					if err := r.a.GoTo(ctx, r.st.Last.Pos); err != nil && ctx.Err() != nil {
						return ctx.Err()
					}
					missed = 0
					continue
				}
				return ErrBossLost
			}
			if err := r.w.Sleep(ctx, r.o.Poll); err != nil {
				return err
			}
			continue
		}
		missed = 0
		r.st.Last = boss
		if !boss.Alive() {
			return nil
		}
		life := v.LifePct()
		if acted, err := r.stageRetreat(ctx, v); acted {
			if err != nil {
				return err
			}
			continue
		}
		if s.ChickenPct > 0 && life < s.ChickenPct && !v.Hardcore && (v.Potions > 0 || v.HasTP) {
			// softcore reflex (card earnedreflex, owner 2026-12-14): potion, else town portal, else the fight goes on; the
			// game is left only with neither (the branch below). A potion on cooldown is not a reason to leave.
			if v.Potions > 0 {
				if r.cool("drink", 1500*time.Millisecond) {
					r.phase("reflex-drink")
					if err := r.drink(ctx, v); err != nil {
						return err
					}
					continue
				}
			} else {
				r.phase("reflex-portal")
				return r.escape(ctx, v)
			}
		} else if s.ChickenPct > 0 && life < s.ChickenPct {
			r.phase("chicken")
			r.decide("chicken", fmt.Sprintf("life %d%% < chicken %d%%, no potion, no portal", life, s.ChickenPct), v)
			if err := r.a.Chicken(ctx); err != nil {
				return err
			}
			return ErrChicken
		}
		// With potions left, escape only when life is critical: weak potions do not outheal a boss (V live: Combi died
		// drinking minor potions, i2 2026-10-29).
		if s.EscapePct > 0 && life < s.EscapePct && (v.Potions == 0 || life < s.EscapePct/2) {
			r.phase("escape")
			return r.escape(ctx, v)
		}
		if s.RetreatPct > 0 && life < s.RetreatPct && v.Potions > 0 && r.cool("retreat", 20*time.Second) {
			if err := r.retreat(ctx, v); err != nil {
				return err
			}
			continue
		}
		if dl := r.drinkLine(); dl > 0 && life < dl && v.Potions > 0 && r.cool("drink", 1500*time.Millisecond) {
			if err := r.drink(ctx, v); err != nil {
				return err
			}
			continue
		}
		c := Ctx{V: v, Boss: &boss, St: &r.st, Script: s}
		fired := false
		for _, h := range s.Hazards {
			if !h.Detect(c) || !r.cool("h:"+h.Name, h.Cooldown) {
				continue
			}
			r.phase("hazard:" + h.Name)
			if err := r.respond(ctx, h.Do, v, boss); err != nil {
				return err
			}
			fired = true
			break
		}
		if fired {
			continue
		}
		if !lured {
			r.phase("lure")
			if v.Pos.Dist(r.st.Arrival) > 10 {
				if err := r.a.GoTo(ctx, r.st.Arrival); err != nil {
					r.note("lure goto: %v", err)
				}
			}
			if boss.Pos.Dist(v.Pos) <= s.Lure.Dist || !r.w.Now().Before(lureEnd) {
				lured = true
			} else if err := r.w.Sleep(ctx, r.o.Poll); err != nil {
				return err
			}
			continue
		}
		if k := s.Kite; k != nil && !v.Melee && !r.noKite() && boss.Pos.Dist(v.Pos) < k.Range && r.w.Now().Sub(r.st.lastKite) >= k.Every {
			r.phase("kite")
			r.st.lastKite = r.w.Now()
			if err := r.kite(ctx, v, boss); err != nil {
				r.note("kite: %v", err)
			}
			continue
		}
		r.phase("attack")
		if !buffed {
			buffed = true
			if s.PreAntidoteBelow > 0 && v.PoisonRes < s.PreAntidoteBelow && v.Antidotes > 0 && r.o.PreAntidotes >= 0 {
				n := r.o.PreAntidotes // the knob wins; 0 asks the encounter row (bosscure), then the script's one drink
				if n == 0 {
					n, _, _ = CureFor(r.s.Name, Hero{Class: v.Class, Melee: v.Melee})
				}
				for i := 0; i < max(n, 1) && i < v.Antidotes; i++ {
					if err := r.a.Antidote(ctx); err != nil {
						r.note("pre antidote: %v", err)
						break
					}
				}
			}
			if f := r.o.Hooks.BeforeAttack; f != nil {
				if err := f(ctx, v, boss); err != nil {
					r.note("before attack: %v", err)
				}
			}
		}
		t := r.w.Now()
		err = r.a.Attack(ctx, boss.ID, r.slice())
		switch {
		case err == nil:
			fails = 0
		case errors.Is(err, ErrEscaped), errors.Is(err, ErrChicken), errors.Is(err, ErrDead):
			return err
		case ctx.Err() != nil:
			return ctx.Err()
		default:
			if fails++; fails >= 5 {
				return fmt.Errorf("boss: attack failed %d times: %w", fails, err)
			}
		}
		if r.w.Now().Sub(t) < r.o.Poll/2 {
			if err := r.w.Sleep(ctx, r.o.Poll); err != nil {
				return err
			}
		}
	}
}

func (r *runner) respond(ctx context.Context, rs Response, v View, boss Mon) error {
	switch rs.Kind {
	case RespAntidote:
		if err := r.a.Antidote(ctx); err != nil {
			r.note("antidote: %v", err)
			return passFatal(err)
		}
	case RespStepAway:
		from := boss.Pos
		if d, ok := nearestDanger(v, DangerPoisonCloud, 1<<20); ok {
			from = d.Pos
		}
		if err := r.a.GoTo(ctx, awayPoint(v.Pos, from, rs.Radius)); err != nil {
			r.note("step away: %v", err)
		}
	case RespClearAdds:
		if err := r.a.ClearAround(ctx, v.Pos, rs.Radius, rs.Budget); err != nil {
			return passFatal(err)
		}
	case RespRetreat:
		if err := r.a.GoTo(ctx, r.st.Arrival); err != nil {
			r.note("retreat: %v", err)
		}
		if v.Potions > 0 {
			return r.drink(ctx, v)
		}
	case RespDrink:
		if v.Potions > 0 {
			return r.drink(ctx, v)
		}
	case RespEscape:
		return r.escape(ctx, v)
	case RespAbort:
		return ErrAborted
	}
	return nil
}

// drink drinks one healing potion. A failed drink (the belt count was stale, the column is empty) is not fatal by
// itself, but when life is already under the escape line it leaves the fight instead of carrying on without healing.
func (r *runner) drink(ctx context.Context, v View) error {
	err := r.a.DrinkHealing(ctx)
	if err == nil {
		return nil
	}
	if fe := passFatal(err); fe != nil {
		return fe
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	r.note("drink failed: %v", err)
	if r.s.EscapePct > 0 && v.LifePct() < r.s.EscapePct {
		r.phase("escape")
		return r.escape(ctx, v)
	}
	return nil
}

// passFatal keeps the sentinel errors of a combat call and drops the rest (a failed clear is not a failed run).
func passFatal(err error) error {
	for _, e := range []error{ErrEscaped, ErrChicken, ErrDead} {
		if errors.Is(err, e) {
			return err
		}
	}
	return nil
}

func (r *runner) kite(ctx context.Context, v View, boss Mon) error {
	k := r.s.Kite
	n := len(r.s.Stand)
	for i := 0; i < n; i++ {
		sp := r.s.Stand[(r.st.standIdx+i)%n]
		if sp.NeedsTeleport && !r.o.canTeleport() {
			continue
		}
		p := sp.Pos
		if sp.Rel {
			p = Pt{r.st.Spawn.X + sp.Pos.X, r.st.Spawn.Y + sp.Pos.Y}
		}
		if p.Dist(boss.Pos) < k.Range || p.Dist(v.Pos) < 3 {
			continue
		}
		r.st.standIdx = (r.st.standIdx + i + 1) % n
		return r.a.GoTo(ctx, p)
	}
	if k.Away > 0 {
		return r.a.GoTo(ctx, awayPoint(v.Pos, boss.Pos, k.Away))
	}
	return nil
}

// questDropTries and questDropWait bound the wait for a quest item that lies on the ground a moment after the boss died.
const (
	questDropTries = 3
	questDropWait  = 3 * time.Second
)

func (r *runner) finish(ctx context.Context) error {
	s := r.s
	r.res.Killed = true
	r.phase("loot")
	if s.PostKillWait > 0 {
		if err := r.w.Sleep(ctx, s.PostKillWait); err != nil {
			return err
		}
	}
	if s.PostClear > 0 {
		if err := r.a.ClearAround(ctx, r.st.Last.Pos, s.PostClear, 25*time.Second); err != nil {
			if fe := passFatal(err); fe != nil {
				return fe
			}
		}
	}
	spec := s.Loot
	spec.Center = r.st.Last.Pos
	if spec.Radius == 0 {
		spec.Radius = 25
	}
	n, err := r.a.Loot(ctx, spec)
	for try := 1; err == nil && n == 0 && len(spec.Quest) > 0 && try <= questDropTries; try++ {
		// Quest drops can land a moment after the death animation (and a kill by the army, with no cast of the hero's own,
		// ends the fight earlier than one by the hero): look again a few times before giving up.
		r.note("quest item %v not picked up; retry %d of %d", spec.Quest, try, questDropTries)
		if err := r.w.Sleep(ctx, questDropWait); err != nil {
			return err
		}
		n, err = r.a.Loot(ctx, spec)
		if err == nil && n == 0 && try == questDropTries {
			r.note("quest item %v still missing", spec.Quest)
		}
	}
	r.res.Loot = n
	if err != nil {
		return fmt.Errorf("boss: loot: %w", err)
	}
	exit := s.Exit
	if r.o.Exit != nil {
		exit = *r.o.Exit
	}
	if exit == ExitTown {
		r.phase("exit")
		return r.a.ToTown(ctx)
	}
	return nil
}

func (r *runner) exploreBudget() time.Duration {
	if r.s.ExploreBudget > 0 {
		return r.s.ExploreBudget
	}
	return r.o.Explore
}

// floor is the clvl floor of the script in difficulty d; the Andariel knob replaces the Normal one.
func (r *runner) floor(d int) int {
	if r.s.Name == NameAndariel && clampDiff(d) == 0 && r.o.AndarielMinLevel > 0 {
		return r.o.AndarielMinLevel
	}
	return r.s.MinLevel[clampDiff(d)]
}

// clearRings clears the outer crowd ring by ring around the stage point (Encounter.HoldRings). Inside a ring the sweep is sliced
// like clearOuterStaged (the retreat line and the between-wave top-up are read between slices); after a ring the hero walks back
// to the stage point and heals when it is under the row's pull line, so the next room is met fresh and the fight stays at the
// stairs side of the doorway.
func (r *runner) clearRings(ctx context.Context, oc OuterClear, step time.Duration) error {
	e := r.enc
	topUps := 0
	for _, ring := range e.HoldRings {
		end := r.w.Now().Add(2 * oc.Budget)
		for r.w.Now().Before(end) {
			if err := ctx.Err(); err != nil {
				return err
			}
			v, err := r.w.View(ctx)
			if err != nil {
				return err
			}
			r.seeHero(v)
			if v.Dead {
				return ErrDead
			}
			if acted, err := r.stageRetreat(ctx, v); err != nil {
				return err
			} else if acted {
				continue
			}
			if done, err := r.waveTopUp(ctx, v, &topUps); err != nil {
				return err
			} else if done {
				continue
			}
			t0 := r.w.Now()
			if err := r.a.ClearAround(ctx, r.stagePoint(), ring, step); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				return passFatal(err)
			}
			if r.w.Now().Sub(t0) < step*3/4 {
				break // the ring is clear
			}
		}
		r.phase("hold-ring")
		r.note("ring %d clear, back to the stage point", ring)
		if err := r.a.GoTo(ctx, r.stagePoint()); err != nil {
			r.note("stage goto: %v", err)
		}
		v, err := r.w.View(ctx)
		if err != nil {
			return err
		}
		if _, err := r.waveTopUp(ctx, v, &topUps); err != nil {
			return err
		}
	}
	return nil
}

// drinkLine is the life percent below which the fight drinks a healing potion: the knob, else the encounter row, else the script.
func (r *runner) drinkLine() int {
	switch {
	case r.o.DrinkPct > 0:
		return r.o.DrinkPct
	case r.enc != nil && r.enc.DrinkPct > 0:
		return r.enc.DrinkPct
	}
	return r.s.DrinkPct
}
