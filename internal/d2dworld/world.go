// Package d2dworld builds the world nav needs (level rectangle, collision grid by subtile, exits, presets) from d2d
// control verbs instead of Game.exe memory. *World satisfies nav's unexported worldSource interface
// (Update, Current, Level) and is additive: nothing in the Game.exe path uses it. See docs/d2d-backend.md
// "Phase 3: world source status".
//
// Honesty rules: a cell the grid verb did not answer with '.' or '#' is unknown (Grid.Known false, which nav treats
// as not walkable). Any failing verb leaves the previous grid untouched or, on a first fetch, an empty one.
package d2dworld

import (
	"context"
	"d2lod-bot/internal/town"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dsrc"
	"d2lod-bot/internal/d2map"
)

// Verbs is the part of *d2dctl.Client the world source uses.
type Verbs interface {
	Level(ctx context.Context) (d2dctl.LevelInfo, error)
	Grid(ctx context.Context, n int) ([]string, error)
	Warps(ctx context.Context) (d2dctl.List[d2dctl.Warp], error)
	Presets(ctx context.Context) (d2dctl.List[d2dctl.Preset], error)
	NPCs(ctx context.Context) (d2dctl.List[d2dctl.NPC], error)
}

// OriginMode says how d2d cell coordinates relate to the absolute act subtiles of the Game.exe backend.
type OriginMode int

const (
	// OriginNone: cells are level-relative and used as they are (x_sub = floor(5*cell)). This matches
	// d2dsrc.Options{AddOrigin: false}, the default, and is what the spike shows (V: debug players == debug level
	// position, town 57x41 cells).
	OriginNone OriginMode = iota
	// OriginTiles: add 5*wx, 5*wy of "debug level" (the act-tile origin, 5 subtiles per tile). Use together with
	// d2dsrc.Options{AddOrigin: true}.
	OriginTiles
	// OriginSubtiles: add wx, wy as they are, if the origin turns out to be in subtiles (U).
	OriginSubtiles
)

// Options tune a World.
type Options struct {
	Origin OriginMode
	// MaxCells caps the grid cells (subtiles) of one level; 0 is 4096*4096, nav's maxFieldCells and the d2map.Grid cap.
	// A level rectangle (or a reply) larger than that yields no grid rather than a truncated one.
	MaxCells int
	// RefetchDist is how far (subtiles) the player may move from the spot of the last grid fetch before the grid is
	// fetched again (d2d lays rooms near the player, U); 0 is 60. Negative: never, only Refresh.
	RefetchDist int
	// MinRefetch is the least time between two grid fetches of one level; 0 is 2 s.
	MinRefetch time.Duration
	// Timeout bounds the verbs of one Update (0: 10 s); the LinkWait of an arrival comes on top of it. (V live, D2DEXIT:
	// when the bound covered the wait, the bot's 10 s default cut a 90 s LinkWait short and nav reported "no exit",
	// while d2dwalk, which set Timeout = LinkWait+30 s, crossed.)
	Timeout time.Duration
	// LinkWait is how long (wall time) an arrival in a level waits for d2d to link its neighbours, when some are still
	// pending. A lockstep game links them only while it is stepped (V live: 80 s of wall time with no step linked
	// nothing; a few hundred ticks did), so Sleep must advance the game (d2dwalk passes the Pacer's). 0: no wait; the
	// pending retries of Update look again later, and nav may give up on an exit before the neighbour exists.
	LinkWait time.Duration
	// LinkAbort, when set, is asked about once per poll of the wait; a non-empty answer ends the wait at once and is
	// logged (the bot passes a danger check, so a hero among hostiles gets back to its fight and safety loops instead
	// of idling; the pending retries of Update look again later).
	LinkAbort func() string
	// LinkIdle ends the wait when the neighbour list has not changed for this long (wall time); 0: only LinkWait ends it.
	LinkIdle time.Duration
	// LayoutRead reports whether the fork's read-only "debug levelmap" feeds the level's presets and room rows (knob
	// quests.layoutRead, ADR 0022); nil or false: today's behaviour, the verb is never sent.
	LayoutRead func() bool
	Now        func() time.Time                 // test seam (virtual or fake clock for MinRefetch)
	Logf       func(format string, args ...any) // arrival diagnostics (nil: silent)
	Sleep      func(time.Duration)              // LinkWait pause between polls (step the game here), nil: time.Sleep
}

const maxLinkTries = 20

// World is a nav.worldSource over one d2d socket. Not safe for concurrent use, like d2map.Tracker.
type World struct {
	layoutLogged        string // signature of the last levelmap diagnostic line
	objPresetsLogged    string // signature of the last levelmonsters objpresets diagnostic line
	objPresetsErrLogged string // signature of the last levelmonsters failure line
	doorsLogged         string // signature of the last debug doors diagnostic line
	doorsMissing        bool   // the engine answered "err" to debug doors: an older fork, not asked again
	v                   Verbs
	o                   Options
	levs                map[int]*lvl
	cur                 *lvl

	resetNext atomic.Bool // ResetNext: forget the levels at the start of the next update, on the reader's goroutine

	// Diagnostics for tools and tests.
	GridFetches     int
	LastLinked      []int  // levels the last neighbour list named (diagnostics)
	LinkPolls       int    // neighbour-list polls made while waiting on arrival (LinkWait)
	LinkEnd         string // why the last wait ended: linked, timeout, idle, canceled or the LinkAbort reason
	LastGridErr     error
	LastGridNote    string
	LastTriggerNote string
	LastBorderNote  string
}

