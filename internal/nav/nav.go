// Package nav walks the character: grid A* over the d2map collision grid, a click-to-move executor with stuck
// recovery, level exits, waypoints and frontier exploration. See docs/nav.md.
package nav

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/input"
)

var (
	ErrStuck        = errors.New("nav: stuck")
	ErrNoPath       = errors.New("nav: no path")
	ErrAlreadyThere = input.ErrAlreadyThere // the goal snapped onto the start cell; also matches ErrNoPath (older callers)
	ErrUnitGone     = errors.New("nav: unit not found")
	ErrTimeout      = errors.New("nav: timeout")
	ErrNoExit       = errors.New("nav: no exit to that level")
	ErrExplored     = errors.New("nav: nothing left to explore")
	ErrNoWaypoint   = errors.New("nav: waypoint unavailable")
	ErrNotInGame    = errors.New("nav: not in game")
	ErrAborted      = errors.New("nav: aborted")
	ErrDead         = errors.New("nav: character is dead")
	ErrDanger       = errors.New("nav: monsters near")
	ErrLevelChanged = errors.New("nav: the level changed during the walk")
	errLoading      = errors.New("nav: loading")
	errNothingAhead = errors.New("nav: no target")
)

// worldSource is what nav needs from d2map.Tracker.
type worldSource interface {
	Update() (d2map.State, error)
	Current() *d2map.LevelMap
	Level(no int) *d2map.LevelMap
}

// stateSource is what nav needs from d2.Reader.
type stateSource interface {
	Snapshot() (*d2.Snapshot, error)
}

