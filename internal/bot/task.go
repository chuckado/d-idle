package bot

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/boss"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/task"
	"d2lod-bot/internal/town"
)

// The campaign goal: internal/task decides WHICH step, this file lets it read the world (Env) and use the bot's
// capabilities (Actions). One taskStep runs one executor tick inside the usual r.do guard, so the watchdog, the death
// policy and the failsafe ladder apply unchanged (docs/task.md section 3).

// Dialog talks to a town NPC: open the dialog, pick the named option, close it. pick "" only opens and closes.
type Dialog interface {
	Talk(ctx context.Context, npc, pick string) error
}

// Objects clicks a named world object (quest tree, cairn stones, cage).
type Objects interface {
	Interact(ctx context.Context, object string) error
}

// QuestView is what the quest reader knows about one difficulty: task quest ids with their stage and evidence, and the
// area ids whose waypoint is active. The reader is fed from the save (internal/saves) and later from memory.
type QuestView struct {
	Quests map[string]task.QuestState
	WPs    map[int]bool
}

// QuestReader returns the view for a difficulty (0 normal, 1 nightmare, 2 hell); ok is false when nothing is known.
type QuestReader interface {
	Read(difficulty int) (QuestView, bool)
}

// TaskDeps are the optional capabilities of campaign goals. A nil Deps.Task refuses campaign goals at Start.
type TaskDeps struct {
	Dialog Dialog
	// Objects may be nil: steps that need it (Search for Cain) then fail with a visible needs_attention.
	Objects Objects
	// Waypoint activates the waypoint of the area the character stands in (nav.ActivateWaypoint); nil skips waypoints.
	Waypoint func(ctx context.Context) error
	// Quests may be nil: the task layer then decides from proxies only and reports Verified false.
	Quests QuestReader
	// Boss runs the scripted fight for the named boss (internal/boss through the d2bot adapter): travel to the arena if
	// needed, find, fight in phases, loot. Errors are already mapped (ErrPortalOpened, ErrLeftGame, task kinds). Nil: the
	// plain Explore + Fighter.Kill + PickUp fallback.
	Boss func(ctx context.Context, name string) error
	// Cube runs one Horadric Cube transmute over the named inputs (town.Transmute); nil: the step fails with a prereq.
	Cube func(ctx context.Context, inputs []string) error
	// HireMerc hires the act's mercenary with the aura (town.Hire, the row picked by aura); nil: a prereq fault.
	HireMerc func(ctx context.Context, act int, aura string) error
	// ClaimMerc takes the free Rogue from Kashya after Blood Raven (task.MercClaimer). nil = no backend: the claim step logs
	// "merc: claim step skipped (no backend)" and finishes; wire it when the merc package lands (agent/mercpolicy).
	ClaimMerc func(ctx context.Context) error
	// Farm runs the farm loop of a runs goal (boss.FarmLoop over the boss runner); nil refuses runs goals at Start.
	Farm func(ctx context.Context, call FarmCall) (boss.FarmReport, error)
	// QuestsLive: the reader sees in-session changes (a future memory reader). False for the save reader, whose file only
	// changes on Save and Exit.
	QuestsLive bool
}

// ---- state ---------------------------------------------------------------------------------------------

// taskState is the campaign bookkeeping of the Run goroutine (loop.task) plus the report the manager reads.
type taskState struct {
	ex         *task.Executor
	gen        uint64
	err        error      // sentinel error an action hit (portal opened, left the game ...) for r.do to react to
	mu         sync.Mutex // guards wp and the per-game resets of syncTaskGame: the quest board builds the world off the loop goroutine
	wp         map[int]bool
	killed     map[string]bool
	scene      int            // number of new games seen when killed/wp were last reset
	pseudo     map[string]int // pseudo items the actions set for this game (staff placed, book read, orb smashed)
	done       bool
	lastRep    time.Time
	blocks     int             // consecutive planning blocks (no eligible area, quest not ready), see planningBlock
	refused    map[string]bool // refusals already logged (noteStepRefused)
	andyLine   string          // last Andariel gate line logged (noteAndariel)
	andyRowErr string          // last class-row error logged by fillAndariel (once per text)
	pb         map[string]int  // planning blocks per quest step id, see parkStep
	parked     map[string]parkedGroup
	stepTitle  string         // title of the step the tick runs (the park reason names it)
	bj         blockedJourney // blocked quest step: spin guard and farm fallback (staletarget.go)
}

type taskReport struct {
	prog goals.Progress
	have bool
	gen  uint64
}

// Progress implements goals.ProgressReporter: the last campaign report of the running goal.
func (r *Runner) Progress() (goals.Progress, bool) {
	r.mu.Lock()
	gen := r.gen
	r.mu.Unlock()
	r.obMu.Lock()
	defer r.obMu.Unlock()
	rep := r.ob.taskRep
	return rep.prog, rep.have && rep.gen == gen
}

func (r *Runner) setTaskReport(gen uint64, p goals.Progress) {
	r.obMu.Lock()
	r.ob.taskRep = taskReport{prog: p, have: true, gen: gen}
	r.obMu.Unlock()
}

// noteKill remembers a kill by monster name for the current game (proxy evidence for boss quests).
func (r *Runner) noteKill(name string) {
	if name == "" {
		return
	}
	r.killMu.Lock()
	if r.killedNames == nil {
		r.killedNames = map[string]bool{}
	}
	r.killedNames[normName(name)] = true
	r.killMu.Unlock()
}

func (r *Runner) killedBoss(name string) bool {
	r.killMu.Lock()
	defer r.killMu.Unlock()
	n := normName(strings.TrimPrefix(name, "The "))
	for k := range r.killedNames {
		if k == n || k == "the"+n {
			return true
		}
	}
	return false
}

// ---- the step ------------------------------------------------------------------------------------------

func (r *Runner) campaign(c control) *task.Campaign { return c.spec.camp }

// phaseState picks the runner state shown while a step of the given phase runs.
func phaseState(phase string) (State, string) {
	switch phase {
	case "travel":
		return StateTraveling, "Quest: travelling"
	case "fight", "level":
		return StateClearing, "Quest: fighting"
	case "turn-in", "chore":
		return StateResupplying, "Quest: in town"
	}
	return StateTraveling, "Quest step"
}

// ensureTaskExecutor creates the executor of goal generation c.gen once per goal; the quest board slices share it.
func (r *Runner) ensureTaskExecutor(c control) {
	l := &r.loop
	if l.task.ex != nil && l.task.gen == c.gen {
		return
	}
	ex := task.NewExecutor(taskEnv{r}, taskActs{r, c})
	ex.Now = r.e.Clock.Now // strike expiry on the env clock: virtual under d2d lockstep (docs/d2d-determinism.md), wall on Game.exe as before
	ex.Hooks.OnStart = func(s task.Step) { r.noTP.Store(s.Constraints.NoTownPortal) }
	ex.Hooks.Progress = func() (int, bool) {
		_, _, pct, _, ok := r.Explored()
		return pct, ok
	}
	ex.Hooks.OnTimeout = func(s task.Step, n, pct int, extend bool) {
		r.e.Log.Info("step timeout", "step", s.ID, "n", n, "explored", pct, "extend", extend)
	}
	ex.Hooks.OnEnd = func(s task.Step, res task.Result) {
		r.noTP.Store(false)
		if res.Outcome == task.OutInterrupted {
			return // the guard's safety and trip interrupts are routine
		}
		r.e.Log.Info("task step", "step", s.ID, "outcome", res.Outcome.String(), "kind", res.Kind.String(), "err", res.Err, "attention", res.Attention)
	}
	l.task = taskState{ex: ex, gen: c.gen}
	r.obMu.Lock()
	r.ob.taskRep = taskReport{}
	r.obMu.Unlock()
}

