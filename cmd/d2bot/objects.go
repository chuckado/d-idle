package main

import (
	"context"
	"d2lod-bot/internal/d2dsrc"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/boss"
	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/gclock"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/nav"
	"d2lod-bot/internal/quest"
	"d2lod-bot/internal/task"
	"d2lod-bot/internal/town"
	"d2lod-bot/internal/town/hand"
)

// objectAdapter is bot.Objects for the Act 2 and 3 steps: the task layer names an object, this resolves the name to an
// object class and clicks it. Classes are V from objects.txt (docs/act2.md, docs/act3.md); which chest holds what and
// whether a plain click suffices is per entry. The Act 1 names (Inifuss tree, cairn stones, Tristram portal, Cain's
// cage) are in cain.go. Anything not listed fails with a Prereq error instead of a guessed click.
type objectAdapter struct {
	e  *env.Env
	nv *nav.Navigator
	// clicked is the objects of objOnce specs already clicked in this area (the pointer keeps the value-type adapter
	// shareable); nil in tests that do not click.
	clicked *onceSet
	// explored is the search time already spent per (area, class); nil means no memory between slices.
	explored *exploreTally
	// Test seams: the level map and the walk (nil: the navigator's).
	lmFn func() *d2map.LevelMap
	goTo func(context.Context, input.Point) error
	// goUnit walks to a unit (the navigator's GoToUnitOf unless a test replaced it).
	goUnit func(ctx context.Context, typ int, id uint32) error
}

// objReach is how close, in subtiles, the character must stand for a click on an object to count; objReachTries is the
// walks an Interact spends getting there before it gives up (a walk that ends far away, stuck at a door with hostiles
// around, must not use up the clicks of the object). V lab 2026-11-23 (necro.act1-tools): eight clicks from 20 subtiles
// ended in about a second with "the object never changed".
const (
	objReach      = 8
	objReachTries = 3
)

var errOutOfReach = errors.New("not within reach of the object")

// errObjectWrongLevel: the object class lives only in other levels (quest.ObjLevels), so searching this one is pointless.
var errObjectWrongLevel = errors.New("object is not in this level")

// walk goes to p (the navigator's GoTo unless a test replaced it).
func (o objectAdapter) walk(ctx context.Context, p input.Point) error {
	if o.goTo != nil {
		return o.goTo(ctx, p)
	}
	return o.nv.GoTo(ctx, p)
}

type objKind int

const (
	objClick objKind = iota // walk next to it and click once (chest, altar)
	objLeave                // a portal or door: the click must change the area
	objOrb                  // click until the object's mode changes (the Compelling Orb)
	objPlace                // put the quest item (spec.item, an items.txt code) on the object: the Staff into the orifice, the Soulstone on the forge
	objOnce                 // click the nearest one not clicked yet in this area (the three Frigid Highlands cages, Cain's cage)
	objSmash                // click it several times (the Hellforge with the Hammer in hand); the result shows in the quest word, not in a mode (U)
)

type objSpec struct {
	class int
	kind  objKind
	item  string // objPlace only
}