// Navigator implements the Mover contract of docs/archive/wave2.md. It is not safe for concurrent use: one goroutine
// drives the character, and nav is the one calling Tracker.Update.
type Navigator struct {
	// OnFailure is the passive failure observer of roam.go (kind roamfail or gatehold, text, target position).
	OnFailure func(kind, text string, x, y int)

	// Trace turns on the "nav.trace" click-timing lines (trace.go): off in production, on in the dev image.
	Trace bool
	// NoFastPoll turns off the position-only polls of GoTo walks (APPROACHFAST); a rollback knob and the test baseline.
	NoFastPoll          bool
	obsSnapMs, obsUpdMs int64        // cost of the last observe(), for the trace
	gateRefused         atomic.Int32 // clicks the mouth gate refused since the last TakeGateRefusals (observability only)
	peakRung            atomic.Int32 // highest stuck-ladder rung since the last TakePeakRung (observability only)
	cov                 *coverage    // roam state (roam.go); nil on backends that reveal unknown cells. covMu guards cov and its seen/failed/legs/held: NotePosition runs on the bot observer goroutine
	covMu               sync.Mutex
	onNewGame           func()            // runs after ForgetCoverage (roam.go); guarded by covMu
	covs                map[int]*coverage // roam memory of this game by level number; n.cov is the current level's entry (selectCov)
	onCover             func()            // called (no lock held) when NotePosition marked a point; set by SetOnCoverChange
	// Guard, if set, runs on every observation while walking. A non-nil error stops the walk and is returned
	// (wrapped with ErrAborted). The bot uses it for "life low or monster near: stop".
	Guard func(*d2.Snapshot) error
	// Yield, if set, is called when a walk has stalled with living monsters close by (a pack in the way). The bot
	// installs a combat clear here; nav carries on (replanning) when it returns nil, and a non-nil error ends the
	// walk. Without it nav retreats from the pack and plans around it.
	Yield func(ctx context.Context, near []d2.Unit) error
	// TeleportKey, if set, is the hotkey of Teleport: Explore and ExitTo then hop with CastAt (teleport.go).
	TeleportKey string
	// TeleportKeyFn, if set, supplies the key when TeleportKey is empty. The bot installs the Fighter's verified bind of
	// the Teleport skill, so the capability follows what the character knows and has bound (telecap.go).
	TeleportKeyFn func() string
	// TeleportHopFn, if set, is the combat move driver's answer to "what is a hop now" (telehop.go): the key, range, min
	// hop and mana cost come from its row and the skill state, and a refusal means no Teleport. It takes the place of
	// TeleportKeyFn, TeleportRange, TeleportMana and TeleportCost; a fixed TeleportKey still wins (rigs, tests).
	TeleportHopFn func() TeleportHop
	// TeleportOK, if set, says whether Teleport may be cast on a level (data.CanTeleportIn); nil allows every level.
	TeleportOK    func(level int) bool
	TeleportRange float64 // subtiles per cast, 0: 18
	TeleportMana  int     // mana one cast needs, 0: 24
	// TeleportCost, if set, gives the mana of one cast from the skill data at the player's learned level (the bot
	// wires data.Skill.ManaCost); TeleportMana is the fallback.
	TeleportCost func(p *d2.Player) int
	// Refill, if set, is called while a cast waits for mana (drink a potion, rest); without it nav sleeps.
	Refill func(ctx context.Context, mana, need int) error

	// ClearCursor, if set, puts a held item into the pack; a waypoint panel does not open with an item on the cursor.
	ClearCursor func(ctx context.Context) error
	// Escape, if set, takes the character out of a place it cannot walk out of (the bot installs a town portal).
	// ExitTo calls it once when a walk to the exit keeps stalling after other approach cells failed; the caller
	// then re-plans from the new level (ErrLevelChanged).
	Escape func(ctx context.Context) error

	// Hint biases informed exploration toward a point (zero value: none). Set with ExploreToward.
	hint           *input.Point
	caution        float64 // multiplier on monster avoidance (1, or 2 during CorpseApproach)
	wpMu           sync.Mutex
	wpNew          []int
	mouthFails     map[mouthKey]mouthFail
	doorIntent     doorIntent               // the door of the last cut-short door walk (gatedoor.go)
	doorGoal       input.Point              // the goal of the GoTo in progress, for doorIntent
	mouthSteps     map[mouthKey][]time.Time // recent step-aways per exit (mouthLoopMax)
	borderSoftOnce bool                     // plan with the soft border cost only (planSearch retry)
	doorFn         func(class int) bool     // test hook: is this object class a door (default: objects.txt IsDoor)
	farSide        int                      // level whose far-side door lingerAtBorder found (ExitTo returns ErrFarSideDoor)
	breakFn        func(class int) bool     // test hook: is this object class breakable (default: objects.txt name "Barrel")
	doorLogged     map[[2]int]bool
	doorMapLogged  bool // the grid around a gate door was logged once (smithfix diagnosis)
	doorApproach   map[[2]int]int
	cm             cellMover           // the controller's fractional move, when it has one (exit.go pushThrough)
	padsUsed       map[padKey]bool     // teleport pads taken in this game (pads.go)
	seamsOnce      bool                // the plan in progress may cross diagonal seams (nav.plan)
	padHops        int                 // pad hops of the walk in progress
	doorTried      map[d2map.Point]int // gate doors the current ExitTo already opened, by map position (gatedoor.go)
	mouthLast      mouthKey
	mouthLastOK    bool
	goal           input.Point // fixed goal of the GoTo in progress (goalSet): the mouth gate treats exits around it as pockets
	goalSet        bool
	wantExit       int          // level whose exit tiles ExitTo is deliberately walking onto (0: none)
	preferGate     *d2map.Point // act-absolute point the next crossing picks its gate nearest to (a detour's re-entry; nil: nearest to the hero)
	wpLevel        int          // level of the last observation and when it was first seen: the waypoint cooldown (waypoint.go)
	wpSince        time.Time
	wpClicks       int // interactions and row clicks of the current TakeWaypoint

	e          *env.Env
	w          worldSource
	st         stateSource
	in         input.Controller
	clk        env.Clock
	log        *slog.Logger
	inMouth    bool // mouthStep walk in progress (walk.go)
	mouthGuard bool // NearMouth answers (d2d only, see SetMouthGuard)
	tune       func() env.NavTuning
	pl         Planner
	planMu     sync.Mutex // planHard mutates the shared Field (dyn costs, passMask) and n.black: one plan at a time
	rng        *rand.Rand

	field        *Field
	fieldKey     fieldKey
	black        []blocked
	searches     int                      // planHard calls (the memo's test reads it)
	noPath       map[noPathKey]noPathMemo // failed plans on the current field (nopath.go)
	pursuitAt    time.Time                // earliest next pursuit hand-over (pursuit.go)
	hard         []blocked                // cells the planner must not cross for a while (stuckmem.go)
	spots        []*stuckSpot             // recent stalls (stuckmem.go)
	walkSeq      int
	walkLevel    int           // level of the last walk's first observation (0: none yet)
	stayLevel    int           // level whose unwanted exits are guarded for the whole stay (FIXMOUTH3); 0: none
	lastCross    crossNote     // the last walk that ended in another level (stuckfight.go)
	arrival      bool          // a warp brought us here and no walk has consulted mouthStep since (FIXMOUTH)
	lastPos      input.Point   // position of the last observation (the gate's fallback when Pos fails)
	gateRewrites int           // clicks the mouth gate rewrote in the current walk (FIXMOUTH4)
	gateHolds    gateHoldState // repeated refusals of one click and the pocket window (mouthgate.go)
	escaping     bool
	teleBad      map[[2]int]int  // hop cells where nothing happened
	teleFails    int             // consecutive explore hops that did not move
	teleWhy      string          // last reason a hop was declined (log once per change)
	teleDeclined bool            // the last hop call declined on the break-even rules: the caller walks
	visited      map[[2]int]bool // exploration buckets the player has stood in
	failed       map[[2]int]int  // frontier buckets that did not pan out
	badGates     []badGate
	noExit       []noExitMark                                                         // ExitTo gave up exploring for an exit: see exitCooldown
	exploreFn    func(ctx context.Context, done func() bool, hint *input.Point) error // test seam, nil: explore
	seen         map[edgeKey]bool                                                     // level crossings made (Route)
	bad          map[edgeKey]badEdge                                                  // guessed edges that turned out not to exist
	avoid        atomic.Pointer[map[int]bool]                                         // levels a walk should not pass through (SetAvoidLevels)

	// a hop that moved was logged at info, in level teleInfoLevel (teleport.go hopAt); another level logs at info again
	teleInfo      bool
	teleInfoLevel int
}

