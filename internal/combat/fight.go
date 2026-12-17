package combat

import (
	"context"
	"d2lod-bot/internal/journal"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/resource"
)

// engageDist: a monster this close to the player is fought even when it is outside the clear radius.
const engageDist = 18

type fightSpec struct {
	only      uint32 // 0 = clear everything, else just this unit
	origin    input.Point
	radius    int
	deadline  time.Time
	perUnit   time.Duration
	noRetreat bool // started while a crowd retreat step walks: never choose the crowd retreat again, fight (nest.go)
	yield     bool // called by a stalled walk: fight what blocks it, whatever was ignored earlier
	interlude func(ctx context.Context, snap *d2.Snapshot, nearest float64, danger int) bool
}

// track is the per-target book keeping. Times accumulate only while the unit is the active target, so a monster
// that was set aside for others is not given up on for the time it spent waiting.
type track struct {
	last            time.Time
	engaged, noDrop time.Duration
	dt              time.Duration // time since the previous engage, charged to noDrop only when a cast follows
	bestLife        int
	casts           int
	approaches      int
	doorGoTos       int  // walks toward an unreachable target that may open doors on the way (doorGoToMax)
	inShot          bool // was in range with a clear line at least once
	assessAt        time.Time
	plan            reachPlan
	firePos         input.Point
	statics         int
	swings          int // attacks since its life last fell (commit.blockedSwings)
	spotMoves       int // walks to a standing spot (hammerspot.go)
}

type seenUnit struct {
	class int // monster id (statlist row), logged on the kill line
	name  string
	boss  bool
}

type fightState struct {
	aimPool      []Target // the candidates of this tick: the hostiles a point aim scores (aim.go)
	fallbackSaid bool     // the melee kill-first fallback was logged this fight
	endWhy       string   // loop exit that ended the fight (noteEnd)
	tracks       map[uint32]*track
	seen         map[uint32]seenUnit
	blacklist    map[uint32]bool
	avoided      map[uint32]bool
	tel          fightTel // fight-end summaries (telem.go)
	stalled      bool     // the no-progress watchdog already logged in this fight
	ignored      []Ignored
	lastExp      uint32
	haveExp      bool
	pendingXP    int64
	dodges       int
	mdodges      int // missile sidesteps (knob combat.missileDodge)
	kites        int // retreat steps in the current burst; resets after 10 quiet seconds
	lastKite     time.Time
	casts        int // attack casts of this fight (telemetry)
	kitesAll     int // kite steps of this fight (telemetry)
	approach     int // approach/firing-position moves of this fight (telemetry)
	novas        int
	forced       int
	ticks        int           // engage ticks (fight.tick telemetry)
	backoffsAll  int           // out-of-mana back-off steps of the whole fight
	firstCast    time.Duration // fight start to the first attack, -1 until one
	retreatWhy   string        // reason code of the latest back-off
	maxHostiles  int

	// cast-first loop (castfirst.go)
	lastCastAt time.Time // last attack cast of this fight (start of the fight until the first one)
	nearSince  time.Time // a hostile has been in cast range since then, zero when none is
	lastNova   time.Time
	lastNoCast string // reason of the latest tick that did not cast
	wdLogAt    time.Time
	starved    int // watchdog lines that found an attack too dear for the mana pool

	// life reference for "life is dropping" (kite rule): the life a couple of seconds ago
	lifeRef   int
	lifeRefAt time.Time
	everSeen  bool

	// resource policy (resource.go)
	skipPre   time.Time // no PreEngage before this time (it timed out or failed)
	restFrom  time.Time // when the current rest before a pack began
	retreated bool      // already walked out of sight for this rest
	waitFrom  time.Time // when the current out-of-mana wait began
	backoffs  int       // consecutive out-of-mana back-off steps; reset by a cast or a free skill
	fleeFrom  time.Time // start of the current break-away burst
	fleeLast  time.Time

	// Nightmare/Hell (hard.go)
	mb   resource.ManaBurnTracker
	book resource.ManaBook // our own casts, booked when the mana leaves the pool (resource/manamodel.go)
	t0   time.Time

	eg *engageRT // engagement journal (engagelog.go)
}

func newFightState() *fightState {
	return &fightState{tracks: map[uint32]*track{}, seen: map[uint32]seenUnit{}, blacklist: map[uint32]bool{}, avoided: map[uint32]bool{}}
}

// Clear kills every hostile monster within o.Radius of the origin (and anything within engageDist of the player)
// until none is left, the deadline passes or the character has to leave: ErrTownPortal (a portal was opened),
// ErrChicken (the game was left) or ErrDead are returned with the partial result.
func (f *Fighter) Clear(ctx context.Context, o ClearOpts) (ClearResult, error) {
	if err := f.refuseNoProfile(); err != nil {
		return ClearResult{}, err
	}
	if f.refuseNested("clear") {
		return ClearResult{}, nil
	}
	t := f.tune()
	f.syncMap()
	snap, err := f.read(ctx)
	if err != nil {
		return ClearResult{}, err
	}
	spec := fightSpec{radius: o.Radius, perUnit: time.Duration(t.MaxTargetSec) * time.Second, yield: o.Yield, interlude: o.Interlude, noRetreat: f.nestedFight()}
	if spec.radius <= 0 {
		spec.radius = t.ClearRadius
	}
	spec.origin = input.Point{X: snap.Player.X, Y: snap.Player.Y}
	if o.Origin != nil {
		spec.origin = *o.Origin
	}
	to := o.Timeout
	if to <= 0 {
		to = time.Duration(t.ClearMaxSec) * time.Second
	}
	spec.deadline = f.now().Add(to)
	res, err := f.fight(ctx, spec, snap)
	if err == nil {
		f.classUpkeep(ctx) // raise, summon or re-cast what is missing; failures are not a Clear failure
		f.upkeepAfterFight(ctx)
	}
	return res, err
}

// syncMap refreshes the mover's map once per call (best effort: a loading screen or an error leaves the old state, the
// fight loop then behaves as before).
func (f *Fighter) syncMap() {
	if s, ok := f.mv.(Syncer); ok {
		_ = s.Sync()
	}
}

// Kill fights one unit (a boss or a named monster) until it dies. The unit must be on the map within a couple of
// seconds, else ErrTargetGone. The time limit is the Clear limit, not the per-target limit.
func (f *Fighter) Kill(ctx context.Context, unitID uint32) error {
	if err := f.refuseNoProfile(); err != nil {
		return err
	}
	if f.refuseNested("kill") {
		return ErrTargetGaveUp
	}
	t := f.tune()
	f.syncMap()
	snap, err := f.read(ctx)
	if err != nil {
		return err
	}
	spec := fightSpec{only: unitID, radius: 1 << 20, perUnit: time.Duration(t.ClearMaxSec) * time.Second, noRetreat: f.nestedFight()}
	spec.origin = input.Point{X: snap.Player.X, Y: snap.Player.Y}
	spec.deadline = f.now().Add(spec.perUnit)
	res, err := f.fight(ctx, spec, snap)
	if err != nil {
		return err
	}
	if res.Skipped > 0 {
		return ErrTargetGaveUp
	}
	if res.TimedOut {
		return ErrTargetGaveUp
	}
	if res.Kills == 0 {
		return ErrTargetGone
	}
	return nil
}