// objSpecs maps the names the task nodes pass to Interact. Tags: class V (objects.txt), the role of the relic chests
// 405..407 is S (Kolbot: A Heart, B Brain, C Eye) and U live; 342 is S (Kolbot RedPortalToAct4).
var objSpecs = map[string]objSpec{
	"Horadric Scroll chest":   {quest.ObjScrollChest, objClick, ""},
	"Horadric Cube chest":     {quest.ObjCubeChest, objClick, ""},
	"Staff of Kings chest":    {quest.ObjStaffChest, objClick, ""},
	"taintedsunaltar":         {quest.ObjTaintedSun, objClick, ""},
	"tal-orifice":             {quest.ObjOrifice, objPlace, quest.ItemHoradricStaff},
	"duriel-door":             {quest.ObjDurielDoor, objLeave, ""},
	"Arcane Sanctuary portal": {quest.ObjArcanePortal, objLeave, ""},
	"Summoner's journal":      {quest.ObjTomeJournal, objClick, ""},
	"Khalim's Heart chest":    {quest.ObjRelicChestA, objClick, ""},
	"Khalim's Brain chest":    {quest.ObjRelicChestB, objClick, ""},
	"Khalim's Eye chest":      {quest.ObjRelicChestC, objClick, ""},
	// V lab (objectlist level 78, devp26): the altar in the Flayer Jungle is class 252 "Gidbinn"; 251 is not in the level and the
	// search ended "object class 251 not found (the whole level was walked)".
	"gidbinn altar":  {quest.ObjGidbinn, objClick, ""},
	"Lam Esen altar": {quest.ObjLamTomeAltar, objClick, ""},
	"red portal":     {quest.ObjRedPortalA3, objLeave, ""},
	"Compelling Orb": {quest.ObjCompellingOrb, objOrb, ""},
	// V decomp74 B3 (class V, role V run): the stairs out of Travincal. See objOperableMode.
	"Durance stairs": {quest.ObjDuranceStairs, objLeave, ""},
	// Acts 4 and 5. Classes V (objects.txt, docs/act4.md and act5.md), roles S (Kolbot), every click U live.
	ForgePlaceObject:   {quest.ObjHellforge, objPlace, quest.ItemSoulstone},
	ForgeSmashObject:   {quest.ObjHellforge, objSmash, ""},
	anyaObject:         {quest.ObjFrozenAnya, objClick, ""},
	"Harrogath portal": {quest.ObjHarrogath, objLeave, ""}, // V name "Harrogath", click works after Tyrael's talk (V run decomp73 Q7-Q10)
	"Anya's portal":    {quest.ObjRedPortal, objLeave, ""}, // S Kolbot: class 60 in Harrogath (not the Act 3 portal, 342)
	// Act 1 (docs/quest.md check 7): classes 30, 26 are U (objects.txt names not re-read), 60 is S (Kolbot RedPortal), 473 V.
	"Tree of Inifuss": {quest.ObjTreeInifuss, objClick, ""},
	"Tristram portal": {quest.ObjRedPortal, objLeave, ""},
	"Malus stand":     {quest.ObjMalusStand, objOrb, ""},   // click until its mode changes: a crowd interrupts single clicks (lab: 3 of 4 tries)
	"Cain's Cage":     {quest.ObjCainGibbet, objClick, ""}, // one cage; the step may click again until the quest word flips
	"cage":            {quest.ObjCage, objOnce, ""},        // Rescue on Mount Arreat: the step calls this three times
}

// objApproach is the cell, relative to the object in subtiles, the character walks to before the click, for objects
// whose own tile is an obstacle and where the game's walk-to-click stalls short of it. V lab drill L2
// (docs/probes/search-for-cain-l2-2026-11-18.md): from the arrival a bare interact stands at (22.7, 24.7); walking to
// (25, 27) first, 2.3 cells west and 0.7 north of the gibbet (27.3, 27.7), then interacting opens the cage. Tristram is a
// fixed map, so the offset holds for every seed (U: only seed 11 was run).
// objOperableMode is the mode an objLeave object must reach before a click does anything. V decomp74: the Durance stairs
// (386) ignore clicks in modes 0 and 1 without a message; the orb's death sends the mist, whose hit puts them in mode 1
// and then mode 2 nine frames later, about 219 frames (8.8 s) after the orb break. objOperableWait is 300 frames
// (12 s at 25 fps), longer than that.
var objOperableMode = map[int]int{quest.ObjDuranceStairs: 2}

const objOperableWait = 12 * time.Second

var objApproach = map[int]input.Point{quest.ObjCainGibbet: {X: -11, Y: -3}}

// Object names the Hellforge step uses (bot.ForgePlaceObject and bot.ForgeSmashObject, shared with internal/bot).
const (
	ForgePlaceObject = bot.ForgePlaceObject
	ForgeSmashObject = bot.ForgeSmashObject
	anyaObject       = bot.AnyaObject
)

