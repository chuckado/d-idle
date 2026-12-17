package env

// LootTuning holds the loot knobs. Owner: the loot agent; add fields, defaults and Knob entries here only.
type LootTuning struct {
	PickRadius             int // subtiles around the player in which ground items are considered
	PickStrictness         int // 0 loose (also sellable items), 1 normal, 2 strict (keepers only), 3 gold/runes/gems/uniques only
	PickTries              int // click attempts per item
	WalkDist               int // walk to within this many subtiles of an item before clicking it
	ConfirmMs              int // after a click, wait this long for the item to leave the ground
	GapMs                  int // pause between two pickups
	GoldMinStack           int // ignore gold piles smaller than this (a ceiling: GoldPileShare lowers it in early areas)
	GoldPileShare          int // percent of an area's piles the min-pile bar must let through (model: data.PileMinWorth); 0 = the flat GoldMinStack only
	FreeCellsKeep          int // inventory cells that must stay free after a pickup (the pickit may override for gold and runes)
	PotionBuffer           int // extra healing potions to carry in the pack beyond the belt (also rejuvenation-free kinds other than mana)
	PotionBufferMana       int // extra mana potions to carry in the pack beyond the belt (SME: fewer than healing)
	RejuvSpare             int // rejuvenation potions carried in total, belt plus pack (the rest is left or sold, Full preferred)
	LowGoldBelow           int // below this much gold, also pick items worth selling
	MinValuePerCell        int // sell price per inventory cell an item needs to be worth picking in low-gold mode
	ValuableMinGold        int // an unequipped item worth at least this (estimated sell value) counts as a valuable
	ValuableMinPrio        int // ... or a pickit rule priority at least this (runes, gems, uniques sit at 70+)
	CarryValuables         int // valuables the bot may carry out of town; the rest are stashed before a dangerous trip
	MaxPerCall             int // pickups per PickUp call
	PoorGoldBelow          int // below this gold the looter takes every gold pile and any junk weapon or armor worth PoorMinSell (a naked, broke character earns its rebuy that way)
	PoorMinSell            int // estimated sell value an item needs to be picked in poor mode
	MemEnabled             int // 1: remember wanted drops beyond the pickup radius and walk back for them (docs/lootmemory.md)
	MemMinGold             int // smallest remembered gold pile worth a walk-back at clvl 1; it grows by 10 percent per clvl
	MemMaxDist             int // remembered drops farther than this (subtiles, straight line) are left
	MemMaxTrips            int // walk-back trips per visit of an area
	MemCap                 int // remembered drops kept at most (lowest value evicted)
	GoldPriority           int // 1: gold piles are fetched right below survival (mid-fight when safe, before roaming on, before leaving an area; docs/goldprio.md)
	GoldGrabDist           int // subtiles: a pile this close is taken in the middle of a fight when the fight allows
	GoldSafeDist           int // subtiles: no hostile closer than this to the hero for a mid-fight grab
	GoldMaxDanger          int // highest pack danger (combat.Danger*) at which a mid-fight grab is still allowed
	GoldMinLifePct         int // life percent under which gold is ignored (survival first)
	GoldRetries            int // failed pickups of one pile (over all calls) before it is given up
	VaultAll               int // 1: with Vault, every other non-gold item that is not a gem or a stack is recorded too
	VaultKeep              int // 1 (with Vault): the Keep queue may create kept items in the stash; 0 stops creating (kill switch)
	VaultKeepPerVisit      int // most items the Keep queue creates in one town visit
	VaultEquip             int // 1 (with Vault and VaultKeep): the sheet of a vault item offers one-tap Equip (withdraw and wear in one town visit)
	VaultSellPerVisit      int // most vault items the sell errand creates and sells in one town visit
	VaultSellPrompt        int // 1: a Needs-you row asks "short on gold: sell these vault items?" (never sells by itself)
	VaultAutoTrim          int // 1: a full vault trims its least valuable unpinned item for a worthwhile drop and may sell flagged items by itself (old behaviour, an unlock for later); 0 (default): full means new drops are not recorded and nothing leaves
	VaultPoorPickup        int // 1 (with Vault): in poor mode an item worth selling is picked up instead of only recorded
	VaultRevealGold        int // 1 (with Vault and Keep): the page may order a reveal paid in gold (the bot buys the scrolls at the next town visit); 0 (default) off
	VaultDirectEquip       int // 1: the player's Equip and Wear set write the items into the body slots at once (the fork's direct verbs, ADR 0029 amended 2026-11-25); 0: the order flow
	VaultSellInstant       int // 1: Sell removes the vault records at once and credits the engine's sell value to the stash gold (needs the fork's creditgold and price verbs); 0: sold at the next town visit
	VaultSellConfirm       int // gold from which the Sell sheet asks for a confirming press
	VaultRevealGoldConfirm int // gold from which the page asks for a confirm step before a gold reveal
	VaultRevealMethods     int // which payments the Vault page offers for a reveal, a bit mask: 1 Free (Cain, scrolls, tome charge), 2 Ether, 4 Gold; default 4 (hidden for now: user decision 2026-11-21)
	VaultTidyAuto          int // [dark-launch] 1: at a town visit the Vault tidies itself (the manual Tidy plan; an earned automation, ADR 0036); 0 (default): only the player's Tidy order
	RulesEngine            int // loot rules engine stage: 0 off, 1 ground (default), 2 ground and tidy, 3 plus sell
	RulesEngineLate        int // [dark-launch] stages 2 and 3 as their own knob: 0 off, 1 tidy (default), 2 tidy and sell; needs RulesEngine >= 1
}