// Attacking is the unit id the fighter is engaging now, 0 outside a fight. Safe from other goroutines (the senses feed).
func (f *Fighter) Attacking() uint32 { return f.attacking.Load() }

// noProgressMax is how many fight-loop iterations may pass without the clock moving before the loop forces a sleep.
const noProgressMax = 40

func (f *Fighter) fight(ctx context.Context, sp fightSpec, snap *d2.Snapshot) (res ClearResult, err error) {
	start := f.now()
	defer f.attacking.Store(0)
	defer f.enterFight(sp)()
	f.upk.fightStart()
	defer f.upk.fightEnd()
	var ft FightTelemetry
	var st *fightState
	var endSnap *d2.Snapshot // the last look, for the end-of-fight telemetry
	defer func() {           // runs after the Elapsed defer below
		if ft.Area != 0 && st != nil {
			f.noteEnd(&ft, st, sp, endSnap, err)
			f.egEnd(st, res, ft.End)
			ft.Dodges = st.dodges + st.mdodges
			ft.Casts, ft.Kites, ft.Approaches = st.casts, st.kitesAll, st.approach
			ft.Novas, ft.Forced = st.novas, st.forced
			ft.Starved = st.starved
			f.fightTick(&ft, st, start, res)
			f.info(ft.Finish(res))
			f.telemSummaries(st, endSnap)
			f.addFight(&ft, st, res)
			f.noteFightEnd(&ft, res, err)
			f.noteSummary(&ft, res, err)
		}
	}()
	defer func() { res.Elapsed = f.now().Sub(start) }()
	st = newFightState()
	f.egStart(st, snap)
	st.tel.begin(f)
	st.t0, st.lastCastAt = start, start
	st.book.Model = f.manaBooking()
	t := f.tune()
	var lastTick time.Time
	still := 0
	for {
		if err = ctx.Err(); err != nil {
			return
		}
		// watchdog: under a lockstep clock time only moves on sleeps and steps, so an iteration chain that never
		// sleeps (failed walks, instant actions) would loop forever; force one poll sleep and say so once
		if n := f.now(); n.Equal(lastTick) {
			if still++; still >= noProgressMax {
				if !st.stalled {
					st.stalled = true
					f.info("no progress, holding", "iterations", still)
				}
				if err = f.sleep(ctx, ms(t.PollMs)); err != nil {
					return
				}
				still = 0
				snap = nil
			}
		} else {
			lastTick, still = n, 0
		}
		if f.now().After(sp.deadline) {
			res.TimedOut = true
			st.endWhy = "timeout"
			break
		}
		if snap == nil {
			if snap, err = f.read(ctx); err != nil {
				return
			}
		}
		endSnap = snap
		p := snap.Player
		if isDead(p) {
			f.buffAt = map[int]time.Time{}
			f.auraDirty = true
			return res, ErrDead
		}
		f.sampleLife(p)
		ft.Sample(p)
		hs := Hostiles(snap, f.hostileCtx(p))
		st.tel.sample(f, snap, hs)
		ft.Area, ft.Diff = p.Area, int(p.Difficulty)
		ft.Danger = max(ft.Danger, f.packDanger(p, hs))
		f.castLogTick(p)
		f.expectTick(p)
		f.noteKills(snap, hs, st, &res)
		f.egTick(st, snap, hs)

		// 1. survival
		if a := f.safetyFor(sp, snap); a != SafetyNone {
			f.eng(st, journal.CodePreemptedBy, safetyFamily(a), nil, "act", a.String())
			// Reaction time is a handicap for routine potions; a character about to die reacts at once.
			if a != Chicken && pct(p.Life, p.MaxLife) > t.ChickenPct+10 {
				if err = f.sleep(ctx, ms(t.ReactionMs)); err != nil {
					return
				}
			}
			aerr := f.Act(ctx, a)
			switch {
			case (a == TownPortal || a == CrowdAbandon) && aerr == nil:
				return res, ErrTownPortal
			case a == Chicken && aerr == nil:
				return res, ErrChicken
			case aerr == nil:
				res.Potions++
			case errors.Is(aerr, ErrNoPotion), errors.Is(aerr, ErrNoPortal):
				f.info("survival action unavailable", "action", a.String(), "err", aerr)
			case (a == TownPortal || a == CrowdAbandon) && ctx.Err() == nil:
				// the portal could not be opened (BOSSLIVE died at 85% boss after 5 failed casts): leave the game
				f.info("town portal failed, leaving the game", "err", aerr)
				if lerr := f.Act(ctx, Chicken); lerr != nil {
					return res, fmt.Errorf("%w (leave failed: %v)", aerr, lerr)
				}
				return res, ErrChicken
			default:
				return res, aerr
			}
			snap = nil
			continue
		}

		// 1.4 staged boss fight: the runner's retreat line is crossed, hand the decision back now, not at the end of the slice.
		// Only the runner's own Kill or Clear yields; a fight a walk yielded into (the retreat walk itself) fights on.
		if !sp.yield && !sp.noRetreat && f.stagedYieldNow(pct(p.Life, p.MaxLife), hs) {
			st.endWhy = "stagedYield"
			f.info("staged: retreat line crossed, back to the boss runner", "life", pct(p.Life, p.MaxLife), "hostiles", len(hs))
			return res, ErrStagedYield
		}

		// 1.5 a healing potion for a hurt merc (after survival: the player's own potions come first)
		if f.mercPotion(snap, hs) {
			f.eng(st, journal.CodePreemptedBy, journal.FamPotion, nil, "act", "merc_potion")
			snap = nil
			continue
		}

		// 1a. Nightmare/Hell rules (antidote, mana burn); after survival so a flee never skips a potion
		if herr := f.hardTick(ctx, snap, hs, st); herr != nil {
			if herr == errHardActed {
				f.eng(st, journal.CodePreemptedBy, journal.FamSurvive, nil, "act", "hard_rule")
				snap = nil
				continue
			}
			return res, herr
		}

		// 1b. a lost fight (no potion, no mana, no way to attack, dead merc): portal or leave
		if handled, aerr := f.abortFight(ctx, snap, hs, st); handled {
			f.eng(st, journal.CodePreemptedBy, journal.FamTown, nil, "act", "abort_fight")
			if aerr != nil {
				return res, aerr
			}
			snap = nil
			continue
		}

		// 1c. armor upkeep: a recast whose time came during a long fight (the need-buff edges never fire inside one)
		if cast, berr := f.fightBuff(ctx, snap, hs); berr != nil {
			f.info("fight buff failed", "err", berr)
		} else if cast {
			f.eng(st, journal.CodePreemptedBy, journal.FamUpkeep, nil, "act", "fight_buff")
			snap = nil
			continue
		}

		// 1d. an interlude of the caller (the gold grab): below survival, above the next target
		if sp.interlude != nil && sp.only == 0 {
			nearest := math.MaxFloat64
			for _, h := range hs {
				nearest = min(nearest, h.Dist)
			}
			if sp.interlude(ctx, snap, nearest, ft.Danger) {
				f.eng(st, journal.CodePreemptedBy, journal.FamLoot, nil, "act", "interlude")
				snap = nil
				continue
			}
		}

		// 2. the targets of this fight
		cand := f.inScope(hs, sp, p, st)
		if sp.only != 0 {
			for _, h := range hs {
				if h.Unit.ID == sp.only {
					st.everSeen = true
				}
			}
			if len(cand) == 0 {
				if st.blacklist[sp.only] || st.everSeen || f.now().Sub(start) > 2*time.Second {
					st.endWhy = "targetGone"
					break
				}
				if err = f.sleep(ctx, ms(t.PollMs)); err != nil {
					return
				}
				snap = nil
				continue
			}
		}
		for _, h := range hs {
			if h.Avoid && !st.avoided[h.Unit.ID] && f.inRange(h, sp, p) {
				st.avoided[h.Unit.ID] = true
				f.ignore(st, h, IgnoreAvoid, fmt.Sprintf("danger %.0f", h.Danger))
			}
		}
		if sp.only == 0 {
			for _, h := range f.packSkips(p, cand) {
				f.ignore(st, h, IgnoreImmune, immuneDetail(h))
			}
			cand = f.inScope(hs, sp, p, st)
		}
		if len(cand) == 0 {
			f.noTarget(hs, st, sp)
			st.endWhy = "noTargets"
			break
		}
		st.ticks++
		st.maxHostiles = max(st.maxHostiles, len(cand))
		if handled, cerr := f.castFirst(ctx, snap, cand, st); handled || cerr != nil {
			if cerr != nil {
				return res, cerr
			}
			if err = f.sleep(ctx, ms(t.PollMs)); err != nil {
				return
			}
			snap = nil
			continue
		}
		if handled, cerr := f.pinFight(snap, cand, st); handled || cerr != nil {
			if cerr != nil {
				return res, cerr
			}
			if err = f.sleep(ctx, ms(t.PollMs)); err != nil {
				return
			}
			snap = nil
			continue
		}
		if handled, perr := f.preEngage(ctx, snap, hs, cand, st, sp.only != 0); handled || perr != nil {
			f.eng(st, journal.CodePreemptedBy, journal.FamRest, nil, "act", "pre_engage")
			if perr != nil {
				return res, perr
			}
			snap = nil
			continue
		}
		prof := f.profileFor(p)
		melee := prof.MeleeClass()
		cm := f.commitFor(prof)
		ranked := RankWith(cand, t.TargetQuality, f.rng.Float64(), RankOpts{Melee: melee, Commit: cm, Current: f.commit.cur,
			Held: f.now().Sub(f.commit.curSince), Demoted: f.commit.demoted, Now: f.now()})
		if melee && !st.fallbackSaid && len(ranked) > 0 {
			for _, c := range cand {
				if c.KillFast && c.Dist > meleeKillFastReach && !ranked[0].KillFast {
					st.fallbackSaid = true
					f.note(Note{Kind: "fallback", Text: "Target fallback: " + c.Name + " out of reach, attacking " + ranked[0].Name, X: c.Unit.X, Y: c.Unit.Y, HasPos: true})
					f.info("target fallback: "+c.Name+" out of melee reach, attacking nearest "+ranked[0].Name, "dist", int(c.Dist))
					break
				}
			}
		}
		if len(ranked) == 0 {
			st.endWhy = "rankEmpty"
			break
		}
		// a careless fighter loses ticks
		if t.TargetQuality < 100 && f.rng.Float64()*200 < float64(100-t.TargetQuality) {
			if err = f.sleep(ctx, ms(t.CastGapMs)); err != nil { // hesitation costs about a cast
				return
			}
			snap = nil
			continue
		}
		tg := ranked[0]
		f.noteTarget(tg.Unit.ID)
		f.refineResists(&tg, p.Difficulty)
		st.aimPool = cand
		f.attacking.Store(tg.Unit.ID)
		f.egTarget(st, tg)
		if err = f.engage(ctx, snap, tg, sp, st); err != nil {
			return
		}
		if err = f.sleep(ctx, ms(t.PollMs)); err != nil {
			return
		}
		snap = nil
	}
	res.Skipped = len(st.blacklist)
	res.Avoided = len(st.avoided)
	res.Ignored = f.ignoredReport(snap, st, sp)
	// one last look so the final kill is counted
	if s, e := f.read(ctx); e == nil {
		f.noteKills(s, Hostiles(s, f.hostileCtx(s.Player)), st, &res)
		endSnap = s
	}
	return res, nil
}

