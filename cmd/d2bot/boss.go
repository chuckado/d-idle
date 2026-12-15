package main

import (
	"context"
	"d2lod-bot/internal/gclock"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"d2lod-bot/internal/attempt"
	"d2lod-bot/internal/boss"
	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2map"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/journal"
	"d2lod-bot/internal/loot"
	"d2lod-bot/internal/nav"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/task"
)

// The boss.World / boss.Actions adapter (docs/boss.md section 3): nav, combat, loot and town behind the boss scripts.

// poisonCloudMissiles are the missiles.txt names treated as a standing poison hazard (Danger kind "poison-cloud").
// U: which of them Andariel really leaves is a docs/boss.md live check (6); the list is data, not logic.
var poisonCloudMissiles = []string{"poisonexplosioncloud", "poisonjavcloud", "queenpoisoncloud", "corpsepoisoncloud", "primepoisoncloud", "andypoisonbolt"}

type bossGame struct {
	e   *env.Env
	db  *data.DB
	cat combat.Catalog
	f   *combat.Fighter
	nv  *nav.Navigator
	lt  *loot.Looter
	// toTown is the Townsman's ToTown (reuses an open portal); loot walks use the navigator.
	toTown func(ctx context.Context) error

	stage      *stageKit // nil: no staging portal (bossActs has no Stager, the encounter rows stay inert)
	pinned     pinState  // consecutive Attack slices that ended near one spot
	cloudIDs   map[int]bool
	logPresets map[int]int
	seenLog    map[uint32]time.Time // unique units already logged (rate limit), docs/boss.md live checks 2, 3, 5, 6
}

func newBossGame(e *env.Env, db *data.DB, f *combat.Fighter, nv *nav.Navigator, lt *loot.Looter, toTown func(context.Context) error) *bossGame {
	g := &bossGame{e: e, db: db, cat: combat.NewCatalog(db), f: f, nv: nv, lt: lt, toTown: toTown, cloudIDs: map[int]bool{}, seenLog: map[uint32]time.Time{}, logPresets: map[int]int{}}
	if db != nil {
		for _, n := range poisonCloudMissiles {
			if m := db.MissileByName(n); m != nil {
				g.cloudIDs[m.ID] = true
			}
		}
	}
	return g
}

// ---- World ----

func (g *bossGame) Now() time.Time { return g.e.Clock.Now() }

func (g *bossGame) Sleep(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	g.e.Clock.Sleep(d)
	return ctx.Err()
}

// View turns one snapshot into the script's view (docs/boss.md section 3 table).
func (g *bossGame) View(ctx context.Context) (boss.View, error) {
	if err := ctx.Err(); err != nil {
		return boss.View{}, err
	}
	s, err := g.e.Snapshot()
	if err != nil {
		return boss.View{}, err
	}
	if s.State != d2.StateInGame || s.Player == nil {
		return boss.View{}, errors.New("boss: not in a game")
	}
	v := g.viewOf(s)
	g.logUniques(s, v)
	return v, nil
}

// logUniques writes one line per unique/boss unit (flags, class, unique number, name, position, life) at most every 3 s:
// the data docs/boss.md section 5 asks to record (class ids, UniqueNo/Name offsets, spawn spots).
func (g *bossGame) logUniques(s *d2.Snapshot, v boss.View) {
	now := g.e.Clock.Now()
	for i := range s.Monsters {
		u := &s.Monsters[i]
		if u.Monster == nil || !(u.Monster.IsUnique() || u.Monster.IsChampion()) {
			continue
		}
		if t, ok := g.seenLog[u.ID]; ok && now.Sub(t) < 3*time.Second {
			continue
		}
		g.seenLog[u.ID] = now
		g.e.Log.Info("boss view: unique", "id", u.ID, "class", u.Class, "flags", u.Monster.Flags, "uniqueNo", u.Monster.UniqueNo,
			"name", u.Monster.Name, "x", u.X, "y", u.Y, "mode", u.Mode, "lifePct", u.Monster.LifePct, "area", v.Area,
			"playerX", v.Pos.X, "playerY", v.Pos.Y, "poisoned", v.Poisoned)
	}
}

