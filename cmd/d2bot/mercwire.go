package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2denv"
	"d2lod-bot/internal/d2dinput"
	"d2lod-bot/internal/d2dmerc"
	"d2lod-bot/internal/d2dsrc"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/merc"
	"d2lod-bot/internal/nav"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/resource"
	"d2lod-bot/internal/supply"
	"d2lod-bot/internal/task"
)

// Merc wiring for the d2d bot loop (docs/merc-wire.md). Everything here is behind the knob merc.enabled (default 0):
// with it off no seam is wrapped, task.MercAlive stays nil and the bot behaves byte for byte as before.
//
// How it hooks in without touching d2dbackend.go: init() wraps d2dSeams.Town, so the wrapper sees whatever town
// package is installed there (by an init() in an earlier-sorted file or the var initialiser; a later-sorted init()
// that overwrites d2dSeams.Town would drop the wrapper: call installMercSeam(&d2dSeams) after it then).

const (
	mercStateTTL  = 5 * time.Second // how long a read of the merc is reused (each read is a full d2d snapshot)
	mercLineEvery = time.Minute
)

// Claimer takes the free Rogue from Kashya. d2dmerc.Claimer implements it (V-d2d). granted false with a nil error:
// a merc was already owned, the reward is gone and nothing more is to be done.
type Claimer interface {
	ClaimFreeRogue(ctx context.Context) (granted bool, err error)
}

// Reviver revives the dead merc at the hireling NPC and returns the gold paid. d2dmerc.Reviver implements it (U).
type Reviver interface {
	Revive(ctx context.Context) (paid int, err error)
}

// QuoteProber reads the revive price from the NPC menu without paying (d2dmerc.Reviver.Probe).
type QuoteProber interface {
	Probe(ctx context.Context) (quote int, err error)
}

// GoldBank takes gold out of the stash into the pack. *town.Town implements it. The revive pays from the pack only (V:
// d2dmerc.Reviver compares the quote with the pack gold, and banking keeps the pack at the keep line, 1100 at clvl 16,
// below a 1920 price), so the stash part of the purse has to be fetched first.
type GoldBank interface {
	WithdrawGold(ctx context.Context, amount int) error
}

// Hirer drives the Act 2 hire window. No d2d implementation exists yet (the rows are only readable on screen, docs/d2d-probes.md
// section 4), so production wiring leaves it nil and the hire step does nothing; tests use a fake.
type Hirer interface {
	// Window opens the hireling's window and reads its rows (name, level, aura, price). The window stays open.
	Window(ctx context.Context) ([]merc.HireOffer, error)
	// Hire clicks a row and returns the gold actually paid.
	Hire(ctx context.Context, row int) (paid int, err error)
	Unequip(ctx context.Context, slot merc.Slot) error
	Close(ctx context.Context) error
}

const areaLutGholein = 40 // levels.txt id (V)

// hireQuote is the Desert Mercenary price used only to size the gold farm: the dearest row a hero of this level can be
// offered (plandata.HirePriceRange, V: Normal 350 floor, 455 at clvl 12, 875 at clvl 20). An unknown difficulty sizes
// the farm for the Normal floor.
func hireQuote(p *d2.Player) int {
	_, hi, err := plandata.HirePriceRange(2, [...]string{"normal", "nightmare", "hell"}[min(max(int(p.Difficulty), 0), 2)], p.Level)
	if err != nil {
		return 350
	}
	return hi
}

// latestMercState is combat.Fighter.MercState: the state of the running wiring, an error while there is none.
func latestMercState() (merc.MercState, error) {
	if m := latestMerc.Load(); m != nil {
		return m.State()
	}
	return merc.MercState{}, errors.New("merc wiring not running")
}

// latestMerc is the wiring of the running bot, for the API mount. nil: merc policy not running.
var latestMerc atomic.Pointer[mercWire]

// mercMount is the handler for inst.Mounts["merc"] (/api/v1/instances/{id}/merc/): the merc state as JSON.
// {"enabled":false} when the knob is off. Add `"merc": mercMount()` to the Mounts map of runD2D.
func mercMount() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if m := latestMerc.Load(); m != nil {
			json.NewEncoder(w).Encode(m.Status())
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"enabled": false})
	})
}

// installMercSeam wraps s.Town. The wrapper decides at construction (knob read from the env) whether to do anything.
func installMercSeam(s *d2denv.Seams) {
	if f := s.Fighter; f != nil {
		s.Fighter = func(e *env.Env, nv *nav.Navigator) bot.Fighter {
			ft := f(e, nv)
			if a, ok := ft.(fighterAdapter); ok && a.f != nil && e.Tune != nil && e.Tune.Merc.Enabled != 0 {
				a.f.MercState = latestMercState // reads the wiring the Town seam builds, whichever seam runs first
			}
			return ft
		}
	}
	inner := s.Town
	s.Town = func(e *env.Env, nv *nav.Navigator) bot.Townsman {
		var t bot.Townsman
		if inner != nil {
			t = inner(e, nv)
		} else {
			t = d2denv.NotYetTown(e.Log)
		}
		if e.Tune == nil || e.Tune.Merc.Enabled == 0 {
			return t
		}
		w := newMercWireD2D(e)
		if w == nil {
			return t
		}
		if b, ok := t.(GoldBank); ok {
			w.bank = b
		}
		return &mercTown{Townsman: t, w: w}
	}
}

// newMercWireD2D builds the wiring over a d2d env; nil when e is not a d2d env.
func newMercWireD2D(e *env.Env) *mercWire {
	src, ok := e.Read.(interface {
		Read(context.Context) (*d2dsrc.Result, error)
	})
	if !ok {
		return nil
	}
	rd := &d2dmerc.Reader{Read: src.Read, LevelEstimate: levelEstimate}
	var rev Reviver
	if c, ok := e.In.(*d2dinput.Controller); ok && c.C != nil {
		rev = &d2dmerc.Reviver{C: c.C}
	}
	var cat bot.Catalog
	if e.Data != nil {
		cat = bot.NewDataCatalog(e.Data)
	}
	w := newMercWire(e, rd, rev, cat)
	if c, ok := e.In.(*d2dinput.Controller); ok && c.C != nil && w.knobs.RehireRatio > 0 {
		w.rehirer = &d2dmerc.Hirer{C: c.C} // no Rows reader: inert until one exists (docs/merc-rehire.md)
	}
	task.MercAlive = w.AliveHook()
	bot.MercGoldFarm = w.GoldFarm
	bot.MercWait = w.WaitForMerc
	latestMerc.Store(w)
	e.Log.Info("merc policy on (merc.enabled=1)", "reviver", rev != nil)
	return w
}

