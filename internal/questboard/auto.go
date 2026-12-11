package questboard

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Opt-in auto-start and the away behaviour (slice S8; design 1.1, 2 and 4.3; user decisions 2026-11-16).
//
// A quest the player marked `auto` starts by itself when its offer is SAFE (never risky, too hard or unknown), the hero
// is in a calm state and the limits below allow it. The start shows a countdown first (AutoOptions.DelaySec) that the
// player can cancel from the page. A start covers the current chunk only: the next chunk raises its own offer, which
// auto-starts only if the quest is still marked and the offer is still safe. The hand-in stays the player's tap while the
// player is present; only a chunk the board started by itself is handed in by the board, and only while the player is
// away: no watch client has asked for the board for AutoOptions.AwayMin minutes. Everything the controller did while the
// player was away is listed on the "while you were away" card until the player dismisses it.
//
// The controller holds no progress: the opt-in flags, the Auto mark on the plan record and the event log are in the plan
// file, so a restart loses nothing but the countdown (it starts again).

// AutoOptions are the data knobs of the controller (internal/env quests.auto*, quests.awayMin). Negative values are zero.
type AutoOptions struct {
	DelaySec int // countdown before an auto-start; 0 starts at once (quests.autoDelaySec)
	AwayMin  int // no watch activity for this long means the player is away (quests.awayMin)
	HoldMin  int // no auto-start this long after the player paused or reset (quests.autoHoldMin)
	GapMin   int // at least this long between two auto-started chunks (quests.autoGapMin)
	DayCap   int // at most this many auto-started chunks per 24 hours; 0 means none (quests.autoDayCap)
	// The park release (release.go): a parked chunk stops holding the board after ReleaseMin minutes (0: never) and is
	// retried by the board at most ReleaseRetries times on a doubling wait, then only after the hero changed.
	ReleaseMin     int  // quests.parkReleaseMin
	ReleaseRetries int  // quests.parkReleaseRetries
	SpendCap       int  // quests.spendCapFails: failed slices on an optional quest before the gold cap (spendcap.go); 0 off
	SpendRelevel   int  // quests.spendCapLevels
	All            bool // quests.autoAll: every autoStart allowed quest counts as opted in; the board hands in its own chunks at any time
}

// DefaultAutoOptions are the values of the knobs.
// The spend cap is off here: its default lives in the knob quests.spendCapFails (internal/env), read by the bot.
func DefaultAutoOptions() AutoOptions {
	return AutoOptions{DelaySec: 20, AwayMin: 10, HoldMin: 15, GapMin: 30, DayCap: 6, ReleaseMin: 10, ReleaseRetries: 3}
}

func mins(n int) time.Duration {
	if n < 0 {
		n = 0
	}
	return time.Duration(n) * time.Minute
}

// AutoInput is what the bot loop knows at a tick.
type AutoInput struct {
	Paused bool // the player's pause (or a freeze) is on
	Calm   bool // not in a fight: a start now disturbs nothing
	// The hero's state for the retry rule of autoStart ready quests (see Try).
	Level int
	Torso bool
	Merc  bool
	// Farming is true while a boss farm goal (runs), the loot farm or the gold farm order is active: the act hop
	// (autoStart firstKill) never starts then, so a Mephisto farm does not walk into the red portal.
	Farming bool
	// The wake of a released chunk whose timed retries are spent (release.go): the gold carried and stashed, and a
	// fingerprint of the worn gear ("" unknown: never a change).
	Gold int
	Kit  string
}

// AutoKind is what a tick did.
type AutoKind string

const (
	AutoNone      AutoKind = ""
	AutoCountdown AutoKind = "countdown" // a start is counting down
	AutoStarted   AutoKind = "started"   // the chunk was accepted by itself this tick
	AutoHandingIn AutoKind = "handingin" // the board hands in a chunk it started, the player being away
)

// AutoAct is the answer of AutoTick.
type AutoAct struct {
	Kind         AutoKind
	Quest, Chunk string
}

// AutoPending is a start that counts down.
type AutoPending struct {
	Quest, Chunk, Title string
	Ends                time.Time
}

