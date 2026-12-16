package bot

import (
	"context"
	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/goldfarm"
	"d2lod-bot/internal/readiness"
	"d2lod-bot/internal/repair"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/decide"
	"d2lod-bot/internal/diffready"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/event"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/task"
)

// Deps are the collaborators of a Runner. Mover, Fighter and Town are required; the rest are optional and each
// missing one has a documented fallback (docs/bot.md).
type Deps struct {
	// Freezer stops the game itself for the player's Pause (freeze.go); nil: Pause walks home and stops the bot only.
	Freezer Freezer
	Mover   Mover
	Fighter Fighter
	Town    Townsman
	Loot    Looter // nil: no pickup, no verdicts
	Catalog Catalog
	Plan    *Plan
	Health  Health // nil: game loss is inferred from unreadable memory
	Cycler  Cycler // nil: no fresh games, no re-entry after a chicken exit
	// Saver writes the character file on demand (d2d control verb save); nil: no save at a split (game.exe, --no-save).
	Saver  Saver
	Corpse Corpse // nil: click-the-spot default
	// CorpseTake clicks the player's corpse (optional; nil: the walk onto the spot is all the bot does).
	CorpseTake CorpseTaker
	Leveler    Leveler // nil: points are not spent
	Gear       Gear    // nil: no equip, no gear shopping
	// PlayerGear runs the player's queued equips at the gear step (in town); nil: none.
	PlayerGear PlayerGear
	// VaultKeep creates the vault items the player kept (vaultkeep.go); nil: none.
	VaultKeep VaultKeep
	Quester   Quester // nil: quest rewards are not claimed
	// Respec is the free Akara respec chore (respec.go); nil: inert (also for every build without an enabled respec row).
	Respec *RespecDeps
	Task   *TaskDeps // nil: campaign goals are refused at Start
	// Prepare runs once, in a game with nothing hostile near, before the first goal action (hotkey binding). A failure is
	// retried up to three times, then the bot carries on without.
	Prepare func(ctx context.Context) error
	// Snapshot reads the game state; default env.Env.Snapshot.
	Snapshot func() (*d2.Snapshot, error)
	// Restart, if set, restarts the game process (ladder step 4). Managed mode can implement it; nil skips the step.
	Restart func(ctx context.Context) error
	// SavedExp, if set, reads the experience stored in the character's .d2s (ok false: unreadable). Without it the
	// exp at game entry stands in for it (xp at risk logging).
	SavedExp func() (uint32, bool)
	// DiskLow, if set, reports that the disk is too full to write a character file safely: no planned save point then
	// (the game writes the file in place, so a save on a full disk can truncate it).
	DiskLow func() bool
	// Recycle, if set, is asked between goals (a new goal about to start, or idle), in town with nothing hostile near: it
	// restarts the game when the recycler's policy says so (docs/soak.md). did reports a restart that happened, reason says
	// why; an error means it half-ran (the game may be down) and is reported as a recycle_failed event.
	Recycle func(ctx context.Context) (did bool, reason string, err error)
	// RecycleDue, if set, is a cheap pre-check: the runner shows "Restarting the game" only when it says a recycle is due.
	RecycleDue func() (bool, string)
	// OnSnapshot, if set, is called after every successful in-game poll (display and telemetry feeds). It must be quick and
	// must not call back into the Runner.
	OnSnapshot func(*d2.Snapshot)
	// OnInvariant, if set, is called for every invariant line the monitor logs (invariants.go). Lab oracles (lockstep,
	// Proving Ground) set it to turn a run red. It must be quick.
	OnInvariant func(name, detail string)
	// Bus, if set, receives every event the bot emits (internal/event/MIGRATION.md steps 1 and 2). The Runner then
	// feeds Events() from its own bus subscription through event.ToGoals, so the goal manager keeps working unchanged.
	Bus *event.Bus
	// ZoneShadow, if set, returns the `zone shadow:` log line for the area the planner just chose (survival slice S-B,
	// docs/survival/power.md): the margin of the hero against the zone, for the log only. potions is the healing potion
	// count of the kit, -1 when the belt was not read. An empty line logs nothing. It must not change any decision.
	ZoneShadow func(s *d2.Snapshot, area int, diff string, potions int) string
	// ZoneChoice, if set, returns log lines (separated by newline) of the survival controller's shadow choice for the
	// plan's candidate zones of this difficulty (survival slice S-C, docs/survival/ledger.md). Log and API only: nothing
	// reads the result. It must not block and must not change any decision.
	ZoneChoice func(s *d2.Snapshot, area int, diff string, potions int, cands []ZoneCand) string
	// ZoneObserve, if set, receives the hard events and the area summaries the per-zone ledger learns from. Passive.
	ZoneObserve func(ZoneEvent)
	// QuestMargin, if set, is the quest board's read-only margin query (slice S4, docs/questboard.md "Readiness"): the hero as
	// readiness sees it and the hero's margin against a boss (nil without data for that boss; boss "" asks for the hero only).
	// potions is the healing potion count, -1 when the belt was not read. ok is false when the hero is unreadable. It must not
	// change any decision.
	QuestMargin func(s *d2.Snapshot, boss, diff string, potions int) (hero questboard.Hero, enc *questboard.Encounter, ok bool)
}