// taskStep runs one executor tick of the campaign goal.
func (r *Runner) taskStep(ctx context.Context, snap *d2.Snapshot, c control) bool {
	l := &r.loop
	camp := c.spec.camp
	r.ensureTaskExecutor(c)
	ex := l.task.ex
	env := taskEnv{r}
	w, err := env.World(ctx)
	if err != nil {
		return false
	}
	// A target area left over from the leveling slice must not make the guard cancel the quest step (hero14 log: 1,906
	// re-plans); a step that clears sets its own target.
	r.setTargetArea(0)
	r.unparkDue(ex)
	plan := camp.Plan(w, ex)
	r.noteAndariel(w)
	if isBlockedPlan(plan) || !l.task.bj.retryAt.IsZero() {
		why := plan.Why
		if why == "" || !isBlockedPlan(plan) {
			why = l.task.bj.why
		}
		if r.journeyBlocked(ctx, snap, c, ex, strings.TrimPrefix(why, "blocked: ")) {
			return true
		}
		if w, err = env.World(ctx); err != nil {
			return false
		}
		plan = camp.Plan(w, ex)
	}
	step, _, hasStep := ex.Peek(plan, w)
	st, act := StateTraveling, "Quest: planning"
	if hasStep {
		st, act = phaseState(step.Phase)
		act += " (" + step.Title + ")"
		l.task.stepTitle = step.Title
	}
	if plan.Done {
		return r.campaignFinished(ctx, snap, c, w)
	}
	var res task.Result
	l.task.err = nil
	r.setWhy(WhyQuestStep, "step", stepTitle(hasStep, step.Title), "level", itoa(snap.Player.Level))
	ok := r.do(ctx, c, st, act, 40*time.Minute, "task step", func(ctx context.Context) error {
		res, _ = ex.Tick(ctx, camp)
		if l.task.err != nil {
			return l.task.err
		}
		if res.Outcome == task.OutInterrupted {
			// The guard cancelled the step. Returning nil here made do() read it as a success and drop the cancel cause,
			// so no potion, portal or chicken was ever carried out during a quest walk (G1 attempts 11 and 12, V).
			var si safetyInterrupt
			if cause := context.Cause(ctx); errors.As(cause, &si) {
				return cause
			}
		}
		// A failing step counts for the bot's own failure ladder too (close panels, town, a fresh game): the executor
		// only retries and blocks quests, it cannot get a character out of a place it cannot leave (LIVE: the Den).
		r.noteStepRefused(res)
		switch res.Outcome {
		case task.OutRetry, task.OutBlocked:
			if planningFault(res) {
				return r.planningBlock(ctx, res)
			}
			return res.Err
		case task.OutRan, task.OutDone, task.OutSkipped:
			l.task.blocks = 0
			delete(l.task.pb, res.StepID)
		}
		return nil
	})
	if w2, werr := env.World(ctx); werr == nil {
		r.setTaskReport(c.gen, camp.Report(w2, ex))
	}
	switch res.Outcome {
	case task.OutRan, task.OutDone, task.OutSkipped:
		r.journeyOK()
	case task.OutRetry, task.OutBlocked:
		if res.Err != nil && res.Kind == task.KindDanger {
			r.noteRefusal(ctx, res)
		}
	}
	switch res.Outcome {
	case task.OutDone:
		return r.campaignFinished(ctx, snap, c, w)
	case task.OutBlocked:
		if res.Stuck {
			r.selfPause(res.Attention)
			return true
		}
		return false // a blocked quest is routed around next tick; do not spin on it
	case task.OutWait:
		return false
	}
	return ok
}

// noteAndariel logs the Andariel gate verdict (level and kit) when it changes, from clvl 8 on, until she is dead.
func (r *Runner) noteAndariel(w task.World) {
	if w.Act > 1 || w.Level < 8 || (w.Difficulty != "" && w.Difficulty != "normal") || task.QuestDone(w, task.QAndariel) || w.Killed[task.BossAndy] {
		return
	}
	line := task.AndarielLine(w)
	if line == r.loop.task.andyLine {
		return
	}
	r.loop.task.andyLine = line
	r.e.Log.Info(line)
}

// noteStepRefused logs, once per step and reason, why the executor did not run a step it picked (a Ready fault: gear gate,
// banned area, missing potions). Without it a gated quest step (Talk to Charsi, Go to the Barracks) only showed as a
// state flicker at every new game (G1 attempt 6).
func (r *Runner) noteStepRefused(res task.Result) {
	if res.Err == nil || res.StepID == "" || (res.Outcome != task.OutRetry && res.Outcome != task.OutBlocked && res.Outcome != task.OutSkipped) {
		return
	}
	key := res.StepID + ": " + res.Err.Error()
	r.inv.noteRefusal(key)
	if res.Code != "" || res.Hold {
		r.inv.noteCodedRefusal()
	}
	l := &r.loop.task
	if l.refused == nil {
		l.refused = map[string]bool{}
	}
	if l.refused[key] {
		return
	}
	l.refused[key] = true
	r.e.Log.Info("quest step skipped", "step", res.StepID, "outcome", res.Outcome.String(), "kind", res.Kind.String(), "why", res.Err)
}

// campaignFinished: nothing left to do. The goal manager sees Current >= Target and ends the goal; until then the
// character waits at home.
func (r *Runner) campaignFinished(ctx context.Context, snap *d2.Snapshot, c control, w task.World) bool {
	if !r.loop.task.done {
		r.loop.task.done = true
		r.e.Log.Info("campaign finished", "level", w.Level)
	}
	return r.rest(ctx, snap, c)
}

// ---- Env -----------------------------------------------------------------------------------------------

type taskEnv struct{ r *Runner }

// World assembles one tick's read-only view (docs/task.md section 3.3).
func (e taskEnv) World(ctx context.Context) (task.World, error) {
	r := e.r
	if err := ctx.Err(); err != nil {
		return task.World{}, err
	}
	s := r.latest()
	if s == nil {
		if s = r.poll(); s == nil {
			return task.World{}, errors.New("task: not in a game")
		}
	}
	p := s.Player
	l := &r.loop
	w := task.World{
		Act: p.Act + 1, Difficulty: difficultyName(p.Difficulty), Area: task.Area(p.Area), InTown: p.InTown(),
		Dead: isDead(p), Level: p.Level, Gold: p.Gold,
		WPs: map[task.Area]bool{}, Quests: map[string]task.QuestState{}, Killed: map[string]bool{}, Items: map[string]int{},
		Cleared: map[task.Area]bool{}, Swept: map[task.Area]bool{},
	}
	w.Potions, _, _ = r.beltAndInv(s)
	in := r.resInput(s)
	w.Potions += in.Belt.PackHP + in.Belt.PackRV // World.Potions says belt and pack
	w.HasTP, w.ManaPotions = in.HasTP, in.Belt.MP
	r.fillKit(&w, s)
	r.fillAndariel(&w, p.Class)
	r.fillAndarielPlan(&w, p.Class)
	w.AndarielHold = r.e.Tune.Boss.AndarielHold != 0
	w.Antidotes = r.antidotes(s)
	if task.MercAlive != nil {
		w.MercAlive, w.MercKnown = task.MercAlive()
	}
	w.MercManual, w.MercNoHire = r.mercManual(), r.mercNoHire()
	w.MercClaimAsked = MercClaimOrder.Load()
	w.Caster = p.Class.Caster()
	w.BoardSM = r.questBoardOn()
	bt := r.e.Tune.Boss
	w.BRHigh = p.Class == d2.Sorceress || p.Class == d2.Druid || p.Class == d2.Amazon
	w.BR = task.BRKnobs{CasterLevel: bt.BRCasterLevel, MeleeLevel: bt.BRMeleeLevel, Potions: bt.BRPotions, ManaPotions: bt.BRManaPotions, TPCharges: bt.BRTPCharges, Gold: bt.BRGold}
	w.BRWaitLevel = l.br.waitLvl
	if g := r.gearVerdict(s); g.Gated {
		w.Gated, w.GatedWhy, w.SafeArea = true, g.Reason, task.Area(r.safeFarmArea(s))
		if !g.Naked && w.Potions == 0 && w.Gold > 0 {
			w.GatedFix = "potions" // the kit is the only reason and the purse pays for it: a town visit fixes it
		}
	}
	for a := range r.avoidedNow() {
		if r.avoidWhyOf(a) == whyBorderLoop {
			continue // the loop breaker never blocks a quest step (staletarget.go)
		}
		// A nav-fault skip (150 s "unreachable" or "nav-stuck") is no danger either: after the stones step the whole Act 1 chain
		// read "banned" and the re-entry through Stony Field was refused (Proving Ground cain.chain, 2026-11-19).
		if why := r.avoidWhyOf(a); r.banWaive.Load() && (dangerBan(why) || why == whyUnreachable || why == whyNavStuck) {
			continue // the player started this chunk and its readiness is not "too hard": the farm area's ban does not apply
		}
		if w.Banned == nil {
			w.Banned = map[task.Area]bool{}
			w.BanNote = map[task.Area]string{}
		}
		w.Banned[task.Area(a)] = true
		w.BanNote[task.Area(a)] = r.banNote(a)
	}
	w.HasMerc = d2.FindMerc(s).Alive
	r.fillRoute(&w, p.Class, p)
	w.DenMinLevel = r.denFloor(s)
	w.DenNoKitMinLevel = r.e.Tune.Campaign.DenNoKitMinLevel
	w.KitMinPotions = r.e.Tune.Campaign.KitMinPotions
	w.MercHireGold = [3]int{r.e.Tune.Campaign.HireGoldAct2, r.e.Tune.Campaign.HireGoldAct3, r.e.Tune.Campaign.HireGoldAct5}
	w.NoTownPortal = r.noTP.Load()
	if c, ok := r.d.Mover.(interface{ CanTeleport() bool }); ok {
		w.CanTeleport = c.CanTeleport()
	}
	if td := r.d.Task; td != nil && td.Quests != nil {
		if v, ok := td.Quests.Read(int(p.Difficulty)); ok {
			for q, st := range v.Quests {
				w.Quests[q] = st
			}
			for a, on := range v.WPs {
				w.WPs[task.Area(a)] = on
			}
		}
	}
	w.SaveOnly = r.d.Task != nil && r.d.Task.Quests != nil && !r.d.Task.QuestsLive
	if len(w.Quests) == 0 {
		w.Quests = nil // no reader: proxies only (World.Quests nil means exactly that)
	}
	r.syncGames() // the cleared set read below belongs to this game (the task path never passes runGoal)
	r.syncTaskGame()
	l.task.mu.Lock()
	for a, on := range l.task.wp {
		w.WPs[task.Area(a)] = w.WPs[task.Area(a)] || on
	}
	l.task.mu.Unlock()
	l.wp.init()
	r.drainTouched(s)
	for k := range l.wp.touched {
		if k.diff == int(p.Difficulty) {
			w.WPs[task.Area(k.area)] = true
		}
	}
	for _, boss := range campaignBosses {
		if l.task.killed[boss] || r.killedBoss(boss) {
			w.Killed[boss] = true
		}
	}
	denOpen := false // the quest word is the truth for the Den: an exhausted sweep is not "every monster dead"
	if met, known := r.questObjectiveMet(task.QDen); known && !met {
		denOpen = true
	}
	for a, on := range l.cleared {
		if on && !(denOpen && a == areaDenOfEvil) {
			w.Cleared[task.Area(a)] = true
		} else if on {
			w.Swept[task.Area(a)] = true
		}
	}
	r.scanQuestItems(s, w.Items)
	for k, v := range l.task.pseudo {
		w.Items[k] = v
	}
	if w.HasMerc {
		w.Items[task.ItemMercenary] = 1
	}
	return w, nil
}

