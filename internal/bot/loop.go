package bot

import (
	"context"
	"d2lod-bot/internal/gclock"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"sync/atomic"
	"time"

	"d2lod-bot/internal/boss"
	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/event"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/launch"
	"d2lod-bot/internal/resource"
	"d2lod-bot/internal/task"
)

// Run is the runner's goroutine: it blocks until ctx ends or a fatal error stops the bot (then it returns that error,
// after the Error event with Fatal set was emitted). Call Stop before cancelling ctx to finish in town.
func (r *Runner) Run(ctx context.Context) error {
	r.e.Log.Info("bot runner started", "profile", r.cfg.Profile)
	r.lastStep.Store(time.Now().UnixNano())
	wctx, stopWatch := context.WithCancel(ctx)
	defer stopWatch()
	go r.watchSched(wctx)
	for {
		r.mu.Lock()
		fatal := r.fatal
		if fatal == nil {
			fatal = r.crash
		}
		r.mu.Unlock()
		if fatal != nil {
			return fatal
		}
		if ctx.Err() != nil {
			return nil
		}
		acted := r.safeStep(ctx)
		if !acted || r.noTimeLoop(r.e.Clock.Now()) {
			r.pause(ctx, time.Duration(r.e.Tune.Bot.TickMs)*time.Millisecond)
		}
		r.lastStep.Store(time.Now().UnixNano())
	}
}

// noTimeSteps is how many acting steps in a row may end at the same game time before the runner forces a tick.
const noTimeSteps = 200

// noTimeLoop counts acting steps that did not advance the game clock and reports true (and logs the state) when
// noTimeSteps ran in a row: under lockstep the clock only moves when the bot waits, so such a loop freezes the run for
// hours (seed 6111, 2026-12-11). It is the generic guard behind the per-path pauses; any step that moved time resets it.
func (r *Runner) noTimeLoop(now time.Time) bool {
	if !now.Equal(r.noTimeAt) {
		r.noTimeAt, r.noTimeN = now, 0
		return false
	}
	r.noTimeN++
	if r.noTimeN < noTimeSteps {
		return false
	}
	r.noTimeN = 0
	l := &r.loop
	r.e.Log.Warn("no-time loop: acting steps without game time passing; forcing a tick", "steps", noTimeSteps,
		"farmPending", l.farm.pending, "recovery", r.recoveryActive(), "levelSlice", l.levelSlice, "cleared", len(l.cleared))
	return true
}

// pause sleeps d in slices so a cancelled ctx or a control change is noticed quickly; in the field it is watched
// (fieldpause.go, bot.fieldPauseWatch).
func (r *Runner) pause(ctx context.Context, d time.Duration) { r.waitIn(ctx, d, false) }

// step runs one decision and at most one action. It reports whether an action ran (false: the caller sleeps a tick).
func (r *Runner) step(ctx context.Context) bool {
	r.ackReset()
	if r.frozenStep() {
		return false // the game is frozen: nothing is read, nothing acts, no clock runs (freeze.go)
	}
	r.applySettings()
	snap := r.poll()
	r.pumpLadder()
	c := r.control()
	if g := r.gameEvent(); g != nil {
		r.gameLost(ctx, c, g.Event)
		return true
	}
	if c.gen != r.loop.gen {
		if c.goal != nil && r.betweenGoals(ctx, snap) {
			return true // the game was restarted: read everything again before the goal starts
		}
		r.resetForGoal(c)
	}
	if why := r.stuckCheck(r.e.Clock.Now()); why != "" && c.goal != nil {
		r.escalate(ctx, c, why, errStuck)
		return true
	}
	if snap == nil {
		return r.notInGame(ctx, c)
	}
	r.noteMode(snap)
	r.invTick(snap, c)
	p := snap.Player
	r.obMu.Lock()
	pending := r.ob.deathPending
	r.ob.deathPending = false
	r.obMu.Unlock()
	if pending { // also when the respawn was faster than a tick
		r.openRecovery()
	}
	if isDead(p) {
		return r.deathWait(c)
	}
	active := c.goal != nil && !c.paused && !r.parkedBoard.Load() && !r.noProfile.Load()
	r.townStall(snap, active)
	r.townLoop(snap, active)
	if r.fieldStall(ctx, snap, active, c) {
		return true
	}
	if r.campaignStall(ctx, snap, active) {
		return true
	}
	if r.droughtCheck(ctx, snap, c) {
		return true
	}
	if r.loop.rec != nil {
		return r.finishRecovery(ctx, snap, c)
	}
	if r.corpseTownStep(ctx, snap) {
		return true
	}
	if r.resetStep(ctx, snap, c) {
		return true
	}
	if c.goal == nil {
		return r.noGoal(ctx, snap, c)
	}
	if acted, parked := r.noProfilePark(ctx, snap, c); parked {
		return acted
	}
	if r.errorWait(snap) {
		return false
	}
	if r.guardedExit(ctx, snap, c) {
		return true
	}
	if c.paused && r.levelerResume(snap) {
		c.paused = false
	}
	if c.paused && r.autoResumed() {
		c.paused = false
	}
	if c.paused {
		// Never fall through to the goal while paused: with a monster in reach the old code ran the goal (state
		// clearing) until the guard cancelled it, and the status flapped paused/clearing every tick (soak 2026-10-29).
		r.setState(StatePaused, "Paused")
		if r.safeToPause(snap) {
			r.hazard(ctx, snap)
		} else {
			r.pausedFight(ctx, snap)
		}
		return false
	}
	return r.runGoalShadowed(ctx, snap, c)
}

// betweenGoals asks the recycler (Deps.Recycle) whether the game should be restarted now. Only in town with nothing hostile
// near and no panel open; never mid-goal. It reports whether the game was restarted (or half-restarted).
func (r *Runner) betweenGoals(ctx context.Context, snap *d2.Snapshot) bool {
	if r.d.Recycle == nil || snap == nil || snap.Player == nil || !snap.Player.InTown() || isDead(snap.Player) ||
		r.hostileNear(snap, r.e.Tune.Bot.ClearRadius) > 0 || snap.UI.BlockingPanelOpen() {
		return false
	}
	if r.d.RecycleDue != nil {
		if due, _ := r.d.RecycleDue(); !due {
			return false
		}
	}
	rctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	r.setState(StateRecovering, "Restarting the game (recycle)")
	did, why, err := r.d.Recycle(rctx)
	if did {
		r.noteRelaunch(RelaunchRecycle, "why="+why)
	}
	if !did && err == nil {
		return false
	}
	r.obMu.Lock()
	r.ob.gone, r.ob.errSince = nil, time.Time{} // the old process exiting is the plan, not a crash
	r.obMu.Unlock()
	state := "recycle"
	if err == nil {
		r.noteRecycle()
	}
	if err != nil {
		state = "recycle_failed"
		r.e.Log.Error("game recycle failed", "reason", why, "err", err)
	} else {
		r.e.Log.Info("game recycled", "reason", why)
	}
	if r.bus != nil {
		msg := why
		if err != nil {
			msg += ": " + err.Error()
		}
		r.bus.Publish(event.Event{V: event.Version, Kind: event.KindLifecycle, Source: event.SrcLaunch,
			Data: event.Lifecycle{State: state, Reason: why, Message: msg}})
	}
	return true
}

func (r *Runner) resetForGoal(c control) {
	l := &r.loop
	l.gen = c.gen
	l.failures, l.stuckStage = 0, 0
	l.trip = nil
	l.stepArea = 0
	l.needBuff = true
	l.waitNote = false
	l.pendingErr = ""
	l.stopTries = 0
	l.healFails, l.reentries, l.lowLifeUntil = 0, nil, time.Time{}
}

// ---- settings and failures ------------------------------------------------------------------------

// settingKnobs maps user settings to knob keys; a key that no domain defines is skipped.
var settingKnobs = []struct {
	key string
	get func(goals.Settings) float64
}{
	{"combat.chickenLifePct", func(s goals.Settings) float64 { return float64(s.ChickenLifePct) }},
	{"combat.potionLifePct", func(s goals.Settings) float64 { return float64(s.PotionLifePct) }},
}

// applySettings runs between actions, when no behavior is reading the Tuning.
func (r *Runner) applySettings() {
	r.mu.Lock()
	if !r.setDirty {
		r.mu.Unlock()
		return
	}
	s := r.settings
	r.setDirty = false
	r.mu.Unlock()
	knobs := map[string]env.Knob{}
	for _, k := range env.Knobs() {
		knobs[k.Key] = k
	}
	for _, sk := range settingKnobs {
		if k, ok := knobs[sk.key]; ok {
			if err := SetKnob(r.e.Tune, k, sk.get(s)); err != nil {
				r.e.Log.Warn("setting not applied", "knob", sk.key, "err", err)
			}
		}
	}
}

func (r *Runner) fatalf(format string, a ...any) {
	err := fmt.Errorf(format, a...)
	r.mu.Lock()
	if r.fatal != nil {
		r.mu.Unlock()
		return
	}
	r.fatal = err
	r.setLocked(StateError, "Stopped: "+err.Error())
	r.message = err.Error()
	r.mu.Unlock()
	r.e.Log.Error("fatal", "err", err)
	r.emit(goals.Event{Type: goals.EvError, Message: err.Error(), Fatal: true})
}

