package env

import "sync"

// ResourceTuning holds the resource-policy knobs (internal/resource, docs/resource.md). The struct lives here so the
// Tuner can read and write it by key ("resource.restStartManaPct"); the knob metadata is registered by cmd/d2bot
// through RegisterKnobs because internal/resource imports env. The potion thresholds are NOT duplicated: they come
// from CombatTuning (resource.FromEnv).
type ResourceTuning struct {
	RestStartManaPct int
	CastsPerMonster  int
	RestMaxSec       int
	EngageLifePct    int
	MinEngageLifePct int
	RetreatDanger    int
	HPReserve        int

	EconomyManaPct  int
	MeleeMinLifePct int
	MeleeMaxPack    int
	LowManaWaitMs   int
	WaitMaxSec      int
	BackoffMaxSteps int // consecutive out-of-mana back-off steps before the melee fallback; 0 = never
	IdleBasicClvl   int // below this clvl a caster with no mana potion swings the basic attack instead of waiting; 0 = off

	PoorGold      int
	ReserveGold   int
	PotionGoldPct int
	HPFirst       int
	MPFirst       int

	TripHPMin     int
	TripMPMin     int
	TripMinGold   int
	FutileStep    int
	TripHealPct   int
	TripTownSec   int // a starved caster with a fallback attack trips for mana only when the rest to the cast budget exceeds this many seconds; 0 = old rule
	HealPortalPct int // a heal-only trip (no potion reason) goes by town portal only below this life %; above it the hero walks (near town) or rests; 0 = off (old rule: every heal trip portals)

	MercDeadPack int

	FleeLifePct   int // no potion and no portal: break away from hostiles below this life %
	KitTPGold     int // price of one town portal scroll
	KitPotionGold int // price of the cheapest healing potion
	PovertyMargin int // gold above the kit cost at which poverty mode ends
	PovertyLevels int // poverty farms the plan area for a character this many levels lower

	RetreatBelt      int // in a fight, at or below this many healing potions leave (portal or walk home) instead of drinking; 0 = off
	RetreatCountPack int // 1: spare healing/rejuvenation potions in the pack count for RetreatBelt (a belt fill will move them); 0 = belt only
	ManaPaysCasts    int // below the mana-drink line a caster still skips the potion while its mana pays this many casts of the cheapest spell; 0 = always drink at the line
	MinFieldBeltPct  int // leave town only with at least this % of the planned healing potions; 0 = off

	GearGateMode      int // 0 hard (old binary gate), 1 graded risk (docs/gear-gate.md)
	GearRiskMedium    int // risk points at which gear risk is medium
	GearRiskHigh      int // risk points at which gear risk is high and the field is closed
	GearDeathsHigh    int // deaths in the hour or in one area from which deaths add gear risk
	GearGateLevel     int // clvl from which missing potions and gold count against the character in the gear gate; 5 = the old constant (resource.GearGateLevel)
	PotionTripMinGold int // gold below which no potion is bought and no potion trip is raised; 30 = the old constant (a Minor Healing Potion)
	GearDecisions     int // who makes equipment decisions: 0 = the player (the bot never equips, swaps or buys gear), 1 = the bot (legacy; drills, soaks, measured runs, the Gear Sets unlock); docs/gear-policy.md
	PointsApi         int // 1: the read-only points sheet (GET /api/hero/points) and the Points tile are served; spending is always an explicit player POST (docs/points.md)
	PointsDecisions   int // who spends stat and skill points: 0 = the player (the bot banks them and asks), 1 = the bot from its plan table (legacy; drills, soaks, measured runs, or a hero whose autopilot switch is on); docs/points.md
	EarlyGearMax      int // below this clvl armor is ignored and only weapon-dependent classes need a weapon (docs/sme/early-gear-policy.md); 0 = off
	TripBudget        int // finished town trips allowed per TripWindowMin before a thin belt no longer sends the bot home; 0 = no budget
	TripWindowMin     int // minutes the trip budget looks back
	TripGoldFloor     int // below this gold a thin belt does not trigger a retreat (a trip could not restock) and town buys only one portal scroll; 0 = off

	RecoveryOn           int // 1: a broke character pauses its quest step and farms gold in a safe area (docs/recovery.md); 0 = old behaviour
	RecoveryKitGold      int // recovery starts when gold is below this and the missing kit costs more than the gold
	RecoveryTargetGold   int // recovery ends at this gold (after a sell trip)
	RecoveryMaxMin       int // longest recovery cycle in minutes
	RecoveryCooldownMin  int // minutes after a recovery before the next one may start
	RecoveryStallMin     int // a recovery that gained under RecoveryStallGold after this many minutes ends as stalled (income too low to ever reach the bar); 0 = off
	RecoveryStallGold    int // gold a recovery must have gained after RecoveryStallMin minutes to go on
	RecoveryStallHoldMin int // minutes after a stalled recovery during which a low kit does not restart it
	RecoveryPotionFloor  int // healing potions a recovering character may buy (belt total); 0 = no floor, the normal belt plan
	RecoveryManaFloor    int // mana potions a recovering caster may buy (belt plus pack); 0 = none, the old behaviour
	RecoveryXPPick       int // 1: the recovery area is the safe area with the best XP per kill for the level; 0 = the plan area of a character PovertyLevels lower
	RecoveryMaxAreaAbove int // XP pick only: area monster level may be at most clvl plus this
	RecoveryKitGate      int // 1 (default): a recovering character without a healing potion in the belt or without a town portal scroll farms only Blood Moor and Cold Plains and never routes through a dungeon area; 0 = the old choice
	KitGateLevel         int // KITGATELEVEL: below this clvl the kit gate holds the character in Blood Moor and Cold Plains; from it an incomplete kit makes a town trip and the progression goes on (0 = the gate holds at every level, the old behaviour)
	KitMinHP             int // minimum kit from KitGateLevel: healing potions (belt, pack and rejuvenation)
	KitMinMP             int // minimum kit from KitGateLevel: mana potions in the belt
	BeltPlan             int // belt plan template (0 = the build's plan; docs/belt-plan.md)
	BeltCol1, BeltCol2   int // belt column overrides (0 = plan, 1 healing, 2 mana, 3 rejuvenation, 4 empty)
	BeltCol3, BeltCol4   int
	KitTripCap           int // kit town trips with the kit still incomplete before the bot proceeds anyway (kitgate-skip)
	RecoveryXPEarly      int // XP pick only: the area may be entered this many levels below its enter and kit level (0 = the plan levels, the old behaviour)
	RecoveryEndOnKit     int // 1: a running recovery ends when the gold covers the missing kit (TASK-183); 0 = the old end rules only
	PovertySellMin       int // poor character: pack junk items needed for a sell trip (0 = the built-in 4 on foot, 6 with a portal scroll)
	BRAttempts           int // Blood Raven attempts before waiting for more levels; 0 = unlimited
	BRLevelGap           int // levels to gain after the last attempt before the budget is renewed
	PackBufferPct        int // percent of the class's pack buffer (d2.PackBufferFor) a town visit buys and a trip tops up; 0 = no pack buffer (docs/research/pack-buffer-2026-12-05.md)
	PackBufferGold       int // gold that must remain after a buffer potion is bought: the buffer never eats the kit money
	PackBufferKeepCells  int // free pack cells the buffer leaves free (potions take a cell each and do not stack)
	BeltRefillSec        int // seconds between field belt refills (pack potions moved to free belt slots with nothing near); 0 = no field refill
	BeltRefillRadius     int // subtiles that must be free of hostiles for a refill when the belt holds none of a kind the pack has
	PackBufferLowPct     int // a town trip tops the buffer up when the spare potions fall below this percent of the buffer target
}