type fieldKey struct {
	grid     *d2map.Grid
	known    int
	clear    float64
	weight   float64
	lvl      int
	rect     d2map.Rect
	nonce    int
	hasField bool
}

type blocked struct {
	at      pt
	expires time.Time
	r       float64 // hard blocks only: radius in subtiles
}

// New builds a Navigator from the instance Env.
func New(e *env.Env) *Navigator {
	n := &Navigator{e: e, in: e.In, clk: e.Clock, log: e.Log, rng: rand.New(rand.NewSource(1)), Trace: TraceEnv()}
	if e.World != nil {
		n.w = e.World
	}
	if e.Read != nil {
		n.st = e.Read
	}
	n.tune = func() env.NavTuning {
		if e.Tune == nil {
			return env.DefaultNavTuning()
		}
		return e.Tune.Nav
	}
	if cm, ok := n.in.(cellMover); ok {
		n.cm = cm // the gate wrapper below hides MoveCell
	}
	if n.in != nil {
		n.in = mouthGate{Controller: n.in, n: n} // FIXMOUTH4: every world click passes the cave-mouth gate (mouthgate.go)
	}
	n.defaults()
	return n
}

// UseWorld replaces the map source New took from env.Env.World (a *d2map.Tracker). It lets a backend with its own
// level maps (d2dworld) drive nav without a Tracker; the Game.exe path never calls it.
func (n *Navigator) UseWorld(w interface {
	Update() (d2map.State, error)
	Current() *d2map.LevelMap
	Level(no int) *d2map.LevelMap
}) {
	n.w = w
}

// CurrentMap is the level map the navigator walks on (nil before the first observation). On the d2d backend this is
// the only map: Env.World is nil there.
func (n *Navigator) CurrentMap() *d2map.LevelMap {
	if n.w == nil {
		return nil
	}
	return n.w.Current()
}

// RefreshMap observes the level once more (on the d2d backend this is the fetch that lists presets and, with the layout
// read, the monster presets) and returns the map. Nil before the first observation or without a world.
func (n *Navigator) RefreshMap() *d2map.LevelMap {
	if n.w == nil {
		return nil
	}
	_, _ = n.w.Update()
	return n.w.Current()
}

