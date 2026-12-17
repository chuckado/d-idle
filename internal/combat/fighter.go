package combat

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/delivery"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/gear"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/merc"
	"d2lod-bot/internal/resource"
	"d2lod-bot/internal/town/panel"
)

// Fighter kills things and keeps the character alive. It is used by one goroutine at a time.
type Fighter struct {
	hardcore atomic.Bool // SetHardcore
	Build    Build
	// GearBuild is the leveler build name (gear.Builds); with an Amazon its main_attack picks the first skill.
	GearBuild string
	// D2D is set by the d2d backend's constructors: the cast lengths of castgap.go then follow d2d, not game.exe.
	D2D bool
	// Leave exits the game (Save and Exit). The default presses Esc and clicks the placeholder button; the bot
	// should install launch.Flow.LeaveGame here.
	Leave func(ctx context.Context) error
	// Portal opens a town portal. The default right-clicks the scroll or tome in the inventory panel
	// (UNVERIFIED geometry); the town agent can install a better one.
	Portal func(ctx context.Context) error
	// MercState reads the merc for the field rules (mercfield.go). Nil, the default, leaves them off.
	MercState func() (merc.MercState, error)

	// MinionRead, when set, lists the hero's summons from the engine (the d2d backend wires the `debug minions` read). It is
	// used whenever it is set; nil or a failed read leaves the snapshot census. A disagreement with the snapshot census is
	// logged once per distinct pair (noteCensusDiff).
	MinionRead func() ([]MinionRow, error)
	censusDiff string
	readFail   string

	// OnFight, when set, gets one FightEnd per finished fight that took damage or lasted FightMinSec (passive: the
	// policy preview's feed, card previewfeed). It runs on the fight goroutine and must not block.
	OnFight func(FightEnd)
	// OnSummary, when set, gets a FightSummary for every finished fight (the watch minimap's fight cards). Passive.
	OnSummary func(FightSummary)
	// OnNote, when set, hears of target ignores, melee target fallbacks and nav yields (failure markers of the minimap). Passive.
	OnNote func(Note)
	// Loadout, when set, writes the rotation instead of the profile adapter (slot.go, card loadoutexec); nil = the profile.
	Loadout LoadoutFunc

	mercSt mercFieldState

	e   *env.Env
	mv  Mover
	cat Catalog

	attacking atomic.Uint32 // unit id of the current attack target (Attacking)

	povMu sync.Mutex
	pov   poverty

	snapFn  func() (*d2.Snapshot, error)
	gridFn  func(*d2.Snapshot) (panel.Grid, error) // tests; nil = the data tables
	sight   func(a, b input.Point) bool            // tests; nil = Sighter or the collision grid
	ignores map[uint32]ignoreRec                   // guarded by imu
	commit  commitState                            // target commitment and requeues (commit.go)
	rng     *rand.Rand

	keys          map[int]string                // skill id -> verified F-key
	imu           sync.RWMutex                  // guards ignores: IsIgnored runs on the ether goroutine, the fight loop writes (reach.go)
	dmu           sync.Mutex                    // guards lastDrink and heal: the guard goroutine reads them and a reflex drink writes them (reflex.go)
	board         atomic.Bool                   // a board boss run is running (SetBoard): a boss kill line says path=board
	staged        atomic.Bool                   // a boss staging portal is open: the safety ladder never casts or takes a town portal of its own (SetStaged)
	stagedYield   atomic.Pointer[StagedYieldFn] // the boss runner's retreat line while staged (SetStagedYield, stagedyield.go)
	mercWatchOff  atomic.Bool                   // a boss run turned the merc-down leave rule off (SetMercWatch, boss.Script.MercWatchOff)
	sendMu        sync.Mutex                    // one potion key at a time: a reflex drink and the fighter's own drink never race to the same potion
	lastDrink     map[PotionKind]time.Time
	drinks        []Drink    // the last few drinks with their tier (escapelog.go, dmu)
	heal          healEffect // the healing potion still working (potioneffect.go)
	manaChickenAt time.Time  // last chicken caused by the mana-burn watch (hard.go)
	lastCast      time.Time
	clog          castLog      // log-only cast outcome tracking (castlog.go)
	expect        expectLedger // cast expectations and demotion (expect.go)
	lastCastName  string       // skill of lastCast: the gap before the next cast covers ITS cast length
	lastCastSkill map[int]time.Time
	buffAt        map[int]time.Time
	buffTries     map[int]int               // consecutive casts cut by a hit, per skill (card armorcut)
	upk           upkeepState               // the state-observed upkeep driver (upkeep.go)
	upkCmp        upkeepCmp                 // shadow comparison counts (upkeepcmp.go)
	mark          markState                 // the mark driver (mark.go)
	aim           aimState                  // the point aim driver (aim.go)
	stance        stanceState               // the army stance (stance.go)
	moves         moveState                 // move driver counters (move.go)
	press         pressState                // press rows: shadow and gate counters (press.go)
	holds         map[string]map[string]int // driver -> reason -> held ticks of this fight (holds.go)
	lastDodge     time.Time
	diagMu        sync.Mutex // guards portalCast and casts (read from the bot's autopsy)
	portalCast    PortalCast
	casts         []castRec
	walking       atomic.Bool  // the bot is on a travel or quest walk (SetWalking)
	portalActAt   atomic.Int64 // clock nanos when a TownPortal action began and has not ended (PortalInFlight), 0: none
	arr           arrivalState // area change tracking for the arrival crowd rule (arrival.go)
	questCrowd    atomic.Bool  // a player-started quest chunk runs (SetQuestCrowd)
	pinned        int          // consecutive evasive moves that went nowhere (evade)
	noEvadeUntil  time.Time    // pinned: no kite or dodge before this
	retreatFailAt atomic.Int64 // clock nanos of the last crowd retreat step that went nowhere (nest.go), 0: none
	retreating    atomic.Bool  // a crowd retreat step walk is running (nest.go)
	fightDepth    atomic.Int32 // fights running now (nest.go)
	nestRefused   atomic.Int64 // Clear or Kill calls refused because a fight was already running
	mouthEvades   int          // evasive moves started inside a cave mouth (evade, FIXMOUTH2)
	mouthEvadeAt  time.Time
	mouthHold     mouthHoldState // back-off after nav.ErrMouthGate (FIXMOUTHLOOP)
	resCache      map[uint32]resEntry
	health        healthWindow
	curve         []LifeSample
	weights       DeathWeights
	listRows      map[int]int // skill id -> skilldesc ListRow (popup rows)

	leftCell     map[int]input.Screen // skill id -> left popup cell that selected it (bindleft.go)
	leftFail     map[int]time.Time    // skill id -> do not try to select it as left skill before this time
	auraFn       func(*d2.Player) (int, bool)
	auraChecked  time.Time
	auraRetryAt  time.Time // a failed apply waits until here
	auraMissAt   time.Time // last `aura missing` warning
	lastRight    int       // right skill read after the last apply try (diagnosis)
	auraArea     int
	auraDirty    bool           // death or area change: the aura must be applied again
	auraPotions  int            // healing and rejuvenation potions in the belt, read by keepAura
	auraPotKnown bool           // the snapshot had an inventory
	auraFightAt  time.Time      // the last keepAura call with a target (auraHold)
	auraCorpses  int            // corpses near the hero at the last resting aura check (AuraPref.MinCorpses)
	auraCrowd    int            // hostiles close, set by the fight loop before KeepAura (AuraPref.NeedsCrowd)
	lifePrice    lifePriceState // noteLifePrice, read by attackSkills
	necro        necroState
	trap         trapMem

	eq               *gear.Equipped // last noted gear, nil when unknown
	weaponProblem    string
	planErr          atomic.Pointer[error] // set by the caller that picks the build (SetProfileErr)
	selErr           atomic.Pointer[error] // the last profile selection failed; cleared by the next good one
	ld               loadoutState          // origin of the last rotation (slot.go)
	weaponLogged     string
	statsFn          func(uint32) (d2.Stats, error) // test seam; nil = e.Read.UnitStats
	skipWhy          string                         // last skipped-drink reason logged (noteDrinkSkip)
	skipAt           time.Time
	portalBackoff    time.Time            // no TownPortal safety action before this (diagMu)
	packDrinkBackoff time.Time            // no pack drink before this (packdrink.go, diagMu)
	evidAt           map[string]time.Time // last evidence line per rule and outcome (evidence.go, diagMu)
}

