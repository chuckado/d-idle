package env

// TownTuning holds the town knobs. Owner: the town agent; add fields, defaults and Knob entries here only.
// Percent knobs are 0..100; "Ms" knobs are milliseconds on the env Clock.
type TownTuning struct {
	// Healing and trip triggers.
	HealBelowLifePct  int // visit the healer when life is below this
	HealBelowManaPct  int // ... or mana is below this (0 disables the mana trigger)
	TripMinHPPotions  int // NeedsTrip: fewer healing potions than this in belt+pack
	TripMinMPPotions  int // NeedsTrip: fewer mana potions than this (only when the plan has a mana column)
	TripBeltColumnPct int // NeedsTrip: any planned belt column filled below this percent
	TripPackUsedPct   int // NeedsTrip: backpack cells used at or above this percent
	TripRepairPct     int // NeedsTrip: an equipped item below this durability percent
	// Restocking.
	BeltFillPct     int // refill each potion type up to this percent of its planned columns
	TPScrollTarget  int // town portal scrolls to hold when there is no tome
	TPTomeTarget    int // town portal scrolls to hold in a tome (the shop tops the tome up to this; capped at the tome size)
	LooseScrollKeep int // loose town portal / identify scrolls kept beside a tome of the same kind; the pickup rule stops at this many and the sell chore sells the surplus
	TPReserve       int // scrolls a poor character that carries its minimal healing kit still buys (g2e F2b; 1 = the old single scroll)
	TPMinGold       int // below this gold the first town portal scroll is not bought and its absence is no trip reason (0 = off): potions first
	TPTomeMinGold   int // buy a Tome of Town Portal when gold is at least this and none is owned
	IDScrollTarget  int // identify scrolls to hold when there is no tome
	MinGoldReserve  int // never spend below this on optional buys (scroll top-up, extra potions)
	KeyTarget       int // keys to hold (0 = do not buy)
	RepairBelowPct  int // repair when any equipped item is below this durability percent
	StashGoldBase   int // keep this much gold in the pack, plus StashGoldPerLvl per level, and deposit the rest
	StashGoldPerLvl int // see StashGoldBase
	BeltBuyLevel    int // buy the cheapest belt that adds potion slots from this clvl on (docs/sme/potion-policy.md); 0 = never
	SellJunk        int // 1: sell items the pickit says to sell, 0: only stash/keep
	// Poverty mode (Rebuy after a death).
	RebuyGearTier   int // 0 potions only, 1 + weapon and body armor, 2 + helm, boots, gloves, belt, 3 + shield
	RebuyPotionPct  int // share of the rebuy budget potions may use
	RebuyItemMaxPct int // one item may cost at most this percent of the rebuy budget
	// Interaction timing and retries.
	NPCStopDist           int // subtiles from the NPC at which the walk stops before clicking it
	NPCOpenTries          int // attempts to open an NPC dialog
	UITimeoutMs           int // wait for a panel flag after a click
	ClickSettleMs         int // pause after a UI click before the memory is re-read
	BeltUpgradeMax        int // belt potions a town visit swaps for a better pack grade of the same kind (0 = off, card beltgrade)
	MoveTries             int // attempts to move one item between grids (verified each time)
	DropTries             int // ground clicks DropCursor tries, each on a different cell next to the character, before it falls back to the pack
	CursorStuckMax        int // distinct pack spots ClearCursor tries, and failed pack clears in a row after which PickUp goes straight to the ground drop
	PortalClickFails      int // BackToField drops a town portal id after this many failed entries and uses a fresh portal, the waypoint or the walk (fixstaleportal)
	PortalSettle          int // ms to wait after arriving before using a portal again
	ChoreBudgetS          int // seconds one Chores call may take before it gives up
	SellMaxS              int // seconds the sell chore alone may take (it is capped, then the other chores go on)
	PortalReuseDist       int // ToTown uses an already open portal within this many subtiles instead of a scroll
	GreetingWaitS         int // after clicking an NPC, wait this long for its menu (first contact plays a speech of about 60 s)
	GreetingSkip          int // how a first-contact NPC greeting is skipped: 0 wait, 1 click the NPC again, 2 Esc then click, 3 click the NPC tile without hover (internal/town/skip.go)
	SpareKeep             int // spare potions (pickit tier C) and identify scrolls kept per item code when a full pack is sold down; the surplus is sold
	LeftBehindPackPct     int // pack fill (percent) from which left-behind valuables raise a trip; 80 = the old constant
	PovertyWalkMinItems   int // sellable items a poor hero wants before walking to town without a portal scroll; 4 = the old constant
	PovertyPortalMinItems int // the same with a portal scroll; 6 = the old constant
	MakeRoomMin           int // card stalls: valuables left for lack of room raise a trip below the 80 percent line when the pack holds something sellable, at most once per this many minutes after any trip (0 = off)
	FutileMinutes         int // a trip reason a visit left unfixed stays quiet this long, whatever the gold
	PotionsFirst          int // 1: kit potions before the first town portal scroll, which needs gold for the scroll plus TPScrollPotions potions (d2-sme order, D3); 0 = scroll first
	TPFirstLevel          int // PotionsFirst: extra floor, no first town portal scroll below this clvl (0 = none; the old rule was 4)
	TPScrollPotions       int // PotionsFirst: the first scroll needs gold for the scroll plus this many healing potions (SME: 2; 0 with TPFirstLevel 4 = the old rule)
	SellLowGems           int // 1: chipped and flawed gems are sold while no Horadric Cube is held (decision D4); 0 = keep them for the cube as before
	IdentifyTome          int // 1: the chore buys a Tome of Identify and keeps it topped up (default 0: buying is the player's errand)
	IdentifyTopUpBelow    int // refill the tome to full when it holds fewer scrolls than this
	IDScrollNeed          int // 1: buy identify scrolls only while an unidentified set, rare, unique or crafted item is in the pack; 0 = always up to IDScrollTarget
	WithdrawShop          int // 1: the withdraw chore also fires when the pack cannot pay the shopping list (scrolls, tome, potions) and takes out that list, never below the minimal kit; 0 = only the empty-belt rule
	BankFirst             int // 1: deposit the gold above the keep line (never below the minimal kit) before the shop; 0 = after it
	RepairLatch           int // 1: a repair that changed nothing is not retried until durability changed or gold grew by FutileGoldStep; 0 = retry every visit
	TripEmptyHPBelt       int // NeedsTrip: 1 = go to town when no healing potion (not Rejuvenation) is in belt or pack and the purse buys one (KitPotionGold); 0 = off
	TripMaxPerHour        int // [dark-launch] routine potion trips allowed per game hour (emergency trips, sell, pack and merc trips never counted); 0 = no cap
	BeltTrigger           int // [dark-launch] treatment: replace the potion-COUNT gates by the prior-art trip trigger (BeltTriggerMinLevel, BeltTriggerGold, a tome); 0 = off, today's gates
	TripMinSpend          int // goldfloor: a pure restock trip with a healing potion in the belt needs a planned purchase of at least this gold; a poor character (gold under the kit line, under 2 healing potions) buys no portal scroll (0 = off, old behaviour)
	MPCapEarly            int // goldfloor: mana potions bought per visit below MPCapLevel
	MPCapLevel            int // goldfloor: clvl below which MPCapEarly applies and a low mana belt raises no trip (0 = off, old behaviour)
	Plan                  int // town planner stage (docs/design/fable-review-2026-11-21): 0 off (default, old code), 1 shadow (log what the plan would buy, change nothing), 2 guards and shop read the plan, 3 purse, 4 sell and pickup, 5 route
	EquipKindFails        int // g2g E1: failed equips of one item kind (base class) into one slot, across games, before that kind is skipped until the character gains a level
	TidyEnabled           int // tidy: 1 = the Tidy chore stashes by the tidy policy and drops pure junk from a full pack (docs/tidy.md); 0 = off
	TidyMaxActions        int // tidy: most stash and drop actions of one pass (the safety valve)
	TidyMinPackPct        int // tidy: a pass runs only when the backpack is at least this full, or something is waiting for the stash
	MercReserve           int // 1: a dead merc's revive price is kept back from the optional shop buys (tome, spare scrolls, mana); healing potions and the first portal scroll still come first; 0 = off
	PotionSpendPct        int // a shop visit spends at most this share of its starting gold on potions beyond the kit floor (HPFirst healing, MPFirst mana), less the missing portal scroll; 0 = off
	FutileGoldStep        int // after a visit that could not fix a trip reason (cannot afford, not sold), NeedsTrip stays quiet about it until gold grew by this
}