func (n *Navigator) defaults() {
	if n.clk == nil {
		n.clk = env.RealClock{}
	}
	if n.log == nil {
		n.log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if n.rng == nil {
		n.rng = rand.New(rand.NewSource(1))
	}
	n.caution = 1
	n.visited = map[[2]int]bool{}
	n.failed = map[[2]int]int{}
	n.teleBad = map[[2]int]int{}
}

// obs is one observation of the world.
type obs struct {
	snap  *d2.Snapshot
	state d2map.State
	lm    *d2map.LevelMap
	pos   input.Point
	level int
}

// observe reads the game once and advances the map tracker. errLoading means "not in a level right now".
func (n *Navigator) observe() (*obs, error) {
	t0 := n.clk.Now()
	snap, err := n.st.Snapshot()
	if err != nil {
		return nil, err
	}
	n.obsSnapMs = n.clk.Now().Sub(t0).Milliseconds()
	if snap.State != d2.StateInGame || snap.Player == nil {
		return nil, errLoading
	}
	t1 := n.clk.Now()
	st, err := n.w.Update()
	n.obsUpdMs = n.clk.Now().Sub(t1).Milliseconds()
	if err != nil {
		if errors.Is(err, d2map.ErrNotInGame) {
			return nil, errLoading
		}
		return nil, err
	}
	lm := n.w.Current()
	if lm == nil {
		return nil, errLoading
	}
	n.selectCov(lm)
	if n.e != nil && n.e.OnObserve != nil {
		n.e.OnObserve(lm, st.Pos)
	}
	n.noteLevel(snap)
	n.lastPos = input.Point{X: snap.Player.X, Y: snap.Player.Y}
	return &obs{snap: snap, state: st, lm: lm, pos: input.Point{X: snap.Player.X, Y: snap.Player.Y}, level: snap.Player.Area}, nil
}

// observeWait is observe that waits out loading screens.
func (n *Navigator) observeWait(ctx context.Context) (*obs, error) {
	t := n.tune()
	deadline := n.clk.Now().Add(t.LoadWait())
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		o, err := n.observe()
		if err == nil {
			return o, nil
		}
		if !errors.Is(err, errLoading) {
			return nil, err
		}
		if n.clk.Now().After(deadline) {
			return nil, fmt.Errorf("%w: still loading after %v", ErrNotInGame, t.LoadWait())
		}
		n.clk.Sleep(t.Poll())
	}
}

// dead reports the player's dead or dying state: mode 0 (death) or 17 (dead), VERIFIED LIVE (docs/combat.md
// "Death"). Zero life in a living mode is not death: a stale save loads that way (i4 Booti, 2026-10-28) and the
// character can still walk to a healer, so it must not block navigation.
func dead(o *obs) bool {
	p := o.snap.Player
	return p.Mode == 0 || p.Mode == 17
}

func (n *Navigator) guard(o *obs) error {
	if dead(o) {
		return ErrDead // hard stop: never keep clicking a corpse
	}
	if n.Guard == nil {
		return nil
	}
	if err := n.Guard(o.snap); err != nil {
		return fmt.Errorf("%w: %w", ErrAborted, err)
	}
	return nil
}

func dist(a, b input.Point) float64 { return math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y)) }

// fieldFor returns the planner field for the level's grid, rebuilt when new cells became known.
func (n *Navigator) fieldFor(lm *d2map.LevelMap) *Field {
	t := n.tune()
	k := fieldKey{grid: lm.Grid, known: lm.Grid.KnownCount(), clear: t.WallClearance, weight: t.WallWeight, lvl: lm.No, rect: lm.Rect, nonce: n.fieldKey.nonce, hasField: true}
	if n.field != nil && n.fieldKey == k {
		return n.field
	}
	n.field = buildField(lm.Grid, lm.Rect, t.WallClearance, t.WallWeight)
	n.fieldKey = k
	return n.field
}

// invalidate forces the next plan to re-read the grid (a door opened, for example). The key's nonce alone did not do
// it: fieldFor reads the nonce from the stored key, so the two always matched (V: TestExitToOpensTheDoorBesideACutOffGate
// kept planning on the closed door); the cached field is dropped instead.
func (n *Navigator) invalidate() {
	n.planMu.Lock()
	n.field = nil
	n.planMu.Unlock()
}

type planResult struct {
	wps        []input.Point // waypoints from the first step to the goal
	partial    bool          // the goal is unreachable or unknown: wps lead to the nearest reachable point
	goal       input.Point   // where the last waypoint is (the snapped goal)
	snapped    bool          // goal was moved to a walkable cell
	cells      int           // length of the raw A* path
	optimistic bool          // the path crosses unknown cells assumed walkable; replan as rooms load
	known      int           // KnownCount when planned
}

// plan finds waypoints from start to goal on lm's current grid. ignore is a unit id left out of the monster
// penalties (the unit being walked to).
func (n *Navigator) plan(lm *d2map.LevelMap, start, goal input.Point, tol float64, units []d2.Unit, ignore uint32) (planResult, error) {
	k := n.noPathKeyFor(lm, start, goal, tol, ignore)
	if m, ok := n.noPathHit(k); ok {
		return m.res, m.err
	}
	res, err := n.planSearch(lm, start, goal, tol, units, ignore)
	// A partial path with monster costs may differ next time; a failed search or a partial one without units only
	// changes with the grid, the hard blocks or the blacklist, which are in the key.
	if err != nil || res.partial && len(units) == 0 {
		n.noPathPut(k, res, err)
	}
	return res, err
}

