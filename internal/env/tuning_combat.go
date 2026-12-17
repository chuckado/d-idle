package env

// CombatTuning holds the combat knobs. Owner: the combat agent; add fields, defaults and Knob entries here only.
// Distances are subtiles (5 per tile). Percentages are 0-100. Ranges in combatKnobs are the window in which the
// bot still survives on a Sorceress in Normal Act 1 (tested offline in internal/combat, see docs/combat.md).
type CombatTuning struct {
	// Survival thresholds (docs/plan/data/potions-belt.json).
	DrinkLifePct      int // drink a healing potion below this life %
	DrinkRejuvPct     int // drink a rejuvenation potion below this life %
	PackDrinkPct      int // belt holds no healing potion: drink one from the pack below this life % (0 = only below DrinkRejuvPct, the old rule; card potsupply)
	FightRefillN      int // belt holds no healing potion and the pack holds two or more: one panel visit shift-clicks up to this many into the belt (0 = right-click drink of one, the old rule; card potgrade)
	DrinkRejuvBossPct int // same against a champion/boss pack once the fight is on (0 = off)
	ChampionEarlyPct  int // extra life percentage points on the drink lines against champions in Normal below clvl 15 (0 = off)
	PortalEarlyPct    int // in a fight with a town portal scroll, open the portal below this life % before drinking (above the chicken line; 0 = off; card portalearly)
	ChickenPct        int // leave the game at or below this life % (Normal, Nightmare)
	ChickenHellPct    int // same in Hell
	DrinkManaPct      int // drink a mana potion below this mana %
	TownPotionMin     int // go to town when healing potions in the belt drop to this count or fewer (not mid-fight)

	// Crowd rule (docs/combat.md "Crowd rule"): additive to the thresholds above, only with this many hostiles close.
	CrowdN         int // hostiles within 8 subtiles that make a crowd (0 = rule off)
	CrowdPortalPct int // in a crowd: open a town portal at or below this life % (a scroll exists, fewer than 3 melee adjacent)
	CrowdDrinkPct  int // in a crowd: drink a healing potion below this life % (when the portal cannot be cast)
	CrowdAdjacent  int // subtiles: a hostile this close is in melee reach and counts as adjacent (crowd rule, melee cast guard)
	CrowdAbandonN  int // hostiles within 8 subtiles on a walk: abandon the walk, retreat 20+ subtiles, then portal
	CrowdStepSec   int // a crowd-retreat step walk ends after this many seconds and counts as failed when the hero did not move (card nestfight)
	// Danger score (card dangerscore, internal/combat/danger.go): expected damage over the horizon against the life above the chicken line.
	DangerScore       int // 0 = off (the crowd count rules and life lines decide alone)
	DangerHorizonMs   int // damage window
	DangerHitMs       int // one monster's time between two attacks (U)
	DangerHitClass    int // 1 = a monster family listed in internal/combat/dangerhit.json uses its own cycle instead of DangerHitMs (card decomparms)
	PackDangerNormal  int // 1 = the Normal affix rating of internal/combat/affix.go (card decomparms); 0 = today's rating
	DangerHitChance   int // percent of attacks that land (U: the hero's defence is not read)
	DangerEliteMult   int // percent: damage of a unique, champion or minion over its base row (U)
	DangerMeleeReach  int // subtiles a melee monster hits from
	DangerRangedReach int // subtiles a shooter hits from
	DangerDrinkAt     int // score in percent from which a potion is drunk before the normal lines
	DangerLeaveAt     int // score in percent from which the hero drinks, else leaves (portal, else a step away)
	DangerDrinkMaxPct int // a pre-emptive drink only at or below this life percent (no potion wasted on a full hero)
	CrowdFailSec      int // a failed retreat within this many seconds blocks another retreat: the potion and the fight come first (card pinfirst)
	// CrowdAbandonQuestN replaces CrowdAbandonN while a player-started quest chunk runs and its readiness is not "too hard"
	// (0 = no override). Proving Ground L3: 21 to 30 hostiles stand at the arrival of the Dark Wood and Underground Passage.
	CrowdAbandonQuestN int
	// ArrivalRowOff switches the crowd-on-arrival rule (admission.json "arrival", internal/combat/arrival.go) off when not 0. Default 0 = the rule
	// stays on. For drills whose question is the quest step, not survival (the rule leaves the Claw Viper Temple and Halls of the Dead at once).
	ArrivalRowOff int
	// Far crowd (Questy death 11, Cave Level 1: seven hostiles, four of them archers 8 to 10 subtiles out, only two inside the 8 of
	// CrowdN, life 49 percent to 0 with no survival action): this many hostiles within CrowdFarRadius subtiles and life at or below
	// CrowdFarPct leave by portal, else drink (0 = off).
	CrowdFarN      int
	CrowdFarPct    int
	CrowdFarRadius int

	// Potion timing.
	PotionGapMs        int // minimum gap between healing/mana potions (a potion heals over 5 to 10 s, see PotionEmergencyPct)
	PotionEmergencyPct int // below this life % a healing potion is drunk even while one is still working (a same-tier drink only extends the effect, docs/potions.md)
	RejuvGapMs         int // minimum gap between rejuvenation potions
	ReactionMs         int // delay between noticing a survival event and acting on it
	PollMs             int // loop tick: how often the fight loop re-reads the game

	// Targeting and aim.
	TargetQuality int // 100 = always the best target; lower = more often the nearest one, and occasional lost ticks
	RangeMargin   int // stay this many subtiles inside the skill's range before casting
	ClearRadius   int // default Clear radius when the caller gives none
	FightRadius   int // a hostile monster this close counts as a fight (no town trips, tighter potion rules)
	MaxTargetSec  int // give up on one target after this many seconds (docs/plan danger rules: 45)
	NoProgressSec int // give up on a target whose life did not drop for this many seconds
	ClearMaxSec   int // upper bound of one Clear call when the caller gives no deadline
	// CastGapMs: minimum gap between two casts. It MUST stay above the cast animation: the early Sorceress casts
	// Fire Bolt / Charged Bolt in 560 ms (V-d2d, docs/d2d-casts-real.md), and at the old 450 the fighter issued 1.6 to
	// 1.75 commands per real cast (the rest dropped mid-cast; 5.4 commands per kill vs 1.1 on Game.exe), at 650 1.02 to
	// 1.04. See docs/fixmissile.md.
	CastGapMs int
	// CastPerSkill 1: the gap after a cast is the larger of CastGapMs and that skill's cast length at CastFCR plus
	// CastMarginMs (internal/combat/castgap.go); 0: CastGapMs alone for every skill (the override).
	CastPerSkill    int
	CastMarginMs    int
	CastFCR         int // faster cast rate the gap assumes (0 is the safe worst case: more FCR only shortens a cast)
	LowManaWaitMs   int // wait this long when out of mana and no potion is worth drinking
	StaticCasts     int // Static Field casts opening an elite / boss fight
	StaticCastsBR   int // the same for Blood Raven (0: her 50 percent resists make it a waste of mana, U)
	StaticFloorNorm int // do not Static Field targets below this life % (Normal)
	StaticFloorNM   int // Nightmare
	StaticFloorHell int // Hell
	NovaManaFloor   int // Frost Nova on a crowd is cast only with at least this much mana (a 9-mana cast against a 50-60 pool starves the bolts)

	// Positioning.
	KiteEnabled     int // 1 = back away from melee monsters that get too close
	KiteDistance    int // back away when a melee monster is closer than this
	KiteLifePct     int // step back from a single melee monster only below this life % and falling (60 = the rule's old constant)
	KiteMaxSteps    int // retreat steps per target before standing and fighting
	KiteRetreat     int // how far one retreat step goes
	DodgeRadius     int // step away from hostile missiles closer than this
	DodgeReactMs    int // time from poll to the character moving, the threat model's dodge budget (I)
	ShooterKillMin  int // >0: kill first ranged monsters with an elemental-only attack and a peak hit of at least this (card botthreat, U)
	RunnerGuard     int // 1 = no walk-away retreat while a monster that runs after the player is close (V run, monster-ai-trace D1-D5)
	StandOK         int // 1 = a standing Fallen is not dropped as "never in range" (S, mon-wake-trace; off until a live drill)
	MissileDodge    int // 1 = sidestep fire walls, lightning, hydra and chaos missiles (off: U until verified live)
	CurseRetreatPct int // an Amplify/Iron Maiden curse on the player counts as danger and retreats below this life %
	MaxApproaches   int // approach steps per target before it is dropped as unreachable
	ReachSec        int // engaged this long without a single cast at a target: ignore it ("no-shot")
	IgnoreMemorySec int // an ignored target is left alone this long (doubles with each repeat, up to 4x)

	// Buffs.
	BuffRecastSec int // upper bound / fallback: recast armors/shields this long after the last cast (the real duration, when known, is shorter)
	BuffMarginSec int // recast an armor this many seconds before its real duration (Skills.txt auralencalc at the skill's level) ends

	// Class profiles (docs/combat.md).
	AuraCheckMs int // re-read the active aura this often during a fight (the read is a few memory words)
	LeftFailSec int // after a left skill could not be selected, do not try it again for this long

	// Paladin early profile (docs/palprofile.md): Sacrifice costs life, Holy Fire only pays in a pack.
	Sacrifice           int // 1 = a profile may attack with Sacrifice (its band lists it); 0 = never, plain Attack instead
	SacrificeMinLifePct int // Sacrifice only at or above this life %; below it plain Attack until life is back 10 points above
	SacrificeMinPotions int // Sacrifice only with at least this many healing/rejuvenation potions in the belt
	// DeliveryUpkeep: the state-observed upkeep driver (internal/combat/upkeep.go): 0 old buff pass, 1 shadow (log where
	// the driver would decide otherwise), 2 the driver acts.
	DeliveryUpkeep      int
	HolyFireMinMonsters int // an aura marked needsCrowd (Holy Fire) is wanted only with this many hostiles within 8 subtiles
}