func DefaultLootTuning() LootTuning {
	return LootTuning{
		PickRadius: 30, PickStrictness: 1, PickTries: 3, WalkDist: 4, ConfirmMs: 1500, GapMs: 150,
		GoldMinStack: 10, GoldPileShare: 50, FreeCellsKeep: 2, PotionBuffer: 4, PotionBufferMana: 2, RejuvSpare: 3, LowGoldBelow: 2000, MinValuePerCell: 100, ValuableMinGold: 1500, ValuableMinPrio: 70, CarryValuables: 0, MaxPerCall: 30,
		PoorGoldBelow: 300, PoorMinSell: 20,
		MemEnabled: 1, MemMinGold: 20, MemMaxDist: 120, MemMaxTrips: 6, MemCap: 64,
		GoldPriority: 1, GoldGrabDist: 20, GoldSafeDist: 8, GoldMaxDanger: 0, GoldMinLifePct: 60, GoldRetries: 4, RulesEngine: 1, RulesEngineLate: 1, VaultKeep: 1, VaultKeepPerVisit: 20, VaultSellPerVisit: 10, VaultPoorPickup: 1, VaultRevealGoldConfirm: 2000, VaultSellInstant: 1, VaultDirectEquip: 1, VaultSellConfirm: 2000, VaultRevealMethods: 4,
	}
}

func lootK(key, label, unit, desc string, def, min, max int, higher bool) Knob {
	return Knob{Key: "loot." + key, Label: label, Unit: unit, Desc: desc,
		Default: float64(def), Min: float64(min), Max: float64(max), HigherIsBetter: higher}
}

