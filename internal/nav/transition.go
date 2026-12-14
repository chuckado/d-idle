package nav

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"sort"
	"sync"
	"time"

	"d2lod-bot/internal/input"
)

// A level transition as ONE data-driven thing (card navexec; docs/research/nav-root-cause-2026-12-07.md, step T3): what kind
// of crossing it is, what may stand in the way, how that obstacle is opened and where its unit ids come from, the level the
// hero must end on, and what happens when it ends elsewhere. The rows live in transitions/act<N>.json; a crossing without a
// row gets a default row read off the map (tile when the level lists an exit to it, else walk). Cross is the one executor;
// docs/nav-transitions.md describes the schema.

// Transition kinds.
const (
	KindWalk     = "walk"     // open border between two levels
	KindTile     = "tile"     // stairs, cave mouth, any tile exit
	KindDoor     = "door"     // a border shut by a door
	KindGate     = "gate"     // a gate door (Monastery Gate): a door on the border plus doors across the approach
	KindBarrels  = "barrels"  // a tile exit that breakable objects may seal
	KindBridge   = "bridge"   // reserved: a walk that needs a bridge or an object state (Acts 3 and 4, U)
	KindPortal   = "portal"   // a red portal or town portal: no walk, the route layer takes it
	KindWaypoint = "waypoint" // waypoint-only: no walk, the route layer takes it
)

// Obstacle kinds: what the single obstacle handler looks for between the hero and the gate.
const (
	ObsNone            = "none"
	ObsDoor            = "door"
	ObsBreakable       = "breakable"
	ObsDoorOrBreakable = "door_or_breakable"
	ObsFarSideDoor     = "far_side_door" // a door owned by the target level: not operable from here, fail fast with ErrFarSideDoor
)

// Obstacle says what may block a transition and how it is opened.
type Obstacle struct {
	Kind   string   `json:"kind"`
	Opener string   `json:"opener"` // use (doors), break (breakables), use_or_break, other_side, none
	Units  []string `json:"units"`  // where the unit ids come from: presets (level map), snapshot (objects near the hero), engine_doors (debug doors)
}

// Transition is one directed crossing.
type Transition struct {
	From      int      `json:"from"`
	To        int      `json:"to"`
	Kind      string   `json:"kind"`
	Entry     []int    `json:"entry,omitempty"` // the approach sides the row was proven from (documentation; empty: any)
	Obstacle  Obstacle `json:"obstacle"`
	Arrive    int      `json:"arrive"`
	Elsewhere string   `json:"elsewhere"`     // what to do when the hero ends on another level: replan (the only policy)
	Tag       string   `json:"tag,omitempty"` // V: read off a game table, S: inferred (Acts 2 to 5; Act 1 rows carry none)
	Note      string   `json:"note,omitempty"`
	Default   bool     `json:"-"` // synthesised, no row in the table
}

func (t Transition) doors() bool {
	switch t.Obstacle.Kind {
	case ObsDoor, ObsDoorOrBreakable, ObsFarSideDoor:
		return true
	}
	return false
}

func (t Transition) breakables() bool {
	return t.Obstacle.Kind == ObsBreakable || t.Obstacle.Kind == ObsDoorOrBreakable
}

func (t Transition) walkable() bool { return t.Kind != KindPortal && t.Kind != KindWaypoint }

//go:embed transitions/*.json
var transitionFS embed.FS

var (
	tableOnce sync.Once
	table     map[[2]int]Transition
	tableErr  error
)

// transitionTable loads the embedded rows once.
func transitionTable() (map[[2]int]Transition, error) {
	tableOnce.Do(func() {
		table = map[[2]int]Transition{}
		files, err := transitionFS.ReadDir("transitions")
		if err != nil {
			tableErr = err
			return
		}
		for _, f := range files {
			b, err := transitionFS.ReadFile(path.Join("transitions", f.Name()))
			if err != nil {
				tableErr = err
				return
			}
			var doc struct {
				Rows []Transition `json:"rows"`
			}
			if err := json.Unmarshal(b, &doc); err != nil {
				tableErr = fmt.Errorf("nav transitions %s: %w", f.Name(), err)
				return
			}
			for _, r := range doc.Rows {
				k := [2]int{r.From, r.To}
				if _, dup := table[k]; dup {
					tableErr = fmt.Errorf("nav transitions %s: duplicate row %d->%d", f.Name(), r.From, r.To)
					return
				}
				table[k] = r
			}
		}
	})
	return table, tableErr
}