// AbandonN is the crowd-abandon size in force: the quest override while a started quest chunk runs, else the default.
func (t CombatTuning) AbandonN(quest bool) int {
	if quest && t.CrowdAbandonQuestN > t.CrowdAbandonN {
		return t.CrowdAbandonQuestN
	}
	return t.CrowdAbandonN
}

func DefaultCombatTuning() CombatTuning {
	return CombatTuning{
		DrinkLifePct: 55, DrinkRejuvPct: 35, PackDrinkPct: 55, FightRefillN: 4, DrinkRejuvBossPct: 50, ChampionEarlyPct: 10, PortalEarlyPct: 40, ChickenPct: 25, ChickenHellPct: 30, DrinkManaPct: 25, TownPotionMin: 2,
		CrowdN: 8, CrowdAdjacent: 8, CrowdPortalPct: 70, CrowdDrinkPct: 65, CrowdAbandonN: 15, CrowdStepSec: 3, CrowdFailSec: 5, DangerScore: 0, DangerHorizonMs: 2000, DangerHitMs: 1500, DangerHitChance: 80, DangerEliteMult: 150, DangerMeleeReach: 3, DangerRangedReach: 12, DangerDrinkAt: 60, DangerLeaveAt: 100, DangerDrinkMaxPct: 90, CrowdAbandonQuestN: 40, CrowdFarN: 5, CrowdFarPct: 55, CrowdFarRadius: 14,
		PotionGapMs: 1000, PotionEmergencyPct: 30, RejuvGapMs: 300, ReactionMs: 120, PollMs: 60,
		TargetQuality: 100, RangeMargin: 3, ClearRadius: 40, FightRadius: 22, MaxTargetSec: 45, NoProgressSec: 12, ClearMaxSec: 180,
		CastGapMs: 650, CastPerSkill: 1, CastMarginMs: 90, CastFCR: 0, LowManaWaitMs: 700, StaticCasts: 4, StaticCastsBR: 0, StaticFloorNorm: 25, StaticFloorNM: 33, StaticFloorHell: 50, NovaManaFloor: 25,
		KiteEnabled: 1, KiteDistance: 10, KiteLifePct: 60, KiteMaxSteps: 6, KiteRetreat: 12, DodgeRadius: 4, MissileDodge: 0, DodgeReactMs: 400, ShooterKillMin: 0, RunnerGuard: 1, StandOK: 0, CurseRetreatPct: 60, MaxApproaches: 12, ReachSec: 15, IgnoreMemorySec: 90,
		BuffRecastSec: 150, BuffMarginSec: 6, AuraCheckMs: 1500, LeftFailSec: 60,
		Sacrifice: 1, SacrificeMinLifePct: 70, SacrificeMinPotions: 1, HolyFireMinMonsters: 3, DeliveryUpkeep: 2,
	}
}