// levelEstimate: the d2d dump has no merc level. U: take the player's level, an overestimate for a merc hired at
// clvl-5+rand(5) that gained little XP; it only makes the revive gold bar higher (level^2/2 x 15).
func levelEstimate(s *d2.Snapshot) int {
	if s == nil || s.Player == nil {
		return 0
	}
	return max(s.Player.Level, 1)
}

// mercWire is the policy state of one bot.
type mercWire struct {
	e   *env.Env
	log interface {
		Info(string, ...any)
		Warn(string, ...any)
	}
	knobs merc.Knobs
	rd    merc.Reader
	rev   Reviver
	hirer Hirer
	// rehirer buys a new merc for a dead bare one (rehireStep). Separate from hirer so the Act 2 swap never uses it.
	// nil unless merc.rehireRatio > 0 (newMercWireD2D); d2dmerc.Hirer refuses to act until it has a window row reader.
	rehirer Hirer
	quote   int       // the revive price read from the NPC menu while the merc is dead, 0 = not read (mu)
	last    readQuote // the newest real quote; outlives the revive and the death so the farm trigger and the next revive never go back to the formula (mu)
	bank    GoldBank  // nil: the stash cannot be emptied, so only pack gold counts for a revive
	cat     bot.Catalog
	now     func() time.Time // the env clock (virtual under lockstep), wall time when the env has none

	mu         sync.Mutex
	hiredClass int // the class and aura window text of the last merc this process hired; memory cannot read a merc's aura (U on d2d) (mu)
	hiredAura  string
	cur        merc.MercState
	curErr     error
	curAt      time.Time
	seen       bool // a merc was owned at some read
	wasAlive   bool
	deaths     []time.Time
	revives    []time.Time
	lastLine   time.Time
	lastDec    string

	gearRefused  map[lutKey]bool          // a replacing hire was refused for worn merc gear; quiet until he is bare (mu)
	lutDone      map[lutKey]bool          // the swap decision of the first Lut Gholein visit is final (hired, or declined for good)
	statePath    string                   // where lutDone is kept across restarts ("" = memory only); mercStatePath at construction
	loaded       map[string]bool          // characters whose entry was read from statePath
	winLogged    map[merc.Difficulty]bool // `merc: hire window` is written once per difficulty
	farmOn       bool
	budget       merc.FarmBudget // time budget and cooldown of the gold farm
	skipLogAt    time.Time       // last revive refusal written (logSkip)
	rehireFailAt time.Time       // last failed rehire attempt: no new window for mercSkipGap (mu)
	reviveFailAt time.Time       // last failed revive attempt: no new attempt for mercSkipGap (no loop on an unreachable NPC)
	quoteLogAt   time.Time       // last unreadable-quote line written (once per town visit)
	shortFirst   bool            // the pre-shop revive was refused for gold (the chores then sell junk first)
	noMercAt     time.Time       // last `merc: none` explanation
	waitNeed     int             // need of the last logged `merc: gold wait`; 0 = none pending

	pr       *merc.PlayerRevive  // the player's Revive mercenary request (mercplayer.go)
	order    atomic.Bool         // a player order (Revive button) is being carried out: the bot's own caps do not apply
	lastSnap *d2.Snapshot        // newest snapshot the runner's trip poll showed us (mu)
	snapSrc  func() *d2.Snapshot // the runner's own newest snapshot, set by mercGear (mu)
}

func newMercWire(e *env.Env, rd merc.Reader, rev Reviver, cat bot.Catalog) *mercWire {
	return &mercWire{e: e, log: e.Log, knobs: merc.KnobsFrom(e.Tune.Merc), rd: rd, rev: rev, cat: cat,
		now:     func() time.Time { return envNow(e) },
		lutDone: map[lutKey]bool{}, loaded: map[string]bool{}, statePath: mercStatePath, winLogged: map[merc.Difficulty]bool{}}
}

// envNow is the game clock of the env: virtual minutes under lockstep, so the hourly revive and death windows count
// game hours (g2g M1). Wall time only when the env has no clock.
func envNow(e *env.Env) time.Time {
	if e != nil && e.Clock != nil {
		return e.Clock.Now()
	}
	return time.Now()
}

// readQuote is a price read from the Kashya menu with the merc level and game time of the read.
type readQuote struct {
	price, level int
	at           time.Time
}

// quoteFor is the real revive price to use for a merc of this level, 0 when none is known: the quote of this dead
// spell, else the last read one while the merc level is unchanged and it is younger than merc.quoteMaxAgeHours game
// hours. The formula is only the first-visit fallback (g2g M2). Caller holds mu.
func (w *mercWire) quoteFor(level int) int {
	if w.quote > 0 {
		return w.quote
	}
	l := w.last
	if l.price <= 0 || l.level != level {
		return 0
	}
	if h := w.e.Tune.Merc.QuoteMaxAgeHours; h > 0 && w.now().Sub(l.at) >= time.Duration(h)*time.Hour {
		return 0
	}
	return l.price
}

// State is the merc state of at most mercStateTTL ago. A death while the player is away from town is logged once.
func (w *mercWire) State() (merc.MercState, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.curAt.IsZero() && w.now().Sub(w.curAt) < mercStateTTL {
		return w.cur, w.curErr
	}
	st, err := w.rd.State()
	if err == nil && st.Owned && st.Aura == "" && w.hiredAura != "" && (st.Class == 0 || st.Class == w.hiredClass) {
		st.Aura = w.hiredAura
	}
	w.cur, w.curErr, w.curAt = st, err, w.now()
	if err == nil && st.Known {
		w.observe(st)
	}
	return st, err
}

// observe tracks alive -> dead transitions for the deaths-per-hour input. Caller holds mu.
func (w *mercWire) observe(st merc.MercState) {
	switch {
	case st.Owned && st.Alive:
		w.wasAlive, w.seen, w.quote = true, true, 0
	case st.Owned && !st.Alive:
		if w.wasAlive {
			w.quote = 0
			w.deaths = append(w.deaths, w.now())
			w.log.Info(merc.Prefix + "died")
		}
		w.wasAlive, w.seen = false, true
	default:
		w.wasAlive = false
	}
}

// AliveHook is task.MercAlive: guards read it; an unemployed merc counts as unknown (merc.AliveHook).
func (w *mercWire) AliveHook() func() (bool, bool) {
	return merc.AliveHook(readerFunc(w.State))
}

