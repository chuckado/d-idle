package env

// DefaultAndarielMinLevel is the character level at which the campaign lets the bot try Andariel in Normal (the one
// source of truth: internal/task, internal/boss and plandata runs.json read it or are tested against it).
// U: a judgment from docs/sme/pace-tables.md s5.2 (humans kill her at clvl 14 to 18) and docs/plan/code-reality.md
// s3.2 (Normal Act 1 monsters top out near level 12, so XP decays from about clvl 17); the fight itself was never run live.
const DefaultAndarielMinLevel = 11

// DefaultAndarielMinLevelMerc is the same floor with a living merc (user, 2026-11-24: human median clvl 9 to 10, so 11 without a merc and 10 with one; ADR 0011 had 17 and 15).
const DefaultAndarielMinLevelMerc = 10

// BossTuning holds the boss-gate knobs. Owner: the planner.
type BossTuning struct {
	AndarielMinLevel     int // clvl at which the Normal campaign attempts Andariel without a living merc (22 reproduces the old hold)
	AndarielMinLevelMerc int // the same with a living merc
	Retreat              int // 1: the staged boss retreat (staging portal, retreat trips, boss chicken line; docs/boss-staging.md) is on
	Behaviour            int // 1 (default): the player-like boss behaviours of card bossbehaviour (a ready potion before the boss chicken line, corpse recovery after a boss death when the encounter row says so); 0 is the before arm of the Boss Testing Ground
	HoldRings            int // 1 (default): the outer crowd is cleared ring by ring from the stage point (encounter row holdRings); 0 is the single sweep
	RestockVisit         int // 1 (default): one restock trip at the arrival portal before the pull (card stageonce); 0 = none
	MercShare            int // 1 (default): the merc antidote share is bought and fed (card mercantidote); 0 = the hero kit only
	PullHold             int // 1 (default): the encounter row's short hold at the stage point before the pull (pullHoldMs, card andystage); 0 pulls straight after the crowd clear
	AndarielGateFromPlan int // 1: the Andariel wall reads the class row of plandata actgates.json (level, potions, antidotes) on top of the floor knobs; 0 = the knobs only
	AndarielHold         int // 1: the campaign makes no unattended Andariel attempt until the throwaway fight (card m3-andariel) has won once

	// Blood Raven kit gate (plan-v2 10.1; numbers from docs/sme/blood-raven-caster.md, U: judgment, not measured).
	BRCasterLevel int // clvl floor for Sorceress, Druid and Amazon
	BRMeleeLevel  int // clvl floor for the Necromancer (skeletons) and the melee classes
	BRPotions     int // healing potions in belt and pack
	BRManaPotions int // mana potions a caster needs
	BRTPCharges   int // town portal charges (tome) or scrolls
	BRGold        int // gold kept for the refill a retreat trip triggers
	PreAntidotes  int // antidotes drunk in a row before the first attack: 0 = the script's one, -1 = none
	DrinkPct      int // boss fight healing drink line, life percent; 0 = the encounter row or script (Andariel 50)
	BRMaxRetreats int // retreats inside one attempt; the last one ends the attempt (town portal out)
}

// AndarielLowFloor is the lower of the two Andariel floors (the one a living merc gets; the no-merc floor when the merc
// knob is 0): the earliest level any attempt can start at.
func (b BossTuning) AndarielLowFloor() int {
	if b.AndarielMinLevelMerc > 0 {
		return min(b.AndarielMinLevel, b.AndarielMinLevelMerc)
	}
	return b.AndarielMinLevel
}

func DefaultBossTuning() BossTuning {
	return BossTuning{Behaviour: 1, HoldRings: 1, PullHold: 1, RestockVisit: 1, MercShare: 1, AndarielHold: 1, BRCasterLevel: 11, BRMeleeLevel: 8, BRPotions: 4, BRManaPotions: 4,
		BRTPCharges: 2, BRGold: 250, BRMaxRetreats: 2}
}