func lootKnobs() []Knob {
	d := DefaultLootTuning()
	// The vault knobs come first, as they always did: the order is the order of docs/knobs.md and of the dashboard.
	return append(vaultKnobs(d), []Knob{
		lootK("pickRadius", "Pickup radius", "subtiles", "Ground items within this distance are considered.", d.PickRadius, 5, 60, true),
		lootK("pickStrictness", "Filter strictness", "level", "0 loose (also items worth selling), 1 normal, 2 keepers only, 3 gold/runes/gems/uniques only.", d.PickStrictness, 0, 3, false),
		lootK("pickTries", "Pickup attempts", "count", "Click attempts per item.", d.PickTries, 1, 6, true),
		lootK("walkDist", "Walk-to distance", "subtiles", "Walk to within this distance before clicking an item.", d.WalkDist, 2, 8, false),
		lootK("confirmMs", "Pickup confirm wait", "ms", "Wait after a click for the item to leave the ground.", d.ConfirmMs, 400, 4000, true),
		lootK("gapMs", "Pickup gap", "ms", "Pause between two pickups.", d.GapMs, 0, 1000, false),
		lootK("goldMinStack", "Min gold pile", "gold", "Ignore gold piles smaller than this (a ceiling: see goldPileShare).", d.GoldMinStack, 0, 2000, false),
		lootK("goldPileShare", "Gold pile share", "percent", "The min-pile bar never skips more than this share of the area's piles: pile size is ilvl to 6 ilvl - 1 coins (treasure-trace section 4), so Blood Moor piles (1..5) would all fall under 10. 0 keeps the flat bar.", d.GoldPileShare, 0, 100, false),
		lootK("freeCellsKeep", "Free cells kept", "cells", "Inventory cells that must stay free after a pickup.", d.FreeCellsKeep, 0, 12, true),
		lootK("potionBuffer", "Potion buffer", "count", "Extra healing potions carried in the pack beyond the belt (SME EXP, docs/levelplan.md: 4).", d.PotionBuffer, 0, 10, true),
		lootK("potionBufferMana", "Mana potion buffer", "count", "Extra mana potions carried in the pack beyond the belt.", d.PotionBufferMana, 0, 10, true),
		lootK("rejuvSpare", "Rejuvenation cap", "count", "Rejuvenation potions carried in total (belt plus pack); more are left on the ground or sold, Full Rejuvenation preferred over regular. Pack ones are moved to a free belt slot in town so the belt hotkey can drink them.", d.RejuvSpare, 0, 6, true),
		lootK("lowGoldBelow", "Low gold mode below", "gold", "Below this gold, also pick items worth selling.", d.LowGoldBelow, 0, 100000, false),
		lootK("minValuePerCell", "Min value per cell", "gold", "Sell value per cell an item needs to be picked in low-gold mode.", d.MinValuePerCell, 0, 5000, false),
		lootK("valuableMinGold", "Valuable: min value", "gold", "Unequipped items worth at least this are valuables (stash before dangerous trips).", d.ValuableMinGold, 100, 100000, false),
		lootK("valuableMinPrio", "Valuable: min rule prio", "prio", "Items whose pickit rule prio is at least this are valuables.", d.ValuableMinPrio, 1, 100, false),
		lootK("carryValuables", "Valuables carried out", "count", "Valuables allowed in the pack outside town (insurance: the rest stay in the stash).", d.CarryValuables, 0, 20, true),
		lootK("poorGoldBelow", "Poor mode below", "gold", "Below this gold every gold pile and junk weapon or armor worth selling is picked.", d.PoorGoldBelow, 0, 10000, false),
		lootK("poorMinSell", "Poor mode min sell value", "gold", "Estimated sell value a junk item needs to be picked in poor mode.", d.PoorMinSell, 0, 500, false),
		lootK("maxPerCall", "Pickups per call", "count", "Upper bound on pickups in one PickUp call.", d.MaxPerCall, 1, 100, true),
		lootK("memEnabled", "Loot memory", "0/1", "1: remember wanted drops beyond the pickup radius and walk back for them at quiet moments.", d.MemEnabled, 0, 1, true),
		lootK("memMinGold", "Loot memory: min gold", "gold", "Smallest remembered gold pile worth a walk-back at clvl 1; the bar grows by 10 percent per character level.", d.MemMinGold, 0, 5000, false),
		lootK("memMaxDist", "Loot memory: max distance", "subtiles", "Remembered drops farther away than this are not fetched.", d.MemMaxDist, 20, 400, true),
		lootK("memMaxTrips", "Loot memory: trips per area", "count", "Walk-back trips per visit of an area.", d.MemMaxTrips, 0, 30, true),
		lootK("goldPriority", "Gold priority", "0/1", "1: gold piles are fetched right below survival: mid-fight when safe, before the next roam leg, and before an area is left (walk-back also for small piles, no trip cap). 0: old behaviour.", d.GoldPriority, 0, 1, true),
		lootK("goldGrabDist", "Gold: mid-fight grab distance", "subtiles", "A pile this close is picked up during a fight when no hostile is near.", d.GoldGrabDist, 5, 40, true),
		lootK("goldSafeDist", "Gold: hostile-free distance", "subtiles", "A mid-fight grab needs every hostile at least this far from the hero.", d.GoldSafeDist, 2, 30, true),
		lootK("goldMaxDanger", "Gold: max pack danger", "level", "Highest pack danger (0 none, 1 champions or shamans, 2 elite, 3 deadly) at which a mid-fight grab is still made.", d.GoldMaxDanger, 0, 3, true),
		lootK("goldMinLifePct", "Gold: min life", "percent", "Below this life percent gold is ignored (survival comes first).", d.GoldMinLifePct, 0, 100, false),
		lootK("rulesEngine", "Loot rules engine stage", "stage", "0: today's pickit and tidy table decide. 1 (default): the loot rules engine (docs/lootrules.md, Starter preset = today's pickit written as rules) decides what to pick up from the ground, with today's strictness, minimum priority, per-cell and small-gold filters still applied on top. 2: ground and the tidy chore's stash and drop decisions. 3: plus the sell chore (the five sell decisions of docs/lootrules.md section 13: marks first, then the sell rules, then the ground rules as the pickit judges today). If the engine errors or panics, that one decision falls back to today's code and is logged once.", d.RulesEngine, 0, 3, false),
		lootK("rulesEngineLate", "Loot rules engine: tidy and sell stages", "stage", "[dark-launch] Stages 2 and 3 of loot.rulesEngine as their own knob (split 2026-12-08, docs/research/darklaunch-review-2026-12-08.md; stage 1 is the closed default of loot.rulesEngine). 0: the ground stage only. 1 (default since 0.1.9): also the tidy chore's stash and drop decisions (replay differential: 0 mismatches in 264,600 decisions). 2: also the sell chore, still dark. Needs loot.rulesEngine 1 or more; the higher of the two settings wins, so an old loot.rulesEngine 2 or 3 still works.", d.RulesEngineLate, 0, 2, false),
		lootK("goldRetries", "Gold: pickup retries", "count", "Failed pickups of one pile, over all calls, before it is given up.", d.GoldRetries, 1, 10, true),
		lootK("memCap", "Loot memory: size", "count", "Remembered drops kept at most; the lowest value is evicted.", d.MemCap, 4, 512, true),
	}...)
}