type resEntry struct {
	at  time.Time
	res [6]int
	ok  bool
}

// New builds a Fighter. mover may be nil for callers that only use Safety / Act / Buff.
func New(e *env.Env, mover Mover) *Fighter {
	f := &Fighter{
		e: e, mv: mover, cat: NewCatalog(e.Data),
		rng:           rand.New(rand.NewSource(1)),
		keys:          map[int]string{},
		lastDrink:     map[PotionKind]time.Time{},
		lastCastSkill: map[int]time.Time{},
		buffAt:        map[int]time.Time{},
		buffTries:     map[int]int{},
		leftCell:      map[int]input.Screen{},
		leftFail:      map[int]time.Time{},
		auraDirty:     true,
		resCache:      map[uint32]resEntry{},
	}
	f.snapFn = e.Snapshot
	if e.Data != nil {
		SetTables(e.Data)
	}
	return f
}

// SetCatalog replaces the game data lookup (tests; running without extracted data).
func (f *Fighter) SetCatalog(c Catalog) { f.cat = c }

// SetSeed seeds the handicap dice so runs are reproducible.
func (f *Fighter) SetSeed(seed int64) { f.rng = rand.New(rand.NewSource(seed)) }

// SetHotkeys installs a known skill-id to key mapping (e.g. after EnsureHotkeys of an earlier session).
func (f *Fighter) SetHotkeys(m map[int]string) {
	f.keys = map[int]string{}
	for k, v := range m {
		f.keys[k] = v
	}
}

// Hotkeys returns the verified skill-id to key mapping.
func (f *Fighter) Hotkeys() map[int]string {
	out := map[int]string{}
	for k, v := range f.keys {
		out[k] = v
	}
	return out
}

func (f *Fighter) tune() env.CombatTuning { return f.e.Tune.Combat }
func (f *Fighter) now() time.Time         { return f.e.Clock.Now() }
func (f *Fighter) log() *slog.Logger {
	if f.e.Log != nil {
		return f.e.Log
	}
	return slog.Default()
}

func (f *Fighter) sleep(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if d > 0 {
		f.e.Clock.Sleep(d)
	}
	return ctx.Err()
}

func ms(n int) time.Duration { return time.Duration(n) * time.Millisecond }

func (f *Fighter) emit(ev goals.Event) {
	if f.e.Emit == nil {
		return
	}
	if ev.Time.IsZero() {
		ev.Time = f.now()
	}
	f.e.Emit(ev)
}

// read returns the next in-game snapshot, waiting through loading screens.
func (f *Fighter) read(ctx context.Context) (*d2.Snapshot, error) {
	limit := f.now().Add(15 * time.Second)
	for {
		s, err := f.snapFn()
		if err != nil {
			return nil, err
		}
		if s.State == d2.StateInGame && s.Player != nil {
			return s, nil
		}
		if f.now().After(limit) {
			return nil, ErrNotInGame
		}
		if err := f.sleep(ctx, ms(f.tune().PollMs)); err != nil {
			return nil, err
		}
	}
}

func isDead(p *d2.Player) bool { return IsDead(p) }

func (f *Fighter) hostileCtx(p *d2.Player) HostileCtx {
	hc := HostileCtx{Cat: f.cat, Diff: p.Difficulty, ClassLvl: p.Level, Weights: f.deathWeights()}
	t := f.tune()
	hc.ThreatReactSec = float64(t.DodgeReactMs) / 1000
	hc.ShooterKillMin = t.ShooterKillMin
	hc.Data, hc.MonDmgPct = f.e.Data, f.e.Tune.Bot.MonDmgPct == 1
	if ol, ok := f.mv.(interface{ OffLevel(input.Point) bool }); ok {
		hc.OffLevel = func(x, y int) bool { return ol.OffLevel(input.Point{X: x, Y: y}) }
	}
	return hc
}

// ---- survival -------------------------------------------------------------------------------------------