// autoState is the controller's memory of this process; nothing here is persisted.
type autoState struct {
	am      sync.Mutex // guards the fields; taken inside e.mu, never the other way round
	born    time.Time  // process start: with no watch client yet, away counts from here
	seen    time.Time  // last watch activity
	hold    time.Time  // last player pause or reset
	pending *AutoPending
	muted   map[string]bool // chunks whose countdown the player cancelled, until they leave the offer
	tried   map[string]bool // chunks the board handed in (or tried to) this process
	why     string          // why an opted-in offer does not start now, in words
	lastIn  AutoInput       // the input of the last tick (ReleaseHolds words the rows with it)
	logged  string          // the last why that was logged, so a lasting reason logs once
}

// Touch records watch activity: the board was asked for by a client.
func (e *Exec) Touch() {
	now := e.o.Now()
	e.ax.am.Lock()
	e.ax.seen = now
	e.ax.am.Unlock()
}

// NoteHold records a player pause or reset: nothing starts by itself for HoldMin minutes and a countdown is dropped.
func (e *Exec) NoteHold() {
	now := e.o.Now()
	e.ax.am.Lock()
	e.ax.hold = now
	e.dropPendingLocked("you paused or reset")
	e.ax.am.Unlock()
}

// SetAutoOptions follows the knobs at run time.
func (e *Exec) SetAutoOptions(o AutoOptions) {
	e.mu.Lock()
	e.o.Auto = o
	e.mu.Unlock()
}

// awayAt reports away at now (callers hold ax.am). With no client seen since the process started, away counts from the
// start: a hero left running overnight is away after AwayMin minutes without anyone opening the page.
func (e *Exec) awayAt(now time.Time, o AutoOptions) bool {
	ref := e.ax.seen
	if ref.IsZero() || ref.Before(e.ax.born) {
		ref = e.ax.born
	}
	return now.Sub(ref) >= mins(o.AwayMin)
}

// autoAll reports the knob quests.autoAll (every allowed quest counts as opted in).
func (e *Exec) autoAll() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.o.Auto.All
}

// Away reports whether no watch client has asked for the board for AwayMin minutes.
func (e *Exec) Away() bool { return e.AutoState().Away }

// CancelAuto ends a running countdown (the player's Cancel): the offer does not auto-start again until it has left the
// offer list or the process restarts; the opt-in flag stays. chunk "" matches the countdown of the quest.
func (e *Exec) CancelAuto(quest, chunk string) bool {
	e.ax.am.Lock()
	defer e.ax.am.Unlock()
	p := e.ax.pending
	if p == nil || p.Quest != quest || (chunk != "" && p.Chunk != chunk) {
		return false
	}
	if e.ax.muted == nil {
		e.ax.muted = map[string]bool{}
	}
	e.ax.muted[ChunkKey(p.Quest, p.Chunk)] = true
	e.dropPendingLocked("you cancelled it")
	return true
}

// setWhyLocked sets the held-back reason (callers hold ax.am) and logs it once per change.
func (e *Exec) setWhyLocked(why string) {
	// a cancelled countdown already says why; the plain gate reason of the same tick must not replace it
	if why != "" && strings.HasPrefix(e.ax.why, "countdown for ") && strings.HasSuffix(e.ax.why, ": "+why) {
		return
	}
	e.ax.why = why
	if why != e.ax.logged {
		e.ax.logged = why
		e.journalHold(why)
		if why != "" {
			e.o.Log("quest auto-start held back", "why", why)
		}
	}
}

// dropPendingLocked ends a running countdown and records why (callers hold ax.am); without one it does nothing.
func (e *Exec) dropPendingLocked(reason string) {
	p := e.ax.pending
	if p == nil {
		return
	}
	e.ax.pending = nil
	e.setWhyLocked("countdown for " + p.Title + " cancelled: " + reason)
}

// AutoSnapshot is what the API shows of the controller.
type AutoSnapshot struct {
	Pending *AutoPending
	Away    bool
	Why     string
	Opt     AutoOptions
}

// AutoState is read by the desk for GET /api/quests.
func (e *Exec) AutoState() AutoSnapshot {
	e.mu.Lock()
	o := e.o.Auto
	e.mu.Unlock()
	now := e.o.Now()
	e.ax.am.Lock()
	defer e.ax.am.Unlock()
	s := AutoSnapshot{Away: e.awayAt(now, o), Why: e.ax.why, Opt: o}
	if p := e.ax.pending; p != nil {
		c := *p
		s.Pending = &c
	}
	return s
}