// setError enters the Error state (non-fatal) for retry; it emits one Error event per distinct message.
func (r *Runner) setError(msg string, retry time.Duration) { r.setWait(msg, retry, goals.EvError) }

// setWait is setError with the event type chosen by the caller: an informational wait (nothing is wrong, the bot
// idles until a fresh game) emits EvInfo so it does not count as an error in stats, health and the away log.
func (r *Runner) setWait(msg string, retry time.Duration, typ goals.EventType) {
	now := r.e.Clock.Now()
	r.obMu.Lock()
	r.loop.errGames = r.ob.newGames
	r.obMu.Unlock()
	r.mu.Lock()
	r.errorUntil = now.Add(retry)
	r.message = msg
	r.setLocked(StateError, msg)
	r.mu.Unlock()
	if r.loop.pendingErr != msg {
		r.loop.pendingErr = msg
		r.e.Log.Error("bot error", "msg", msg, "retry", retry)
		r.emit(goals.Event{Type: typ, Message: msg})
	}
}

// errorWait holds the loop in the Error state until the retry time, a new goal or a fresh game.
func (r *Runner) errorWait(snap *d2.Snapshot) bool {
	r.mu.Lock()
	st, until := r.st, r.errorUntil
	r.mu.Unlock()
	if st != StateError {
		return false
	}
	r.obMu.Lock()
	games := r.ob.newGames
	r.obMu.Unlock()
	if r.e.Clock.Now().Before(until) && games == r.loop.errGames {
		r.hazard(context.Background(), snap)
		return true
	}
	r.mu.Lock()
	r.errorUntil, r.message = time.Time{}, ""
	r.setLocked(StateIdle, "Retrying")
	r.mu.Unlock()
	r.loop.pendingErr = ""
	r.loop.failures, r.loop.stuckStage = 0, 0
	return false
}

// pausedFight defends the character while the bot is paused with a monster in reach: safety first, then a bounded
// fight, with the displayed state left at paused.
func (r *Runner) pausedFight(ctx context.Context, snap *d2.Snapshot) {
	if a := r.d.Fighter.Safety(snap); a != SafetyNone {
		r.carryOut(ctx, a)
		return
	}
	fctx, cancel := gclock.ClockTimeout(ctx, r.e.Clock, 15*time.Second) // a fight slice: game time (card gameclock)
	defer cancel()
	if _, err := r.d.Fighter.Clear(fctx, ClearOpts{Radius: r.e.Tune.Bot.ClearRadius}); err != nil && fctx.Err() == nil {
		r.e.Log.Warn("paused: fight failed", "err", err)
	}
}

// hazard lets the fighter drink or leave while the bot holds still (paused, error wait).
func (r *Runner) hazard(ctx context.Context, snap *d2.Snapshot) {
	if snap == nil || snap.Player == nil || snap.Player.InTown() && !combat.ZeroLife(snap.Player) {
		return
	}
	if a := r.d.Fighter.Safety(snap); a != SafetyNone {
		r.carryOut(ctx, a)
	}
}

// SafetyBusy says a safety action (drink, chicken, flee, safety portal) is being carried out. The inventory desk's fast
// lane (docs/inventory-actions.md, instant actions) stays closed while it is true: a player command never bypasses safety.
func (r *Runner) SafetyBusy() bool { return r.safetyBusy.Load() > 0 }

func (r *Runner) carryOut(ctx context.Context, a SafetyAction) error {
	r.safetyBusy.Add(1)
	defer r.safetyBusy.Add(-1)
	a = r.earlyExit(r.latest(), a)
	defer r.cpNewCast(a)
	if a == SafetyChicken {
		if s := r.latest(); s != nil && s.Player != nil {
			r.zoneObserve(ZoneEvent{Kind: ZoneEvChicken, Area: s.Player.Area, Diff: difficultyName(s.Player.Difficulty), At: r.e.Clock.Now()})
			r.noteChicken(fmt.Sprintf("life=%d/%d area=%d", s.Player.Life, s.Player.MaxLife, s.Player.Area))
			r.probeRoadExit("chicken", s)
		}
	}
	if a != SafetyDrinkLife && a != SafetyDrinkMana && a != SafetyDrinkRejuv {
		if s := r.latest(); s != nil && s.Player != nil {
			r.e.Log.Info("safety decision", append([]any{"action", a.String(), "area", s.Player.Area}, r.vitalsKV(s, s.Player)...)...)
		}
	}
	sctx, cancel := gclock.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	drink := a == SafetyDrinkLife || a == SafetyDrinkMana || a == SafetyDrinkRejuv
	if !drink {
		r.noteSent(a, r.e.Clock.Now(), false)
	}
	err := r.d.Fighter.Act(sctx, a)
	if drink && err == nil {
		r.noteSent(a, r.e.Clock.Now(), false)
	}
	if err != nil {
		r.e.Log.Warn("safety action failed", "action", a, "err", err)
	}
	return err
}

// ---- actions ---------------------------------------------------------------------------------------

func watchedState(st State) bool {
	return st == StateTraveling || st == StateClearing || st == StateResupplying
}

// runAction runs f under a context that the guard, Pause, Stop and Start can cancel with a cause. It returns f's error
// and the cancel cause (nil when nothing cancelled the action).
func (r *Runner) runAction(parent context.Context, gen uint64, st State, activity string, timeout time.Duration, f func(context.Context) error) (error, error) {
	actx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	r.mu.Lock()
	if r.gen != gen {
		r.mu.Unlock()
		return nil, errNewGoal
	}
	r.cancelAct = cancel
	if r.st != st {
		r.e.Log.Info("state", "from", r.st, "to", st, "activity", activity)
	}
	r.setLocked(st, activity)
	r.mu.Unlock()
	r.actionAt.Store(r.e.Clock.Now().UnixNano())
	r.armWatchdog(watchedState(st))
	if st == StateTraveling {
		r.setWalking(true)
		defer r.setWalking(false)
	}
	tctx := actx
	if timeout > 0 {
		var tc context.CancelFunc
		tctx, tc = gclock.WithTimeoutCause(actx, timeout, errStepTimeout)
		defer tc()
	}
	done, gdone := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(gdone)
		defer func() {
			if v := recover(); v != nil { // fail safe: without the guard nothing ends the action on death or a lost game
				r.notePanic(v, debug.Stack())
				cancel(errGuardPanic)
			}
		}()
		r.guard(tctx, cancel, done, st)
	}()
	err := f(tctx)
	close(done)
	<-gdone
	r.mu.Lock()
	r.cancelAct = nil
	r.mu.Unlock()
	r.armWatchdog(false)
	r.disarmHard()
	return err, context.Cause(tctx)
}

// do runs an action and applies the shared reaction to how it ended. It reports success.
func (r *Runner) do(ctx context.Context, c control, st State, activity string, timeout time.Duration, what string, f func(context.Context) error) bool {
	err, cause := r.runAction(ctx, c.gen, st, activity, timeout, f)
	l := &r.loop
	if err == nil {
		l.failures, l.portalRetried = 0, false
		return true
	}
	if ctx.Err() != nil {
		return false
	}
	var gone gameGone
	var si safetyInterrupt
	var ref *Refused
	switch {
	case errors.As(cause, &gone):
		r.gameLost(ctx, c, gone.Event)
	case errors.As(cause, &si):
		r.handleSafety(ctx, si.Action)
		r.retryCancelledPortal(ctx, err, si.Action)
	case errors.Is(err, ErrPortalOpened):
		area := 0
		if s := r.latest(); s != nil {
			area = s.Player.Area
		}
		l.trip = &trip{plan: r.fullChores("emergency town portal"), returnTo: fieldArea0(area), emergency: true}
		r.setLastTrip(r.e.Clock.Now())
	case errors.Is(cause, errFightStall):
		r.blameFightTarget() // not a failure: the next step plans again
	case errors.Is(cause, errFieldCrowd):
		// The hero stands in the field with hostiles and the chores are done: the trip ends, the next step fights.
		if t := l.trip; t != nil {
			r.repairTripEnd(t, "")
			l.trip, l.needBuff = nil, true
		}
		r.e.Log.Warn("back to field: hostiles near on the way, handing over to the fighter", "activity", r.activity)
	case errors.Is(cause, errLeftTown):
		// The chores left the town (a portal, an exit walked by mistake): not a failure. The trip is out of town, so the next
		// step starts it again from the way home (advanceTrip).
		r.e.Log.Warn("town chores aborted: the hero is outside town", "activity", r.activity)
	case errors.Is(err, ErrLeftGame):
		// the menus are handled by the next step
	case errors.Is(cause, errNewGoal), errors.Is(cause, errStop), errors.Is(cause, errPause), errors.Is(cause, errTripDue), errors.Is(cause, errPoints), errors.Is(cause, errCheckpoint), errors.Is(cause, errPlayer), errors.Is(cause, errReset), errors.Is(cause, errReplan), errors.Is(cause, errDied), errors.Is(cause, errLeftGame):
		// the next step re-reads control and the snapshot
	case errors.Is(cause, errStuck):
		if !l.inLadder {
			r.escalate(ctx, c, what, errStuck)
		}
	case errors.As(err, &ref):
		if errors.Is(ref, errAreaGated) && r.gateEffects(ctx, ref) {
			break // idle break: the next step reads control
		}
		r.handleRefused(ctx, ref)
	case errors.Is(err, errAreaGated):
		// A deliberate refusal, not a fault: no failure count, no ladder, no restart. The planner skips the target.
		l.failures = 0
		r.gatedWait(ctx, err)
	default:
		if s := r.latest(); s != nil && isDead(s.Player) {
			break // a walk that stopped because the character died (nav.ErrDead): the next step recovers
		}
		if errors.Is(cause, errStepTimeout) {
			err = fmt.Errorf("%s timed out: %w", what, err)
		}
		r.fail(ctx, c, what, err)
	}
	return false
}