type readerFunc func() (merc.MercState, error)

func (f readerFunc) State() (merc.MercState, error)    { return f() }
func (f readerFunc) Offers() ([]merc.HireOffer, error) { return nil, d2dmerc.ErrNoOffers }

func within(ts []time.Time, now time.Time) (kept []time.Time) {
	for _, t := range ts {
		if now.Sub(t) < time.Hour {
			kept = append(kept, t)
		}
	}
	return kept
}

// Status is the dashboard/API body.
func (w *mercWire) Status() map[string]any {
	st, err := w.State()
	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.now()
	w.deaths, w.revives = within(w.deaths, now), within(w.revives, now)
	out := map[string]any{"enabled": true, "known": st.Known, "owned": st.Owned, "alive": st.Alive, "class": st.Class,
		"lifePct": st.LifePct, "level": st.Level, "aura": st.Aura, "deathsLastHour": len(w.deaths), "revivesLastHour": len(w.revives),
		"lastDecision": w.lastDec}
	if err != nil {
		out["error"] = err.Error()
	}
	return out
}

// Tick writes the `merc: seen ...` line once a minute while a merc is owned.
func (w *mercWire) Tick() {
	st, err := w.State()
	if err != nil || !st.Known || !st.Owned {
		return
	}
	w.mu.Lock()
	due := w.now().Sub(w.lastLine) >= mercLineEvery
	if due {
		w.lastLine = w.now()
	}
	w.mu.Unlock()
	if due {
		w.log.Info(merc.LogSeen(st))
	}
}

// kit reports a town portal and a healing or rejuvenation potion in belt or pack. Without a catalog it reports
// neither (fail closed: the revive then waits for "kit").
func (w *mercWire) kit(s *d2.Snapshot) (tp, potions bool) {
	if w.cat == nil || s == nil || s.Inventory == nil {
		return false, false
	}
	for i := range s.Inventory.Items {
		u := &s.Inventory.Items[i]
		if u.Item == nil || (u.Item.Where != d2.ContBelt && u.Item.Where != d2.ContInventory) {
			continue
		}
		m, ok := w.cat.Item(u.Class)
		if !ok {
			continue
		}
		if strings.Contains(m.Name, "Town Portal") {
			tp = true
		}
		if m.Potion == bot.PotionHealing || m.Potion == bot.PotionRejuv {
			potions = true
		}
	}
	if !potions && !w.healingPlanned(s) {
		potions = true // a belt plan without a healing column asks for none (docs/belt-plan.md)
	}
	return tp, potions
}

// healingPlanned reports whether the player's belt plan (resource.beltPlan and the column overrides) holds a healing
// or rejuvenation column. The default spec keeps today's answer (true). The build name is not known here, so a spec
// that only overrides single columns is laid over the class plan (U for the mana-heavy build table). A spec that does
// not resolve keeps the old behaviour; the town and kit gate log that error.
func (w *mercWire) healingPlanned(s *d2.Snapshot) bool {
	spec := resource.SpecOfEnv(w.e.Tune.Resource)
	if spec.IsDefault() || s == nil || s.Player == nil {
		return true
	}
	plan, err := spec.PlanFor(resource.Input{Class: s.Player.Class, Level: s.Player.Level, Diff: s.Player.Difficulty})
	return err != nil || plan.HasHealing()
}

// kitFull: a town portal and at least resource.kitMinHP healing (or rejuvenation) and kitMinMP mana potions are
// carried, so the kit was just filled and the next refill is not due.
func (w *mercWire) kitFull(s *d2.Snapshot) bool {
	if w.cat == nil || s == nil || s.Inventory == nil {
		return false
	}
	var tp bool
	var hp, mp int
	for i := range s.Inventory.Items {
		u := &s.Inventory.Items[i]
		if u.Item == nil || (u.Item.Where != d2.ContBelt && u.Item.Where != d2.ContInventory) {
			continue
		}
		m, ok := w.cat.Item(u.Class)
		if !ok {
			continue
		}
		switch {
		case strings.Contains(m.Name, "Town Portal"):
			tp = true
		case m.Potion == bot.PotionHealing || m.Potion == bot.PotionRejuv:
			hp++
		case m.Potion == bot.PotionMana:
			mp++
		}
	}
	rt := w.e.Tune.Resource
	minHP := rt.KitMinHP
	if !w.healingPlanned(s) {
		minHP = 0
	}
	return tp && hp >= minHP && mp >= rt.KitMinMP
}

// spendCappedFn is the quest board's gold cap (bot.Runner.SpendCapped), set by the quest wiring.
var spendCappedFn atomic.Pointer[func() bool]

// auto says whether the bot may act for the mercenary by itself (merc.auto, read live: the earned automation lays it
// while the hero plays). False: only the player's orders claim, hire or revive.
func (w *mercWire) auto() bool { return w.e == nil || w.e.Tune == nil || w.e.Tune.Merc.Auto != 0 }

// autoHire says the bot may hire or rehire by itself (merc.autoHire, read live).
func (w *mercWire) autoHire() bool {
	return w.e == nil || w.e.Tune == nil || w.e.Tune.Merc.AutoHire != 0
}

func mercCtx(w *mercWire, s *d2.Snapshot) merc.Ctx {
	now := w.now()
	w.mu.Lock()
	w.deaths, w.revives = within(w.deaths, now), within(w.revives, now)
	c := merc.Ctx{RevivesLastHour: len(w.revives), DeathsLastHour: len(w.deaths), Knobs: w.knobs}
	w.mu.Unlock()
	if w.e != nil && w.e.Tune != nil {
		c.Knobs.Auto, c.Knobs.RevivePursePct = w.e.Tune.Merc.Auto != 0, w.e.Tune.Merc.RevivePursePct
	}
	c.Gold, c.Difficulty = s.Player.Gold+s.Player.StashGold, merc.Difficulty(s.Player.Difficulty)
	c.Act = s.Player.Act + 1
	c.PlayerClass = s.Player.Class.String()
	c.EarlyRogue = merc.EarlyRogueFor(c.PlayerClass)
	c.HaveTP, c.HavePotions = w.kit(s)
	c.Kit = kitRefill(w.e)
	c.KitFull = w.kitFull(s)
	c.Level = s.Player.Level
	if f := spendCappedFn.Load(); f != nil {
		c.SpendCapped = (*f)()
	}
	if w.order.Load() {
		c.SpendCapped, c.Knobs.RevivePursePct = false, 0 // the player's own order: the same rule as merc.PlayerRevive's button
	}
	return c
}