func (f *Fighter) inRange(h Target, sp fightSpec, p *d2.Player) bool {
	return dist(h.Unit.X, h.Unit.Y, sp.origin.X, sp.origin.Y) <= float64(sp.radius) || h.Dist <= engageDist
}

func (f *Fighter) inScope(hs []Target, sp fightSpec, p *d2.Player, st *fightState) []Target {
	var out []Target
	for _, h := range hs {
		if st.blacklist[h.Unit.ID] || h.Avoid || sp.only == 0 && !sp.yield && f.ignoredNow(h.Unit.ID, h.Dist) {
			continue
		}
		if sp.only != 0 {
			if h.Unit.ID == sp.only {
				out = append(out, h)
			}
			continue
		}
		if f.inRange(h, sp, p) {
			out = append(out, h)
		}
	}
	return out
}

// ignoredReport is the Ignored list of a finished fight: this fight's entries plus remembered units still on the map in scope.
func (f *Fighter) ignoredReport(snap *d2.Snapshot, st *fightState, sp fightSpec) []Ignored {
	out := append([]Ignored(nil), st.ignored...)
	have := map[uint32]bool{}
	for _, i := range out {
		have[i.ID] = true
	}
	if snap == nil || snap.Player == nil {
		return out
	}
	for _, h := range Hostiles(snap, f.hostileCtx(snap.Player)) {
		f.imu.RLock()
		r, ok := f.ignores[h.Unit.ID]
		f.imu.RUnlock()
		if ok && !have[h.Unit.ID] && f.now().Before(r.until) && f.inRange(h, sp, snap.Player) {
			out = append(out, r.Ignored)
		}
	}
	return out
}