// TransitionRows lists the table's rows sorted by (from, to).
func TransitionRows() []Transition {
	t, _ := transitionTable()
	out := make([]Transition, 0, len(t))
	for _, r := range t {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].From < out[j].From || out[i].From == out[j].From && out[i].To < out[j].To
	})
	return out
}

// transition is the row for from->to, or a default row read off the current map.
func (n *Navigator) transition(from, to int) Transition {
	if t, err := transitionTable(); err == nil {
		if r, ok := t[[2]int{from, to}]; ok {
			return r
		}
	}
	r := Transition{From: from, To: to, Kind: KindWalk, Arrive: to, Elsewhere: "replan", Default: true,
		Obstacle: Obstacle{Kind: ObsDoorOrBreakable, Opener: "use_or_break", Units: []string{"presets", "snapshot"}}}
	if lm := n.w.Current(); lm != nil {
		for _, e := range lm.Exits {
			if e.Dest == to {
				r.Kind = KindTile
			}
		}
	}
	return r
}

// ErrArrivedElsewhere: a crossing ended on a level that is neither its start nor its target (a border push that fell back,
// an unwanted exit, a pocket escape to town). It wraps ErrLevelChanged; the caller plans again from the level the hero is
// on (Transition.Elsewhere "replan"), it never retries the same crossing from a level it is not on.
var ErrArrivedElsewhere = fmt.Errorf("%w: arrived elsewhere", ErrLevelChanged)

// ErrNotAWalk: the transition is a portal or a waypoint, which the route layer takes; the executor does not walk it.
var ErrNotAWalk = fmt.Errorf("%w: cause=not_a_walk", ErrNoExit)

// maxReplans bounds the replans one ExitTo makes inside nav (walk routes of at most maxReplanHops, never through a town).
const (
	maxReplans    = 2
	maxReplanHops = 3
)

// ExitTo leaves the current level for the neighbouring level levelNo. With nav.executor on (the default) it runs the
// transition executor (Cross) on the table row; when the hero ends on another level it plans again from there over walk
// edges (no town, at most maxReplans times, one log line each) and otherwise returns ErrArrivedElsewhere for the travel
// layer to replan. nav.executor 0 runs the old ExitTo (exitToLegacy) for one release.
func (n *Navigator) ExitTo(ctx context.Context, levelNo int) error {
	if !n.tune().Executor {
		return n.exitToLegacy(ctx, levelNo)
	}
	from := n.levelNow()
	err := n.Cross(ctx, n.transition(from, levelNo))
	for replan := 0; replan < maxReplans && errors.Is(err, ErrArrivedElsewhere) && ctx.Err() == nil; replan++ {
		cur := n.levelNow()
		if cur == 0 || cur == levelNo || townLevels[cur] {
			break
		}
		route, rerr := n.Route(cur, levelNo)
		if rerr != nil || len(route) == 0 || len(route) > maxReplanHops || containsTown(route) {
			break
		}
		n.log.Info("nav: replanning the crossing from the level the hero is on", "from", from, "to", levelNo, "on", cur, "route", route)
		for _, hop := range route {
			if err = n.Cross(ctx, n.transition(n.levelNow(), hop)); err != nil {
				break
			}
		}
	}
	return err
}

func containsTown(route []int) bool {
	for _, l := range route {
		if townLevels[l] {
			return true
		}
	}
	return false
}

// arrivedElsewhere logs the one reason line of a crossing that ended on another level and returns the typed error.
func (n *Navigator) arrivedElsewhere(t Transition, on int, why string) error {
	n.log.Info("nav: crossing ended on another level", "from", t.From, "to", t.To, "on", on, "kind", t.Kind, "reason", why)
	return fmt.Errorf("%w: left level %d for %d but ended in %d (%s)", ErrArrivedElsewhere, t.From, t.To, on, why)
}