func DefaultTownTuning() TownTuning {
	return TownTuning{
		HealBelowLifePct: 70, HealBelowManaPct: 30,
		TripMinHPPotions: 2, TripMinMPPotions: 1, TripBeltColumnPct: 50, TripPackUsedPct: 80, TripRepairPct: 20,
		BeltFillPct: 100, TPScrollTarget: 2, TPTomeTarget: 7, LooseScrollKeep: 2, TPReserve: 2, TPTomeMinGold: 450, IDScrollTarget: 2, MinGoldReserve: 100, KeyTarget: 0,
		RepairBelowPct: 30, StashGoldBase: 300, StashGoldPerLvl: 50, SellJunk: 1, BeltBuyLevel: 10,
		NPCStopDist: 4, NPCOpenTries: 3, UITimeoutMs: 2500, ClickSettleMs: 150, MoveTries: 3, BeltUpgradeMax: 8, DropTries: 6, CursorStuckMax: 3,
		RebuyGearTier: 1, RebuyPotionPct: 40, RebuyItemMaxPct: 60, PortalSettle: 4500, ChoreBudgetS: 150, SellMaxS: 60, FutileGoldStep: 100, TripMinSpend: 0, TripEmptyHPBelt: 1, BeltTrigger: 0, MPCapEarly: 0, MPCapLevel: 0, PotionSpendPct: 70, FutileMinutes: 10, MakeRoomMin: 5, LeftBehindPackPct: 80, PovertyWalkMinItems: 4, PovertyPortalMinItems: 6, SpareKeep: 4, GreetingWaitS: 90, GreetingSkip: 0, PortalReuseDist: 40, PortalClickFails: 2,
		PotionsFirst: 1, TPFirstLevel: 0, TPScrollPotions: 2, SellLowGems: 1, IDScrollNeed: 1, IdentifyTome: 0, IdentifyTopUpBelow: 10, BankFirst: 1, WithdrawShop: 1, RepairLatch: 1, EquipKindFails: 2,
		TidyEnabled: 1, TidyMaxActions: 12, TidyMinPackPct: 60, MercReserve: 1,
	}
}