// syncTaskGame forgets per-game campaign memory (kills, own waypoint touches) when a new game started.
func (r *Runner) syncTaskGame() {
	r.obMu.Lock()
	n := r.ob.newGames
	r.obMu.Unlock()
	t := &r.loop.task
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.wp == nil || t.killed == nil || t.scene != n {
		if t.scene != n {
			if t.ex != nil {
				t.ex.ForgetFails()
			}
			r.killMu.Lock()
			r.killedNames = map[string]bool{}
			r.killMu.Unlock()
		}
		t.wp, t.killed, t.scene = map[int]bool{}, map[string]bool{}, n
		t.pseudo = map[string]int{}
	}
}

// campaignBosses are the uniques whose kill the World reports (the names the steps pass to KillBoss).
var campaignBosses = []string{task.BossBR, task.BossSmith, task.BossCount, task.BossAndy,
	task.BossRadament, task.BossFangskin, task.BossSummoner, task.BossDuriel, task.BossCouncil, task.BossMephisto,
	task.BossIzual, task.BossHephasto, task.BossDiablo, task.BossShenk, task.BossNihlathak, task.BossAncients, task.BossBaal}

// questItemNames are the pack items the steps ask about, by display name (the Act 2 and 3 names are V items.txt Display
// for the Act 2 ones, U for the Act 3 ones, docs/act3.md).
var questItemNames = []string{task.ItemMalus, task.ItemBark, task.ItemCainSc,
	task.ItemCube, task.ItemShaft, task.ItemStaffTop, task.ItemStaff, task.ItemBook, task.ItemScroll,
	task.ItemEye, task.ItemHeart, task.ItemBrain, task.ItemFlail, task.ItemWill, task.ItemJade, task.ItemGolden,
	task.ItemGidbinnRaw, task.ItemLamTome,
	// Acts 4 and 5 (names U until a live run read them, codes mss, hfh, ice, tr2 are V)
	task.ItemSoulstone, task.ItemHammer, task.ItemMalahPotion, task.ItemResScroll}

// questItemCodes maps the base codes of the Cain chain items to the name the steps ask for. The code wins over the
// display name: names differ by locale and by table build (V code internal/quest/act1.go ItemInifussScroll, ItemCairnKey).
//
// The Act 3 side quests (S misc.txt codes of internal/loot QuestItemCodes; j34 and g34 are V in docs/act3.md): the Jade Figurine
// read as absent in drill.act3s.golden_bird although `debug give j34 pack` had put it in the pack, because the display name
// of the lab's items table is not the one the steps ask for.
var questItemCodes = map[string]string{"bks": task.ItemBark, "bkd": task.ItemCainSc,
	// the Horadric Staff parts (S misc.txt and weapons.txt codes, the set internal/loot/questcodes_test.go keeps)
	"box": task.ItemCube, "msf": task.ItemShaft, "vip": task.ItemStaffTop, "hst": task.ItemStaff,
	"ass": task.ItemBook, "tr1": task.ItemScroll,
	"j34": task.ItemJade, "g34": task.ItemGolden, "bbb": task.ItemLamTome,
	// g33 is the Gidbinn Ormus takes; d33 is the decoy dagger (V read decomp77 Q7, Q9)
	"g33": task.ItemGidbinnRaw}

// cubeCode is the base code of the Horadric Cube (V items.txt, internal/loot HasCube).
const cubeCode = "box"

// questPickupRadius widens the pick-up radius (subtiles) for quest items that can lie further from the hero than the
// default 30 (U: 60 is a margin over the 25 subtile Council spread, V decomp68 Q5; not measured live).
var questPickupRadius = map[string]int{task.ItemFlail: 60}

func (r *Runner) scanQuestItems(s *d2.Snapshot, out map[string]int) {
	if r.d.Catalog == nil || s.Inventory == nil {
		return
	}
	for i := range s.Inventory.Items {
		u := &s.Inventory.Items[i]
		// the game wears a quest weapon picked up from the ground (docs/act2.md P1), so worn counts as held
		if u.Item == nil {
			continue
		}
		m, ok := r.d.Catalog.Item(u.Class)
		if !ok {
			continue
		}
		// the game keeps the Horadric Cube in the pack, the stash or its own slot (decomp77 B6); every other quest item is
		// read from the pack or worn only
		if w := u.Item.Where; w != d2.ContInventory && w != d2.ContEquipment &&
			!(m.Code == cubeCode && (w == d2.ContStash || w == d2.ContCube)) {
			continue
		}
		if n, ok := questItemCodes[m.Code]; ok && m.Code != "" {
			out[n]++
			continue
		}
		for _, n := range questItemNames {
			if m.Name == n {
				out[n]++
			}
		}
	}
}

// ---- Actions -------------------------------------------------------------------------------------------

type taskActs struct {
	r *Runner
	c control
}

// tag maps the bot's errors to the task layer's kinds. Sentinels that r.do must see (an opened portal, a left game)
// are remembered for r.do. An opened portal travels as KindFatal (an interrupt, no failure counted), a chicken exit as KindDeath.
func (a taskActs) tag(err error) error {
	if err == nil {
		return nil
	}
	r := a.r
	switch {
	case errors.Is(err, ErrLeftGame):
		// A chicken exit is a failed attempt, counted against its own (higher) limit: a boss that is too strong does not
		// loop forever through fresh games, but a kit that drinks and retreats at the Smith is not "too weak" after three.
		r.loop.task.err = err
		return task.Wrap(task.KindChicken, err)
	case errors.Is(err, ErrPortalOpened):
		r.loop.task.err = err
		return task.Wrap(task.KindFatal, err)
	case errors.Is(err, errAreaGated):
		return task.Wrap(task.KindDanger, err)
	}
	if s := r.latest(); s != nil && isDead(s.Player) {
		return task.Wrap(task.KindDeath, err)
	}
	if strings.Contains(err.Error(), "no route") {
		return task.Wrap(task.KindNotFound, err)
	}
	return err
}

func (a taskActs) Travel(ctx context.Context, ar task.Area) error {
	a.r.questTravel.Store(true)
	defer a.r.questTravel.Store(false)
	r := a.r
	err := r.travelTo(ctx, int(ar))
	var leg *legFault
	if err != nil && ctx.Err() == nil && errors.As(err, &leg) && !r.d.Plan.IsTown(leg.from) && r.d.Town != nil && !r.deadNow() && r.sameLegAgain(leg) {
		// The retry of a quest step started from the same place and failed on the same exit (live 2026-11-28, L3: three
		// tries from one cell beside the stairs in 27 s). Leave by town portal so the next try arrives another way.
		r.loop.legFail = legFault{}
		r.e.Log.Warn("quest travel: the same exit failed again, leaving by town portal before the retry", "from", r.areaName(leg.from), "to", r.areaName(leg.to), "err", err)
		if terr := r.d.Town.ToTown(ctx); terr != nil {
			r.e.Log.Warn("quest travel: town portal failed", "err", terr)
		}
	}
	return a.tag(err)
}

// ClearAround implements task.StallRecoverer: a bounded fight around the character frees a walk stuck in a pack.
func (a taskActs) ClearAround(ctx context.Context) error {
	_, err := a.r.d.Fighter.Clear(ctx, ClearOpts{Radius: 40})
	return a.tag(err)
}

// TeleportHopper is the optional part of a Mover that can hop into an area by teleport (needs the Teleport key).
type TeleportHopper interface {
	TeleportToArea(ctx context.Context, levelNo int) error
}

// TeleportToward implements task.StallRecoverer: without a hopping Mover it is task.ErrNoTeleport, so the caller
// falls back to Clear and retry.
func (a taskActs) TeleportToward(ctx context.Context, ar task.Area) error {
	h, ok := a.r.d.Mover.(TeleportHopper)
	if !ok {
		return task.ErrNoTeleport
	}
	return a.tag(h.TeleportToArea(ctx, int(ar)))
}