func combatKnobs() []Knob {
	k := func(key, label, unit, desc string, def, min, max float64, higher bool) Knob {
		return Knob{Key: "combat." + key, Label: label, Unit: unit, Desc: desc, Default: def, Min: min, Max: max, HigherIsBetter: higher}
	}
	d := DefaultCombatTuning()
	return []Knob{
		k("drinkLifePct", "Drink healing potion below", "%", "Life percent that triggers a healing potion.", float64(d.DrinkLifePct), 35, 80, true),
		k("drinkRejuvPct", "Drink rejuvenation below", "%", "Life percent that triggers a rejuvenation potion.", float64(d.DrinkRejuvPct), 20, 60, true),
		k("fightRefillN", "In-fight belt refill", "potions", "With no healing or rejuvenation potion in the belt and two or more in the pack, the fight (also where Decide would take a town portal for the empty belt) spends one panel visit shift-clicking up to this many potions into the belt (the belt drinks by hotkey, a pack drink costs about 1.2 s of panel time for one Minor Healing). 0 = drink one from the pack per visit (the old rule). Card potgrade, docs/probes/potgrade-2026-12-06.md.", float64(d.FightRefillN), 0, 16, true),
		k("packDrinkPct", "Pack potion drink below", "%", "Life percent below which a fight drinks a healing potion straight from the pack while the belt holds no healing or rejuvenation potion (the belt refill never runs with a hostile near). 0 = only below combat.drinkRejuvPct (the old window, which a crowd crosses in one tick). Card potsupply, docs/probes/barbarian-andariel-2026-12-05.md.", float64(d.PackDrinkPct), 0, 80, true),
		k("drinkRejuvBossPct", "Drink rejuvenation below (boss)", "%", "Life percent that triggers a rejuvenation potion in a fight against champions, uniques or bosses (danger 1+); 0 = off. SME advice, EXP.", float64(d.DrinkRejuvBossPct), 0, 70, true),
		k("championEarlyPct", "Champion early extra", "pp", "Percentage points added to the healing potion line and the rejuvenation (boss) line while champions (not bosses) are in range, in Normal below character level 15. Champions have about 3x life and +50% damage. 0 = off. SME rule of thumb, EXP.", float64(d.ChampionEarlyPct), 0, 25, true),
		k("portalEarlyPct", "Portal early below", "%", "In a fight (not a staged boss fight) with a town portal scroll, open the town portal below this life percent instead of drinking, down to the leave-game line; an exposed cast still becomes a drink. 0 = off (drink first, the old rule). Card portalearly, docs/probes/deathsum-2026-12-16.md.", float64(d.PortalEarlyPct), 0, 70, true),
		k("chickenPct", "Leave game at", "%", "Life percent at or below which the bot leaves the game (Normal, Nightmare).", float64(d.ChickenPct), 10, 45, true),
		k("chickenHellPct", "Leave game at (Hell)", "%", "Same as chicken, in Hell.", float64(d.ChickenHellPct), 20, 50, true),
		k("drinkManaPct", "Drink mana potion below", "%", "Mana percent that triggers a mana potion.", float64(d.DrinkManaPct), 5, 60, true),
		k("townPotionMin", "Town trip at potions left", "count", "Healing potions left in the belt at which the bot wants a town trip.", float64(d.TownPotionMin), 0, 4, true),
		k("crowdN", "Crowd size", "count", "Hostiles within 8 subtiles that make a crowd: below it the normal drink and chicken rules apply alone. 0 turns the crowd rule off.", float64(d.CrowdN), 0, 20, false),
		k("crowdPortalPct", "Crowd portal at life", "%", "In a crowd, open a town portal at or below this life percent when a scroll exists and fewer than 3 monsters are adjacent (a 2 s cast fails when surrounded).", float64(d.CrowdPortalPct), 40, 90, true),
		k("crowdDrinkPct", "Crowd drink below life", "%", "In a crowd, drink a healing potion below this life percent (the portal cannot be cast when surrounded); the normal rule drinks at 55.", float64(d.CrowdDrinkPct), 40, 85, true),
		k("crowdAdjacent", "Melee reach for adjacent", "subtiles", "A hostile within this distance (centre to centre) is in melee reach and counts as adjacent: three or more make a town portal cast a non-escape (potion, else leave the game) and a crowd 'surrounded'. Default 8 from the live zombie reads (drills11), UNVERIFIED for other monsters.", float64(d.CrowdAdjacent), 3, 12, false),
		k("crowdAbandonN", "Crowd abandon size", "count", "Hostiles within 8 subtiles on a travel or quest walk that make the bot abandon the walk at once, retreat 20+ subtiles and open a portal. 0 turns it off.", float64(d.CrowdAbandonN), 0, 30, false),
		k("crowdStepSec", "Crowd retreat step limit", "s", "A crowd-retreat step walk is cut off after this many seconds and does not yield into a fight; a step that left the hero within 2 subtiles counts as a failed retreat at once (the old rule counted it when the 15 s safety context ended).", float64(d.CrowdStepSec), 1, 8, false),
		k("dangerScore", "Danger score", "bool", "[dark-launch] 1 adds the expected damage score to the safety decision: damage the hostiles near the hero can deal in the next 2 s over the life above the chicken line; from 100 percent a potion is drunk, else the hero leaves (portal, else a step away), from 60 percent a potion is drunk early. 0 = the crowd count rules and life lines alone. Falls back to them whenever a monster has no damage term (card dangerscore).", float64(d.DangerScore), 0, 1, true),
		k("dangerHorizonMs", "Danger horizon", "ms", "Damage window of the danger score.", float64(d.DangerHorizonMs), 1000, 4000, false),
		k("dangerHitMs", "Danger attack interval", "ms", "Time between two attacks of one monster in the danger score (U: monstats has no attack frames; Andariel measured 1500 to 2000).", float64(d.DangerHitMs), 600, 3000, true),
		k("dangerHitClass", "Danger attack interval per family", "bool", "[dark-launch] 1 = a monster family in the cycle table (Fallen 1000 ms, Shaman 1280, Zombie 1240, Brute 1080, Crow 1040, Rogue 1240, Skeleton 1360, Wraith 1320, Arach 1080; game.exe mode length plus think delay, decomp48, I) uses its own attack interval in the danger score instead of dangerHitMs; other rows keep dangerHitMs. Has no effect while dangerScore is 0. 0 = the flat interval (card decomparms).", float64(d.DangerHitClass), 0, 1, true),
		k("packDangerNormal", "Normal affix danger rating", "bool", "[dark-launch] 1 = in Normal a Lightning Enchanted pack counts as danger 2 (elite), Cold Enchanted and Cursed as danger 1, Aura Enchanted as danger 1 instead of 2 (decomp50 B1, B2, B4, B5, S); the rating feeds the poverty pack skip and the unique-fight ladder. 0 = today's rating (card decomparms).", float64(d.PackDangerNormal), 0, 1, true),
		k("dangerHitChance", "Danger hit chance", "%", "Share of attacks that land in the danger score (U: the hero's defence is not read).", float64(d.DangerHitChance), 30, 100, false),
		k("dangerEliteMult", "Danger elite multiplier", "%", "Damage of a unique, champion or minion in the danger score over its base row (U).", float64(d.DangerEliteMult), 100, 300, false),
		k("dangerMeleeReach", "Danger melee reach", "subtiles", "A melee monster at most this far hits at once; farther ones lose their walking time from the window.", float64(d.DangerMeleeReach), 1, 6, false),
		k("dangerRangedReach", "Danger ranged reach", "subtiles", "A shooter at most this far hits at once.", float64(d.DangerRangedReach), 6, 20, false),
		k("dangerDrinkAt", "Danger early drink at", "%", "Score in percent from which a healing potion is drunk before the normal drink line.", float64(d.DangerDrinkAt), 30, 100, false),
		k("dangerLeaveAt", "Danger leave at", "%", "Score in percent from which the hero drinks if a potion is ready, else leaves.", float64(d.DangerLeaveAt), 60, 200, false),
		k("dangerDrinkMaxPct", "Danger drink life ceiling", "%", "The early danger drink only happens at or below this life percent.", float64(d.DangerDrinkMaxPct), 50, 100, false),
		k("crowdFailSec", "Failed retreat memory", "s", "After a failed crowd retreat the hero does not retreat again for this many seconds: it drinks when a potion is ready, else fights in place.", float64(d.CrowdFailSec), 1, 30, false),
		k("crowdFarN", "Far crowd size", "count", "Hostiles within crowdFarRadius subtiles (archers and casters stand outside the 8 of crowdN) that make a far crowd: with life at or below crowdFarPct the hero opens a town portal, else drinks. 0 turns the far crowd rule off.", float64(d.CrowdFarN), 0, 20, false),
		k("crowdFarPct", "Far crowd portal at life", "%", "In a far crowd, leave by portal (else drink a healing potion) at or below this life percent.", float64(d.CrowdFarPct), 30, 90, true),
		k("crowdFarRadius", "Far crowd radius", "subtiles", "Radius that counts hostiles for the far crowd rule (crowdN counts within 8).", float64(d.CrowdFarRadius), 8, 30, false),
		k("crowdAbandonQuestN", "Crowd abandon size (started quest)", "count", "Like crowdAbandonN, but while a quest chunk the player started runs and the hero's readiness for it is not too hard: the hero fights the crowd instead of leaving. 0 = use crowdAbandonN. The drink, portal and chicken lines still apply.", float64(d.CrowdAbandonQuestN), 0, 60, false),
		k("arrivalRowOff", "Arrival crowd rule off", "0/1", "1 switches the crowd-on-arrival rule off (admission.json arrival: the hero leaves by portal at once when a listed Act 2 dungeon shows its arrival crowd). Default 0 = on. For drills that test the quest step and not survival; a played hero keeps the rule.", float64(d.ArrivalRowOff), 0, 1, false),
		k("potionGapMs", "Potion gap", "ms", "Minimum time between healing or mana potions.", float64(d.PotionGapMs), 900, 3000, false),
		k("potionEmergencyPct", "Potion emergency line", "%", "Below this life percent a healing potion is drunk even while an earlier one is still working. Above it the bot drinks again only for a higher tier: the game adds a same-tier drink to the running effect (longer, not faster; fid-potions.md Q5).", float64(d.PotionEmergencyPct), 10, 50, true),
		k("rejuvGapMs", "Rejuvenation gap", "ms", "Minimum time between rejuvenation potions.", float64(d.RejuvGapMs), 250, 1500, false),
		k("reactionMs", "Reaction time", "ms", "Delay before the bot acts on a survival event.", float64(d.ReactionMs), 40, 700, false),
		k("pollMs", "Fight loop tick", "ms", "How often the fight loop looks at the game.", float64(d.PollMs), 30, 400, false),
		k("targetQuality", "Target selection quality", "%", "100 picks the best target; lower picks the nearest more often and loses ticks.", float64(d.TargetQuality), 20, 100, true),
		k("rangeMargin", "Range margin", "subtiles", "Distance kept inside a skill's maximum range.", float64(d.RangeMargin), 0, 8, true),
		k("clearRadius", "Default clear radius", "subtiles", "Radius around the start point cleared when the caller gives none.", float64(d.ClearRadius), 15, 80, true),
		k("fightRadius", "Fight radius", "subtiles", "A hostile monster this close counts as a fight.", float64(d.FightRadius), 10, 40, true),
		k("maxTargetSec", "Time per target", "s", "Give up on one target after this long.", float64(d.MaxTargetSec), 20, 90, false),
		k("noProgressSec", "No-damage timeout", "s", "Give up on a target whose life did not drop for this long.", float64(d.NoProgressSec), 5, 30, false),
		k("clearMaxSec", "Clear time limit", "s", "Upper bound of one Clear call.", float64(d.ClearMaxSec), 30, 600, true),
		k("castGapMs", "Cast gap", "ms", "Minimum time between two casts.", float64(d.CastGapMs), 250, 1200, false),
		k("castPerSkill", "Per-skill cast gap", "bool", "1 = the gap after a cast is at least that skill's cast length (Lightning and Chain Lightning take 760 ms in Game.exe, longer than the flat gap; d2d casts them as plain SC and keeps 650); 0 = the flat cast gap for every skill.", float64(d.CastPerSkill), 0, 1, true),
		k("castMarginMs", "Cast gap margin", "ms", "Added to the cast length (in 40 ms ticks, plus one dispatch tick) for the per-skill gap; 90 ms keeps the early Sorceress bolts at the old 650.", float64(d.CastMarginMs), 0, 400, false),
		k("castFCR", "Assumed faster cast rate", "%", "Faster cast rate the per-skill gap assumes; 0 is safe for any gear, a real value shortens the gap of the slow skills.", float64(d.CastFCR), 0, 200, true),
		k("lowManaWaitMs", "Out-of-mana wait", "ms", "Pause when out of mana.", float64(d.LowManaWaitMs), 300, 3000, false),
		k("staticCasts", "Static Field casts", "count", "Static Field casts that open an elite or boss fight.", float64(d.StaticCasts), 0, 8, true),
		k("staticCastsBR", "Static Field casts (Blood Raven)", "count", "Static Field casts that open the Blood Raven fight; 0 keeps the mana for the attack skill (Charged Bolt for the Sorceress).", float64(d.StaticCastsBR), 0, 8, false),
		k("staticFloorNorm", "Static Field floor (Normal)", "%", "Target life percent below which Static Field is not cast.", float64(d.StaticFloorNorm), 10, 60, false),
		k("staticFloorNM", "Static Field floor (Nightmare)", "%", "Same in Nightmare.", float64(d.StaticFloorNM), 10, 60, false),
		k("staticFloorHell", "Static Field floor (Hell)", "%", "Same in Hell.", float64(d.StaticFloorHell), 10, 70, false),
		k("novaManaFloor", "Frost Nova mana floor", "mana", "Frost Nova on a crowd of 3 or more is not cast with less mana than this, so the mana stays for the bolts.", float64(d.NovaManaFloor), 0, 60, false),
		k("kiteEnabled", "Kite melee monsters", "bool", "1 backs away from melee monsters that get close.", float64(d.KiteEnabled), 0, 1, true),
		k("kiteDistance", "Kite distance", "subtiles", "Back away when a melee monster is closer than this.", float64(d.KiteDistance), 4, 20, true),
		k("kiteLifePct", "Kite below life", "%", "Step back from a single melee monster only below this life percent (and falling).", float64(d.KiteLifePct), 40, 100, true),
		k("kiteMaxSteps", "Kite steps per target", "count", "Retreat steps per target before standing to fight.", float64(d.KiteMaxSteps), 0, 12, true),
		k("kiteRetreat", "Kite step length", "subtiles", "Length of one retreat step.", float64(d.KiteRetreat), 6, 20, true),
		k("dodgeRadius", "Missile dodge radius", "subtiles", "Step away from hostile missiles closer than this.", float64(d.DodgeRadius), 0, 8, true),
		k("missileDodge", "Sidestep dangerous missiles", "bool", "1 sidesteps fire walls, lightning, hydra and chaos missiles (unverified live, off by default).", float64(d.MissileDodge), 0, 1, true),
		k("dodgeReactMs", "Dodge reaction budget", "ms", "Poll plus click time the threat model assumes before the character moves; a missile reaching us sooner is not dodged and its owner is fought first (I; combat.threatDodge graduated 2026-11-29).", float64(d.DodgeReactMs), 100, 800, true),
		k("shooterKillMin", "Kill shooters first from", "pts", "Ranged monsters with an elemental-only attack and a peak hit of at least this are fought first; 0 = off (derived from monstats, U).", float64(d.ShooterKillMin), 0, 200, true),
		k("runnerGuard", "No retreat from runners", "bool", "1 skips the kite, step-back and curse retreat while a monster that runs at the player (Zombie, Brute, Blood Hawk, Corrupt Rogue) is close; walking away cannot break contact.", float64(d.RunnerGuard), 0, 1, true),
		k("standOK", "Standing Fallen is fine", "bool", "[dark-launch] 1 does not drop a monster whose AI is in combat/classdata/standers.json (the Fallen: it stands until the hero is inside aip2 = 10 or it is hit or rallied) as never in range; the per-unit time and no-progress limits still end the fight. 0 = dropped as never in range (S, off until a live drill, card monstand).", float64(d.StandOK), 0, 1, true),
		k("curseRetreatPct", "Retreat when cursed below", "%", "With Amplify Damage or Iron Maiden on the player, retreat and drink below this life percent.", float64(d.CurseRetreatPct), 30, 90, true),
		k("maxApproaches", "Approach steps per target", "count", "Approach steps per target before it is dropped as unreachable.", float64(d.MaxApproaches), 4, 30, true),
		k("reachSec", "Time to get a shot", "s", "Give up on a target that was not shot at once in this long (unreachable, no line of sight).", float64(d.ReachSec), 6, 40, false),
		k("ignoreMemorySec", "Ignore memory", "s", "How long an ignored target is left alone (the memory doubles with every repeat).", float64(d.IgnoreMemorySec), 20, 300, true),
		k("auraCheckMs", "Aura check", "ms", "How often the fight loop re-reads the active aura and re-applies it.", float64(d.AuraCheckMs), 500, 5000, false),
		k("leftFailSec", "Left skill retry", "s", "After a left skill could not be selected, wait this long before trying it again.", float64(d.LeftFailSec), 10, 300, true),
		k("sacrifice", "Paladin Sacrifice attack", "bool", "1 lets a profile attack with Sacrifice (about x1.9 damage over Attack, costs 8 percent of the damage dealt in life, docs/palprofile.md); 0 keeps plain Attack.", float64(d.Sacrifice), 0, 1, true),
		k("sacrificeMinLifePct", "Sacrifice life floor", "%", "Sacrifice only at or above this life percent; below it plain Attack until life is 10 points above the floor again.", float64(d.SacrificeMinLifePct), 40, 100, true),
		k("sacrificeMinPotions", "Sacrifice potion floor", "count", "Sacrifice only with at least this many healing or rejuvenation potions in the belt (and no dead merc).", float64(d.SacrificeMinPotions), 0, 8, true),
		k("deliveryUpkeep", "Upkeep driver (state observed)", "mode", "2 = the driver acts (default since 2026-12-04); 0 = old buff pass; 1 = shadow: the old pass acts and a line is logged wherever the driver would decide otherwise; the driver (mode 2, the default): buff state ids from the game tables (Skills.txt aurastate), curses never kept up as self buffs, inside a fight non-vital upkeep limited to one cast in the profile's share and above its mana reserve, and a pass after each clear (combat plan 3.2, Q7).", float64(d.DeliveryUpkeep), 0, 2, false),
		k("holyFireMinMonsters", "Holy Fire crowd size", "count", "A needsCrowd aura (Holy Fire) is wanted only with at least this many hostiles within 8 subtiles; fewer and Might is used (Might wins below about 3 monsters, docs/palprofile.md).", float64(d.HolyFireMinMonsters), 1, 10, false),
		k("buffRecastSec", "Buff recast", "s", "Upper bound and fallback: recast armors and shields this long after the last cast. An armor whose real duration is known (Frozen Armor 120 s at level 1) is recast earlier, see buffMarginSec.", float64(d.BuffRecastSec), 60, 300, false),
		k("buffMarginSec", "Buff recast margin", "s", "Recast an armor or shield this many seconds before its real duration (Skills.txt auralencalc at the skill's level) runs out.", float64(d.BuffMarginSec), 0, 30, false),
	}
}