type lvl struct {
	m         *d2map.LevelMap
	fetchedAt time.Time
	fetchedP  d2map.Point
	fetched   bool
	ox, oy    int      // origin in subtiles added to cell positions
	names     []string // preset names, parallel to m.Presets
	own       Placement
	unlinked  int           // abutting levels missing from the neighbour list (subset of pending)
	pending   int           // abutting levels d2d had not linked at the last fetch
	tries     int           // refetches spent waiting for them
	stamped   []d2map.Point // cells of unbuilt doors closed in the grid (stampUnbuiltDoors)
	raw       *d2map.Grid   // the engine's grid as it came, without the stamps; borders are read from it
	gridNew   bool          // raw changed at this fetch
}

// New wraps a verb source (usually *d2dctl.Client).
func New(v Verbs, o Options) *World {
	if o.MaxCells <= 0 {
		o.MaxCells = 4096 * 4096
	}
	if o.RefetchDist == 0 {
		o.RefetchDist = 60
	}
	if o.MinRefetch == 0 {
		o.MinRefetch = 2 * time.Second
	}
	if o.Timeout == 0 {
		o.Timeout = 10 * time.Second
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	return &World{v: v, o: o, levs: map[int]*lvl{}}
}

func (w *World) logf(f string, a ...any) {
	if w.o.Logf != nil {
		w.o.Logf(f, a...)
	}
}

// Current is the map of the player's level (nil before the first good Update).
func (w *World) Current() *d2map.LevelMap {
	if w.cur == nil {
		return nil
	}
	return w.cur.m
}

// Level returns the cached map of a level visited this game.
func (w *World) Level(no int) *d2map.LevelMap {
	if l := w.levs[no]; l != nil {
		return l.m
	}
	return nil
}

// Reset forgets every level (after a new game: d2d rebuilds levels per game).
func (w *World) Reset() { w.levs, w.cur = map[int]*lvl{}, nil }

// ResetNext is Reset for callers on another goroutine (the d2d restart hook runs in combat's chicken): the maps are
// swapped by the next update, so the reader never sees a half-replaced map. Without any reset after a restart the roam
// coverage of the old game said "everything visited", the planner started a fresh game, and so on: 71 restarts in a row
// (D2DLOOP r21, V live).
func (w *World) ResetNext() { w.resetNext.Store(true) }

// Sub converts a d2d cell position to absolute subtiles for the given origin mode and level origin.
func Sub(mode OriginMode, ox, oy int, cx, cy float64) d2map.Point {
	ax, ay := originSub(mode, ox, oy)
	return d2map.Point{X: ax + d2dctl.SubTile(cx), Y: ay + d2dctl.SubTile(cy)}
}

func originSub(mode OriginMode, ox, oy int) (int, int) {
	switch mode {
	case OriginTiles:
		return 5 * ox, 5 * oy
	case OriginSubtiles:
		return ox, oy
	}
	return 0, 0
}

// Update reads the level and player position; on a level change or when the player has moved far it refetches the
// grid, warps and presets. d2map.ErrNotInGame is returned when the level verb fails (menu, loading screen).
func (w *World) Update() (d2map.State, error) {
	ctx, cancel := w.ctx()
	defer cancel()
	return w.update(ctx, false)
}

// Refetch makes the next Update read the level again whatever the character's distance and the rate limit say. A door
// that was used changes collision cells without the character moving (card mapverify); nav calls it after using one.
func (w *World) Refetch() {
	if w.cur != nil {
		w.cur.fetched = false
	}
}

func (w *World) ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), w.o.Timeout+w.o.LinkWait)
}

// Refresh forces a refetch of the current level's grid and statics on the next call, ignoring the rate limit.
func (w *World) Refresh() (d2map.State, error) {
	ctx, cancel := w.ctx()
	defer cancel()
	return w.update(ctx, true)
}

