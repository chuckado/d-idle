package combat

import (
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/resource"
)

// Belt columns are 0..3, drunk with the keys "1".."4" (docs/plan/data/hotkeys.json). The front potion of a column
// is the one drunk; which row is the front is UNVERIFIED, so a column is described by its contents.
const beltCols = 4

// BeltColumn describes one belt column.
type BeltColumn struct {
	Kind  PotionKind // the kind of potion in the column (PotionNone when empty)
	Tier  int        // highest tier in the column
	Count int
	Mixed bool // more than one kind in the column
}

// Belt is the potion inventory, per column.
type Belt struct {
	Cols [beltCols]BeltColumn
}

// BeltOf reads the belt contents out of an inventory.
func BeltOf(inv *d2.Inventory, cat Catalog) Belt {
	var b Belt
	if inv == nil {
		return b
	}
	var front [beltCols]int
	for _, u := range inv.Container(d2.ContBelt) {
		c := cat.Item(u.Class)
		// box = row*4+column. Game.exe reports (column,row); d2d reports the box 0..15 in GX with GY 0 (F7, fork
		// put_in_belt/pick_up). One formula serves both; the column is box%4 and the lowest box of a column is its front.
		box := u.Item.GY*beltCols + u.Item.GX
		if c.Potion == PotionNone || box < 0 || box >= 4*beltCols {
			continue
		}
		col := box % beltCols
		bc := &b.Cols[col]
		if bc.Count > 0 && bc.Kind != c.Potion {
			bc.Mixed = true
		}
		if bc.Count == 0 || box < front[col] {
			// the hotkey drinks the lowest box of the column, so that is the tier the column offers (card beltgrade: the
			// best tier anywhere in the column made the bot trust a Light Healing that sat behind a Minor one)
			bc.Kind, front[col], bc.Tier = c.Potion, box, c.Tier
		}
		bc.Count++
	}
	return b
}

// BeltCapacity is the number of potion slots of the equipped belt (4 without one), 0 when the inventory or tables are
// unknown. The belt row of armor.txt indexes belts.txt (numboxes: sash 8, belt 12, ...).
func BeltCapacity(inv *d2.Inventory, db *data.DB) int {
	if inv == nil || db == nil {
		return 0
	}
	slots := 4
	if u := inv.Equipped(d2.BodyBelt); u != nil && u.Class >= 0 && u.Class < len(db.Items) {
		if b := db.BeltByIndex(db.Items[u.Class].BeltIndex); b != nil && b.Slots > 0 {
			slots = b.Slots
		}
	}
	// never fewer than the boxes in use (same floor as town/belt.Slots, docs/beltfix.md)
	for _, u := range inv.Container(d2.ContBelt) {
		if u.Item == nil {
			continue
		}
		if box := u.Item.GY*beltCols + u.Item.GX; box >= slots && box < 4*beltCols {
			slots = (box/beltCols + 1) * beltCols
		}
	}
	return slots
}

// Count returns the number of potions of a kind in the belt.
func (b Belt) Count(k PotionKind) int {
	n := 0
	for _, c := range b.Cols {
		if c.Kind == k {
			n += c.Count
		}
	}
	return n
}

// ColumnFor returns the belt column to drink a kind from: the highest tier when best is true (emergencies),
// the lowest otherwise (do not waste a super potion on a scratch).
func (b Belt) ColumnFor(k PotionKind, best bool) (int, bool) {
	idx := -1
	for i, c := range b.Cols {
		if c.Kind != k || c.Count == 0 {
			continue
		}
		if idx < 0 || (best && c.Tier > b.Cols[idx].Tier) || (!best && c.Tier < b.Cols[idx].Tier) {
			idx = i
		}
	}
	return idx, idx >= 0
}