// goalSpec is a goal compiled at Start (names resolved, nothing left to fail later except travel).
type goalSpec struct {
	kind       goals.Type
	area       int // fixed target area (farm_area, kill_boss); 0 for reach_level and idle
	level      int
	difficulty string // "", normal, nightmare, hell
	label      string
	camp       *task.Campaign // campaign goals
}

type control struct {
	goal     *goals.Goal
	spec     goalSpec
	gen      uint64
	paused   bool
	stopping bool
	settings goals.Settings
}

// Runner is the real goals.Runner: a state machine driven by a tick loop on d2.Snapshot. Create it with New, start
// its goroutine with Run, and hand it to goals.New. See docs/bot.md.
type Runner struct {
	probeMu    sync.Mutex // road probe lines (roadprobe.go): once-per-game keys and the last entry verdict per area
	probeSeen  map[string]bool
	probeGame  int
	probeEntry map[int]string

	capParked  atomic.Bool
	playCap    atomic.Pointer[PlayCapGate] // the play-time cap (playcap.go); nil: none
	pointsGate atomic.Pointer[func() bool] // who spends points: nil = the bot (pointsgate.go)
	readiness  *readiness.Evaluator        // nil: no readiness model wired (TASK-218)

	// diffGo is the owner's go for a difficulty hop and diffWhy the last readiness line (diffready.go).
	diffGo  diffready.Consent
	diffMu  sync.Mutex
	diffWhy string

	e *env.Env
	d Deps

	mode      atomic.Pointer[ModeInfo] // resolved once per character (mode.go)
	modeFor   string
	modeApply atomic.Pointer[ModeApply] // character-load hook (SetModeApply)

	sellMemo sellMemo  // the last sell count and its snapshot (sellable.go)
	planWarn sync.Once // a failing town planner is logged once (routeguard.go kitPlanOf)
	kitRelax kitRelax  // the road kit self-heal clock (kitrelax.go)
	cfg      Config
	ch       chan goals.Event
	bus      *event.Bus
	sub      *event.Sub // bridge subscription (bus -> ch), nil without a bus

	gf       *goldfarm.Controller     // the player's Farm gold order (SetGoldFarm); nil: no order
	qb       *boardRT                 // the quest board executor (NewQuestBoard, questboard.go); nil: not wired
	qbMu     sync.Mutex               // guards qb and qbMake (the API goroutine builds the board of a hero too)
	qbLedger func() questboard.Ledger // the account wallet of the quest board (nil: no Ether hook); guarded by qbMu
	qbMake   QuestBoardMaker          // builds the board of the loaded hero (cmd/d2bot opens the plan store); nil: only NewQuestBoard
	gfRepair func() int               // gold Repair All would cost now
	gfArea   int                      // last farm zone logged
	rep      *repair.Controller       // the player's Repair now request (SetRepairTrip); nil: no repair trips

	// qbChoiceNotify is the push and feed line of a new item choice (questchoice.go); guarded by qbMu.
	qbChoiceNotify func(questboard.ChoiceEvent)

	wpHook func(areaID int, name string) // SetWaypointHook
	firsts *decide.Firsts                // SetLadderFirsts

	lootWalk atomic.Bool // true while walkBackLoot runs (LootWalking, for the watch minimap)

	lastStep atomic.Int64 // wall-clock unix nanos of the last finished loop iteration (heartbeat for the d2bot watchdog)
	noTimeAt time.Time    // noTimeLoop: game time of the last acting step
	noTimeN  int

	lastLogAt   atomic.Int64  // clock nanos of the last log record (stallguard.go)
	lastStallAt atomic.Int64  // clock nanos of the last stall line
	stalls      atomic.Int32  // stall lines since the process started (minute line key stalls)
	actionAt    atomic.Int64  // clock nanos when the running action began (runAction)
	fightProg   fightProgress // the guard's progress memory of a Fighting action (stallguard.go)
	fightTarget atomic.Uint32 // the target the guard blamed for a broken fight, taken by do()

	mu          sync.Mutex // control and status
	goal        *goals.Goal
	spec        goalSpec
	gen         uint64
	paused      bool
	stopping    bool
	stopped     bool // a Stop happened (Status reports stopped rather than idle)
	settings    goals.Settings
	setDirty    bool
	cancelAct   context.CancelCauseFunc
	st          State
	activity    string
	message     string
	char        goals.Character
	act0        int // 0-based act of the player at the last snapshot
	updated     time.Time
	stateSince  time.Time
	activeSince time.Time
	fatal       error
	errorUntil  time.Time

	killMu      sync.Mutex      // killedNames
	killedNames map[string]bool // normalized names of monsters killed in this game (campaign proxies)

	tpd            tpDumper // inv-tp-dump rate limit (tpdump.go)
	obMu           sync.Mutex
	navStall       stallMemory // card navstall: watchdog cancels of board steps by spot (navstall.go)
	healthMu       sync.Mutex  // serialises Health.Step, which runs outside obMu (see healthProbe)
	tpBuyMin       int         // scrolls bought this minute, set by tpDiag under obMu for failsafeKV
	ob             observer
	cp             checkpointState         // checkpoint portals (checkpoint.go)
	admit          admitState              // admission wiring state (admission.go)
	explain        explainState            // decision ring and standing refusals (explain.go)
	jr             journalRT               // board run journal and the watchdog's board facts (journal.go)
	inv            invMon                  // invariant monitor (invariants.go)
	relaunch       relaunchLog             // relaunches by reason (relaunch.go)
	arb            arbShadow               // intent arbiter in shadow mode (shadow.go); always on
	zmerc          zoneMerc                // merc alive/dead edge detection for ZoneObserve (zoneshadow.go)
	deathW         combat.DeathWeights     // lessons of Nightmare/Hell deaths, guarded by obMu (deathweights.go)
	dlog           *deathLog               // guarded by obMu
	avoid          map[int]time.Time       // areas out of play (death spiral, nav faults), guarded by obMu
	noMLvlSeen     map[int]bool            // xp rank warnings already logged (area*4+difficulty), guarded by obMu
	decMu          sync.Mutex              // decisions
	gearAdv        gearAdvice              // pure-read equipment advice for the player (gearadvice.go)
	decisions      []decisionNote          // last planner/runner decisions for the planner dump (deathrule.go)
	avoidWhy       map[int]string          // producer of each avoid entry (areaskip.go), guarded by obMu
	targetFailLast map[int]targetFailStamp // time and skip of the last failure per target, guarded by obMu
	targetFails    map[int]int             // consecutive failed walks to a leveling target (areaskip.go), guarded by obMu
	crossLog       []crossStamp            // recent "walked over an area border" re-plans (noteCrossing), guarded by obMu
	bounceLog      []crossStamp            // recent arrival bounces per area (noteBounce), guarded by obMu
	loopTrips      map[int]loopStamp       // border-loop breaker trips per target area (noteCrossing), guarded by obMu
	hmu            sync.Mutex              // lastError and ladderStep
	lastError      string
	ladder         int
	selfStop       bool                         // paused by the death-rate rule, guarded by mu
	merc           mercState                    // sticky merc knowledge and chore backoff (resource.go)
	drank          atomic.Int64                 // potions drunk, counted from every EvPotion event (combat emits them live; the observer's own diff is off there)
	playerCancelNs atomic.Int64                 // clock of the last guard interrupt for a player command (playerDue)
	stepMu         sync.Mutex                   // held for a whole loop step: the loop state is only touched under it or from the step itself (questboard.go world)
	noProfile      atomic.Bool                  // parked in town without a combat profile (noprofile.go)
	noProfileWhat  string                       // the park line last logged; loop goroutine only
	boardTraining  atomic.Bool                  // the board's last slice was its training slice: the leveling filler's own work (starvedcause.go)
	parkedBoard    atomic.Bool                  // quest board Idle mode: standing in town on purpose, the stall watchdog stays quiet (boardmode.go)
	cpCasting      atomic.Bool                  // checkpointStep's own portal cast is running: the guard must not cancel it
	noTP           atomic.Bool                  // the running task step has Constraints.NoTownPortal: no safety portal, no trip
	farmMu         sync.Mutex                   // guards farm
	farm           farmProgress                 // runs goal progress across farmStep restarts (farm.go)
	why            goals.Why                    // reason of the current activity (whyline.go); guarded by mu
	pendingWhy     goals.Why                    // announced by setWhy, taken by the next setLocked; guarded by mu
	journeyWhy     string                       // why the quest journey is blocked now, guarded by mu (staletarget.go)
	portalOnlyIdle atomic.Int32                 // LevelTo slices spent waiting in a portal-only level (reset on leaving it)
	banWaive       atomic.Bool                  // a player-started board chunk runs with a readiness below "too hard": a death-spiral ban does not stop it (boardRun)
	questTravel    atomic.Bool                  // a quest step is walking: a border-loop ban does not stop it (staletarget.go)
	inTown         atomic.Bool                  // the hero stands in a town area (observe.go): the roam coverage is not read there
	farmOff        string                       // why the farm loop is off for this session (mu)
	playerHandIn   atomic.Bool                  // the player's own hand-in tap is being served (boardHandIn): the reward hold is lifted for it
	engageHolds    atomic.Int64                 // guard cancels that engaged.go held back (log only)
	engagedLogAt   atomic.Int64                 // clock nanos of the last "engaged: pre-emption held" line
	engagedSince   atomic.Int64                 // clock nanos when the current engagement began (engaged.go), 0 = none
	bossRun        atomic.Bool                  // a boss script is running (Deps.Task.Boss): routine town trips wait, the guard's re-plan cancels are off
	chores         choreWatch                   // a town chore is running (townguard.go)
	backField      choreWatch                   // the leg back to the field is running (townguard.go)
	safetyBusy     atomic.Int32                 // safety actions in flight (carryOut); the item fast lane stays closed meanwhile (SafetyBusy)
	bossStart      map[string]time.Time         // start of the last unfinished boss run by name (taskActs.KillBoss, loop goroutine only)
	levelerPaused  bool                         // selfStop came from the leveler (LevelerPause), guarded by mu
	autoResumeAt   time.Time                    // a failsafe self pause ends by itself at this time (zero: waits for Resume), guarded by mu
	plp            playerPause                  // the player's Pause command (playerpause.go), guarded by mu
	rcl            recallState                  // the player's Recall now command (recall.go), guarded by mu
	frz            freezeState                  // the frozen Pause (freeze.go), guarded by mu
	wall           func() time.Time             // wall clock of the pause cap and its display; nil: time.Now (tests set it)
	freshBusy      atomic.Bool                  // startFreshGame is running (task.go)
	mlvlFn         func(int, d2.Difficulty) int // test hook for areaMLvl
	corpseRun      atomic.Bool                  // a corpse decision or run is under way: the early road guard does not apply
	corpseTown     corpseTownState              // a corpse waits in town after a fresh game (corpsereset.go)
	freshEnd       atomic.Int64                 // clock nanos when the last startFreshGame ended
	rst            playerReset                  // the player's Reset command (playerreset.go), guarded by mu
	lastSelfPause  time.Time                    // for the self pause backoff, guarded by mu
	pauseStreak    int
	panicTimes     []time.Time // recovered panics inside PanicWindow, guarded by mu
	panics         int         // all recovered panics, guarded by mu
	lastOverrun    time.Time   // the last time the panic budget was exceeded, guarded by mu
	crash          error       // set when the panic budget cannot be handled by pausing: Run returns it, guarded by mu

	// Main-goroutine-only state.
	loop loopState
}