// Safety is the pure survival decision for one snapshot (cooldowns come from the Fighter's own drink times).
func (f *Fighter) Safety(snap *d2.Snapshot) SafetyAction {
	if snap == nil || snap.Player == nil || snap.State != d2.StateInGame {
		return SafetyNone
	}
	p, t := snap.Player, f.tune()
	now := f.now()
	ready := func(k PotionKind, gap int) bool {
		at, ok := f.drunkAt(k)
		return !ok || now.Sub(at) >= ms(gap)
	}
	if ZeroLife(p) {
		// A living character with no life (V live 2026-10-28: a save written dead loads so; V live 2026-11-26, Questy: after a chicken
		// the reload read life 0/176 for minutes, the hero walked out of town and was killed in Cold Plains with three healing
		// potions in the belt, `BUG: none drunk`): decideBase returns nothing for Life <= 0, so no rule ever asked for a drink.
		// It needs a potion at once, in town too (the healer is not asked for here, the belt is).
		belt := BeltOf(snap.Inventory, f.cat)
		switch {
		case belt.Count(PotionRejuv) > 0 && ready(PotionRejuv, t.RejuvGapMs):
			return DrinkRejuv
		case belt.Count(PotionHealing) > 0 && ready(PotionHealing, t.PotionGapMs):
			return DrinkLife
		}
	}
	in := SafetyInput{
		InTown: p.InTown(), Life: p.Life, Max: p.MaxLife, Mana: p.Mana, MMax: p.MaxMana, Diff: p.Difficulty,
		Belt:       BeltOf(snap.Inventory, f.cat),
		HealReady:  ready(PotionHealing, t.PotionGapMs) && f.healAllowed(now, pct(p.Life, p.MaxLife), BeltOf(snap.Inventory, f.cat)),
		ManaReady:  ready(PotionMana, t.PotionGapMs),
		RejuvReady: ready(PotionRejuv, t.RejuvGapMs),
		Tune:       t,
	}
	in.Tune = f.safetyRule(f.profileFor(p)).apply(in.Tune) // the profile's crowd numbers (safetyrule.go), before the lines below read them
	in.Tune.DrinkManaPct = 0                               // the mana potion is the resource policy's call (below), not Decide's
	hs := Hostiles(snap, f.hostileCtx(p))
	for _, h := range hs {
		if h.Dist <= float64(t.FightRadius) {
			in.InFight = true
			break
		}
	}
	in.Softcore = !f.hardcore.Load()
	in.Walking = f.walking.Load()
	in.Staged = f.staged.Load() && f.e.Tune.Boss.Behaviour != 0
	in.Quest = f.questCrowd.Load()
	in.Crowd, in.Adjacent = Crowd(p, hs, float64(t.CrowdAdjacent))
	in.Arrival = f.arrivalCrowd(p, hs)
	if in.Arrival {
		in.CanRetreat = f.canRetreat(snap, hs)
	}
	in.CrowdFar = CrowdWithin(hs, float64(t.CrowdFarRadius))
	in.CastGuard = castGuard(f.e.Data, f.e.Tune.Bot, t, p, hs)
	if t.DangerScore != 0 && in.InFight {
		in.Danger = DangerScore(p, hs, chickenLifeOf(p, t), dangerTables, DangerParamsOf(t))
		if in.Danger.Known && in.Danger.Score >= float64(t.DangerLeaveAt)/100 {
			in.CanRetreat = f.canRetreat(snap, hs)
		}
	}
	if in.Tune.CrowdN > 0 {
		if in.Crowd >= in.Tune.CrowdN {
			in.CanRetreat = f.canRetreat(snap, hs)
		}
	}
	if snap.Inventory != nil && !f.portalBackedOff() && !f.staged.Load() {
		in.HasPortal = f.portalItem(snap) != nil
	}
	a := Decide(in)
	if a != SafetyNone && in.Danger.Known && int(in.Danger.Score*100) >= t.DangerDrinkAt && t.DangerScore != 0 {
		f.info("danger score", "score", int(in.Danger.Score*100), "damage", int(in.Danger.Damage), "headroom", int(in.Danger.Headroom), "hostiles", in.Danger.Hostiles, "action", a.String())
	}
	f.noteCastGuard(in, a)
	if a == SafetyNone && f.packDrinkWanted(snap, in) {
		a = DrinkLife // the belt is empty: drink() falls back to the pack (packdrink.go)
	}
	// Card potgrade (V, bot logs of the potsupply cells: the pack drink above never ran, 0 healing pack drinks in 8 runs):
	// with no healing potion in the belt Decide answers TownPortal below the drink line, so the pack was never reached. A
	// pack of two or more potions is refilled into the belt instead of a portal walk (combat.fightRefillN).
	if (a == TownPortal || a == SafetyNone) && f.refillWanted(snap, in) {
		a = DrinkLife
	}
	f.noteEscapeBlocked(in, a, snap)
	if why := drinkSkipReason(in, a); why != "" {
		f.noteDrinkSkip(why, in)
	}
	if a != SafetyNone {
		return a
	}
	if b := f.mercDownLeave(snap, in); b != SafetyNone {
		return b
	}
	// Amplify Damage / Iron Maiden on us: drink early, or leave when nothing is left to drink
	if in.InFight && CurseRetreat(p, t.CurseRetreatPct) {
		switch {
		case in.Belt.Count(PotionHealing) > 0 && in.HealReady:
			return DrinkLife
		case in.Belt.Count(PotionRejuv) > 0 && in.RejuvReady:
			return DrinkRejuv
		case in.Belt.Count(PotionHealing)+in.Belt.Count(PotionRejuv) == 0 && in.HasPortal:
			return TownPortal
		}
	}
	// mana potion: PotionPolicy (poor characters, melee fallback, cast budget; docs/resource.md)
	if p.MaxMana > 0 && in.ManaReady {
		ri := f.resInputSnap(snap)
		d := resource.PotionPolicy(ri, f.rtune())
		if p.Difficulty != d2.Normal {
			d = resource.PotionPolicyHell(ri, f.rtune(), f.hellCtx(snap, Hostiles(snap, f.hostileCtx(p))))
		}
		if d.Drink == resource.PotionMana {
			return DrinkMana
		}
	}
	return SafetyNone
}

// Act carries a survival action out. Drinking presses the belt key of a column holding that potion; TownPortal
// right-clicks the scroll or tome in the inventory; Chicken leaves the game.
func (f *Fighter) Act(ctx context.Context, a SafetyAction) error {
	switch a {
	case SafetyNone:
		return nil
	case DrinkLife, DrinkMana, DrinkRejuv:
		return f.drink(ctx, a)
	case TownPortal:
		f.portalActAt.Store(f.now().UnixNano())
		defer f.portalActAt.Store(0)
		if f.Portal != nil {
			// the portal override has no drink of its own: openPortalTries drinks before the cast, this path must too (Questy death 15)
			f.drinkIfDue(ctx)
			return f.Portal(ctx)
		}
		return f.openPortal(ctx)
	case Chicken:
		return f.leave(ctx)
	case CrowdRetreat, CrowdAbandon:
		return f.crowdAct(ctx, a)
	}
	return nil
}

func (f *Fighter) drink(ctx context.Context, a SafetyAction) error {
	f.sendMu.Lock()
	defer f.sendMu.Unlock()
	return f.drinkMode(ctx, a, false)
}

// drinkBelt is drink without the pack fallback and without the lock: ReflexDrink holds sendMu.
func (f *Fighter) drinkBelt(ctx context.Context, a SafetyAction) error {
	return f.drinkMode(ctx, a, true)
}

// errNoBeltColumn: the belt has no potion of the kind and the reflex may not open the pack.
var errNoBeltColumn = errors.New("combat: no belt column")