// portalCasts is the number of town portal casts the pack holds: scrolls plus the quantity stat of each tome (an empty
// tome counts 0). It is the same count as combat's portalScrolls, read from the snapshot.
func (g *bossGame) portalCasts(s *d2.Snapshot) int {
	if s == nil || s.Inventory == nil {
		return 0
	}
	n := 0
	for i := range s.Inventory.Items {
		u := &s.Inventory.Items[i]
		if u.Item != nil && u.Item.Where == d2.ContInventory && g.cat.Item(u.Class).Portal {
			n += combat.PortalQty(u, g.cat, g.stats())
		}
	}
	return n
}

// stats is the reader's stat source (nil without a reader: a tome then counts as usable).
func (g *bossGame) stats() combat.Stats {
	if g.e == nil || g.e.Read == nil {
		return nil
	}
	return g.e.Read.UnitStats
}

// packAntidotes counts antidotes in the pack: Fighter.Antidote drinks them from there (review G3).
func (g *bossGame) packAntidotes(s *d2.Snapshot) int {
	n := 0
	if s.Inventory == nil {
		return 0
	}
	for i := range s.Inventory.Items {
		if u := &s.Inventory.Items[i]; u.Item != nil && u.Item.Where == d2.ContInventory && g.cat.Item(u.Class).Potion == combat.PotionAntidote {
			n++
		}
	}
	return n
}

func (g *bossGame) viewOf(s *d2.Snapshot) boss.View {
	p := s.Player
	belt := combat.BeltOf(s.Inventory, g.cat)
	v := boss.View{
		Area: p.Area, Difficulty: int(p.Difficulty), Level: p.Level, Pos: boss.Pt{X: p.X, Y: p.Y},
		Life: p.Life, Max: p.MaxLife, Mana: p.Mana, MaxMana: p.MaxMana, Dead: combat.IsDead(p),
		Poisoned: p.Poisoned(), PoisonRes: p.Resist.Poison,
		Antidotes: belt.Count(combat.PotionAntidote) + g.packAntidotes(s), Potions: belt.Count(combat.PotionHealing) + belt.Count(combat.PotionRejuv),
	}
	if g.e != nil {
		v.BeltSlots = combat.BeltCapacity(s.Inventory, g.e.Data)
	}
	v.Melee = g.f.MeleeClass(p)
	v.Class = g.f.ProfileClass(p)
	v.Hardcore = g.f.Hardcore()
	if g.f != nil && g.f.MercState != nil {
		if st, err := g.f.MercState(); err == nil && st.Known && st.Alive {
			v.MercAlive = true
		}
	}
	v.HasTP = combat.PortalSource(s, g.cat, g.stats()) != nil
	v.TPCasts = g.portalCasts(s)
	hostile := map[uint32]bool{}
	for _, t := range combat.Hostiles(s, combat.HostileCtx{Cat: g.cat, Diff: p.Difficulty, ClassLvl: p.Level}) {
		hostile[t.Unit.ID] = true
	}
	for i := range s.Monsters {
		u := &s.Monsters[i]
		m := boss.Mon{ID: u.ID, Class: u.Class, UniqueNo: -1, Pos: boss.Pt{X: u.X, Y: u.Y}, Mode: u.Mode, LifePct: 100, Hostile: hostile[u.ID]}
		if mi := u.Monster; mi != nil {
			if mi.IsUnique() {
				// 0 is also what every random unique carries; only the name says it is Bishibosh then
				if mi.UniqueNo != 0 || strings.EqualFold(mi.Name, "Bishibosh") {
					m.UniqueNo = int(mi.UniqueNo)
				}
				m.Name = mi.Name
				if m.Name == "" {
					m.Name = g.cat.MonsterName(g.cat.Monster(u.Class))
				}
			}
			m.Minion = mi.IsMinion()
			m.MaxLife = int(mi.MaxLife)
			if mi.LifePct > 0 {
				m.LifePct = min(mi.LifePct, 100)
			}
		}
		v.Monsters = append(v.Monsters, m)
	}
	for i := range s.Missiles {
		if u := &s.Missiles[i]; g.cloudIDs[u.Class] {
			v.Dangers = append(v.Dangers, boss.Danger{Kind: "poison-cloud", Pos: boss.Pt{X: u.X, Y: u.Y}})
		}
	}
	return v
}