// noteKills counts monsters seen alive earlier that are now dying or dead, emits Kill events and attributes the
// experience gained since the last tick.
func (f *Fighter) noteKills(snap *d2.Snapshot, alive []Target, st *fightState, res *ClearResult) {
	p := snap.Player
	if st.haveExp && p.Exp > st.lastExp {
		st.pendingXP += int64(p.Exp - st.lastExp)
	}
	st.lastExp, st.haveExp = p.Exp, true
	byID := map[uint32]*d2.Unit{}
	for i := range snap.Monsters {
		byID[snap.Monsters[i].ID] = &snap.Monsters[i]
	}
	var died []seenUnit
	for id, su := range st.seen {
		if u, ok := byID[id]; ok && !u.Alive() {
			died = append(died, su)
			delete(st.seen, id)
		} else if !ok {
			delete(st.seen, id) // out of the table: not counted as a kill (UNVERIFIED how long corpses stay)
		}
	}
	for _, a := range alive {
		if _, ok := st.seen[a.Unit.ID]; !ok {
			st.seen[a.Unit.ID] = seenUnit{class: a.Unit.Class, name: a.Name, boss: a.Boss}
		}
	}
	if len(died) == 0 {
		return
	}
	share := st.pendingXP / int64(len(died))
	st.pendingXP -= share * int64(len(died)) // the remainder (tiny kills give 1-2 xp) goes to the next kill, not the floor
	for _, d := range died {
		res.Kills++
		if d.boss {
			res.Bosses++
		}
		res.XP += share
		f.emit(goals.Event{Type: goals.EvKill, Monster: d.name, Boss: d.boss, XP: share})
		f.castLogKill()
		kv := []any{"monster", d.name, "class", d.class, "boss", d.boss, "xp", share}
		if d.boss {
			kv = append(kv, "path", f.killPath())
		}
		f.info("kill", append(kv, f.lastSkillKV()...)...)
	}
}