func (f *Fighter) drinkMode(ctx context.Context, a SafetyAction, beltOnly bool) error {
	snap, err := f.read(ctx)
	if err != nil {
		return err
	}
	kind := map[SafetyAction]PotionKind{DrinkLife: PotionHealing, DrinkMana: PotionMana, DrinkRejuv: PotionRejuv}[a]
	belt := BeltOf(snap.Inventory, f.cat)
	if !beltOnly && kind == PotionHealing && f.refillOK(snap, belt) && f.refillVisit(ctx, snap, kind) > 0 {
		return nil // the belt drinks by hotkey on the next tick
	}
	// an emergency takes the strongest potion, a scratch the weakest
	best := a == DrinkRejuv || pct(snap.Player.Life, snap.Player.MaxLife) < f.tune().DrinkRejuvPct
	lp := pct(snap.Player.Life, snap.Player.MaxLife)
	col, ok := belt.ColumnFor(kind, best)
	if he := f.healNow(); kind == PotionHealing && he.active(f.now()) && lp >= f.tune().PotionEmergencyPct {
		// a potion is still working: only a higher tier is worth it, the lowest of those
		if col, ok = belt.ColumnAbove(kind, he.Tier); !ok {
			f.log().Debug("combat potion: one is still working, waiting", "tier", he.Tier)
			return nil
		}
	}
	if !ok {
		if beltOnly {
			return errNoBeltColumn
		}
		if kind == PotionHealing || kind == PotionRejuv {
			if pct(snap.Player.Life, snap.Player.MaxLife) < packDrinkLine(f.tune()) {
				return f.drinkFromPack(ctx, snap, kind)
			}
		}
		return ErrNoPotion
	}
	if err := f.e.In.Key(strconv.Itoa(col + 1)); err != nil {
		return err
	}
	f.noteDrunk(kind, belt.Cols[col].Tier, snap.Player.Class)
	f.info("potion", "kind", kind.String(), "col", col+1, "life", snap.Player.Life, "mana", snap.Player.Mana)
	f.emit(goals.Event{Type: goals.EvPotion, Potion: kind.String(),
		Message: "Drank a " + kind.String() + " potion at " + strconv.Itoa(pct(snap.Player.Life, snap.Player.MaxLife)) + "% life"})
	return nil
}

// SetStaged says a boss staging portal is open: while set, Safety offers no town portal (or crowd abandon) of its own, so a
// boss fight is not ended by the escape portal; the encounter row's retreat and its chicken line decide (review G1, G2).
func (f *Fighter) SetStaged(on bool) { f.staged.Store(on) }

// SetHardcore tells the fighter the hero's resolved mode (the bot calls it where the mode is resolved); the profile's
// safety rule is then read through SafetyRule.ForMode. Rows without a modes.hardcore block are unchanged.
func (f *Fighter) SetHardcore(on bool) { f.hardcore.Store(on) }

// Hardcore reports the mode last given to SetHardcore (false until then).
func (f *Fighter) Hardcore() bool { return f != nil && f.hardcore.Load() }

// safetyRule is the profile's safety rule for the hero's mode. A broken hardcore block cannot happen after load
// (validateSafety runs ForMode at load); if it does the plain rule stays.
func (f *Fighter) safetyRule(p *Profile) *SafetyRule {
	if !f.hardcore.Load() {
		return p.Safety
	}
	if r, err := p.Safety.ForMode("hardcore"); err == nil {
		return r
	}
	return p.Safety
}

// SetBoard says a board boss run owns the fight (set by the runner around the boss script, docs/journal.md "Path"): a boss
// kill logged while it is set carries path=board, otherwise path=leveler (the leveler's plain clear met the boss).
func (f *Fighter) SetBoard(on bool) { f.board.Store(on) }

// killPath is the path field of a boss kill line.
func (f *Fighter) killPath() string {
	if f.board.Load() {
		return "board"
	}
	return "leveler"
}

// SetMercWatch switches the merc-down leave rule (mercDownLeave) on or off; a boss script with MercWatchOff turns it off for
// its run (card mercchores).
func (f *Fighter) SetMercWatch(on bool) { f.mercWatchOff.Store(!on) }

// Staged reports SetStaged.
func (f *Fighter) Staged() bool { return f.staged.Load() }

// Antidotes is the number of antidote potions in the belt.
func (f *Fighter) Antidotes(snap *d2.Snapshot) int {
	return BeltOf(snap.Inventory, f.cat).Count(PotionAntidote)
}

// AntidotesHeld is Antidotes plus the pack: what Antidote can drink (the boss view reads it, review G3).
func (f *Fighter) AntidotesHeld(snap *d2.Snapshot) int {
	n := f.Antidotes(snap)
	if snap.Inventory == nil {
		return n
	}
	for i := range snap.Inventory.Items {
		if u := &snap.Inventory.Items[i]; u.Item != nil && u.Item.Where == d2.ContInventory && f.cat.Item(u.Class).Potion == PotionAntidote {
			n++
		}
	}
	return n
}

// Antidote drinks one antidote potion from the belt, else from the pack (ErrNoPotion when there is none). Poison is cured by the state
// ending, so the caller checks Player.Poisoned afterwards.
func (f *Fighter) Antidote(ctx context.Context) error {
	snap, err := f.read(ctx)
	if err != nil {
		return err
	}
	col, ok := BeltOf(snap.Inventory, f.cat).ColumnFor(PotionAntidote, false)
	if !ok {
		// the belt planner has no antidote column, so a bought antidote lands in the pack (review G3)
		if f.packPotion(snap, PotionAntidote) == nil {
			return ErrNoPotion
		}
		f.sendMu.Lock()
		defer f.sendMu.Unlock()
		return f.drinkFromPack(ctx, snap, PotionAntidote)
	}
	if err := f.e.In.Key(strconv.Itoa(col + 1)); err != nil {
		return err
	}
	f.noteDrunk(PotionAntidote, 0, 0)
	f.info("potion", "kind", PotionAntidote.String(), "col", col+1, "poisoned", snap.Player.Poisoned())
	f.emit(goals.Event{Type: goals.EvPotion, Potion: PotionAntidote.String(), Message: "Drank an antidote potion"})
	return nil
}

func (f *Fighter) info(msg string, args ...any) { f.log().Info("combat "+msg, args...) }

func (f *Fighter) leave(ctx context.Context) error {
	if f.Leave != nil {
		return f.Leave(ctx)
	}
	// UNVERIFIED placeholder: Esc menu, then the Save and Exit row (internal/launch/oog_table.go BtnSaveAndExit).
	if err := f.e.In.Key("esc"); err != nil {
		return err
	}
	if err := f.sleep(ctx, 500*time.Millisecond); err != nil {
		return err
	}
	return f.e.In.Click(input.Left, 400, 315)
}

