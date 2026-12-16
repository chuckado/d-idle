package combat

import (
	"fmt"
	"sync"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/merc"
)

// Field rules of the merc policy (card mercwire, docs/merc-wire.md). Both are off while Fighter.MercState is nil, which
// is the case unless the merc wiring (cmd/d2bot/mercwire.go, knob merc.enabled) installs it.

const (
	mercPotionGap  = 4 * time.Second // between two potions for the merc (the belt verb round trip plus the heal)
	mercLogEvery   = time.Minute
	mercTrivialMax = 1 // fewer than 2 hostiles in the fight radius is a trivial fight (U: judgment)
)

// mercFieldState is the throttle state of the two rules.
type mercFieldState struct {
	mu                          sync.Mutex // Safety is also called from the bot's guard goroutine
	potionAt, noVerbAt, leaveAt time.Time
	actAt                       time.Time // last merc-down leave action (merc.leaveGapSec)
}

// mercSnapshot reads the merc state through the wiring (cached there). ok is false when the rules are off or unknown.
func (f *Fighter) mercSnapshot() (merc.MercState, bool) {
	if f.MercState == nil {
		return merc.MercState{}, false
	}
	st, err := f.MercState()
	return st, err == nil && st.Known
}

// mercDownLeave is the crowd rule with the merc down (merc.LeaveWithMercDown): the pack that killed her is still here,
// so leave instead of fighting on alone. A town portal when the cast can succeed, else a retreat step; never a retreat
// while a runner is close (the RunnerGuard knob: walking away from a runner only costs hits, so the fight goes on and
// the ordinary crowd rule decides). SafetyNone: the rule has nothing to say.
func (f *Fighter) mercDownLeave(snap *d2.Snapshot, in SafetyInput) SafetyAction {
	t := in.Tune
	if in.InTown || !in.InFight || t.CrowdN <= 0 || in.Staged || f.mercWatchOff.Load() {
		// staged boss fight (card bossbehaviour): the row's retreat line decides, a step away would cancel the run; a boss script
		// with MercWatchOff (Andariel): a dead merc does not end the fight (card mercchores)
		return SafetyNone
	}
	st, ok := f.mercSnapshot()
	if !ok || !merc.LeaveWithMercDown(st, in.Crowd >= t.CrowdN) {
		return SafetyNone
	}
	var a SafetyAction
	switch {
	case in.HasPortal && !castBlockedBool(in):
		a = TownPortal
	case in.CanRetreat && !f.runnerClose(snap, snap.Player, float64(t.KiteDistance)):
		a = CrowdRetreat
	default:
		return SafetyNone
	}
	// one merc trip per merc.leaveGapSec (Kolbot: a mid-fight merc trip at most every 5 s); the safety ladder asks every tick
	now := f.now()
	f.mercSt.mu.Lock()
	if gap := time.Duration(f.e.Tune.Merc.LeaveGapSec) * time.Second; gap > 0 && !f.mercSt.actAt.IsZero() && now.Sub(f.mercSt.actAt) < gap {
		f.mercSt.mu.Unlock()
		return SafetyNone
	}
	f.mercSt.actAt = now
	due := now.Sub(f.mercSt.leaveAt) >= mercLogEvery
	if due {
		f.mercSt.leaveAt = now
	}
	f.mercSt.mu.Unlock()
	if due {
		f.log().Info(fmt.Sprintf("%sdown in a crowd, leaving action=%s crowd=%d", merc.Prefix, a, in.Crowd))
	}
	return a
}