func (o objectAdapter) Interact(ctx context.Context, name string) error {
	if item, ok := strings.CutPrefix(name, "item:"); ok {
		return o.useItem(ctx, item)
	}
	if name == CairnStones {
		return o.cairnStones(ctx)
	}
	spec, ok := objSpecs[name]
	if !ok {
		return task.Errorf(task.KindPrereq, "object %q is not implemented in the d2bot adapter", name)
	}
	if spec.kind == objPlace {
		return o.placeItem(ctx, spec.class, spec.item)
	}
	s0, err := o.e.Snapshot()
	if err != nil {
		return err
	}
	area := s0.Player.Area
	tries := 1
	switch spec.kind {
	case objOrb:
		tries = 8
	case objSmash:
		tries = 4
	}
	if m, ok := objOperableMode[spec.class]; ok && spec.kind == objLeave {
		if err := o.waitOperable(ctx, spec.class, m); err != nil {
			return task.Wrap(task.KindNotFound, fmt.Errorf("%s: %w", name, err))
		}
	}
	farWalks := 0
	for try := 0; try < tries; try++ {
		var u *d2.Unit
		var err error
		if spec.kind == objOnce {
			u, err = o.findUnclicked(ctx, spec.class, area)
		} else {
			u, err = o.find(ctx, spec.class)
		}
		if err != nil {
			if task.Classify(err) == task.KindExploring {
				return err
			}
			return task.Wrap(task.KindNotFound, err)
		}
		if off, ok := objApproach[spec.class]; ok && o.nv != nil {
			// a failed approach is not fatal: the click walks the rest itself
			if err := o.nv.GoTo(ctx, input.Point{X: u.X + off.X, Y: u.Y + off.Y}); err != nil && ctx.Err() != nil {
				return ctx.Err()
			}
		}
		if err := o.click(ctx, u); err != nil {
			if errors.Is(err, errOutOfReach) {
				if farWalks++; farWalks < objReachTries {
					try-- // the approach failed: the click was never made, so it does not count
					continue
				}
				return task.Wrap(task.KindNotFound, fmt.Errorf("%s: %w after %d walks (hostiles or a closed way): the step retries", name, err, farWalks))
			}
			return err
		}
		if spec.kind == objOnce {
			o.clicked.add(area, u.ID)
		}
		switch spec.kind {
		case objLeave:
			if o.waitArea(ctx, area, 8*time.Second) {
				return nil
			}
			return task.Errorf(task.KindNotFound, "%s: the click did not change the area", name)
		case objOrb:
			if o.waitMode(ctx, u.ID, u.Mode, 2500*time.Millisecond) {
				return nil
			}
		case objSmash:
			o.e.Clock.Sleep(1500 * time.Millisecond)
		default:
			o.e.Clock.Sleep(1200 * time.Millisecond) // the drop lands on the ground
			return nil
		}
	}
	if spec.kind == objSmash {
		return nil
	}
	return task.Errorf(task.KindNotFound, "%s: the object never changed after %d clicks", name, tries)
}

// objectExploreBudget bounds one search walk of find (one slice: the Step budget of an Interact node is 3 minutes).
// objectExploreTotal bounds the walks together per (area, class): the Dark Wood needed about 6 minutes for 100 percent
// (V log 2026-11-17: 42 to 79 percent over three 100 s walks). Only a whole-level walk without the object (ErrExplored)
// or this total ends the search for good; a walk that merely ran out of time is progress (KindExploring).
const (
	objectExploreBudget = 100 * time.Second
	objectExploreTotal  = 12 * time.Minute
)

type exploreKey struct{ area, class int }

// exploreTally is the time spent searching, kept across slices (the adapter is a value type: share the pointer).
type exploreTally struct {
	mu    sync.Mutex
	spent map[exploreKey]time.Duration
}