// loopState belongs to the Run goroutine alone.
type loopState struct {
	gen              uint64 // generation the fields below belong to
	failures         int    // consecutive failed actions
	failFighting     bool   // failFight runs its sweep: a failure inside it waits as before (card monkgate)
	stuckStage       int
	legFail          legFault // the last travel leg that failed (L1: one cause is charged once)
	legFailAt        time.Time
	inLadder         bool // escalate is running: a stall inside a rung is that rung failing, not a new ladder
	ladderProgress   uint64
	rung3Cycles      int         // leave/re-enter cycles of rung 3 since the last real progress
	rung3Since       time.Time   // when the first of them started
	rung3Times       []time.Time // every rung-3 cycle inside bot.rung3WindowMin, NOT cleared by progress (g2d seed 11)
	ladderPauses     int         // failsafe pauses since the last real progress (the backoff exponent)
	restarts         int         // failsafe game restarts since the last real progress
	goneRestarts     int         // restarts after an unplanned game exit, same reset rule
	goneProgress     uint64
	restartTimes     []time.Time // unplanned restarts in the last hour
	trip             *trip
	stuckAt          time.Time
	cleared          map[int]bool // areas fully explored in this game
	farm             farmLoop     // the farm loop's visit, pending reset and return zone (farmreset.go)
	freshAt          time.Time    // when the last fresh game started (survives forgetGame: it is the cross-game progress check)
	freshExp         uint32       // experience at that moment
	freshNoGain      int          // fresh games in a row that gained under Route.FreshMinXP
	sweepKills       map[int]int  // kills per area in this game, for the sweep log line
	clearedGen       int          // ob.newGames value cleared belongs to
	stepArea         int          // planner choice (reach_level), kept until level or availability changes
	stepLevel        int
	needBuff         bool
	corpseTry        int
	waitNote         bool
	waitSince        time.Time // start of the current wait in town for area bans (areaskip.go)
	waitLast         time.Time
	diffTries        int       // failed or pending difficulty switches in a row (backoff exponent)
	diffNext         time.Time // no new switch attempt before this
	pendingErr       string
	rec              *recovery
	errGames         int
	stopTries        int
	lastRecycleCheck time.Time // idle (no goal) recycle polling
	saveNext         time.Time // earliest next save point after a failed or planned one
	lastPoints       int
	pointsTryAt      time.Time
	pointsFails      int
	pointsFailLvl    int
	gearAt           time.Time
	playerWhyAt      time.Time // last "waits for a safe moment" log line (noteDelayed)
	errandSkipUntil  time.Time // no errand trip before this (errandTripStep)
	playerActAt      time.Time // last attempt of the player's queued item actions (playerActionStep)
	vaultKeepNext    time.Time // no vault keep attempt before this while nothing changed (vaultKeepStep)
	vaultKeepPend    int       // queue length at the last attempt: a change makes the next attempt immediate
	// repair trip (repairtrip.go): when the wait for a safe moment began, retreat steps taken, loot pass done, no attempt before
	repairWaitSince time.Time
	repairRetreats  int
	repairLooted    bool
	repairRetryAt   time.Time
	shopLevel       int
	shopGold        int
	starved         bool
	broke           brokeState                                // recovery phase (broke.go)
	bossExits       map[string]int                            // runs of a boss the hero ended itself, per boss name (ownExitBudget)
	bossSpent       string                                    // a boss whose own-exit budget ran out; the board adapter parks its chunk
	br              brState                                   // Blood Raven attempt budget (broke.go)
	brWorldFn       func(context.Context) (task.World, error) // tests: replaces the world the Blood Raven gate reads
	starveNote      bool
	rebuyBar        int    // gold needed before the next gear rebuy trip
	gearNote        bool   // the gear gate was logged for this spell
	floorNote       string // last effective-floor lines logged (noteFloors)
	routeNote       string // last route guard / imbue verdict logged (one line per change)
	run             *LevelRun
	questPending    map[string]bool
	questDone       map[string]bool
	questTries      map[string]int // sweeps that ended with the quest objective still open
	hold            areaHold       // hysteresis of the planner's area choice
	claimSkipUntil  time.Time      // no claim trip before this (the last one failed)
	rogueClaimUntil time.Time      // no free Rogue claim before this (rogueClaimStep)
	mercDebtUntil   time.Time      // no own Blood Raven errand before this (mercDebtStep)
	rogueOpenAt     time.Time      // first tick the free Rogue claim was open (rogueErrandDue); zero = not open
	rogueErrandAt   time.Time      // last errand trip for the claim: no second one within claimErrandGap
	rogueGateLast   string         // last gate rogueGate logged
	rogueGateAt     time.Time      // no repeat of that line before this
	respec          respecState    // the free Akara respec chore (respec.go)
	beltFillNext    time.Time      // no belt fill attempt before this
	beltFillStuck   atomic.Bool    // the last belt fill moved nothing although the pack held beltable potions (packIsStock)
	diffBan         map[string]time.Time
	forceTrip       bool
	refusal         refusalState      // the last typed refusal (outcome.go)
	holds           map[string]string // refusal holds that are not steps (kit gate, town chores) -> wakeFacts at the last line
	rewardSince     time.Time         // when a restock trip first waited for a pending quest reward (holdTripForReward)
	healFails       int               // failed heal attempts while below the resume line; reset when life is back above it
	portalRetried   bool              // the cancelled-cast retry was used since the last arrival in town (portalretry.go)
	noPortalSince   time.Time         // first heal-trip failure for lack of a town portal in this stretch (noPortalLeave)
	recoveredAt     time.Time         // end of the last lost-game recovery (freshHold)
	lowLifeUntil    time.Time         // end of the current low-life wait (lowLifeWait); zero when not waiting
	reentries       []time.Time       // recent re-entries after a chicken (notInGame), pruned to reentryWindow
	flail           flailGuard        // anti-flail guard (flail.go)
	areaDoneAt      time.Time         // last "area done" trip home from the field (noTarget rate limit)
	futile          bool
	futilePos       input.Point
	futileUntil     time.Time
	goldIdleUntil   time.Time // gold stop/grab that took nothing: no gold stop until then (goldprio.go)
	// empty-area leave (emptyArea): the area watched, its kill count and the time it last changed
	emptyArea  int
	emptyKills int
	emptySince time.Time
	levelSlice bool // the running sweep belongs to a leveling slice (taskActs.LevelTo): bot.clearIdleMin applies
	// failed explores per area since the last kill (exploreGaveUp)
	exploreFails    map[int]exploreFail
	pp              pingPong // area ping-pong guard (noteArea)
	tpSeen          tpDebounce
	stallStage      int             // campaign stall ladder (stallguard.go): 0 quiet, 1 warned and fresh game tried
	stallAt         time.Time       // when stage 1 was reached
	shrineSeen      map[uint32]bool // shrines and wells seen this game (shrinestep.go)
	shrineTries     map[uint32]int  // walks to each, by unit id
	shrineUsed      int             // shrines and wells used this game
	fieldStallTaken int             // field stall rungs taken in this window (fieldstall.go)
	fieldStallSeen  time.Time       // campaignAt at the window start: a different value is progress
	townStallStage  int             // town stall rungs taken in this stay (townstall.go)
	townStallAt     time.Time       // start of the current rung's window
	townStallSeen   time.Time       // campaignAt at the window start: a different value is progress
	townLoopWas     bool            // the last look was in town (townloop.go)
	townLoopTrips   int             // town arrivals in a row with no kill, xp or quest step in between
	townLoopSeenK   time.Time       // killXPAt at the previous arrival
	townLoopSeenQ   time.Time       // questStepAt at the previous arrival
	emptyLast       time.Time       // last call: a longer pause (town trip, new game) restarts the count
	task            taskState
	wp              wpState
	prepared        bool
	prepTries       int
}