func (a taskActs) ToTown(ctx context.Context) error {
	if s := a.r.latest(); s != nil && s.Player.InTown() {
		return nil
	}
	if err := a.r.d.Town.ToTown(ctx); err != nil {
		if a.r.resInput(a.r.latest()).HasTP {
			return a.tag(err)
		}
		return task.Wrap(task.KindResource, err)
	}
	a.r.poll() // the executor confirms the step on the latest snapshot: it must see the town (V lockstep run 2026-12-03: "home ran but is still needed" three times in 0.3 s parked Andariel)
	return nil
}

// Clear sweeps the area until exploration is exhausted (docs/task.md 3.4: ErrExplored is success).
func (a taskActs) Clear(ctx context.Context, ar task.Area) error {
	r := a.r
	area := int(ar)
	if cur := r.curArea(); cur != area {
		r.questTravel.Store(true)
		err := r.travelTo(ctx, area)
		r.questTravel.Store(false)
		if err != nil {
			return a.tag(err)
		}
	}
	r.obMu.Lock()
	r.ob.targetArea = area
	r.obMu.Unlock()
	defer func() {
		r.obMu.Lock()
		r.ob.targetArea = 0
		r.obMu.Unlock()
	}()
	hunts := 0
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !r.loop.cleared[area] {
			if err := r.sweepPass(ctx, area); err != nil {
				return a.tag(err)
			}
			continue
		}
		// Exploration ran out. That is not "every monster is dead": the fighter sets targets aside (no shot, unreachable)
		// and the quest needs them all (LIVE: the Den was declared cleared with 11 monsters near). Walk to the nearest
		// leftover and fight again, a bounded number of times.
		s := r.latest()
		if s == nil {
			return nil
		}
		left := r.aliveHostiles(s)
		if len(left) == 0 {
			return nil
		}
		if hunts >= 25 {
			r.e.Log.Warn("campaign clear: leftovers given up", "area", area, "left", len(left))
			return nil
		}
		hunts++
		r.loop.cleared[area] = false
		r.loop.futile = false
		u := left[0]
		r.e.Log.Info("campaign clear: hunting leftovers", "area", area, "left", len(left), "x", u.X, "y", u.Y, "hunt", hunts)
		if err := r.d.Mover.GoTo(ctx, input.Point{X: u.X, Y: u.Y}); err != nil && ctx.Err() == nil {
			r.e.Log.Info("campaign clear: cannot reach a leftover", "err", err)
		}
		r.pause(ctx, time.Duration(r.e.Tune.Bot.TickMs)*time.Millisecond)
	}
}

// aliveHostiles lists the living hostile monsters in the snapshot, nearest first.
func (r *Runner) aliveHostiles(s *d2.Snapshot) []d2.Unit {
	var out []d2.Unit
	hostile := r.hostiles(s)
	for i := range s.Monsters {
		if u := s.Monsters[i]; hostile(&u) {
			out = append(out, u)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		di := max(abs(out[i].X-s.Player.X), abs(out[i].Y-s.Player.Y))
		dj := max(abs(out[j].X-s.Player.X), abs(out[j].Y-s.Player.Y))
		return di < dj
	})
	return out
}

// bossRestartGap is the least time between two starts of the same boss run.
const bossRestartGap = 30 * time.Second

// markBossKilled records a boss kill for the campaign (World.Killed) in this game.
func (a taskActs) markBossKilled(name string) {
	r := a.r
	r.noteKill(name)
	r.syncTaskGame()
	r.loop.task.killed[name] = true
}

// countOwnExit counts a boss run the hero ended itself (a town portal, a chicken, a town trip) against the boss's
// ownExitBudget; the run that spends it sets bossSpent so the board parks the chunk. A pause, re-plan or shutdown is no exit.
func (r *Runner) countOwnExit(name string, budget int, err, cause error) {
	own := errors.Is(err, ErrPortalOpened) || errors.Is(err, ErrLeftGame) ||
		errors.Is(err, context.Canceled) && OwnExit(cause)
	if err == nil || !own {
		return
	}
	if r.loop.bossExits == nil {
		r.loop.bossExits = map[string]int{}
	}
	r.loop.bossExits[name]++
	r.e.Log.Info(fmt.Sprintf("boss %s: own exit %d/%d", name, r.loop.bossExits[name], budget))
	if r.loop.bossExits[name] >= budget {
		r.loop.bossSpent = name
	}
}

// KillBoss finds the named unit (exploring until it shows), kills it and picks up what it dropped.
func (a taskActs) KillBoss(ctx context.Context, name string) (ret error) {
	r := a.r
	if a.bossDead(name) {
		r.e.Log.Info("boss already dead: the kill step is done", "boss", name)
		a.markBossKilled(name)
		return nil
	}
	if name == boss.NameBloodRaven {
		worldFn := taskEnv{r}.World
		if r.loop.brWorldFn != nil {
			worldFn = r.loop.brWorldFn
		}
		w, err := worldFn(ctx)
		if err != nil {
			return a.tag(err)
		}
		if err := r.brAttempt(w); err != nil {
			if s := r.latest(); s != nil && !s.Player.InTown() && r.d.Town != nil && ctx.Err() == nil && !strings.Contains(err.Error(), "attempts spent") {
				// the kit ran short on the way (or the level wait applies): restock from town, where the planner's gate sees it
				_ = r.d.Town.ToTown(ctx)
			}
			return a.tag(err)
		}
		defer func() { r.brFinish(ret, context.Cause(ctx)) }()
	}
	if n := boss.OwnExitBudget(name); n > 0 && name != boss.NameBloodRaven {
		defer func() { r.countOwnExit(name, n, ret, context.Cause(ctx)) }()
	}
	if td := r.d.Task; td != nil && td.Boss != nil {
		// At most one start per bossRestartGap and name: an aborted run (no kill) must not be restarted by the next
		// tick, 181 such starts of about 1 s each were logged in 87 minutes.
		if last, ok := r.bossStart[name]; ok {
			if wait := bossRestartGap - r.e.Clock.Now().Sub(last); wait > 0 {
				r.pause(ctx, wait)
				if ctx.Err() != nil {
					return a.tag(ctx.Err())
				}
			}
		}
		if r.bossStart == nil {
			r.bossStart = map[string]time.Time{}
		}
		r.bossStart[name] = r.e.Clock.Now()
		r.setTargetArea(0) // the leveling target of an earlier slice must not look like a border crossing
		r.setBossRun(true)
		err := td.Boss(ctx, name)
		r.setBossRun(false)
		if err != nil {
			if errors.Is(err, boss.ErrBossNotFound) && a.bossDead(name) {
				// the general fight killed him while the boss run looked for him (V drill act2drill5: Duriel)
				r.e.Log.Info("boss not found but dead: the kill step is done", "boss", name)
				delete(r.bossStart, name)
				a.markBossKilled(name)
				return nil
			}
			if ctx.Err() != nil {
				r.e.Log.Info("boss run cancelled from outside", "boss", name, "cause", context.Cause(ctx), "ran", r.e.Clock.Now().Sub(r.bossStart[name]).Round(time.Second).String())
				// A drink is no abort: the loop drinks and the run goes on at once. The restart gap is for runs that end
				// without a kill, and 30 s of waiting inside the Barracks crowd after every drink is worse than the drink
				// (V live, scenario act1.tools.malus: "safety drink-life" cancelled the Smith run again and again).
				var si safetyInterrupt
				if errors.As(context.Cause(ctx), &si) && (si.Action == SafetyDrinkLife || si.Action == SafetyDrinkRejuv || si.Action == SafetyDrinkMana) {
					delete(r.bossStart, name)
				}
			}
			return a.tag(err)
		}
		delete(r.bossStart, name)
		a.markBossKilled(name)
		return nil
	}
	want := normName(strings.TrimPrefix(name, "The "))
	find := func() (uint32, bool) {
		s := r.latest()
		if s == nil || r.d.Catalog == nil {
			return 0, false
		}
		for i := range s.Monsters {
			u := &s.Monsters[i]
			if !u.Alive() {
				continue
			}
			if m, ok := r.d.Catalog.Monster(u.Class); ok && normName(strings.TrimPrefix(m.Name, "The ")) == want {
				return u.ID, true
			}
		}
		return 0, false
	}
	id, ok := find()
	if !ok {
		if err := r.d.Mover.Explore(ctx, func() bool { _, seen := find(); return seen }); err != nil {
			return a.tag(err)
		}
		if id, ok = find(); !ok {
			if r.killedBoss(name) {
				return nil
			}
			return task.Errorf(task.KindNotFound, "%s not found after exploring the area", name)
		}
	}
	if err := r.d.Fighter.Kill(ctx, id); err != nil {
		return a.tag(err)
	}
	r.noteKill(name)
	r.syncTaskGame()
	r.loop.task.killed[name] = true
	if r.d.Loot != nil {
		if _, err := r.d.Loot.PickUp(ctx, PickOpts{Radius: 30}); err != nil {
			return a.tag(fmt.Errorf("pick up after %s: %w", name, err))
		}
	}
	return nil
}