// engage takes one step against the chosen target: dodge, kite, approach, or cast.
func (f *Fighter) engage(ctx context.Context, snap *d2.Snapshot, tg Target, sp fightSpec, st *fightState) error {
	t := f.tune()
	p := snap.Player
	now := f.now()
	me := input.Point{X: p.X, Y: p.Y}
	tr := st.tracks[tg.Unit.ID]
	if tr == nil {
		tr = &track{last: now, bestLife: tg.LifePct, swings: f.commit.swingsAt(tg.Unit.ID, tg.LifePct)}
		st.tracks[tg.Unit.ID] = tr
	}
	if dt := now.Sub(tr.last); dt > 0 {
		dt = min(dt, 2*time.Second)
		tr.engaged += dt
		tr.dt = dt
	} else {
		tr.dt = 0
	}
	tr.last = now
	if tg.LifePct < tr.bestLife {
		tr.bestLife, tr.noDrop, tr.swings = tg.LifePct, 0, 0
	}
	// blocked swings: attacks that did not move its life are a blocked or missed target; requeue it for a few seconds
	// instead of clicking it for 45 s and ignoring it for 90 (docs/research/combat-flow-review-2026-12-04.md E3)
	if cm := f.commitFor(f.profileFor(p)); cm != nil && cm.BlockedSwings > 0 && tr.swings >= cm.BlockedSwings && sp.only == 0 {
		tr.swings = 0
		delete(f.commit.swings, tg.Unit.ID)
		if f.demote(cm, tg, fmt.Sprintf("%d swings, life %d%% unchanged", cm.BlockedSwings, tg.LifePct)) {
			return nil
		}
		// the requeues are used up: a normal monster that ten swings per round never scratched is behind something
		if !tg.Boss {
			f.ignore(st, tg, IgnoreNoProgress, fmt.Sprintf("%d swings, life %d%% unchanged, requeues used up", cm.BlockedSwings, tg.LifePct))
			return nil
		}
	}
	if tr.engaged > sp.perUnit || (tr.casts > 0 && tr.noDrop+tr.dt > time.Duration(t.NoProgressSec)*time.Second && sp.only == 0) {
		why := IgnoreNoProgress
		if tr.engaged > sp.perUnit {
			why = IgnoreTime
		}
		f.ignore(st, tg, why, fmt.Sprintf("casts %d life %d%% engaged %v", tr.casts, tg.LifePct, tr.engaged.Round(time.Second)))
		return nil
	}
	if !tr.inShot && sp.only == 0 && tr.engaged > time.Duration(t.ReachSec)*time.Second {
		if !standKept(t.StandOK, tg.Mon) {
			if f.demote(f.commitFor(f.profileFor(p)), tg, "no shot") {
				tr.engaged = 0
				return nil
			}
			f.ignore(st, tg, IgnoreNoShot, fmt.Sprintf("never in range with a clear line in %v, %d approaches", tr.engaged.Round(time.Second), tr.approaches))
			return nil
		}
		f.evidence("standOK", "kept", "unit", tg.Unit.ID, "engaged", tr.engaged.Round(time.Second), "approaches", tr.approaches)
	}

	// missiles on top of us
	if t.DodgeRadius > 0 && f.mv != nil && f.mayEvade() && f.evadeOK(st) && now.Sub(f.lastDodge) > 1200*time.Millisecond && st.dodges < 40 {
		// threat model (combat.threatDodge graduated 2026-11-29): only missiles that can be dodged in DodgeReactMs; a class
		// missing from the table is dodged as before
		inc := RankIncoming(snap, threatTable, float64(t.DodgeRadius), float64(t.DodgeReactMs)/1000)
		if pt, ok := awayPoint(me, inc.Dodge, nil, t.DodgeRadius+4, f.valid); ok {
			f.lastDodge = now
			st.dodges++
			f.decision(st, "dodge", "missile on top of us")
			f.info("dodging", "to", pt)
			f.noteThreat(inc, true)
			return f.evade(ctx, me, pt)
		}
		f.noteThreat(inc, false)
	}

	if f.evadeOK(st) {
		if moved, err := f.sidestepMissiles(ctx, snap, &st.mdodges); moved || err != nil {
			f.decision(st, "sidestep", "dangerous missile")
			return err
		}
	} else {
		f.noteMissilesUnmet(snap, me, "seen-no-cast")
	}

	hard := p.Difficulty != d2.Normal
	var plan Plan
	if hard {
		if plan = PlanForBuildTarget(tg, p.Class, f.GearBuild, p.Difficulty, p.Level); plan.Skip {
			f.ignore(st, tg, IgnoreAvoid, "plan: "+plan.Notes)
			return nil
		}
	}
	pr := f.profileFor(p)
	hs := Hostiles(snap, f.hostileCtx(p))
	f.auraCrowd, _ = Crowd(p, hs, 0)
	f.seeWords(&tg, tr.casts, hs)
	if _, err := f.KeepAura(ctx, snap, &tg, false); err != nil {
		return err
	}
	if acted, err := f.markTick(ctx, snap); acted || err != nil {
		f.decision(st, "mark", "mark (curse, cry)")
		return err
	}
	if acted, err := f.classTick(ctx, snap); acted || err != nil {
		f.decision(st, "class", "upkeep (summon, raise, trap)")
		return err
	}
	if acted, err := f.stanceTick(ctx, snap, st); acted || err != nil {
		f.eng(st, journal.CodePreemptedBy, journal.FamReposition, &tg, "act", "stance")
		return err
	}
	if acted, err := f.moveTick(snap, st); acted || err != nil {
		f.eng(st, journal.CodePreemptedBy, journal.FamReposition, &tg, "act", "move_driver")
		return err
	}
	if acted, err := f.whirlTick(snap, st); acted || err != nil {
		return err
	}
	f.noteGear(snap)
	f.noteLifePrice(snap)
	order := filterRows(pr, &tg, f.attackSkills(p))
	pick := PickAttack
	if hard {
		pick = PickByResist
	}
	spec, why := pick(order, &tg, p.Mana, func(sp SkillSpec) bool { return f.skillReady(sp) && f.pressMayStart(p, sp) })
	if why != PickOK {
		if fb, ok := f.fallbackSkill(p, &tg); ok && (why == PickImmune || why == PickNoSkill) {
			spec, why = fb, PickOK
		}
	}
	switch why {
	case PickImmune:
		if hard {
			w := ImmuneWorkaround(p.Class, &tg)
			f.info("immune target", "name", tg.Name, "workaround", w.Skills, "merc", w.Merc, "skip", w.Skip)
		}
		f.ignore(st, tg, IgnoreImmune, fmt.Sprintf("%v res %v", why, tg.Res))
		return nil
	case PickNoSkill:
		// Never idle: with the basic attack on the left button a click on the target is still an attack.
		if p.LeftSkill == 0 {
			spec, why = meleeSpec(), PickOK
			f.info("no bound attack skill, swinging the basic attack", "known", len(KnownSkills(p, f.cat, f.keys)), "keys", len(f.keys))
			break
		}
		f.info("no attack skill bound", "known", skillNames(KnownSkills(p, f.cat, f.keys)), "keys", f.keys, "left", p.LeftSkill, "right", p.RightSkill)
		f.ignore(st, tg, IgnoreNoSkill, "no attack skill known and usable for this class")
		return nil
	case PickCooling:
		f.decision(st, "wait", "attack skills cooling down")
		return nil
	}
	// Low mana (nothing affordable, or under the economy line): the policy's ladder picks a cheaper spell, melee,
	// a wait or a retreat (docs/resource.md, AttackChoice).
	// A melee profile ends its ladder in the free basic attack, so it never waits for mana.
	if why == PickNeedMana || (!pr.MeleeClass() && pct(p.Mana, p.MaxMana) < f.rtune().EconomyManaPct) {
		use, ok, lerr := f.lowMana(ctx, snap, tg, order, Hostiles(snap, f.hostileCtx(p)), tr, st)
		if !ok {
			f.eng(st, journal.CodeCastFailed, "no_mana", &tg, "reason", "no_mana", "mana", pct(p.Mana, p.MaxMana))
			return lerr
		}
		spec = use
	} else {
		st.waitFrom = time.Time{}
	}

	target := input.Point{X: tg.Unit.X, Y: tg.Unit.Y}

	if hard && plan.NoMelee && spec.Kind == KindMelee {
		f.ignore(st, tg, IgnoreAvoid, "plan: no melee ("+plan.Notes+")")
		return nil
	}
	keepRange, rowKeep := plan.KeepRange, rowKeepRange(pr, spec.Name, &tg)
	keepRange = max(keepRange, rowKeep)
	if (hard || rowKeep > 0) && f.mv != nil && f.mayEvade() && f.evadeOK(st) && keepRange > 0 && tg.Dist < float64(keepRange) && spec.Kind != KindMelee && spec.Kind != KindSelf && st.kites < 2*t.KiteMaxSteps {
		if pt, ok := awayPoint(me, []input.Point{target}, hostileMissiles(snap), t.KiteRetreat, f.valid); ok {
			st.kites++
			st.lastKite = now
			f.decision(st, "keep-range", "plan keep range", "from", tg.Name)
			f.info("keeping range", "from", tg.Name, "range", keepRange, "to", pt)
			return f.evade(ctx, me, pt)
		}
	}

	if pr.MeleeClass() && spec.Kind == KindMelee && f.mv != nil {
		if handled, err := f.meleeGuard(ctx, snap, pr.Melee, st); handled || err != nil {
			f.eng(st, journal.CodePreemptedBy, journal.FamReposition, &tg, "act", "melee_guard")
			return err
		}
	}

	// Cursed (Amplify Damage / Iron Maiden) and below the retreat line: break contact instead of trading blows; Safety
	// drinks meanwhile. Bounded like a kite burst, and skipped when pinned (evade).
	if f.mv != nil && f.mayEvade() && f.evadeOK(st) && CurseRetreat(p, t.CurseRetreatPct) && st.kites < 2*t.KiteMaxSteps && !f.runnerClose(snap, p, float64(t.KiteDistance)) {
		var pts []input.Point
		for _, h := range Hostiles(snap, f.hostileCtx(p)) {
			if h.Dist <= float64(t.KiteDistance) {
				pts = append(pts, input.Point{X: h.Unit.X, Y: h.Unit.Y})
			}
		}
		if len(pts) > 0 {
			if pt, ok := awayPoint(me, pts, hostileMissiles(snap), t.KiteRetreat, f.valid); ok {
				st.kites++
				st.lastKite = now
				f.decision(st, "curse-retreat", "amplify/iron maiden and low life")
				f.info("cursed: backing off", "life", pct(p.Life, p.MaxLife), "to", pt)
				return f.evade(ctx, me, pt)
			}
		}
	}

	// Step back from ONE melee monster that is hurting us, never from a pack (G1 attempt 13, V: at 52-67% life with 15
	// Fallen around, every tick below the kite line was a retreat step: 55 s and no kill; at 85% life it killed 11 in 2 s).
	// SME rule: single melee within stepBackDist, life below Tune.KiteLifePct (stance and aggression move it) and falling, at most stepBackSteps in a burst,
	// then a cast or a drink. Anything else is a cast.
	if now.Sub(st.lastKite) > 10*time.Second {
		st.kites = 0
	}
	if t.KiteEnabled != 0 && f.mv != nil && f.mayEvade() && st.kites < stepBackSteps && !f.runnerClose(snap, p, stepBackDist+1) && (!hard || plan.Kite) && spec.Kind != KindSelf && spec.Kind != KindMelee {
		if th := f.kiteThreats(snap, p, stepBackDist+1); len(th) == 1 && th[0].Dist <= stepBackDist &&
			pct(p.Life, p.MaxLife) < t.KiteLifePct && st.lifeDropping(now, p.Life) {
			pts := []input.Point{{X: th[0].Unit.X, Y: th[0].Unit.Y}}
			if pt, ok := awayPoint(me, pts, hostileMissiles(snap), t.KiteRetreat, f.valid); ok {
				st.kites++
				st.kitesAll++
				st.lastKite = now
				f.decision(st, "kite", "single melee within 3, life under the kite line and falling", "life", pct(p.Life, p.MaxLife))
				f.info("kiting", "from", pts[0], "to", pt)
				return f.evade(ctx, me, pt)
			}
		}
	}

	// get into range, view and line of sight; decide per target whether it can be reached at all
	reach := spec.Range - t.RangeMargin
	if pr.MeleeClass() && spec.Kind == KindMelee && pr.Melee.Reach > 0 {
		reach = pr.Melee.Reach
	}
	if reach < 2 {
		reach = 2
	}
	// A melee click on a monster in sight walks the character to it by itself (the game paths around obstacles), so a
	// melee profile only walks when the target is beyond its sight range or off screen (live: zombies 4 subtiles away
	// behind a failing line-of-sight test were dropped after 12 approach steps).
	meleeGo := pr.MeleeClass() && spec.Kind == KindMelee && tg.Dist <= float64(spec.Range) && onScreen(snap, target)
	if !meleeGo && rowNoWalk(pr, spec.Name) && tg.Dist <= float64(spec.Range) && onScreen(snap, target) {
		meleeGo = true // a no-walk row (Smite): the click walks the hero by itself, the fight does not
	}
	inReach := tg.Dist <= float64(reach)
	if spec.Kind != KindMelee && spec.Kind != KindSelf {
		inReach = tg.Dist <= float64(spec.Range) // the margin is for walking, a target inside the range is shot at
	}
	if !meleeGo && !inReach {
		if aimed, err := f.gapClose(snap, tg, st); aimed || err != nil {
			return err
		}
	}
	if !meleeGo && (!inReach || !onScreen(snap, target) || !f.los(me, target)) {
		if f.mv == nil {
			return nil
		}
		plan, fp := f.assess(tr, me, tg, reach)
		if plan == planNone && tr.doorGoTos < doorGoToMax {
			// The target stands behind closed or unbuilt doors (V lab, the Smith's room in the Barracks: "unreachable, no path
			// and no firing position (dist 32)" with the doors still shut): the navigator's walk plans through doors and opens
			// them, the fight's own assessment does not. Walk toward the target once or twice before writing it off.
			tr.doorGoTos++
			f.info("door-augmented approach", "to", input.Point{X: target.X, Y: target.Y}, "dist", int(tg.Dist), "try", tr.doorGoTos, "geom", f.targetGeom(target))
			if err := f.mv.GoTo(ctx, input.Point{X: target.X, Y: target.Y}); err == nil || ctx.Err() != nil {
				return err
			}
			plan, fp = f.assess(tr, me, tg, reach)
		}
		if plan == planNone {
			if f.demote(f.commitFor(pr), tg, "unreachable: no path and no firing position") {
				return nil
			}
			f.ignore(st, tg, IgnoreUnreachable, "no path and no firing position with a clear line of sight")
			return nil
		}
		if tr.approaches >= t.MaxApproaches {
			if f.demote(f.commitFor(pr), tg, "approaches") {
				tr.approaches = 0
				return nil
			}
			f.ignore(st, tg, IgnoreApproaches, fmt.Sprintf("%d approaches, %.0f subtiles away, player (%d,%d) target (%d,%d) inReach=%t onScreen=%t los=%t", // geometry for the next probe (fixstall3 F12)
				tr.approaches, tg.Dist, me.X, me.Y, target.X, target.Y, inReach, onScreen(snap, target), f.los(me, target)))
			return nil
		}
		tr.approaches++
		st.approach++
		f.decision(st, "approach", "no shot", "dist", int(tg.Dist), "plan", int(plan))
		if plan == planFire {
			return f.move(ctx, fp)
		}
		want := float64(reach - 1)
		if want > tg.Dist*0.75 {
			want = tg.Dist * 0.75
		}
		pt, _ := approachPointClear(me, target, want, f.nearMouth)
		return f.move(ctx, pt)
	}

	tr.inShot = true

	// A swinger backend (d2d) attacks by skill id, so the left hand need not hold the skill. Selecting it through the popup
	// failed for the basic attack (id 0 has no popup cell), the fighter returned without acting and re-read every tick:
	// 100 lost ticks in 4 minutes of a Paladin out of mana (V live, WALKSMOOTH3).
	if _, swings := f.e.In.(swinger); !swings && spec.Hand == HandLeft && p.LeftSkill != spec.ID {
		if err := f.SetLeft(ctx, spec.ID); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			f.leftFail[spec.ID] = f.now().Add(time.Duration(t.LeftFailSec) * time.Second)
			f.info("left skill not selectable", "skill", spec.Name, "err", err)
			return nil
		}
	}

	// static field opener on elites and bosses
	if sf, ok := f.staticOpener(p, &tg, tr); ok {
		if f.swingIntoMouth(sf, me, target) {
			f.info("swing held: the click would walk into a cave mouth", "from", me, "to", target)
			return f.sleep(ctx, ms(t.PollMs))
		}
		if !f.castReady() {
			f.decision(st, "wait", "cast gap")
			return nil
		}
		tr.statics++
		tr.casts++
		st.noteCast(now)
		f.egAttack(st, sf.Name)
		tr.noDrop += tr.dt
		return f.cast(snap, sf, target)
	}

	if tr.spotMoves < spotMovesMax && f.mv != nil && f.mayEvade() {
		if pt, ok := f.standSpot(pr, spec.Name, me, tg); ok {
			tr.spotMoves++
			f.decision(st, "stand-spot", "hammer spot", "to", pt)
			return f.move(ctx, pt)
		}
	}

	if f.swingIntoMouth(spec, me, target) {
		f.info("swing held: the click would walk into a cave mouth", "from", me, "to", target)
		return f.sleep(ctx, ms(t.PollMs))
	}
	if !f.castReady() {
		f.decision(st, "wait", "cast gap")
		return nil
	}
	at, ok := f.aimFor(snap, spec, tg, st.aimPool, true)
	if !ok {
		f.decision(st, "wait", "aim refused")
		return f.sleep(ctx, ms(t.PollMs))
	}
	tr.casts++
	tr.swings = f.commit.noteSwing(tg.Unit.ID, tg.LifePct)
	st.noteCast(now)
	f.egAttack(st, spec.Name)
	tr.noDrop += tr.dt
	st.book.Add(f.now().Sub(st.t0).Seconds(), spec.Cost)
	f.log().Debug("combat decision", "act", "cast", "skill", spec.Name, "target", tg.Name, "dist", int(tg.Dist), "hostiles", len(snap.Monsters))
	cerr := f.cast(snap, spec, at)
	if cerr != nil {
		f.eng(st, journal.CodeCastFailed, "error", &tg, "reason", "error", "err", shortDetail(cerr.Error()))
	}
	return cerr
}