// New builds a Runner. It installs e.Emit (if unset) so behaviors publishing through the Env feed the same event channel.
func New(e *env.Env, d Deps, cfg Config) (*Runner, error) {
	if e == nil {
		return nil, errors.New("bot: nil env")
	}
	if d.Mover == nil || d.Fighter == nil || d.Town == nil {
		return nil, errors.New("bot: Mover, Fighter and Town are required")
	}
	if d.Plan == nil {
		p, err := LoadPlan(cfg.PlanDir)
		if err != nil {
			return nil, err
		}
		if e.Tune != nil && e.Tune.Leveler.FarmSchedule > 0 {
			if err := p.ApplyFarmBand(); err != nil {
				return nil, err
			}
		}
		d.Plan = p
	}
	if d.Snapshot == nil {
		if e.Read == nil {
			return nil, errors.New("bot: no snapshot source (Deps.Snapshot or Env.Read)")
		}
		d.Snapshot = e.Snapshot
	}
	if e.Clock == nil {
		e.Clock = env.RealClock{}
	}
	if e.Tune == nil {
		t := env.DefaultTuning()
		e.Tune = &t
	}
	if e.Log == nil {
		e.Log = discardLogger()
	}
	r := &Runner{e: e, d: d, cfg: cfg.WithDefaults(), ch: make(chan goals.Event, 2048), st: StateIdle, activity: "Idle",
		settings: goals.DefaultSettings()}
	r.stampLog()
	r.loop.cleared = map[int]bool{}
	r.avoid = map[int]time.Time{}
	r.avoidWhy = map[int]string{}
	r.targetFails = map[int]int{}
	dl, err := loadDeathLog(r.cfg.DeathLogPath)
	if err != nil {
		e.Log.Warn("death log not loaded, starting empty", "err", err)
	}
	r.dlog = dl
	if d.Bus != nil {
		r.bus = d.Bus
		r.sub = d.Bus.Subscribe("bot-manager-bridge", 2048)
		go r.bridge(r.sub)
	}
	if e.Emit == nil {
		e.Emit = r.emit
	}
	return r, nil
}