// objTownPortal is the town portal object class (objects.txt "Portal"; id U, as in internal/town/acts.go).
const objTownPortal = 59

const portalAttempts = 3

// openPortal casts Town Portal from the scroll or tome in the inventory panel. Each attempt rereads the inventory,
// makes sure the panel is open (the "i" key toggles, so it is only pressed when the UI flag is off), clicks the
// item centre computed with the same screen-offset layout the town agent uses, closes the panels and checks that
// the cast happened (portal object next to the player, or the scroll gone).
//
// History: BOSSLIVE (2026-10-29) failed 5 times with "pointer is not over the portal scroll". Cause (V by code
// reading, not re-run live): the old click point used the raw 640x480 inventory.txt cell without the (screen-640,
// screen-480)/2 offset of an 800x600 window, so it never hit the item, and the check compared s.Hovered.ID (the
// world selection, which is not set by inventory items, U) with the item id, which can never match. The hover
// check is gone; success is verified from the game state instead.
func (f *Fighter) openPortal(ctx context.Context) error {
	start := f.now()
	f.diagMu.Lock()
	f.portalCast = PortalCast{Started: true, Start: start}
	f.diagMu.Unlock()
	err := f.openPortalTries(ctx)
	f.diagMu.Lock()
	f.portalCast.Dur, f.portalCast.OK = f.now().Sub(start), err == nil
	f.diagMu.Unlock()
	return err
}

func (f *Fighter) openPortalTries(ctx context.Context) error {
	var last error
	for try := 0; try < portalAttempts; try++ {
		if try > 0 {
			f.e.In.CloseAll()
			if err := f.sleep(ctx, 300*time.Millisecond); err != nil {
				return err
			}
		}
		f.drinkIfDue(ctx)
		before := f.portalScrolls()
		done, err := f.portalAttempt(ctx)
		if done {
			return nil
		}
		if errors.Is(err, ErrNoPortal) || ctx.Err() != nil {
			return err
		}
		last = err
		f.log().Info(fmt.Sprintf("portal: attempt %d failed because %s scrolls=%d->%d", try+1,
			strings.TrimPrefix(err.Error(), "combat: "), before, f.portalScrolls()))
	}
	// An emergency re-fires every tick; three clicks every few seconds only burn scrolls and time.
	f.diagMu.Lock()
	f.portalBackoff = f.now().Add(portalBackoff)
	f.diagMu.Unlock()
	return fmt.Errorf("combat: town portal not opened after %d tries: %w", portalAttempts, last)
}

// drinkIfDue drinks a healing potion before a portal try when life is under the drink line, a hostile is in reach and
// the potion is ready. A cast is a blocking sequence of about 2 s per try (6 s for three failed tries) that Safety
// cannot interrupt; Stony Field i4 and Dark Wood i5 (2026-10-30) died inside it with potions in the belt.
func (f *Fighter) drinkIfDue(ctx context.Context) {
	snap, err := f.snapFn()
	if err != nil || snap == nil || snap.Player == nil || snap.State != d2.StateInGame || snap.Player.InTown() {
		return
	}
	p, t := snap.Player, f.tune()
	if pct(p.Life, p.MaxLife) >= t.DrinkLifePct {
		return
	}
	if BeltOf(snap.Inventory, f.cat).Count(PotionHealing) == 0 {
		// BELTFIX: an empty belt but a pack potion at critical life is drunk from the pack before the cast
		if pct(p.Life, p.MaxLife) < t.DrinkRejuvPct && f.packPotion(snap, PotionHealing) != nil && f.drink(ctx, DrinkLife) != nil {
			f.info("potion: pack drink before the portal cast failed")
		}
		return
	}
	if at, ok := f.drunkAt(PotionHealing); ok && f.now().Sub(at) < ms(t.PotionGapMs) {
		return
	}
	if !f.healAllowed(f.now(), pct(p.Life, p.MaxLife), BeltOf(snap.Inventory, f.cat)) {
		return
	}
	for _, h := range Hostiles(snap, f.hostileCtx(p)) {
		if h.Dist <= float64(t.FightRadius) {
			if err := f.drink(ctx, DrinkLife); err != nil {
				f.info("potion: drink during the portal cast failed", "err", err)
			}
			return
		}
	}
}

// portalBackoff is how long a failed cast (all tries) silences the TownPortal safety action, so the fight falls
// back to potions, retreat and the chicken rule instead of retrying the same clicks.
const portalBackoff = 30 * time.Second

func (f *Fighter) portalBackedOff() bool {
	f.diagMu.Lock()
	defer f.diagMu.Unlock()
	return f.now().Before(f.portalBackoff)
}

// portalScrolls is the number of casts the pack holds: scrolls plus tome quantity (-1 when unreadable).
func (f *Fighter) portalScrolls() int {
	s, err := f.snapFn()
	if err != nil || s == nil || s.Inventory == nil {
		return -1
	}
	n := 0
	for i := range s.Inventory.Items {
		u := &s.Inventory.Items[i]
		if u.Item == nil || u.Item.Where != d2.ContInventory || !f.cat.Item(u.Class).Portal {
			continue
		}
		n += f.portalQty(u)
	}
	return n
}

// portalQty is the casts left in one portal item (PortalQty with the fighter's stats source).
func (f *Fighter) portalQty(u *d2.Unit) int { return PortalQty(u, f.cat, f.stats()) }

// stats is the fighter's stat source: the test seam, else the reader, else none.
func (f *Fighter) stats() Stats {
	switch {
	case f.statsFn != nil:
		return f.statsFn
	case f.e.Read != nil:
		return f.e.Read.UnitStats
	}
	return nil
}

func (f *Fighter) portalAttempt(ctx context.Context) (bool, error) {
	snap, err := f.read(ctx)
	if err != nil {
		return false, err
	}
	it := f.portalItem(snap)
	if it == nil {
		return false, ErrNoPortal
	}
	if done, handled, err := f.portalByVerb(ctx, it); handled {
		return done, err
	}
	grid, err := f.inventoryGrid(snap)
	if err != nil {
		return false, err
	}
	if !snap.UI.Open(d2.UIInventory) {
		if err := f.e.In.Key("i"); err != nil {
			return false, err
		}
		if !f.waitUI(ctx, d2.UIInventory) {
			return false, errors.New("combat: inventory panel did not open")
		}
	}
	defer f.e.In.CloseAll()
	w, h := f.itemSize(it.Class)
	c := grid.ItemCenter(it.Item.GX, it.Item.GY, w, h)
	if err := f.e.In.MoveMouse(c.X, c.Y); err != nil {
		return false, err
	}
	if err := f.sleep(ctx, 100*time.Millisecond); err != nil {
		return false, err
	}
	if err := f.e.In.Click(input.Right, c.X, c.Y); err != nil {
		return false, err
	}
	for i := 0; i < 6; i++ {
		if err := f.sleep(ctx, 150*time.Millisecond); err != nil {
			return false, err
		}
		s, err := f.snapFn()
		if err != nil || s.Player == nil {
			continue
		}
		if portalCast(s, it) {
			f.info("town portal cast", "item", it.ID, "gx", it.Item.GX, "gy", it.Item.GY, "at", c)
			return true, nil
		}
	}
	return false, errors.New("combat: no portal appeared after the click")
}