// kitRefill is the full kit refill in gold from the resource knobs (merc.KitRefill).
func kitRefill(e *env.Env) int {
	rt := e.Tune.Resource
	return merc.KitRefill(rt.KitTPGold, rt.KitPotionGold, rt.KitMinHP, rt.KitMinMP)
}

// GoldFarm is bot.MercGoldFarm: true while the merc is dead or missing, gold cannot pay the next merc action and the
// character is below merc.goldFarmMaxLevel. The price is the real quote once one was read (quoteFor), else the formula estimate, or the Normal hire quote.
// Logs `merc: gold farm on|off` once per change.
func (w *mercWire) GoldFarm(s *d2.Snapshot) bool {
	if s == nil || s.Player == nil || !w.auto() { // the bot must not change its route to earn gold the player has not asked for
		return false
	}
	st, err := w.State()
	if err != nil || !st.Known {
		return false
	}
	c := mercCtx(w, s)
	missing, price := !st.Owned, hireQuote(s.Player)
	need := 0
	if st.Owned && !st.Alive {
		missing, price = true, merc.ReviveCost(max(st.Level, 1))
		w.mu.Lock()
		if q := w.quoteFor(st.Level); q > 0 {
			price = q
		}
		w.mu.Unlock()
		need = merc.ReviveNeed(c, price)
	} else {
		need = merc.GoldNeed(c, price)
	}
	// The budget sees the merc and level part alone (GoldFarm with gold 0, need 1) so it can tell the early end at the bar.
	eligible := missing && merc.GoldFarm(true, 0, 1, s.Player.Level, w.knobs)
	w.mu.Lock()
	on, ended := w.budget.Step(w.now(), eligible, c.Gold, need, w.knobs)
	changed := on != w.farmOn
	w.farmOn = on
	w.mu.Unlock()
	if ended == merc.FarmEndBudget {
		w.log.Info(merc.LogFarmBudget(w.knobs, need, c.Gold))
	}
	if changed {
		reason := ""
		switch {
		case !missing:
			reason = "merc-back"
		case c.Gold >= need:
			reason = "gold-reached"
		default:
			reason = "other"
		}
		w.log.Info(merc.LogGoldFarmReason(on, need, c.Gold, s.Player.Level, reason))
	}
	return on
}

// lutKey is one first-visit decision: per character and difficulty.
type lutKey struct {
	name string
	d    merc.Difficulty
}

// mercStatePath is the file of the first-visit flags, next to the other bot state of the instance (the counters file
// follows the same one-small-JSON-per-instance pattern, internal/bot/counters.go). Set by runD2D; "" keeps them in memory.
var mercStatePath string

// mercFile maps a character name to the difficulties whose Lut Gholein decision is final.
type mercFile struct {
	LutDone map[string][]int `json:"lutDone"`
}

func (w *mercWire) readFile() mercFile {
	var f mercFile
	if b, err := os.ReadFile(w.statePath); err == nil {
		json.Unmarshal(b, &f)
	}
	if f.LutDone == nil {
		f.LutDone = map[string][]int{}
	}
	return f
}

// lutIsDone reports the first-visit decision for the character, reading the file once per character per run.
func (w *mercWire) lutIsDone(name string, d merc.Difficulty) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.statePath != "" && name != "" && !w.loaded[name] {
		w.loaded[name] = true
		for _, di := range w.readFile().LutDone[name] {
			w.lutDone[lutKey{name, merc.Difficulty(di)}] = true
		}
	}
	return w.lutDone[lutKey{name, d}]
}

// lutMark makes the decision final and writes it (a failed write is logged and costs only a repeat visit after a restart).
func (w *mercWire) lutMark(name string, d merc.Difficulty) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.lutDone[lutKey{name, d}] = true
	if w.statePath == "" || name == "" {
		return
	}
	f := w.readFile()
	for _, di := range f.LutDone[name] {
		if merc.Difficulty(di) == d {
			return
		}
	}
	f.LutDone[name] = append(f.LutDone[name], int(d))
	b, _ := json.Marshal(f)
	tmp := w.statePath + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err == nil {
		err = os.Rename(tmp, w.statePath)
		if err != nil {
			w.log.Info(merc.Prefix + "first-visit flag not saved (" + err.Error() + ")")
		}
	} else {
		w.log.Info(merc.Prefix + "first-visit flag not saved (" + err.Error() + ")")
	}
}