// walkHomeNoScroll: the walk to town (a Resupplying step outside town) with no portal scroll and no tome must not be
// cancelled by a portal or crowd-abandon verdict. Nothing can carry it out, so each cancel only restarted the walk
// (ToTown, walkChainToTown, "context canceled" every ~10 s among 24 to 26 hostiles, 2026-11-26). Drinks and the chicken
// exit still cancel. Knob bot.typedOutcome 0: as before.
func (r *Runner) walkHomeNoScroll(st State, a SafetyAction, snap *d2.Snapshot) bool {
	if r.e.Tune.Bot.TypedOutcome == 0 || st != StateResupplying || snap.Player.InTown() {
		return false
	}
	if a != SafetyTownPortal && a != SafetyCrowdAbandon {
		return false
	}
	return !r.hasPortalSource(snap)
}

// gatedWait is the answer to a gate refusal: show why, and wait a moment so the loop does not spin.
func (r *Runner) gatedWait(ctx context.Context, err error) {
	msg := err.Error()
	if strings.Contains(msg, noAreaMsg) {
		msg = "Waiting: no eligible farm area, retrying shortly"
	}
	if w := r.banWait(); w != "" {
		msg = w
		if r.idleBreak(false) {
			return
		}
	}
	r.e.Log.Info("area gate refused the walk", "err", err)
	r.gateStanding(err, msg)
	r.pause(ctx, 5*time.Second)
}

// gateStanding is what a gate refusal changes besides the pause: the standing line, the skipped target, the state.
func (r *Runner) gateStanding(err error, msg string) {
	if _, typed := err.(*Refused); !typed {
		r.noteStanding("walk", err.Error()) // a typed refusal is recorded by handleRefused with its need and wake
	}
	r.skipTarget(whyGate) // the planner must not insist on a target the gate refuses (the gated safe area is exempt)
	r.setState(StateInTown, msg)
}

// gateEffects is gatedWait for a typed gate refusal: same standing, ban wait and skipped target, but the log line and the
// pause come from handleRefused (one line per change, pause by need). True when an idle break ended the wait.
func (r *Runner) gateEffects(ctx context.Context, ref *Refused) bool {
	msg := ref.Why
	if strings.Contains(msg, noAreaMsg) {
		msg = "Waiting: no eligible farm area, retrying shortly"
	}
	if w := r.banWait(); w != "" {
		msg = w
		if r.idleBreak(false) {
			return true
		}
	}
	r.gateStanding(ref, msg)
	return false
}

func fieldArea0(a int) int { return a }

func (r *Runner) fail(ctx context.Context, c control, what string, err error) {
	l := &r.loop
	l.failures++
	if isRefusal(err) {
		r.inv.noteRefusalFailure(what, err)
	} else {
		r.inv.noteFault()
	}
	r.e.Log.Warn("action failed", "what", what, "err", err, "cause", causeOf(err).String(), "consecutive", l.failures)
	r.noteStanding(what, err.Error())
	if l.failures >= r.cfg.MaxStepFailures {
		r.escalate(ctx, c, what, err)
		return
	}
	// A step that failed or was refused ran no action, so no guard watched the hero: ask the safety check here. V lab night
	// 2026-11-28, drill.act2.cube.stepexec: in the Sewers with 8 hostiles near the board went back and forth between two
	// refused steps ("area banned", "no eligible reachable leveling area") for about 100 s of game time, life fell from
	// 99 to 18 percent with four healing potions in the belt and the first drink came when an action ran again.
	r.hazard(ctx, r.latest())
	if r.failFight(ctx, c, r.latest()) && r.hostileNear(r.latest(), r.e.Tune.Bot.ClearRadius) > 0 {
		return // the sweep left hostiles near (unreachable or a fresh pack): the next step decides, no blind wait among them
	}
	r.pause(ctx, r.failWait(causeOf(err), l.failures))
}

// gameLost handles a game process that vanished, crashed or hung without the bot restarting it (for example the
// game exiting by itself after a chicken Save and Exit, V: soak livebot/20261029-035908-d2bot 04:23:14). In managed
// mode (Deps.Restart set) it restarts and logs in again, at most MaxFailsafeRestarts times without real progress in
// between; unmanaged, or when the restart fails or the budget is spent, it is fatal as before.
func (r *Runner) gameLost(ctx context.Context, c control, ev launch.Event) {
	l := &r.loop
	r.obMu.Lock()
	prog := r.ob.real
	r.obMu.Unlock()
	if prog-l.goneProgress >= realResetMin {
		l.goneProgress, l.goneRestarts = prog, 0
	}
	if r.d.Restart == nil || l.goneRestarts >= r.cfg.MaxFailsafeRestarts {
		r.fatalf("the game is gone (%s)", ev)
		return
	}
	if r.restartCapHit() {
		r.fatalf("the game is gone (%s) and %d unplanned restarts happened within %v", ev, maxRestartsPerHour, time.Hour)
		return
	}
	l.goneRestarts++
	r.logXPAtRisk("game lost: " + ev.String())
	r.e.Log.Warn("game lost, restarting it", "event", ev.String(), "attempt", l.goneRestarts)
	r.noteRelaunch(RelaunchGameLost, "event="+ev.String())
	l.trip = nil
	r.setState(StateRecovering, "Game lost: restarting it")
	var err error
	for try := 0; try < 2; try++ {
		if try > 0 {
			r.e.Log.Warn("restart failed, retrying once", "err", err)
			r.pause(ctx, 20*time.Second)
			r.Beat() // two attempts can outlast the d2bot watchdog (S2); each finished attempt is observable progress
		}
		r.expectGameExit(true)
		rctx, cancel := context.WithTimeout(ctx, r.restartTimeout())
		err = r.d.Restart(rctx)
		cancel()
		r.Beat()
		r.expectGameExit(false)
		if err == nil || ctx.Err() != nil {
			break
		}
	}
	if err != nil && ctx.Err() == nil {
		r.fatalf("the game is gone (%s) and the restart failed twice: %v", ev, err)
		return
	}
	if err == nil {
		r.noteGameLost()
		l.recoveredAt = r.e.Clock.Now()
		r.noteReentry()
	}
}

// Restart budgets: real progress must be sustained (realResetMin XP/kill/level events) to refill them, and at most
// maxRestartsPerHour unplanned restarts happen per hour whatever the progress, so a crash loop cannot spin all night.
const (
	realResetMin       = 3
	maxRestartsPerHour = 8
)

// restartCapHit records an unplanned restart and reports whether the hourly cap is exceeded.
func (r *Runner) restartCapHit() bool {
	l := &r.loop
	now := r.e.Clock.Now()
	keep := l.restartTimes[:0]
	for _, t := range l.restartTimes {
		if now.Sub(t) < time.Hour {
			keep = append(keep, t)
		}
	}
	l.restartTimes = append(keep, now)
	return len(l.restartTimes) > maxRestartsPerHour
}

// restartTimeout covers Leave, Shutdown, helper start, Launch and Login of a recycle (about 200 s, more on a loaded box).
func (r *Runner) restartTimeout() time.Duration { return 3 * sec(r.cfg.TownTimeoutSec) }

// refusalStallMin is how many refused steps since the last progress make a stall "refusals only" for rung 4.
const refusalStallMin = 3

// rung3Burst records one more rung-3 cycle and reports whether bot.rung3WindowMax cycles already happened within
// bot.rung3WindowMin virtual minutes. Progress does not clear the list, only time does.
func (r *Runner) rung3Burst() bool {
	l := &r.loop
	mx, win := r.e.Tune.Bot.Rung3WindowMax, time.Duration(r.e.Tune.Bot.Rung3WindowMin)*time.Minute
	if mx <= 0 || win <= 0 {
		return false
	}
	now := r.e.Clock.Now()
	keep := l.rung3Times[:0]
	for _, t := range l.rung3Times {
		if now.Sub(t) < win {
			keep = append(keep, t)
		}
	}
	l.rung3Times = keep
	if len(keep) >= mx {
		return true
	}
	l.rung3Times = append(keep, now)
	return false
}