// AwayEvents are the controller events the player has not dismissed yet that happened while the player was away,
// oldest first.
func (e *Exec) AwayEvents() ([]AutoEvent, error) {
	plan, _, err := e.st.Load()
	if err != nil {
		return nil, err
	}
	var out []AutoEvent
	for _, ev := range plan.AutoLog {
		if ev.Away && ev.At.After(plan.AwaySeen) {
			out = append(out, ev)
		}
	}
	return out, nil
}

// autoGate is why nothing may start by itself now ("" when the state allows it). The rate limits are counted from the
// plan's event log, so a restart cannot reset them.
func (e *Exec) autoGate(plan Plan, in AutoInput, now time.Time, hop bool) string {
	o := e.o.Auto
	if why := e.stateGate(in, now); why != "" {
		return why
	}
	switch {
	case o.DayCap <= 0:
		return "auto-start is limited to zero starts a day"
	}
	var day int
	var last time.Time
	for _, ev := range plan.AutoLog {
		if ev.Kind != EvAutoStart {
			continue
		}
		if now.Sub(ev.At) < 24*time.Hour {
			day++
		}
		if ev.At.After(last) {
			last = ev.At
		}
	}
	if !hop && !last.IsZero() && now.Sub(last) < mins(o.GapMin) { // the hop follows its boss kill at once, so the gap does not hold it
		return fmt.Sprintf("the last auto-start was less than %d minutes ago", o.GapMin)
	}
	if day >= o.DayCap {
		return fmt.Sprintf("the limit of %d auto-starts a day is reached", o.DayCap)
	}
	return ""
}

// stateGate is the part of autoGate that every start by the board obeys, the release retry too (it has no rate limit of
// its own beyond its back-off). Callers hold ax.am.
func (e *Exec) stateGate(in AutoInput, now time.Time) string {
	switch {
	case in.Paused:
		return "the bot is paused"
	case !e.ax.hold.IsZero() && now.Sub(e.ax.hold) < mins(e.o.Auto.HoldMin):
		return "you paused or reset a moment ago"
	case !in.Calm:
		return "a fight is on"
	case e.o.Mode == "idle":
		return "the mode is idle, which waits for you"
	}
	return ""
}

// autoCandidate is the first opted-in chunk whose offer is safe, and a held-back reason for the first opted-in chunk
// that is not. Only the word `safe` qualifies: risky, too hard and unknown never start by themselves.
func (e *Exec) autoCandidate(vs []QuestView, plan Plan, diff int, in AutoInput) (Ref, string, string) {
	var held string
	for _, v := range vs {
		q, err := e.b.Quest(v.ID)
		selfStart := err == nil && q.AutoStart == "ready" // the act boss quest: no opt-in, the knob quests.board is the consent
		if err == nil && q.AutoStart == "firstKill" {
			// The act hop: no opt-in, no readiness word (the boss is dead), no retry rule; only a farm holds it back.
			if in.Farming {
				continue
			}
			for _, cv := range v.Chunks {
				if cv.State == Ready {
					return Ref{v.ID, cv.ID}, v.Title, ""
				}
			}
			continue
		}
		if !selfStart && !plan.AutoStart(diff, v.ID) && !e.o.Auto.All {
			continue
		}
		if err != nil || (q.AutoStart != "allowed" && !selfStart) {
			if err == nil && e.o.Auto.All && !plan.AutoStart(diff, v.ID) {
				continue // opted in by the knob, not by the player: a never quest is silently not auto
			}
			if held == "" {
				held = v.Title + " is marked auto but the quest is never auto-started"
			}
			continue
		}
		ready := false
		for _, cv := range v.Chunks {
			if cv.State != Ready {
				continue
			}
			ready = true
			if cv.Reason != ReadySafe {
				if held == "" {
					held = v.Title + " is not safe enough to start by itself; it waits for you"
				}
				continue
			}
			why := plan.spendHold(e.o.Auto, Difficulties[diff], v.ID, in.Level)
			if why == "" {
				why = releaseHold(e.o.Auto, plan.releaseOf(Difficulties[diff], v.ID, cv.ID), in, e.o.Now())
			}
			if why != "" {
				if held == "" {
					held = v.Title + ": " + why
				}
				continue
			}
			if selfStart {
				if why := retryWhy(plan, q, cv.ID, Difficulties[diff], in); why != "" {
					if held == "" {
						held = v.Title + ": " + why
					}
					continue
				}
			}
			return Ref{v.ID, cv.ID}, v.Title, ""
		}
		if !ready && held == "" {
			held = v.Title + " has no ready chunk (" + v.Why + ")"
		}
	}
	return Ref{}, "", held
}