// HireStep is the Act 2 town step: on the first Lut Gholein visit per difficulty read the hire window (one
// `merc: hire window` line per row), and swap to the best Desert Mercenary the policy allows: strip the Rogue's gear
// first (the hire destroys it), pay the read price. A decline for gold or an unreadable window keeps the visit open;
// any other decision is final. "" = nothing to do (no hirer, not in Lut Gholein, merc state unknown).
func (w *mercWire) HireStep(ctx context.Context, s *d2.Snapshot) string {
	if !w.autoHire() || w.hirer == nil || s == nil || s.Player == nil || !s.Player.InTown() || s.Player.Area != areaLutGholein {
		return ""
	}
	st, err := w.State()
	if err != nil || !st.Known {
		return ""
	}
	c := mercCtx(w, s)
	name := s.Player.Name
	if w.lutIsDone(name, c.Difficulty) {
		return ""
	}
	if w.gearRefused[lutKey{name, c.Difficulty}] && st.Owned && !w.e.Tune.Resource.BotDecidesGear() && merc.GearBlocksReplace(st) {
		return "" // already told the player; the window stays closed until the merc is bare
	}
	c.FirstLutVisit = true
	offers, err := w.hirer.Window(ctx)
	if err != nil {
		w.log.Info(merc.Prefix + "hire window unreadable (" + err.Error() + ")")
		return "merc hire skipped: window unreadable"
	}
	defer w.hirer.Close(ctx)
	w.mu.Lock()
	first := !w.winLogged[c.Difficulty]
	w.winLogged[c.Difficulty] = true
	w.mu.Unlock()
	if first {
		for _, o := range offers {
			w.log.Info(merc.LogHireWindow(o, c.Gold, s.Player.Level))
		}
	}
	prefs := merc.AuraPrefs(c.PlayerClass, c.Difficulty, c.BowOrJavelin)
	// Wait for the best aura in the window: a cheaper acceptable aura is not taken while the better one is unaffordable.
	top := 1 << 30
	for _, o := range offers {
		if o.Class == merc.ClassDesert {
			if r := merc.AuraRank(prefs, o.Aura); r >= 0 && r < top {
				top = r
			}
		}
	}
	best, bestRank, why := -1, 1<<30, ""
	var bestDec merc.Decision
	for i, o := range offers {
		var dec merc.Decision
		if st.Owned {
			dec = merc.ShouldReplace(st, o, c)
		} else {
			dec = merc.ShouldHire(o, st, c)
		}
		if dec.Do && merc.AuraRank(prefs, o.Aura) > top {
			dec = merc.Decision{Reason: merc.ReasonGold} // the better aura is in the window: wait for the gold
		}
		if !dec.Do {
			if dec.Reason == merc.ReasonGold || why == "" {
				why = dec.Reason
			}
			continue
		}
		if r := merc.AuraRank(prefs, o.Aura); r < bestRank {
			best, bestRank, bestDec = i, r, dec
		}
	}
	if why == "" {
		why = merc.ReasonNoBetter
	}
	if best < 0 {
		w.log.Info(merc.Prefix + "hire skipped (" + why + ")")
		if why != merc.ReasonGold {
			w.lutMark(name, c.Difficulty)
		}
		return "merc hire skipped: " + why
	}
	if st.Owned && !w.e.Tune.Resource.BotDecidesGear() && merc.GearBlocksReplace(st) {
		// The player decides equipment (docs/gear-policy.md): the bot never strips the merc, and a hire destroys his gear.
		w.mu.Lock()
		if w.gearRefused == nil {
			w.gearRefused = map[lutKey]bool{}
		}
		first := !w.gearRefused[lutKey{name, c.Difficulty}]
		w.gearRefused[lutKey{name, c.Difficulty}] = true
		w.mu.Unlock()
		if first {
			w.log.Info(merc.Prefix + "replace skipped (" + merc.ReasonGearWorn + ")")
		}
		return "merc replace skipped: " + merc.ReasonGearWorn
	}
	if bestDec.StripFirst {
		plan := merc.PlanStrip(st, st.FreeCells)
		if plan.StashCells > 0 {
			w.log.Info(merc.Prefix + "hire skipped (strip needs stash space)")
			return "merc hire skipped: pack full"
		}
		for _, step := range plan.Steps {
			if err := w.hirer.Unequip(ctx, step.Slot); err != nil {
				w.log.Info(merc.Prefix + "hire skipped (strip failed: " + err.Error() + ")")
				return "merc hire failed"
			}
			w.log.Info(merc.LogStrip(step.Slot, step.Item.Name, step.Item.Cells()))
		}
	}
	o := offers[best]
	paid, err := w.hirer.Hire(ctx, o.Row)
	if err != nil {
		w.log.Info(merc.Prefix + "hire failed (" + err.Error() + ")")
		return "merc hire failed"
	}
	w.lutMark(name, c.Difficulty)
	w.mu.Lock()
	w.hiredClass, w.hiredAura = o.Class, o.Aura
	w.curAt = time.Time{}
	w.mu.Unlock()
	w.log.Info(merc.LogHired(o.Class, o.Aura, paid, c.Gold, c.Gold-paid))
	return "merc hired"
}

// Waiting for the merc after a portal or waypoint (merc.ShouldWaitForMerc).
const (
	mercWaitMax  = 6 * time.Second // the longest wait for her to catch up
	mercWaitStep = 500 * time.Millisecond
	mercNearDist = 12 // subtiles: nearer than this counts as arrived (U: judgment; the unit table lists her within the view)
)

// WaitForMerc is bot.MercWait: after a town portal (why "portal") or a waypoint, hold still until a living merc is near
// or mercWaitMax has passed, then go on. Bounded; nothing for a missing, dead or unknown merc. Writes
// `merc: waiting (<why>)` when it waits at all and `merc: wait over ...` when it ends.
func (w *mercWire) WaitForMerc(ctx context.Context, why string) {
	waited := 0
	maxMs := int(mercWaitMax / time.Millisecond)
	logged := false
	for {
		st, err := w.rd.State() // fresh: the cached State could be 5 s old
		if err != nil {
			return
		}
		s, serr := w.e.Snapshot()
		if serr != nil || s == nil || s.Player == nil || s.Player.InTown() {
			return
		}
		m := d2.FindMerc(s)
		near := m.Alive && max(abs(m.X-s.Player.X), abs(m.Y-s.Player.Y)) <= mercNearDist
		if !merc.ShouldWaitForMerc(st, near, waited, maxMs) {
			if logged {
				w.log.Info(merc.Prefix + "wait over waited_ms=" + strconv.Itoa(waited) + " near=" + strconv.FormatBool(near))
			}
			return
		}
		if !logged {
			logged = true
			w.log.Info(merc.Prefix + "waiting for the merc why=" + why)
		}
		w.e.Clock.Sleep(mercWaitStep)
		waited += int(mercWaitStep / time.Millisecond)
		if ctx.Err() != nil {
			return
		}
	}
}

// ReviveStep is the town-visit step: if the merc is known dead and the policy says so, revive. Returns what happened
// as one short string for the chore report ("" nothing to do). Revive is U on every game (docs/merc-wire.md): a
// failed attempt is logged and costs nothing but time; the revive cap counts attempts that paid.
func (w *mercWire) ReviveStep(ctx context.Context, s *d2.Snapshot) string {
	if !w.auto() {
		return ""
	}
	return w.reviveStep(ctx, s, false)
}

// ReviveFirst is the revive attempt BEFORE the chores shop (g2e F5): the step used to run after every purchase, so a
// funded hero had spent the gold on discretionary buys and the revive saw a poor purse (U: seed 17 never revived).
// Before the shop the kit is not bought yet, so the kit test is waived; the small revive reserve (merc.reviveReserve*)
// is all that stays back, and the stash covers a shortfall through fundRevive. A refusal here is
// silent: the normal step after the chores decides and logs.
func (w *mercWire) ReviveFirst(ctx context.Context, s *d2.Snapshot) string {
	if !w.auto() {
		return ""
	}
	return w.reviveStep(ctx, s, true)
}