// Cross is the transition executor: it walks from the current level (t.From) to t.To. The way out is found on the map
// (gates: tile exits and border gaps); whatever stands between the hero and the gate goes through ONE obstacle handler
// (clearObstacle); a far-side door row fails fast with ErrFarSideDoor; the movement, push, unproven-strip and explore
// steps are the ones of the old ExitTo. A crossing that ends on another level returns ErrArrivedElsewhere.
func (n *Navigator) Cross(ctx context.Context, t Transition) (err error) {
	levelNo := t.To
	if !t.walkable() {
		return fmt.Errorf("%w: %s from %d to %d", ErrNotAWalk, t.Kind, t.From, t.To)
	}
	defer func() {
		if err != nil && (errors.Is(err, ErrNoPath) || errors.Is(err, ErrNoExit)) {
			n.dumpFailure(levelNo, err)
		}
	}()
	prev := n.wantExit
	n.wantExit = levelNo
	defer func() { n.wantExit = prev }()
	tn := n.tune()
	// the obstacle budgets are per call: a level read again after a town trip has its doors shut again
	n.doorTried, n.doorApproach = nil, nil
	deadline := n.clk.Now().Add(2 * tn.WalkTimeout())
	settled := false
	start := n.levelNow()
	if start != 0 && t.From != 0 && start != t.From {
		return n.arrivedElsewhere(t, start, "not on the start level")
	}
	if n.recentNoExit(start, levelNo) && !n.gateShown(levelNo) {
		return fmt.Errorf("%w: level %d from %d (nothing new since the last search)", ErrNoExit, levelNo, start)
	}
	fruitless, approached, obstacles := 0, 0, 0
	detoured := false // one walk around through a neighbour per call (detourVia)
	// an obstacle cleared is progress, not a failed attempt (a maze level shuts its stairs behind eight doors in a row); the
	// obstacles are bounded on their own (exitMaxDoors) and by the call's deadline
	cleared := func() bool {
		obstacles++
		return obstacles <= exitMaxDoors
	}
	arrived := func(from int) error {
		n.learn(from, levelNo)
		n.clk.Sleep(500 * time.Millisecond) // let the new level's rooms load before anything acts
		return nil
	}
	for attempt := 0; attempt < 8; attempt++ {
		if n.clk.Now().After(deadline) {
			return fmt.Errorf("%w: leaving for level %d", ErrTimeout, levelNo)
		}
		o, err := n.observeWait(ctx)
		if err != nil {
			return err
		}
		if err := n.guard(o); err != nil {
			return err
		}
		if o.level == levelNo {
			return nil
		}
		if start != 0 && o.level != start {
			n.learn(start, o.level)
			return n.arrivedElsewhere(t, o.level, "the walk crossed into another level")
		}
		g, ok := n.findGate(o, levelNo)
		if !ok && t.Obstacle.Kind == ObsFarSideDoor && (o.lm.FarSideDoor[levelNo] || o.lm.ClosedAcross[levelNo]) {
			// the row says the way is a door of the target level and the map reads it shut from here: no linger, no retries
			n.log.Info("nav: the way is a shut door of the target level (table row), not operable from here", "to", levelNo, "from", o.level, "at", o.pos)
			return fmt.Errorf("%w: level %d from %d", ErrFarSideDoor, levelNo, o.level)
		}
		if !ok {
			acted, cerr := n.clearObstacle(ctx, o, t, nil, true)
			if cerr != nil {
				return cerr
			}
			if acted {
				if cleared() {
					attempt--
				}
				continue
			}
		}
		if !ok && !detoured {
			if nb, back, found := n.detourVia(o, t, n.obstacleGoals(o, levelNo), n.obstacleUnits(o, t)); found {
				detoured = true
				if err := n.walkAround(ctx, t, nb, back); err != nil {
					return err
				}
				continue
			}
		}
		if !ok && n.badTTL() > 0 && n.fullyKnown() {
			if target, pocket := n.pocketTarget(o, levelNo); pocket {
				if n.openPocketDoor(ctx, o, levelNo) { // a sealed room: its shut door first (exit.go)
					if cleared() {
						attempt--
					}
					continue
				}
				n.log.Info("nav: cut off from the gate, stepping to the nearest connected cell", "to", levelNo, "from", o.pos, "cell", target)
				ok, refused := n.leavePocket(ctx, o, target)
				if ok {
					continue
				}
				if refused {
					return fmt.Errorf("%w: gate to level %d is on the map but not reachable from %v (cause=exit_trigger: every way to a connected cell passes an unwanted exit's trigger area)", ErrNoPath, levelNo, o.pos)
				}
				return fmt.Errorf("%w: gate to level %d is on the map but not reachable from %v (cause=cut_off, no way out found)", ErrNoPath, levelNo, o.pos)
			}
		}
		if !ok && o.lm.FarSideDoor[levelNo] && len(o.lm.UnprovenCells(levelNo)) == 0 {
			n.log.Info("nav: a shut door of the neighbour stands against this level, no gate is usable", "to", levelNo, "from", o.level, "at", o.pos)
			return fmt.Errorf("%w: level %d from %d", ErrFarSideDoor, levelNo, o.level)
		}
		if !ok && approached < 3 {
			if cell, found := n.unprovenTarget(o, levelNo); found {
				approached++
				n.log.Info("nav: border not readable from here, walking to its strip", "to", levelNo, "from", o.pos, "cell", cell)
				err := n.walk(ctx, func(*obs) (input.Point, float64, error) { return cell, 3, nil }, goalOpts(cell, true))
				if err != nil && !errors.Is(err, ErrAlreadyThere) {
					if errors.Is(err, ErrLevelChanged) {
						if no := n.levelNow(); no != 0 {
							n.learn(o.level, no)
							if no == levelNo {
								return nil
							}
							return n.arrivedElsewhere(t, no, "the walk to the border strip changed the level")
						}
					}
					return err
				}
				continue
			}
		}
		if !ok && approached > 0 {
			// the strip was walked to and d2d still cannot read across it: the unproven strip cells are the gate
			us := n.unprovenGates(o, levelNo)
			if len(us) > 0 {
				pick := 0
				for i, c := range us {
					if res, err := n.plan(o.lm, o.pos, c.at, 3, o.snap.Monsters, 0); err == nil && !res.partial && !res.optimistic {
						pick = i
						break
					}
				}
				g, ok = us[pick], true
				g.unproven = true
				n.log.Info("nav: crossing an unproven border strip", "to", levelNo, "strip", g.at, "push", g.push, "gates", len(us), "scan", o.lm.BorderNote)
			}
		}
		if !ok {
			n.log.Info("nav no usable gate", "from", o.level, "to", levelNo, "kind", t.Kind, "obstacle", t.Obstacle.Kind, "exits", len(o.lm.Exits), "adjacent", len(o.lm.Adjacent),
				"borderCells", len(o.lm.BorderCells(levelNo)), "unproven", len(o.lm.UnprovenCells(levelNo)), "pending", o.lm.Pending,
				"cands", len(n.gateCands(o, levelNo)), "known", o.lm.Grid.KnownCount(), "fullyKnown", n.fullyKnown(),
				"pos", o.pos, "reach", n.reachCells(o), "closedDoors", n.closedDoors(o), "scan", o.lm.BorderNote)
			known := o.lm.Grid.KnownCount()
			explore := n.explore
			if n.exploreFn != nil {
				explore = n.exploreFn
			}
			err := explore(ctx, n.gateReachable(levelNo), nil)
			if err == nil {
				if now, perr := n.observeWait(ctx); perr == nil && dist(now.pos, o.pos) < 3 && now.lm.Grid.KnownCount() == known {
					fruitless++
				} else {
					fruitless = 0
				}
				if fruitless >= 2 {
					n.markNoExit(o.level, levelNo, known)
					return fmt.Errorf("%w: level %d from %d (exploring made no progress)", ErrNoExit, levelNo, o.level)
				}
				continue
			}
			if errors.Is(err, ErrExplored) {
				if !settled && n.mapGrows(ctx, 3*time.Second) {
					settled = true
					continue
				}
				if n.pendingGate(ctx, o.lm, levelNo) {
					continue
				}
				n.markNoExit(o.level, levelNo, known)
				return fmt.Errorf("%w: level %d from %d", ErrNoExit, levelNo, o.level)
			}
			if errors.Is(err, ErrLevelChanged) {
				if no := n.levelNow(); no != 0 && no != o.level {
					if no == levelNo {
						return arrived(o.level)
					}
					return n.arrivedElsewhere(t, no, "exploring changed the level")
				}
			}
			return err
		}
		n.log.Info("nav exit", "to", levelNo, "gate", g.at, "push", g.push, "border", g.border, "kind", t.Kind)
		if n.hasTeleport() && !g.border {
			if err := n.teleportToward(ctx, g.at, 10); err != nil {
				return err
			}
		}
		err = n.walk(ctx, func(*obs) (input.Point, float64, error) { return g.at, 2, nil }, exitWalkOpts(g))
		if errors.Is(err, ErrNoPath) || g.border && (err == nil || errors.Is(err, ErrAlreadyThere)) {
			// the walk ended short of the gate, or beside a border gate whose room may have built a door in the gap: the
			// obstacle handler looks again from where the hero stands now; at an unproven gate it also takes the door that
			// shuts the gate itself (the notch of the Inner Cloister)
			if cur, oerr := n.observeWait(ctx); oerr == nil && cur.level == o.level {
				var at *gate
				if err == nil && g.unproven {
					at = &g
				}
				acted, cerr := n.clearObstacle(ctx, cur, t, at, false)
				if cerr != nil {
					return cerr
				}
				if acted {
					if cleared() {
						attempt--
					}
					continue
				}
			}
		}
		if errors.Is(err, ErrAlreadyThere) && !g.border {
			// the walk found nothing to do: the hero already stands at the gate. The distance is read from where the hero
			// stands now (after a Teleport hop that is not where this attempt started), and the push below takes the exit.
			if cur, oerr := n.observeWait(ctx); oerr == nil && cur.level == o.level && dist(cur.pos, g.at) <= 6 {
				err = nil
			}
		}
		if err != nil {
			if errors.Is(err, ErrLevelChanged) {
				if no := n.levelNow(); no != 0 {
					n.learn(o.level, no)
					if no == levelNo {
						n.clk.Sleep(500 * time.Millisecond)
						return nil
					}
					return n.arrivedElsewhere(t, no, "the walk to the gate changed the level")
				}
				continue
			}
			if errors.Is(err, ErrStuck) {
				if ok, uerr := n.exitUnstick(ctx, o, levelNo, g); ok {
					return nil
				} else if uerr != nil {
					return uerr
				}
			}
			if errors.Is(err, ErrTimeout) {
				if cur, oerr := n.observeWait(ctx); oerr == nil && cur.level == o.level && dist(cur.pos, g.at) < dist(o.pos, g.at)-timeoutProgress {
					continue
				}
			}
			return err
		}
		if n.pushThrough(ctx, g, levelNo) || g.unproven && n.lingerAtBorder(ctx, g, levelNo) {
			return arrived(o.level)
		}
		if n.farSide == levelNo {
			n.farSide = 0
			return fmt.Errorf("%w: level %d from %d", ErrFarSideDoor, levelNo, o.level)
		}
		if no := n.levelNow(); no != 0 && no != o.level && no != levelNo {
			return n.arrivedElsewhere(t, no, "the push at the gate took another exit")
		}
		if !g.border {
			if off, ok := n.stepOff(o, g.at); ok {
				n.log.Info("nav exit tile did not fire, stepping off and back", "tile", g.at, "off", off)
				_ = n.GoTo(ctx, off)
				if err := n.walk(ctx, func(*obs) (input.Point, float64, error) { return g.at, 1, nil }, walkOpts{}); err == nil || errors.Is(err, ErrStuck) {
					if n.pushThrough(ctx, g, levelNo) {
						return arrived(o.level)
					}
				}
			}
		}
		if !g.border && n.gateClicks(ctx, levelNo) {
			return arrived(o.level)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if g.border && n.pendingGate(ctx, n.w.Current(), levelNo) {
			continue
		}
		n.markBadGate(o.level, levelNo, g.at)
	}
	return fmt.Errorf("%w: walking out to level %d did not change the level", ErrNoExit, levelNo)
}