// portalItem is the first scroll or non-empty tome in the main pack.
func (f *Fighter) portalItem(snap *d2.Snapshot) *d2.Unit { return PortalSource(snap, f.cat, f.stats()) }

// portalCast is true when the cast is visible: a portal object within 25 subtiles of the player, or the scroll's
// unit no longer in the pack. A tome only shows through the object (its quantity is not read here).
func portalCast(s *d2.Snapshot, it *d2.Unit) bool {
	for _, o := range s.Objects {
		if o.Class == objTownPortal && math.Hypot(float64(o.X-s.Player.X), float64(o.Y-s.Player.Y)) < 25 {
			return true
		}
	}
	if s.Inventory != nil {
		for _, u := range s.Inventory.Items {
			if u.ID == it.ID {
				return false
			}
		}
		return true
	}
	return false
}

func (f *Fighter) waitUI(ctx context.Context, idx int) bool {
	for i := 0; i < 8; i++ {
		if f.sleep(ctx, 150*time.Millisecond) != nil {
			return false
		}
		if s, err := f.snapFn(); err == nil && s.UI.Open(idx) {
			return true
		}
	}
	return false
}

func (f *Fighter) itemSize(class int) (w, h int) {
	if db := f.e.Data; db != nil && class >= 0 && class < len(db.Items) && db.Items[class].Width > 0 {
		return db.Items[class].Width, db.Items[class].Height
	}
	return 1, 1
}

// inventoryGrid is the backpack grid of the player's class in the current window size (800x600 when unread).
func (f *Fighter) inventoryGrid(s *d2.Snapshot) (panel.Grid, error) {
	if f.gridFn != nil {
		return f.gridFn(s)
	}
	if f.e.Data == nil {
		return panel.Grid{}, errors.New("combat: no game data for the inventory layout")
	}
	scr := panel.Pt{X: s.Screen.X, Y: s.Screen.Y}
	if scr.X <= 0 || scr.Y <= 0 {
		scr = panel.Pt{X: 800, Y: 600}
	}
	l, err := panel.NewLayout(f.e.Data, s.Player.Class, scr, true)
	if err != nil {
		return panel.Grid{}, err
	}
	return l.Inventory, nil
}

// ---- buffs ----------------------------------------------------------------------------------------------

// Buff casts the armors and shields that are due (buffDue: the state when it is readable, else the recast clock).
// It runs on the bot's need-buff edges (new game, back from town, death) and, for a long fight, from the fight loop
// (fightBuff).
func (f *Fighter) Buff(ctx context.Context) error {
	snap, err := f.read(ctx)
	if err != nil {
		return err
	}
	if _, err := f.KeepAura(ctx, snap, nil, true); err != nil {
		return err
	}
	_, err = f.buffPass(ctx, snap)
	return err
}

// modeGetHit is declared in hard.go (V-d2d DRILLS15 M2). modeCast is the stock D2 cast mode (S, U live: the
// armorcut recipe records it).
const (
	modeCast = 10
	// buffTriesMax bounds the immediate retries of a buff cut by hit recovery; the state check (absent = recast) and
	// the clock take over after that.
	buffTriesMax = 3
)

// buffPass casts what buffDue says is missing, one cast per group, and reports whether it cast. A cast during which
// the player was in hit recovery is treated as cut (card armorcut, DRILLS26 D26-A: the 232.4 s recast left the old
// armor to end): the cast time is not recorded, so the next pass retries at once, at most buffTriesMax times and only
// while the mana covers the cost. Nothing is cast while the player is in hit recovery or still casting.
func (f *Fighter) buffPass(ctx context.Context, snap *d2.Snapshot) (cast bool, err error) {
	p := snap.Player
	if p.Mode == modeGetHit || p.Mode == modeCast {
		return false, nil
	}
	known := KnownSkills(p, f.cat, f.keys)
	mana := p.Mana
	has := func(n string) bool { _, ok := known[n]; return ok }
	prof := f.profileFor(p)
	mode := f.upkeepMode()
	var curses map[string]bool // a Necromancer's curses are cast at monsters, never as a buff at the own feet
	if nd := prof.Necro; nd != nil {
		curses = nd.curseSet()
	}
	for _, group := range f.rotationFor(p, prof, has).Groups() {
		for _, name := range group {
			sp, ok := known[name]
			if !ok || (sp.Key == "" && p.RightSkill != sp.ID) || !f.wornOK(snap, prof, name) {
				continue
			}
			mark := curses[name]
			if mode == 2 {
				mark = f.upkeepIsMark(sp) || prof.isMarkRow(name)
			} else if mode == 1 && mark != f.upkeepIsMark(sp) {
				f.upkeepShadow(sp, "mark", mark, !mark)
				f.upkCmp.note(cmpBuff, false)
			}
			if mark {
				continue
			}
			due := f.buffDue(p, sp)
			if mode == 2 {
				due = f.upkeepDue(p, sp)
			} else if mode == 1 {
				d := f.upkeepDue(p, sp)
				if mark == f.upkeepIsMark(sp) { // a curse split already counted this skill as a disagreement
					f.upkCmp.note(cmpBuff, d == due)
				}
				if d != due {
					f.upkeepShadow(sp, "due", due, d)
				} else {
					delete(f.upk.shadowLast, sp.ID)
				}
			}
			if !due {
				break
			}
			if sp.Cost > mana {
				break
			}
			if mode == 2 && !f.upkeepBudget(p, prof, sp, mana) {
				break
			}
			prev, hadPrev := f.buffAt[sp.ID]
			if err := f.cast(snap, sp, input.Point{X: p.X, Y: p.Y}); err != nil {
				return cast, err
			}
			cast = true
			f.buffAt[sp.ID] = f.now()
			mana -= sp.Cost
			if f.upk.inFight {
				f.upk.fightUpkeeps++
			}
			f.info("buff", "skill", sp.Name)
			cut, serr := f.watchCast(ctx, ms(f.tune().CastGapMs)+ms(400))
			if serr != nil {
				return cast, serr
			}
			if cut && f.buffTries[sp.ID] < buffTriesMax {
				f.buffTries[sp.ID]++
				if hadPrev {
					f.buffAt[sp.ID] = prev
				} else {
					delete(f.buffAt, sp.ID)
				}
				f.info("buff cut by a hit, will retry", "skill", sp.Name, "try", f.buffTries[sp.ID])
			} else {
				f.buffTries[sp.ID] = 0
			}
			break
		}
	}
	return cast, nil
}