func (w *mercWire) reviveStep(ctx context.Context, s *d2.Snapshot, first bool) string {
	if s == nil || s.Player == nil || !s.Player.InTown() {
		return ""
	}
	st, err := w.State()
	if err != nil || !st.Known || !st.Owned || st.Alive {
		return ""
	}
	c := mercCtx(w, s)
	w.mu.Lock()
	backoff := !w.reviveFailAt.IsZero() && w.now().Sub(w.reviveFailAt) < mercSkipGap
	w.mu.Unlock()
	if backoff {
		return "merc revive skipped: backoff after a failed attempt"
	}
	if what, done := w.rehireStep(ctx, s, st); done {
		return what
	}
	if first {
		// Survival first: with no healing potion carried the shop runs before the revive (the revive then runs
		// after it with the optional buys held back, town.mercReserve); the game itself needs gold only.
		if !c.HavePotions {
			return ""
		}
		c.Gold = s.Player.Gold
		if w.bank != nil {
			c.Gold += s.Player.StashGold // fetched below before the payment
		}
	}
	w.mu.Lock()
	quote := w.quoteFor(st.Level)
	w.mu.Unlock()
	dec, price := merc.ShouldRevive(st, c, quote)
	if !dec.Do && dec.Reason == merc.ReasonGold && quote == 0 {
		// The level estimate overshoots, so the real quote may be affordable (see QuoteProber).
		if q := w.probeQuote(ctx, c.Gold, st.Level); q > 0 {
			dec, price = merc.ShouldRevive(st, c, q)
		}
	}
	if first {
		w.mu.Lock()
		w.shortFirst = !dec.Do && dec.Reason == merc.ReasonGold
		w.mu.Unlock()
		if !dec.Do {
			return ""
		}
	}
	w.mu.Lock()
	w.lastDec = dec.Reason
	w.mu.Unlock()
	need := merc.ReviveNeed(c, price)
	if !dec.Do {
		w.logSkip(dec.Reason, price, c.Gold, need)
		if dec.Reason == merc.ReasonGold || dec.Reason == merc.ReasonStopped {
			w.mu.Lock()
			first := w.waitNeed != need
			w.waitNeed = need
			w.mu.Unlock()
			if first {
				w.log.Info(merc.LogGoldWait(need, c.Gold))
			}
		}
		return "merc revive skipped: " + dec.Reason
	}
	w.mu.Lock()
	w.waitNeed = 0
	w.mu.Unlock()
	if w.rev == nil {
		w.logSkip("no reviver", price, c.Gold, need)
		return "merc revive skipped: no reviver"
	}
	est := price
	w.fundRevive(ctx, s, price)
	paid, err := w.rev.Revive(ctx)
	if err != nil {
		w.mu.Lock()
		w.reviveFailAt = w.now()
		w.mu.Unlock()
		w.logSkip("failed: "+err.Error(), price, c.Gold, need)
		return "merc revive failed"
	}
	w.mu.Lock()
	w.revives = append(w.revives, w.now())
	w.quote = 0
	w.curAt = time.Time{} // re-read: the merc should be alive now
	w.mu.Unlock()
	if q, ok := w.rev.(interface{ Quote() int }); ok && q.Quote() > 0 {
		est = q.Quote() // the exact quoted price replaces the level estimate in the log
	}
	w.log.Info(merc.LogRevived(paid, st.Level, est))
	return "merc revived"
}

// rehireStep buys a new merc instead of paying the revive when merc.ShouldHire says so (merc.rehireRatio > 0, the dead
// merc wears nothing, the revive quote is at least ratio x the hire price, DARK). done=false hands over to the revive
// path: the rule is off, no row qualifies, or the window could not be read (nothing was paid). done=true: the hire was
// tried; the next town visit decides again.
func (w *mercWire) rehireStep(ctx context.Context, s *d2.Snapshot, st merc.MercState) (string, bool) {
	if w.rehirer == nil || !w.autoHire() || w.knobs.RehireRatio <= 0 || !st.Known || !st.Owned || st.Alive || merc.GearBlocksReplace(st) {
		return "", false
	}
	w.mu.Lock()
	backoff := !w.rehireFailAt.IsZero() && w.now().Sub(w.rehireFailAt) < mercSkipGap
	quote := w.quoteFor(st.Level)
	w.mu.Unlock()
	if backoff {
		return "", false
	}
	fail := func(why string) {
		w.mu.Lock()
		w.rehireFailAt = w.now()
		w.mu.Unlock()
		w.log.Warn(merc.Prefix + "rehire " + why)
	}
	offers, err := w.rehirer.Window(ctx)
	if err != nil {
		fail("window unreadable (" + err.Error() + ")")
		return "", false
	}
	defer w.rehirer.Close(ctx)
	c := mercCtx(w, s)
	c.ReviveQuote = quote
	best := -1
	for i, o := range offers {
		if d := merc.ShouldHire(o, st, c); d.Do && (best < 0 || o.Price < offers[best].Price) {
			best = i
		}
	}
	if best < 0 {
		return "", false
	}
	o := offers[best]
	w.fundRevive(ctx, s, o.Price)
	paid, err := w.rehirer.Hire(ctx, o.Row)
	if paid <= 0 {
		if err == nil {
			err = errors.New("nothing paid")
		}
		fail("failed (" + err.Error() + ")")
		return "merc rehire failed", true
	}
	if err != nil {
		w.log.Warn(merc.Prefix + "rehire paid but unconfirmed (" + err.Error() + ")")
	}
	w.mu.Lock()
	w.hiredClass, w.hiredAura = o.Class, o.Aura
	w.curAt, w.quote = time.Time{}, 0
	w.mu.Unlock()
	w.log.Info(merc.LogHired(o.Class, o.Aura, paid, c.Gold, c.Gold-paid))
	return "merc rehired", true
}

func (w *mercWire) takeShortFirst() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	v := w.shortFirst
	w.shortFirst = false
	return v
}

// probeQuote reads the real revive price once while the merc stays dead (the quote of a dead merc does not change) and
// keeps it for the policy and the gold farm. 0 when the purse is too small to matter, the reviver cannot probe or the
// read failed (logged once per visit with the refusal; the estimate then decides).
func (w *mercWire) probeQuote(ctx context.Context, gold, level int) int {
	p, ok := w.rev.(QuoteProber)
	if !ok || gold < probeMinGold {
		return 0
	}
	q, err := p.Probe(ctx)
	if err != nil {
		// Once per town visit; the next visit probes again, nothing is refused for good.
		now := w.now()
		w.mu.Lock()
		again := w.quoteLogAt.IsZero() || now.Sub(w.quoteLogAt) >= mercSkipGap
		w.quoteLogAt = now
		w.mu.Unlock()
		if again {
			w.log.Warn(merc.Prefix + "revive quote unreadable (" + err.Error() + "), retry on the next visit")
		}
		return 0
	}
	if q > 0 {
		w.mu.Lock()
		w.quote = q
		w.last = readQuote{price: q, level: level, at: w.now()}
		w.mu.Unlock()
		w.log.Info(merc.Prefix + "revive quote read price=" + strconv.Itoa(q) + " gold=" + strconv.Itoa(gold))
	}
	return q
}