// escalate is the error ladder (prior-art 07-safety section 7): close panels, then reset in town, then give up
// visibly (Error state with a retry timer), never loop silently.
func (r *Runner) escalate(ctx context.Context, c control, what string, err error) {
	l := &r.loop
	if s := r.latest(); s != nil && s.Player != nil && s.Player.InTown() && r.State() == StateInTown && r.idleBreak(true) {
		// the stall is a "Waiting: ... banned" in town, not a fault: farm the least bad area instead of climbing the ladder
		r.rearm()
		return
	}
	was := l.inLadder
	l.inLadder = true
	defer func() { l.inLadder = was }()
	r.obMu.Lock()
	prog := r.ob.real
	r.obMu.Unlock()
	if prog-l.ladderProgress >= realResetMin {
		l.stuckStage, l.restarts = 0, 0
		l.ladderProgress = prog // real progress since the last rung: the ladder starts over
		l.rung3Cycles, l.rung3Since, l.ladderPauses = 0, time.Time{}, 0
	}
	l.failures = 0
	l.trip = nil
	// Steps that cannot apply (no cycler, no restart hook, already in town) are skipped without waiting.
	for {
		l.stuckStage++
		r.hmu.Lock()
		r.ladder = l.stuckStage
		r.hmu.Unlock()
		r.obMu.Lock()
		r.ob.fsWhy = failsafeTag(what)
		r.obMu.Unlock()
		r.e.Log.Warn("failsafe ladder", "step", l.stuckStage, "what", what, "err", err)
		snap := r.latest()
		dead := snap == nil || isDead(snap.Player)
		inTown := snap != nil && snap.Player.InTown()
		applied := false
		switch l.stuckStage {
		case 1: // skip the target, close panels / Esc
			applied = true
			r.skipTarget(whyNavStuck)
			if dead {
				for i := 0; i < 3; i++ {
					r.e.In.Key("esc")
					r.e.Clock.Sleep(300 * time.Millisecond)
				}
			} else if cerr := r.e.In.CloseAll(); cerr != nil {
				r.e.Log.Warn("close panels failed", "err", cerr)
			}
		case 2: // reset to town
			if !dead && !inTown && r.d.Town != nil {
				applied = true
				stage := l.stuckStage
				r.do(ctx, c, StateResupplying, "Failsafe: resetting in town", sec(r.cfg.TownTimeoutSec), "reset", r.d.Town.ToTown)
				l.stuckStage = stage
			}
		case 3: // leave the game and re-enter through the menus
			if r.d.Cycler != nil {
				if mx := r.e.Tune.Bot.FailsafeRung3Max; mx > 0 && l.rung3Cycles >= mx {
					// leave/re-enter does not help (g2c seed 13: an item stuck on the cursor, 1,100 cycles in 2 h): pause instead
					r.e.Log.Warn(fmt.Sprintf("failsafe: rung 3 cap reached cycles=%d window=%v -> pause", l.rung3Cycles, r.e.Clock.Now().Sub(l.rung3Since).Round(time.Second)),
						"cycles", l.rung3Cycles, "max", mx)
					l.stuckStage = 4 // the loop's increment lands on the pause rung
					break
				}
				if r.rung3Burst() {
					// Kills between the cycles refill rung3Cycles, so the cap above never fired in g2d seed 11 (five fresh
					// games in 20 minutes at full life): leaving the game again is not the cure, leave the area instead.
					r.noteNokill("rung3")
					r.e.Log.Warn(fmt.Sprintf("failsafe: %d rung 3 cycles within %d min -> field reset", len(l.rung3Times), r.e.Tune.Bot.Rung3WindowMin), "what", what)
					if r.skipTargetFor(whyCycling, 4*r.navSkip()) {
						l.rung3Times = nil
						l.stuckStage = 0
						applied = true
						if cerr := r.e.In.CloseAll(); cerr != nil {
							r.e.Log.Warn("close panels failed", "err", cerr)
						}
					} else {
						l.stuckStage = 4 // nothing to skip (a farm goal names its area): the pause rung
					}
					break
				}
				if l.rung3Cycles == 0 {
					l.rung3Since = r.e.Clock.Now()
				}
				l.rung3Cycles++
				applied = true
				stage := l.stuckStage
				r.do(ctx, c, StateRecovering, "Failsafe: leaving and re-entering the game", sec(r.cfg.TownTimeoutSec), "new game", func(ctx context.Context) error {
					return r.newGameRun(func(ctx context.Context) error { return r.d.Cycler.NewGame(ctx, c.spec.difficulty) })(ctx)
				})
				l.stuckStage = stage
			}
		case 4: // restart the game process and log in again (managed mode); the goal carries on afterwards
			if r.d.Restart != nil && l.restarts < r.cfg.MaxFailsafeRestarts {
				applied = true
				l.restarts++
				stage := l.stuckStage
				// The old process exiting is the plan: without this the guard saw the exit and ended the run with
				// "the game is gone" (V: soaks livebot/20261029-032705-d2bot 03:41:29 and -021327, docs/stallfatal.md).
				if r.restartCapHit() {
					l.stuckStage = 4 // the next rung is the visible pause
					break
				}
				if r.inv.refusalOnlyStall(refusalStallMin) {
					// the game is fine, a guard keeps refusing: a restart changes nothing and costs the session (card refusalpark)
					r.e.Log.Warn("failsafe: rung 4 skipped, the stall is refusals only", "what", what, "restarts", l.restarts)
					l.restarts--
					l.stuckStage = 4 // the next rung is the visible pause
					break
				}
				r.logXPAtRisk("failsafe rung 4")
				r.noteRelaunch(RelaunchFailsafe, fmt.Sprintf("what=%q restarts=%d", what, l.restarts))
				r.expectGameExit(true)
				ok := r.do(ctx, c, StateRecovering, "Failsafe: restarting the game", r.restartTimeout(), "restart", r.oogRun(r.d.Restart))
				r.expectGameExit(false)
				l.stuckStage = stage
				if ok && l.restarts < r.cfg.MaxFailsafeRestarts {
					l.stuckStage = 0 // a fresh game: the ladder starts over, bounded by MaxFailsafeRestarts
					l.trip = nil
				}
			}
		default: // pause with a visible error
			l.stuckStage = 0
			wait := r.pauseBackoff()
			r.selfPause(fmt.Sprintf("Failsafe: %s (%v). Esc, town, re-entry and restart did not help; paused itself, retrying in %v. Look at the game, or Resume now.", what, err, wait))
			r.autoResumeIn(wait)
			r.e.Log.Warn(fmt.Sprintf("failsafe: paused backoff=%d", int(wait/time.Second)), "pauses", l.ladderPauses)
			r.rearm()
			r.obMu.Lock()
			l.ladderProgress = r.ob.real
			r.obMu.Unlock()
			return
		}
		if applied {
			r.rearm()
			r.obMu.Lock()
			l.ladderProgress = r.ob.real
			r.obMu.Unlock()
			return
		}
	}
}

// skipTarget is the cheapest rung: a leveling or campaign goal that stands still on its target area avoids that area for a
// while and re-plans (the planner then picks another one). Farm goals name their area, so nothing is skipped for them.
func (r *Runner) skipTarget(why string) { r.skipTargetFor(why, r.navSkip()) }

// skipTargetFor is skipTarget for a chosen duration; it reports whether an area was skipped.
func (r *Runner) skipTargetFor(why string, d time.Duration) bool {
	c := r.control()
	if c.spec.kind != goals.ReachLevel && c.spec.camp == nil {
		return false
	}
	l := &r.loop
	r.obMu.Lock()
	area := r.ob.targetArea
	r.obMu.Unlock()
	if area == 0 {
		area = l.stepArea
	}
	if area == 0 || (r.d.Plan.IsTown(area)) {
		return false
	}
	if s := r.latest(); s != nil && r.gearVerdict(s).Gated && area == r.safeFarmArea(s) {
		// A gated character has nowhere else to go: avoiding the safe farm area left it with no eligible area at all and
		// the planning block climbed the ladder to game restarts (LIVE G1 attempt 4).
		l.stepArea = 0
		return false
	}
	r.skipArea(area, d, why)
	l.stepArea = 0
	l.futile = false
	delete(l.cleared, area)
	r.e.Log.Warn("failsafe: skipped the stalled target area", "area", area, "name", r.areaName(area), "reason", why)
	return true
}

// selfPause pauses the runner for a failsafe and says why (Status paused, non-fatal Error event). Resume continues.
func (r *Runner) selfPause(msg string) {
	r.mu.Lock()
	if r.goal == nil || r.selfStop {
		r.mu.Unlock()
		return
	}
	r.paused, r.selfStop, r.message = true, true, msg
	r.autoResumeAt = r.e.Clock.Now().Add(r.selfPauseDelay())
	r.mu.Unlock()
	r.e.Log.Error("failsafe: paused", "msg", msg)
	r.emit(goals.Event{Type: goals.EvError, Message: msg})
}

func (r *Runner) isSelfPaused() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.selfStop
}