// mercPotion gives a healing potion from the belt to the merc below merc.potionLifePct in a non-trivial fight
// (merc.ShouldGiveHealing). The verb is the semantic input's Belt(col, merc=true), "cmd belt N merc" on d2d (V: the
// controller sends it, internal/d2dinput test; U: that the fork heals the merc with it, drill D8.m was blocked). An
// input without it (Game.exe) logs `merc: potion wanted (no verb)` at most once a minute. Reports whether a potion went.
func (f *Fighter) mercPotion(snap *d2.Snapshot, hs []Target) bool {
	st, ok := f.mercSnapshot()
	if !ok || snap.Player.InTown() {
		return false
	}
	t := f.tune()
	near := 0
	for _, h := range hs {
		if h.Dist <= float64(t.FightRadius) {
			near++
		}
	}
	belt := BeltOf(snap.Inventory, f.cat)
	pc := merc.PotionCtx{FightTrivial: near <= mercTrivialMax, HealingPotions: belt.Count(PotionHealing)}
	if !merc.ShouldGiveHealing(st, pc, merc.KnobsFrom(f.e.Tune.Merc)) {
		return false
	}
	now := f.now()
	f.mercSt.mu.Lock()
	gapOK := now.Sub(f.mercSt.potionAt) >= mercPotionGap
	f.mercSt.mu.Unlock()
	if !gapOK {
		return false
	}
	sem, ok := input.AsSemantic(f.e.In)
	if !ok {
		f.mercSt.mu.Lock()
		due := now.Sub(f.mercSt.noVerbAt) >= mercLogEvery
		if due {
			f.mercSt.noVerbAt = now
		}
		f.mercSt.mu.Unlock()
		if due {
			f.log().Info(merc.Prefix + "potion wanted (no verb)")
		}
		return false
	}
	col, ok := belt.ColumnFor(PotionHealing, false)
	if !ok {
		return false
	}
	f.mercSt.mu.Lock()
	f.mercSt.potionAt = now // also after a failure: no hammering
	f.mercSt.mu.Unlock()
	if err := sem.Belt(col, true); err != nil {
		f.log().Info(fmt.Sprintf("%spotion failed col=%d err=%v", merc.Prefix, col+1, err))
		return false
	}
	f.log().Info(fmt.Sprintf("%sgave healing potion col=%d merc_life=%d", merc.Prefix, col+1, st.LifePct))
	return true
}

func castBlockedBool(in SafetyInput) bool { b, _ := in.castBlocked(); return b }

// beltPutter is an input that moves a pack item into a belt box (d2d "cmd belt put"; internal/town has the same seam).
type beltPutter interface {
	BeltPut(id uint32, box int) error
}

// GiveMercAntidotes hands the merc up to n antidotes (card mercantidote), one verb per potion with the same gap as the healing
// potion. The verb drinks from a belt column only, and the shop buys antidotes into the pack (docs/probes/andariel-merc-feed-2026-12.md,
// 15 of 15 feeds left before the verb), so a pack antidote is first put into a free belt box (card mercfeedfix). It reports how
// many went and logs every early exit. UNVERIFIED live: the put and the feed verb have never run in a real game.
func (f *Fighter) GiveMercAntidotes(n int) int {
	sem, ok := input.AsSemantic(f.e.In)
	if !ok {
		f.log().Info(merc.Prefix + "antidote not given: no semantic input")
		return 0
	}
	gave := 0
	for ; gave < n; gave++ {
		snap, err := f.e.Snapshot()
		if err != nil || snap.Player == nil {
			f.log().Info(fmt.Sprintf("%santidote not given: no snapshot (%v)", merc.Prefix, err))
			break
		}
		col, ok := BeltOf(snap.Inventory, f.cat).ColumnFor(PotionAntidote, false)
		if !ok {
			if col, ok = f.putAntidoteInBelt(snap); !ok {
				break
			}
		}
		if err := sem.Belt(col, true); err != nil {
			f.log().Info(fmt.Sprintf("%santidote failed col=%d err=%v", merc.Prefix, col+1, err))
			break
		}
		f.log().Info(fmt.Sprintf("%sgave antidote col=%d", merc.Prefix, col+1))
	}
	return gave
}

// putAntidoteInBelt moves one pack antidote into a belt box and returns its column once the belt shows it.
func (f *Fighter) putAntidoteInBelt(snap *d2.Snapshot) (int, bool) {
	pack := f.packPotion(snap, PotionAntidote)
	if pack == nil {
		f.log().Info(merc.Prefix + "antidote not given: none in the belt or the pack")
		return 0, false
	}
	bp, ok := f.e.In.(beltPutter)
	if !ok {
		f.log().Info(fmt.Sprintf("%santidote not given: pack antidote %d, input has no belt put", merc.Prefix, pack.ID))
		return 0, false
	}
	box, ok := f.antidoteBox(snap)
	if !ok {
		// card mercantidote2: all four columns hold a kind (earned runs: 10 lines, 0 gave). One column of a lesser kind is
		// drunk empty so the antidote gets a column of its own (belt rule: a column holds one kind, town-basics).
		if snap, ok = f.freeAntidoteColumn(snap); ok {
			box, ok = f.antidoteBox(snap)
		}
	}
	if !ok {
		f.log().Info(fmt.Sprintf("%santidote not given: pack antidote %d, no free belt box", merc.Prefix, pack.ID))
		return 0, false
	}
	if err := bp.BeltPut(pack.ID, box); err != nil {
		f.log().Info(fmt.Sprintf("%santidote belt put failed id=%d box=%d err=%v", merc.Prefix, pack.ID, box, err))
		return 0, false
	}
	for try := 0; try < 4; try++ {
		if try > 0 {
			f.e.Clock.Sleep(200 * time.Millisecond)
		}
		if s, err := f.e.Snapshot(); err == nil {
			if col, ok := BeltOf(s.Inventory, f.cat).ColumnFor(PotionAntidote, false); ok {
				f.log().Info(fmt.Sprintf("%santidote put in belt id=%d box=%d col=%d", merc.Prefix, pack.ID, box, col+1))
				return col, true
			}
		}
	}
	f.log().Info(fmt.Sprintf("%santidote not given: belt put id=%d box=%d did not land", merc.Prefix, pack.ID, box))
	return 0, false
}