func (w *World) update(ctx context.Context, force bool) (d2map.State, error) {
	if w.resetNext.Swap(false) {
		w.Reset()
	}
	li, err := w.v.Level(ctx)
	if err != nil || li.W <= 0 || li.H <= 0 || li.ID < 0 {
		if err == nil || !errors.Is(err, context.Canceled) {
			err = d2map.ErrNotInGame
		}
		return d2map.State{}, err
	}
	ox, oy := originSub(w.o.Origin, li.OriginX, li.OriginY)
	rect := d2map.Rect{X: ox, Y: oy, W: 5 * li.W, H: 5 * li.H}
	pos := Sub(w.o.Origin, li.OriginX, li.OriginY, li.X, li.Y)
	st := d2map.State{Pos: pos, LevelNo: li.ID, Act: d2dsrc.ActOf(li.ID)}

	l := w.levs[li.ID]
	if l == nil {
		l = &lvl{m: &d2map.LevelMap{No: li.ID, Rect: rect, Grid: d2map.NewGrid()}}
		w.levs[li.ID] = l
	}
	l.m.Rect, l.ox, l.oy = rect, ox, oy
	l.m.Origin = d2map.Point{} // coordinates are level-relative unless an origin mode adds the origin
	if w.o.Origin == OriginNone {
		l.m.Origin = d2map.Point{X: 5 * li.OriginX, Y: 5 * li.OriginY} // V live (fixwp): debug level 40 gives 1000 1000, known waypoint 5069,5084
	}
	if w.cur != l {
		// Level change: the rooms of a level are laid when the player arrives, so whatever was fetched on an earlier
		// visit may be stale; fetch again at once.
		st.LevelChanged = true
		w.cur = l
		force = true
	}
	if force || w.due(l, pos) {
		l.own = Placement{Level: li.ID, X: li.OriginX, Y: li.OriginY, W: li.W, H: li.H}
		st.NewRooms = w.fetch(ctx, l, rect, pos)
		if st.LevelChanged {
			w.logf("d2dworld: arrived in level %d: %s (pending %d, linkwait %v, known %d of %d cells)", li.ID, w.LastBorderNote, l.pending, w.o.LinkWait, l.m.Grid.KnownCount(), rect.W*rect.H)
			var ex []string
			for _, e := range l.m.Exits {
				ex = append(ex, fmt.Sprintf("->%d@%d,%d", e.Dest, e.Pos.X, e.Pos.Y))
			}
			w.logf("d2dworld: level %d rect %+v exits %v", li.ID, rect, ex)
		}
		if st.LevelChanged && l.pending > 0 && w.o.LinkWait > 0 {
			t0 := time.Now()
			w.waitLinked(ctx, l)
			w.logf("d2dworld: link wait over after %v, %d polls: %s (pending %d, linked %v, ended by %s)", time.Since(t0).Round(time.Millisecond), w.LinkPolls, w.LastBorderNote, l.pending, w.LastLinked, w.LinkEnd)
		}
	}
	return st, nil
}

// waitLinked polls the neighbour list in wall time until every abutting level is linked and its border is readable,
// or LinkWait has passed. A newly linked neighbour changes OUR grid too (V live: its edge strip was '#' in the grid
// fetched on arrival and open after the link), so every change of the list refetches the level.
func (w *World) waitLinked(ctx context.Context, l *lvl) {
	sleep := w.o.Sleep
	if sleep == nil {
		sleep = time.Sleep
	}
	start := time.Now()
	end := start.Add(w.o.LinkWait)
	lastChange := start
	stale := false // the list changed and the level was not refetched yet
	w.LinkEnd = "timeout"
	for time.Now().Before(end) && ctx.Err() == nil {
		if l.pending == 0 || (l.unlinked == 0 && !stale) {
			w.LinkEnd = "linked"
			return // done, or everything is linked and a refetch after the last link still shows closed walls
		}
		if w.o.LinkIdle > 0 && time.Since(lastChange) >= w.o.LinkIdle {
			w.LinkEnd = "idle"
			return
		}
		if w.o.LinkAbort != nil {
			if why := w.o.LinkAbort(); why != "" {
				w.LinkEnd = why
				return
			}
		}
		sleep(500 * time.Millisecond)
		w.LinkPolls++
		before := len(w.LastLinked)
		w.borders(ctx, l)
		if len(w.LastLinked) != before {
			stale = true
			lastChange = time.Now()
		}
		if stale && l.unlinked == 0 || stale && w.LinkPolls%20 == 0 {
			w.fetch(ctx, l, l.m.Rect, l.fetchedP)
			stale = false
		}
	}
	if ctx.Err() != nil {
		w.LinkEnd = "canceled"
	}
}

func (w *World) due(l *lvl, pos d2map.Point) bool {
	if !l.fetched {
		return true
	}
	if l.pending > 0 && l.tries < maxLinkTries && w.o.Now().Sub(l.fetchedAt) >= w.o.MinRefetch {
		l.tries++ // a neighbour level was still being built: look again soon, not only after moving
		return true
	}
	if w.o.RefetchDist < 0 || w.o.Now().Sub(l.fetchedAt) < w.o.MinRefetch {
		return false
	}
	return math.Hypot(float64(pos.X-l.fetchedP.X), float64(pos.Y-l.fetchedP.Y)) >= float64(w.o.RefetchDist)
}