// selfPauseDelay is how long a self pause lasts before the bot retries by itself: every self pause on the unattended
// path ends on its own, with a backoff (5, 10, 20, 40, 60 minutes) while pauses keep coming within two hours. Caller
// holds r.mu.
func (r *Runner) selfPauseDelay() time.Duration {
	now := r.e.Clock.Now()
	if now.Sub(r.lastSelfPause) > 2*time.Hour {
		r.pauseStreak = 0
	}
	r.lastSelfPause = now
	r.pauseStreak++
	return min(5*time.Minute<<min(r.pauseStreak-1, 4), time.Hour)
}

// pauseBackoff is the length of the next failsafe pause: failsafeRetry, doubled for every earlier pause since the last
// real progress, capped at bot knob failsafe.pauseMaxSec (never below failsafeRetry).
func (r *Runner) pauseBackoff() time.Duration {
	l := &r.loop
	limit := max(time.Duration(r.e.Tune.Bot.FailsafePauseMaxSec)*time.Second, failsafeRetry)
	d := failsafeRetry
	for i := 0; i < l.ladderPauses && d < limit; i++ {
		d *= 2
	}
	l.ladderPauses++
	return min(d, limit)
}

// failsafeRetry is how long the end of the failsafe ladder pauses before the bot tries again by itself: an unattended
// soak must not idle forever on a human (live 2026-10-29, Soaky).
const failsafeRetry = 5 * time.Minute

// autoResumeIn makes the current self pause end by itself after d (no effect when not self paused).
func (r *Runner) autoResumeIn(d time.Duration) {
	r.mu.Lock()
	if r.selfStop {
		r.autoResumeAt = r.e.Clock.Now().Add(d)
	}
	r.mu.Unlock()
}

// autoResumed ends a timed self pause once its time is up.
func (r *Runner) autoResumed() bool {
	r.mu.Lock()
	if !r.selfStop || r.autoResumeAt.IsZero() || r.e.Clock.Now().Before(r.autoResumeAt) {
		r.mu.Unlock()
		return false
	}
	r.autoResumeAt = time.Time{}
	r.selfStop, r.paused, r.message = false, false, ""
	r.mu.Unlock()
	r.e.Log.Info("self pause ended by timeout; trying again")
	return true
}

// LevelerPause is leveler.Options.Pause: the leveler hit something it must not guess about (a skill read-back that does not
// match the plan, no build for the class). The bot pauses itself with the reason visible in Status and as an error event, and
// resumes by itself once no stat or skill points are pending any more (the plan is satisfied, for example after the
// operator spent them or the character was changed); Resume by hand works as always.
func (r *Runner) LevelerPause(reason string) {
	r.mu.Lock()
	had := r.selfStop
	r.mu.Unlock()
	r.selfPause("Leveler: " + reason)
	r.mu.Lock()
	if !had && r.selfStop {
		r.levelerPaused = true
	}
	r.mu.Unlock()
}

// levelerResume ends a leveler pause once nothing is left for the leveler to do.
func (r *Runner) levelerResume(snap *d2.Snapshot) bool {
	r.mu.Lock()
	on := r.levelerPaused && r.selfStop
	if !r.selfStop {
		r.levelerPaused = false
	}
	r.mu.Unlock()
	if !on || pointsPending(snap) {
		return false
	}
	r.mu.Lock()
	r.levelerPaused, r.selfStop, r.paused, r.message = false, false, false, ""
	r.mu.Unlock()
	r.e.Log.Info("leveler pause ended: no points pending")
	return true
}

// HealthReport is the bot's self report for GET /api/v1/bot/health (the out-of-process sentinel reads it).
type HealthReport struct {
	State               State   `json:"state"`
	Status              string  `json:"status"` // goals.RunnerState
	Activity            string  `json:"activity"`
	SinceSeconds        float64 `json:"sinceSeconds"`        // time in the current state
	LastProgressSeconds float64 `json:"lastProgressSeconds"` // since the last progress (xp, position, area, gold, kills, items)
	ProgressCounter     uint64  `json:"progressCounter"`     // monotonic: a stalled value means a stalled bot
	StuckReason         string  `json:"stuckReason"`
	LastError           string  `json:"lastError"`
	LadderStep          int     `json:"ladderStep"` // failsafe ladder position, 0 = none
	Paused              bool    `json:"paused"`
	SelfPaused          bool    `json:"selfPaused"`
	Panics              int     `json:"panics"` // recovered panics since start
	Goal                string  `json:"goal,omitempty"`
	Fatal               string  `json:"fatal,omitempty"`
}

// Health returns the self report. Safe from any goroutine.
func (r *Runner) Health() HealthReport {
	now := r.e.Clock.Now()
	r.mu.Lock()
	h := HealthReport{State: r.st, Activity: r.activity, SinceSeconds: now.Sub(r.stateSince).Seconds(), Paused: r.paused, SelfPaused: r.selfStop, Panics: r.panics}
	if r.goal != nil {
		h.Goal = r.goal.ID
	}
	if r.fatal != nil {
		h.Fatal = r.fatal.Error()
	}
	r.mu.Unlock()
	h.Status = string(r.Status().State)
	r.obMu.Lock()
	h.LastProgressSeconds = now.Sub(r.ob.lastProgress).Seconds()
	h.ProgressCounter, h.StuckReason = r.ob.progress, r.ob.stuckReason
	r.obMu.Unlock()
	r.hmu.Lock()
	h.LastError, h.LadderStep = r.lastError, r.ladder
	r.hmu.Unlock()
	return h
}

// latest returns the newest in-game snapshot, or nil.
func (r *Runner) latest() *d2.Snapshot {
	r.obMu.Lock()
	defer r.obMu.Unlock()
	if s := r.ob.lastSnap; s != nil && s.State == d2.StateInGame && s.Player != nil {
		return s
	}
	return nil
}

// handleSafety carries out the fighter's decision after the guard interrupted an action.
func (r *Runner) handleSafety(ctx context.Context, a SafetyAction) {
	var area int
	if s := r.latest(); s != nil {
		area = s.Player.Area
	}
	if r.takeForced() {
		r.e.Log.Info("reflex: safety action already carried out by the guard", "action", a.String())
	} else if err := r.carryOut(ctx, a); err != nil {
		r.loop.failures++
		return
	}
	if a == SafetyDrinkLife || a == SafetyDrinkRejuv {
		// Proof line for live runs: the guard drinks in every state, also between fights (g2c seed 13 death, clearing
		// state dropped the drink while the nav stuck ladder walked).
		if s := r.latest(); s != nil && s.Player != nil {
			r.e.Log.Info(fmt.Sprintf("guard: drank %s at life %d%% (state=%s)", potionName(a), s.Player.Life*100/max(s.Player.MaxLife, 1), r.State()))
		}
	}
	switch a {
	case SafetyTownPortal:
		r.loop.trip = &trip{plan: r.fullChores("emergency town portal"), returnTo: area, stage: 0, emergency: true}
	case SafetyCrowdAbandon:
		// the walk is abandoned: keep the planner out of that area for a while instead of walking back into the crowd
		r.skipArea(area, r.navSkip()*4, whyRoute)
		r.loop.stepArea = 0
		r.e.Log.Warn("crowd: walk abandoned, retreated and opened a portal", "area", area, "name", r.areaName(area))
		r.loop.trip = &trip{plan: r.fullChores("crowd abandon"), returnTo: 0, stage: 0, emergency: true}
	}
}

func (r *Runner) fullChores(reason string) ChorePlan {
	p := ChorePlan{Reason: reason, Heal: true, Potions: true, Repair: true, Identify: true, Sell: true, Stash: true, GoldFloor: r.e.Tune.Bot.GoldFloor,
		Antidotes: r.antidotesWanted()}
	p.KitHealing, p.KitMana = r.routeKit()
	r.fillPackBuffer(&p, r.latest())
	p.BossPurse = r.bossPurse()
	return p
}

// withRouteKit adds the route guard kit to a plan that buys potions and names none: the trips the resource policy starts
// (a potion trip, a heal trip) build their own plan, and a visit without the kit left a hero one potion under the
// guard's floor with 1160 gold in the pack (V live, sandbox 2026-11-23 12:41Z: `potion plan wantHP 0`, five portal scrolls
// bought, the guard blocked again).
func (r *Runner) withRouteKit(p ChorePlan) ChorePlan {
	if p.Potions && p.KitHealing == 0 {
		p.KitHealing, p.KitMana = r.routeKit()
	}
	if p.Potions && p.BufHealing+p.BufMana == 0 {
		r.fillPackBuffer(&p, r.latest())
	}
	if p.Potions && p.Antidotes == 0 { // the potion and heal trips of the resource policy bought none; the Andariel gate checks the stock
		p.Antidotes = r.antidotesWanted()
	}
	if p.BossPurse == 0 { // heal and repair trips too: they banked the boss purse back to the carry line (V live 2026-11-25: spent 1439 on a heal trip)
		p.BossPurse = r.bossPurse()
	}
	return p
}