// antidoteBox is the lowest free box of a column already holding antidotes, else the bottom box of an empty column
// (the game's own placement rule for a potion, internal/town/belt.Place; an antidote is no potion kind there).
func (f *Fighter) antidoteBox(snap *d2.Snapshot) (int, bool) {
	slots := BeltCapacity(snap.Inventory, f.e.Data)
	if slots < beltCols {
		slots = beltCols // tables unknown: the boxes of the bottom row
	}
	used := map[int]bool{}
	for _, u := range snap.Inventory.Container(d2.ContBelt) {
		if u.Item != nil {
			used[u.Item.GY*beltCols+u.Item.GX] = true
		}
	}
	b := BeltOf(snap.Inventory, f.cat)
	for c := 0; c < beltCols; c++ {
		if b.Cols[c].Count == 0 || b.Cols[c].Kind != PotionAntidote || b.Cols[c].Mixed {
			continue
		}
		for box := c; box < slots; box += beltCols {
			if !used[box] {
				return box, true
			}
		}
	}
	for c := 0; c < beltCols; c++ {
		if b.Cols[c].Count == 0 && !used[c] {
			return c, true
		}
	}
	return 0, false
}

// freeAntidoteColumn empties the smallest belt column of a kind that is neither healing, rejuvenation nor antidote (in
// practice mana: the least valuable column) by drinking it, one verb per potion, and returns the fresh snapshot. The
// healing columns are never touched, so the belt rule keeps its healing columns. UNVERIFIED live: the verb is the
// same belt drink the bot uses every fight; whether the column reads empty afterwards is checked by the re-read.
func (f *Fighter) freeAntidoteColumn(snap *d2.Snapshot) (*d2.Snapshot, bool) {
	sem, ok := input.AsSemantic(f.e.In)
	if !ok {
		return snap, false
	}
	b := BeltOf(snap.Inventory, f.cat)
	pick := -1
	for c, col := range b.Cols {
		if col.Count == 0 || col.Mixed || col.Kind == PotionHealing || col.Kind == PotionRejuv || col.Kind == PotionAntidote {
			continue
		}
		if pick < 0 || col.Count < b.Cols[pick].Count {
			pick = c
		}
	}
	if pick < 0 {
		f.log().Info(merc.Prefix + "antidote: no belt column to free (all healing, rejuvenation or antidote)")
		return snap, false
	}
	n := b.Cols[pick].Count
	f.log().Info(fmt.Sprintf("%santidote: freeing belt column %d (%d potions of kind %v) for the antidote; healing columns stay", merc.Prefix, pick+1, n, b.Cols[pick].Kind))
	for i := 0; i < n; i++ {
		if err := sem.Belt(pick, false); err != nil {
			f.log().Info(fmt.Sprintf("%santidote: freeing column %d failed err=%v", merc.Prefix, pick+1, err))
			return snap, false
		}
	}
	for try := 0; try < 4; try++ {
		if try > 0 {
			f.e.Clock.Sleep(200 * time.Millisecond)
		}
		s, err := f.e.Snapshot()
		if err != nil || s.Player == nil {
			continue
		}
		if BeltOf(s.Inventory, f.cat).Cols[pick].Count == 0 {
			return s, true
		}
	}
	f.log().Info(fmt.Sprintf("%santidote: belt column %d did not empty", merc.Prefix, pick+1))
	return snap, false
}