func (n *Navigator) planSearch(lm *d2map.LevelMap, start, goal input.Point, tol float64, units []d2.Unit, ignore uint32) (planResult, error) {
	res, err := n.planHard(lm, start, goal, tol, units, ignore, true)
	if (err != nil || res.partial) && n.hasHardBorders(lm) {
		// the hard border cells may have cut the only way: the soft cost alone is the old plan
		n.borderSoftOnce = true
		r2, e2 := n.planHard(lm, start, goal, tol, units, ignore, true)
		n.borderSoftOnce = false
		if e2 == nil && !r2.partial {
			return r2, nil
		}
	}
	// A whole grid says the goal is cut off: before giving up try the diagonal seams (narrow floors that meet at corners).
	seams := gridWhole(lm)
	withSeams := func(hard bool) (planResult, bool) {
		n.seamsOnce = true
		r2, e2 := n.planHard(lm, start, goal, tol, units, ignore, hard)
		n.seamsOnce = false
		return r2, e2 == nil && !r2.partial
	}
	if res.partial && seams {
		if r2, ok := withSeams(true); ok {
			return r2, nil
		}
	}
	if (err != nil || res.partial) && len(n.hard) > 0 {
		// the hard blocks may have cut the only way: better to try the old way again than to give up
		if r2, e2 := n.planHard(lm, start, goal, tol, units, ignore, false); e2 == nil && !r2.partial {
			return r2, nil
		}
		// The only way may need both: a seam, and cells a stall blocked. V lab night 2026-11-28, drill.act2.summoner.stepexec:
		// the hero walked to the Summoner's platform twice, the stalls of those walks blocked cells at (102,503), (83,462),
		// (48,455) and (50,458), and the third walk found {26 450} unreachable for the rest of the run (U that those cells
		// are on a seam route: the level's grid was not kept; the two retries never ran together).
		if seams {
			if r2, ok := withSeams(false); ok {
				return r2, nil
			}
		}
	}
	return res, err
}

func (n *Navigator) planHard(lm *d2map.LevelMap, start, goal input.Point, tol float64, units []d2.Unit, ignore uint32, hard bool) (planResult, error) {
	n.planMu.Lock()
	defer n.planMu.Unlock()
	n.searches++
	t := n.tune()
	f := n.fieldFor(lm)
	res := planResult{known: lm.Grid.KnownCount()}
	if f.W == 0 {
		return res, ErrNoPath
	}
	f.ClearDyn()
	f.seams = n.seamsOnce
	if t.MonsterRadius > 0 && t.MonsterPenalty > 0 {
		for i := range units {
			u := &units[i]
			if u.ID == ignore || !u.Alive() || u.Type != d2.TypeMonster {
				continue
			}
			f.AddDisc(u.X, u.Y, t.MonsterRadius*n.caution, t.MonsterPenalty*n.caution)
		}
	}
	now := n.clk.Now()
	live := n.black[:0]
	for _, b := range n.black {
		if b.expires.After(now) {
			live = append(live, b)
			f.AddDisc(b.at.x, b.at.y, 2.5, 30)
		}
	}
	n.black = live

	if hard {
		n.applyHard(f, start, goal)
	}
	n.penalizeExits(f, lm, goal)
	n.penalizeBorders(f, lm, goal)
	if !n.borderSoftOnce {
		n.blockBorders(f, lm)
	}

	sx, sy, ok := f.nearestWalkable(start.X, start.Y, 8)
	if !ok {
		return res, fmt.Errorf("%w: start %v is not on known walkable ground", ErrNoPath, start)
	}
	gx, gy := goal.X, goal.Y
	if f.Known(gx, gy) && !f.Walkable(gx, gy) {
		if x, y, ok := f.nearestWalkable(gx, gy, 12); ok {
			gx, gy, res.snapped = x, y, true
		}
	}
	q := math.Min(1, math.Max(0, t.PathQuality))
	hw := 1 + 3*(1-q)
	reach := math.Max(0, tol*0.8)
	if res.snapped {
		reach = 0
	}
	var cells []int32
	var partial bool
	goalUnknown := f.idx(gx, gy) >= 0 && f.flags[f.idx(gx, gy)]&fKnown == 0
	f.passMask = fWalk
	defer func() { f.passMask = fWalk }()
	whole := gridWhole(lm)
	clamped := false
	if whole && f.idx(gx, gy) < 0 {
		// A whole grid knows the level: a goal beyond it is not there, so no walk toward a "known edge". The goal is
		// projected onto the nearest cell of the grid and the result is partial, the same "closest reachable point" the
		// open-edge path gives (V lab 2026-11-28, Countess locate: the refusal parked the chunk, docs/probes/gridfix-2026-11-28.md).
		gx = min(max(gx, f.X0), f.X0+f.W-1)
		gy = min(max(gy, f.Y0), f.Y0+f.H-1)
		clamped = true
		if !f.Walkable(gx, gy) {
			if x, y, ok := f.nearestWalkable(gx, gy, 12); ok {
				gx, gy = x, y
			}
		}
		reach = 0
	}
	if !goalUnknown {
		cells, partial = n.pl.Plan(f, sx, sy, gx, gy, reach, hw)
	}
	if !whole && (goalUnknown || partial) {
		// Nothing known leads to the goal: assume the unknown part of the level is open (extra cost) and walk
		// toward it; the executor replans as rooms load.
		f.passMask = fWalk | fOpt
		if c2, p2 := n.pl.Plan(f, sx, sy, gx, gy, reach, hw); len(c2) > 0 {
			cells, partial, res.optimistic = c2, p2, true
		} else {
			f.passMask = fWalk
		}
	}
	partial = partial || clamped
	res.partial, res.cells = partial, len(cells)
	if len(cells) == 0 {
		return res, ErrNoPath
	}
	pts := f.points(cells)
	if partial && len(pts) < 2 {
		return res, fmt.Errorf("%w: %v is unreachable from %v", ErrNoPath, goal, start)
	}
	if q >= 0.5 {
		pts = f.smooth(pts, f.pathPrefix(pts))
	}
	end := pts[len(pts)-1]
	if !partial && !res.snapped && tol <= 2.5 && (f.Walkable(goal.X, goal.Y) || res.optimistic) && (end != pt{goal.X, goal.Y}) && f.los(end.x, end.y, goal.X, goal.Y, 0) {
		pts = append(pts, pt{goal.X, goal.Y})
	}
	wps := resample(pts, math.Max(2, t.WaypointSpacing), func(a, b pt) bool { return f.los(a.x, a.y, b.x, b.y, 0) })
	if q < 1 {
		wps = f.jitter(pts[0], wps, (1-q)*t.Sloppiness, n.rng)
	}
	res.wps = toInput(wps)
	if len(res.wps) > 0 {
		res.goal = res.wps[len(res.wps)-1]
	}
	return res, nil
}