// PackStockRow is one row of the pack potion stock table: the extra healing and mana potions carried in the pack beyond
// the belt for a class code (data.CharClass.Code: "sor", "pal", ...) from MinLevel up. Rows are data; add a build's rows here.
type PackStockRow struct {
	Class    string
	MinLevel int
	Healing  int
	Mana     int
}

// PackStockRows holds the class rows. A row applies to the class when its MinLevel is the highest one at or under the
// character level. Values are U (no live evidence): a first cut from the SoloPlay ranges, Paladin heal-heavy, Sorceress
// mana-heavy (docs/probes/potpack-2026-12.md). A class with no row, or a level under the class's first row, gets the
// explicit default row, the PotionBuffer and PotionBufferMana knobs (4 and 2); nothing falls back to another class.
var PackStockRows = []PackStockRow{
	{"pal", 1, 4, 2}, {"pal", 8, 5, 3}, {"pal", 18, 6, 4},
	{"sor", 1, 4, 3}, {"sor", 8, 4, 5}, {"sor", 18, 5, 6},
}

// PackStock is the pack potion stock (healing, mana) for a class code and character level: the matching row of
// PackStockRows, else the default row (the two knobs). An empty class code is the default row.
func (t LootTuning) PackStock(class string, level int) (healing, mana int) {
	best := -1
	for i, r := range PackStockRows {
		if r.Class == class && class != "" && level >= r.MinLevel && (best < 0 || r.MinLevel > PackStockRows[best].MinLevel) {
			best = i
		}
	}
	if best < 0 {
		return t.PotionBuffer, t.PotionBufferMana
	}
	// A knob at 0 is the kill switch for that kind (tests, a player's setting): no pack stock whatever the row says.
	healing, mana = PackStockRows[best].Healing, PackStockRows[best].Mana
	if t.PotionBuffer == 0 {
		healing = 0
	}
	if t.PotionBufferMana == 0 {
		mana = 0
	}
	return healing, mana
}