func (t *exploreTally) add(k exploreKey, d time.Duration) time.Duration {
	if t == nil {
		return objectExploreTotal
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.spent == nil {
		t.spent = map[exploreKey]time.Duration{}
	}
	t.spent[k] += d
	return t.spent[k]
}

func (t *exploreTally) reset(k exploreKey) {
	if t == nil {
		return
	}
	t.mu.Lock()
	delete(t.spent, k)
	t.mu.Unlock()
}

// exploreForObject runs one bounded search walk and judges it. look finds the object; explore walks until the context
// ends or the level is walked out (nav.ErrExplored). A nil tally keeps the old behaviour: one walk, then not found.
func exploreForObject(ctx context.Context, clk interface{ Now() time.Time }, tally *exploreTally, k exploreKey,
	explore func(context.Context) error, look func() (*d2.Unit, error)) (*d2.Unit, error) {
	ectx, cancel := gclock.ClockTimeout(ctx, clk, objectExploreBudget) // game time (card gameclock)
	defer cancel()
	t0 := clk.Now()
	xerr := explore(ectx)
	if xerr != nil && !errors.Is(xerr, nav.ErrExplored) && ctx.Err() != nil {
		return nil, xerr
	}
	u, err := look()
	if err == nil {
		tally.reset(k)
		return u, nil
	}
	if errors.Is(xerr, nav.ErrExplored) {
		tally.reset(k)
		return nil, fmt.Errorf("%w (the whole level was walked)", err)
	}
	if spent := tally.add(k, clk.Now().Sub(t0)); spent < objectExploreTotal {
		return nil, task.Errorf(task.KindExploring, "still exploring for object class %d (%d s of %d s)", k.class,
			int(spent/time.Second), int(objectExploreTotal/time.Second))
	}
	tally.reset(k)
	return nil, fmt.Errorf("%w (explored for %d min without finding it)", err, int(objectExploreTotal/time.Minute))
}

// find is the object of the class nearest to the character. When neither the object nor its preset is known yet it
// explores the level until one shows up: d2d lists presets of built rooms only, so a far quest object (the Tree of
// Inifuss in the Dark Wood) is missing on arrival (V docs/d2d-backend.md; V 2026-11-15 log: 12 "object class 30 not
// found" within 1 s of arrival, never a walk).
func (o objectAdapter) find(ctx context.Context, class int) (*d2.Unit, error) {
	u, err := o.findNear(ctx, class, nil)
	if err == nil || o.nv == nil || ctx.Err() != nil || !strings.Contains(err.Error(), "not found") {
		return u, err
	}
	known := func() bool {
		if s, err := o.e.Snapshot(); err == nil {
			for i := range s.Objects {
				if s.Objects[i].Class == class {
					return true
				}
			}
		}
		if lm := o.levelMap(); lm != nil {
			for _, p := range lm.Presets {
				if p.Kind == d2map.PresetObject && p.ID == class {
					return true
				}
			}
		}
		return false
	}
	area := 0
	if s, err := o.e.Snapshot(); err == nil && s.Player != nil {
		area = s.Player.Area
	}
	return exploreForObject(ctx, o.e.Clock, o.explored, exploreKey{area, class},
		roomWalk(func() (input.Point, bool) { return o.roomTarget(class) }, o.nv.GoTo,
			func(c context.Context, hint *input.Point) error {
				if hint != nil {
					return o.nv.ExploreToward(c, *hint, known)
				}
				return o.nv.Explore(c, known)
			}, known),
		func() (*d2.Unit, error) { return o.findNear(ctx, class, nil) })
}

// roomWalk is the explore step of find: when the level's room rows name the room of the object (target), walk to its
// centre, stopping early once the object is known (it streams in about 13 to 18 cells away, V lab); a walk that fails
// without the object showing up, or no room row at all, falls back to the coverage sweep. The room is often beyond the
// known map (d2d builds rooms around the character): GoTo then ends at the nearest known point with ErrNoPath, still
// outside the 13 to 18 cell listing range (V 2026-11-19 sandbox log: every cycle ended at the same spot with empty
// plans, 100 s each, for 17 hours), so the sweep then explores toward the room instead of blindly.
func roomWalk(target func() (input.Point, bool), goTo func(context.Context, input.Point) error,
	sweep func(context.Context, *input.Point) error, known func() bool) func(context.Context) error {
	return func(c context.Context) error {
		dst, ok := target()
		if !ok {
			return sweep(c, nil)
		}
		if err := goTo(c, dst); err == nil || known() {
			return err
		}
		return sweep(c, &dst)
	}
}

// levelMap is the current level map: the tracker of Game.exe, or the navigator's d2d world (Env.World is nil there, so
// the preset lookups of find never ran on d2d before this).
func (o objectAdapter) levelMap() *d2map.LevelMap {
	if o.lmFn != nil {
		return o.lmFn()
	}
	if o.e.World != nil {
		_, _ = o.e.World.Update()
		return o.e.World.Current()
	}
	if o.nv != nil {
		return o.nv.CurrentMap()
	}
	return nil
}

// roomTarget is where the room that holds a quest object of the class stands, when this level's room rows name one and
// the character is not already there (then the object is not in this room and the sweep takes over).
func (o objectAdapter) roomTarget(class int) (input.Point, bool) {
	rt, ok := quest.ObjRoomType[class]
	if !ok {
		return input.Point{}, false
	}
	lm := o.levelMap()
	s, err := o.e.Snapshot()
	if lm == nil || err != nil || s.Player == nil {
		return input.Point{}, false
	}
	return roomTargetIn(lm, rt, input.Point{X: s.Player.X, Y: s.Player.Y})
}

func roomTargetIn(lm *d2map.LevelMap, roomType int, from input.Point) (input.Point, bool) {
	for _, r := range lm.RoomRows {
		if r.Type == roomType {
			dx, dy := from.X-r.Pos.X, from.Y-r.Pos.Y
			if dx*dx+dy*dy <= roomReach*roomReach {
				return input.Point{}, false
			}
			return input.Point{X: r.Pos.X, Y: r.Pos.Y}, true
		}
	}
	return input.Point{}, false
}

// roomReach is how close, in subtiles (2 cells), the character must be to the room centre to call it reached.
const roomReach = 10

// findNear is the object of the class nearest to at (the character when at is nil), looking again after walking to the
// level preset when nothing streamed in yet.
func (o objectAdapter) findNear(ctx context.Context, class int, at *input.Point) (*d2.Unit, error) {
	return o.findNearSkip(ctx, class, at, nil)
}

// findNearSkip is findNear that ignores the units skip accepts.
func (o objectAdapter) findNearSkip(ctx context.Context, class int, at *input.Point, skip func(*d2.Unit) bool) (*d2.Unit, error) {
	for try := 0; try < 3; try++ {
		s, err := o.e.Snapshot()
		if err != nil {
			return nil, err
		}
		if lv, ok := quest.ObjLevels[class]; ok && s.Player != nil && !containsInt(lv, s.Player.Area) {
			return nil, fmt.Errorf("object class %d: %w (level %d, it stands in %v)", class, errObjectWrongLevel, s.Player.Area, lv)
		}
		ref := input.Point{X: s.Player.X, Y: s.Player.Y}
		if at != nil {
			ref = *at
		}
		d := func(u *d2.Unit) int { return (u.X-ref.X)*(u.X-ref.X) + (u.Y-ref.Y)*(u.Y-ref.Y) }
		var best *d2.Unit
		for i := range s.Objects {
			if u := &s.Objects[i]; u.Class == class && (skip == nil || !skip(u)) && (best == nil || d(u) < d(best)) {
				best = u
			}
		}
		if best != nil {
			return best, nil
		}
		// quest chests stream in late (V act2 F1): walk to the preset, then look again
		if lm := o.levelMap(); lm != nil {
			for _, p := range lm.Presets {
				if p.Kind == d2map.PresetObject && p.ID == class {
					_ = o.walk(ctx, input.Point{X: p.Pos.X, Y: p.Pos.Y})
					break
				}
			}
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	return nil, fmt.Errorf("object class %d not found", class)
}

// click walks next to the object and clicks it. The hover check of Interact fails for some objects (V act2 S1, W3);
// then a plain click on its world position is the fallback.
func (o objectAdapter) click(ctx context.Context, u *d2.Unit) error {
	walk := o.goUnit
	if walk == nil {
		walk = o.nv.GoToUnitOf
	}
	if err := walk(ctx, d2.TypeObject, u.ID); err != nil {
		return task.Wrap(task.KindNotFound, err)
	}
	// objects with an approach cell stand behind an obstacle: the click itself finishes the walk there (V lab drill L2)
	if _, special := objApproach[u.Class]; !special {
		if s, err := o.e.Snapshot(); err == nil && s.Player != nil {
			if d := math.Hypot(float64(s.Player.X-u.X), float64(s.Player.Y-u.Y)); d > objReach {
				return fmt.Errorf("%w (%.0f subtiles from the object)", errOutOfReach, d)
			}
		}
	}
	_ = o.e.In.CloseAll()
	t := input.Target{Type: town.TypeObject, ID: u.ID, Pos: input.Point{X: u.X, Y: u.Y}}
	if err := o.e.In.Interact(t); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := o.e.In.ClickWorld(t.Pos); err != nil {
			return err
		}
	}
	return nil
}

func (o objectAdapter) waitArea(ctx context.Context, from int, d time.Duration) bool {
	deadline := o.e.Clock.Now().Add(d)
	for o.e.Clock.Now().Before(deadline) && ctx.Err() == nil {
		if s, err := o.e.Snapshot(); err == nil && s.Player != nil && s.Player.Area != from {
			return true
		}
		o.e.Clock.Sleep(250 * time.Millisecond)
	}
	return false
}

func (o objectAdapter) waitMode(ctx context.Context, id uint32, mode int, d time.Duration) bool {
	deadline := o.e.Clock.Now().Add(d)
	for o.e.Clock.Now().Before(deadline) && ctx.Err() == nil {
		if s, err := o.e.Snapshot(); err == nil {
			for i := range s.Objects {
				if s.Objects[i].ID == id {
					if s.Objects[i].Mode != mode {
						return true
					}
					break
				}
			}
		}
		o.e.Clock.Sleep(250 * time.Millisecond)
	}
	return false
}

// waitOperable polls until an object of the class is in mode. The object is looked up each poll (the first sight may be
// before the stairs are in the snapshot); a timeout is a KindNotFound the step retries.
func (o objectAdapter) waitOperable(ctx context.Context, class, mode int) error {
	deadline := o.e.Clock.Now().Add(objOperableWait)
	for ctx.Err() == nil {
		if s, err := o.e.Snapshot(); err == nil {
			for i := range s.Objects {
				if s.Objects[i].Class == class && s.Objects[i].Mode == mode {
					return nil
				}
			}
		}
		if !o.e.Clock.Now().Before(deadline) {
			return fmt.Errorf("object class %d never reached mode %d in %s", class, mode, objOperableWait)
		}
		o.e.Clock.Sleep(250 * time.Millisecond)
	}
	return ctx.Err()
}

// useItem right-clicks the pack item with the display name (the Book of Skill: +1 skill point).
func (o objectAdapter) useItem(ctx context.Context, display string) error {
	h := hand.New(o.e)
	sn, err := h.OpenInventory(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = h.CloseAll(ctx) }()
	lay, err := h.Layout(sn)
	if err != nil {
		return err
	}
	for _, it := range sn.Inventory.Container(d2.ContInventory) {
		if b := h.Base(it); b != nil && strings.EqualFold(b.Display, display) {
			if err := h.RightClick(it, lay.Inventory); err != nil {
				return err
			}
			o.e.Clock.Sleep(600 * time.Millisecond)
			return nil
		}
	}
	return task.Errorf(task.KindNotFound, "no %s in the pack", display)
}

// UseObject and ObjectMode are boss.ObjectOps (seals, the Ancients' altar, Baal's portal): the object of the class nearest
// to at. Mode 0 is untouched (S for seals); an object that is not streamed in reads as an error, which the scripts treat
// as "not open yet".
func (o objectAdapter) UseObject(ctx context.Context, class int, at boss.Pt) error {
	p := input.Point{X: at.X, Y: at.Y}
	u, err := o.findNear(ctx, class, &p)
	if err != nil {
		return task.Wrap(task.KindNotFound, err)
	}
	return o.click(ctx, u)
}

func (o objectAdapter) ObjectMode(ctx context.Context, class int, at boss.Pt) (int, error) {
	s, err := o.e.Snapshot()
	if err != nil {
		return 0, err
	}
	var best *d2.Unit
	for i := range s.Objects {
		u := &s.Objects[i]
		if u.Class != class {
			continue
		}
		if best == nil || sq(u.X-at.X)+sq(u.Y-at.Y) < sq(best.X-at.X)+sq(best.Y-at.Y) {
			best = u
		}
	}
	if best == nil {
		return 0, fmt.Errorf("object class %d not in view", class)
	}
	return best.Mode, nil
}

func sq(n int) int { return n * n }

var _ boss.ObjectOps = objectAdapter{}

// placeItem puts the quest item (an items.txt code) on the object. Ported from tools/rigs/act2live a2env.PlaceItem (V live up to taking the
// Staff to the cursor; the orifice accepting it was never reached, U). With an item on the cursor the game reports no
// hover, so the click point is found first (scan for the object being hovered), then the item is taken and that point
// clicked.
func (o objectAdapter) placeItem(ctx context.Context, class int, code string) error {
	if class == quest.ObjOrifice {
		if err := o.toTrueTomb(ctx); err != nil {
			return task.Wrap(task.KindNotFound, err)
		}
	}
	err := o.placeItemOnce(ctx, class, code)
	// Never leave the quest item on the cursor: the next walk click would drop it on the floor (review M6). CloseAll
	// returns a held item to the pack; on success it only confirms the cursor is empty.
	if s, serr := o.e.Snapshot(); serr == nil && s.Inventory != nil && s.Inventory.Cursor != nil {
		if cerr := hand.New(o.e).CloseAll(context.WithoutCancel(ctx)); cerr != nil && err == nil {
			err = task.Wrap(task.KindUI, fmt.Errorf("item stuck on the cursor: %w", cerr))
		}
	}
	return err
}

// itemPlacer is the d2d controller's way to put a pack item into a field object without a hover scan.
type itemPlacer interface {
	PlaceItem(index int, item uint32) error
}

// placeItemD2D is placeItemOnce on the d2d backend: walk beside the object, then interact, hand and place by the d2d's own
// verbs (V devp28 doc card B; before it the step failed "needs the real game input (hover scan)").
func (o objectAdapter) placeItemD2D(ctx context.Context, p itemPlacer, class int, code string) error {
	u, err := o.find(ctx, class)
	if err != nil {
		return task.Wrap(task.KindNotFound, err)
	}
	walk := o.goUnit
	if walk == nil {
		walk = o.nv.GoToUnitOf
	}
	if err := walk(ctx, d2.TypeObject, u.ID); err != nil {
		return task.Wrap(task.KindNotFound, err)
	}
	s, err := o.e.Snapshot()
	if err != nil || s.Inventory == nil {
		return task.Errorf(task.KindPrereq, "no inventory to take the %s from", code)
	}
	var item uint32
	for _, it := range s.Inventory.Container(d2.ContInventory) {
		if b := hand.New(o.e).Base(it); b != nil && b.Code == code {
			item = it.ID
			break
		}
	}
	if item == 0 {
		return task.Errorf(task.KindPrereq, "no %s in the pack", code)
	}
	if err := p.PlaceItem(int(u.ID)-d2dsrc.NPCIDBase, item); err != nil {
		return task.Wrap(task.KindUI, err)
	}
	o.e.Clock.Sleep(time.Second)
	return nil
}

func (o objectAdapter) placeItemOnce(ctx context.Context, class int, code string) error {
	if p, ok := o.e.In.(itemPlacer); ok {
		return o.placeItemD2D(ctx, p, class, code)
	}
	g, ok := o.e.In.(*input.Game)
	if !ok {
		return task.Errorf(task.KindPrereq, "placing an item on an object needs the real game input (hover scan)")
	}
	u, err := o.find(ctx, class)
	if err != nil {
		return task.Wrap(task.KindNotFound, err)
	}
	if err := o.nv.GoToUnitOf(ctx, d2.TypeObject, u.ID); err != nil {
		return task.Wrap(task.KindNotFound, err)
	}
	_ = g.CloseAll()
	o.e.Clock.Sleep(400 * time.Millisecond)
	px, py, ok := findHover(g, u, o.e.Clock)
	if !ok {
		return task.Errorf(task.KindUI, "the orifice is never hovered (monsters over it?)")
	}
	h := hand.New(o.e)
	sn, err := h.OpenInventory(ctx)
	if err != nil {
		return err
	}
	lay, err := h.Layout(sn)
	if err != nil {
		return err
	}
	taken := false
	for _, it := range sn.Inventory.Container(d2.ContInventory) {
		if b := h.Base(it); b != nil && b.Code == code {
			if err := h.Take(ctx, it, lay.Inventory); err != nil {
				return err
			}
			taken = true
			break
		}
	}
	if !taken {
		_ = h.CloseAll(ctx)
		return task.Errorf(task.KindPrereq, "no %s in the pack", code)
	}
	if err := g.CloseAll(); err != nil {
		return err
	}
	o.e.Clock.Sleep(600 * time.Millisecond)
	for _, off := range [][2]int{{0, 0}, {0, -6}, {0, 6}, {-6, 0}, {6, 0}} {
		x, y := px+off[0], py+off[1]
		_ = g.MoveMouse(x, y)
		o.e.Clock.Sleep(300 * time.Millisecond)
		_ = g.Click(input.Left, x, y)
		o.e.Clock.Sleep(2500 * time.Millisecond)
		s, err := o.e.Snapshot()
		if err != nil {
			return err
		}
		for i := range s.Objects {
			if s.Objects[i].ID == u.ID && s.Objects[i].Mode != u.Mode {
				return nil
			}
		}
		if s.Inventory != nil && s.Inventory.Cursor == nil {
			return nil // the cursor is empty: the orifice took it
		}
	}
	return errors.New("the object did not take the item")
}

func findHover(g *input.Game, o *d2.Unit, clk input.Clock) (int, int, bool) {
	if g.Hover == nil {
		return 0, 0, false
	}
	vx, vy, err := g.R.Viewport()
	if err != nil {
		return 0, 0, false
	}
	sx, sy := g.X.WorldToScreenVP(vx, vy, float64(o.X)+0.5, float64(o.Y)+0.5)
	cx, cy := int(sx), int(sy)
	var mx, my, n int
	for dy := -70; dy <= 30; dy += 10 {
		for dx := -60; dx <= 60; dx += 10 {
			x, y := cx+dx, cy+dy
			if !g.X.InView(input.Screen{X: x, Y: y}) {
				continue
			}
			_ = g.MoveMouse(x, y)
			clk.Sleep(90 * time.Millisecond)
			if _, id, err := g.Hover(); err == nil && id == o.ID {
				mx, my, n = mx+x, my+y, n+1
			}
		}
	}
	if n == 0 {
		return 0, 0, false
	}
	return mx / n, my / n, true
}

// toTrueTomb brings the hero from the Canyon of the Magi into the tomb that has the orifice (tombscan.go). Outside the
// Canyon and the tombs it does nothing: the object search then reports what it finds.
func (o objectAdapter) toTrueTomb(ctx context.Context) error {
	if o.nv == nil {
		return nil
	}
	area := func() int {
		if s, err := o.e.Snapshot(); err == nil && s.Player != nil {
			return s.Player.Area
		}
		return 0
	}
	if a := area(); a != canyonOfMagi && (a < tombAreas[0] || a > tombAreas[len(tombAreas)-1]) {
		return nil
	}
	has := func() bool {
		if lm := o.levelMap(); lm != nil {
			for _, p := range lm.Presets {
				if p.Kind == d2map.PresetObject && p.ID == quest.ObjOrifice {
					return true
				}
			}
		}
		if s, err := o.e.Snapshot(); err == nil {
			for i := range s.Objects {
				if s.Objects[i].Class == quest.ObjOrifice {
					return true
				}
			}
		}
		return false
	}
	explore := func(ctx context.Context, stop func() bool) error {
		ectx, cancel := context.WithTimeout(ctx, 4*time.Minute)
		defer cancel()
		err := o.nv.Explore(ectx, stop)
		if errors.Is(err, nav.ErrExplored) || errors.Is(err, context.DeadlineExceeded) {
			return nil
		}
		return err
	}
	if err := findTrueTomb(ctx, area, o.nv.ExitTo, has, explore, o.tombHint); err != nil {
		return err
	}
	// The orifice is a unit only once its room is up (V devp28 doc: `debug rooms up`; V run 20261125-192625: "object class 152
	// not found (the whole level was walked)" with the preset in the level map): walk to the preset so the room comes up.
	if lm := o.levelMap(); lm != nil {
		if at, ok := orificePreset(lm); ok {
			if s, err := o.e.Snapshot(); err == nil {
				for i := range s.Objects {
					if s.Objects[i].Class == quest.ObjOrifice {
						return nil // already a unit
					}
				}
			}
			if err := o.nv.GoTo(ctx, at); err != nil && ctx.Err() != nil {
				return err
			}
		}
	}
	return nil
}

// tombHint reads the true tomb from the act record (d2.StaffTombLevel); 0 when the reader or the pointer chain fails.
func (o objectAdapter) tombHint() int {
	if o.e == nil {
		return 0
	}
	r, ok := o.e.Read.(interface {
		StaffTombLevel(player uint32) (int, error)
	})
	if !ok {
		return 0 // the d2d backend may not offer it (U): the old scan runs
	}
	s, err := o.e.Snapshot()
	if err != nil || s.Player == nil {
		return 0
	}
	lv, err := r.StaffTombLevel(s.Player.Addr)
	if err != nil {
		return 0
	}
	return lv
}

// orificePreset is where the level map puts the orifice of the true tomb.
func orificePreset(lm *d2map.LevelMap) (input.Point, bool) {
	for _, p := range lm.Presets {
		if p.Kind == d2map.PresetObject && p.ID == quest.ObjOrifice {
			return input.Point{X: p.Pos.X, Y: p.Pos.Y}, true
		}
	}
	return input.Point{}, false
}

func containsInt(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}