// openWhy is the held-back reason while a chunk is open: which one, and its stored status or park code.
func openWhy(plan Plan, diff int, o []Ref) string {
	r := o[0]
	d := Difficulties[diff]
	for _, run := range plan.Runs {
		if run.Quest == r.Quest && run.Chunk == r.Chunk && run.Diff == d && run.Status.Live() {
			if run.Code != "" {
				return fmt.Sprintf("%s is open (%s: %s)", ChunkKey(r.Quest, r.Chunk), run.Status, run.Code)
			}
			return fmt.Sprintf("%s is open (%s)", ChunkKey(r.Quest, r.Chunk), run.Status)
		}
	}
	return ChunkKey(r.Quest, r.Chunk) + " is open"
}

// AutoTick is one tick of the controller: it counts a start down, starts the chunk, or hands in a chunk the board
// started while the player is away. It never blocks (the hand-in dialogue runs on its own goroutine, like the desk's) and
// does nothing while the knob is off.
func (e *Exec) AutoTick(in AutoInput) (AutoAct, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.o.Enabled {
		return AutoAct{}, nil
	}
	now := e.o.Now()
	vs, plan, diff, err := e.derive()
	if err != nil {
		return AutoAct{}, err
	}
	e.ax.am.Lock()
	if in.Paused {
		e.ax.hold = now
		e.dropPendingLocked("the bot is paused")
	}
	e.ax.lastIn = in
	away := e.awayAt(now, e.o.Auto) || e.o.Auto.All
	e.ax.am.Unlock()

	e.autoRetryTick(plan, diff, in, now) // a parked boss counts as open below: lift it first when the retry rule allows
	if _, ok := e.releaseTick(in, now); ok {
		// a park older than quests.parkReleaseMin no longer holds the board: derive again, the other quests are free
		if vs2, _, _, err := e.derive(); err == nil {
			vs = vs2
		}
	}
	if p2, _, err := e.st.Load(); err == nil {
		plan = p2
	}
	o := e.open(vs, plan, diff)
	if len(o) > 0 {
		e.ax.am.Lock()
		e.dropPendingLocked("a quest dialogue or hand-in is open")
		if e.ax.pending == nil {
			// say what the controller waits for, and log it again whenever it changes (an open or parked chunk used to leave the
			// first held-back reason on the page for the whole run)
			e.setWhyLocked(openWhy(plan, diff, o))
		}
		e.ax.am.Unlock()
		return e.autoHandInLocked(vs, plan, diff, o, in, away), nil
	}
	cand, title, held := e.autoCandidate(vs, plan, diff, in)
	e.ax.am.Lock()
	// a muted countdown stays muted while its chunk is still on offer
	for k := range e.ax.muted {
		if k != ChunkKey(cand.Quest, cand.Chunk) {
			delete(e.ax.muted, k)
		}
	}
	if cand.Quest == "" || e.ax.muted[ChunkKey(cand.Quest, cand.Chunk)] {
		reason := held
		if cand.Quest != "" {
			reason = "you cancelled it"
		} else if e.ax.pending != nil {
			reason = "the offer is gone (" + held + ")"
			if held == "" {
				reason = "the offer is gone"
			}
		}
		if e.ax.pending != nil {
			e.dropPendingLocked(reason)
		} else {
			e.setWhyLocked(reason)
		}
		e.ax.am.Unlock()
		if cand.Quest == "" {
			// no quest wants the board by itself: a chunk the board released may go again once its back-off is over
			if act, ok := e.parkRetryLocked(vs, plan, diff, in, now); ok {
				return act, nil
			}
		}
		return AutoAct{}, nil
	}
	if why := e.autoGate(plan, in, now, e.isHop(cand)); why != "" {
		if e.ax.pending != nil {
			e.dropPendingLocked(why)
		} else {
			e.setWhyLocked(why)
		}
		e.ax.am.Unlock()
		return AutoAct{}, nil
	}
	e.setWhyLocked("")
	p := e.ax.pending
	if p == nil || p.Quest != cand.Quest || p.Chunk != cand.Chunk {
		p = &AutoPending{Quest: cand.Quest, Chunk: cand.Chunk, Title: title, Ends: now.Add(time.Duration(maxInt(e.o.Auto.DelaySec, 0)) * time.Second)}
		e.ax.pending = p
		e.o.Log("quest auto-start counting down", "quest", cand.Quest, "chunk", cand.Chunk, "ends", p.Ends)
	}
	if now.Before(p.Ends) {
		e.ax.am.Unlock()
		return AutoAct{Kind: AutoCountdown, Quest: cand.Quest, Chunk: cand.Chunk}, nil
	}
	e.ax.pending = nil
	e.ax.am.Unlock()
	ev := AutoEvent{At: now.UTC(), Quest: cand.Quest, Chunk: cand.Chunk, Kind: EvAutoStart, Away: away}
	if err := e.acceptLocked(vs, plan, diff, cand.Quest, cand.Chunk, &ev); err != nil {
		return AutoAct{}, err
	}
	if q, err := e.b.Quest(cand.Quest); err == nil && q.AutoStart == "ready" {
		e.noteTry(cand.Quest, cand.Chunk, Difficulties[diff], in, now)
	}
	e.o.Log("quest auto-started", "quest", cand.Quest, "chunk", cand.Chunk, "away", away)
	return AutoAct{Kind: AutoStarted, Quest: cand.Quest, Chunk: cand.Chunk}, nil
}