// emit publishes an event without blocking: when the channel is full the oldest event is dropped.
func (r *Runner) emit(ev goals.Event) {
	if ev.Type == goals.EvError {
		r.hmu.Lock()
		r.lastError = ev.Message
		r.hmu.Unlock()
	}
	if ev.Type == goals.EvKill {
		r.noteKill(ev.Monster)
	}
	if ev.Type == goals.EvPotion {
		r.drank.Add(1)
	}
	// The bus event types cannot carry Hold or the quest fields, so these go to the manager directly (the manager
	// republishes quest events; a hold is mirrored as info).
	if ev.Type == goals.EvQuest || ev.Hold {
		if ev.Hold && r.bus != nil {
			r.bus.Publish(event.FromGoals(goals.Event{Type: goals.EvInfo, Message: ev.Message}, event.SrcObserver))
		}
		r.push(ev)
		return
	}
	if r.bus != nil {
		r.bus.Publish(event.FromGoals(ev, event.SrcObserver))
		return
	}
	r.push(ev)
}

// bridge copies bus events that goals can express into the channel the manager reads (drop-oldest, never blocks).
func (r *Runner) bridge(sub *event.Sub) {
	for !r.bridgeLoop(sub) {
	}
}

// bridgeLoop forwards bus events until the subscription closes (true); a recovered panic returns false to go on.
func (r *Runner) bridgeLoop(sub *event.Sub) (closed bool) {
	defer func() {
		if v := recover(); v != nil {
			r.notePanic(v, debug.Stack())
		}
	}()
	for e := range sub.C() {
		if g, ok := event.ToGoals(e); ok && !isManagerKind(g.Type) {
			r.push(g)
		}
	}
	return true
}