// fetch loads grid, warps and presets of l. It returns the number of newly known cells, and keeps old data on errors.
func (w *World) fetch(ctx context.Context, l *lvl, rect d2map.Rect, pos d2map.Point) int {
	l.fetchedAt, l.fetchedP, l.fetched = w.o.Now(), pos, true
	before := l.m.Grid.KnownCount()
	if rows, err := w.v.Grid(ctx, 5); err != nil {
		w.LastGridErr, w.LastGridNote = err, "grid verb failed"
	} else {
		w.GridFetches++
		captureGrid(rect, pos, rows)
		w.LastGridErr = nil
		ng := d2map.NewGrid()
		w.LastGridNote = mergeRows(ng, rect, rows, w.o.MaxCells)
		// nav keys its cached planner field on the Grid pointer and KnownCount only (nav.go fieldFor), so a
		// refetch that changes cells (a door, a relaid room) must hand out a new Grid; an identical one keeps the old.
		if ng.KnownCount() > 0 && (l.raw == nil || !sameGrid(l.raw, ng)) {
			l.raw, l.m.Grid, l.gridNew = ng, ng, true
			l.stamped = nil
		}
	}
	w.borders(ctx, l)
	sub := func(x, y float64) d2map.Point {
		return d2map.Point{X: l.ox + d2dctl.SubTile(x), Y: l.oy + d2dctl.SubTile(y)}
	}
	if ws, err := w.v.Warps(ctx); err == nil {
		l.m.Exits = nil
		for _, x := range ws.Items {
			e := d2map.Exit{Dest: x.To, Pos: sub(x.X, x.Y)}
			if x.HasClick {
				e.Click, e.HasClick = sub(x.ClickX, x.ClickY), true
			}
			l.m.Exits = append(l.m.Exits, e)
		}
	}
	w.mergeTriggers(ctx, l)
	if ps, err := w.v.Presets(ctx); err == nil {
		l.m.Presets, l.names = nil, nil
		var capLines []string
		for _, p := range ps.Items {
			capLines = append(capLines, fmt.Sprintf("%d %s %v %v", p.ObjectID, p.Name, p.X, p.Y))
			l.m.Presets = append(l.m.Presets, d2map.Preset{Kind: d2map.PresetObject, ID: p.ObjectID, Pos: sub(p.X, p.Y)})
			l.names = append(l.names, p.Name)
		}
		capturePresets(capLines)
		l.m.RoomRows = nil
		for _, r := range d2dctl.Rooms(ps.Reply) {
			l.m.RoomRows = append(l.m.RoomRows, d2map.RoomRow{Type: r.Type, Pos: sub(r.X+0.5, r.Y+0.5)})
		}
	}
	w.mergeLayout(ctx, l, sub)
	w.mergeMonsterPresets(ctx, l, sub)
	w.mergeDoors(ctx, l, sub)
	w.stampUnbuiltDoors(l)
	return max(0, l.m.Grid.KnownCount()-before)
}

// borders fills LevelMap.Adjacent from the act layout (fork verbs, see Layouter).
func (w *World) borders(ctx context.Context, l *lvl) {
	lay, ok := w.v.(Layouter)
	if !ok {
		return
	}
	places, err := lay.Layout(ctx)
	if err != nil || len(places) == 0 {
		w.LastBorderNote = "no layout verb: no outdoor borders"
		return
	}
	var linked map[int]bool
	var near []Near
	if nr, err := lay.Nearby(ctx); err == nil {
		near = nr
		linked = map[int]bool{}
		for _, n := range near {
			linked[n.Level] = true
		}
	}
	var across func(side, sx, sy int) bool
	if p, ok := w.v.(prober); ok && linked != nil {
		across = func(side, sx, sy int) bool {
			// d2d's grid is a tile larger than the layout (V live), so look past the grid's own edge, where only the
			// neighbour's collision can answer.
			px, py := sx, sy
			switch side {
			case 0:
				py = l.m.Rect.Bottom()
			case 1:
				px = l.m.Rect.X - 1
			case 2:
				py = l.m.Rect.Y - 1
			default:
				px = l.m.Rect.Right()
			}
			c, err := p.Blocked(ctx, (float64(px-l.ox)+0.5)/5, (float64(py-l.oy)+0.5)/5)
			return err == nil && !c // an error is closed, never open
		}
	}
	own := l.own
	for _, p := range places {
		if p.Level == own.Level {
			own.W, own.H = p.W, p.H // the layout's size, not the grid's
		}
	}
	places = placeLinked(own, places, near)
	lr := d2map.Rect{X: l.m.Rect.X, Y: l.m.Rect.Y, W: 5 * own.W, H: 5 * own.H}
	rawGrid := l.m.Grid
	if l.raw != nil {
		rawGrid = l.raw // the stamps of unbuilt doors must not hide a contact d2d proved
	}
	adj, unproven, pending, unlinked, notes, closed := adjacentClosed(own, lr, places, linked, rawGrid, across)
	l.m.BorderNote = strings.Join(notes, "; ")
	l.m.Adjacent, l.pending, l.unlinked = keepBorders(l.m.Adjacent, adj), pending, unlinked
	l.m.Pending, l.m.Unproven, l.m.ClosedAcross = pending, unproven, closed
	if l.pending == 0 {
		l.tries = 0
	}
	w.LastLinked = w.LastLinked[:0]
	for n := range linked {
		w.LastLinked = append(w.LastLinked, n)
	}
	sort.Ints(w.LastLinked)
	w.LastBorderNote = fmt.Sprintf("%d adjacent entries, %d levels not linked yet", len(l.m.Adjacent), l.pending)
}

// keepBorders carries over the contacts of a neighbour that the new probe round found nothing for. A border is
// layout geometry and never closes again; a later round can still lose it (d2d drops the neighbour from its linked
// list, or one "debug blocked" probe errors and counts as closed). Replacing the list then left the Blood Moor
// without its town gate for the rest of the visit: "nav: no exit to that level: level 1 from 2" (Gate 1 ms1 seed 17,
// 193 times; the reason a round came back empty is U, the replacement is V by TestBordersSurviveAnEmptyProbeRound).
func keepBorders(old, fresh []d2map.Adjacent) []d2map.Adjacent {
	have := map[int]bool{}
	for _, a := range fresh {
		have[a.LevelNo] = true
	}
	for _, a := range old {
		if !have[a.LevelNo] {
			fresh = append(fresh, a)
		}
	}
	return fresh
}