// probeMinGold: below this a purse cannot pay any revive (the cheapest quote seen was 120), so the walk to the NPC is saved.
const probeMinGold = 100

// fundRevive moves the part of the price that the pack lacks out of the stash. price is the formula estimate from the
// player level, an upper bound (U: the merc is usually a few levels behind), so at worst a little too much is carried
// until the next bank round. A failure is logged and the revive is tried anyway (it refuses cheaply on a poor pack).
func (w *mercWire) fundRevive(ctx context.Context, s *d2.Snapshot, price int) {
	short := min(price-s.Player.Gold, s.Player.StashGold)
	if short <= 0 {
		return
	}
	if w.bank == nil {
		w.log.Warn(merc.Prefix + "revive pays from the pack, no stash access (short " + strconv.Itoa(short) + ")")
		return
	}
	if err := w.bank.WithdrawGold(ctx, short); err != nil {
		w.log.Warn(merc.Prefix + "stash withdrawal for the revive failed (" + err.Error() + ")")
		return
	}
	w.log.Info(merc.Prefix + "withdrew " + strconv.Itoa(short) + " gold for the revive")
}

// logSkip writes the revive refusal (reason, price, gold, need) at WARN so the journal and the soak extras log carry
// it, once per town visit: calls less than mercSkipGap apart are one visit (g2e F5: the INFO line was invisible and
// seed 17's missing revive could not be explained).
func (w *mercWire) logSkip(reason string, price, gold, need int) {
	now := w.now()
	w.mu.Lock()
	again := w.skipLogAt.IsZero() || now.Sub(w.skipLogAt) >= mercSkipGap
	w.skipLogAt = now
	w.mu.Unlock()
	if again {
		w.log.Warn(merc.LogReviveSkipped(reason, price, gold, need))
	}
}

// mercSkipGap separates town visits for logSkip.
const mercSkipGap = 2 * time.Minute

// mercTown adds the merc step to the Townsman's chores; everything else passes through.
type mercTown struct {
	bot.Townsman
	w *mercWire
}

// TakePortalCancelled forwards the wrapped town's flag (bot/portalretry.go).
func (t *mercTown) TakePortalCancelled() bool {
	c, ok := t.Townsman.(interface{ TakePortalCancelled() bool })
	return ok && c.TakePortalCancelled()
}

// SupplyPlan forwards the town planner (knob town.plan >= 2, bot/routeguard.go): without it the guards would silently keep the constants.
func (t *mercTown) SupplyPlan(s *d2.Snapshot, profile string, reserve int) (supply.Plan, error) {
	p, ok := t.Townsman.(interface {
		SupplyPlan(*d2.Snapshot, string, int) (supply.Plan, error)
	})
	if !ok {
		return supply.Plan{}, errors.New("town planner not wired")
	}
	return p.SupplyPlan(s, profile, reserve)
}

func (t *mercTown) Chores(ctx context.Context, plan bot.ChorePlan) (bot.ChoreReport, error) {
	var first string
	if s, serr := t.w.e.Snapshot(); serr == nil {
		first = t.w.ReviveFirst(ctx, s)
	}
	// Short of gold before the shop: sell the junk first (the SME order), then ask again before any potion is bought.
	if first == "" && plan.Sell && t.w.takeShortFirst() {
		sell := bot.ChorePlan{Reason: plan.Reason, Sell: true}
		if rep, err := t.Townsman.Chores(ctx, sell); err == nil || len(rep.Done) > 0 {
			if s, serr := t.w.e.Snapshot(); serr == nil {
				first = t.w.ReviveFirst(ctx, s)
			}
		}
	}
	plan.Revive = mercReviveHook{t.w}
	rep, err := t.Townsman.Chores(ctx, plan)
	if first != "" {
		rep.Done = append(rep.Done, first)
	}
	if s, serr := t.w.e.Snapshot(); serr == nil {
		if what := t.w.HireStep(ctx, s); what != "" {
			rep.Done = append(rep.Done, what)
		}
		if what := t.w.ReviveStep(ctx, s); what != "" {
			rep.Done = append(rep.Done, what)
		}
	}
	return rep, err
}

// mercReviveHook is the second merc revive of a town visit, right after the repair (town step mercrevive, card mercchores):
// the same policy as ReviveFirst (the purse before the shop, the stash covers a shortfall, silent when short).
type mercReviveHook struct{ w *mercWire }

func (h mercReviveHook) ReviveDue(s *d2.Snapshot) bool {
	if s == nil || s.Player == nil || !s.Player.InTown() || h.w.rev == nil || !h.w.auto() {
		return false
	}
	st, err := h.w.State()
	return err == nil && st.Known && st.Owned && !st.Alive
}

func (h mercReviveHook) ReviveNow(ctx context.Context) string {
	s, err := h.w.e.Snapshot()
	if err != nil {
		return ""
	}
	return h.w.ReviveFirst(ctx, s)
}

// TPCount and TakeTPBought forward bot.TPDiag: the runner finds the minute line fields tp and tpBuy by a type assertion
// on its Townsman, and this wrapper hid them (g2f: tp 0 on every minute line while the autopsy counted 2 scrolls).
func (t *mercTown) TPCount(s *d2.Snapshot) int {
	if d, ok := t.Townsman.(bot.TPDiag); ok {
		return d.TPCount(s)
	}
	return 0
}

func (t *mercTown) TakeTPBought() int {
	if d, ok := t.Townsman.(bot.TPDiag); ok {
		return d.TakeTPBought()
	}
	return 0
}

// NeedsTrip is polled by the runner; it doubles as the cheap tick for the once-a-minute merc line.
func (t *mercTown) NeedsTrip(s *d2.Snapshot) (bool, string) {
	t.w.Tick()
	t.w.noteSnap(s)
	t.w.noteNoMerc(s)
	if ok, why := t.w.reviveTrip(s); ok {
		return true, why
	}
	return t.Townsman.NeedsTrip(s)
}

