package env

// CampaignTuning holds the campaign policy knobs read by internal/task (optional quests).
type CampaignTuning struct {
	ImbueMinLevel     int // clvl below which the optional Imbue quest (Tools of the Trade) is skipped
	DenMinLevelCaster int // clvl at which a caster (or a bow-less Amazon) enters the Den of Evil
	DenMinLevelMelee  int // same for melee classes and a bowed Amazon
	DenNoKitMinLevel  int // clvl floor of the Den for a hero with no town portal and under 3 healing potions (a fresh hero); 5 = the old constant
	KitMinPotions     int // healing potions that count as a kit for the Den kit-less floor (with a town portal); 3 = the old constant
	DenPotionEntry    int // belt healing potions the Den needs to be entered (below it the planner drops the Den in Normal); 2 = the old constant
	DenPotionStay     int // belt healing potions below which a hero inside the Den leaves it; 1 = the old constant
	DenWaiverPotions  int // belt healing potions the Den floor waiver needs (the floor yields when nothing else fits); 2 = the old literal
	WorthFloor        int // levels below the hero a farm area's leave level may be when better areas are only excluded; 0 = rule off; 4 = the old constant (bot.worthFloor)
	EarlyGap          int // levels below its entry level a step is refused as the first-eligible fallback while a cleared step covers the level; 2 = the old constant (bot.earlyGap)
	HireGoldAct2      int // purse the Act 2 merc hire step waits for; 0 = the dearest row at the hero's level
	HireGoldAct3      int // same for Act 3; 0 = derived
	HireGoldAct5      int // same for Act 5; 0 = derived
	FullKitPotions    int // healing potions that count as a full belt for the planner's kit_clvl rows (with a town portal); 4 = the old constant
	DenYieldGap       int // levels below its Den floor a hero may be when the floor yields; 1 = the old constant
	ImbueNeedsMerc    int // 1: the Imbue quest also needs a living merc (the Barracks walk is the Soaky death road)
	// Guided journey (docs/campaign.md): the veto window of a floor question, the level-step time before the hero offers
	// to go at the floor, and the default go-at policy of a hero that never chose one.
	JourneyAskWaitMin    int
	JourneyFarmBudgetMin int
	JourneyGoAtFloor     int
}

// RouteTuning holds the route guard knob (internal/task/route.go).
type RouteTuning struct {
	MonasteryMinLevel      int // clvl that opens the Monastery road (Tamoe Highland to the Catacombs) without a living merc; 0 = guard off
	MonasteryMinLevelMerc  int // same with a living merc; 0 = a living merc opens the road at any level (the old rule)
	TowerMinLevel          int // clvl that opens the Forgotten Tower (areas 20-25, Countess) without a living merc; 0 = guard off
	TowerMinLevelMerc      int // same with a living merc (used while TowerNeedsMerc is 0)
	TowerNeedsMerc         int // 1: a living merc opens the tower at any level (the old rule); 0: a living merc only lowers the floor to TowerMinLevelMerc
	TowerMinLife           int // max life the tower needs without a living merc; 0 = no life rule (then TowerMinLevel alone)
	TowerMinLevelNoLife    int // no-merc clvl floor while max life is unreadable (the pre-life rule)
	TowerKitMana           int // mana potions the tower kit wants for a class with a mana column in the belt plan
	BarracksMinLevel       int // clvl the Barracks (Tools of the Trade, the Smith) needs for a melee class; 0 = no Barracks floor
	BarracksMinLevelCaster int // same for a caster class
	BarracksMinLife        int // max life the Barracks needs for a melee class (0 = no life rule)
	BarracksMinLifeCaster  int // same for a caster class
	BarracksLifeWaiver     int // the life floor stops applying this many levels above the level floor (0 = never waived)
	FreshGapSec            int // min seconds between two fresh-game restarts while the last one gained under FreshMinXP; 0 = no gap
	FreshMaxNoGain         int // fresh-game restarts in a row without FreshMinXP gained before the blocked state; 0 = bound off
	FreshMinXP             int // experience a cycle must gain to count as progress and reset the no-gain count
	FreshBlockedSec        int // seconds between restart probes once FreshMaxNoGain was reached (the blocked state waits in town)
	KitRelaxMin            int // game minutes the road may stay closed on healing potions alone before its floor forgives one more potion; 0 = off
	CatacombsMinHealing    int // healing potions needed to ENTER the Cathedral and the Catacombs (areas 33 to 37), never relaxed; 0 = off
	RoadFloorsOff          int // 1: the level and max life floors of every admission road are not asked (the kit still is); 0 = floors on (default)
	EarlyRoute             int // 1: the early road (Underground Passage level 1 and the Dark Wood, plandata/earlyroutes.json) is closed below its class level or short of its kit; 0 = off
}