func sameGrid(a, b *d2map.Grid) bool {
	if a.KnownCount() != b.KnownCount() || a.KnownCount() == 0 {
		return false
	}
	r := a.Bounds()
	if r != b.Bounds() {
		return false
	}
	for y := r.Y; y < r.Bottom(); y++ {
		for x := r.X; x < r.Right(); x++ {
			fa, oa := a.Flags(x, y)
			fb, ob := b.Flags(x, y)
			if fa != fb || oa != ob {
				return false
			}
		}
	}
	return true
}

// mergeRows writes the '.'/'#' rows into g with row 0 / column 0 at the level rectangle's corner. Other characters
// leave the cell unknown. It refuses oversized replies and returns a short note for diagnostics.
func mergeRows(g *d2map.Grid, rect d2map.Rect, rows []string, maxCells int) string {
	width := 0
	for _, r := range rows {
		width = max(width, len(r))
	}
	if len(rows) == 0 || width == 0 {
		return "empty grid reply"
	}
	if int64(len(rows))*int64(width) > int64(maxCells) {
		return "grid reply over the cell cap, ignored"
	}
	note := ""
	if width != rect.W || len(rows) != rect.H {
		note = "grid size differs from the level rectangle (origin or scale U)"
	}
	for y, row := range rows {
		for x := 0; x < len(row); {
			if row[x] != '.' && row[x] != '#' {
				x++
				continue
			}
			x0 := x
			var cells []uint16
			for ; x < len(row) && (row[x] == '.' || row[x] == '#'); x++ {
				c := uint16(0)
				if row[x] == '#' {
					c = d2map.BlockWalk
				}
				cells = append(cells, c)
			}
			g.SetBlock(d2map.Rect{X: rect.X + x0, Y: rect.Y + y, W: len(cells), H: 1}, cells)
		}
	}
	return note
}

// Notes is a one-line account of what the last border read saw (for the nav failure dump, card navsweep).
func (w *World) Notes() string {
	return fmt.Sprintf("border %q grid %q linked %v link-end %q", w.LastBorderNote, w.LastGridNote, w.LastLinked, w.LinkEnd)
}

// Doors lists the preset positions of the level whose name says door (U: d2d names; a closed door is probably
// blocked in the grid until it is opened).
func (w *World) Doors(no int) []d2map.Point { return w.byName(no, "door") }

// Waypoints lists waypoint positions by object id (d2map.IsWaypointObject) or by name.
func (w *World) Waypoints(no int) []d2map.Point {
	l := w.levs[no]
	if l == nil {
		return nil
	}
	var out []d2map.Point
	for i, p := range l.m.Presets {
		if d2map.IsWaypointObject(p.ID) || strings.Contains(strings.ToLower(l.names[i]), "waypoint") {
			out = append(out, p.Pos)
		}
	}
	return out
}

func (w *World) byName(no int, sub string) []d2map.Point {
	l := w.levs[no]
	if l == nil {
		return nil
	}
	var out []d2map.Point
	for i, p := range l.m.Presets {
		if strings.Contains(strings.ToLower(l.names[i]), sub) {
			out = append(out, p.Pos)
		}
	}
	return out
}

// NPC is a town NPC in absolute subtiles.
type NPC struct {
	Name  string
	Index int // for cmd interact
	Pos   d2map.Point
}

// NPCs asks d2d for the NPCs in view now (positions converted like everything else).
func (w *World) NPCs(ctx context.Context) ([]NPC, error) {
	if w.cur == nil {
		return nil, d2map.ErrNotInGame
	}
	r, err := w.v.NPCs(ctx)
	if err != nil {
		return nil, err
	}
	var out []NPC
	for _, n := range r.Items {
		out = append(out, NPC{n.Name, n.Index, d2map.Point{X: w.cur.ox + d2dctl.SubTile(n.CellX), Y: w.cur.oy + d2dctl.SubTile(n.CellY)}})
	}
	return out, nil
}

// ASCII renders the level grid for manual checks: '.' walkable, '#' blocked, ' ' unknown, 'E' exit, 'W' waypoint (by object id),
// 'D' door, '@' not drawn. One character per step subtiles so that at most maxW x maxH characters come out.
func ASCII(lm *d2map.LevelMap, maxW, maxH int) string {
	r := lm.Rect
	if r.Empty() || maxW <= 0 || maxH <= 0 {
		return ""
	}
	step := max((r.W+maxW-1)/maxW, (r.H+maxH-1)/maxH, 1)
	cols, rows := (r.W+step-1)/step, (r.H+step-1)/step
	buf := make([][]byte, rows)
	for y := range buf {
		buf[y] = make([]byte, cols)
		for x := range buf[y] {
			ch := byte(' ')
			for dy := 0; dy < step; dy++ {
				for dx := 0; dx < step; dx++ {
					px, py := r.X+x*step+dx, r.Y+y*step+dy
					if lm.Grid.Walkable(px, py) {
						ch = '.'
					} else if lm.Grid.Known(px, py) && ch != '.' {
						ch = '#'
					}
				}
			}
			buf[y][x] = ch
		}
	}
	mark := func(p d2map.Point, ch byte) {
		if r.Contains(p.X, p.Y) {
			buf[(p.Y-r.Y)/step][(p.X-r.X)/step] = ch
		}
	}
	for _, p := range lm.Presets {
		switch {
		case d2map.IsWaypointObject(p.ID):
			mark(p.Pos, 'W')
		}
	}
	for _, e := range lm.Exits {
		mark(e.Pos, 'E')
	}
	var sb strings.Builder
	for _, row := range buf {
		sb.Write(row)
		sb.WriteByte('\n')
	}
	return sb.String()
}