// PathTo plans waypoints from the player's position to p on the current grid without moving or advancing the
// map tracker. The path ends at p, or at the nearest walkable cell when p itself is blocked; ErrNoPath if p
// cannot be reached (an unreachable or unknown p yields ErrNoPath too: use GoTo to approach it). A blocked p that
// snaps onto the player's own cell yields ErrAlreadyThere (never an empty path with a nil error).
func (n *Navigator) PathTo(p input.Point) ([]input.Point, error) {
	lm := n.w.Current()
	if lm == nil {
		return nil, ErrNotInGame
	}
	pos, err := n.in.Pos()
	if err != nil {
		return nil, err
	}
	var units []d2.Unit
	if snap, err := n.st.Snapshot(); err == nil && snap.State == d2.StateInGame {
		units = snap.Monsters
	}
	res, err := n.plan(lm, pos, p, n.tune().ArriveTolerance, units, 0)
	if err != nil {
		return nil, err
	}
	if res.partial || res.optimistic {
		return nil, fmt.Errorf("%w: %v from %v on the known map", ErrNoPath, p, pos)
	}
	if len(res.wps) == 0 {
		return nil, emptyPathErr()
	}
	return res.wps, nil
}

// emptyPathErr is the error for a plan with no waypoints: the planner snapped the goal onto the start cell, so the
// player is already as close as it can get. It matches both ErrAlreadyThere (the typed result) and ErrNoPath (what
// callers saw before), and keeps the "empty path" text exit.go looks for.
func emptyPathErr() error {
	return fmt.Errorf("%w: %w: empty path", ErrNoPath, ErrAlreadyThere)
}