func (a taskActs) Talk(ctx context.Context, npc, pick string) error {
	td := a.r.d.Task
	if td == nil || td.Dialog == nil {
		return task.Errorf(task.KindUI, "no dialog capability: cannot talk to %s", npc)
	}
	// Knob quests.stepExec: a talk step the data gives an exec row (the bark reading) runs on the generic executor.
	if a.r.e.Tune.Quests.StepExec == 1 {
		if chain, step, ok := execTalkStep(npc, pick); ok {
			return a.runExecStep(ctx, chain, step)
		}
	}
	return a.tag(td.Dialog.Talk(ctx, npc, pick))
}

func (a taskActs) Interact(ctx context.Context, object string) error {
	td := a.r.d.Task
	if td == nil || td.Objects == nil {
		return task.Errorf(task.KindUI, "no object interaction capability: cannot use %s", object)
	}
	// Decide Anya's state from the pack before the click: the thaw consumes Malah's potion.
	holdsPotion := false
	if object == AnyaObject {
		held := map[string]int{}
		if s := a.r.latest(); s != nil {
			a.r.scanQuestItems(s, held)
		}
		holdsPotion = held[task.ItemMalahPotion] > 0
	}
	if object == CageObject {
		return a.freeCain(ctx, td)
	}
	// Knob quests.stepExec: an object the data gives an interact row (the Cain tree, the orifice) runs on the executor.
	if a.r.e.Tune.Quests.StepExec == 1 {
		if ok, err := a.interactViaExecutor(ctx, object); ok {
			return err
		}
	}
	if err := a.tag(td.Objects.Interact(ctx, object)); err != nil {
		return err
	}
	if object == AnyaObject {
		// the same click touches her, and thaws her once Malah's potion is in the pack
		if holdsPotion {
			a.setPseudo(task.ItemAnyaThawed)
		} else {
			a.setPseudo(task.ItemAnyaTouched)
		}
		return nil
	}
	if object == TreeObject {
		// the click only drops the scroll (U); the task node has no pick-up of its own
		if err := a.pickUpAfterTree(ctx); err != nil {
			return err
		}
	}
	a.setPseudo(interactPseudo[object])
	return nil
}

// The scroll drops after the tree animation, not on the click (U, no live trace yet): look again for a few seconds
// before reporting that the click gave nothing.
const (
	treeDropPolls = 6
	treeDropWait  = time.Second
)

func (a taskActs) pickUpAfterTree(ctx context.Context) error {
	if a.r.d.Loot == nil {
		return task.Errorf(task.KindNotFound, "no looter: cannot pick up %s", task.ItemBark)
	}
	for i := 0; i < treeDropPolls; i++ {
		rep, err := a.r.d.Loot.PickUp(ctx, PickOpts{Radius: 30, Names: []string{task.ItemBark}})
		if err == nil && rep.Picked > 0 {
			return nil
		}
		if err != nil && task.Classify(a.tag(err)) != task.KindNotFound {
			return a.tag(err)
		}
		if ctx.Err() != nil {
			return a.tag(ctx.Err())
		}
		a.r.e.Clock.Sleep(treeDropWait)
	}
	return task.Errorf(task.KindNotFound, "tree clicked, but no %s dropped within %d polls", task.ItemBark, treeDropPolls)
}

// TreeObject is the Tree of Inifuss in the Dark Wood.
const TreeObject = "Tree of Inifuss"

// AnyaObject is the frozen Anya of the Frozen River (object 558, V "fana").
const AnyaObject = "Frozen Anya"

// The two object names of the Hellforge: put the Soulstone on it, then smash it with the Hammer in hand.
const (
	ForgePlaceObject = "Hellforge: place the Soulstone"
	ForgeSmashObject = "Hellforge: smash"
)

// UseForge implements task.ForgeUser: the Soulstone goes on the forge, the Hammer is swapped in and the forge clicked
// (U: the real procedure, docs/act4.md A4-6; the quest word 26 is the proof, the pseudo item only stops a repeat).
func (a taskActs) UseForge(ctx context.Context, soulstone, hammer string) error {
	td := a.r.d.Task
	if td == nil || td.Objects == nil {
		return task.Errorf(task.KindUI, "no object interaction capability: cannot use the Hellforge")
	}
	if err := a.tag(td.Objects.Interact(ctx, ForgePlaceObject)); err != nil {
		return err
	}
	err := a.UseWeapon(ctx, hammer, func(ctx context.Context) error {
		return a.tag(td.Objects.Interact(ctx, ForgeSmashObject))
	})
	if err == nil {
		a.setPseudo(task.ItemForgeUsed)
	}
	return err
}

// UseItem implements task.ItemUser: right-click the named pack item through the object adapter ("item:<name>").
func (a taskActs) UseItem(ctx context.Context, item string) error {
	return a.Interact(ctx, "item:"+item)
}

// interactPseudo names the pseudo item an object click proves (the world cannot see these effects in the pack).
var interactPseudo = map[string]string{
	OrificeObject:                task.ItemStaffPlaced,
	"cairn-stones":               task.ItemPortal, // the adapter walks through the portal it opened
	"item:" + task.ItemBook:      task.ItemBookRead,
	"item:" + task.ItemResScroll: task.ItemScrollRead,
}

func (a taskActs) setPseudo(name string) {
	if name == "" {
		return
	}
	a.r.syncTaskGame()
	a.r.loop.task.pseudo[name] = 1
}

// Transmute implements task.Transmuter over TaskDeps.Cube.
func (a taskActs) Transmute(ctx context.Context, inputs []string) error {
	td := a.r.d.Task
	if td == nil || td.Cube == nil {
		return task.Errorf(task.KindPrereq, "the bot has no Horadric Cube capability")
	}
	// Knob quests.stepExec: a recipe the data gives a transmute row (the Horadric Staff) runs on the executor.
	if a.r.e.Tune.Quests.StepExec == 1 {
		if chain, step, ok := execRow(&execCubes, cubeKey(inputs)); ok {
			return a.runExecStep(ctx, chain, step)
		}
	}
	return a.tag(td.Cube(ctx, inputs))
}

// HireMerc implements task.MercHirer over TaskDeps.HireMerc.
func (a taskActs) HireMerc(ctx context.Context, act int, aura string) error {
	td := a.r.d.Task
	if td == nil || td.HireMerc == nil {
		return task.Errorf(task.KindPrereq, "the bot has no mercenary hire capability")
	}
	return a.tag(td.HireMerc(ctx, act, aura))
}

// MercAura implements task.MercAuraChooser: the class row for the snapshot's difficulty, else the default row.
func (a taskActs) MercAura() (string, bool, error) {
	s, err := a.r.e.Snapshot()
	if err != nil {
		return "", false, err
	}
	want, ok, err := town.HirePolicy(s.Player.Class, data.Difficulty(s.Player.Difficulty), d2.Merc{}, 0)
	_ = ok // gold is the hire step's own check; only the aura is asked here
	if err != nil {
		return "", false, err
	}
	return want.Aura, true, nil // the class row, else the data default of this difficulty (classtraits.json)
}

// ClaimFreeMerc implements task.MercClaimer over TaskDeps.ClaimMerc. Without a backend it is a logged no-op, never an error.
func (a taskActs) ClaimFreeMerc(ctx context.Context) error {
	td := a.r.d.Task
	if td == nil || td.ClaimMerc == nil {
		a.r.e.Log.Info("merc: claim step skipped (no backend)")
		return nil
	}
	if err := td.ClaimMerc(ctx); err != nil && !errors.Is(err, task.ErrClaimUnsupported) {
		return a.tag(err)
	}
	MercClaimOrder.Store(false) // done, or nothing to claim: the player's order is spent
	return nil
}

// SmashOrb implements task.OrbSmasher: swap the quest weapon in, click the Compelling Orb (the object adapter keeps
// clicking until its mode changes), swap back. The orb is only ever clicked through Interact.
func (a taskActs) SmashOrb(ctx context.Context, weapon string) error {
	err := a.UseWeapon(ctx, weapon, func(ctx context.Context) error {
		td := a.r.d.Task
		if td == nil || td.Objects == nil {
			return task.Errorf(task.KindUI, "no object interaction capability: cannot smash the orb")
		}
		return a.tag(td.Objects.Interact(ctx, OrbObject))
	})
	if err == nil {
		a.setPseudo(task.ItemOrbSmashed)
	}
	return err
}

// OrbObject is the object name the adapter resolves to the Compelling Orb (object 404, V objects.txt).
const OrbObject = "Compelling Orb"