// isManagerKind reports types the goal manager itself produces; they may be on the bus (for SSE) but must not loop back.
func isManagerKind(t goals.EventType) bool {
	switch t {
	case goals.EvKill, goals.EvDrop, goals.EvDeath, goals.EvLevelUp, goals.EvAreaChange, goals.EvPotion, goals.EvError:
		return false
	}
	return true
}

// Close ends the bus bridge. The runner needs no other cleanup.
func (r *Runner) Close() {
	if r.sub != nil {
		r.sub.Close()
	}
}

func (r *Runner) push(ev goals.Event) {
	for {
		select {
		case r.ch <- ev:
			return
		default:
		}
		select {
		case <-r.ch:
		default:
		}
	}
}

// Events implements goals.Runner.
func (r *Runner) Events() <-chan goals.Event { return r.ch }

// Configure implements goals.Configurer; the settings are applied between actions.
func (r *Runner) Configure(s goals.Settings) {
	r.mu.Lock()
	r.settings, r.setDirty = s, true
	r.mu.Unlock()
	r.wakeUp()
}

func (r *Runner) wakeUp() {} // the loop polls at TickMs; kept as the hook for a future wake channel

// Start implements goals.Runner: compile the goal and switch the loop over to it.
func (r *Runner) Start(g goals.Goal) error {
	spec, err := r.compile(g)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.fatal != nil {
		return fmt.Errorf("bot halted after a fatal error: %w", r.fatal)
	}
	gc := g
	r.goal, r.spec = &gc, spec
	r.gen++
	r.paused, r.stopping, r.stopped = false, false, false
	r.errorUntil = time.Time{}
	r.message = ""
	r.setLocked(StateIdle, "Starting: "+spec.label)
	r.cancelLocked(errNewGoal)
	return nil
}

// Pause implements goals.Runner. The loop freezes at the next safe moment: immediately in town, in the field once
// no hostile unit is within the clear radius.
func (r *Runner) Pause() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.goal != nil {
		r.paused = true
		if r.st != StatePaused {
			r.activity = "Pausing"
		}
	}
	return nil
}