// castReady keeps the minimum gap between two casts without blocking: the fight loop ticks in between, so
// survival checks never wait for a cast gap.
func (f *Fighter) castReady() bool {
	return f.now().Sub(f.lastCast) >= f.castGap()
}

func (f *Fighter) staticOpener(p *d2.Player, tg *Target, tr *track) (SkillSpec, bool) {
	t := f.tune()
	if !(tg.Elite || tg.Boss) {
		return SkillSpec{}, false
	}
	casts, floor, reach := t.StaticCasts, staticFloor(t, p.Difficulty), -1
	if r := f.openerRowFor(p, tg); r != nil { // card staticboss: the data row replaces the knob and the skill range
		if r.Casts != nil {
			casts = *r.Casts
		}
		for name, d := range openerDifficulty {
			if v, ok := r.StopLifePct[name]; ok && d == p.Difficulty {
				floor = v
			}
		}
		if r.Range != nil {
			reach = *r.Range
		}
	}
	if tr.statics >= casts {
		return SkillSpec{}, false
	}
	if tg.Mon != nil && strings.Contains(strings.ToLower(tg.Mon.Key), "bloodraven") && tr.statics >= t.StaticCastsBR {
		return SkillSpec{}, false
	}
	sf, ok := KnownSkills(p, f.cat, f.keys)["Static Field"]
	if !ok || (sf.Key == "" && p.RightSkill != sf.ID) || sf.Cost > p.Mana || tg.Immune(sf.Elem) {
		return SkillSpec{}, false
	}
	if reach < 0 {
		reach = sf.Range
	}
	if tg.LifePct <= floor || tg.Dist > float64(reach) {
		return SkillSpec{}, false
	}
	return sf, true
}