func (e *Exec) isHop(r Ref) bool {
	q, err := e.b.Quest(r.Quest)
	return err == nil && q.AutoStart == "firstKill"
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// autoHandInLocked hands in the one accepted chunk when the board started it, it waits at the NPC and the player is
// away. A present player taps Hand in; if they leave, the next tick after AwayMin minutes does it.
func (e *Exec) autoHandInLocked(vs []QuestView, plan Plan, diff int, o []Ref, in AutoInput, away bool) AutoAct {
	if len(o) != 1 || !away || in.Paused || !in.Calm || e.handing {
		return AutoAct{}
	}
	r := o[0]
	_, cv, ok := chunkView(vs, r.Quest, r.Chunk)
	if !ok || cv.State != Awaiting || !plan.autoRecord(diff, r.Quest, r.Chunk) {
		return AutoAct{}
	}
	k := ChunkKey(r.Quest, r.Chunk)
	e.ax.am.Lock()
	if e.ax.tried[k] {
		e.ax.am.Unlock()
		return AutoAct{}
	}
	if e.ax.tried == nil {
		e.ax.tried = map[string]bool{}
	}
	e.ax.tried[k] = true
	e.ax.am.Unlock()
	go e.autoHandIn(r)
	return AutoAct{Kind: AutoHandingIn, Quest: r.Quest, Chunk: r.Chunk}
}

func (e *Exec) autoHandIn(r Ref) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	res, err := e.HandIn(ctx, r.Quest, r.Chunk)
	ev := AutoEvent{At: e.o.Now().UTC(), Quest: r.Quest, Chunk: r.Chunk, Kind: EvAutoHandIn, Away: true, Awarded: res.Awarded}
	switch {
	case err != nil:
		ev.Kind, ev.Note = EvAutoHandInFailed, cleanErr(err)
	case res.Outcome == HandInDone:
	case res.Outcome == HandInConfirming:
		ev.Note = "the reward was seen; the game has not confirmed it yet"
	default:
		ev.Kind, ev.Note = EvAutoHandInFailed, res.Why
	}
	if err := e.st.AddAutoEvent(ev); err != nil {
		e.o.Log("quest auto event not saved", "err", err)
	}
}

// autoRecord reports whether the accepted record of the chunk was written by the auto-start controller.
func (p Plan) autoRecord(diff int, quest, chunk string) bool {
	for _, r := range p.Accepted {
		if r.Quest == quest && r.Chunk == chunk && r.Diff == Difficulties[diff] {
			return r.Auto
		}
	}
	return false
}

func (e *Exec) noteTry(quest, chunk, diff string, in AutoInput, now time.Time) {
	t := Try{Quest: quest, Chunk: chunk, Diff: diff, At: now.UTC(), Level: in.Level, Torso: in.Torso, Merc: in.Merc}
	if err := e.st.AddTry(t); err != nil {
		e.o.Log("quest auto: attempt not saved", "chunk", ChunkKey(quest, chunk), "err", err)
	}
}