// watchCast sleeps d in poll steps and reports whether the player was in hit recovery meanwhile (the cast is cut).
func (f *Fighter) watchCast(ctx context.Context, d time.Duration) (cut bool, err error) {
	step := max(ms(f.tune().PollMs), 50*time.Millisecond)
	for left := d; left > 0; left -= step {
		if err := f.sleep(ctx, min(step, left)); err != nil {
			return cut, err
		}
		if f.snapFn == nil {
			continue
		}
		if s, e := f.snapFn(); e == nil && s != nil && s.Player != nil && s.Player.Mode == modeGetHit {
			cut = true
		}
	}
	return cut, nil
}

// fightBuff is the buff check of the fight loop (SKARMOR B1, card fixbuff): Buff otherwise runs only on need-buff
// edges, so inside one long clear an armor with a real duration (Frozen Armor 120 s) lapsed. It is a clock comparison
// per tick on the snapshot the loop already has. Casting is skipped where the portal cast is already refused: with
// crowdAdjacentMax or more attackers in reach the buff cast is cut (a hit interrupts a buff, V run decomp28 Q6; the TP cast is not, so this count is a buff rule only).
func (f *Fighter) fightBuff(ctx context.Context, snap *d2.Snapshot, hs []Target) (bool, error) {
	if len(f.profileFor(snap.Player).Buffs) == 0 {
		return false, nil
	}
	if _, adj := Crowd(snap.Player, hs, float64(f.tune().CrowdAdjacent)); adj >= crowdAdjacentMax {
		return false, nil
	}
	return f.buffPass(ctx, snap)
}

// ---- casting --------------------------------------------------------------------------------------------

// swinger is implemented by a backend that attacks a unit by id instead of with a pixel click (the d2d channel,
// d2dcombat.Input.Swing). V live (palmelee): on lockstep d2d a bare left click on a monster never attacked, because a
// click acts on the unit under the pointer of the previous frame and the pointer had not been moved there.
type swinger interface {
	Swing(skill int, at input.Point) error
}

// idCaster is implemented by a backend that casts a right-hand skill by its id with no hotkey (the d2d channel): an
// attack skill learned mid-game is usable at once, before the next hotkey binding (palzeal).
type idCaster interface {
	CastSkill(skill int, at input.Point) error
}

func (f *Fighter) castsByID() bool { _, ok := f.e.In.(idCaster); return ok }

// holdClicker is implemented by input.Game: press the button, keep it down for d, release.
type holdClicker interface {
	HoldClick(b input.Button, x, y int, d time.Duration) error
}

func (f *Fighter) cast(snap *d2.Snapshot, sp SkillSpec, at input.Point) error {
	cause := f.expectCause(snap.Player, sp, at)
	delivered, err := f.deliverCast(snap.Player, sp, at) // input.planner on: one cast request (castdeliver.go)
	left := sp.Hand == HandLeft || sp.ID == meleeSpec().ID
	sw, swings := f.e.In.(swinger)
	switch {
	case delivered:
	case left && swings:
		err = sw.Swing(sp.ID, at)
	case left:
		s := screenOf(snap, at)
		if hc, ok := f.e.In.(holdClicker); ok && sp.Hold {
			err = hc.HoldClick(input.Left, s.X, s.Y, f.pressSlice(snap.Player, sp))
		} else {
			err = f.e.In.Click(input.Left, s.X, s.Y)
		}
	case sp.Key != "":
		err = f.e.In.CastAt(sp.Key, at)
	case snap.Player.RightSkill == sp.ID:
		s := screenOf(snap, at)
		err = f.e.In.Click(input.Right, s.X, s.Y)
	case f.castsByID():
		err = f.e.In.(idCaster).CastSkill(sp.ID, at)
	default:
		return ErrNoHotkey
	}
	f.lastCast, f.lastCastName = f.now(), sp.Name
	f.lastCastSkill[sp.ID] = f.lastCast
	f.noteCast(sp.ID, f.lastCast)
	f.castLogStart(snap, sp)
	f.expectRecord(snap.Player, sp, cause)
	f.upk.noteCast()
	return err
}

// holdFor is how long a hold skill keeps the left button down per tick.
func (f *Fighter) holdFor(p *d2.Player) time.Duration {
	if m := f.profileFor(p).Melee; m != nil && m.HoldMs > 0 {
		return ms(m.HoldMs)
	}
	return 600 * time.Millisecond
}

// profileFor is the combat profile of the character (classdata.go).
// A character without a profile gets noProfile (no band, no key: nothing is cast) and the error is kept until the next
// good selection: Clear and Kill refuse to fight while ProfileErr is set, the runner parks the hero in town and the
// invariant monitor counts it (no-combat-profile).
func (f *Fighter) profileFor(p *d2.Player) *Profile {
	pr, err := SelectProfile(p, f.cat, f.Build)
	if err != nil {
		f.selErr.Store(&err)
		return noProfile
	}
	if f.selErr.Load() != nil { // one bad read must not stop the fighting for the rest of the game
		f.selErr.Store(nil)
	}
	return pr
}

var noProfile = &Profile{Class: "none"}

// ProfileErr is the reason the fighter has no combat profile (class.go's plan error, else the last failed selection),
// nil when it has one.
func (f *Fighter) ProfileErr() error {
	if e := f.planErr.Load(); e != nil {
		return *e
	}
	if e := f.selErr.Load(); e != nil {
		return *e
	}
	return nil
}

// CheckProfile selects the profile for p now and returns ProfileErr: the runner asks every tick, so a hero without a
// profile is known before the first fight and a profile that resolves again clears the selection error.
func (f *Fighter) CheckProfile(p *d2.Player) error {
	if p != nil {
		f.profileFor(p)
	}
	return f.ProfileErr()
}

// SetProfileErr records (or with nil clears) the plan error of the caller that picks the build (a table of another
// class, a table without a combat key). A selection error is not touched: the next selection decides it.
func (f *Fighter) SetProfileErr(err error) {
	if err == nil {
		f.planErr.Store(nil)
		return
	}
	f.planErr.Store(&err)
}

// refuseNoProfile is the error Clear and Kill return instead of fighting on a guess. A selection error alone is tried
// again on the snapshot of now first: the caller may not be the runner whose tick clears it (review 14 H5).
func (f *Fighter) refuseNoProfile() error {
	if f.selErr.Load() != nil && f.planErr.Load() == nil && f.snapFn != nil {
		if s, err := f.snapFn(); err == nil && s != nil && s.Player != nil {
			f.profileFor(s.Player)
		}
	}
	if err := f.ProfileErr(); err != nil {
		return fmt.Errorf("combat: not fighting without a combat profile: %w", err)
	}
	return nil
}