// FullyKnown tells nav the level maps arrive whole (`debug level`/layout), so there is nothing to reveal by
// exploring and clearing has to roam instead (nav.roam).
func (w *World) FullyKnown() bool { return true }

// LevelMapper is the optional part of a Verbs that has the fork's "debug levelmap" (read-only room layout and objects
// of the current level). Stock d2d, or an "err" reply, leaves the world as it was.
type LevelMapper interface {
	LevelMap(ctx context.Context) (*d2dctl.LevelMap, error)
}

// layoutNear is how close (cells) a layout object must be to a listed preset of the same class to count as the same.
const layoutNear = 4 // in subtiles (0.8 cell)

// mergeLayout adds what "debug levelmap" knows and "debug presets" does not yet (objects of rooms not built, preset
// rooms) to the level's presets and room rows. Only with Options.LayoutRead on; any error leaves the level as fetched.
func (w *World) mergeLayout(ctx context.Context, l *lvl, sub func(x, y float64) d2map.Point) {
	if w.o.LayoutRead == nil || !w.o.LayoutRead() {
		return
	}
	lm, ok := w.v.(LevelMapper)
	if !ok {
		return
	}
	doc, err := lm.LevelMap(ctx)
	if err != nil || doc == nil || doc.Level != l.own.Level {
		return
	}
	var wps, listed []string
	for _, o := range doc.Objects {
		if o.Kind == "waypoint" {
			wps = append(wps, fmt.Sprintf("%d@%.0f,%.0f", o.Class, o.X, o.Y))
		}
		if len(listed) < 24 {
			listed = append(listed, fmt.Sprintf("%d:%s", o.Class, o.Kind))
		}
	}
	var presetRooms []string
	for _, r := range doc.Rooms {
		if r.Preset {
			presetRooms = append(presetRooms, fmt.Sprintf("%d@%d,%d", r.Def, r.X, r.Y))
		}
	}
	if sig := fmt.Sprint(doc.Level, len(doc.Objects), len(wps)); sig != w.layoutLogged {
		w.layoutLogged = sig // diagnostics only on change: the verb is read at every fetch
		w.logf("d2dworld: levelmap level %d: %d objects, %d rooms, waypoints %v, preset rooms %v, first %v", doc.Level, len(doc.Objects), len(doc.Rooms), wps, presetRooms, listed)
	}
	for _, o := range doc.Objects {
		if o.Class == 0 {
			continue
		}
		at := sub(o.X, o.Y)
		known := false
		for _, p := range l.m.Presets {
			if p.ID == o.Class && at.X-p.Pos.X <= layoutNear && p.Pos.X-at.X <= layoutNear && at.Y-p.Pos.Y <= layoutNear && p.Pos.Y-at.Y <= layoutNear {
				known = true
				break
			}
		}
		if !known {
			l.m.Presets = append(l.m.Presets, d2map.Preset{Kind: d2map.PresetObject, ID: o.Class, Pos: at, Waypoint: o.Kind == "waypoint"})
			l.names = append(l.names, o.Name)
		}
	}
	for _, r := range doc.Rooms {
		if !r.Preset || r.Def < 0 {
			continue
		}
		pos := sub(float64(r.X+r.W/2)+0.5, float64(r.Y+r.H/2)+0.5)
		known := false
		for _, row := range l.m.RoomRows {
			if row.Type == r.Def && row.Pos == pos {
				known = true
				break
			}
		}
		if !known {
			l.m.RoomRows = append(l.m.RoomRows, d2map.RoomRow{Type: r.Def, Pos: pos})
		}
	}
}

// LevelMonsterer is the optional part of a Verbs that has the fork's "debug levelmonsters" (read-only: the level's
// monster presets, a superunique's spawn point among them, and the monsters made so far).
type LevelMonsterer interface {
	LevelMonsters(ctx context.Context) (*d2dctl.LevelMonsters, error)
}