func DefaultCampaignTuning() CampaignTuning {
	return CampaignTuning{ImbueMinLevel: 20, ImbueNeedsMerc: 1, DenMinLevelCaster: 5, DenMinLevelMelee: 3, DenNoKitMinLevel: 5,
		KitMinPotions: 3, DenPotionEntry: 2, DenPotionStay: 1, DenWaiverPotions: 2, DenYieldGap: 1, WorthFloor: 4, EarlyGap: 2, FullKitPotions: 4,
		JourneyAskWaitMin: 10, JourneyFarmBudgetMin: 30}
}
func DefaultRouteTuning() RouteTuning {
	return RouteTuning{MonasteryMinLevel: 10, MonasteryMinLevelMerc: 10, TowerMinLevel: 15, TowerMinLevelMerc: 14, TowerNeedsMerc: 0,
		TowerMinLife: 150, TowerMinLevelNoLife: 16, TowerKitMana: 3,
		BarracksMinLevel: 11, BarracksMinLevelCaster: 11, BarracksMinLife: 0, BarracksMinLifeCaster: 0, BarracksLifeWaiver: 4,
		FreshGapSec: 600, FreshMaxNoGain: 3, FreshMinXP: 200, FreshBlockedSec: 1800, EarlyRoute: 1, KitRelaxMin: 5}
}