// Presets lists the static units of the current level from the map tracker.
func (g *bossGame) Presets(ctx context.Context) ([]boss.Preset, error) {
	var lm *d2map.LevelMap
	switch {
	case g.e.World != nil:
		if _, err := g.e.World.Update(); err != nil && !errors.Is(err, d2map.ErrNotInGame) {
			return nil, err
		}
		lm = g.e.World.Current()
	case g.nv != nil:
		lm = g.nv.RefreshMap() // d2d: Env.World is nil, the navigator's world is the only map (V: scenario act1.forgotten.countess, 2026-11-21)
	}
	if lm == nil {
		return nil, nil
	}
	out := make([]boss.Preset, 0, len(lm.Presets))
	var npcs []string
	for _, p := range lm.Presets {
		out = append(out, boss.Preset{Kind: p.Kind, ID: p.ID, Pos: boss.Pt{X: p.Pos.X, Y: p.Pos.Y}, Name: p.Name})
		if p.Kind == d2map.PresetNPC && g.logPresets[lm.No] != len(lm.Presets) {
			npcs = append(npcs, fmt.Sprintf("%d@%d,%d", p.ID, p.Pos.X, p.Pos.Y))
		}
	}
	if g.logPresets[lm.No] != len(lm.Presets) { // monster presets of the level, once per change (docs/boss.md live checks 2 to 6)
		g.logPresets[lm.No] = len(lm.Presets)
		g.e.Log.Info("boss presets", "level", lm.No, "presets", len(lm.Presets), "monsterPresets", npcs)
	}
	return out, nil
}

// clock is the env's clock for gclock.ClockTimeout (the lockstep lab clock steps game time; nil and wall clocks fall back
// to the scaled wall deadline).
func (g *bossGame) clock() any {
	if g.e == nil {
		return nil
	}
	return g.e.Clock
}

// ---- Actions ----

type bossActs struct{ g *bossGame }

func (a bossActs) Travel(ctx context.Context, area int) error { return a.g.nv.ToArea(ctx, area) }
func (a bossActs) ExitTo(ctx context.Context, area int) error { return a.g.nv.ExitTo(ctx, area) }
func (a bossActs) TeleportTo(ctx context.Context, p boss.Pt) error {
	return a.g.nv.TeleportTo(ctx, p.X, p.Y)
}

func (a bossActs) GoTo(ctx context.Context, p boss.Pt) error {
	return a.g.nv.GoTo(ctx, input.Point{X: p.X, Y: p.Y})
}

// Explore reveals the level for at most budget and stops as soon as stop() is true. Nothing left to explore and the
// budget running out are both a normal end.
func (a bossActs) Explore(ctx context.Context, budget time.Duration, stop func() bool) error {
	ectx, cancel := gclock.ClockTimeout(ctx, a.g.clock(), budget)
	defer cancel()
	err := a.g.nv.Explore(ectx, stop)
	if errors.Is(err, nav.ErrExplored) || ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
		return nil
	}
	return err
}

// Attack is Fighter.Kill for one slice. Combat's escapes become the package's errors; the slice ending is not one. The slice is
// game time (gclock.ClockTimeout): the runner reads its retreat, drink and hazard lines between slices, so a wall slice under
// the lockstep lab clock spaced those checks about ten game seconds apart (card gameclock).
func (a bossActs) Attack(ctx context.Context, id uint32, slice time.Duration) error {
	sctx, cancel := gclock.ClockTimeout(ctx, a.g.clock(), slice)
	defer cancel()
	// V live (i2, Combi, 2026-10-29): pinned in the escort crowd, combat's kite and missile dodge moved nowhere for 10 minutes
	// and never cast (Countess stayed at 75%); with both off she died in 10 s. See unpinned.
	err := unpinned(a.g.e, &a.g.pinned, func() error { return a.g.f.Kill(sctx, id) })
	if errors.Is(err, combat.ErrTownPortal) || errors.Is(err, combat.ErrChicken) || errors.Is(err, combat.ErrDead) {
		a.logFightEnd(err) // one line per ended attempt: why the safety ladder ended the fight (probe paladin-andariel-2026-12-02)
	}
	return mapKillErr(ctx, sctx, err)
}