// SafetyInput is everything Decide looks at; Fighter.Safety fills it from a snapshot.
type SafetyInput struct {
	InTown     bool
	Life, Max  int
	Mana, MMax int
	Diff       d2.Difficulty
	Belt       Belt
	InFight    bool // a hostile monster is close enough to matter
	HasPortal  bool // Town Portal scroll or tome in the inventory
	Crowd      int  // hostiles within 8 subtiles (crowd.go)
	CrowdFar   int  // hostiles within Tune.CrowdFarRadius subtiles (farCrowdDecide)
	Adjacent   int  // hostiles within 3 subtiles
	Walking    bool // the bot is on a travel or quest walk
	CanRetreat bool // a step away from the crowd exists
	HealReady  bool // healing potion cooldown elapsed
	ManaReady  bool
	RejuvReady bool
	CastGuard  resource.CastGuard // portal exposure test (resource/castguard.go); the zero value is the old count rule
	Arrival    bool               // a crowd stood at the arrival in an area with an arrival row (arrival.go): leave at once
	Staged     bool               // a boss staging portal is open (SetStaged): the retreat line is the escape, a potion comes before leaving the game
	Softcore   bool               // softcore reflex (card earnedreflex): potion, then portal, then accept the fight; leaving the game only with neither. False keeps the hardcore rule (leave at the chicken line)
	Quest      bool               // a player-started quest chunk runs: CrowdAbandonQuestN applies (SetQuestCrowd)
	Danger     Danger             // expected damage over the horizon (danger.go); read only when Tune.DangerScore is on and Known
	Tune       env.CombatTuning
}

// castBlocked reports whether a town portal cast is too exposed now, with the reason.
func (in SafetyInput) castBlocked() (bool, string) { return in.CastGuard.Blocked(in.Adjacent, in.Life) }

func pct(v, max int) int {
	if max <= 0 {
		return 0
	}
	return v * 100 / max
}

// Decide is the pure survival decision (docs/plan/leveling.md section 5, potions-belt.json thresholds).
//
//	life <= chicken%:    rejuvenation if one is ready, else leave the game (a healing potion does not save a
//	                     character that low; out of a fight a potion is fine)
//	life <  rejuv%:      rejuvenation
//	life <  drink%:      healing potion; with no potion at all open a town portal
//	mana <  mana%:       mana potion
//	hurt, out of a fight and few healing potions left: town portal (free healing, restock)
func Decide(in SafetyInput) SafetyAction {
	return meleeCastGuard(in, decideBase(in))
}

// meleeCastGuard replaces a town portal cast that is too exposed (cards fixportalmelee, portalguard). A hit does NOT
// interrupt the cast (V run, decomp28 Q5); the cast and the walk into the portal take game time during which the
// attackers keep hitting (soak 2 death: scroll spent, character died). Too exposed is resource.CastGuard: the count
// rule (resource.CastAdjacentMax adjacent) when a damage term is missing, else expected damage over the exposure. Order: drink
// if a potion is ready, else leave the game. A step
// away is not offered: melee monsters follow at walking speed and the hits continue (INFERRED, UNVERIFIED live).
// Only fights count; quiet town trips and every case below the adjacent count are untouched.
func meleeCastGuard(in SafetyInput, a SafetyAction) SafetyAction {
	if a != TownPortal || !in.InFight {
		return a
	}
	if in.Softcore {
		// death is inevitable (owner 2026-12-14): an exposed cast is still tried at the chicken line, and above it a ready
		// potion or the fight goes on instead of leaving the game; only neither potion nor portal leaves (softcoreReflex).
		if blocked, _ := in.castBlocked(); !blocked || pct(in.Life, in.Max) <= in.chickenLine() {
			return a
		}
		switch {
		case in.Belt.Count(PotionRejuv) > 0 && in.RejuvReady:
			return DrinkRejuv
		case in.Belt.Count(PotionHealing) > 0 && in.HealReady:
			return DrinkLife
		}
		return SafetyNone
	}
	if blocked, _ := in.castBlocked(); !blocked {
		return a
	}
	switch {
	case in.Belt.Count(PotionRejuv) > 0 && in.RejuvReady:
		return DrinkRejuv
	case in.Belt.Count(PotionHealing) > 0 && in.HealReady:
		return DrinkLife
	}
	return Chicken
}

func (in SafetyInput) chickenLine() int {
	if in.Diff == d2.Hell {
		return in.Tune.ChickenHellPct
	}
	return in.Tune.ChickenPct
}