// routeKit is the healing and mana count every town visit buys up to (belt plus pack) while the route guard is on: the
// guard counts belt and pack and sends the hero home below the floor, so a visit that only fills the belt plan (three
// healing columns of a four box belt) leaves it one short, buys Town Portal scrolls with the purse and the hero walks home
// again (V live, sandbox 2026-11-23: `potion plan wantHP 0` with 2 healing carried, gold 140 to 311). Zero when the
// guard is off, outside Normal or below the kit gate level. The task chores use the same numbers.
func (r *Runner) routeKit() (healing, mana int) {
	s := r.latest()
	t := r.e.Tune
	if s == nil || s.Player == nil || t.Route.MonasteryMinLevel <= 0 || s.Player.Difficulty != d2.Normal || s.Player.Level < t.Resource.KitGateLevel {
		return 0, 0
	}
	healing = t.Resource.KitMinHP + kitHealingBuffer
	k := r.kitPlanOf(s)
	if k != nil {
		healing = k.Healing + kitHealingBuffer
		if r.andarielKitOn(s) {
			healing = k.Healing // the boss floor is already what belt and pack carry: no buffer above it, the shop could never close it
		}
	}
	return healing, kitManaFor(s, k)
}

// antidotesWanted is the antidote stock a town visit buys: the Andariel kit once the character is within two levels of
// her floor in Normal and has not killed her (the gate itself re-checks the stock, task.BossGate).
func (r *Runner) antidotesWanted() int {
	s := r.latest()
	if s == nil || s.Player == nil {
		return 0
	}
	if p := s.Player; p.Difficulty == d2.Hell { // docs/difficulty.md item 25: keep antidotes while poison resist is low
		pr := combat.ResistsOf(p)
		return resource.AntidotesToCarry(p.Difficulty, pr.Effective(p.Difficulty).Poison)
	}
	if s.Player.Difficulty != d2.Normal || s.Player.Level < r.andarielKitFrom(s.Player.Class)-2 || r.killedBoss(task.BossAndy) {
		return 0
	}
	return r.antidoteStock()
}

// antidoteStock is the antidotes a Normal hero carries to Andariel, whatever its level (antidotesWanted adds the level rule).
func (r *Runner) antidoteStock() int {
	s := r.latest()
	if s == nil || s.Player == nil {
		return 0
	}
	// the encounter row of the boss carries the community count (card bosscure); no enabled row keeps the old two
	h := boss.Hero{Class: strings.ToLower(s.Player.Class.String()), Melee: MeleeTank(s.Player.Class), Hardcore: r.Mode().Mode == Hardcore}
	if r.e.Tune.Boss.MercShare != 0 {
		// card mercantidote: with a living merc the row's merc share is bought on top (Koolo: 4 for the hero, 8 with a merc)
		if stock, _, ok := boss.StockFor(boss.NameAndariel, h, mercUp()); ok {
			return stock
		}
	}
	if _, carry, ok := boss.CureFor(boss.NameAndariel, h); ok && carry > 0 {
		return carry
	}
	return 2
}

// ---- guard -------------------------------------------------------------------------------------

// guard watches while an action runs, every Tuning.Bot.WatchMs: it keeps the observer fed (kills, drops, level ups
// are emitted live), and cancels the action when the character died, the game is gone, a pause is due, the fighter
// wants an emergency action, or the watchdog sees no progress. It acts itself only for the reflex drink and the hard-cancel deadline (safetylat.go).
func (r *Runner) guard(ctx context.Context, cancel context.CancelCauseFunc, done <-chan struct{}, st State) {
	every := time.Duration(r.e.Tune.Bot.WatchMs) * time.Millisecond
	// A lockstep clock (d2d) runs the guard on the acting goroutine, after the step that crossed WatchMs of virtual
	// time: a second goroutine sleeping on that clock would step the game itself and interleave with the action by
	// scheduling, so two same-seed runs diverge at once (docs/d2d-determinism.md). Game.exe keeps the loop below.
	if w, ok := r.e.Clock.(interface {
		Watch(time.Duration, func()) func()
	}); ok {
		var fired atomic.Bool
		if stop := w.Watch(every, func() {
			if fired.Load() || ctx.Err() != nil {
				r.forceIfLate(r.e.Clock.Now()) // a hard cancel the action has not answered
				return
			}
			if r.guardOnce(ctx, cancel, st) {
				fired.Store(true)
			}
		}); stop != nil {
			defer stop()
			select {
			case <-done:
			case <-ctx.Done():
			}
			return
		}
	}
	for {
		r.e.Clock.Sleep(every)
		select {
		case <-done:
			return
		case <-ctx.Done():
			return
		default:
		}
		if r.guardOnce(ctx, cancel, st) {
			r.holdForHard(done)
			return
		}
	}
}

// portalInFlight asks the fighter whether a town portal cast it began is still under way.
func (r *Runner) portalInFlight() bool {
	pf, ok := r.d.Fighter.(interface{ PortalInFlight() bool })
	return ok && pf.PortalInFlight()
}

// guardOnce is one look of the guard; true when it cancelled the action (the guard is then finished).
func (r *Runner) guardOnce(ctx context.Context, cancel context.CancelCauseFunc, st State) bool {
	{
		snap := r.pollWith(true)
		now := r.e.Clock.Now()
		if g := r.gameEvent(); g != nil {
			cancel(*g)
			return true
		}
		r.obMu.Lock()
		menu, since, oog := r.ob.state == d2.StateMenu, r.ob.menuSince, r.ob.oog > 0
		r.obMu.Unlock()
		if menu && !since.IsZero() && !oog && now.Sub(since) >= sec(r.cfg.MenuGraceSec) {
			cancel(errLeftGame)
			return true
		}
		if snap == nil {
			return false
		}
		r.stallCheck(snap, now) // diagnostic only (stallguard.go)
		if r.fightStallCheck(snap, now, st) {
			cancel(errFightStall)
			return true
		}
		if isDead(snap.Player) {
			cancel(errDied)
			return true
		}
		if c := r.control(); c.paused && (r.safeToPause(snap) || r.isSelfPaused()) {
			cancel(errPause)
			return true
		}
		if !snap.Player.InTown() || combat.ZeroLife(snap.Player) { // a living hero with no life drinks in town too (live Questy 2026-11-26)
			a := r.d.Fighter.Safety(snap)
			if (a == SafetyTownPortal || a == SafetyCrowdAbandon) && r.noTP.Load() {
				a = SafetyNone // Ancients: a portal would reset the fight (Constraints.NoTownPortal)
			}
			if r.walkHomeNoScroll(st, a, snap) {
				a = SafetyNone // stranded walk home: a portal cannot open, the walk itself is the run (cancel storm 2026-11-26)
			}
			if a == SafetyTownPortal && r.portalInFlight() {
				return false // the fight loop is casting it: cancelling the action would cancel the cast before the click
			}
			if a != SafetyNone && (st != StateClearing || a == SafetyTownPortal || a == SafetyChicken || a == SafetyCrowdAbandon || a == SafetyDrinkLife || a == SafetyDrinkRejuv) && r.safetyDue(a, now) {
				r.noteVerdict(now)
				if rt := r.e.Tune.Bot.ReactionMs; rt > 0 {
					r.e.Clock.Sleep(time.Duration(rt) * time.Millisecond)
				}
				a, handled := r.reflexDrink(snap, a)
				if handled {
					return false // the drink left without stopping the action; the guard keeps watching
				}
				r.armHard(a, now)
				cancel(safetyInterrupt{a})
				return true
			}
		}
		if st == StateResupplying && r.chores.outside(snap, now) {
			cancel(errLeftTown) // the 02:51 death: the shop chore walked in Cold Plains with 12 hostiles around
			return true
		}
		if st == StateResupplying && r.backField.outside(snap, now) && r.hostileNear(snap, r.e.Tune.Combat.FightRadius) > 0 {
			cancel(errFieldCrowd) // the return leg fights nothing: hand the hero to the fighter (card fieldstate)
			return true
		}
		if r.droughtStage(snap, now) > 0 {
			cancel(errReplan) // the Run goroutine acts on it (droughtCheck) as soon as the action ends
			return true
		}
		if why := r.replanCause(snap, st); why != "" && !r.heldReplan(why, snap, st) {
			r.e.Log.Info("action cancelled: re-plan", "why", why, "area", snap.Player.Area, "level", snap.Player.Level)
			cancel(errReplan)
			return true
		}
		// the player's commands rank right behind safety: they preempt the roam, explore and travel walks (and the bot's own points step)
		if (st == StateClearing || st == StateTraveling) && r.playerDue(snap, now) {
			cancel(errPlayer)
			return true
		}
		if (st == StateClearing || st == StateTraveling) && !snap.Player.InTown() && !r.cpCasting.Load() && r.checkpointDue(snap, now) != cpNothing {
			cancel(errCheckpoint) // a healthy calm moment at a danger area (cast), or low life near the portal (retreat)
			return true
		}
		if (st == StateClearing || st == StateTraveling) && r.pointsDue(snap, now) {
			cancel(errPoints) // a calm moment with points to spend: the loop spends them, then carries on
			return true
		}
		if (st == StateClearing || st == StateTraveling) && !snap.Player.InTown() && r.tripDueNow(snap, st) {
			cancel(errTripDue)
			return true
		}
		if r.stuckCheck(now) != "" {
			cancel(errStuck)
			return true
		}
	}
	return false
}