// mergeMonsterPresets adds the level's superunique spawn points ("debug levelmonsters" presets, known from the level's
// build although her room is not up and she is not made yet) as NPC presets with their name, the way `debug presets`
// does not list them. Only with Options.LayoutRead on; any error or a missing verb leaves the level as fetched.
func (w *World) mergeMonsterPresets(ctx context.Context, l *lvl, sub func(x, y float64) d2map.Point) {
	if w.o.LayoutRead == nil || !w.o.LayoutRead() {
		return
	}
	lm, ok := w.v.(LevelMonsterer)
	if !ok {
		return
	}
	doc, err := lm.LevelMonsters(ctx)
	if err != nil {
		// not silent: a reply over the channel's line limit (V lab, Kurast Docktown at arrival after a walk through the level
		// list: "d2dctl: line too long") drops the door presets, the key objects and the town NPC presets at once
		if sig := fmt.Sprint(l.own.Level, err); sig != w.objPresetsErrLogged {
			w.objPresetsErrLogged = sig
			w.logf("d2dworld: levelmonsters level %d unusable: %v", l.own.Level, err)
		}
		return
	}
	if doc == nil || doc.Level != l.own.Level {
		return
	}
	if sig := fmt.Sprint(doc.Level, len(doc.ObjPresets)); sig != w.objPresetsLogged {
		w.objPresetsLogged = sig // diagnostics only on change: the verb is read at every fetch
		var wps []string
		for _, o := range doc.ObjPresets {
			if o.Kind == "waypoint" || o.Kind == "tree" || o.Kind == "cage" {
				wps = append(wps, fmt.Sprintf("%s:%d@%.1f,%.1f built=%v", o.Kind, o.Class, o.X, o.Y, o.Built))
			}
		}
		w.logf("d2dworld: levelmonsters level %d: %d object presets, key objects %v", doc.Level, len(doc.ObjPresets), wps)
	}
	w.mergeObjectPresets(l, doc.ObjPresets, sub)
	// A town's NPCs are monster presets too; their rooms are not up on arrival (Kurast Docktown: 9 of 48), so the unit
	// table lacks them while the preset position is known (docs/probes/town-npc-presets-2026-12-04.md).
	for _, np := range town.NPCPresets(doc.Level, doc.Presets, sub) {
		if !w.hasNPCPreset(l, np) {
			l.m.Presets = append(l.m.Presets, np)
			l.names = append(l.names, np.Name)
		}
	}
	for _, p := range doc.Presets {
		if p.Kind != "superunique" {
			continue
		}
		at := sub(p.X, p.Y)
		known := false
		for _, q := range l.m.Presets {
			if q.Kind == d2map.PresetNPC && q.ID == p.ID && at.X-q.Pos.X <= layoutNear && q.Pos.X-at.X <= layoutNear && at.Y-q.Pos.Y <= layoutNear && q.Pos.Y-at.Y <= layoutNear {
				known = true
				break
			}
		}
		if !known {
			l.m.Presets = append(l.m.Presets, d2map.Preset{Kind: d2map.PresetNPC, ID: p.ID, Pos: at, Name: p.Name})
			l.names = append(l.names, p.Name)
		}
	}
}

// maxObjectClass is the last objects.txt Id the fork's objpresets names; above it a preset is a random shrine or chest.
const maxObjectClass = 573

// mergeObjectPresets adds the level's object presets of rooms not built yet ("debug levelmonsters" objpresets, the DS1
// data of ALL rooms: a waypoint, the Tree, the Stones, the cage) as object presets, so the nav walks straight there
// instead of exploring until the room is built. An object the level already lists (same class within layoutNear) is
// not doubled; a random shrine or chest (class above objects.txt) is skipped. A door keeps the engine's room index and
// built flag (card navbot): the planner needs to know which doors will appear on approach, and the engine sends them
// for every room, up or not.
func (w *World) mergeObjectPresets(l *lvl, objs []d2dctl.ObjectPreset, sub func(x, y float64) d2map.Point) {
	l.m.Doors = l.m.Doors[:0]
	for _, o := range objs {
		if o.Class <= 0 || o.Class > maxObjectClass {
			continue
		}
		at := sub(o.X, o.Y)
		if o.Kind == "door" {
			l.m.Doors = append(l.m.Doors, d2map.Door{Class: o.Class, Pos: at, Room: o.Room, Built: o.Built})
		}
		known := false
		for _, p := range l.m.Presets {
			if p.Kind == d2map.PresetObject && p.ID == o.Class && at.X-p.Pos.X <= layoutNear && p.Pos.X-at.X <= layoutNear && at.Y-p.Pos.Y <= layoutNear && p.Pos.Y-at.Y <= layoutNear {
				known = true
				break
			}
		}
		if !known {
			l.m.Presets = append(l.m.Presets, d2map.Preset{Kind: d2map.PresetObject, ID: o.Class, Pos: at, Waypoint: o.Kind == "waypoint"})
			l.names = append(l.names, o.Name)
		}
	}
}

// doorHalf is the half extent, in subtiles, of the cells a closed door stamps at its position: 3 x 3, the width of the
// gaps in the recorded walls (V: the doors of seed 207 level 27 at (0,140), (80,140) and (200,140) stand in gaps of
// rows 139..141). The engine's own footprint is the object's size, centred (fork source, U for the exact rectangle).
const doorHalf = 1