// logFightEnd names the reason a boss fight ended by the safety ladder, with the life and whether a staging portal was open.
func (a bossActs) logFightEnd(err error) {
	if a.g.e == nil || a.g.e.Log == nil {
		return
	}
	args := []any{"reason", err.Error(), "staged", a.g.f != nil && a.g.f.Staged()}
	if s, e := a.g.e.Snapshot(); e == nil && s != nil && s.Player != nil {
		args = append(args, "lifePct", s.Player.Life*100/max(s.Player.MaxLife, 1), "area", s.Player.Area)
	}
	a.g.e.Log.Info("boss fight ended by safety", args...)
}

func mapKillErr(parent, slice context.Context, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, combat.ErrTownPortal):
		return fmt.Errorf("%w: %v", boss.ErrEscaped, err)
	case errors.Is(err, combat.ErrChicken):
		return fmt.Errorf("%w: %v", boss.ErrChicken, err)
	case errors.Is(err, combat.ErrDead):
		return fmt.Errorf("%w: %v", boss.ErrDead, err)
	case errors.Is(err, combat.ErrStagedYield):
		return nil // the row's retreat line: the runner reads it now (boss.RetreatYielder)
	case parent.Err() != nil:
		return parent.Err()
	case slice.Err() != nil && (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)):
		return nil // the slice ran out: the script polls and attacks again
	}
	// A fight that failed for its own reason is an error even when the slice ended meanwhile: the slice was wall time, and a
	// lockstep run that fails each approach in almost no game time never counted a failed attack (V lab night 2026-11-28,
	// drill.act2.summoner.stepexec: 251 failed approaches, fail counter 0, ended by the runner watchdog).
	return err
}

func (a bossActs) ClearAround(ctx context.Context, p boss.Pt, radius int, budget time.Duration) error {
	origin := input.Point{X: p.X, Y: p.Y}
	sctx, cancel := gclock.ClockTimeout(ctx, a.g.clock(), budget)
	defer cancel()
	_, err := a.g.f.Clear(sctx, combat.ClearOpts{Radius: radius, Origin: &origin, Timeout: budget})
	return mapKillErr(ctx, sctx, err)
}

func (a bossActs) Antidote(ctx context.Context) error { return a.g.f.Antidote(ctx) }

func (a bossActs) DrinkHealing(ctx context.Context) error {
	err := a.g.f.Act(ctx, combat.DrinkLife)
	if errors.Is(err, combat.ErrNoPotion) {
		err = a.g.f.Act(ctx, combat.DrinkRejuv)
	}
	return err
}

// Loot picks up ground items around the spec's center: quest items by name whatever the pickit says, the rest by the
// pickit ("any" = the loosest strictness). Only items on the ground are ever clicked, never a chest.
func (a bossActs) Loot(ctx context.Context, spec boss.LootSpec) (int, error) {
	c := input.Point{X: spec.Center.X, Y: spec.Center.Y}
	o := loot.PickOpts{Radius: spec.Radius, Names: spec.Quest}
	if spec.Center != (boss.Pt{}) {
		o.Center = &c
	}
	for _, k := range spec.Kinds {
		if k == "any" {
			o.StrictSet, o.Strictness = true, 0
		}
	}
	rep, err := a.g.lt.PickUp(ctx, o)
	if err == nil && len(rep.Picked) == 0 && len(spec.Quest) > 0 {
		a.logGround(spec) // the quest item is not in reach: say what the engine's ground list holds (Proving Ground necro.act1-tools 2026-11-23)
	}
	return len(rep.Picked), err
}

// logGround logs every ground item near the loot center with its class, flags and distance, so a missing quest drop can be
// told from one that lies outside the radius or under another name.
func (a bossActs) logGround(spec boss.LootSpec) {
	s, err := a.g.e.Snapshot()
	if err != nil || s == nil || s.Player == nil {
		return
	}
	var items []string
	for _, u := range s.Ground {
		d := math.Hypot(float64(u.X-spec.Center.X), float64(u.Y-spec.Center.Y))
		items = append(items, fmt.Sprintf("class%d@%.0f", u.Class, d))
		if len(items) >= 30 {
			break
		}
	}
	a.g.e.Log.Info("boss quest drop: nothing picked, ground list", "quest", spec.Quest, "center", spec.Center, "player", [2]int{s.Player.X, s.Player.Y}, "ground", items)
}

