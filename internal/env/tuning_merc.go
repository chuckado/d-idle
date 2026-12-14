package env

// MercTuning holds the mercenary policy knobs read by internal/merc. Policy and switches, not skill: no handicap
// profile moves them. U: every default is a judgment from docs/plan/plan-v2.md section 3 and docs/merc.md.
type MercTuning struct {
	ReviveMaxPerHour     int // revives allowed per hour
	ReviveGoldMult       int // revive only with gold >= this x the price
	StopDeathsPerHour    int // more merc deaths than this per hour stops reviving ...
	StopGoldMult         int // ... until gold >= this x the price
	HireGoldMult         int // hire/replace only with gold after the kit >= this x the quote
	FreeRogueOnly        int // 1: never pay for the Act 1 Rogue (even after Blood Raven is skipped for good)
	ReplaceAtAct2        int // 1: swap the Rogue for a Desert Merc on the first Lut Gholein visit per difficulty
	SwapGainPct          int // merc gear swaps need this % score gain
	ReqStrDex            int // 1: merc gear needs the merc's own Str/Dex (d2decomped finding, UNVERIFIED live); 0: level only
	PotionLifePct        int // healing potion for the merc only below this life %
	KitReservePct        int // revive/hire also needs this % of the full kit refill cost on top of the price (potions first)
	GoldFarmMaxLevel     int // while the merc is missing and gold short, level in the early areas up to this clvl; 0 = off
	KitReservePctFullKit int // the kit reserve in % while the kit is already full (just bought)
	GoldFarmBudgetMin    int // one gold farm arming lasts at most this many virtual minutes; 0 = no budget
	GoldFarmCooldownMin  int // after a budget end the farm may not arm again for this many minutes
	ReviveReserveLow     int // gold a revive keeps back below ReviveReserveClvl (the hire keeps merc.kitReservePct)
	ReviveReserveHigh    int // gold a revive keeps back from ReviveReserveClvl on
	ReviveReserveClvl    int // clvl band edge between the two
	RehireRatio          int // [dark-launch] rehire a bare dead merc when the revive quote is at least this x the hire quote; 0 = off
	QuoteMaxAgeHours     int // a read revive quote is reused for this many game hours while the merc level is unchanged; 0 = no age limit
	LeaveGapSec          int // a merc-down leave (portal or retreat step) is offered at most once per this many seconds; 0 = every tick
	Enabled              int // 1: the bot runs the merc policy (revive, guard input, status); 0: Game.exe and d2d behave as before
	Auto                 int // 1: the bot claims, hires and revives the mercenary by itself; 0: only the player's orders act (card mercplayer)
	AutoHire             int // 1: the bot hires and rehires the mercenary by itself (a later unlock); 0: hiring stays the player's
	ClaimErrandClvl      int // the free Rogue errand (one trip home) leaves at once below this clvl; 0 = never by level
	ClaimErrandWaitMin   int // ... and at any clvl once the claim has been open this many virtual minutes; 0 = never by wait
	RevivePursePct       int // an automatic revive may take at most this % of the gold held; 0 = no share limit
}

func DefaultMercTuning() MercTuning {
	return MercTuning{ReviveMaxPerHour: 2, ReviveGoldMult: 1, StopDeathsPerHour: 3, StopGoldMult: 5, HireGoldMult: 1,
		FreeRogueOnly: 0, ReplaceAtAct2: 1, SwapGainPct: 10, ReqStrDex: 1, PotionLifePct: 75, KitReservePct: 100, GoldFarmMaxLevel: 17,
		KitReservePctFullKit: 50, GoldFarmBudgetMin: 40, GoldFarmCooldownMin: 60, ReviveReserveLow: 0, ReviveReserveHigh: 50, ReviveReserveClvl: 13, QuoteMaxAgeHours: 4, RehireRatio: 0, LeaveGapSec: 5, Enabled: 1, Auto: 1, AutoHire: 0, RevivePursePct: 0, ClaimErrandClvl: 20, ClaimErrandWaitMin: 15}
}