func routeKnobs() []Knob {
	return []Knob{
		{Key: "campaign.imbueMinLevel", Label: "Imbue quest level floor", Unit: "levels", Default: 20, Min: 8, Max: 40, HigherIsBetter: true, NoHandicap: true,
			Desc: "Below this character level the optional Tools of the Trade quest (kill Smith in the Barracks, Charsi imbues an item) is skipped; Sorceress, Necromancer, Druid and Amazon never do it. G1 attempts 11 to 15 died on its walk three times at clvl 12."},
		{Key: "campaign.imbueNeedsMerc", Label: "Imbue quest needs a merc", Unit: "bool", Default: 1, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1: the Imbue quest is also skipped while no mercenary is alive (an unknown merc counts as none). 0: the level floor alone decides."},
		{Key: "campaign.denMinLevelCaster", Label: "Den of Evil level floor (casters)", Unit: "levels", Default: 5, Min: 1, Max: 12, HigherIsBetter: true, NoHandicap: true,
			Desc: "Sorceress, Necromancer, Druid and a bow-less Amazon enter the Den of Evil (always the first quest) only from this clvl; below it they level in Blood Moor (log: den: waiting for clvl N in Blood Moor). SME: a ~40 life caster dies to Fallen packs on floor 1; 5 is the safe end of clvl 4-5."},
		{Key: "campaign.denMinLevelMelee", Label: "Den of Evil level floor (melee)", Unit: "levels", Default: 3, Min: 1, Max: 12, HigherIsBetter: true, NoHandicap: true,
			Desc: "Same for Barbarian, Paladin, Assassin and a bowed Amazon."},
		{Key: "campaign.denNoKitMinLevel", Label: "Den of Evil level floor (no kit)", Unit: "levels", Default: 5, Min: 1, Max: 12, HigherIsBetter: true, NoHandicap: true,
			Desc: "The Den floor of a hero with neither a town portal nor 3 healing potions (every fresh hero), on top of campaign.denMinLevel*: the larger of the two applies. Found offline 2026-10-29 (a kit-less clvl 1-3 hero died or stalled in the Den, S, U: 5 is a judgment). 1 lets the class knob alone decide, the SoloLeveling rule (Den first at clvl 1; opt-in treatment rows level.fresh-andariel-b-den1, docs/research/gates-synthesis-2026-12-08.md A19)."},
		{Key: "campaign.kitMinPotions", Label: "Kit: healing potions that count as a kit", Unit: "potions", Default: 3, Min: 0, Max: 8, HigherIsBetter: false, NoHandicap: true,
			Desc: "A hero with no town portal and fewer healing potions than this is kit-less: the Den floor is then campaign.denNoKitMinLevel (and the same rule on other entries that carry a kit-less floor). H05 in docs/research/gates-hardcoded-2026-12-08.md; the old constant 3."},
		{Key: "campaign.denPotionEntry", Label: "Den: belt potions to enter", Unit: "potions", Default: 2, Min: 0, Max: 8, HigherIsBetter: false, NoHandicap: true,
			Desc: "Normal only: below this many belt healing potions the farm planner removes the Den of Evil from every pick (a dungeon quest needs a potion buffer). 0 = never removed. A second wall behind campaign.denNoKitMinLevel for a clvl 1 Den entry (H03); the old constant 2."},
		{Key: "campaign.denPotionStay", Label: "Den: belt potions to stay", Unit: "potions", Default: 1, Min: 0, Max: 8, HigherIsBetter: false, NoHandicap: true,
			Desc: "A hero already inside the Den leaves it below this many belt healing potions (docs/denshuttle.md: a lower stay than entry stops a flip at the second to last potion). 0 = never leaves for potions. H03; the old constant 1."},
		{Key: "campaign.denWaiverPotions", Label: "Den: belt potions for the floor waiver", Unit: "potions", Default: 2, Min: 0, Max: 8, HigherIsBetter: false, NoHandicap: true,
			Desc: "When the Den floor yields because nothing else fits (cleared Blood Moor), the hero still needs this many belt healing potions (an unreadable belt counts as enough). H04, the old literal 2."},
		{Key: "campaign.denYieldGap", Label: "Den: levels the floor may yield", Unit: "levels", Default: 1, Min: 0, Max: 4, HigherIsBetter: true, NoHandicap: true,
			Desc: "The Den floor may yield for a hero at most this many levels below it (see campaign.denWaiverPotions). 0 = only at the floor. H04; the old constant 1. A clvl 1 caster in the Den drank 4 potions in 12 s (D2DPACE live, S)."},
		{Key: "campaign.hireGoldAct2", Label: "Merc hire gold, Act 2", Unit: "gold", Default: 0, Min: 0, Max: 50000, NoHandicap: true,
			Desc: "The Act 2 merc hire step reports 'not enough gold' until the purse holds this much (the price rises with the hero's level). 0 = the dearest row the seller can show at the hero's level and difficulty (internal/plandata/hireprice.json, V: docs/research/merc-hire-price-correction-2026-12-11.md); a value above 0 overrides it. H14 in docs/research/gates-hardcoded-2026-12-08.md. Prior art: Kolbot-SoloPlay D7 hires only above ((clvl-1)^2/2)*7.5 gold, SoloLeveling D10 reaches Act 2 only (priorart-soloplay-gates-2026-12-08.md, priorart-sololeveling-gates-2026-12-08.md, S)."},
		{Key: "campaign.hireGoldAct3", Label: "Merc hire gold, Act 3", Unit: "gold", Default: 0, Min: 0, Max: 50000, NoHandicap: true,
			Desc: "The Act 3 merc hire step reports 'not enough gold' until the purse holds this much (the price rises with the hero's level). 0 = the dearest row the seller can show at the hero's level and difficulty (internal/plandata/hireprice.json, V: docs/research/merc-hire-price-correction-2026-12-11.md); a value above 0 overrides it. H14 in docs/research/gates-hardcoded-2026-12-08.md. Prior art: Kolbot-SoloPlay D7 hires only above ((clvl-1)^2/2)*7.5 gold, SoloLeveling D10 reaches Act 2 only (priorart-soloplay-gates-2026-12-08.md, priorart-sololeveling-gates-2026-12-08.md, S)."},
		{Key: "campaign.hireGoldAct5", Label: "Merc hire gold, Act 5", Unit: "gold", Default: 0, Min: 0, Max: 50000, NoHandicap: true,
			Desc: "The Act 5 merc hire step reports 'not enough gold' until the purse holds this much (the price rises with the hero's level). 0 = the dearest row the seller can show at the hero's level and difficulty (internal/plandata/hireprice.json, V: docs/research/merc-hire-price-correction-2026-12-11.md); a value above 0 overrides it. H14 in docs/research/gates-hardcoded-2026-12-08.md. Prior art: Kolbot-SoloPlay D7 hires only above ((clvl-1)^2/2)*7.5 gold, SoloLeveling D10 reaches Act 2 only (priorart-soloplay-gates-2026-12-08.md, priorart-sololeveling-gates-2026-12-08.md, S)."},
		{Key: "campaign.worthFloor", Label: "Farm area: levels below the hero", Unit: "levels", Default: 4, Min: 0, Max: 12, HigherIsBetter: true, NoHandicap: true,
			Desc: "A farm area whose leave level is more than this many levels below the hero is not picked when better areas are only excluded (cleared, unreachable): the experience penalty makes it worthless, so the bot starts a fresh game instead. 0 = rule off. H11 in docs/research/gates-hardcoded-2026-12-08.md. Prior art: none: SoloLeveling B16 has no level floor on areas and SoloPlay only has upper XP windows (priorart-sololeveling-gates-2026-12-08.md, priorart-soloplay-gates-2026-12-08.md, S); the old constant 4."},
		{Key: "campaign.earlyGap", Label: "Farm area: levels below entry", Unit: "levels", Default: 2, Min: 1, Max: 8, HigherIsBetter: true, NoHandicap: true,
			Desc: "A step whose entry level is this many levels or more above the hero is refused as the first-eligible fallback while a cleared step still covers the level (the hero waits or starts a fresh game); a step with its own early_gap in the plan data keeps it. H11. Prior art: none: SoloLeveling and SoloPlay do not gate this (same two rows); the old constant 2."},
		{Key: "campaign.fullKitPotions", Label: "Full kit: belt potions", Unit: "potions", Default: 4, Min: 0, Max: 8, HigherIsBetter: false, NoHandicap: true,
			Desc: "Healing potions (plus a town portal) that make a full kit for the farm planner: plan rows that carry a kit_clvl are skipped without it, which confines a short-belt hero to the rows without one (Cold Plains and later). 0 = a town portal alone is a kit. H05 in docs/research/gates-hardcoded-2026-12-08.md. Prior art: SoloLeveling D4 and SoloPlay C19 trip on an empty column, with no count (priorart-sololeveling-gates-2026-12-08.md, priorart-soloplay-gates-2026-12-08.md, S); the old constant 4."},
		{Key: "campaign.journeyAskWaitMin", Label: "Journey: question veto window", Unit: "minutes", Default: 10, Min: 0, Max: 240, NoHandicap: true,
			Desc: "RETIRED, no effect (the Journey was removed with the quest board, docs/questboard.md S9; the key stays so saved overrides still load). Guided journey (docs/campaign.md): a 'go to the next chapter at the floor?' question with no answer counts as yes after this many minutes; 0 = never by default (the hero keeps farming until answered). U: judgment."},
		{Key: "campaign.journeyFarmBudgetMin", Label: "Journey: level step before the floor offer", Unit: "minutes", Default: 30, Min: 0, Max: 600, NoHandicap: true,
			Desc: "RETIRED, no effect (the Journey was removed with the quest board, docs/questboard.md S9; the key stays so saved overrides still load). After this many minutes in a level step for a chapter that is ready at its floor (but under its recommended level) the hero asks whether to go at the floor; 0 = never asks. U: judgment, one level step budget."},
		{Key: "campaign.journeyGoAtFloor", Label: "Journey: go at the floor by default", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "RETIRED, no effect (the Journey was removed with the quest board, docs/questboard.md S9; the key stays so saved overrides still load). 0: Auto chapters go at the recommended level (comfortable); 1: at the floor (ready). The default for a hero that never set the policy row on the Journey panel; the hero's own choice wins."},
		{Key: "route.monasteryMinLevel", Label: "Monastery road level floor (no merc)", Unit: "levels", Default: 10, Min: 10, Max: 40, HigherIsBetter: true, NoHandicap: true,
			Desc: "The Monastery road (Tamoe Highland, Monastery Gate, Cloisters, Barracks, Jail, Cathedral, Catacombs, so Andariel too) is entered without a living merc only from this clvl, and always with the supply kit (4 healing, 2 portals, mana for casters). Otherwise the bot levels in Cold Plains to Black Marsh and the caves. Interim (ADR 0011, grill 0003; merc decision 2026-11-02): 14 with a full kit, was 16 and 20, so a dead or missing merc does not block the road (the living-merc floors rate a 140-HP Rogue too high). If road deaths fail the death rule at 14 in the act1run soak raise it to 16 or 18 and re-grill. 20 restores the old number."},
		{Key: "route.monasteryMinLevelMerc", Label: "Monastery road level floor (living merc)", Unit: "levels", Default: 10, Min: 0, Max: 40, HigherIsBetter: true, NoHandicap: true,
			Desc: "The same floor with a living merc (unknown counts as none). Was 14 (ADR 0011 interim); 10 since the user's recalibration of 2026-11-24 (docs/probes/andariel-gate-recalibration-2026-11-24.md). 0 restores the old rule: a living merc opens the road at any level."},
		{Key: "route.towerMinLevel", Label: "Forgotten Tower level floor (no merc)", Unit: "levels", Default: 15, Min: 0, Max: 40, HigherIsBetter: true, NoHandicap: true,
			Desc: "The Forgotten Tower and Tower Cellar 1 to 5 (areas 20-25, the Countess, a no-reward quest in Normal) are entered without a living merc only from this clvl AND with route.towerMinLife max life, and with the supply kit (4 healing, a portal with charges, route.towerKitMana mana potions for a class that uses mana). Below it the quest is skipped as optional (log: route guard: blocked tower (no merc, clvl N < 15) or (no merc, life N < 150)), corpses there are abandoned and a character standing there walks out first. G1 attempt 17: a clvl 14 caster died twice in the cellars. SME 2026-11-04 (user-approved, numbers U): 15 plus life 150, was 16 (ADR 0011 interim) and 20. 0 turns the tower guard off."},
		{Key: "route.towerMinLevelMerc", Label: "Forgotten Tower level floor (living merc)", Unit: "levels", Default: 14, Min: 0, Max: 40, HigherIsBetter: true, NoHandicap: true,
			Desc: "The Forgotten Tower floor with a living merc while route.towerNeedsMerc is 0. Interim (ADR 0011): 14. 0 means the no-merc floor applies to a merc too."},
		{Key: "route.towerMinLife", Label: "Forgotten Tower max life floor (no merc)", Unit: "life", Default: 150, Min: 0, Max: 1000, HigherIsBetter: true, NoHandicap: true,
			Desc: "Without a living merc the Forgotten Tower also needs this max life (log: route guard: blocked tower (no merc, life N < 150)). U: SME number, tuned by the death loop. 0 turns the life rule off. While max life cannot be read the fallback floor route.towerMinLevelNoLife applies and the log says so."},
		{Key: "route.towerMinLevelNoLife", Label: "Forgotten Tower level floor (no merc, life unreadable)", Unit: "levels", Default: 16, Min: 0, Max: 40, HigherIsBetter: true, NoHandicap: true,
			Desc: "The no-merc clvl floor while max life is not readable (the pre-life rule, ADR 0011 interim). Log: route guard: blocked tower (no merc, clvl N < 16 (max life unreadable, fallback floor))."},
		{Key: "route.towerKitMana", Label: "Forgotten Tower kit: mana potions", Unit: "potions", Default: 3, Min: 0, Max: 12, HigherIsBetter: true, NoHandicap: true,
			Desc: "Mana potions the Forgotten Tower kit wants for a class that uses mana every attack (Sorceress, Necromancer, Druid; resource.ManaNeed 2). A melee build such as the Barbarian is not asked. U: SME number."},
		{Key: "route.towerNeedsMerc", Label: "Tower: a merc opens it at any level", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "0: a living mercenary only lowers the Forgotten Tower floor to route.towerMinLevelMerc (an unknown merc counts as none). 1: a living merc opens the tower at any level (the old rule)."},
		{Key: "route.barracksMinLevel", Label: "Barracks level floor (melee)", Unit: "levels", Default: 11, Min: 0, Max: 60, HigherIsBetter: true, NoHandicap: true,
			Desc: "The Tools of the Trade chunk (the Smith in the Barracks) is not started below this clvl for a melee class; the board shows 'level N needed' and the hero levels instead. Live and lab 2026-11-23: a clvl 20 Paladin with 279 life lost 150 to 250 life in the first seconds of the arrival (Plague Fester, Ice Fang, Sin Kill, four Champion Black Rogues, 19 to 35 more) and never reached the Smith. d2-sme ballpark (EXP, not looked up): clvl 24 to 26 with 400 life. 0 = no floor."},
		{Key: "route.barracksMinLevelCaster", Label: "Barracks level floor (caster)", Unit: "levels", Default: 11, Min: 0, Max: 60, HigherIsBetter: true, NoHandicap: true,
			Desc: "The same floor for a caster class (Sorceress, Necromancer, Druid): was 22 (d2-sme ballpark, EXP); 11 since the user's recalibration of 2026-11-24 (Barracks monsters are level 9). 0 = no floor."},
		{Key: "route.barracksMinLife", Label: "Barracks max life floor (melee)", Unit: "life", Default: 0, Min: 0, Max: 3000, HigherIsBetter: true, NoHandicap: true,
			Desc: "Max life a melee class needs besides the level (unspent stat points do not count: the allocator or the player must spend them). While max life is unreadable (0) only the level counts. 0 = no life rule."},
		{Key: "route.barracksMinLifeCaster", Label: "Barracks max life floor (caster)", Unit: "life", Default: 0, Min: 0, Max: 3000, HigherIsBetter: true, NoHandicap: true,
			Desc: "The same max life floor for a caster class. 0 = no life rule."},
		{Key: "route.barracksLifeWaiver", Label: "Barracks life floor waived after N levels", Unit: "levels", Default: 4, Min: 0, Max: 40, HigherIsBetter: false, NoHandicap: true,
			Desc: "The max life floor of the Barracks stops applying once the character is this many levels above the level floor (the log says 'life floor waived'), so a build whose life grows slowly (a Paladin with its points mostly in strength, a caster with little vitality) cannot train forever. 0 = never waived."},
		{Key: "route.freshGapSec", Label: "Fresh game: min gap after a no-gain restart", Unit: "s", Default: 600, Min: 0, Max: 7200, HigherIsBetter: true, NoHandicap: true,
			Desc: "When every leveling area is cleared or blocked the bot starts a fresh game. If the previous fresh game gained under route.freshMinXP the next restart waits until this many seconds have passed (in town, log: leveling: fresh game held back). Gate 2 rerun seed 13 (clvl 15) restarted 75 times in 4 h with no XP. 0 = no gap."},
		{Key: "route.freshMaxNoGain", Label: "Fresh game: no-gain restarts before blocked", Unit: "restarts", Default: 3, Min: 0, Max: 50, HigherIsBetter: true, NoHandicap: true,
			Desc: "After this many fresh games in a row that each gained under route.freshMinXP, the bot logs 'leveling: blocked: needs input' and only probes one more restart every route.freshBlockedSec, waiting in town in between. A cycle with enough XP resets the count. 0 turns the bound off (the old endless restart loop)."},
		{Key: "route.freshMinXP", Label: "Fresh game: XP that counts as progress", Unit: "xp", Default: 200, Min: 0, Max: 100000, HigherIsBetter: true, NoHandicap: true,
			Desc: "Experience gained between two fresh-game restarts that resets the no-gain count (log field xpGained). U: a starting number, tune from the Gate logs."},
		{Key: "route.freshBlockedSec", Label: "Fresh game: probe interval when blocked", Unit: "s", Default: 1800, Min: 0, Max: 14400, HigherIsBetter: true, NoHandicap: true,
			Desc: "Once the no-gain bound is reached the bot waits this long in town between restart probes, so the loop never spins; bans expire and the picker is asked again after each wait."},
		{Key: "route.kitRelaxMin", Label: "Road kit: self-heal after N game minutes", Unit: "minutes", Default: 5, Min: 0, Max: 600, NoHandicap: true,
			Desc: "When the Monastery road and the Forgotten Tower stay closed on healing potions alone (the hero holds fewer than the kit floor) for this many game minutes, the road guards forgive one more potion until the hero holds the full floor again (log: route guard: kit self-heal). The boss gate stays strict. Live 2026-12-06: fresh Paladins at clvl 19-20 with 2700 gold looped 114-122 times between town and the field on 'healing potions < 5'. Default 30 until 2026-12-11, 5 since (card deathrules, owner decision 2026-12-11: death is inevitable, a floor the hero cannot hold for 5 minutes costs more than the potion it asks for; docs/research/death-is-inevitable-act1-2026-12-11.md R1). 0 = off."},
		{Key: "route.catacombsMinHealing", Label: "Catacombs entry: healing potions, no relax", Unit: "potions", Default: 0, Min: 0, Max: 12, HigherIsBetter: true, NoHandicap: true,
			Desc: "[dark-launch] N above 0: the Cathedral and Catacombs 1 to 4 (areas 33 to 37; 44 of 60 baseline deaths were in area 33) are not entered with fewer than N healing potions in belt and pack, and route.kitRelaxMin never forgives it (log: route guard: catacombs entry ...); the hero farms an easier area or shops instead. A hero already inside is not sent out by it. The Barracks level and life floors apply as before. 0: the road kit floor alone (card andfix P4, docs/research/andariel-retreat-loop-diagnosis-2026-12-14.md)."},
		{Key: "route.earlyRoute", Label: "Early road guard", Unit: "bool", Default: 1, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1 (default): the Underground Passage level 1 and the Dark Wood, the only way to the Tree of Inifuss, stay closed to a hero under the class level in plandata/earlyroutes.json (melee 7, caster 8, U) or short of 2 healing potions and a town portal source; the board says 'level N needed' and the hero levels in the first fields instead. The owner's try anyway opens it. 0: no guard (a clvl 4 Paladin with no potions died there, Questy bed 2026-11-25)."},
		{Key: "route.roadFloorsOff", Label: "Road floors off (treatment)", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "0 (default): every road row of plandata/admission.json (Underground Passage, the Act 2 dungeons) keeps its level and max life floor. 1: those two floors are not asked on any road, the kit (potions, portal) still is. A paired-run treatment (gates synthesis 2026-12-08 items 1 and 5: neither SoloLeveling nor Kolbot-SoloPlay has a level or life gate on these roads; ours caused the 1412-refusal stall of sorc-b 2722). Pair it with route.towerMinLevel 1, route.towerMinLevelMerc 1, route.towerMinLife 0, route.towerMinLevelNoLife 1 to lift the Forgotten Tower floors and keep its kit. Never part of a gate or soak without the control row."},
	}
}