// Resume implements goals.Runner.
func (r *Runner) Resume() error {
	if r.d.Freezer != nil && r.Frozen() {
		r.freezeOff(false, false) // a Resume from any source ends a frozen pause too (a failed thaw is logged and retried by the next press)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.paused = false
	if r.selfStop {
		r.selfStop, r.message = false, ""
	}
	r.autoResumeAt = time.Time{}
	if r.plp.want { // the manager's Resume ends the player's pause too
		r.plp.want, r.plp.held, r.plp.reason, r.plp.since = false, false, "", time.Time{}
		r.plp.save()
	}
	return nil
}

// Settled reports whether a Stop has finished: the bot is in town (or gave up trying) and idle. A runner that was never
// stopped is settled too.
func (r *Runner) Settled() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return !r.stopping
}

// Stop implements goals.Runner: abandon the goal and finish in town when possible.
func (r *Runner) Stop() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.goal == nil && !r.stopping {
		r.stopped = true
		return nil
	}
	r.goal = nil
	r.gen++
	r.paused, r.stopping, r.stopped = false, true, true
	r.errorUntil = time.Time{}
	r.message = ""
	r.setLocked(StateIdle, "Stopping")
	r.cancelLocked(errStop)
	return nil
}

// Status implements goals.Runner. It returns the cached view and never touches the game.
func (r *Runner) Status() goals.Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := goals.Status{Activity: r.activity, Why: r.why, Message: r.message, Character: r.char, Updated: r.updated, JourneyBlocked: r.journeyWhy, FarmResetOff: r.farmOff}
	if r.goal != nil {
		s.GoalID = r.goal.ID
	}
	switch {
	case r.selfStop && r.fatal == nil:
		s.State = goals.RunnerPaused
	case r.fatal != nil || r.st == StateError:
		s.State = goals.RunnerError
		if r.fatal != nil {
			s.Message = r.fatal.Error()
		}
	case r.goal == nil && (r.stopped || r.stopping):
		s.State = goals.RunnerStopped
	case r.goal == nil:
		s.State = goals.RunnerIdle
	case r.st == StatePaused:
		s.State = goals.RunnerPaused
	default:
		s.State = goals.RunnerRunning
	}
	return s
}

// State returns the internal state (for tests, logs and the debug endpoint).
func (r *Runner) State() State {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.st
}

// IdleSafe reports whether an update may restart the process now: the hero stands in town or the bot is not playing
// (no goal, paused, error). Travelling, clearing, a town trip and recovery are not safe (a fight or a chore would be
// cut). It reads the cached state only (cmd/d2bot/update.go gives it to selfupdate.Config.IdleSafe).
func (r *Runner) IdleSafe() bool {
	switch r.State() {
	case StateIdle, StateInTown, StatePaused, StateError:
		return true
	}
	return false
}

func (r *Runner) setLocked(st State, activity string) {
	now := r.e.Clock.Now()
	if st != r.st || r.stateSince.IsZero() {
		r.stateSince = now
		idle := r.goal != nil && r.goal.Type == goals.Idle
		if skippedState(r.st, false) && !skippedState(st, idle) {
			r.activeSince = now
		}
	}
	if activity != r.activity {
		r.noteDecision(string(st) + ": " + activity)
	}
	// The reason announced by setWhy belongs to the next activity set; a new activity without one has no reason.
	if r.pendingWhy.Code != "" || activity != r.activity {
		r.why, r.pendingWhy = r.pendingWhy, goals.Why{}
	}
	r.st, r.activity = st, activity
	r.updated = now
}

func (r *Runner) setState(st State, activity string) {
	r.mu.Lock()
	if r.st != st {
		r.e.Log.Info("state", "from", r.st, "to", st, "activity", activity)
	}
	r.setLocked(st, activity)
	r.mu.Unlock()
}

func (r *Runner) cancelLocked(cause error) {
	if r.cancelAct != nil {
		r.cancelAct(cause)
	}
}

func (r *Runner) control() control {
	r.mu.Lock()
	defer r.mu.Unlock()
	return control{goal: r.goal, spec: r.spec, gen: r.gen, paused: r.paused, stopping: r.stopping, settings: r.settings}
}

// compile resolves a goal's names without touching the game. It is the only place Start can fail.
func (r *Runner) compile(g goals.Goal) (goalSpec, error) {
	p := g.Params
	spec := goalSpec{kind: g.Type, difficulty: p.Difficulty}
	switch g.Type {
	case goals.Idle:
		spec.label = "rest in town"
	case goals.ReachLevel:
		if p.Level < 1 || p.Level > 99 {
			return spec, fmt.Errorf("level %d out of range", p.Level)
		}
		if len(r.d.Plan.Steps["normal"]) == 0 {
			return spec, errors.New("no progression data loaded")
		}
		spec.level, spec.label = p.Level, fmt.Sprintf("reach level %d", p.Level)
	case goals.FarmArea, goals.KillBoss:
		id, err := r.resolveArea(g)
		if err != nil {
			return spec, err
		}
		if act := r.d.Plan.Act(id); act > 0 && !r.actAllowed(act) {
			return spec, fmt.Errorf("%s is in act %d; the bot cannot change acts yet", r.areaName(id), act)
		}
		spec.area, spec.label = id, "farm "+r.areaName(id)
	case goals.Campaign:
		if r.d.Task == nil {
			return spec, errors.New("task layer not wired (Deps.Task is nil)")
		}
		spec.camp = r.withQuestGivers(task.Template(p.Template, p.Cain).WithRogueClaim())
		if spec.camp == nil {
			return spec, fmt.Errorf("unknown campaign template %q", p.Template)
		}
		first, last, label := campaignActs(spec.camp.Name)
		spec.label = label
		for act := first; act <= last; act++ {
			if !r.actAllowed(act) {
				return spec, fmt.Errorf("the %s campaign needs act %d to be allowed", label, act)
			}
		}
	case goals.Runs:
		label, err := r.compileRuns(p)
		if err != nil {
			return spec, err
		}
		spec.label = label
	default:
		return spec, fmt.Errorf("goal type %q is not supported yet", g.Type)
	}
	return spec, nil
}

