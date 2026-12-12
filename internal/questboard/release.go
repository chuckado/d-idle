package questboard

import (
	"fmt"
	"time"
)

// The park release (card parkrelease, owner decision 2026-12-06): a parked chunk is a live run, and with one quest live at
// a time (D5) it held the whole board. A fresh earned Paladin froze Andariel, the Cain scroll and the Countess for 1.7 h
// behind Tools of the Trade (gave up: the route guard wanted 180 life, the hero had 165). With quests.parkReleaseMin above
// 0 the board lets go of a park after that many minutes: the run is closed (as a Stop would), a ParkRelease record keeps what
// happened, and the other ready quests can start under their own readiness and gates (nothing here loosens them).
//
// The released chunk is retried by the board later with a back-off: retry k is due ReleaseMin * 2^(k-1) minutes after the
// k-th release; after ReleaseRetries releases it waits for the hero to change (a level, the worn gear, or the gold by a
// fifth) since the last release. A retry starts only while no other quest wants the board (an auto-start candidate wins),
// so a chunk that parks again cannot starve the others: every park is let go again after ReleaseMin.
//
// The player stays in charge: a player-paused bot releases and retries nothing; the player's Stop records a player stop
// that the board never retries itself (and an opted-in auto-start of that chunk waits out the same back-off); the player's
// own Start clears the record. Softcore and hardcore are the same.

// ParkRelease is one parked chunk the board let go of (By "board"), or one the player stopped (By "player").
type ParkRelease struct {
	Quest string    `json:"quest"`
	Chunk string    `json:"chunk"`
	Diff  string    `json:"difficulty"`
	By    string    `json:"by"`
	At    time.Time `json:"at"`
	N     int       `json:"n"`              // board releases of this chunk since the player last started it
	Code  string    `json:"code,omitempty"` // the park code
	Why   string    `json:"why,omitempty"`  // the park in words
	// The hero when it was released: after ReleaseRetries the next retry waits for one of these to change.
	Level int    `json:"level,omitempty"`
	Gold  int    `json:"gold,omitempty"`
	Kit   string `json:"kit,omitempty"`
}

const (
	ReleaseByBoard  = "board"
	ReleaseByPlayer = "player"

	EvParkRelease   = "parkRelease" // the board let go of a parked chunk (release.go)
	EvParkRetry     = "parkRetry"   // the board started a released chunk again (release.go)
	releasedMax     = 50            // records kept in the plan file
	releaseShiftMax = 6             // the back-off doubles at most this many times
	goldWakeMin     = 1000          // a gold change below this never wakes a spent chunk
	goldWakeDiv     = 5             // nor one below a fifth of the gold at the release
)

// releaseOf is the record of a chunk in one difficulty, or nil.
func (p Plan) releaseOf(diff, quest, chunk string) *ParkRelease {
	for i := range p.Released {
		r := &p.Released[i]
		if r.Quest == quest && r.Chunk == chunk && r.Diff == diff {
			return r
		}
	}
	return nil
}

// setRelease stores r in place of an older record of the same chunk.
func (s *Store) setRelease(r ParkRelease) error {
	return s.update(func(p *Plan) error {
		out := p.Released[:0]
		for _, o := range p.Released {
			if o.Quest != r.Quest || o.Chunk != r.Chunk || o.Diff != r.Diff {
				out = append(out, o)
			}
		}
		out = append(out, r)
		if n := len(out) - releasedMax; n > 0 {
			out = append([]ParkRelease(nil), out[n:]...)
		}
		p.Released = out
		return nil
	})
}

// dropRelease forgets the record of a chunk (the player's own Start).
func (s *Store) dropRelease(quest, chunk, diff string) error {
	p, _, err := s.Load()
	if err != nil || p.releaseOf(diff, quest, chunk) == nil {
		return err
	}
	return s.update(func(p *Plan) error {
		out := p.Released[:0]
		for _, o := range p.Released {
			if o.Quest != quest || o.Chunk != chunk || o.Diff != diff {
				out = append(out, o)
			}
		}
		p.Released = out
		return nil
	})
}

// releaseWait is how long after the record the chunk may start by itself again: ReleaseMin doubled for every release
// after the first.
func releaseWait(o AutoOptions, r ParkRelease) time.Duration {
	k := max(r.N, 1) - 1
	return mins(o.ReleaseMin) << min(k, releaseShiftMax)
}

// heroChanged is the wake of a chunk whose timed retries are spent: a level, the worn gear or the gold moved.
func heroChanged(r ParkRelease, in AutoInput) bool {
	if in.Level > r.Level && in.Level > 0 {
		return true
	}
	if in.Kit != "" && r.Kit != "" && in.Kit != r.Kit {
		return true
	}
	d := in.Gold - r.Gold
	if d < 0 {
		d = -d
	}
	return in.Gold > 0 && d >= max(goldWakeMin, r.Gold/goldWakeDiv)
}