// GoTo walks to p on the current level.
func (n *Navigator) GoTo(ctx context.Context, p input.Point) error {
	t := n.tune()
	n.doorTried, n.doorApproach, n.padHops = nil, nil, 0
	n.doorGoal = p
	var err error
	if o, oerr := n.observeWait(ctx); oerr == nil {
		if at, ok := n.pendingDoor(p, o.level); ok && !doorAlreadyOpen(o.lm, at.X, at.Y) {
			n.useDoorAt(ctx, o, at, -o.level) // the last slice was cut off on the way to this door: go on
		}
	}
	for try := 0; ; try++ {
		err = n.walk(ctx, func(*obs) (input.Point, float64, error) { return p, t.ArriveTolerance, nil }, walkOpts{escape: true, fastPoll: true, goal: &p})
		// The spot lies behind a closed door (V live, scenario act1.tools.malus: the Smith's room in the Barracks, "reached
		// the closest reachable point"): open the door between and walk again.
		// A walk over a diagonal seam (the plan retry for a cut-off goal) ends stuck at the corner where the hero cannot cut
		// through (act2summoner: (102,503) in the Arcane Sanctuary, offline and live); where teleport pads are known the pad is
		// the way across, so a stuck walk tries one like a no-path one, but never opens doors for it.
		stuck := errors.Is(err, ErrStuck)
		if !(errors.Is(err, ErrNoPath) || stuck) || errors.Is(err, ErrAlreadyThere) || try >= goDoorTries+padMaxHops {
			return err
		}
		o, oerr := n.observeWait(ctx)
		if oerr != nil {
			return err
		}
		if stuck {
			if !n.hopPad(ctx, o, p) {
				return err
			}
			continue
		}
		if !n.hopPad(ctx, o, p) && !n.openDoorToward(ctx, o, []gate{{at: p, push: p}}, -o.level, false) {
			return err
		}
	}
}

// goDoorTries bounds the doors GoTo opens on the way to one spot.
const goDoorTries = 4

// unitTolerance is how close GoToUnit gets: inside interact range of NPCs and objects.
const unitTolerance = 4.0

// findUnit looks a unit up by id. Ids are only unique per unit type (a town NPC and the waypoint object can both
// be id 11), so typ selects the table; typ < 0 searches monsters, then objects, then ground items.
func findUnit(s *d2.Snapshot, typ int, id uint32) *d2.Unit {
	lists := [][]d2.Unit{s.Monsters, s.Objects, s.Ground}
	switch typ {
	case d2.TypeMonster:
		lists = lists[:1]
	case d2.TypeObject:
		lists = lists[1:2]
	case d2.TypeItem:
		lists = lists[2:]
	}
	for _, list := range lists {
		for i := range list {
			if list[i].ID == id {
				return &list[i]
			}
		}
	}
	return nil
}

// GoToUnit is GoToUnitOf with an unknown unit type: monsters/NPCs win over objects over items on an id clash.
// Prefer GoToUnitOf.
func (n *Navigator) GoToUnit(ctx context.Context, unitID uint32) error {
	return n.GoToUnitOf(ctx, -1, unitID)
}

// GoToUnitOf walks next to the unit of the given d2 type (TypeMonster, TypeObject, TypeItem) and id, following
// it if it moves. ErrUnitGone if it is not in the unit tables for a full second.
func (n *Navigator) GoToUnitOf(ctx context.Context, typ int, unitID uint32) error {
	var missingSince time.Time
	tgt := func(o *obs) (input.Point, float64, error) {
		u := findUnit(o.snap, typ, unitID)
		if u == nil {
			if missingSince.IsZero() {
				missingSince = n.clk.Now()
			}
			if n.clk.Now().Sub(missingSince) > time.Second {
				return input.Point{}, 0, ErrUnitGone
			}
			return o.pos, 1e9, errNothingAhead // wait a tick
		}
		missingSince = time.Time{}
		return input.Point{X: u.X, Y: u.Y}, unitTolerance, nil
	}
	n.doorTried, n.doorApproach, n.padHops = nil, nil, 0
	var err error
	for try := 0; ; try++ {
		err = n.walk(ctx, tgt, walkOpts{ignoreUnit: unitID, escape: true})
		// The unit stands behind a closed door (V drill.act2.cube: the Horadric Cube chest, "{203 198} is unreachable from
		// {202 178}"): open the door between and walk again, as GoTo does for a spot.
		if !errors.Is(err, ErrNoPath) || errors.Is(err, ErrAlreadyThere) || try >= goDoorTries+padMaxHops {
			return err
		}
		o, oerr := n.observeWait(ctx)
		if oerr != nil {
			return err
		}
		u := findUnit(o.snap, typ, unitID)
		if u == nil {
			return err
		}
		at := input.Point{X: u.X, Y: u.Y}
		if !n.hopPad(ctx, o, at) && !n.openDoorToward(ctx, o, []gate{{at: at, push: at}}, -o.level, false) {
			return err
		}
	}
}