func DefaultResourceTuning() ResourceTuning {
	return ResourceTuning{
		RestStartManaPct: 60, CastsPerMonster: 3, RestMaxSec: 45, EngageLifePct: 65, MinEngageLifePct: 40, RetreatDanger: 2, HPReserve: 1,
		EconomyManaPct: 40, MeleeMinLifePct: 50, MeleeMaxPack: 3, LowManaWaitMs: 700, WaitMaxSec: 8, BackoffMaxSteps: 8, IdleBasicClvl: 12,
		PoorGold: 150, ReserveGold: 30, PotionGoldPct: 80, HPFirst: 3, MPFirst: 2,
		TripHPMin: 1, TripMPMin: 0, TripMinGold: 60, FutileStep: 100, TripHealPct: 50, HealPortalPct: 35, TripTownSec: 90,
		MercDeadPack: 2,
		FleeLifePct:  50, KitTPGold: 100, KitPotionGold: 30, PovertyMargin: 60, PovertyLevels: 4,
		RetreatBelt: 0, RetreatCountPack: 1, ManaPaysCasts: 3, MinFieldBeltPct: 0,
		PointsApi: 1, GearGateMode: 1, GearRiskMedium: 3, GearRiskHigh: 6, GearDeathsHigh: 4, EarlyGearMax: 15, GearGateLevel: 5, PotionTripMinGold: 30,
		TripBudget: 3, TripWindowMin: 10, TripGoldFloor: 300,
		PackBufferPct: 100, PackBufferGold: 250, PackBufferKeepCells: 8, PackBufferLowPct: 50, BeltRefillSec: 60, BeltRefillRadius: 12,
		RecoveryOn: 1, RecoveryKitGold: 500, RecoveryTargetGold: 900, RecoveryMaxMin: 45, RecoveryCooldownMin: 15, RecoveryStallMin: 20, RecoveryStallGold: 100, RecoveryStallHoldMin: 60, RecoveryPotionFloor: 2, RecoveryManaFloor: 2, RecoveryXPPick: 1, RecoveryKitGate: 1, KitGateLevel: 8, KitMinHP: 4, KitMinMP: 3, KitTripCap: 2, RecoveryMaxAreaAbove: 1, BRAttempts: 3, BRLevelGap: 2,
	}
}

var (
	extraMu    sync.Mutex
	extraKnobs []func() []Knob
)

// RegisterKnobs adds knobs owned by a package that imports env (so env cannot import it). Call from main or init.
func RegisterKnobs(f func() []Knob) {
	extraMu.Lock()
	extraKnobs = append(extraKnobs, f)
	extraMu.Unlock()
}

func registeredKnobs() []Knob {
	extraMu.Lock()
	defer extraMu.Unlock()
	var k []Knob
	for _, f := range extraKnobs {
		k = append(k, f()...)
	}
	return k
}

// BotDecidesGear says whether the bot may make equipment decisions (equip, swap, buy gear, fill an empty slot):
// gear.decisions = bot. The default is the player (docs/gear-policy.md).
func (r ResourceTuning) BotDecidesGear() bool { return r.GearDecisions != 0 }

// BotSpendsPoints says whether the bot may spend stat and skill points by itself (resource.pointsDecisions = 1). The default is
// the player: points are banked and shown (docs/points.md); a hero's autopilot switch can still turn spending on.
func (r ResourceTuning) BotSpendsPoints() bool { return r.PointsDecisions != 0 }