// openerRowFor is the staticboss row of the hero's profile and this target (nil: today's knobs).
func (f *Fighter) openerRowFor(p *d2.Player, tg *Target) *OpenerRow {
	boss := ""
	if tg.Mon != nil {
		boss = strings.ToLower(tg.Mon.Key)
	}
	return openerRow(f.profileFor(p), boss)
}

// fallbackSkill: when every attack is blocked, Static Field still works on cold immunes (plan section 2).
func (f *Fighter) fallbackSkill(p *d2.Player, tg *Target) (SkillSpec, bool) {
	sf, ok := KnownSkills(p, f.cat, f.keys)["Static Field"]
	if !ok || (sf.Key == "" && p.RightSkill != sf.ID) || sf.Cost > p.Mana || tg.Immune(sf.Elem) {
		return SkillSpec{}, false
	}
	return sf, true
}

// runnerClose reports whether a monster that runs after the player is within d (RunnerGuard knob): walking away
// from it only costs hits.
func (f *Fighter) runnerClose(snap *d2.Snapshot, p *d2.Player, d float64) bool {
	return f.tune().RunnerGuard != 0 && anyRunner(Hostiles(snap, f.hostileCtx(p)), d)
}

// kiteThreats are living melee monsters closer than dist.
func (f *Fighter) kiteThreats(snap *d2.Snapshot, p *d2.Player, d int) []Target {
	var out []Target
	for _, h := range Hostiles(snap, f.hostileCtx(p)) {
		if h.Dist >= float64(d) {
			break
		}
		if h.Mon != nil && h.Mon.Shooter() {
			continue
		}
		out = append(out, h)
	}
	return out
}

func anyElite(ts []Target) bool {
	for _, t := range ts {
		if t.Elite || t.Boss {
			return true
		}
	}
	return false
}

// valid asks the mover whether a point is a usable walk target for a BACK-OFF (kite, flee, dodge, retreat): reachable
// and somewhere else. A blocked point that snaps onto the player's own cell is "already there": the character cannot
// retreat to it, so it is not valid and awayPoint tries its next candidate (docs/fixemptyplan.md).
func (f *Fighter) valid(p input.Point) bool {
	return f.reachable(p, false)
}

// validApproach is valid for an approach goal (a firing position): snapping onto the player's own cell is an arrival.
func (f *Fighter) validApproach(p input.Point) bool {
	return f.reachable(p, true)
}

func (f *Fighter) reachable(p input.Point, arrivalOK bool) bool {
	if f.mv == nil {
		return true
	}
	if f.nearMouth(p) {
		return false // a step-away/flee point there would be skipped by move; pick another
	}
	_, err := f.mv.PathTo(p)
	if errors.Is(err, input.ErrAlreadyThere) {
		return arrivalOK
	}
	return err == nil
}

// nearMouth: the mover guards cave-mouth trigger areas (d2d only) and p lies in one.
func (f *Fighter) nearMouth(p input.Point) bool {
	g, ok := f.mv.(interface{ NearMouth(input.Point) bool })
	return ok && g.NearMouth(p)
}

// swingNoWalk: a left click on a target this close does not walk the character (it is already in melee range). U: the
// melee reach of the basic attack in subtiles.
const swingNoWalk = 2.5

// swingIntoMouth: a left-hand click (basic attack, melee profile, left skill) is a movement order, the game walks the
// character to the monster or to the ground point when it moved (V DRILLS18: swings took the character from 13 to 3.2
// subtiles from the Den exit; the step-away replanned from there and bounced). The mover's cave-mouth gate decides
// (FIXMOUTH4, nav.MouthClickOK); right-hand casts at a point do not move the character and are not asked.
func (f *Fighter) swingIntoMouth(sp SkillSpec, from, to input.Point) bool {
	if !(sp.Hand == HandLeft || sp.ID == meleeSpec().ID) || pdist(from, to) <= swingNoWalk {
		return false
	}
	g, ok := f.mv.(interface {
		MouthClickOK(from, to input.Point) bool
	})
	return ok && !g.MouthClickOK(from, to)
}

func anyDanger(ts []Target) bool {
	for _, t := range ts {
		if t.Danger >= 1 {
			return true
		}
	}
	return false
}

// move walks through the Mover. A failed walk (no path, stuck) is not fatal to the fight: the approach counter
// gives up on the target after a few of them.
func (f *Fighter) move(ctx context.Context, p input.Point) error {
	if f.nearMouth(p) {
		f.info("move skipped: the point is in a cave mouth", "to", p) // the fight goes on from here; the monsters come
		// a skipped move must still cost a tick: abortFight returns handled after it, so without time passing the
		// loop re-picked the same flee point (live: m2early seed 2, 40 iterations on one point, watchdog fired)
		return f.sleep(ctx, ms(f.tune().PollMs))
	}
	if f.mouthHoldActive() {
		f.mouthHold.skips++ // FIXMOUTHLOOP: the same walk from here was just held by the mouth gate
		return f.sleep(ctx, ms(f.tune().PollMs))
	}
	err := f.mv.GoTo(ctx, p)
	if isMouthHold(err) && ctx.Err() == nil {
		f.noteMouthHold(p, err)
	} else if err == nil {
		f.mouthHold = mouthHoldState{}
	}
	if errors.Is(err, input.ErrAlreadyThere) && ctx.Err() == nil {
		// arrived (the goal snapped onto our own cell): not a failed walk. It still costs a tick, see below.
		f.log().Debug("combat move: already there", "to", p)
		return f.sleep(ctx, ms(f.tune().PollMs))
	}
	if err != nil && ctx.Err() == nil {
		f.info("move failed", "to", p, "err", err)
		// a failed walk must still cost a tick: under a lockstep clock time only moves on sleeps and steps, and
		// "no path: empty path" returns at once (live: soakfull seed 11 and runab seed 42 spun here with time frozen)
		return f.sleep(ctx, ms(f.tune().PollMs))
	}
	return err
}