// releaseHold says why a released or player-stopped chunk does not start by itself now ("" when it may). The board's own
// knobs are read from o; with quests.parkReleaseMin 0 nothing is held.
func releaseHold(o AutoOptions, r *ParkRelease, in AutoInput, now time.Time) string {
	if r == nil || o.ReleaseMin <= 0 {
		return ""
	}
	if due := r.At.Add(releaseWait(o, *r)); now.Before(due) {
		left := ceilMin(due.Sub(now))
		if r.By == ReleaseByPlayer {
			return fmt.Sprintf("you stopped it; it does not start by itself for about %d min", left)
		}
		return fmt.Sprintf("parked earlier (%s); the board tries it again in about %d min", nonEmpty(r.Why, r.Code), left)
	}
	if r.By == ReleaseByBoard && r.N > o.ReleaseRetries && !heroChanged(*r, in) {
		return fmt.Sprintf("parked %d times; it waits for a level, gear or gold change", r.N)
	}
	return ""
}

// ReleaseIn is the minutes until the board lets go of a parked run (ok false: it never does, the knob is 0 or the
// executor runs without the machine). 0 means at the next tick.
func (e *Exec) ReleaseIn(run Run) (int, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.o.SM || e.o.Auto.ReleaseMin <= 0 || run.Status != RunParked {
		return 0, false
	}
	if run.ParkedAt.IsZero() {
		return e.o.Auto.ReleaseMin, true
	}
	left := run.ParkedAt.Add(mins(e.o.Auto.ReleaseMin)).Sub(e.o.Now())
	if left <= 0 {
		return 0, true
	}
	return ceilMin(left), true
}

// ceilMin is d in whole minutes, rounded up.
func ceilMin(d time.Duration) int { return int((d + time.Minute - 1) / time.Minute) }

// ReleaseHolds lists, by chunk key, why a released or player-stopped chunk of the current difficulty does not start by
// itself now; the desk shows it on the row and the scripted tapper leaves such a row alone. It reads the hero as the last
// auto tick saw it.
func (e *Exec) ReleaseHolds() map[string]string {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := map[string]string{}
	if !e.o.Enabled || e.o.Auto.ReleaseMin <= 0 {
		return out
	}
	plan, _, err := e.st.Load()
	if err != nil {
		return out
	}
	d := Difficulties[e.env.Diff()]
	e.ax.am.Lock()
	in := e.ax.lastIn
	e.ax.am.Unlock()
	now := e.o.Now()
	for i := range plan.Released {
		r := &plan.Released[i]
		if r.Diff != d {
			continue
		}
		if why := releaseHold(e.o.Auto, r, in, now); why != "" {
			out[ChunkKey(r.Quest, r.Chunk)] = why
		}
	}
	return out
}

// releaseTick lets go of a parked head older than ReleaseMin: the run (and every run that waits for it) is closed, the
// record and an event are written. It reports the chunk it released. Callers hold e.mu.
func (e *Exec) releaseTick(in AutoInput, now time.Time) (Ref, bool) {
	o := e.o.Auto
	if !e.o.SM || o.ReleaseMin <= 0 || in.Paused {
		return Ref{}, false
	}
	diff := e.env.Diff()
	d := Difficulties[diff]
	m, err := e.st.LoadSM(e.smDone())
	if err != nil {
		return Ref{}, false
	}
	live := m.Live(e.b, d)
	if len(live) == 0 || live[0].Status != RunParked {
		return Ref{}, false
	}
	run := live[0]
	if run.ParkedAt.IsZero() {
		e.stampPark(run.Quest, run.Chunk, d, now, in.Level) // a park written by a path that keeps no time: the wait starts now
		return Ref{}, false
	}
	if now.Sub(run.ParkedAt) < mins(o.ReleaseMin) {
		return Ref{}, false
	}
	q, qerr := e.b.Quest(run.Quest)
	c, cerr := e.b.Chunk(run.Quest, run.Chunk)
	if qerr != nil || cerr != nil {
		return Ref{}, false
	}
	key := ChunkKey(run.Quest, run.Chunk)
	why := smParkText(q, run)
	if rs := e.rs[key]; rs != nil && rs.lastWhy != "" {
		why = rs.lastWhy // the guard's own words ("needs 180 life") say more than the code's sentence
	}
	plan, _, err := e.st.Load()
	if err != nil {
		return Ref{}, false
	}
	n := 1
	if prev := plan.releaseOf(d, run.Quest, run.Chunk); prev != nil && prev.By == ReleaseByBoard {
		n = prev.N + 1
	}
	rel := ParkRelease{Quest: run.Quest, Chunk: run.Chunk, Diff: d, By: ReleaseByBoard, At: now.UTC(), N: n, Code: run.Code, Why: why,
		Level: in.Level, Gold: in.Gold, Kit: in.Kit}
	if err := e.st.setRelease(rel); err != nil {
		e.o.Log("quest board: release not saved", "chunk", key, "err", err)
		return Ref{}, false
	}
	var changed []Ref
	if err := e.st.UpdateSM(e.smDone(), func(m *SM) error {
		changed, _ = m.Stop(e.b, d, run.Quest, run.Chunk)
		return nil
	}); err != nil {
		e.o.Log("quest board: release not saved", "chunk", key, "err", err)
		return Ref{}, false
	}
	for _, r := range changed {
		delete(e.rs, ChunkKey(r.Quest, r.Chunk))
	}
	e.act.Stop(q, c)
	note := fmt.Sprintf("%s; released after %d min, park %d", why, int(now.Sub(run.ParkedAt).Minutes()), n)
	if err := e.st.AddAutoEvent(AutoEvent{At: now.UTC(), Quest: run.Quest, Chunk: run.Chunk, Kind: EvParkRelease, Away: e.awayAtLocked(now), Note: why}); err != nil {
		e.o.Log("quest board: release event not saved", "err", err)
	}
	e.o.Log("quest board: parked chunk released, the board moves on", "chunk", key, "code", run.Code, "note", note)
	return Ref{run.Quest, run.Chunk}, true
}