func (a bossActs) ToTown(ctx context.Context) error { return a.g.toTown(ctx) }

// BossSurvival replaces the fighter's leave-game line for the fight of an encounter row that has its staging portal
// open (boss.FightTuner, review G1): the shared line is a field line and one boss hit is 17 to 28 percent of the bar.
func (a bossActs) BossSurvival(chickenPct int) func() {
	tn := &a.g.e.Tune.Combat
	save := tn.ChickenPct
	tn.ChickenPct = chickenPct
	if a.g.f != nil {
		a.g.f.SetStaged(true)
	}
	return func() {
		tn.ChickenPct = save
		if a.g.f != nil {
			a.g.f.SetStaged(false)
		}
	}
}

// YieldBelow implements boss.RetreatYielder: the fighter ends a staged slice as soon as the row's retreat line is crossed.
func (a bossActs) YieldBelow(line func(lifePct int, crowd func(radius int) int) bool) func() {
	if a.g.f == nil {
		return func() {}
	}
	a.g.f.SetStagedYield(line)
	return func() { a.g.f.SetStagedYield(nil) }
}

// MercWatch implements boss.MercWatcher: a script with MercWatchOff (Andariel) switches the fighter's merc-down leave rule off
// for its run (card mercchores).
func (a bossActs) MercWatch(on bool) func() {
	if a.g.f == nil {
		return func() {}
	}
	a.g.f.SetMercWatch(on)
	if !on {
		a.g.e.Log.Info("merc: watch off for the boss fight (a dead merc does not end it)")
	}
	return func() { a.g.f.SetMercWatch(true) }
}

func (a bossActs) Chicken(ctx context.Context) error {
	return a.g.f.Act(ctx, combat.Chicken)
}

// ---- runner ----

// superUniqueScripts are the scripts whose boss is a super unique matched by its number. V: the number is resolved
// from SuperUniques.txt by name. Council members (classes 345..347), Mephisto, Duriel and the other Act 2/3 bosses
// match by class, which is unique to them (docs/act3.md section 6), so they need no number.
// Hephasto, Shenk and Nihlathak carry their number from the 1.14d table in the script (V, docs/act4.md and act5.md); the
// lookup replaces it when the install says otherwise.
var superUniqueScripts = []string{boss.NameCountess, boss.NameHephasto, boss.NameShenk, boss.NameNihlathak}

// newBossRunner builds the runner over every act's scripts with the super unique numbers resolved from the tables.
func newBossRunner(g *bossGame) *actRunner {
	sc := boss.AllActs()
	if g.db != nil {
		for _, n := range superUniqueScripts {
			if su := g.db.SuperUniqueByName(n); su != nil && sc[n] != nil {
				sc[n] = sc[n].WithUniqueNo(su.ID)
			}
		}
	}
	var acts boss.Actions = bossActs{g}
	if k := g.stageKitOf(); k != nil {
		acts = stagedActs{bossActs{g}, k}
	}
	return &actRunner{FarmRunner: boss.FarmRunner{Act45Runner: boss.Act45Runner{
		Runner: boss.Runner{W: g, A: acts, Scripts: sc, Opts: boss.Opts{Log: func(msg string, kv ...any) { g.e.Log.Info(msg, kv...) }, CanTeleportFn: func() bool { return g.nv != nil && g.nv.HasTeleport() }, AndarielMinLevel: andarielFloor(g.e), FloorOff: task.TryActive, RetreatForce: g.e != nil && g.e.Tune.Boss.Retreat != 0, Behaviour: g.e != nil && g.e.Tune.Boss.Behaviour != 0, Rings: g.e != nil && g.e.Tune.Boss.Behaviour != 0 && g.e.Tune.Boss.HoldRings != 0, PullHold: g.e != nil && g.e.Tune.Boss.Behaviour != 0 && g.e.Tune.Boss.PullHold != 0, Restock: g.e != nil && g.e.Tune.Boss.RestockVisit != 0, MercShare: g.e != nil && g.e.Tune.Boss.MercShare != 0, MaxRetreats: brMaxRetreats(g.e), DrinkPct: bossDrinkPct(g.e), PreAntidotes: bossPreAntidotes(g.e), Hooks: boss.Hooks{
			BeforeAttack: func(ctx context.Context, _ boss.View, _ boss.Mon) error { return g.f.Buff(ctx) },
		}}},
		Ops: objectAdapter{e: g.e, nv: g.nv},
	}}}
}