// MeleeClass reports whether p fights with a melee profile (the profile's melee block, data, not a class check).
func (f *Fighter) MeleeClass(p *d2.Player) bool {
	return f != nil && p != nil && f.profileFor(p).MeleeClass()
}

// ProfileClass is the class key of the combat profile p fights with ("" without one); boss encounter rows match on it.
func (f *Fighter) ProfileClass(p *d2.Player) string {
	if f == nil || p == nil {
		return ""
	}
	if pr := f.profileFor(p); pr != noProfile {
		return pr.Class
	}
	return ""
}

// attackSkills lists the usable attack skills in preference order. A right-hand skill must be bound to a key or
// already selected; a left-hand skill needs the left popup (SetListRows) or to be selected already, and a left skill
// that is not selected costs the profile's mana reserve on top, so the choice does not flip at the cost line.
func (f *Fighter) attackSkills(p *d2.Player) []SkillSpec {
	known := KnownSkills(p, f.cat, f.keys)
	pr := f.profileFor(p)
	reserve := 0
	if pr.Melee != nil {
		reserve = pr.Melee.ManaReserve
	}
	var out []SkillSpec
	for _, name := range f.rotationFor(p, pr, func(n string) bool { _, ok := known[n]; return ok }).Names(delivery.RoleAttack) {
		sp, ok := known[name]
		if !ok && name == meleeSpec().Name {
			// The skill dump may omit the basic attack (live 2026-11-09: known had no Attack), yet it is always usable
			// and is the only attack left when gear rules out the build's skill (Smite needs a shield).
			sp, ok = meleeSpec(), true
		}
		if !ok || (pr.costsLife(name) && !f.lifePriceOK()) {
			continue
		}
		if sp.Hand == HandLeft {
			if p.LeftSkill != sp.ID {
				// A swinger backend attacks by skill id: the left hand need not hold it (fight.go), so no popup rows are needed.
				if _, swings := f.e.In.(swinger); !swings && (len(f.listRows) == 0 || f.now().Before(f.leftFail[sp.ID])) {
					continue
				}
				if sp.Cost > 0 {
					sp.Cost += reserve
				}
			}
		} else if sp.Key == "" && p.RightSkill != sp.ID && !f.castsByID() {
			continue
		}
		out = append(out, pr.withRecast(sp))
	}
	return f.gearFilter(p, out)
}

func (f *Fighter) skillReady(sp SkillSpec) bool {
	if sp.Delay == 0 {
		return true
	}
	at, ok := f.lastCastSkill[sp.ID]
	return !ok || f.now().Sub(at) >= sp.Delay
}

// refineResists replaces the monstats resistances of a target with the live stat list (curses; no monster difficulty penalty, Q10).
func (f *Fighter) refineResists(t *Target, diff d2.Difficulty) {
	now := f.now()
	if c, ok := f.resCache[t.Unit.ID]; ok && now.Sub(c.at) < 1500*time.Millisecond {
		if c.ok {
			t.Res, t.HasRes = c.res, true
		}
		return
	}
	e := resEntry{at: now}
	if f.e.Mem != nil && f.e.Read != nil {
		if sl, err := readU32(f.e, t.Unit.Addr+0x5C); err == nil && sl != 0 {
			if st, err := f.e.Read.ReadStatList(sl); err == nil && len(st) > 0 {
				e.res, e.ok = ResistsFromStats(st, t.Mon, diff), true
			}
		}
	}
	f.resCache[t.Unit.ID] = e
	if e.ok {
		t.Res, t.HasRes = e.res, true
	}
}

func readU32(e *env.Env, addr uint32) (uint32, error) {
	var b [4]byte
	if err := e.Mem.ReadAt(b[:], addr); err != nil {
		return 0, err
	}
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24, nil
}

func staticFloor(t env.CombatTuning, d d2.Difficulty) int {
	switch d {
	case d2.Hell:
		return t.StaticFloorHell
	case d2.Nightmare:
		return t.StaticFloorNM
	}
	return t.StaticFloorNorm
}

// drinkSkipReason says why no healing potion is being drunk although life is under the drink line in a fight ("" when
// one is, or when there is nothing to explain). The potion bug triage (docs/potion-bug.md) needs it: the soak log had
// "none drunk" deaths with no hint of which rule held the drink back.
func drinkSkipReason(in SafetyInput, a SafetyAction) string {
	if in.InTown || !in.InFight || in.Max <= 0 || in.Life <= 0 || pct(in.Life, in.Max) >= in.Tune.DrinkLifePct {
		return ""
	}
	switch a {
	case DrinkLife, DrinkRejuv:
		return ""
	case SafetyNone:
		switch {
		case in.Belt.Count(PotionHealing)+in.Belt.Count(PotionRejuv) == 0:
			return "no healing potion in the belt"
		case !in.HealReady && !in.RejuvReady:
			return "potion cooldown"
		}
		return "no rule asks for a drink"
	}
	return "chose " + a.String() + " first"
}

func (b Belt) String() string {
	return fmt.Sprintf("hp=%d mp=%d rv=%d", b.Count(PotionHealing), b.Count(PotionMana), b.Count(PotionRejuv))
}

// noteDrinkSkip logs a skipped drink, at most once per reason and 2 s.
func (f *Fighter) noteDrinkSkip(why string, in SafetyInput) {
	now := f.now()
	f.diagMu.Lock()
	if why == f.skipWhy && now.Sub(f.skipAt) < 2*time.Second {
		f.diagMu.Unlock()
		return
	}
	f.skipWhy, f.skipAt = why, now
	f.diagMu.Unlock()
	f.log().Info(fmt.Sprintf("potion: not drinking because %s life=%d%% belt=%s", why, pct(in.Life, in.Max), in.Belt))
}

// noteCastRefused logs, at most every 2 s per reason, that the portal guard refused a town portal cast (the survival
// action then is a potion or leaving the game).
func (f *Fighter) noteCastRefused(why string, in SafetyInput) {
	why = "portal cast refused: " + why
	now := f.now()
	f.diagMu.Lock()
	if why == f.skipWhy && now.Sub(f.skipAt) < 2*time.Second {
		f.diagMu.Unlock()
		return
	}
	f.skipWhy, f.skipAt = why, now
	f.diagMu.Unlock()
	f.log().Info(fmt.Sprintf("%s life=%d%% mode=%d", why, pct(in.Life, in.Max), in.CastGuard.Mode))
}