// parkRetryLocked starts the first chunk the board released whose back-off is over, when the hero is calm and the
// player neither paused nor stopped anything. A boss quest the board starts itself is left to its own retry rule
// (autoCandidate). Callers hold e.mu, and call it only when no auto-start candidate wants the board.
func (e *Exec) parkRetryLocked(vs []QuestView, plan Plan, diff int, in AutoInput, now time.Time) (AutoAct, bool) {
	o := e.o.Auto
	if !e.o.SM || o.ReleaseMin <= 0 {
		return AutoAct{}, false
	}
	e.ax.am.Lock()
	gate := e.stateGate(in, now)
	e.ax.am.Unlock()
	if gate != "" {
		return AutoAct{}, false
	}
	d := Difficulties[diff]
	for _, r := range plan.Released {
		if r.Diff != d || r.By != ReleaseByBoard || releaseHold(o, &r, in, now) != "" || plan.spendHold(o, d, r.Quest, in.Level) != "" {
			continue
		}
		if q, err := e.b.Quest(r.Quest); err != nil || q.AutoStart == "ready" {
			continue
		}
		if _, cv, ok := chunkView(vs, r.Quest, r.Chunk); !ok || cv.State != Ready {
			continue
		}
		ev := AutoEvent{At: now.UTC(), Quest: r.Quest, Chunk: r.Chunk, Kind: EvParkRetry, Away: e.awayAtLocked(now), Note: fmt.Sprintf("retry %d", r.N)}
		if err := e.acceptLocked(vs, plan, diff, r.Quest, r.Chunk, &ev); err != nil {
			e.o.Log("quest board: release retry refused", "chunk", ChunkKey(r.Quest, r.Chunk), "err", err)
			continue
		}
		if u, ok := e.act.(unparker); ok {
			if q, err := e.b.Quest(r.Quest); err == nil {
				if c, err := q.ChunkByID(r.Chunk); err == nil {
					u.Unpark(q, c)
				}
			}
		}
		e.o.Log("quest board: released chunk started again", "chunk", ChunkKey(r.Quest, r.Chunk), "retry", r.N)
		return AutoAct{Kind: AutoStarted, Quest: r.Quest, Chunk: r.Chunk}, true
	}
	return AutoAct{}, false
}

// noteStop records the player's Stop of a live run, keeping the board's release count. Callers hold e.mu.
func (e *Exec) noteStop(quest, chunk string) {
	if e.o.Auto.ReleaseMin <= 0 {
		return
	}
	d := Difficulties[e.env.Diff()]
	plan, _, err := e.st.Load()
	if err != nil {
		return
	}
	n := 0
	if prev := plan.releaseOf(d, quest, chunk); prev != nil {
		n = prev.N
	}
	if err := e.st.setRelease(ParkRelease{Quest: quest, Chunk: chunk, Diff: d, By: ReleaseByPlayer, At: e.o.Now().UTC(), N: n, Code: "stopped"}); err != nil {
		e.o.Log("quest board: stop record not saved", "chunk", ChunkKey(quest, chunk), "err", err)
	}
}

// ReleaseTick is releaseTick for the loop's every-goal tick (the bot's boardResumeTick): a hero whose goal never reaches
// the auto tick still frees the board. AutoTick does the same.
func (e *Exec) ReleaseTick(in AutoInput) (Ref, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.o.Enabled {
		return Ref{}, false
	}
	e.ax.am.Lock()
	e.ax.lastIn = in
	e.ax.am.Unlock()
	return e.releaseTick(in, e.o.Now())
}