// campaignActs gives the first and last act a template covers and its dashboard label.
func campaignActs(name string) (first, last int, label string) {
	switch name {
	case goals.CampaignNormalAct2:
		return 2, 2, "Normal Act 2"
	case goals.CampaignNormalAct3:
		return 3, 3, "Normal Act 3"
	case goals.CampaignNormalAct4:
		return 4, 4, "Normal Act 4"
	case goals.CampaignNormalAct5:
		return 5, 5, "Normal Act 5"
	case goals.CampaignNormalAll:
		return 1, 5, "Normal Acts 1-5"
	case goals.CampaignNightmareAll:
		return 1, 5, "Nightmare Acts 1-5"
	case goals.CampaignHellAll:
		return 1, 5, "Hell Acts 1-5"
	}
	return 1, 1, "Normal Act 1"
}

func (r *Runner) resolveArea(g goals.Goal) (int, error) {
	p := g.Params
	if g.Type == goals.KillBoss {
		want := normName(p.Boss)
		for _, run := range r.d.Plan.Runs {
			for _, k := range run.Kill {
				if normName(k) == want {
					return run.FinalArea, nil
				}
			}
		}
		return 0, fmt.Errorf("no run known for boss %q", p.Boss)
	}
	return r.d.Plan.Resolve(p.Area, p.AreaID, r.d.Catalog, func(name string) int {
		for _, a := range goals.Catalog().Areas {
			if a.ID > 0 && strings.EqualFold(a.Name, name) {
				return a.ID
			}
		}
		return 0
	})
}

// actAllowed: configured acts plus the act the character currently stands in.
func (r *Runner) actAllowed(act int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.actAllowedLocked(act)
}

func (r *Runner) actAllowedLocked(act int) bool {
	for _, a := range r.cfg.Acts {
		if a == act {
			return true
		}
	}
	if r.char.Level == 0 {
		return true // no snapshot seen yet: act0 is its zero value, not the hero's act (act2summoner: a farm goal started before the first poll failed for an act 2 hero)
	}
	return r.act0+1 == act
}

// Beat stamps the heartbeat from inside a long step. Call it only after an observable sub-step finished (a restart
// phase), never from a timer, so the d2bot watchdog still catches a step that hangs between two sub-steps.
func (r *Runner) Beat() { r.lastStep.Store(time.Now().UnixNano()) }

// LastStep is the wall-clock time of the last finished Run loop iteration (zero before Run started). The loop keeps
// iterating while paused, self-paused or in an error wait, so a stale value means a step is stuck or the loop died.
// Observed progress inside a running action counts as a finished step too (observer.beat: a kill, xp, a level, and
// since review part 7 A4 also an area change, walking beatMove away, gold gained or spent, an item picked up; since
// review 11 N2 never a fact the guard goroutine or the monsters produce while the action hangs): one action
// legitimately runs longer than the watchdog limit (the Den of Evil sweep, Doofer 2026-11-27, restart after 613 s with
// 52 kills; a 40 min board slice with ten quiet minutes of walking and chores, TASK-1048).
// The value is atomic on purpose: the watchdog must never wait on a lock a hung step holds.
func (r *Runner) LastStep() time.Time {
	n := max(r.lastStep.Load(), r.ob.realWall.Load())
	if n == 0 {
		return time.Time{}
	}
	return time.Unix(0, n)
}

type exploreFail struct{ n, kills int }

// recheckGoalAct runs once the first snapshot arrives (wasBlind: r.char had no level before). A farm or kill goal that
// compile accepted blind (actAllowed lets every act through until a snapshot is seen) is refused now with the message Start
// would have given: without it the travel tried hubs of a closed act until the memories expired and never said why.
func (r *Runner) recheckGoalAct() {
	r.mu.Lock()
	defer r.mu.Unlock()
	g := r.goal
	if g == nil || (g.Type != goals.FarmArea && g.Type != goals.KillBoss) || r.spec.area <= 0 {
		return
	}
	act := r.d.Plan.Act(r.spec.area)
	if act <= 0 || r.actAllowedLocked(act) {
		return
	}
	msg := fmt.Sprintf("%s is in act %d; the bot cannot change acts yet", r.areaName(r.spec.area), act)
	r.e.Log.Warn("goal refused at the first snapshot", "why", msg)
	r.goal = nil
	r.gen++
	r.stopped = true
	r.setLocked(StateIdle, msg)
	r.cancelLocked(errStop)
}