// actRunner is boss.Act45Runner (Diablo with seals, the Ancients, Baal with waves) plus the High Council: the task layer
// asks for one boss, the game has three members, so the name runs boss.RunCouncil (first member required, the other two
// best effort).
type actRunner struct{ boss.FarmRunner }

func (r *actRunner) KillBoss(ctx context.Context, name string) error {
	if r.Scripts[name] == nil && name != boss.NameAncients && name != boss.NamePindleskin && name != boss.NameEldritch { // the Ancients are three scripts run by RunAncients; // e.g. Fangskin, an optional guard: not found lets the optional step skip
		return task.Errorf(task.KindNotFound, "boss: no script for %q", name)
	}
	if name != boss.NameCouncil {
		return r.FarmRunner.KillBoss(ctx, name)
	}
	res, err := boss.RunCouncil(ctx, r.W, r.A, r.Opts)
	r.Last = res
	return err
}

// bossRunner is what bossKill needs: both runners provide it.
type bossRunner interface {
	KillBoss(ctx context.Context, name string) error
	LastResult() boss.Result
}

func (r *actRunner) LastResult() boss.Result { return r.Last }

// bossKill is bot.TaskDeps.Boss: run the script and map its errors to the bot's sentinels and the task kinds
// (docs/boss.md section 3).
func bossKill(r bossRunner, log func(msg string, args ...any)) func(ctx context.Context, name string) error {
	return func(ctx context.Context, name string) error {
		err := r.KillBoss(ctx, name)
		res := r.LastResult()
		errText := ""
		if err != nil {
			errText = err.Error()
		}
		// A boss run is the board path by definition; the leveler's plain clear logs path=leveler on its combat kill line.
		c := attempt.Classify(attempt.Input{Killed: res.Killed, Err: errText, Phases: res.Phases, OwnExit: ctx.Err() != nil && bot.OwnExit(context.Cause(ctx)), Cancelled: ctx.Err() != nil})
		log("boss run", "boss", name, "killed", res.Killed, "loot", res.Loot, "phases", strings.Join(res.Phases, ","),
			"notes", strings.Join(res.Notes, "; "), "elapsed", res.Elapsed.Round(time.Second).String(), "bossMaxLife", res.BossMaxLife, "err", err,
			"path", attempt.PathBoard, "class", c.Class, "cause", c.Cause, "detail", c.Detail)
		log(journal.Msg, journal.KV(journal.EvAttempt, "boss", name, "path", attempt.PathBoard, "class", c.Class, "cause", c.Cause, "detail", c.Detail,
			"killed", res.Killed, "why", c.Why)...)
		return mapBossErr(err)
	}
}

func mapBossErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, boss.ErrEscaped):
		return fmt.Errorf("%w: %v", bot.ErrPortalOpened, err)
	case errors.Is(err, boss.ErrChicken):
		return fmt.Errorf("%w: %v", bot.ErrLeftGame, err)
	case errors.Is(err, boss.ErrTooWeak), errors.Is(err, boss.ErrAborted), errors.Is(err, boss.ErrLeftArena):
		return task.Wrap(task.KindDanger, err)
	case errors.Is(err, boss.ErrBossNotFound), errors.Is(err, boss.ErrBossLost):
		return task.Wrap(task.KindNotFound, err)
	case errors.Is(err, boss.ErrTimeout):
		return task.Wrap(task.KindTimeout, err)
	case errors.Is(err, boss.ErrDead):
		return task.Wrap(task.KindDeath, err)
	}
	return err
}