func townK(key, label, unit, desc string, def, min, max int, higher bool) Knob {
	return Knob{Key: "town." + key, Label: label, Unit: unit, Desc: desc,
		Default: float64(def), Min: float64(min), Max: float64(max), HigherIsBetter: higher}
}

func townKnobs() []Knob {
	d := DefaultTownTuning()
	return []Knob{
		townK("healBelowLifePct", "Heal below life", "%", "Visit the healer in town when life is below this.", d.HealBelowLifePct, 10, 100, true),
		townK("healBelowManaPct", "Heal below mana", "%", "Visit the healer when mana is below this; 0 disables.", d.HealBelowManaPct, 0, 100, true),
		townK("tripMinHPPotions", "Trip: min healing potions", "count", "Go to town when fewer healing potions remain (belt and pack).", d.TripMinHPPotions, 0, 8, true),
		townK("tripMinMPPotions", "Trip: min mana potions", "count", "Go to town when fewer mana potions remain (only if the belt plan has a mana column).", d.TripMinMPPotions, 0, 8, true),
		townK("tripBeltColumnPct", "Trip: belt column fill", "%", "Go to town when a planned belt column is filled below this.", d.TripBeltColumnPct, 0, 100, true),
		townK("tripPackUsedPct", "Trip: pack full", "%", "Go to town when the backpack is this full.", d.TripPackUsedPct, 40, 100, false),
		townK("tripRepairPct", "Trip: durability", "%", "Go to town when an equipped item is below this durability.", d.TripRepairPct, 0, 60, true),
		townK("beltFillPct", "Belt fill target", "%", "Refill each potion type to this share of its planned columns.", d.BeltFillPct, 25, 100, true),
		townK("plan", "Town planner stage", "stage", "0 = old town code (default). 1 = shadow: every chores visit logs 'town plan (shadow)' with what the supply plan needs, has and would buy; no behaviour change. 2 = guards, chunk preconditions and the shop read the plan (belt plus pack counted; a guard blocks only on a line the plan cannot close). 3 = the purse is settled once per visit to the plan's spend plus the carry line. 4 = the sell chore never sells a pack potion the plan line needs (keeps max(target, min) belt plus pack, best tier first; the rest is surplus under pack pressure); pickup still reads the old buffer. 5 = route (the enabled chores run in the order of the cheapest walk under precedence rules, one stash stop; nav path cost when the navigator can price it, else straight line). Measured run records carry the stage.", d.Plan, 0, 5, false),
		townK("equipKindFails", "Equip: failures per kind", "count", "Failed equips of one item kind (base class) into one slot before that kind is skipped until the character gains a level. The memory is by kind, so a fresh game (new item ids) does not repeat the same refused swap (g2g E1: Cap to head failed in every game).", d.EquipKindFails, 1, 10, false),
		townK("tpScrollTarget", "Town portal scrolls", "count", "Scrolls to hold when no tome is owned.", d.TPScrollTarget, 1, 20, true),
		townK("tpTomeTarget", "Town portal scrolls in the tome", "count", "Scrolls the shop tops a Tome of Town Portal up to (was a fixed 5). Portal-first crowd retreats (profile safety block) burn one scroll per retreat, so a deeper tome keeps a long fight from running dry (barbsmelevers: one of eight Barbarian seeds ran out of scrolls). Capped at the tome size; the poor-purse rules still cut it.", d.TPTomeTarget, 1, 20, true),
		townK("looseScrollKeep", "Loose scrolls beside a tome", "count", "Town portal and identify scrolls kept loose in the pack while a tome of the same kind is owned. The pickup rule takes no more, and the sell chore sells the surplus (sandbox hero: 22 loose scrolls beside a tome of 10 filled the pack to 82%).", d.LooseScrollKeep, 0, 10, true),
		townK("tpReserve", "Scroll reserve (poor)", "count", "Town portal scrolls a poor character buys once it carries its minimal healing kit (a dive then does not start with the only scroll spent). 1 = one scroll, the old cap.", d.TPReserve, 1, 5, true),
		townK("tpMinGold", "TP scroll min gold", "gold", "Below this gold the first town portal scroll is not bought and a missing scroll is no trip reason, so a poor character puts its gold into potions first (XPGAP: 62% of the gold of a fresh d2d character went to scrolls). 0 = always buy at the scroll price.", d.TPMinGold, 0, 1000, false),
		townK("tpTomeMinGold", "TP tome min gold", "gold", "Buy a Tome of Town Portal when gold is at least this.", d.TPTomeMinGold, 0, 5000, false),
		townK("idScrollTarget", "Identify scrolls", "count", "Scrolls to hold when no tome is owned.", d.IDScrollTarget, 0, 20, true),
		townK("identifyTome", "Identify tome chore", "bool", "1 lets the town chore buy a Tome of Identify and fill it to 20 (before identify and sell, only from gold above the repair, kit and merc reserves; a logged reason when short). 0 (default) = the bot never buys it by itself; the watch UI Buy scrolls errand always works and ignores this knob.", d.IdentifyTome, 0, 1, true),
		townK("identifyTopUpBelow", "Identify tome top-up", "count", "With identifyTome on, refill the Tome of Identify to full when it holds fewer scrolls than this.", d.IdentifyTopUpBelow, 1, 20, true),
		townK("minGoldReserve", "Gold reserve", "gold", "Optional purchases never spend below this.", d.MinGoldReserve, 0, 10000, false),
		townK("keyTarget", "Keys", "count", "Keys to hold; 0 never buys keys.", d.KeyTarget, 0, 12, true),
		townK("repairBelowPct", "Repair below", "%", "Repair when any equipped item is below this durability.", d.RepairBelowPct, 0, 90, true),
		townK("stashGoldBase", "Gold kept in the pack", "gold", "Deposit inventory gold above this plus level times stashGoldPerLvl. Death takes ALL carried gold (LIVE G1 attempt 12: 1125 to 0), so keep little.", d.StashGoldBase, 0, 20000, false),
		townK("stashGoldPerLvl", "Deposit gold per level", "gold/lvl", "Deposit inventory gold above stashGoldBase plus level times this.", d.StashGoldPerLvl, 0, 20000, false),
		townK("beltBuyLevel", "Buy a belt from clvl", "clvl", "From this level on a town visit buys the cheapest belt with more potion slots than the worn one (after the potion kit, never below the gold reserve plus a minimal kit). 0 = never. docs/sme/potion-policy.md.", d.BeltBuyLevel, 0, 40, true),
		townK("sellJunk", "Sell junk", "bool", "1 sells items the pickit rates as sell; 0 keeps them.", d.SellJunk, 0, 1, true),
		townK("rebuyGearTier", "Rebuy gear tier", "tier", "After a death: 0 potions only, 1 weapon and body armor, 2 also helm/boots/gloves/belt, 3 also shield.", d.RebuyGearTier, 0, 3, true),
		townK("potionSpendPct", "Potion spend share", "%", "Share of a visit's starting gold potions beyond the kit floor may use (the rest stays for the portal scroll and the repair); 0 = off.", d.PotionSpendPct, 0, 100, true),
		townK("rebuyPotionPct", "Rebuy potion share", "%", "Share of the rebuy budget potions may use before gear.", d.RebuyPotionPct, 0, 100, true),
		townK("rebuyItemMaxPct", "Rebuy item cost cap", "%", "One rebuy item may cost at most this share of the budget.", d.RebuyItemMaxPct, 10, 100, true),
		townK("npcStopDist", "NPC stop distance", "subtiles", "Distance from an NPC at which the walk ends and the click starts.", d.NPCStopDist, 2, 10, false),
		townK("npcOpenTries", "NPC open attempts", "count", "Attempts to open an NPC dialog before the chore is skipped.", d.NPCOpenTries, 1, 6, true),
		townK("uiTimeoutMs", "Panel timeout", "ms", "Wait for a panel flag after a click.", d.UITimeoutMs, 800, 8000, true),
		townK("clickSettleMs", "UI click settle", "ms", "Pause after a UI click before memory is re-read.", d.ClickSettleMs, 40, 800, false),
		townK("dropTries", "Cursor drop attempts", "count", "Ground clicks tried, each on another cell beside the character, to drop a held item (then a free pack cell, then the failsafe).", d.DropTries, 1, 8, true),
		townK("cursorStuckMax", "Cursor stuck limit", "count", "Pack spots tried to put a held item away (a refused spot is skipped); after this many failed clears in a row loot drops the item on the ground without trying the pack.", d.CursorStuckMax, 1, 8, true),
		townK("beltUpgradeMax", "Belt grade swaps", "count", "Most belt potions one town visit swaps for a better grade of the same kind from the pack (Minor Healing out, Light Healing in; best grade the plan band allows). 0 = off.", d.BeltUpgradeMax, 0, 16, true),
		townK("moveTries", "Item move attempts", "count", "Attempts to move one item between grids (each verified in memory).", d.MoveTries, 1, 6, true),
		townK("portalSettle", "Portal settle", "ms", "Wait after arriving in an area before using a portal.", d.PortalSettle, 1000, 8000, false),
		townK("portalReuseDist", "Open portal reuse range", "subtiles", "ToTown walks into an open portal this close instead of reading a scroll.", d.PortalReuseDist, 0, 100, true),
		townK("portalClickFails", "Stale portal click limit", "count", "BackToField drops a town portal id after this many failed entries (click without level change) and falls back to a fresh portal, then the waypoint, then the walk.", d.PortalClickFails, 1, 6, false),
		townK("greetingWaitS", "NPC greeting wait", "s", "Wait for an NPC menu after a click (first contact plays a long speech).", d.GreetingWaitS, 0, 180, false),
		townK("greetingSkip", "NPC greeting skip", "mode", "How the first-contact greeting is skipped when the menu is not open 1 s after the click: 0 wait it out (greetingWaitS), 1 click the NPC again, 2 Esc then click again, 3 left click on the NPC tile without hover. docs/npc-skip.md.", d.GreetingSkip, 0, 3, false),
		townK("futileGoldStep", "Futile trip back-off", "gold", "After a town visit could not fix a trip reason, do not ask again until gold grew by this.", d.FutileGoldStep, 0, 5000, false),
		townK("makeRoomMin", "Make room: trip interval", "min", "Valuables left on the ground for lack of room raise a town trip below the 80 percent pack line when the pack holds something sellable, but not sooner than this after the last trip. 0 keeps only the 80 percent line.", d.MakeRoomMin, 0, 60, false),
		townK("leftBehindPackPct", "Left-behind trip: pack full", "%", "Valuables left on the ground raise a town trip once the pack is at least this full (town.makeRoomMin can raise it earlier when something is sellable). H10 in docs/research/gates-hardcoded-2026-12-08.md. Prior art: none; the old constant 80.", d.LeftBehindPackPct, 0, 100, false),
		townK("povertyWalkMinItems", "Poverty sell: items on foot", "items", "A poor hero without a portal scroll walks to town to sell junk only with this many sellable items (resource.povertySellMin can only raise it). H09. Prior art: none: SoloLeveling and SoloPlay trip on an empty belt, not on junk; the old constant 4.", d.PovertyWalkMinItems, 1, 16, false),
		townK("povertyPortalMinItems", "Poverty sell: items with portal", "items", "The same with a town portal scroll, which the trip burns (100 gold): fewer items lose money (D2DECON, V). H09. Prior art: none; the old constant 6.", d.PovertyPortalMinItems, 1, 20, false),
		townK("futileMinutes", "Futile trip quiet time", "min", "A trip reason a visit left unfixed is not raised again for this long.", d.FutileMinutes, 0, 120, false),
		townK("tidyEnabled", "Tidy: on", "0/1", "1: the Tidy chore stashes by the tidy policy table and drops pure junk from a full pack; it never touches equipment or marked items (docs/tidy.md).", d.TidyEnabled, 0, 1, false),
		townK("tidyMaxActions", "Tidy: actions per pass", "count", "Most stash and drop actions of one tidy pass (safety valve).", d.TidyMaxActions, 1, 40, false),
		townK("tidyMinPackPct", "Tidy: pack full", "%", "A tidy pass drops junk only when the backpack is at least this full.", d.TidyMinPackPct, 20, 100, false),
		townK("mercReserve", "Keep the merc revive gold", "0/1", "1: while the merc is dead the shop keeps its revive price back from the tome, spare town portal scrolls and mana potions (hero14: 950 gold went to a tome and scrolls, then 600 for the revive was missing). Healing potions and the first portal scroll still come first. 0 = off.", d.MercReserve, 0, 1, true),
		townK("spareKeep", "Spare supplies kept", "count", "A full pack sells spare potions and identify scrolls beyond this many per kind (they fill the pack but are never belted).", d.SpareKeep, 0, 30, true),
		townK("sellMaxS", "Sell chore cap", "s", "Time the sell chore alone may take before it is cut off.", d.SellMaxS, 15, 300, true),
		townK("potionsFirst", "Potions before first scroll", "bool", "1 buys the kit potions before the first town portal scroll, which then needs gold for the scroll plus tpScrollPotions potions (d2-sme order, decision D3). 0 = scroll first (old).", d.PotionsFirst, 0, 1, true),
		townK("sellLowGems", "Sell chipped and flawed gems", "bool", "1 sells chipped and flawed gems until the Horadric Cube is in the pack or stash (decision D4, SME: the Cube recipe comes in Act 2); better gems, runes and charms stay. 0 keeps them (the player cubes by hand; the bot cube chore is retired).", d.SellLowGems, 0, 1, true),
		townK("tpFirstLevel", "First scroll from clvl", "clvl", "potionsFirst: extra floor, no first town portal scroll below this level. 0 = none (default, the SME gold rule decides); 4 with tpScrollPotions 0 restores the old BASICSFIX rule.", d.TPFirstLevel, 0, 30, false),
		townK("tpScrollPotions", "Potions kept for the first scroll", "potions", "potionsFirst: the first town portal scroll is bought only when the gold left after the kit potions covers the scroll plus this many healing potions (d2-sme order, decision D3). 0 = no gold margin.", d.TPScrollPotions, 0, 10, false),
		townK("idScrollNeed", "Identify scroll only if valuable", "bool", "1 buys identify scrolls only while an unidentified set, rare, unique or crafted item is in the pack; 0 = always idScrollTarget (old).", d.IDScrollNeed, 0, 1, true),
		townK("withdrawShop", "Withdraw for the shop", "bool", "1 takes gold out of the stash up to the shopping list (portal scrolls, tome, potions) when the pack cannot pay it; 0 = only when no healing potion is carried.", d.WithdrawShop, 0, 1, true),
		townK("bankFirst", "Bank before shop", "bool", "1 deposits gold above the keep line (never below the minimal kit) before the shop; 0 = the shop spends first (old).", d.BankFirst, 0, 1, true),
		townK("repairLatch", "Failed repair latch", "bool", "1 retries a repair that changed nothing only after durability changed or gold grew by futileGoldStep; 0 = every visit (old).", d.RepairLatch, 0, 1, true),
		townK("tripMaxPerHour", "Routine potion trips per game hour", "trips", "[dark-launch] N above 0: at most N routine potion trips (a restock with no sell, stash or identify chore, not an emergency) start in one game hour; later ones wait until the hour has room (log: town trip held, reason cap). Emergency trips (no healing potion), free heals and every other trip kind are never held. Baseline earned runs made 420 to 480 trips each (card andlog); 0 = no cap (card andfix P2, docs/research/andariel-retreat-loop-diagnosis-2026-12-14.md).", d.TripMaxPerHour, 0, 120, false),
		townK("beltTrigger", "Potion trip trigger instead of count gates", "on/off", "[dark-launch] Treatment, off by default (gates synthesis 2026-12-08, item 4). 1 = the prior art's trigger replaces the potion-COUNT gates: the hero goes to town when no healing potion is left in the belt and pack, from clvl 3, with more than 500 gold and a town portal tome; the count rules (trip below N potions, belt column fill, road and tower kit counts, kit floor tiers, road kit portal charges, kit band minimum) stop holding or rerouting the hero. 0 = today's count gates.", d.BeltTrigger, 0, 1, true),
		townK("tripEmptyHPBelt", "Trip: empty healing belt", "on/off", "Go to town when the belt and pack hold no healing potion (Rejuvenation does not count, as in the BELT gate) and the gold buys one. 0 = off.", d.TripEmptyHPBelt, 0, 1, true),
		townK("tripMinSpend", "Trip floor: min purchase", "gold", "A pure restock trip (healing potions below the resupply line, mana, belt columns, portal scroll) with a healing potion still in the belt starts only when the planned purchase is worth this much; a character with gold under the kit line and under 2 healing potions also buys no portal scroll (potions first). docs/goldfloor.md: 83% of NAVSOAK trips bought under 30 gold. 0 = off (old), the default: levers A and B are off after the failed A/B of 2026-10-31.", d.TripMinSpend, 0, 500, false),
		townK("mpCapEarly", "Early mana potions per visit", "count", "Mana potions one visit buys below mpCapLevel; only used while mpCapLevel > 0, so set mpCapEarly 1 together with mpCapLevel 10 for the goldfloor lever (OFF by default after the failed A/B, docs/goldfloor.md finding 3: mana was 74 to 305 gold/h at clvl 1-10).", d.MPCapEarly, 0, 8, true),
		townK("mpCapLevel", "Early mana cap below clvl", "clvl", "Below this level mpCapEarly caps the mana purchase and a low mana belt raises no town trip. 0 = off (old).", d.MPCapLevel, 0, 40, false),
		townK("choreBudgetS", "Chore budget", "s", "Time one Chores call may take before it gives up.", d.ChoreBudgetS, 30, 600, true),
	}
}

// The prior-art trip trigger (SoloLeveling, adopted over SoloPlay's 1000 gold and clvl above 2 where they differ):
// docs/research/priorart-sololeveling-gates-2026-12-08.md rule 5. Used only with town.beltTrigger 1.
const (
	BeltTriggerMinLevel = 3
	BeltTriggerGold     = 500 // the purse must be above this
)

// BeltTriggerReady reports whether the hero may be sent to town for an empty potion belt: clvl 3 or more, more than
// 500 gold and a portal tome (the trigger's three conditions).
func BeltTriggerReady(level, gold int, hasTome bool) bool {
	return level >= BeltTriggerMinLevel && gold > BeltTriggerGold && hasTome
}