// exitAvoidR and exitAvoidPeak shape the penalty around a level-exit tile that is not the destination. V live (D2DLOOP,
// d2d Blood Moor, Den of Evil mouth, `cmd move` from the arrival point): the trigger area reaches about 2 tiles (10
// subtiles) from the warp's position, south and west of it; one tile east, north and the diagonals were safe. The peak
// stays below the 250 cap of the dynamic cost (peak * costUnit 8) so the penalty keeps a gradient: a plateau at the cap
// gave the planner no direction away from the mouth and it walked straight over it.
const (
	exitAvoidR    = 14.0
	exitAvoidPeak = 31.0
	// exitPenaltyR is the radius of the planner's exit penalty. It must exceed mouthTriggerR: the mouth gate refuses
	// every click within mouthTriggerR of an unwanted exit, and a penalty that ends inside that radius lets the path hug
	// the disc at 14 to 15 where the gate then refuses it (V cpnav: Assassin seed 7, Blood Moor corridor at 14.6 from
	// the Den mouth, Cold Plains unreachable). The 3 extra subtiles keep the gradient that steers the path outward.
	exitPenaltyR = mouthTriggerR + 3
)

// penalizeExits makes the cells around every tile exit costly, so a walk to somewhere else does not step on one by
// accident (live: a walk to the Far Oasis waypoint entered Maggot Lair). Exits to wantExit and exits close to the goal
// (the walk's own target) are left alone. It is a cost, not a wall: when the only way leads over an exit the path
// still goes there.
func (n *Navigator) penalizeExits(f *Field, lm *d2map.LevelMap, goal input.Point) {
	for _, e := range lm.Exits {
		if e.Dest == n.wantExit {
			continue
		}
		p := input.Point{X: e.Pos.X, Y: e.Pos.Y}
		if dist(p, goal) <= exitAvoidR+2 {
			continue
		}
		f.AddDisc(p.X, p.Y, exitPenaltyR, exitAvoidPeak)
	}
}

// borderAvoidR and borderAvoidPeak shape the cost along a border strip toward a level the walk does not want: stepping
// onto the strip changes the level (V live, scenario act1.tools.malus: a walk from the Monastery Gate arrival to a door
// 22 subtiles away routed along the south edge and ended in the Tamoe Highland). A soft cost, so a goal beside the
// strip is still reachable.
const (
	borderAvoidR    = 4.0
	borderAvoidPeak = 31.0
	borderStride    = 3
)

// penalizeBorders makes the strips toward neighbours other than wantExit costly, except near the goal.
func (n *Navigator) penalizeBorders(f *Field, lm *d2map.LevelMap, goal input.Point) {
	for _, a := range lm.Adjacent {
		if a.LevelNo == n.wantExit {
			continue
		}
		for i, c := range lm.BorderCells(a.LevelNo) {
			if i%borderStride != 0 || dist(input.Point{X: c.X, Y: c.Y}, goal) <= borderAvoidR+2 {
				continue
			}
			f.AddDisc(c.X, c.Y, borderAvoidR, borderAvoidPeak)
		}
	}
}

// borderHardR is the radius, in subtiles, of the hard cells around every contact cell of a neighbour the walk does not
// want (card navbot, review 2026-12-04 finding H3): the planner never puts a cell of the path on the seam. The soft cost
// above only prices it, and a goal beside the strip, a smoothing shortcut or a replan could still end on it ("left level
// 26 for 27 but ended in 7", the Monastery Gate walk that slid into the Tamoe Highland). planSearch tries once more with
// the soft cost alone when the hard cells cut the only way.
const borderHardR = 1.0

// blockBorders makes the strips toward neighbours other than wantExit impassable for this plan.
func (n *Navigator) blockBorders(f *Field, lm *d2map.LevelMap) {
	for _, a := range lm.Adjacent {
		if a.LevelNo == n.wantExit {
			continue
		}
		for _, c := range lm.BorderCells(a.LevelNo) {
			f.AddBlock(c.X, c.Y, borderHardR)
		}
	}
}

// hasHardBorders reports whether blockBorders would block anything on lm.
func (n *Navigator) hasHardBorders(lm *d2map.LevelMap) bool {
	for _, a := range lm.Adjacent {
		if a.LevelNo != n.wantExit && len(lm.BorderCells(a.LevelNo)) > 0 {
			return true
		}
	}
	return false
}

// TakeGateRefusals returns how many clicks the mouth gate refused (ErrMouthGate) since the last call, and resets it.
func (n *Navigator) TakeGateRefusals() int { return int(n.gateRefused.Swap(0)) }

// TakePeakRung returns the highest stuck-ladder rung reached by any walk since the last call, and resets it. The bot
// writes it into its minute line so a nav stall is visible in the committed record.
func (n *Navigator) TakePeakRung() int { return int(n.peakRung.Swap(0)) }