func mercKnobs() []Knob {
	return []Knob{
		{Key: "merc.reviveMaxPerHour", Label: "Merc revives per hour", Unit: "count", Default: 2, Min: 0, Max: 12, NoHandicap: true,
			Desc: "Most merc revives in one hour; a merc that keeps dying costs more than it saves."},
		{Key: "merc.reviveGoldMult", Label: "Revive gold multiple", Unit: "x", Default: 1, Min: 1, Max: 10, NoHandicap: true,
			Desc: "Revive only with gold of at least this many times the quote plus the revive reserve (merc.reviveReserveLow/High)."},
		{Key: "merc.stopDeathsPerHour", Label: "Merc deaths before stop", Unit: "count", Default: 3, Min: 1, Max: 12, NoHandicap: true,
			Desc: "More merc deaths than this in an hour stop reviving until gold reaches the stop multiple."},
		{Key: "merc.stopGoldMult", Label: "Stop-state gold multiple", Unit: "x", Default: 5, Min: 1, Max: 20, NoHandicap: true,
			Desc: "While reviving is stopped by deaths, revive only with gold of at least this many times the price."},
		{Key: "merc.hireGoldMult", Label: "Hire gold multiple", Unit: "x", Default: 1, Min: 1, Max: 10, NoHandicap: true,
			Desc: "Hire or replace only when gold is at least this many times the quote plus merc.kitReservePct of the full kit refill."},
		{Key: "merc.freeRogueOnly", Label: "Free Rogue only", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1 never pays for the Act 1 Rogue, even once Blood Raven is skipped for good; 0 allows that fallback."},
		{Key: "merc.replaceAtAct2", Label: "Replace at Act 2", Unit: "bool", Default: 1, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1 swaps the Rogue for a Desert Mercenary with the class aura at the first Lut Gholein visit per difficulty."},
		{Key: "merc.swapGainPct", Label: "Merc gear swap gain", Unit: "%", Default: 10, Min: 0, Max: 100, NoHandicap: true,
			Desc: "A merc item is swapped only when its score is this much better. Lower swaps more often."},
		{Key: "merc.reqStrDex", Label: "Merc gear Str/Dex rule", Unit: "bool", Default: 1, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1 checks the merc's own Strength and Dexterity against gear (d2decomped finding, UNVERIFIED live); 0 checks only level."},
		{Key: "merc.potionLifePct", Label: "Merc potion life", Unit: "%", Default: 75, Min: 10, Max: 80, NoHandicap: true,
			Desc: "A healing potion goes to the merc only below this life percent in a non-trivial fight."},
		{Key: "merc.kitReservePct", Label: "Merc kit reserve", Unit: "%", Default: 100, Min: 0, Max: 500, NoHandicap: true,
			Desc: "A hire also needs this percent of the full kit refill cost (town portal, resource.kitMinHP healing, resource.kitMinMP mana) in gold on top of the price: potions first, then the merc."},
		{Key: "merc.kitReservePctFullKit", Label: "Merc kit reserve, full kit", Unit: "%", Default: 50, Min: 0, Max: 500, NoHandicap: true,
			Desc: "The kit reserve used instead of merc.kitReservePct while the kit is already full (potions and portal just bought, so the next refill is not due soon)."},
		{Key: "merc.reviveReserveLow", Label: "Merc revive reserve, low clvl", Unit: "gold", Default: 0, Min: 0, Max: 2000, NoHandicap: true,
			Desc: "Gold a revive keeps back on top of the real quote while clvl is below merc.reviveReserveClvl. A dead merc is revived as soon as the purse (pack plus stash) covers the quote plus this, before potions and repair (SME rule, user 2026-11-06). merc.kitReservePct applies to hires only."},
		{Key: "merc.reviveReserveHigh", Label: "Merc revive reserve, high clvl", Unit: "gold", Default: 50, Min: 0, Max: 2000, NoHandicap: true,
			Desc: "The same reserve from clvl merc.reviveReserveClvl on: enough for a few potions, never a full kit refill."},
		{Key: "merc.reviveReserveClvl", Label: "Merc revive reserve band edge", Unit: "levels", Default: 13, Min: 1, Max: 99, NoHandicap: true,
			Desc: "First clvl that uses merc.reviveReserveHigh instead of merc.reviveReserveLow."},
		{Key: "merc.goldFarmBudgetMin", Label: "Merc gold farm budget", Unit: "min", Default: 40, Min: 0, Max: 600, NoHandicap: true,
			Desc: "One gold farm arming lasts at most this many virtual minutes, and ends early when gold reaches the revive bar; then merc.goldFarmCooldownMin applies. 0 = no time limit."},
		{Key: "merc.goldFarmCooldownMin", Label: "Merc gold farm cooldown", Unit: "min", Default: 60, Min: 0, Max: 600, NoHandicap: true,
			Desc: "Minutes after a budget end before the gold farm may arm again."},
		{Key: "merc.goldFarmMaxLevel", Label: "Merc gold farm up to clvl", Unit: "levels", Default: 17, Min: 0, Max: 40, NoHandicap: true,
			Desc: "While the merc is dead or missing and gold cannot pay for a revive or hire, a Normal Act 1 character below this clvl levels only in Blood Moor, Cold Plains, Stony Field, Den, Caves, Burial Grounds and Crypt. 17 equals boss.andarielMinLevel, the no-merc Andariel floor: at that level farming buys nothing. 0 turns it off."},
		{Key: "merc.rehireRatio", Label: "Rehire instead of revive, price ratio", Unit: "x", Default: 0, Min: 0, Max: 20, NoHandicap: true,
			Desc: "[dark-launch] A dead merc that wears no gear is replaced by a new hire when the revive quote is at least this many times the hire quote and the offered level is within 1 of his; unknown quote, level or gear means revive. 0 (default) = revive only. Ships dark because no hire-window reader is wired in production and town.Hire picks the menu line by a fixed index, so with a dead merc it could click Resurrect (docs/research/merc-revive-economics-2026-12-02.md section 6); the proposed on value is 3."},
		{Key: "merc.quoteMaxAgeHours", Label: "Merc quote max age", Unit: "h", Default: 4, Min: 0, Max: 48, NoHandicap: true,
			Desc: "The revive price read from the Kashya menu is used for the gold farm trigger and the revive bar for this many game hours while the merc level is unchanged; after that, or at a new level, the next visit reads it again. The level formula is only the fallback before any quote was read. 0 = never stale."},
		{Key: "merc.leaveGapSec", Label: "Merc-down leave gap", Unit: "s", Default: 5, Min: 0, Max: 60, NoHandicap: true,
			Desc: "With the merc down in a crowd the fighter leaves (town portal or a retreat step) at most once per this many seconds (Kolbot: one merc trip per 5 s); the boss scripts that switch the merc watch off (Andariel) never leave for the merc. 0 = every safety tick."},
		{Key: "merc.auto", Label: "Merc automatic care", Unit: "bool", Default: 1, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1: the bot hires and revives the mercenary by itself (lab and measured runs, and the packaged app once Andariel is dead on Normal: the earned automation auto_merc). 0: the packaged app's start state, the mercenary is the player's: the bot does not hire, rehire or revive, and does not detour to earn gold for it; the Revive button acts on the player's order only. The free Blood Raven Rogue is claimed by the bot whatever this says (owner 2026-12-14); the Claim row stays for a claim not yet made. The reader and the status stay on (merc.enabled). A hero that already employs a mercenary keeps him; nothing dismisses him (the game has no dismiss). Owner decision 2026-12-10; docs/research/merc-player-managed-spec-2026-12-10.md."},
		{Key: "merc.autoHire", Label: "Merc automatic hire", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1: the bot hires and rehires the mercenary by itself (the Act 2 hire, the rehire rule and the legacy hire chore). 0 (default): hiring stays the player's, whatever merc.auto says; revive and the free Rogue claim follow merc.auto. Owner decision 2026-12-10: an automated buy-best hire is a later unlock at the Duriel kill (not built yet; nothing lays this knob today)."},
		{Key: "merc.revivePursePct", Label: "Merc revive share of purse", Unit: "%", Default: 0, Min: 0, Max: 100, NoHandicap: true,
			Desc: "An AUTOMATIC revive (merc.auto 1) is refused while its price is more than this percent of the gold held (pack plus stash): the 22 revives for 19.4k gold of docs/research/earned-hero-broke-2026-12-10.md passed every other limit. The player's own Revive order ignores it. 0 (default, lab and measured runs: unchanged) = no share limit; the earned automation auto_merc lays 50. U: 50 is a first value, the spec leaves the number to the owner (Q3)."},
		{Key: "merc.claimErrandClvl", Label: "Free Rogue errand below clvl", Unit: "levels", Default: 20, Min: 0, Max: 99, NoHandicap: true,
			Desc: "A Normal Act 1 hero in the field whose free Rogue claim is open (Blood Raven dead, no merc ever seen) goes home once at the next safe moment when its clvl is below this; the claim then runs in town. Town trips for chores claim on arrival anyway. 0 = no level trigger."},
		{Key: "merc.claimErrandWaitMin", Label: "Free Rogue errand wait", Unit: "min", Default: 15, Min: 0, Max: 600, NoHandicap: true,
			Desc: "The same one trip home at any clvl once the claim has been open this many virtual minutes (counted from the first tick the quest word allowed it), so a hero cannot skip the Rogue for hours. 0 = no wait trigger."},
		{Key: "merc.enabled", Label: "Merc policy on", Unit: "bool", Default: 1, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1 runs the mercenary policy in the bot (revive, Act 2 hire, merc state for the route guards, status line); 0 leaves the bot exactly as it was. On by default since the 2026-11-02 merc decision (docs/merc-wire.md)."},
	}
}