func (a taskActs) PickUp(ctx context.Context, item string) error {
	if a.r.d.Loot == nil {
		return task.Errorf(task.KindNotFound, "no looter: cannot pick up %s", item)
	}
	// Knob quests.stepExec: a chest row of the data (interact, then pick up) already put the item in the pack.
	if a.r.e.Tune.Quests.StepExec == 1 && isQuestItemName(item) && a.packHolds(item) {
		return nil
	}
	radius := 30
	if r, ok := questPickupRadius[item]; ok {
		radius = r
	}
	rep, err := a.r.d.Loot.PickUp(ctx, PickOpts{Radius: radius, Names: []string{item}})
	if err == nil && rep.Picked == 0 {
		// nothing was taken: say so, so a step that clicks a stand first (the Malus) can tell "not on the ground" from "done" (V lab
		// 2026-11-23: a pick-up that took nothing returned nil and the board step was only "still needed")
		why := "not on the ground within reach"
		if rep.Skipped > 0 {
			why = fmt.Sprintf("seen but not taken (%d skipped)", rep.Skipped)
		}
		return task.Errorf(task.KindNotFound, "no %s: %s", item, why)
	}
	if err == nil && isQuestItemName(item) {
		// the report counts every item taken (gold, a javelin): only the named quest item in the pack counts (V lab 2026-11-23,
		// stepgrounds stand_click_pickup: the pick-up took three other items, returned nil and the step was "still needed")
		a.r.poll()
		if s := a.r.latest(); s != nil && a.r.d.Catalog != nil {
			got := map[string]int{}
			a.r.scanQuestItems(s, got)
			if got[item] == 0 {
				return task.Errorf(task.KindNotFound, "no %s in the pack after the pick-up (%d other items taken)", item, rep.Picked)
			}
		}
	}
	return a.tag(err)
}

// packHolds: the latest snapshot's pack has the named quest item.
func (a taskActs) packHolds(item string) bool {
	a.r.poll()
	s := a.r.latest()
	if s == nil || a.r.d.Catalog == nil {
		return false
	}
	got := map[string]int{}
	a.r.scanQuestItems(s, got)
	return got[item] > 0
}

// isQuestItemName: the item is one scanQuestItems counts (a named quest item), so the pack can confirm it.
func isQuestItemName(name string) bool {
	for _, n := range questItemNames {
		if n == name {
			return true
		}
	}
	return false
}

func (a taskActs) ActivateWaypoint(ctx context.Context, ar task.Area) error {
	r := a.r
	td := r.d.Task
	if td == nil || td.Waypoint == nil {
		return task.Errorf(task.KindNotFound, "no waypoint capability")
	}
	if cur := r.curArea(); cur != int(ar) {
		if err := r.travelTo(ctx, int(ar)); err != nil {
			return a.tag(err)
		}
	}
	if err := td.Waypoint(ctx); err != nil {
		return a.tag(err)
	}
	r.syncTaskGame()
	r.loop.task.mu.Lock()
	r.loop.task.wp[int(ar)] = true
	r.loop.task.mu.Unlock()
	return nil
}

func (a taskActs) Chores(ctx context.Context) error {
	plan := a.r.fullChores("task")
	// the route guard counts belt and pack: buy up to its minimum plus a buffer (the road drinks potions), not only to the belt plan
	plan.KitHealing = a.r.e.Tune.Resource.KitMinHP + kitHealingBuffer
	s := a.r.latest()
	k := a.r.kitPlanOf(s)
	if k != nil { // town.plan >= 2: the shop buys to the plan's minima, belt plus pack
		plan.KitHealing = k.Healing + kitHealingBuffer
	}
	plan.KitMana = kitManaFor(s, k)
	if n := task.AntidotesFor(ctx); n > 0 && plan.Antidotes < n {
		// a boss gate's chores (Andariel's antidotes) below the level antidotesWanted starts buying at: buy what the gate checks
		plan.Antidotes = max(n, a.r.antidoteStock())
	}
	_, err := a.r.townChores(ctx, plan)
	a.r.poll() // the executor confirms the step on the latest snapshot: it must see what was just bought
	if err != nil {
		return task.Wrap(task.KindResource, err)
	}
	return nil
}

// kitHealingBuffer is the healing potions the task chores buy above the guard minimum (U: judgment; a hero at exactly the
// minimum drank below it on the first fight and parked the quest, Proving Ground act1.tools.malus).
const kitHealingBuffer = 2

// kitManaBuffer is kitHealingBuffer for mana: a caster that leaves town with exactly the guard minimum drinks below it in
// the first fight and the road closes again (seed 11: 725 "mana potions < 2 (caster)" blocks, docs/research/sorc-clvl16-plateau.md).
const kitManaBuffer = 1

// kitManaFor is the mana potions a town visit buys into belt plus pack: what the guard demands plus the buffer. The guard
// asks the plan's minimum, or task.RouteKitMana of a caster class when no plan answers; the shop used to buy nothing
// beyond the belt plan in that second case, so the two disagreed. 0 = the guard asks none (a class without mana use, or a
// plan without a mana line).
func kitManaFor(s *d2.Snapshot, k *task.KitPlan) int {
	n := 0
	switch {
	case k != nil:
		n = k.Mana
	case s != nil && s.Player != nil && s.Player.Class.Caster():
		n = task.RouteKitMana
	}
	if n <= 0 {
		return 0
	}
	return n + kitManaBuffer
}

// portalOnlyIdleMax bounds the LevelTo slices spent waiting in a portal-only level (2 s each).
const portalOnlyIdleMax = 30

// noAreaMsg is the text of LevelTo's no-target error; recovery treats it as a planning block.
const noAreaMsg = "no eligible reachable leveling area"

// LevelTo is one bounded slice of the reach_level loop toward level n: pick the planner's area, walk there, sweep once.
func (a taskActs) LevelTo(ctx context.Context, n int) error {
	r := a.r
	s := r.latest()
	if s == nil {
		return task.Errorf(task.KindUI, "not in a game")
	}
	r.syncGames() // a fresh game forgets its predecessor's cleared areas, else freshGameToLevel restarts in a loop
	if done, err := r.farmResetStep(ctx, s); done {
		return a.tag(err)
	}
	if done, err := a.mercDebtStep(ctx, s); done {
		return err
	}
	// A portal-only level (Tristram) has no walkable way out, so every farm target reads "no route", gets skipped as
	// unreachable for 150 s and the hero is sent to town: the free_cain chunk, accepted a second later, then found the Act 1
	// map banned (Proving Ground cain.chain, 2026-11-19; also the source of its run-to-run differences). Wait there for the
	// board instead, a bounded number of slices; then the normal way out (town portal) applies.
	if cur := s.Player.Area; data.PortalOnly(cur) && r.portalOnlyIdle.Add(1) <= portalOnlyIdleMax {
		r.e.Clock.Sleep(2 * time.Second)
		return nil
	} else if !data.PortalOnly(cur) {
		r.portalOnlyIdle.Store(0)
	}
	c := a.c
	c.spec = goalSpec{kind: goals.ReachLevel, level: n, label: fmt.Sprintf("reach level %d", n)}
	// the planner reads the goal's level through c.goal.Params.Level
	g := *c.goal
	g.Type, g.Params.Level = goals.ReachLevel, n
	c.goal = &g
	var target int
	ok := false
	for try := 0; try < 8; try++ {
		if target, ok = r.target(s, c); !ok {
			break
		}
		why := r.unreachable(ctx, s, target)
		if why == "" {
			break
		}
		// never stand still on a target the character cannot get to: avoid it for a while and pick the next best area
		r.skipArea(target, r.navSkip(), whyUnreachable)
		r.loop.stepArea = 0
		r.e.Log.Warn("leveling target not reachable, picking another", "area", target, "name", r.areaName(target), "why", why)
		ok = false
	}
	if !ok {
		// Every candidate was unreachable from where the character stands (G1 attempt 17: a dead-end tower cellar after a
		// failed corpse run): get out of the guarded, banned or recovery spot first, the next pick starts from town.
		if cur := s.Player.Area; !s.Player.InTown() && r.d.Town != nil && (r.recoveryActive() || r.areaGuardWhy(s, cur) != "" || r.banned(cur)) {
			r.e.Log.Info(fmt.Sprintf("recovery: leaving %s first", r.areaName(cur)), "area", cur)
			return a.tag(r.d.Town.ToTown(ctx))
		}
		if done, err := r.freshGameToLevel(ctx, s); done {
			return a.tag(err)
		}
		return task.Errorf(task.KindNotFound, noAreaMsg+" for level %d", s.Player.Level)
	}
	if r.d.Plan.IsTown(target) {
		return nil
	}
	if s.Player.Area != target {
		// target() published the area for the guard, which in the clearing state cancels any action running outside it
		// ("exploring crossed a border: walk back"). A walk to the target is exactly that, so the guard must not see the
		// target until the character is there (LIVE soak 2026-10-29: Stony Field to Dark Wood was cancelled after every
		// waypoint try, never reached nav, stalled 65 s each time).
		r.setTargetArea(0)
		err := r.travelTo(ctx, target)
		var leg *legFault
		if err != nil && ctx.Err() == nil && errors.As(err, &leg) && !r.d.Plan.IsTown(leg.from) && r.d.Town != nil && !r.deadNow() && r.sameLegAgain(leg) {
			// The same exit failed for the last target too: the fault is where the hero stands, not where it wants to go.
			// Charging it to every target in turn banned ten zones in 80 s from one cut-off cell (live 2026-11-28, L1).
			r.loop.legFail = legFault{}
			r.e.Log.Warn("leveling: the way out failed again, leaving by town portal", "from", r.areaName(leg.from), "to", r.areaName(leg.to), "err", err)
			return a.tag(r.d.Town.ToTown(ctx))
		}
		if err != nil && ctx.Err() == nil && !errors.Is(err, errAreaGated) && !r.deadNow() {
			// Any travel fault (no exit, nav timeout, "did not arrive") skips the target for a cool-down that doubles
			// with each repeat, so the next slice picks another area instead of walking the same bad exit again
			// (codereview2 R2; Gate 1 seed 17 minutes 299-315).
			d := r.targetFailSkip(target)
			r.skipArea(target, d, whyUnreachable)
			r.e.Log.Warn("leveling area unreachable", "area", target, "name", r.areaName(target), "err", err, "skipSec", int(d/time.Second))
		} else if err == nil {
			r.clearTargetFails(target)
		}
		return a.tag(err)
	}
	r.clearTargetFails(target) // standing in the target proves it is reachable
	r.setTargetArea(target)
	r.loop.levelSlice = true // emptyAreaLeave: bot.clearIdleMin applies to leveling slices only
	defer func() { r.loop.levelSlice = false }()
	return a.tag(r.sweepPass(ctx, target))
}