// pinRadius: an evasive move that ends within this many subtiles of where it started went nowhere.
const (
	pinRadius = 2
	pinMoves  = 2               // consecutive no-op evasive moves before giving up on evading
	pinHold   = 8 * time.Second // how long the fighter then stands and fights before trying to evade again
)

// mouthEvadeCap evasive moves started inside a cave mouth within mouthEvadeWindow, then evading is off like a pin.
const (
	mouthEvadeCap    = 3
	mouthEvadeWindow = 10 * time.Second
)

// mayEvade is false while the fighter is pinned (see evade): kite and dodge are suppressed so it casts instead.
func (f *Fighter) mayEvade() bool { return !f.now().Before(f.noEvadeUntil) }

// evade is move for kite and dodge steps. When two in a row leave the position unchanged the character is pinned in a
// crowd; moving again only stalls the fight (live: Countess, 10 min without a cast), so evading is off for pinHold and
// the fighter fights in place. The state lives on the Fighter because Kill and Clear are called in short slices.
func (f *Fighter) evade(ctx context.Context, from input.Point, to input.Point) error {
	return f.evadeN(ctx, from, to, false)
}

// evadeN is evade; bounded (the crowd retreat step, nest.go) walks under a deadline without yielding and pins at the first
// no-op move.
func (f *Fighter) evadeN(ctx context.Context, from input.Point, to input.Point, bounded bool) error {
	if f.nearMouth(from) {
		// FIXMOUTH2: every walk that starts inside a mouth first steps away from it, so evading from there ping-pongs
		// between the step-away and the evade target (V DRILLS16: 25,565 step-aways in 200 s at 3.2 from the exit).
		now := f.now()
		if now.Sub(f.mouthEvadeAt) > mouthEvadeWindow {
			f.mouthEvades = 0
		}
		f.mouthEvadeAt = now
		if f.mouthEvades++; f.mouthEvades > mouthEvadeCap {
			f.mouthEvades = 0
			f.noEvadeUntil = now.Add(pinHold)
			f.info("evade: capped inside a cave mouth, fighting in place", "at", from, "cap", mouthEvadeCap, "for", pinHold)
			return f.sleep(ctx, ms(f.tune().PollMs))
		}
	} else {
		f.mouthEvades = 0
	}
	var err error
	ctx = evasiveCtx(ctx) // card evademask: no town trip or refill inside the step
	if bounded {
		err = f.boundedMove(ctx, to)
	} else {
		err = f.move(ctx, to)
	}
	if f.snapFn == nil {
		return err
	}
	s, e := f.snapFn()
	if e != nil || s == nil || s.Player == nil {
		return err
	}
	if pdist(from, input.Point{X: s.Player.X, Y: s.Player.Y}) > pinRadius {
		f.pinned = 0
		return err
	}
	moves := pinMoves
	if bounded {
		moves = 1
		f.retreatFailAt.Store(f.now().UnixNano())
	}
	if f.pinned++; f.pinned >= moves {
		f.pinned = 0
		f.noEvadeUntil = f.now().Add(pinHold)
		f.info("pinned: evasive moves go nowhere, fighting in place", "at", from, "for", pinHold)
	}
	return err
}

// meleeGuard is the positioning of a melee profile: back out when surrounded and hurt, or when life is low (potions
// come first in the survival step). handled is true when the tick was spent walking away.
func (f *Fighter) meleeGuard(ctx context.Context, snap *d2.Snapshot, m *MeleeParams, st *fightState) (handled bool, err error) {
	t := f.tune()
	p := snap.Player
	now := f.now()
	if now.Sub(st.lastKite) > 10*time.Second {
		st.kites = 0
	}
	if st.kites >= t.KiteMaxSteps || !f.mayEvade() {
		return false, nil
	}
	life := pct(p.Life, p.MaxLife)
	var near, pts []input.Point
	contactDist, contact := 3.5, 0
	if m.ContactDist > 0 {
		contactDist = m.ContactDist
	}
	for _, h := range Hostiles(snap, f.hostileCtx(p)) {
		hp := input.Point{X: h.Unit.X, Y: h.Unit.Y}
		if h.Dist <= contactDist {
			contact++
		}
		if h.Dist <= 3.5 {
			near = append(near, hp)
		}
		if h.Dist <= 8 {
			pts = append(pts, hp)
		}
	}
	surrounded := m.Surround > 0 && len(near) >= m.Surround && life < m.SurroundLifePct
	low := m.RetreatLifePct > 0 && life <= m.RetreatLifePct && len(pts) > 0
	if low && m.BackOff == "contact" && contact > 0 {
		// followers are already on us: a step away only gives them free hits (96 back-offs in the lab chains, one clvl 20
		// Andariel kill 12, the walk click did not move the hero); potions and swings come first
		f.decision(st, "backoff", "held: in contact", "near", contact)
		low = false
	}
	if !surrounded && !low {
		return false, nil
	}
	// a runner (monstats Run column, data) closes on a walking hero: the back-off only gives free hits, like the kite and step back
	if f.runnerClose(snap, p, 8) {
		f.decision(st, "backoff", "held: a runner is close", "near", len(pts))
		return false, nil
	}
	me := input.Point{X: p.X, Y: p.Y}
	pt, ok := awayPoint(me, pts, hostileMissiles(snap), t.KiteRetreat, f.valid)
	if !ok {
		return false, nil
	}
	st.kites++
	st.lastKite = now
	f.info("melee: backing off", "surrounded", surrounded, "life", life, "near", len(near), "to", pt)
	return true, f.evade(ctx, me, pt)
}

// lifeDropping reports whether life fell over the last couple of seconds (it also refreshes the reference).
func (st *fightState) lifeDropping(now time.Time, life int) bool {
	if st.lifeRefAt.IsZero() {
		st.lifeRef, st.lifeRefAt = life, now
		return false
	}
	dropping := life < st.lifeRef
	if now.Sub(st.lifeRefAt) >= 2*time.Second {
		st.lifeRef, st.lifeRefAt = life, now
	}
	return dropping
}

// doorGoToMax bounds the door-augmented walks the fight makes toward one unreachable target.
const doorGoToMax = 3