var (
	_ boss.World      = (*bossGame)(nil)
	_ boss.Actions    = bossActs{}
	_ boss.FightTuner = bossActs{}
)

// pinState tracks where consecutive unpinned calls ended.
type pinState struct {
	x, y, n int
}

// unpinned runs fn; after three consecutive calls that all ended within 6 subtiles of the first (the character is pinned
// in a crowd and combat's kite and dodge moves go nowhere instead of casting), the next calls run with kite and missile
// dodge off until the character gets away. The tuning is restored afterwards. V live (i2, Combi, 2026-10-29): the strict
// "same tile" variant never fired in the Barracks (the dodge nudges the character a tile or two each time).
func unpinned(e *env.Env, st *pinState, fn func() error) error {
	tn := &e.Tune.Combat
	saveK, saveD := tn.KiteEnabled, tn.DodgeRadius
	if st.n >= 3 {
		tn.KiteEnabled, tn.DodgeRadius = 0, 0
	}
	err := fn()
	tn.KiteEnabled, tn.DodgeRadius = saveK, saveD
	if after, e2 := e.Snapshot(); e2 == nil && after != nil && after.Player != nil {
		x, y := after.Player.X, after.Player.Y
		if st.n > 0 && abs(x-st.x) <= 6 && abs(y-st.y) <= 6 {
			st.n++
		} else {
			st.x, st.y, st.n = x, y, 1
		}
	}
	return err
}

// farmLoop is TaskDeps.Farm: boss.FarmLoop over the boss runner and this game, with the table from the plan data.
// Teleport (a FarmChar field the bot package cannot see) is filled from the navigator.
func farmLoop(g *bossGame, r *actRunner, log func(msg string, args ...any)) func(context.Context, bot.FarmCall) (boss.FarmReport, error) {
	return func(ctx context.Context, c bot.FarmCall) (boss.FarmReport, error) {
		tab, err := boss.DefaultFarmTable()
		if err != nil {
			return boss.FarmReport{}, err
		}
		fixed := c.Run
		if strings.EqualFold(fixed, "auto") {
			fixed = ""
		}
		tele := g.nv != nil && g.nv.HasTeleport()
		return boss.FarmLoop(ctx, g, teleOps{c.Ops, tele}, r, tab, boss.FarmOpts{
			Fixed: fixed, FirstHere: c.FirstHere, Limits: boss.Limits{Runs: c.Runs, Duration: c.Duration}, OnRun: c.OnRun,
			Log: func(f string, a ...any) { log("farm", "msg", fmt.Sprintf(f, a...)) },
		})
	}
}

type teleOps struct {
	boss.FarmOps
	tele bool
}

func (t teleOps) Char(ctx context.Context) (boss.FarmChar, error) {
	c, err := t.FarmOps.Char(ctx)
	c.Teleport = t.tele
	return c, err
}

// andarielFloor is the Andariel clvl knob (0 = the script's own floor when there is no env).
func andarielFloor(e *env.Env) int {
	if e == nil {
		return 0
	}
	// the script check cannot see the merc: it takes the lower floor, the campaign gate (internal/task) decides
	if f := e.Tune.Boss.AndarielLowFloor(); f > 0 {
		return f
	}
	return plandata.LowestFloor(plandata.GateAndariel) // no knob: the lowest class row, the campaign gate decides per class
}

// brMaxRetreats is the boss.brMaxRetreats knob (0 = the script's own number, also without an env).
func brMaxRetreats(e *env.Env) int {
	if e == nil || e.Tune == nil {
		return 0
	}
	return e.Tune.Boss.BRMaxRetreats
}

// bossDrinkPct is the boss.drinkPct knob (0 = the encounter row or the script's own line).
func bossDrinkPct(e *env.Env) int {
	if e == nil || e.Tune == nil {
		return 0
	}
	return e.Tune.Boss.DrinkPct
}

// bossPreAntidotes is the boss.preAntidotes knob (0 = the script's single pre-fight antidote).
func bossPreAntidotes(e *env.Env) int {
	if e == nil || e.Tune == nil {
		return 0
	}
	return e.Tune.Boss.PreAntidotes
}