// retryWhy is the retry rule of a quest the board starts by itself: the first attempt needs nothing; the next waits for a
// changed state (levels gained, a filled body slot, a revived merc) and the attempts are capped (quest data autoRetry). ""
// means the attempt may go; otherwise the words say what it waits for.
func retryWhy(plan Plan, q Quest, chunk, diff string, in AutoInput) string {
	if q.AutoRetry == nil {
		return ""
	}
	tries := plan.triesOf(diff, q.ID, chunk)
	if len(tries) == 0 {
		return ""
	}
	if len(tries) >= q.AutoRetry.Max {
		return fmt.Sprintf("boss_failed: %d attempts by itself are spent; it waits for you", len(tries))
	}
	last := tries[len(tries)-1]
	if in.Level >= last.Level+q.AutoRetry.Levels || (in.Torso && !last.Torso) || (in.Merc && !last.Merc) {
		return ""
	}
	return fmt.Sprintf("the last attempt was at level %d; the next waits for %d more levels, body armour or a living merc", last.Level, q.AutoRetry.Levels)
}

// autoRetryTick lifts the park of a boss quest the board started itself when the retry rule allows (a changed state,
// attempts left), and stops for good when the cap is spent: the chunk stays parked and a bossFailed event says so once.
// A park of a quest the player started is the player's to clear. Callers hold e.mu.
func (e *Exec) autoRetryTick(plan Plan, diff int, in AutoInput, now time.Time) {
	if !e.o.SM || in.Paused || !in.Calm {
		return
	}
	d := Difficulties[diff]
	m, err := e.st.LoadSM(e.smDone())
	if err != nil {
		return
	}
	for _, r := range m.Live(e.b, d) {
		if r.Status != RunParked || closureExempt(r) || r.Code == "game_failed" || worldPark(r.Code) { // no_exit, no_path: the pause policy's timer (ResumeTick)
			continue
		}
		q, err := e.b.Quest(r.Quest)
		if err != nil || q.AutoStart != "ready" {
			continue
		}
		tries := plan.triesOf(d, r.Quest, r.Chunk)
		if len(tries) == 0 {
			continue
		}
		why := retryWhy(plan, q, r.Chunk, d, in)
		if why == "" {
			e.autoRetry(r, d, in, now)
			return
		}
		if len(tries) >= q.AutoRetry.Max {
			e.bossFailedOnce(plan, r, tries[len(tries)-1], why)
		}
	}
}

func (e *Exec) autoRetry(r Run, diff string, in AutoInput, now time.Time) {
	err := e.st.UpdateSM(e.smDone(), func(m *SM) error {
		_, _, err := m.Retry(e.b, diff, r.Quest, r.Chunk, false, now)
		return err
	})
	if err != nil {
		e.o.Log("quest board: boss retry not saved", "chunk", ChunkKey(r.Quest, r.Chunk), "err", err)
		return
	}
	key := ChunkKey(r.Quest, r.Chunk)
	delete(e.rs, key)
	e.noteTry(r.Quest, r.Chunk, diff, in, now)
	if err := e.st.AddAutoEvent(AutoEvent{At: now.UTC(), Quest: r.Quest, Chunk: r.Chunk, Kind: EvAutoRetry, Away: e.awayAtLocked(now),
		Note: fmt.Sprintf("after %d deaths, now level %d", r.Deaths, in.Level)}); err != nil {
		e.o.Log("quest board: boss retry event not saved", "err", err)
	}
	e.o.Log("quest board: boss park lifted by the retry rule", "chunk", key, "level", in.Level)
	if u, ok := e.act.(unparker); ok {
		if q, err := e.b.Quest(r.Quest); err == nil {
			if c, err := q.ChunkByID(r.Chunk); err == nil {
				u.Unpark(q, c)
			}
		}
	}
}

func (e *Exec) bossFailedOnce(plan Plan, r Run, last Try, why string) {
	for _, ev := range plan.AutoLog {
		if ev.Kind == EvBossFailed && ev.Quest == r.Quest && ev.Chunk == r.Chunk && !ev.At.Before(last.At) {
			return
		}
	}
	if err := e.st.AddAutoEvent(AutoEvent{At: e.o.Now().UTC(), Quest: r.Quest, Chunk: r.Chunk, Kind: EvBossFailed, Note: why}); err != nil {
		e.o.Log("quest board: boss_failed event not saved", "err", err)
		return
	}
	e.o.Log("quest board: boss_failed", "chunk", ChunkKey(r.Quest, r.Chunk), "why", why)
}
