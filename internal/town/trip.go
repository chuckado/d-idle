package town

import (
	"context"
	"errors"
	"fmt"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/resource"
)

// waitArea waits until the player stands in level (any level when level < 0 and the area is a town).
// Loading screens read as "not in game" and are simply waited through.
func (t *Town) waitArea(ctx context.Context, level int, timeout time.Duration) (*d2.Snapshot, error) {
	return t.waitAreaFrom(ctx, level, timeout, false)
}

// waitAreaFrom is waitArea; fromTown says the wait starts in town, so standing in any other field level means the way led
// elsewhere and the wait ends with ErrWrongLevel.
func (t *Town) waitAreaFrom(ctx context.Context, level int, timeout time.Duration, wantsFromTown bool) (*d2.Snapshot, error) {
	deadline := t.e.Clock.Now().Add(timeout)
	for {
		s, err := t.h.Snap()
		if err != nil {
			return nil, err
		}
		if s.State == d2.StateInGame && s.Player != nil {
			if level >= 0 && s.Player.Area == level || level < 0 && data.IsTown(s.Player.Area) {
				return s, nil
			}
			// Left town for another field level than wanted (a portal leads where it was read): waiting out the timeout there
			// cost a hero its life in a crowd (V live 2026-11-24 20:33Z, 11 s in Catacombs 4).
			if level >= 0 && wantsFromTown && !data.IsTown(s.Player.Area) {
				return s, fmt.Errorf("%w: wanted %d, in %d", ErrWrongLevel, level, s.Player.Area)
			}
		}
		if !t.e.Clock.Now().Before(deadline) {
			return s, fmt.Errorf("town: area %d not reached within %v", level, timeout)
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		t.e.Clock.Sleep(100 * time.Millisecond)
	}
}

// tpTool finds a town portal scroll or a tome with scrolls in the pack.
func (t *Town) tpTool(s *d2.Snapshot) (d2.Unit, bool) {
	var tome d2.Unit
	have := false
	for _, u := range s.Inventory.Container(d2.ContInventory) {
		switch b := t.base(u); {
		case b == nil:
		case b.Code == "tsc":
			return u, true
		case b.Code == "tbk" && t.qty(u) > 0:
			tome, have = u, true
		}
	}
	return tome, have
}

// ToTown returns to the act's town: a town portal scroll (right-click it in the open pack, then click the
// portal that appears), unless already in town. UNVERIFIED live: needs a field area, outside this agent's
// live scope (docs/town.md). The Mover is the fallback only for walking to a portal that is not on screen.
func (t *Town) ToTown(ctx context.Context) error {
	s, err := t.current()
	if err != nil {
		return err
	}
	if data.IsTown(s.Player.Area) {
		return nil
	}
	var last error = ErrNoPortal
	cast := false
	t.castCancelled.Store(false)
	// A portal that is already open nearby (the one we came out of, or the last try's) is free: enter it instead of
	// reading a scroll. A new cast only replaces it with the same kind of portal (one pair per player), so a failed
	// entry is retried on it and never paid for with another scroll (drill D2.t: all 3 scrolls were spent so).
	for try := 0; try < 3; try++ {
		portal, open := t.openNear(ctx)
		if !open {
			var err error
			if portal, err = t.openPortal(ctx); err != nil {
				if errors.Is(err, ErrNoPortal) {
					t.NotePortalEmpty()
					return t.walkToTown(ctx, s, err)
				}
				last = err
				if errors.Is(err, ErrPortalCancelled) {
					t.castCancelled.Store(true) // the context is dead: the caller retries (bot.portalretry.go), not this loop
					return err
				}
				continue
			}
			cast = true
		}
		if err := t.enterPortal(ctx, portal); err != nil {
			last = err
			continue
		}
		cur, werr := t.waitArea(ctx, -1, 15*time.Second) // never overwrite s: a failed wait returns a nil snapshot and walkToTown needs the field one
		if werr != nil {
			last = werr
			continue
		}
		t.arrived = t.e.Clock.Now()
		t.portalFrom = s.Player.Area // the standing town portal now leads back to where this one was entered
		t.portalEmpty, t.emptyStreak = false, 0
		if open {
			t.e.Log.Info("arrived in town through an open portal", "area", cur.Player.Area)
		} else {
			t.e.Log.Info("arrived in town", "area", cur.Player.Area)
		}
		return nil
	}
	if !cast {
		// Only an open portal was tried and it never took us: walk or take the waypoint as with no scroll.
		t.e.Log.Warn("open portal did not lead to town", "err", last)
		return t.walkToTown(ctx, s, fmt.Errorf("%w (open portal: %v)", ErrNoPortal, last))
	}
	return last
}

// TakePortalCancelled reports (and clears) that the last ToTown ended because its portal cast was cancelled before the
// click. A step that returns only the guard's cause loses the error; the bot reads this instead.
func (t *Town) TakePortalCancelled() bool { return t.castCancelled.Swap(false) }

// NoteCastCancelled lets a wrapper that cast the portal itself (the d2d adapter) say its cast was cancelled before the
// click and the walk home did not follow either.
func (t *Town) NoteCastCancelled() { t.castCancelled.Store(true) }

// openNear returns a town portal object within PortalReuseDist of the player.
func (t *Town) openNear(ctx context.Context) (d2.Unit, bool) {
	if err := ctx.Err(); err != nil {
		return d2.Unit{}, false
	}
	s, err := t.current()
	if err != nil || s.Player == nil {
		return d2.Unit{}, false
	}
	p, ok := findObject(s, ObjPortal)
	return p, ok && dist(p.X, p.Y, s.Player.X, s.Player.Y) <= float64(t.tune().PortalReuseDist)
}

// townNeighbour maps the first field area of an act to its town: a character there with no scroll can simply walk
// back (Blood Moor to the Rogue Encampment, VERIFIED LIVE for the opposite direction by BackToField's exit fallback).
// Anywhere farther the walk is not attempted: nav would explore for exits.
var townNeighbour = map[int]int{2: 1}

// hopToNeighbour is the walk chain for fields that border Blood Moor (nav/route.go: Den of Evil is a dead end off
// Blood Moor, Cold Plains is its other neighbour). Used when there is no scroll and no usable waypoint (the Den has
// none; found live: the Den claim trip failed 5 times with ErrNoPortal).
var hopToNeighbour = map[int]int{8: 2, 3: 2, 17: 3, 9: 3}

// walkToTown is the no-scroll fallback of ToTown (found live on i4, 2026-10-28: a level 3 Booti with no potions and
// no scroll abandoned every emergency trip and fought on at 0 potions). It returns noPortal when it does not apply.
func (t *Town) walkToTown(ctx context.Context, s *d2.Snapshot, noPortal error) error {
	town, ok := townNeighbour[s.Player.Area]
	if !ok {
		err := t.waypointToTown(ctx, s, noPortal)
		hop, hok := hopToNeighbour[s.Player.Area]
		if err == nil {
			return nil
		}
		if !hok {
			return t.walkChainToTown(ctx, s, noPortal)
		}
		t.e.Log.Info("no town portal and no waypoint: walking back via the neighbour", "from", s.Player.Area, "via", hop)
		if err := t.mv.ExitTo(ctx, hop); err != nil {
			return fmt.Errorf("%w (walk to town failed: %v)", noPortal, err)
		}
		cur, err := t.waitArea(ctx, hop, 15*time.Second)
		if err != nil {
			return fmt.Errorf("%w (walk to town failed: %v)", noPortal, err)
		}
		return t.walkToTown(ctx, cur, noPortal)
	}
	t.e.Log.Info("no town portal: walking back to town", "from", s.Player.Area, "to", town)
	if err := t.mv.ExitTo(ctx, town); err != nil {
		return fmt.Errorf("%w (walk to town failed: %v)", noPortal, err)
	}
	if _, err := t.waitArea(ctx, town, 15*time.Second); err != nil {
		return fmt.Errorf("%w (walk to town failed: %v)", noPortal, err)
	}
	t.arrived = t.e.Clock.Now()
	return nil
}

// walkChainToTown is the last way home from an act 1 field with no scroll and no active waypoint (Dark Wood, Stony
// Field, the caves: Gate 1 20261102, 37 virtual minutes without potions): the navigator walks the level chain, the call
// BackToField makes for the opposite way (V live: Rogue Encampment to Black Marsh in 14 s). U: the walk home from each area.
func (t *Town) walkChainToTown(ctx context.Context, s *d2.Snapshot, noPortal error) error {
	ta, ok := t.mv.(interface {
		ToArea(context.Context, int) error
	})
	if !ok || !resource.ChainHomeArea(s.Player.Area) {
		return noPortal
	}
	town := data.Town(0)
	t.e.Log.Info("no town portal and no waypoint: walking the level chain to town", "from", s.Player.Area)
	if err := ta.ToArea(ctx, town); err != nil {
		return fmt.Errorf("%w (walk to town failed: %v)", noPortal, err)
	}
	if _, err := t.waitArea(ctx, town, 15*time.Second); err != nil {
		return fmt.Errorf("%w (walk to town failed: %v)", noPortal, err)
	}
	t.arrived = t.e.Clock.Now()
	return nil
}

// waypointToTown is the second step of walkToTown for fields farther than one hop (Stony Field, Cold Plains): take
// the waypoint of the current level to the act's town. It needs both waypoints activated (U: not exercised live;
// TakeWaypoint reports ErrNoWaypoint when the town entry does not respond) and a level with a waypoint.
func (t *Town) waypointToTown(ctx context.Context, s *d2.Snapshot, noPortal error) error {
	lvl := t.e.Data.AreaByID(s.Player.Area)
	if lvl == nil || lvl.Waypoint == 255 || lvl.Waypoint == 0 || s.Player.Area >= data.Town(1) || !t.e.Tune.Nav.UseWaypoints {
		return noPortal
	}
	town := data.Town(0) // act 1 only: later acts keep ErrNoPortal until their routes are verified
	t.e.Log.Info("no town portal: taking the waypoint to town", "from", s.Player.Area)
	if err := t.mv.TakeWaypoint(ctx, town); err != nil {
		return fmt.Errorf("%w (waypoint to town failed: %v)", noPortal, err)
	}
	if _, err := t.waitArea(ctx, town, 15*time.Second); err != nil {
		return fmt.Errorf("%w (waypoint to town failed: %v)", noPortal, err)
	}
	t.arrived = t.e.Clock.Now()
	return nil
}

// openPortal reads a town portal scroll (or the tome) from the open pack and waits for the portal object to
// appear next to the player.
func (t *Town) openPortal(ctx context.Context) (d2.Unit, error) {
	s, err := t.current()
	if err != nil {
		return d2.Unit{}, err
	}
	tool, ok := t.tpTool(s)
	if !ok {
		return d2.Unit{}, ErrNoPortal
	}
	if p, handled, err := t.portalByVerb(ctx, tool); handled {
		return p, err
	}
	if s, err = t.h.OpenInventory(ctx); err != nil {
		return d2.Unit{}, err
	}
	lay, err := t.layout(s)
	if err != nil {
		return d2.Unit{}, err
	}
	if err := t.h.RightClick(tool, lay.Inventory); err != nil {
		return d2.Unit{}, err
	}
	if err := t.h.CloseAll(ctx); err != nil {
		return d2.Unit{}, err
	}
	var portal d2.Unit
	_, found, err := t.h.Wait(ctx, 3*time.Second, func(s *d2.Snapshot) bool {
		portal, ok = t.findPortal(s)
		return ok && dist(portal.X, portal.Y, s.Player.X, s.Player.Y) < 25
	})
	if err != nil {
		return d2.Unit{}, err
	}
	if !found {
		if s, err := t.current(); err == nil && s.Inventory != nil {
			t.e.Log.Warn("town portal did not appear", "tool", t.base(tool).Code, "toolQty", t.qty(tool), "gx", tool.Item.GX, "gy", tool.Item.GY,
				"packItems", len(s.Inventory.Container(d2.ContInventory)), "area", s.Player.Area, "mana", s.Player.Mana, "ui", fmt.Sprint(s.UI))
		}
		return d2.Unit{}, fmt.Errorf("town: portal did not appear")
	}
	return portal, nil
}

// OpenPortal casts a town portal at the current position and stays in the field (the staging portal of a boss fight).
// A portal already standing next to the player is reused; ErrNoPortal means no scroll or tome.
func (t *Town) OpenPortal(ctx context.Context) error {
	if _, open := t.openNear(ctx); open {
		return nil
	}
	_, err := t.openPortal(ctx)
	return err
}

// OpenPortalForTest opens a portal without entering it.
func (t *Town) OpenPortalForTest(ctx context.Context) error { _, err := t.openPortal(ctx); return err }

// WalkingInteractor is implemented by an input whose Interact walks to the target itself (d2d: the verb a click on
// a portal sends). The caller must not GoTo the target first: from a collision pocket the walker cannot reach it,
// while the verb moves the player to the portal twin (DRILLS6 F8, D6.d run 2: 62 s pinned next to an open portal).
type WalkingInteractor interface{ InteractWalks(input.Target) bool }

func (t *Town) enterPortal(ctx context.Context, portal d2.Unit) error {
	walks := false
	if w, ok := t.e.In.(WalkingInteractor); ok {
		walks = w.InteractWalks(input.Target{Type: TypeObject, ID: portal.ID, Pos: input.Point{X: portal.X, Y: portal.Y}})
	}
	if s, err := t.current(); err == nil && !walks && dist(portal.X, portal.Y, s.Player.X, s.Player.Y) > float64(t.tune().NPCStopDist) {
		if err := t.mv.GoTo(ctx, input.Point{X: portal.X, Y: portal.Y}); err != nil {
			return err
		}
	}
	err := t.e.In.Interact(input.Target{Type: TypeObject, ID: portal.ID, Pos: input.Point{X: portal.X, Y: portal.Y}})
	if errors.Is(err, input.ErrNotHovered) || errors.Is(err, input.ErrNoHover) {
		// Portals are not selectable (objects.txt) and a monster standing on top can steal the hover: walking onto
		// the portal works as well.
		return t.e.In.ClickWorld(input.Point{X: portal.X, Y: portal.Y})
	}
	return err
}

// findPortal is the nearest town portal object that BackToField has not dropped.
func (t *Town) findPortal(s *d2.Snapshot) (d2.Unit, bool) {
	if len(t.droppedPortals) == 0 {
		return findObject(s, ObjPortal)
	}
	c := *s
	c.Objects = nil
	for _, o := range s.Objects {
		if !t.droppedPortals[o.ID] {
			c.Objects = append(c.Objects, o)
		}
	}
	return findObject(&c, ObjPortal)
}

// ErrWrongLevel: the town portal led to another field level than the wanted one (it stands where the last town
// portal was opened, not where the character died: LIVE G1 attempt 12, portal to Cold Plains, corpse in Monastery
// Gate). The character stands in that level; the caller walks on with its route logic (waypoints, multi-hop).
var ErrWrongLevel = errors.New("town: portal led to another level")

// ErrPortalCancelled: the cast of a town portal was cancelled before the click (the guard cut the action for a drink or a
// retreat); nothing was spent. The bot retries it once after a bounded wait (bot.portalRetryWaitSec).
var ErrPortalCancelled = errors.New("town: portal cast cancelled before the click")

// ErrPortalStale: BackToField refused a standing town portal known to lead to another level than the wanted portal-only one.
var ErrPortalStale = errors.New("town: standing portal leads elsewhere")

// ErrNoWayHome: BackToField refused a return to a level the hero cannot leave again (no walk home, no waypoint on it) while
// the pack holds no scroll and the tome no charge (card portalsupply2: seed 6101 stood 30 game minutes in the Cathedral).
var ErrNoWayHome = errors.New("town: no way home from the target level and no scroll or tome charge")

// noWayHome returns ErrNoWayHome when going to levelNo would strand the hero. A level with a waypoint passes: whether it is
// activated is the caller's knowledge (Town has no quest read), so this guard errs on the side of going (U).
func (t *Town) noWayHome(s *d2.Snapshot, levelNo int) error {
	if resource.ChainHomeArea(levelNo) || t.TPCount(s) > 0 || data.PortalOnly(levelNo) {
		return nil // a portal-only level has no other way in; the quest step chose it
	}
	if _, ok := t.findPortal(s); !ok {
		return nil // no standing portal: the way in is the waypoint or the level walk, not the stranding portal
	}
	if lvl := t.e.Data.AreaByID(levelNo); lvl != nil && lvl.Waypoint != 255 && lvl.Waypoint != 0 && t.e.Tune.Nav.UseWaypoints {
		return nil
	}
	return fmt.Errorf("%w: level %d", ErrNoWayHome, levelNo)
}

func (t *Town) wrongLevel(levelNo int) error {
	if s, err := t.current(); err == nil && s.Player.Area != levelNo && !data.IsTown(s.Player.Area) {
		return fmt.Errorf("%w: wanted %d, in %d", ErrWrongLevel, levelNo, s.Player.Area)
	}
	return nil
}

// BackToField returns to levelNo: through the town portal that stands in town, else the waypoint, else the
// level border exit. It waits out the portal settle time after arriving in town.
func (t *Town) BackToField(ctx context.Context, levelNo int) error {
	s, err := t.current()
	if err != nil {
		return err
	}
	if s.Player.Area == levelNo {
		return nil
	}
	if !data.IsTown(s.Player.Area) {
		return fmt.Errorf("town: BackToField called outside town (area %d)", s.Player.Area)
	}
	// A level only a portal object leads to (Tristram) is not reached by the town portal that stands in town unless it was
	// cast there: after a walk home (a cancelled cast, no scroll) the standing portal is the stale one of an earlier trip and
	// took the hero to the Dark Wood (Proving Ground cain.chain stamp 201758). Fail fast and leave the way in to the caller.
	if data.PortalOnly(levelNo) && t.portalFrom != 0 && t.portalFrom != levelNo {
		return fmt.Errorf("%w: level %d is entered only by its own portal, the standing town portal leads to %d", ErrPortalStale, levelNo, t.portalFrom)
	}
	if err := t.noWayHome(s, levelNo); err != nil {
		return err
	}
	if wait := time.Duration(t.tune().PortalSettle)*time.Millisecond - t.e.Clock.Now().Sub(t.arrived); !t.arrived.IsZero() && wait > 0 {
		t.e.Clock.Sleep(wait)
	}
	// A portal whose entry failed portalClickFails times is dropped (fixstaleportal, Gate 2 g2b: 43 clicks on one stale
	// object id, then a 7-area walk). The next portal object, a fresh scroll portal, the waypoint and the walk follow.
	limit := t.tune().PortalClickFails
	if limit < 1 {
		limit = 1
	}
	fails := map[uint32]int{}
	t.droppedPortals = map[uint32]bool{}
	for attempt := 0; attempt < 2*limit+2; attempt++ {
		if attempt > 0 {
			if s, err = t.current(); err != nil {
				return err
			}
			if !data.IsTown(s.Player.Area) {
				break
			}
		}
		portal, ok := t.findPortal(s)
		if !ok {
			t.e.Log.Info("back to field: no portal in the unit table")
			break
		}
		t.e.Log.Info("back to field: portal in town", "id", portal.ID, "x", portal.X, "y", portal.Y, "player_x", s.Player.X, "player_y", s.Player.Y, "attempt", attempt+1)
		failed := false
		if err := t.enterPortal(ctx, portal); err != nil {
			t.e.Log.Warn("back to field: portal click failed", "err", err)
			if err := t.wrongLevel(levelNo); err != nil {
				return err
			}
			failed = true
		} else if _, err := t.waitAreaFrom(ctx, levelNo, 15*time.Second, true); err == nil {
			return nil
		} else if errors.Is(err, ErrWrongLevel) {
			return err // standing in another field level: the caller decides at once, not after 15 s next to its pack
		} else {
			t.e.Log.Warn("back to field: portal did not lead to the level", "err", err)
			if err := t.wrongLevel(levelNo); err != nil {
				return err
			}
			failed = true
		}
		if failed {
			if fails[portal.ID]++; fails[portal.ID] >= limit {
				t.droppedPortals[portal.ID] = true
				t.e.Log.Warn(fmt.Sprintf("back to field: portal id=%d failed %d times, dropped", portal.ID, fails[portal.ID]))
			}
		}
		if cerr := ctx.Err(); cerr != nil {
			return cerr
		}
	}
	// No fresh portal here: game.exe opens none in a town (V fork source travel.cpp:363, FUN_005be290; d2d returns the
	// same), so a scroll cast now only logs "town portal did not appear" (3 times in 2 sandbox hours). Waypoint, then walk.
	if lvl := t.e.Data.AreaByID(levelNo); lvl != nil && lvl.Waypoint != 255 && lvl.Waypoint != 0 && t.e.Tune.Nav.UseWaypoints {
		if len(t.droppedPortals) > 0 {
			t.e.Log.Info("back to field: fallback=waypoint reason=no working portal", "level", levelNo)
		}
		if err := t.mv.TakeWaypoint(ctx, levelNo); err == nil {
			if _, err := t.waitArea(ctx, levelNo, 15*time.Second); err == nil {
				return nil
			}
		}
	}
	if len(t.droppedPortals) > 0 {
		t.e.Log.Warn("back to field: fallback=walk reason=no working portal or waypoint", "level", levelNo)
	}
	if err := t.mv.ExitTo(ctx, levelNo); err != nil {
		// Not a neighbour of the town (Cold Plains from the Rogue Encampment, waypoint not active yet): walk the chain of
		// levels. Without this the trip home ended in "no way back" over and over, 17 % of a 6 h run (D2DLOOP r20, V live).
		ta, ok := t.mv.(interface {
			ToArea(context.Context, int) error
		})
		if !ok {
			return fmt.Errorf("town: no way back to level %d: %w", levelNo, err)
		}
		if err2 := ta.ToArea(ctx, levelNo); err2 != nil {
			return fmt.Errorf("town: no way back to level %d: %w (route: %v)", levelNo, err, err2)
		}
	}
	_, err = t.waitArea(ctx, levelNo, 15*time.Second)
	return err
}

// ClearCursor puts a held item into the pack. nav.Navigator.ClearCursor takes it: the waypoint panel does not open
// with an item on the cursor (D2D-V).
func (t *Town) ClearCursor(ctx context.Context) error { return t.h.ClearOrDrop(ctx) }