func (r *Runner) setTargetArea(a int) {
	r.obMu.Lock()
	r.ob.targetArea = a
	r.obMu.Unlock()
}

// freshGameToLevel is the leveling slice's answer to "every area worth farming is cleared in this game": walk home and
// start a new game (monsters respawn) rather than farm areas far below the character for no experience. done is false
// when that is not possible (no out-of-game flow, or nothing was cleared, so the lack of a target has another cause).
func (r *Runner) freshGameToLevel(ctx context.Context, s *d2.Snapshot) (done bool, err error) {
	dry := len(r.dryAreas()) > 0
	if r.d.Cycler == nil || len(r.loop.cleared) == 0 && !dry {
		return false, nil
	}
	if !s.Player.InTown() {
		return true, r.d.Town.ToTown(ctx)
	}
	if hold := r.freshHold(s.Player); hold > 0 {
		r.e.Log.Info("leveling: fresh game held back after a recovery", "waitSec", int(hold/time.Second))
		r.pause(ctx, min(hold, 5*time.Second))
		r.Beat()
		return true, ctx.Err()
	}
	if !r.freshAllowedFor(ctx, s, dry && len(r.loop.cleared) == 0) {
		return true, ctx.Err()
	}
	r.e.Log.Info("leveling: everything worth farming is cleared, starting a fresh game", "level", s.Player.Level, "cleared", len(r.loop.cleared),
		"noGainRestarts", r.loop.freshNoGain, "reason", "no area left to pick")
	return true, r.startFreshGame(ctx, s)
}

// freshAllowed is the progress check in front of a fresh game. It compares the experience with the one at the previous
// restart: a cycle that gained Route.FreshMinXP resets the no-gain count, a cycle that did not counts. A restart after
// a no-gain cycle waits Route.FreshGapSec; once Route.FreshMaxNoGain no-gain cycles in a row are reached the bot is
// "blocked: needs input" and probes one restart every Route.FreshBlockedSec, waiting in town in between, so a Gate run
// never sees the restart loop spin (Gate 2 rerun seed 13: 75 restarts in 4 h, no XP). The wait is sliced so a stop
// (ctx) and the watchdog heartbeat stay live. Returns false when ctx ended during the wait.
func (r *Runner) freshAllowed(ctx context.Context, s *d2.Snapshot) bool {
	return r.freshAllowedFor(ctx, s, false)
}

// freshDryGap is the floor between two fresh games when the last area ran dry: monsters do not respawn within a game, so a dry
// farm area needs a new game to be farmed again, and the xp-gain check below must not block it (Questy 2026-11-26: a broke hero
// waited 28 minutes in a dry Blood Moor, where a new game gains no xp for a clvl 13 hero but does refill the gold).
const freshDryGap = 5 * time.Minute

// freshAllowedFor is freshAllowed; dry says the restart is for an area that ran dry (skipped as dry-recovery or kill-drought):
// it only keeps freshDryGap between two restarts and does not count toward the no-gain bound.
func (r *Runner) freshAllowedFor(ctx context.Context, s *d2.Snapshot, dry bool) bool {
	rt, l := r.e.Tune.Route, &r.loop
	now, exp := r.e.Clock.Now(), s.Player.Exp
	if dry {
		if !l.freshAt.IsZero() {
			wait := l.freshAt.Add(freshDryGap).Sub(now)
			for wait > 0 && ctx.Err() == nil {
				step := min(wait, 5*time.Second)
				r.e.Clock.Sleep(step)
				r.Beat()
				wait -= step
			}
			if ctx.Err() != nil {
				return false
			}
		}
		l.freshAt, l.freshExp = r.e.Clock.Now(), exp
		return true
	}
	var gained uint32
	if !l.freshAt.IsZero() {
		if exp > l.freshExp {
			gained = exp - l.freshExp
		}
		if int(gained) >= rt.FreshMinXP {
			l.freshNoGain = 0
		} else {
			l.freshNoGain++
		}
	}
	if !l.freshAt.IsZero() && l.freshNoGain > 0 {
		gap, why := time.Duration(rt.FreshGapSec)*time.Second, "fresh game held back"
		if rt.FreshMaxNoGain > 0 && l.freshNoGain >= rt.FreshMaxNoGain {
			gap, why = time.Duration(rt.FreshBlockedSec)*time.Second, "blocked: needs input"
		}
		if wait := l.freshAt.Add(gap).Sub(now); wait > 0 {
			r.e.Log.Info("leveling: "+why, "xpGained", gained, "noGainRestarts", l.freshNoGain, "level", s.Player.Level, "waitSec", int(wait/time.Second))
			// the count was advanced for this cycle already: do not count it again when the wait ends in this same call
			for wait > 0 && ctx.Err() == nil {
				step := min(wait, 5*time.Second)
				r.e.Clock.Sleep(step)
				r.Beat()
				wait -= step
			}
			if ctx.Err() != nil {
				l.freshNoGain-- // the cycle will be judged again by the next call
				return false
			}
		}
	}
	l.freshAt, l.freshExp = r.e.Clock.Now(), exp
	return true
}

var _ task.Actions = taskActs{}
var _ task.StallRecoverer = taskActs{}
var _ task.WeaponUser = taskActs{}
var _ task.Transmuter = taskActs{}
var _ task.MercHirer = taskActs{}
var _ task.MercAuraChooser = taskActs{}
var _ task.OrbSmasher = taskActs{}
var _ task.Env = taskEnv{}

// walkableHops is the longest stretch of areas the character walks without a waypoint jump: the whole level chain from
// Rogue Encampment to Black Marsh is 5 hops, and every hop of it is an area the quest route walks anyway.
const walkableHops = 5

// longestWalk is the longest run of hops the character must walk to get from cur to the end of hops, using every
// activated waypoint the way travelTo does: walk to the first waypoint on the path (cur counts), jump to the last one,
// walk the rest. wp says whether a waypoint (or town) is activated at an area. A jump is only taken when its target
// passes jumpOK (not failed lately, waypoints on) and it skips at least minJump hops; with no such jump the whole route
// is walked, so a failed or too short waypoint trip does not lift the limit (codereview2 R1). The two walked stretches
// are compared one at a time, not added. Pure, for tests.
func longestWalk(cur int, hops []int, wp, jumpOK func(int) bool, minJump int) int {
	path := append([]int{cur}, hops...)
	first, last := -1, -1
	for i, a := range path {
		if !wp(a) {
			continue
		}
		if first < 0 {
			first = i
		} else if jumpOK(a) && i-first >= minJump {
			last = i
		}
	}
	if first < 0 || last < 0 {
		return len(hops)
	}
	return max(first, len(path)-1-last)
}

// unreachable says why the character cannot get to the area now ("" = it can): there must be a route from where it
// stands, and the walk it needs between waypoints must be a level chain of at most walkableHops areas (travelTo
// activates every waypoint it passes). It used to demand that the character stood at a waypoint or in town, so from
// a dungeon or Blood Moor a Dark Wood pick was "unreachable" for the whole run (Gate 1 0628: Dark Wood, Black Marsh
// and Cave Level 2 refused 28 times, the fallback farmed Cold Plains at 3 XP per kill).
func (r *Runner) unreachable(ctx context.Context, s *d2.Snapshot, target int) string {
	cur := s.Player.Area
	if cur == target {
		return ""
	}
	hops, err := r.d.Mover.Route(cur, target)
	if err != nil || len(hops) == 0 {
		if r.otherWay(s, cur, target) {
			return "" // travelTo has a waypoint, hub or town-portal way (the same predicates it tries)
		}
		return fmt.Sprintf("no route from %s: %v", r.areaName(cur), err)
	}
	if err := r.routeAllowed(s, cur, target, hops); err != nil {
		return err.Error() // a pick that needs a guarded or banned area on the way is no pick
	}
	const walkable = 3
	if len(hops) <= walkable {
		return ""
	}
	w, werr := taskEnv{r}.World(ctx)
	if werr != nil {
		return ""
	}
	wp := func(a int) bool { return w.WPs[task.Area(a)] || r.d.Plan.IsTown(a) }
	jumpOK := func(a int) bool {
		r.loop.wp.init()
		return r.e.Tune.Nav.UseWaypoints && !r.e.Clock.Now().Before(r.loop.wp.failed[wpKey{diffOf(s), a}])
	}
	minJump := max(2, int(r.e.Tune.Nav.WpMinDistance)) // as travelTo
	if n := longestWalk(cur, hops, wp, jumpOK, minJump); n > walkableHops {
		return fmt.Sprintf("%d hops and no activated waypoint on the way (%d to walk)", len(hops), n)
	}
	return ""
}