// reviveTrip asks for a town visit while the merc is dead and the revive policy would pay now. The legacy merc chore
// (bot.mercWanted) cannot see through this wrapper, so before this a dead merc waited for the next trip of another
// reason (Doofer: 22 minutes dead with 98k in the stash). The step itself is reviveStep, so the bar, the hourly cap and
// the failure backoff are the policy's own; a failed attempt (reviveFailAt) holds the trip back for mercSkipGap.
func (w *mercWire) reviveTrip(s *d2.Snapshot) (bool, string) {
	if s == nil || s.Player == nil || w.rev == nil {
		return false, ""
	}
	st, err := w.State()
	if err != nil || !st.Known || !st.Owned || st.Alive {
		return false, ""
	}
	c := mercCtx(w, s)
	w.mu.Lock()
	backoff := !w.reviveFailAt.IsZero() && w.now().Sub(w.reviveFailAt) < mercSkipGap
	quote := w.quoteFor(st.Level)
	w.mu.Unlock()
	if backoff {
		return false, ""
	}
	if dec, price := merc.ShouldRevive(st, c, quote); dec.Do {
		return true, "merc dead, revive due (gold " + strconv.Itoa(c.Gold) + ", need " + strconv.Itoa(merc.ReviveNeed(c, price)) + ")"
	}
	return false, ""
}

// noMercEvery spaces the `merc: none` explanation.
const noMercEvery = 10 * time.Minute

// noteNoMerc says why a character with no merc has none, once per noMercEvery: the policy's own verdict on the Act 1
// Rogue (the paid hire waits for Blood Raven unless the class trait allows it early) and whether a hire window reader
// exists at all (production leaves hirer nil: nothing can hire, so a Paladin stayed unhired for hours, 2026-11-27).
func (w *mercWire) noteNoMerc(s *d2.Snapshot) {
	if s == nil || s.Player == nil {
		return
	}
	st, err := w.State()
	if err != nil || !st.Known || st.Owned {
		return
	}
	now := w.now()
	w.mu.Lock()
	due := w.noMercAt.IsZero() || now.Sub(w.noMercAt) >= noMercEvery
	if due {
		w.noMercAt = now
	}
	w.mu.Unlock()
	if !due {
		return
	}
	line := noMercWhy(mercCtx(w, s), st, w.hirer != nil)
	w.mu.Lock()
	w.lastDec = line
	w.mu.Unlock()
	w.log.Info(merc.Prefix + line)
}

// noMercWhy is the text of noteNoMerc: the verdict ShouldHire gives a one-gold Act 1 Rogue offer, plus the missing hirer.
func noMercWhy(c merc.Ctx, st merc.MercState, haveHirer bool) string {
	arrow, _ := d2.DefaultMercAura("rogue") // text only; the row is validated at load
	probe := merc.HireOffer{Class: merc.ClassRogue, Aura: arrow, Price: 1}
	line := "none at clvl " + strconv.Itoa(c.Level) + " (" + c.PlayerClass + "): act 1 rogue hire " + merc.ShouldHire(probe, st, c).Reason
	if !haveHirer {
		line += "; no hire window reader wired, so no paid hire can happen"
	}
	return line
}

// claimVerify bounds the read-back after a claim: claimTries reads, claimPause apart. A var so tests do not sleep.
var (
	claimTries = 4
	claimPause = 500 * time.Millisecond
)

// claimFailLimit is how many claims may end unseen before the step stops retrying (the reward is spent at the first
// grant: a Rogue that died at once cannot be claimed again, only revived or hired).
const claimFailLimit = 3

// claimDep builds task deps ClaimMerc over a Claimer: the policy check, the claim, the read-back, the log line. A nil
// claimer answers task.ErrClaimUnsupported (the step logs and moves on). The claim step already requires Blood Raven
// dead and Normal difficulty (task.ClaimNeeded); ShouldClaimFreeRogue re-checks them from the reader. After a grant
// the merc is read back from the dump (merc.present): `merc: claim verified` or `merc: claim not seen after N tries`
// (an error, so the step retries, at most claimFailLimit times; Gate 2 logged "claimed" and the merc was gone 5 s later).
func claimDep(c Claimer, rd merc.Reader, diff func() merc.Difficulty, log interface{ Info(string, ...any) }) func(context.Context) error {
	unseen := 0
	return func(ctx context.Context) error {
		if c == nil {
			return task.ErrClaimUnsupported
		}
		var st merc.MercState
		if rd != nil {
			st, _ = rd.State()
		}
		d := merc.Normal
		if diff != nil {
			d = diff()
		}
		if dec := merc.ShouldClaimFreeRogue(st, merc.FreeRogueCtx{AtKashya: true, Difficulty: d, BloodRavenDone: true}); !dec.Do {
			log.Info(merc.Prefix + "claim skipped (" + dec.Reason + ")")
			return nil
		}
		granted, err := c.ClaimFreeRogue(ctx)
		if err != nil {
			return err
		}
		if !granted {
			log.Info(merc.Prefix + "claim: nothing granted (merc already owned)")
			return nil
		}
		log.Info(merc.Prefix + "claimed free rogue")
		if rd == nil {
			return nil
		}
		for i := 0; i < claimTries; i++ {
			if i > 0 {
				if err := sleepCtx(ctx, claimPause); err != nil {
					return err
				}
			}
			if s, err := rd.State(); err == nil && s.Known && s.Owned {
				log.Info(merc.Prefix + "claim verified")
				return nil
			}
		}
		log.Info(merc.Prefix + "claim not seen after " + strconv.Itoa(claimTries) + " tries")
		if unseen++; unseen >= claimFailLimit {
			return nil
		}
		return errClaimUnseen
	}
}

var errClaimUnseen = errors.New("merc: claimed but not seen in the dump")

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// guardMercHook is task.MercAlive for runs with the merc policy off: the route guards then read the dump (merc.present),
// not only the unit table, where the Rogue shows up only while it is near the player. Root cause of Gate 2: with
// merc.enabled=0 the hook stayed nil, d2.FindMerc found the Rogue once in town and never again (5 s later the character
// stood in the Burial Grounds), so every guard read "merc=none" for 8 h. A read error or a missing dump section is
// "unknown" and leaves the unit table as the only source. Reads are reused for mercStateTTL (each is a full snapshot).
func guardMercHook(rd merc.Reader, now func() time.Time) func() (bool, bool) {
	var mu sync.Mutex
	var at time.Time
	var alive, known bool
	return func() (bool, bool) {
		mu.Lock()
		defer mu.Unlock()
		if !at.IsZero() && now().Sub(at) < mercStateTTL {
			return alive, known
		}
		alive, known = merc.AliveHook(rd)()
		at = now()
		return alive, known
	}
}