// stampUnbuiltDoors closes, in the grid the planner gets, the cells of every door whose room is not up. The engine stamps
// a door's footprint only when its room comes into play, so until the hero is near the gap reads open and the plan walks
// straight through a door that will be shut on approach (V: seed 207, the Outer Cloister's west door). The engine's own
// grid stays in raw (the borders read it, so a contact d2d proved stays proven); the planner's Grid is replaced only when
// the raw grid or the set of stamped cells changes (nav keys its planner field on the pointer).
func (w *World) stampUnbuiltDoors(l *lvl) {
	if l.raw == nil {
		return
	}
	var cells []d2map.Point
	for _, p := range l.m.Doors {
		if p.Built || (p.Verb && !p.Shut()) {
			continue
		}
		doorCells(p, func(x, y int) {
			if l.raw.Walkable(x, y) {
				cells = append(cells, d2map.Point{X: x, Y: y})
			}
		})
	}
	changed := l.gridNew || len(cells) != len(l.stamped)
	for i := 0; !changed && i < len(cells); i++ {
		changed = cells[i] != l.stamped[i]
	}
	l.gridNew = false
	if !changed {
		return
	}
	l.stamped = cells
	if len(cells) == 0 {
		l.m.Grid = l.raw
		return
	}
	g := l.raw.Clone()
	applyStamps(g, cells)
	l.m.Grid = g
}

// applyStamps marks cells blocked (cells the grid does not know stay unknown).
func applyStamps(g *d2map.Grid, cells []d2map.Point) {
	for _, c := range cells {
		if f, ok := g.Flags(c.X, c.Y); ok {
			g.SetBlock(d2map.Rect{X: c.X, Y: c.Y, W: 1, H: 1}, []uint16{f | d2map.BlockWalk})
		}
	}
}

// WarpTriggerer is the optional part of a Verbs that has the fork's "debug warptriggers".
type WarpTriggerer interface {
	WarpTriggers(ctx context.Context) (*d2dctl.WarpTriggers, error)
}

// mergeTriggers gives the level's exits their trigger areas; warp i of the verb is
// exit i of "debug warps" (checked by destination); any error, a missing verb or a mismatch leaves the exits as fetched.
func (w *World) mergeTriggers(ctx context.Context, l *lvl) {
	tv, ok := w.v.(WarpTriggerer)
	if !ok {
		return
	}
	doc, err := tv.WarpTriggers(ctx)
	if err != nil || doc.Level != l.m.No || len(doc.Warps) != len(l.m.Exits) {
		w.LastTriggerNote = fmt.Sprintf("warptriggers unusable (%v)", err)
		return
	}
	runs := func(in []d2dctl.Run) []d2map.TriggerRun {
		out := make([]d2map.TriggerRun, len(in))
		for i, r := range in {
			out[i] = d2map.TriggerRun{Y: l.oy + r[0], X0: l.ox + r[1], X1: l.ox + r[2]}
		}
		return out
	}
	for i, t := range doc.Warps {
		if t.Index != i || t.To != l.m.Exits[i].Dest {
			w.LastTriggerNote = fmt.Sprintf("warptriggers warp %d does not match the exit list", i)
			return
		}
	}
	for i, t := range doc.Warps {
		l.m.Exits[i].Trigger = &d2map.Trigger{Click: runs(t.Click), Reach: runs(t.Reach), Truncated: t.Truncated}
		if t.Exact != nil { // the click point of a 0 x 0 Select box: the push and the mouth gate use it like a backend click cell
			l.m.Exits[i].Exact, l.m.Exits[i].HasExact = *t.Exact, true
			l.m.Exits[i].Click, l.m.Exits[i].HasClick = d2map.Point{X: l.ox + d2dctl.SubTile(t.Exact[0]), Y: l.oy + d2dctl.SubTile(t.Exact[1])}, true
		}
	}
	w.LastTriggerNote = fmt.Sprintf("warptriggers: %d areas", len(doc.Warps))
}

// RawProbe sends read-only debug verbs to d2d and returns the raw replies, for the nav failure dump (card navsweep2,
// diagnostics only: it changes nothing in the game). Keys are the verb lines; "blocked x y" lines probe the cells
// around the hero at a quarter cell, so a replay can compare d2d's own answer with the grid the bot holds.
func (w *World) RawProbe(ctx context.Context, px, py float64, span float64) map[string]string {
	type doer interface {
		Do(ctx context.Context, line string) (*d2dctl.Reply, error)
	}
	d, ok := w.v.(doer)
	if !ok {
		return nil
	}
	out := map[string]string{}
	ask := func(line string) {
		r, err := d.Do(ctx, line)
		if err != nil {
			out[line] = "err " + err.Error()
			return
		}
		out[line] = strings.Join(r.Lines, "\n") + "\nok " + r.Rest
	}
	for _, l := range []string{"debug level", "debug nearby", "debug warps", "debug players", "debug layout", "debug grid 5"} {
		ask(l)
	}
	for y := py - span; y <= py+span; y += 0.25 {
		for x := px - span; x <= px+span; x += 0.25 {
			ask(fmt.Sprintf("debug blocked %.2f %.2f", x, y))
		}
	}
	return out
}

// hasNPCPreset reports whether the level already lists an NPC preset of that class within layoutNear.
func (w *World) hasNPCPreset(l *lvl, np d2map.Preset) bool {
	for _, q := range l.m.Presets {
		if q.Kind == d2map.PresetNPC && q.ID == np.ID && np.Pos.X-q.Pos.X <= layoutNear && q.Pos.X-np.Pos.X <= layoutNear && np.Pos.Y-q.Pos.Y <= layoutNear && q.Pos.Y-np.Pos.Y <= layoutNear {
			return true
		}
	}
	return false
}