// heldReplan: a level-up re-plan waits for the running fight (engaged.go); an area change never does.
func (r *Runner) heldReplan(why string, snap *d2.Snapshot, st State) bool {
	if why != "character level changed" {
		return false
	}
	if r.engagedHeld(preLevelReplan, snap, st) {
		r.noteHeld(preLevelReplan)
		return true
	}
	return false
}

// tripDueNow is tripDue for the guard: a routine trip waits while engaged, an emergency trip does not.
func (r *Runner) tripDueNow(snap *d2.Snapshot, st State) bool {
	due, emergency := r.tripState(snap)
	if !due {
		return false
	}
	cause := preRoutineTrip
	if emergency {
		cause = preEmergTrip
	}
	if r.engagedHeld(cause, snap, st) {
		r.noteHeld(cause)
		return false
	}
	return true
}

// replanCause says why the guard should cancel the running action to re-plan ("" = no reason). A boss run owns the step
// until it ends or its own deadline: the area and level checks are off for it (Soaky soak 2026-10-29, V: 181 boss runs
// of about 1 s, cancelled by the stale leveling target area every guard tick).
func (r *Runner) replanCause(snap *d2.Snapshot, st State) string {
	if r.bossRun.Load() {
		return ""
	}
	if st == StateClearing {
		r.obMu.Lock()
		ta := r.ob.targetArea
		r.obMu.Unlock()
		if ta != 0 && snap.Player.Area != ta && !snap.Player.InTown() {
			return r.staleOrCrossing(snap.Player.Area, ta)
		}
	}
	if c := r.control(); c.spec.kind == goals.ReachLevel && st == StateClearing {
		r.obMu.Lock()
		stale := r.ob.stepLevel != 0 && r.ob.stepLevel != snap.Player.Level
		r.obMu.Unlock()
		if stale {
			return "character level changed"
		}
	}
	return ""
}

// safetyDue rate-limits repeats of the same drink so a potion cooldown does not turn into an interrupt storm.
func (r *Runner) safetyDue(a SafetyAction, now time.Time) bool {
	const gap = 800 * time.Millisecond
	r.obMu.Lock()
	defer r.obMu.Unlock()
	if a == r.ob.lastSafety && now.Sub(r.ob.lastSafetyAt) < gap && a != SafetyTownPortal && a != SafetyChicken {
		return false
	}
	r.ob.lastSafety, r.ob.lastSafetyAt = a, now
	return true
}

// safeToPause: in town, or nothing hostile within the clear radius.
func (r *Runner) safeToPause(s *d2.Snapshot) bool {
	return s.Player.InTown() || r.hostileNear(s, r.e.Tune.Bot.ClearRadius) == 0
}

// ---- not in game, no goal, death ------------------------------------------------------------------

func (r *Runner) notInGame(ctx context.Context, c control) bool {
	r.obMu.Lock()
	menu, since := r.ob.state == d2.StateMenu, r.ob.menuSince
	r.obMu.Unlock()
	if !menu || since.IsZero() || r.e.Clock.Now().Sub(since) < sec(r.cfg.MenuGraceSec) || c.goal == nil {
		return false
	}
	if r.d.Cycler == nil {
		r.setError("The game is at the menus and no out-of-game flow is wired; enter a game by hand", 5*time.Second)
		return false
	}
	ok := r.do(ctx, c, StateRecovering, "Re-entering the game", sec(r.cfg.TownTimeoutSec), "enter game", r.oogRun(func(ctx context.Context) error {
		return r.d.Cycler.EnterGame(ctx, c.spec.difficulty)
	}))
	if ok {
		r.noteReentry()
	}
	return ok
}

func (r *Runner) noGoal(ctx context.Context, snap *d2.Snapshot, c control) bool {
	if !c.stopping {
		if r.State() != StateIdle {
			r.setState(StateIdle, "Idle")
		}
		if r.loop.lastRecycleCheck.IsZero() || r.e.Clock.Now().Sub(r.loop.lastRecycleCheck) > time.Minute {
			r.loop.lastRecycleCheck = r.e.Clock.Now()
			return r.betweenGoals(ctx, snap)
		}
		return false
	}
	l := &r.loop
	if !snap.Player.InTown() && l.stopTries < 2 {
		l.stopTries++
		return r.do(ctx, c, StateResupplying, "Returning to town", sec(r.cfg.StopTimeoutSec), "stop: go to town", r.d.Town.ToTown)
	}
	r.mu.Lock()
	if r.gen == c.gen && r.goal == nil {
		r.stopping = false
		r.setLocked(StateIdle, "Stopped")
	}
	r.mu.Unlock()
	return false
}

func equipCount(s *d2.Snapshot) int {
	if s == nil || s.Inventory == nil {
		return 0
	}
	return len(s.Inventory.Container(d2.ContEquipment))
}

// retrieveCorpse is the default retrieval (VERIFIED LIVE, docs/combat.md "Death"): walking within combat.CorpseTouch
// of the body returns the gear, and the dropped gold lies as a ground item next to it; walking onto it takes it back.
// No clicks are needed. A missing gold pile is not an error (nothing was carried, or it is already picked up).
func (r *Runner) retrieveCorpse(ctx context.Context, area int, at input.Point) error {
	r.corpseRun.Store(true)
	defer r.corpseRun.Store(false)
	if r.d.Corpse != nil {
		return r.d.Corpse.Retrieve(ctx, area, at)
	}
	if err := r.gotoDeathArea(ctx, area); err != nil {
		return err
	}
	if err := r.cpArrival(ctx); err != nil {
		return err
	}
	if err := r.d.Mover.GoTo(ctx, at); err != nil {
		return fmt.Errorf("walk to corpse: %w", err)
	}
	if r.d.CorpseTake != nil { // d2d: standing on the spot is not enough, the corpse is clicked
		if _, err := r.d.CorpseTake.TakeCorpse(ctx, r.curArea()); err != nil {
			r.e.Log.Info("corpse: the click failed", "err", err)
		}
	}
	s := r.poll()
	if s == nil {
		return nil
	}
	if pile, ok := combat.GoldPile(s.Ground, at, r.isGoldClass); ok {
		if err := r.d.Mover.GoTo(ctx, pile); err != nil {
			return fmt.Errorf("walk to gold: %w", err)
		}
	}
	return nil
}

func (r *Runner) isGoldClass(class int) bool {
	if r.d.Catalog == nil {
		return false
	}
	m, ok := r.d.Catalog.Item(class)
	return ok && m.GoalType == "gold"
}

// gotoDeathArea brings the character from town (or wherever it is) into area.
func (r *Runner) gotoDeathArea(ctx context.Context, area int) error {
	// Neither the portal nor the waypoint walk may end in a guarded area the character is not allowed in (G1 attempt 17:
	// the waypoint-and-walk corpse run went to Tower Cellar 5).
	if s := r.latest(); s != nil {
		if why := r.areaGuardWhy(s, area); why != "" {
			return r.refuse(fmt.Errorf("%w: %s (%d): route guard (%s)", errAreaGated, r.areaName(area), area, why))
		}
	}
	r.cpRoute(r.latest(), area) // checkpoint first when its record is usable, else the waypoint (checkpoint.go)
	if r.preferWaypointRun(area) {
		r.e.Log.Info("corpse: waypoint and walk instead of the town portal", "area", area)
		var terr error
		for try := 0; try < 2; try++ {
			if terr = r.travelTo(ctx, area); terr == nil || ctx.Err() != nil {
				break
			}
		}
		if terr != nil {
			return fmt.Errorf("corpse run: %w", terr)
		}
		return nil
	}
	if err := r.d.Town.BackToField(ctx, area); errors.Is(err, ErrPortalWrongLevel) {
		// The town portal leads to where the last scroll was read, not to the corpse, and BackToField only knows
		// single exits: walk the rest like the outbound trip did (waypoints, known exits, exploring), twice, since
		// travelTo marks a dead edge and re-routes (LIVE G1 attempt 12: "no exit to that level: level 26 from 3").
		// The landing level is not the corpse area: the walk must not cross a banned or guarded area (the 02:30 run landed
		// in Monastery Gate and walked straight back into the crowd that had just killed it).
		if s := r.latest(); s != nil && r.areaAllowed(s, area) != "" {
			why := r.areaAllowed(s, area)
			return r.refuse(fmt.Errorf("%w: %s (%d): %s", errAreaGated, r.areaName(area), area, why))
		}
		r.e.Log.Info("back to field failed, travelling to the corpse area", "area", area, "err", err)
		var terr error
		for try := 0; try < 2; try++ {
			if terr = r.travelTo(ctx, area); terr == nil || ctx.Err() != nil {
				break
			}
		}
		if terr != nil {
			return fmt.Errorf("back to field: %w; travel: %v", err, terr)
		}
	} else if err != nil {
		return fmt.Errorf("back to field: %w", err)
	}
	return nil
}