// softcoreReflex is the softcore reply at or below the chicken line (owner decision 2026-12-14; the stalled heroes left
// 222 to 790 times a run and died 0 to 4 times, docs/probes/m4-act2-andariel-stall-2026-12-10.md): a ready potion, else a
// town portal (the existing return logic brings the hero back healed), else, with a potion on cooldown, the fight goes on;
// the game is left only with neither potion nor portal.
func softcoreReflex(in SafetyInput, rejuv, heal bool) SafetyAction {
	switch {
	case rejuv && in.RejuvReady:
		return DrinkRejuv
	case heal && in.HealReady:
		return DrinkLife
	case in.HasPortal && in.InFight:
		return TownPortal
	case rejuv || heal:
		return SafetyNone
	}
	return Chicken
}

func decideBase(in SafetyInput) SafetyAction {
	if in.InTown || in.Max <= 0 || in.Life <= 0 {
		return SafetyNone
	}
	if in.Arrival {
		switch {
		case in.HasPortal:
			return CrowdAbandon
		case in.CanRetreat:
			return CrowdRetreat
		}
	}
	t := in.Tune
	lp, mp := pct(in.Life, in.Max), pct(in.Mana, in.MMax)
	chicken := t.ChickenPct
	if in.Diff == d2.Hell {
		chicken = t.ChickenHellPct
	}
	rejuv := in.Belt.Count(PotionRejuv) > 0
	heal := in.Belt.Count(PotionHealing) > 0
	if lp <= chicken && in.Softcore {
		return softcoreReflex(in, rejuv, heal)
	}
	if lp <= chicken {
		switch {
		case rejuv && in.RejuvReady:
			return DrinkRejuv
		case !in.InFight && heal && in.HealReady:
			return DrinkLife
		case in.Staged && heal && in.HealReady:
			// A boss fight with its staging portal open (card bossbehaviour, V clips 2026-12-04: "chose chicken first" with 4
			// potions in the belt, then the hero died in the chicken loop): leaving the game is the last resort, so a ready
			// potion goes first; the chicken line (the encounter row's) fires when none is left or none is ready.
			return DrinkLife
		}
		return Chicken
	}
	// Portal first (card portalearly, docs/probes/deathsum-2026-12-16.md): the drink line is too late for a pack that takes
	// 15 to 30 life per s, so with a scroll a fight opens the portal below this line, above the chicken line. A staged
	// boss fight keeps its own retreat. An exposed cast (castBlocked) is not chosen here: the guard would turn it into
	// leaving the game above the chicken line when no potion is ready, so the old lines below decide instead.
	if t.PortalEarlyPct > 0 && in.InFight && !in.Staged && in.HasPortal && lp < t.PortalEarlyPct {
		if blocked, _ := in.castBlocked(); !blocked {
			return TownPortal
		}
	}
	if a, ok := dangerDecide(in, lp, heal, rejuv); ok {
		return a
	}
	if a, ok := crowdDecide(in, lp, heal, rejuv); ok {
		return a
	}
	if a, ok := farCrowdDecide(in, lp, heal, rejuv); ok {
		return a
	}
	if lp < t.DrinkRejuvPct && rejuv && in.RejuvReady {
		return DrinkRejuv
	}
	if lp < t.DrinkLifePct {
		switch {
		case !in.InFight && in.HasPortal && in.Belt.Count(PotionHealing) <= in.Tune.TownPotionMin:
			return TownPortal // hurt, quiet and short of potions: healing in town is free
		case heal && in.HealReady:
			return DrinkLife
		case rejuv && in.RejuvReady:
			return DrinkRejuv
		case !heal && !rejuv && in.HasPortal:
			return TownPortal
		}
	}
	if in.MMax > 0 && mp < t.DrinkManaPct && in.Belt.Count(PotionMana) > 0 && in.ManaReady {
		return DrinkMana
	}
	return SafetyNone
}

// ElSideHit is the expected life and mana a landed hit of the monster row costs the hero through its El side parts
// (poison, lightning, fire, cold, magic, life and mana drain) after the hero's resists. The row's type words come from
// the table, so no monster name or class is checked here. Poison is taken as direct damage (U: its damage over time
// totals the same points), and stamina drain costs neither pool.
func ElSideHit(m *data.Monster, p *d2.Player) (life, mana float64, err error) {
	rows, err := resource.ElSideRows(m)
	if err != nil {
		return 0, 0, err
	}
	res := map[string]int{}
	for _, r := range rows {
		res[r.Type] = elemResist(r.Type, p)
	}
	life, mana = resource.ElSideLoss(rows, res)
	return life, mana, nil
}