func bossKnobs() []Knob {
	return []Knob{
		{Key: "boss.andarielMinLevel", Label: "Andariel level floor (no merc)", Unit: "levels", Default: 0, Min: 0, Max: 22, HigherIsBetter: true, NoHandicap: true,
			Desc: "Override of the per-class Andariel level floor without a living merc (a dead or unknown merc counts as none); 0 = the class row (internal/plandata/boss_levels.go; every class 11, recommended 14, and a warning below the recommended level instead of a wall). The kit gate (potions, town portal, at least 2 antidotes) applies on top. 22 is the old hold."},
		{Key: "boss.andarielMinLevelMerc", Label: "Andariel level floor (living merc)", Unit: "levels", Default: 0, Min: 0, Max: 22, HigherIsBetter: true, NoHandicap: true,
			Desc: "The same override with a living merc; 0 = the class row (every class 10, recommended 13). The quest board starts her by itself only above the act gate level (internal/plandata/actgates.json), never below these floors."},
		{Key: "boss.retreat", Label: "Boss staging portal and retreat", Unit: "bool", Default: 0, Min: 0, Max: 1, HigherIsBetter: true, NoHandicap: true,
			Desc: "0: only encounter rows with onByDefault run (data, internal/boss/encounters.json: today the Paladin Andariel row); the rest keep today's behaviour (the shared chicken line and the safety town portal). 1: every enabled row runs. A running row (today Andariel) opens a staging portal before the pull, retreats through it under retreatPct to heal, and uses the row's own leave line instead of the field chicken line while the portal is open (docs/boss-staging.md). Lets the Boss Testing Ground compare on and off."},
		{Key: "boss.behaviour", Label: "Boss fight: player-like behaviours", Unit: "bool", Default: 1, Min: 0, Max: 1, HigherIsBetter: true, NoHandicap: true,
			Desc: "1: while a boss staging portal is open a ready healing potion is drunk before the boss chicken line leaves the game, and after a death to a boss whose encounter row says corpseRetrieve (data, internal/boss/encounters.json: Andariel) the hero goes back for its corpse instead of writing it off. 0: today's behaviour before card bossbehaviour (the before arm of docs/probes/boss-behaviour-2026-12-04.md)."},
		{Key: "boss.holdRings", Label: "Boss: clear the crowd in rings from the stage point", Unit: "bool", Default: 1, Min: 0, Max: 1, HigherIsBetter: true, NoHandicap: true,
			Desc: "1: with boss.behaviour on, a row with holdRings (data, internal/boss/encounters.json: Andariel) clears the crowd in the stairs room, then the next ring, and walks back to the staging portal between rings to heal. 0: the single outer sweep of before (the 'current' arm of docs/probes/boss-behaviour-2026-12-04.md)."},
		{Key: "boss.pullHold", Label: "Boss: hold at the stage point before the pull", Unit: "bool", Default: 1, Min: 0, Max: 1, HigherIsBetter: true, NoHandicap: true,
			Desc: "1: with boss.behaviour on and the staging portal open, a row with pullHoldMs (data, internal/boss/encounters.json: Andariel) clears around the stage point for that long before the boss is looked for, so followers die at the portal. 0: the pull follows the crowd clear at once (the old arm of docs/probes/andystage-2026-12-05.md)."},
		{Key: "boss.restockVisit", Label: "Boss: one restock visit at the arrival portal", Unit: "bool", Default: 1, Min: 0, Max: 1, HigherIsBetter: true, NoHandicap: true,
			Desc: "1: with boss.behaviour on and the staging portal open, a row with restockVisit (data, internal/boss/encounters.json: Andariel) makes one town trip before the crowd when the antidote stock is under its carry count or life is under the pull line, then returns to the one fixed stand point (card stageonce; the two-visit staging of the Koolo bot). 0: no extra trip."},
		{Key: "boss.mercShare", Label: "Boss: antidote share for the merc", Unit: "bool", Default: 1, Min: 0, Max: 1, HigherIsBetter: true, NoHandicap: true,
			Desc: "1: while a merc lives the town visits buy the row's mercAntidotes on top of carryAntidotes (data: Andariel 4 + 4) and the restock visit hands them to the merc (card mercantidote; Koolo buys 4 antidotes, 8 with a merc). 0: the hero kit only."},
		{Key: "boss.andarielGateFromPlan", Label: "Andariel wall from the class plan row", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "[dark-launch] 1: the campaign's Andariel wall (task.BossGate) also wants the class row of internal/plandata/actgates.json: its level (merc or not, the no-retreat level when the staged retreat is off), its healing potion count and its antidotes, whichever is higher than the floor knobs and the flat 4 potions. A class without a row holds the quest with a reason that names it. 0: the floor knobs (boss.andarielMinLevel*, class row of boss_levels.go) and 4 potions only (diagnosis docs/research/andariel-retreat-loop-diagnosis-2026-12-14.md, P3)."},
		{Key: "boss.andarielHold", Label: "Andariel: no unattended attempt yet", Unit: "bool", Default: 1, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1: the board-off campaign (quests.board 0) does not enter Andariel unattended (log: boss: held for andariel (unattended hold ...)) until the throwaway fight of card m3-andariel has won once; the level farms instead. With quests.board on (the default) it has no effect: the board starts her itself when the act gate holds. Attended runs (bossrun) are not affected. ADR 0011 gate 3."},
		{Key: "boss.brCasterLevel", Label: "Blood Raven floor (Sorc/Druid/Ama)", Unit: "levels", Default: 11, Min: 6, Max: 14, HigherIsBetter: true, NoHandicap: true,
			Desc: "Character level a Sorceress, Druid or Amazon needs before the campaign attempts Blood Raven (the free Rogue). SME: below 8 it is a death trap, 11 with the kit is the first clean try for a no-merc caster (SME 2026-12-12: 9 is two levels early; Paladin keeps 8)."},
		{Key: "boss.brMeleeLevel", Label: "Blood Raven floor (Necro/melee)", Unit: "levels", Default: 8, Min: 6, Max: 14, HigherIsBetter: true, NoHandicap: true,
			Desc: "Same floor for the Necromancer (skeletons and Clay Golem do physical damage, her 0 percent resist) and the melee classes."},
		{Key: "boss.brPotions", Label: "Blood Raven healing potions", Unit: "count", Default: 4, Min: 2, Max: 8, HigherIsBetter: true, NoHandicap: true,
			Desc: "Healing potions (belt and pack) the kit needs before each Blood Raven attempt."},
		{Key: "boss.brManaPotions", Label: "Blood Raven mana potions (caster)", Unit: "count", Default: 4, Min: 1, Max: 6, HigherIsBetter: true, NoHandicap: true,
			Desc: "Mana potions a caster needs before each Blood Raven attempt (she resists every element by half: a mana race)."},
		{Key: "boss.brTPCharges", Label: "Blood Raven town portal charges", Unit: "count", Default: 2, Min: 1, Max: 5, HigherIsBetter: true, NoHandicap: true,
			Desc: "Town portal tome charges or scrolls needed before each attempt. The bot cannot read charges yet (U), then any portal counts."},
		{Key: "boss.brGold", Label: "Blood Raven gold reserve", Unit: "gold", Default: 250, Min: 0, Max: 1500, HigherIsBetter: true, NoHandicap: true,
			Desc: "Gold needed at each attempt: a retreat trip refills potions and a portal, and an empty purse made G1 attempt 8 drain its gold. Below it the character levels and farms first."},
		{Key: "boss.brMaxRetreats", Label: "Blood Raven retreats per attempt", Unit: "count", Default: 2, Min: 1, Max: 4, HigherIsBetter: false, NoHandicap: true,
			Desc: "Retreats to the entry (drink, regroup) one attempt may use. The last one ends the attempt with a town portal; the next attempt waits for more levels."},
		{Key: "boss.preAntidotes", Label: "Boss fight: antidotes drunk before the pull", Unit: "count", Default: 0, Min: -1, Max: 9, HigherIsBetter: false, NoHandicap: true,
			Desc: "Antidotes drunk in a row before the first attack when poison resist is under the script's line (Andariel 75); 0 = the script's own single drink, -1 = none, N = N (each adds 30 s to the running state in the game, V read). Card antidotestack probe."},
		{Key: "boss.drinkPct", Label: "Boss fight healing drink line", Unit: "%", Default: 0, Min: 0, Max: 90, HigherIsBetter: false, NoHandicap: true,
			Desc: "Life percent below which a boss fight drinks a healing potion; 0 = the encounter row (drinkPct) or the script's own line (Andariel 50, other bosses 45 to 50). Kolbot SoloPlay drinks at 80 (card bossdrink A/B, docs/probes/drink-thresholds-2026-12-05.md)."},
	}
}