// setWalking tells a fighter that supports it whether a travel or quest walk is running (the crowd-abandon rule).
func (r *Runner) setWalking(on bool) {
	if w, ok := r.d.Fighter.(interface{ SetWalking(bool) }); ok {
		w.SetWalking(on)
	}
}

// setQuestCrowd tells a fighter that supports it whether a player-started quest chunk runs (the quest crowd-abandon
// threshold, combat.crowdAbandonQuestN, applies while it does).
func (r *Runner) setQuestCrowd(on bool) {
	if w, ok := r.d.Fighter.(interface{ SetQuestCrowd(bool) }); ok {
		w.SetQuestCrowd(on)
	}
}

// preferWaypointRun: from town, the town portal leads to the area where the last scroll was read (V live, G1 attempt
// 12: "no way back to level 26 from 3"), so when that is not the corpse area and an activated waypoint shortens the
// way, waypoint plus walk beats portal plus a long walk. The route guard still vets every area (travelTo).
func (r *Runner) preferWaypointRun(area int) bool {
	s := r.latest()
	if s == nil || s.Player == nil || !s.Player.InTown() || !r.e.Tune.Nav.UseWaypoints || !r.d.Plan.Waypoints[s.Player.Area] {
		return false
	}
	r.obMu.Lock()
	from := r.ob.portalFrom
	r.obMu.Unlock()
	if from == area {
		return false
	}
	hops, err := r.d.Mover.Route(s.Player.Area, area)
	if err != nil || len(hops) == 0 {
		return false
	}
	path := append([]int{s.Player.Area}, hops...)
	active, known := r.activeWaypoints(s)
	for i := len(path) - 1; i >= max(2, int(r.e.Tune.Nav.WpMinDistance)); i-- {
		if w := path[i]; r.d.Plan.Waypoints[w] && r.wpTripWorthTrying(s, w, active, known) {
			return true
		}
	}
	return false
}

// Border-loop breaker: crossings of an area border that the walk did not want, counted over a minute. d2d puts the
// character inside a cave mouth's trigger area on every return, so a mouth the walk cannot leave sideways turned into a
// shuttle between two levels at 10 Hz for hours (D2DLOOP r24, V live: Cold Plains and Cave Level 1, 30 % of an 8 h run).
// After borderLoopCrossings in borderLoopWindow the target area is skipped so the planner picks another. The skip
// doubles for each repeat within borderLoopMemory, up to borderLoopDoublings (docs/areathrash.md: the sandbox day had
// 18 breaker trips for Cave Level 1 and 0 kills there; a flat 3 minute skip came back 18 times).
const (
	borderLoopCrossings = 5
	borderLoopWindow    = time.Minute
	borderLoopSkip      = 3 * time.Minute
	borderLoopDoublings = 4
	borderLoopMemory    = 2 * time.Hour
	borderLoopGap       = 10 * time.Second // two stamps for one target closer than this are one crossing (staletarget)
)

// crossStamp is one unwanted border crossing toward target.
type crossStamp struct {
	at     time.Time
	target int
}

// loopStamp is how often the breaker tripped for an area and when it last did.
type loopStamp struct {
	n  int
	at time.Time
}

func (r *Runner) noteCrossing(target int) {
	now := r.e.Clock.Now()
	r.obMu.Lock()
	for i := len(r.crossLog) - 1; i >= 0; i-- {
		if c := r.crossLog[i]; c.target == target {
			if now.Sub(c.at) < borderLoopGap {
				r.obMu.Unlock()
				return
			}
			break
		}
	}
	keep := r.crossLog[:0]
	same := 1
	for _, c := range r.crossLog {
		if now.Sub(c.at) < borderLoopWindow {
			keep = append(keep, c)
			if c.target == target {
				same++
			}
		}
	}
	r.crossLog = append(keep, crossStamp{now, target})
	if same >= borderLoopCrossings {
		r.crossLog = nil
		r.tripLoopLocked(target, now)
	}
	r.obMu.Unlock()
}

// tripLoopLocked skips area for the escalating border-loop time (3, 6, 12, 24, 48 min). obMu is held.
func (r *Runner) tripLoopLocked(area int, now time.Time) {
	if r.loopTrips == nil {
		r.loopTrips = map[int]loopStamp{}
	}
	l := r.loopTrips[area]
	if now.Sub(l.at) > borderLoopMemory {
		l.n = 0
	}
	d := borderLoopSkip << min(l.n, borderLoopDoublings)
	r.loopTrips[area] = loopStamp{n: l.n + 1, at: now}
	r.skipAreaLocked(area, d, whyBorderLoop)
}

// Arrival bounce (docs/passagebounce.md): d2d fires the return exit of a cave or passage about 0.2 s after the first move
// order, whatever its direction (V: 160 of 166 arrivals in Underground Passage 1 in one sandbox window, from both
// Stony Field and Dark Wood, clicks 2 to 20 subtiles away or toward the exit alike). No click avoids it, so the
// walk-level step-away cannot help and the planner must stop routing through that area for a while. noteBounce
// counts stays in an area that ended within bounceMaxStay by going straight back where the character came from, and
// skips that AREA (not the walk's target: a route that crosses a skipped area is banned, goal.go routeBan) after
// bounceTrips of them within bounceWindow. It is keyed by the bounced area, so it needs neither side to be the
// target, works in travel as well as in clearing, and the escalation survives the character changing area.
const (
	bounceMaxStay = 4 * time.Second
	bounceTrips   = 3
	bounceWindow  = 2 * time.Minute
)

// noteBounce runs from observe, which holds obMu. A bounce counts for the PAIR of areas (the culprit side is chosen
// the same way every time, so both directions of one cave mouth add up); the skip goes to the deeper side, never to
// the side the way back to the town needs.
func (r *Runner) noteBounceLocked(area, back int, now time.Time) {
	culprit, why := r.bounceCulprit(area, back)
	keep := r.bounceLog[:0]
	same := 1
	for _, c := range r.bounceLog {
		if now.Sub(c.at) < bounceWindow {
			keep = append(keep, c)
			if c.target == culprit {
				same++
			}
		}
	}
	r.bounceLog = append(keep, crossStamp{now, culprit})
	if same >= bounceTrips {
		r.bounceLog = nil
		r.e.Log.Warn("bounce breaker", "pair", [2]int{area, back}, "skip", culprit, "name", r.areaName(culprit), "why", why,
			"bounces", same, "windowSec", int(bounceWindow/time.Second))
		r.tripLoopLocked(culprit, now)
	}
}

// bounceCulprit picks the side of a bounce to count and skip, and says why. The deeper side (more hops from its act's
// town) takes it: the shallower one is the way out for every route through the mouth, and banning it took out the
// whole of Cold Plains for a Cave Level 1 bounce (V log 2026-11-12T19:47Z, docs/bounce3.md) and Blood Moor for the
// Den (docs/hourfix.md). Without depths (no route) the old transit rule decides: a transit area never takes it.
func (r *Runner) bounceCulprit(area, back int) (int, string) {
	if back == 0 || r.d.Plan == nil || r.d.Plan.IsTown(back) {
		return area, "bounced area"
	}
	da, db := r.townDepth(area), r.townDepth(back)
	switch {
	case da >= 0 && db >= 0 && db > da:
		return back, "deeper side"
	case da >= 0 && db >= 0 && da > db:
		return area, "deeper side"
	case r.isTransit(area) && !r.isTransit(back):
		return back, "transit kept"
	}
	return area, "bounced area"
}

// townDepth is the number of hops from the town of area's act to area, -1 when unknown.
func (r *Runner) townDepth(area int) int {
	if r.d.Mover == nil || r.d.Plan == nil {
		return -1
	}
	town := r.d.Plan.Towns[r.d.Plan.Act(area)]
	if town == 0 {
		return -1
	}
	if town == area {
		return 0
	}
	hops, err := r.d.Mover.Route(town, area)
	if err != nil || len(hops) == 0 {
		return -1
	}
	return len(hops)
}

// isTransit says a walk from the act's town to another plan step area passes through area. Data comes from the plan
// steps and the mover's exit graph, no area ids in code.
func (r *Runner) isTransit(area int) bool {
	if r.d.Mover == nil || r.d.Plan == nil || r.d.Plan.IsTown(area) {
		return false
	}
	for _, steps := range r.d.Plan.Steps {
		for _, st := range steps {
			town := r.d.Plan.Towns[r.d.Plan.Act(st.Area)]
			if st.Area == area || town == 0 || r.d.Plan.IsTown(st.Area) {
				continue
			}
			hops, err := r.d.Mover.Route(town, st.Area)
			if err != nil || len(hops) < 2 {
				continue
			}
			for _, h := range hops[:len(hops)-1] {
				if h == area {
					return true
				}
			}
		}
	}
	return false
}

func potionName(a SafetyAction) string {
	if a == SafetyDrinkRejuv {
		return "rejuvenation"
	}
	return "healing"
}