// UseWeapon implements task.WeaponUser over the town's hand (town.Town.UseWeapon); a Townsman without it is a prereq fault.
func (a taskActs) UseWeapon(ctx context.Context, item string, fn func(ctx context.Context) error) error {
	t, ok := a.r.d.Town.(interface {
		UseWeapon(ctx context.Context, item string, fn func(ctx context.Context) error) error
	})
	if !ok {
		return task.Errorf(task.KindPrereq, "the town module cannot swap weapons")
	}
	return a.tag(t.UseWeapon(ctx, item, fn))
}

// planningFault is a step result that says "the plan has nothing runnable for this character now" (no eligible area, the
// quest is not ready, the gate refuses the area) as opposed to a game or input fault. It must never climb the failsafe
// ladder: its rungs 3 and 4 restart the game, which fixes nothing about a plan (LIVE G1 attempt 4: four restarts in five
// minutes from level.14 not_found).
func planningFault(res task.Result) bool {
	if res.Stuck {
		return false // the executor's own "nothing runnable at all" pause
	}
	switch res.Kind {
	case task.KindNotFound, task.KindDanger:
		return true
	}
	return res.Err != nil && strings.Contains(res.Err.Error(), "not ready")
}

// Planning blocks: wait in town between them, relax the area bans, and after planBlockMax in a row pause for attention
// (the pause resumes by itself).
const (
	planBlockMax  = 4
	planBlockWait = 2 * time.Minute
)

// planningBlock handles one planning fault (waiting only when no area is eligible): walk home, wait planBlockWait in town, then let the planner try again with the
// character's own safe farm area (the gear gate's SafeArea) allowed again. It returns nil so the failsafe ladder never
// sees the block; it never restarts the game.
func (r *Runner) planningBlock(ctx context.Context, res task.Result) error {
	l := &r.loop
	if w := r.banWait(); w != "" && res.Kind == task.KindNotFound {
		// every way out is banned: that is waiting, not a failure; it counts toward no pause and raises no error. It
		// never lasts longer than the idle cap: then the least bad area is farmed anyway (areaskip.go).
		if r.idleBreak(false) {
			return nil
		}
		if s := r.latest(); s != nil && !s.Player.InTown() && r.d.Town != nil {
			if err := r.d.Town.ToTown(ctx); err != nil {
				return err
			}
		}
		r.setState(StateInTown, w)
		if r.e.Tune.Bot.TypedOutcome != 0 {
			// the ban is the need, its end the wake; handleRefused pauses and logs once per change
			return &Refused{StepOutcome{Kind: OutRefusedKind, Need: "area_banned", Wake: needTable["area_banned"].Wake, Why: "every way out is banned"}} // the minutes left change each look: they stay out of the key
		}
		r.pause(ctx, 5*time.Second)
		return nil
	}
	if r.parkStep(res) {
		if r.e.Tune.Bot.TypedOutcome != 0 {
			// the park is the refusal: the group is held back for parkMinutes, the planner farms meanwhile
			return &Refused{StepOutcome{Kind: OutRefusedKind, Need: "parked", Wake: needTable["parked"].Wake, Why: "quest step parked after repeated planning blocks"}}
		}
		return nil
	}
	l.task.blocks++
	if res.Kind != task.KindNotFound {
		// a quest that is not ready: the executor routes around it on the next tick, no waiting needed
		if r.e.Tune.Bot.TypedOutcome != 0 && refusedResult(res) {
			return classify(res).asError() // one refusal line per change, no failure count (handleRefused)
		}
		return nil
	}
	r.e.Log.Warn("planning blocked", "step", res.StepID, "kind", res.Kind.String(), "err", res.Err, "blocks", l.task.blocks)
	s := r.latest()
	if s == nil {
		return nil
	}
	if !s.Player.InTown() && r.d.Town != nil {
		if err := r.d.Town.ToTown(ctx); err != nil {
			return err // a walk home that fails is a real fault
		}
	}
	if l.task.blocks >= planBlockMax {
		l.task.blocks = 0
		r.selfPause(fmt.Sprintf("needs attention: %v. Waiting in town; retrying by itself.", res.Err))
		return nil
	}
	if r.gearVerdict(s).Gated {
		if a := r.safeFarmArea(s); a != 0 {
			r.obMu.Lock()
			delete(r.avoid, a)
			r.obMu.Unlock()
			delete(l.cleared, a)
		}
	}
	r.setState(StateInTown, "Planning blocked: waiting in town")
	for waited := time.Duration(0); waited < planBlockWait && ctx.Err() == nil; waited += 5 * time.Second {
		r.pause(ctx, 5*time.Second)
		r.rearm()
	}
	return nil
}

// CageObject is Cain's Gibbet in Tristram (the task node's object name; the adapter resolves it by object class).
const CageObject = "Cain's Cage"

// Bounds of the cage step. V drill L2 (docs/probes/search-for-cain-l2-2026-11-18.md): three awake Champion Skeleton
// Archers stand 2 to 3 cells from the arrival and killed a level 4 hero in under 200 ticks; opening the cage flips the
// quest word at once (0x0010 to 0x2012), no delay. cageGuardBudget bounds the fight, cageStalls the number of Clear
// calls that kill nothing while hostiles remain (unreachable or set aside by the fighter), cageClicks the tries to
// open the cage and cageWordWait how long the word is polled after a click.
const (
	cageGuardBudget = 150 * time.Second
	cageStalls      = 3
	cageClicks      = 3
	cageWordWait    = 6 * time.Second
)

// freeCain is the Interact of the cage: first the hostiles around the hero are fought with the normal Fighter (its
// survival and chicken logic stays active, so the class profile decides how), then the cage is clicked until the quest
// word of Search for Cain reads "reward pending" (bit 1, V). The click never starts while a hostile lives within the
// clear radius: it ends in a Danger fault instead. Without a live quest reader the click is taken as done (the word is
// then known from the save only).
func (a taskActs) freeCain(ctx context.Context, td *TaskDeps) error {
	if err := a.clearGuards(ctx); err != nil {
		return err
	}
	for try := 0; try < cageClicks; try++ {
		if err := a.tag(td.Objects.Interact(ctx, CageObject)); err != nil {
			return err
		}
		if td.Quests == nil || !td.QuestsLive {
			return nil
		}
		if a.awaitStage(ctx, td, task.QCain, task.StageCleared, cageWordWait) {
			return nil
		}
		a.r.e.Log.Info("cage: quest word unchanged after the click", "try", try+1)
	}
	return task.Errorf(task.KindNotFound, "the cage was clicked %d times but the quest word does not show Cain free", cageClicks)
}

// clearGuards fights until no hostile is within the clear radius, bounded by time and by stalls.
func (a taskActs) clearGuards(ctx context.Context) error {
	r := a.r
	radius := r.e.Tune.Bot.ClearRadius
	deadline := r.e.Clock.Now().Add(cageGuardBudget)
	stalls, buffed := 0, false
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		s, err := r.d.Snapshot()
		if err != nil {
			return a.tag(err)
		}
		n := r.hostileNear(s, radius)
		if n == 0 {
			return nil
		}
		if !r.e.Clock.Now().Before(deadline) || stalls >= cageStalls {
			return task.Errorf(task.KindDanger, "%d hostile units are still near the cage; not opening it", n)
		}
		if !buffed {
			buffed = true
			if err := r.d.Fighter.Buff(ctx); err != nil {
				r.e.Log.Warn("cage guards: buff failed", "err", err)
			}
		}
		res, err := r.d.Fighter.Clear(ctx, ClearOpts{Radius: radius, Interlude: r.goldGrab})
		if err != nil {
			return a.tag(err)
		}
		if res.Killed == 0 {
			stalls++
			r.pause(ctx, time.Duration(r.e.Tune.Bot.TickMs)*time.Millisecond)
		} else {
			stalls = 0
		}
	}
}

// awaitStage polls the quest reader until the quest reaches the stage or the wait ends.
func (a taskActs) awaitStage(ctx context.Context, td *TaskDeps, q string, want task.Stage, wait time.Duration) bool {
	r := a.r
	deadline := r.e.Clock.Now().Add(wait)
	for {
		diff := 0
		if s, err := r.d.Snapshot(); err == nil && s != nil && s.Player != nil {
			diff = int(s.Player.Difficulty)
		}
		if v, ok := td.Quests.Read(diff); ok && v.Quests[q].Stage >= want {
			return true
		}
		if ctx.Err() != nil || !r.e.Clock.Now().Before(deadline) {
			return false
		}
		r.e.Clock.Sleep(500 * time.Millisecond)
	}
}
