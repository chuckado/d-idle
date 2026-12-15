package town

import (
	"context"
	"d2lod-bot/internal/gclock"
	"errors"
	"fmt"
	"slices"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/gear"
	"d2lod-bot/internal/ladder"
	"d2lod-bot/internal/loot"
	"d2lod-bot/internal/repair"
	"d2lod-bot/internal/resource"
	"d2lod-bot/internal/town/belt"
	"d2lod-bot/internal/town/panel"
)

// tripReason is one thing that makes a town trip advisable. gold marks reasons a visit can only fix by spending.
type tripReason struct {
	why  string
	key  string // stable across visits (the text carries percentages)
	gold bool
}

// futileMark remembers when and with how much gold a visit left a reason unfixed.
type futileMark struct {
	gold int
	at   time.Time
}

// NeedsTrip says whether the bot should go to town now, and why. Pure: reads only the snapshot and the memory of
// visits that could not fix a reason. Reasons that cost gold are not raised when the character cannot afford the
// cheapest potion; a reason a visit left unfixed stays quiet for FutileMinutes and, if it costs gold, until gold has
// grown by FutileGoldStep.
func (t *Town) NeedsTrip(s *d2.Snapshot) (bool, string) {
	for _, r := range t.tripReasons(s) {
		if r.gold && s.Player.Gold < t.e.Tune.Resource.TripMinGold {
			continue
		}
		if t.isFutile(r, s.Player.Gold) {
			continue
		}
		if r.key == "tsc" && t.e.Clock.Now().Before(t.tscQuietUntil) {
			continue
		}
		return true, r.why
	}
	return false, ""
}

func (t *Town) isFutile(r tripReason, gold int) bool {
	m, seen := t.futile[r.key]
	if !seen {
		return false
	}
	if t.e.Clock.Now().Sub(m.at) < time.Duration(t.tune().FutileMinutes)*time.Minute {
		return true
	}
	return r.gold && gold < m.gold+t.tune().FutileGoldStep
}

// tripReasons lists every current reason, most urgent first.
func (t *Town) tripReasons(s *d2.Snapshot) []tripReason {
	if s == nil || s.Player == nil || s.Inventory == nil {
		return nil
	}
	tn := t.tune()
	p, inv := s.Player, s.Inventory
	band := t.plan(p)
	st := belt.Read(t.e.Data, inv)
	var out []tripReason
	add := func(gold bool, key, f string, a ...any) {
		out = append(out, tripReason{fmt.Sprintf(f, a...), key, gold})
	}
	bt := tn.BeltTrigger > 0 // treatment: the count trips below give way to the empty-belt trigger
	if !bt && band.Capacity(belt.HP, st.Slots) > 0 && st.Count[belt.HP]+belt.PackCount(t.e.Data, inv, belt.HP) < tn.TripMinHPPotions {
		add(true, "hp", "low on healing potions")
	}
	// Gate 2 g2b: 3 mana columns plus one Rejuvenation counted as a kit while no healing potion was left (BELT gate).
	if tn.TripEmptyHPBelt > 0 && band.Capacity(belt.HP, st.Slots) > 0 && st.Count[belt.HP]+belt.PackCount(t.e.Data, inv, belt.HP) == 0 {
		if bt {
			if _, tome := t.scrollCount(s, "tsc", "tbk"); env.BeltTriggerReady(p.Level, p.Gold, tome) {
				add(false, "emptyhp", "belt has no healing potion, gold %d", p.Gold)
			}
		} else if price := t.e.Tune.Resource.KitPotionGold; p.Gold >= price {
			add(false, "emptyhp", "belt has no healing potion, gold %d", p.Gold)
		} else if !t.emptyHPLogged {
			t.emptyHPLogged = true
			t.e.Log.Info("town: belt has no healing potion, gold buys none", "gold", p.Gold, "price", price)
		}
	} else {
		t.emptyHPLogged = false
	}
	mpTrips := !t.mpCapped(p) // goldfloor: below MPCapLevel mana potions never raise a trip
	// A caster that has reached the kit gate level wants the first mana potions (MPFirst, the route kit's two) in the belt,
	// not just one; the trip needs the gold of one potion, or it could not fix anything (TASK-A).
	minMP := tn.TripMinMPPotions
	if resource.ManaNeedFor(p.Class, t.build) >= 2 && p.Level >= t.e.Tune.Resource.KitGateLevel && p.Gold >= mpPriceEstimate {
		minMP = max(minMP, t.e.Tune.Resource.MPFirst)
	}
	if mpTrips && band.Capacity(belt.MP, st.Slots) > 0 && minMP > 0 && st.Count[belt.MP]+belt.PackCount(t.e.Data, inv, belt.MP) < minMP {
		add(true, "mp", "low on mana potions")
	}
	for _, k := range []belt.Kind{belt.HP, belt.MP} {
		if bt && k == belt.HP {
			continue
		}
		if (mpTrips || k != belt.MP) && band.Capacity(k, st.Slots) > 0 && band.FillPct(st, k) < tn.TripBeltColumnPct && belt.PackCount(t.e.Data, inv, k) == 0 {
			add(true, "belt"+k.String(), "%s belt columns below %d%%", k, tn.TripBeltColumnPct)
		}
	}
	if t.wantsBow(s) {
		add(false, "bow", "bow-path Amazon without a bow and gold for one")
	}
	if t.needWeaponFound(s) {
		add(false, "wear", "found weapon to wear")
	}
	if n, _ := t.scrollCount(s, "tsc", "tbk"); n == 0 && !t.tpTooPoor(s) && t.tpAllowed(s) {
		add(true, "tsc", "no town portal scroll")
	}
	if e, ok := t.gearOf(s); ok && e.Launcher() && len(gear.Restock(e)) > 0 {
		add(true, "ammo", "ammo low")
	}
	if lay, err := t.layout(s); err == nil {
		if pct := t.h.Occupancy(inv, d2.ContInventory, lay.Inventory).UsedPct(); pct >= tn.TripPackUsedPct {
			add(false, "pack", "pack %d%% full", pct)
		}
	}
	if pct, ok := t.lowestDurability(s); ok && pct < tn.TripRepairPct && t.repairTripAllowed(s) {
		add(true, "durability", "equipment at %d%% durability", pct)
	}
	return out
}

// lowestDurability scans equipped items.
func (t *Town) lowestDurability(s *d2.Snapshot) (int, bool) {
	low, any := 101, false
	for _, u := range s.Inventory.Container(d2.ContEquipment) {
		if pct, ok := t.durabilityPct(u); ok {
			if was, bad := t.unrepairable[u.ID]; bad {
				if was[0] != pct {
					delete(t.unrepairable, u.ID)
				} else if was[1] >= unrepairableAfter {
					continue // the smith left it at this level twice: it is not what the repair trips are for
				}
			}
			any = true
			if pct < low {
				low = pct
			}
		}
	}
	return low, any
}

func (t *Town) needHeal(s *d2.Snapshot) bool {
	p := s.Player
	if p.LifePct() < t.tune().HealBelowLifePct {
		return true
	}
	if m := t.tune().HealBelowManaPct; m > 0 && p.MaxMana > 0 && p.Mana*100/p.MaxMana < m {
		return true
	}
	return false
}

func (t *Town) needIdentify(s *d2.Snapshot) []d2.Unit {
	var out []d2.Unit
	for _, u := range s.Inventory.Container(d2.ContInventory) {
		if u.Item.Identified() {
			continue
		}
		if v := t.judge.EvaluateUnit(u); v.NeedID {
			out = append(out, u)
		}
	}
	return out
}

func (t *Town) needPotions(s *d2.Snapshot) bool {
	return len(t.potionsWanted(s)) > 0
}

// potionsWanted is the belt plan's shortfall after counting the potions the pack holds (a belt fill that failed or has
// not run yet must not make the shop buy what is already carried).
func (t *Town) potionsWanted(s *d2.Snapshot) map[belt.Kind]int {
	band := t.plan(s.Player)
	bs := belt.Read(t.e.Data, s.Inventory)
	want := band.Want(bs, t.tune().BeltFillPct)
	for k, n := range want {
		if n -= belt.PackCount(t.e.Data, s.Inventory, k); n > 0 {
			want[k] = n
		} else {
			delete(want, k)
		}
	}
	t.ensureHealing(s, band, bs, want)
	t.ensureKitHealing(s, band, want)
	t.ensureKitMana(s, band, want)
	return want
}

// ensureKitHealing tops the healing want up to the visit's kit minimum (ChorePlan.KitHealing, the task chores pass
// resource.kitMinHP):
// the belt plan may reserve fewer healing columns than the guard counts (a 4 slot belt with a mana column holds 3), and
// the pack counts for the guard, so the rest is bought into the pack. Without it the guard refused the quest road at
// 3 healing potions while the shop saw nothing to buy (Proving Ground act1more, act1.tools.malus).
func (t *Town) ensureKitHealing(s *d2.Snapshot, band belt.Band, want map[belt.Kind]int) {
	if t.kitHealing <= 0 || band.Capacity(belt.HP, belt.Columns) == 0 {
		return
	}
	if short := t.kitHealing - t.healingCarried(s) - want[belt.HP]; short > 0 {
		want[belt.HP] += short
	}
}

// ensureKitMana is ensureKitHealing for mana (town.plan >= 2): the guard counts belt and pack, the belt plan may hold
// one mana column, so the rest of the minimum is bought into the pack.
func (t *Town) ensureKitMana(s *d2.Snapshot, band belt.Band, want map[belt.Kind]int) {
	if t.kitMana <= 0 || band.Capacity(belt.MP, belt.Columns) == 0 {
		return
	}
	have := belt.Read(t.e.Data, s.Inventory).Count[belt.MP] + belt.PackCount(t.e.Data, s.Inventory, belt.MP)
	if short := t.kitMana - have - want[belt.MP]; short > 0 {
		want[belt.MP] += short
	}
}

func (t *Town) needScrolls(s *d2.Snapshot) bool {
	if n, hasTome := t.scrollCount(s, "tsc", "tbk"); n < t.tune().TPScrollTarget || !hasTome && s.Player.Gold >= t.tune().TPTomeMinGold {
		return true
	}
	if t.tune().KeyTarget > 0 && t.keyCount(s) < t.tune().KeyTarget {
		return true
	}
	if t.tune().IdentifyTome != 0 && t.tune().IDScrollTarget > 0 && t.idScrollWanted(s) {
		if n, _ := t.scrollCount(s, "isc", "ibk"); n < t.tune().IDScrollTarget {
			return true
		}
	}
	return false
}

func (t *Town) needRepair(s *d2.Snapshot) bool {
	pct, ok := t.lowestDurability(s)
	if g := t.repairGate; g != nil {
		permit, requested := g.Permit(t.repairFacts(s))
		if !ok || !permit || pct >= 100 || t.repairLatched(s, pct) {
			return false
		}
		if est := t.repairEstimate(s); s.Player.Gold < est {
			if requested && t.repairStashGap(s, est) > 0 && s.Player.Gold+s.Player.StashGold >= est {
				return true // the stash pays the rest: repair() withdraws it first
			}
			if requested {
				g.Short(est-s.Player.Gold, est)
				t.e.Log.Info("repair requested but gold is short", "gold", s.Player.Gold, "estimate", est)
			}
			return false
		}
		return true
	}
	return ok && t.repairDue(s, pct) && !t.repairLatched(s, pct) && s.Player.Gold >= t.repairEstimate(s)
}

// goldNeeder is the optional part of the repair gate that knows how much gold a repair wants for an estimate (the
// estimate is a lower bound: estimate x the margin of modes.json).
type goldNeeder interface{ NeedGold(estimate int) int }

// repairStashGap is the gold to take out of the stash for a requested repair: up to the gate's need (the estimate x the
// margin, else the estimate), never more than the stash holds. 0 when nothing is to be moved or the input cannot move gold.
func (t *Town) repairStashGap(s *d2.Snapshot, est int) int {
	if _, can := t.e.In.(goldMover); !can || t.repairGate == nil || s.Player.StashGold <= 0 {
		return 0
	}
	need := est
	if g, ok := t.repairGate.(goldNeeder); ok {
		need = max(g.NeedGold(est), est)
	}
	return min(max(need-s.Player.Gold, 0), s.Player.StashGold)
}

// repairTripAllowed: without a gate the durability trip is as before; with one, a repair trip is made only for a mode
// (never for a one-off "Repair now", which waits for the next visit: user decision 2026-11-09).
func (t *Town) repairTripAllowed(s *d2.Snapshot) bool {
	if t.repairGate == nil {
		return true
	}
	permit, requested := t.repairGate.Permit(t.repairFacts(s))
	return permit && !requested
}

// repairFacts reads the worn items for the repair gate: anything below full durability, anything at zero.
func (t *Town) repairFacts(s *d2.Snapshot) repair.Facts {
	f := repair.Facts{Now: t.e.Clock.Now(), Lowest: 100}
	for _, u := range s.Inventory.Container(d2.ContEquipment) {
		if dur, mx, ok := t.Durability(u); ok {
			f.Lowest = min(f.Lowest, dur*100/mx)
			f.Damaged = f.Damaged || dur < mx
			f.Broken = f.Broken || dur <= 0
		}
	}
	return f
}

// Durability is the current and maximum durability of an item; ok false when it has none or it cannot be read.
func (t *Town) Durability(u d2.Unit) (dur, mx int, ok bool) {
	st, err := t.unitStats(u.Addr)
	if err != nil || !st.Has(statMaxDurability) || st.Get(statMaxDurability) <= 0 {
		return 0, 0, false
	}
	return int(st.Get(statDurability)), int(st.Get(statMaxDurability)), true
}

// ItemName is the display name of an item (the repair readings use it).
func (t *Town) ItemName(u d2.Unit) string { return t.nameOf(u) }

// RepairEstimate is repairEstimate for a snapshot (the watch screen's cost line; a lower bound, see repairEstimate).
func (t *Town) RepairEstimate(s *d2.Snapshot) int { return t.repairEstimate(s) }

// RepairDue is the legacy durability test: below the town.repairBelowPct knob.
func RepairDue(pct, below int) bool { return pct < below }

// repairDue is point t1.repair (docs/t0-slice.md): the knob test is the answer until the ladder (when on) learns a rule.
func (t *Town) repairDue(s *d2.Snapshot, pct int) bool {
	legacy := RepairDue(pct, t.tune().RepairBelowPct)
	if l := ladder.Active(); l != nil {
		v, err := l.RepairWanted(ladder.HeroFrom(s.Player), pct, legacy)
		if err == nil {
			return v
		}
		l.Fault(err)
	}
	return legacy
}

// repairEstimate is what Repair All charges for the worn items, by game.exe's formula (VERIFIED, docs/research/
// price-trace.md): cost x (max - dur) / max / 8 at every smith, armor cost scaled by defence / max defence;
// unidentified and ethereal items are not repaired; undamaged ones are skipped. Stat costs of magic items, sockets and
// charges are not modelled, so for those it stays a lower bound: low enough that a character who can pay is never
// turned away, at least 1 gold when anything is damaged (gold 0 opens no smith: drill D3.r0).
func (t *Town) repairEstimate(s *d2.Snapshot) int {
	sum, damaged := 0, false
	for _, u := range s.Inventory.Container(d2.ContEquipment) {
		pct, ok := t.durabilityPct(u)
		if !ok || pct >= 100 || u.Item == nil {
			continue
		}
		damaged = true
		b := t.base(u)
		st, err := t.unitStats(u.Addr)
		if b == nil || err != nil {
			continue
		}
		f := data.PriceFacts{Identified: u.Item.Identified(), Ethereal: u.Item.Ethereal(),
			Low: u.Item.Quality == d2.QualityLow, Dur: int(st.Get(statDurability)), MaxDur: int(st.Get(statMaxDurability))}
		if st.Has(statDefence) {
			f.Defence = int(st.Get(statDefence))
		}
		sum += b.RepairPrice(f)
	}
	if damaged {
		return max(sum, 1)
	}
	return 0
}

// vendorStep names the chores that work inside a vendor's trade window. One window serves consecutive chores of the
// same NPC; any other chore closes it first.
var vendorStep = map[string]bool{"sell": true, "ammo": true, "shop": true, "idtome": true, "beltbuy": true, "repair": true}

// Chores runs the town chores in the order: identify, equip, sell, ammo, belt, repair (all at the repair vendor,
// one visit), belt fill, potions and scrolls (the shop NPC, who also heals on opening: one visit), heal, stash, gold.
// Each step has a need check and its failure does not stop the later steps. Only "not in town", "not in
// game" and context errors abort. Every panel is closed at the end.
func (t *Town) Chores(ctx context.Context, plan ChorePlan) (rep ChoreReport, _ error) {
	rep = ChoreReport{Bought: map[string]int{}}
	t.withdrew = false
	t.reserveGold, t.kitHealing, t.kitMana = 0, plan.KitHealing, plan.KitMana
	if t.tune().MercReserve != 0 {
		t.reserveGold = plan.ReserveGold
	}
	s, err := t.current()
	if err != nil {
		return rep, err
	}
	t.purseSpend, t.visitProfile = 0, plan.Profile
	t.excursion.Store(&plan.Profile)
	defer func() { t.purseSpend, t.visitProfile = 0, "" }()
	if t.PlanStage() >= 3 {
		if pl, perr := t.planOf(s, plan); perr != nil {
			t.e.Log.Warn("town plan (purse): " + perr.Error())
		} else {
			t.purseSpend = pl.Spent
			t.e.Log.Info(fmt.Sprintf("town plan: purse keep=%d spend=%d purse=%d stash=%d verdict=%s", t.goldKeep(s.Player.Level), pl.Spent, s.Player.Gold, s.Player.StashGold, pl.Verdict) + t.planLineTail(s, pl))
		}
	}
	a := ActOfLevel(s.Player.Area)
	if a == nil {
		return rep, ErrNotInTown
	}
	rep.GoldBefore = s.Player.Gold
	t.logPlanShadow(s, plan)
	wasEmpty := t.portalEmpty
	lowAtStart := plan.Heal && t.needHeal(s)
	// the healer's window refills mana too: remember that this visit started with a pool the heal will fill
	t.manaHealDue = lowAtStart && s.Player.Mana < s.Player.MaxMana
	deadline := t.e.Clock.Now().Add(time.Duration(t.tune().ChoreBudgetS) * time.Second)
	t.choreDeadline, t.budgetLogged, t.idTomeLogged = deadline, false, false
	defer func() { t.choreDeadline = time.Time{} }()
	defer func() {
		if s, err := t.current(); err == nil {
			rep.GoldAfter = s.Player.Gold
		}
	}()
	if err := t.h.CloseAll(ctx); err != nil {
		return rep, err
	}

	delta := map[string]int{} // gold change per chore that ran, for the town budget line
	// step runs one chore if its need check says so (or Force).
	step := func(name string, enabled bool, need func(*d2.Snapshot) bool, run func() error) error {
		if !enabled {
			if name == "identify" || name == "sell" {
				rep.add(name, false, "not planned for this visit", nil)
			}
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		cur, err := t.current()
		if err != nil {
			return err
		}
		if !cur.Player.InTown() { // verified before every chore: a trip outside town ends here, the caller walks home
			t.e.Log.Warn("town chores abort: not in town", "chore", name, "area", cur.Player.Area)
			return fmt.Errorf("%w: before %s, area %d", ErrNotInTown, name, cur.Player.Area)
		}
		// the player's repair policy is not overridden by a Force plan
		force := plan.Force && !(name == "repair" && t.repairGate != nil)
		if !force && !need(cur) {
			rep.add(name, false, t.skipWhy(name, cur), nil)
			return nil
		}
		if !t.e.Clock.Now().Before(deadline) {
			rep.add(name, false, "chore budget exhausted", fmt.Errorf("town: chore budget exhausted before %s", name))
			return nil
		}
		if !vendorStep[name] && cur.UI.Open(d2.UIShop) {
			if err := t.h.CloseAll(ctx); err != nil {
				return err
			}
		}
		g0 := cur.Player.Gold
		err = run()
		if ce := ctx.Err(); ce != nil {
			return ce
		}
		if after, aerr := t.current(); aerr == nil && after.Player.Gold != g0 {
			delta[name] += after.Player.Gold - g0
		}
		rep.add(name, true, "", err)
		if err != nil {
			t.e.Log.Warn("town chore failed", "chore", name, "err", err)
			_ = t.h.CloseAll(ctx)
			if errors.Is(err, ErrNotInTown) {
				return err // the rest of the chores would walk toward town NPCs from a field
			}
		}
		return nil
	}

	marked := t.markedSell(s)
	junkToo := plan.Sell && t.tune().SellJunk != 0
	steps := []struct {
		name    string
		enabled bool
		need    func(*d2.Snapshot) bool
		run     func() error
	}{
		// optional (town.identifyTome, off by default): a Tome of Identify bought and filled before identify and sell
		{"idtome", plan.Scrolls && t.tune().IdentifyTome != 0, t.needIDTome, func() error { return t.buyIDTome(ctx, &rep) }},
		{"identify", plan.Identify, t.identifyNeeded, func() error { return t.identify(ctx, a, &rep) }},
		// after identify: Cain-free bulk identify of what the scroll chore leaves (docs/design/bulk-identify-2026-11-18.md)
		{"bulkid", plan.Identify && t.bulk != nil, t.needBulk, func() error { return t.bulkTrip(ctx, a, &rep) }},
		// before sell: a naked character wears what it found instead of selling it (G1 attempt 6)
		{"equip", true, t.needEquipFound, func() error { _, err := t.EquipFound(ctx); return err }},
		// the player's sell marks always run, whatever the trip was for (live 2026-11-11: potion and kit trips skipped it)
		{"sell", plan.Sell && t.tune().SellJunk != 0 || marked > 0, t.needSell, func() error { return t.sellVisit(ctx, a, &rep, marked, junkToo) }},
		// before shop: the bow is the Amazon's only attack, potions are cheap to skip (live i3: shop spent 450 of 500 gold first)
		{"ammo", plan.Ammo, t.ammoTodo, func() error { return t.buyAmmo(ctx, a, &rep) }},
		// the repair vendor's chores run back to back so his window opens once per trip. The belt purchase keeps its own
		// gold reserve for the potion kit (beltBuyReserve), so it may come before the shop.
		{"bosspurse", plan.Gold && plan.BossPurse > 0, func(s *d2.Snapshot) bool { return t.needBossPurse(s, plan) }, func() error { return t.bossPurse(ctx, a, plan) }},
		{"beltbuy", plan.Potions, t.needBelt, func() error { return t.buyBelt(ctx, a, &rep) }},
		{"repair", plan.Repair, t.needRepair, func() error { return t.repair(ctx, a, &rep) }},
		// right after the repair, before the shop spends the purse: the second merc revive of the visit (the first runs before
		// the chores, cmd/d2bot mercTown); Kolbot's town order revives first and again after the repair (card mercchores)
		{"mercrevive", plan.Revive != nil, func(s *d2.Snapshot) bool { return plan.Revive.ReviveDue(s) }, func() error {
			if what := plan.Revive.ReviveNow(ctx); what != "" {
				t.e.Log.Info("town chore mercrevive: " + what)
			}
			return nil
		}},
		// before shop: potions already in the pack go to the belt first, so the shop buys only the shortfall
		{"belt", plan.Potions, t.NeedsBeltFill, func() error { _, err := t.FillBelt(ctx); return err }},
		// before shop: the surplus is banked first, so the shop cannot spend it (BASICSFIX bankFirst)
		{"bank", plan.Gold, func(s *d2.Snapshot) bool { return t.needBank(s, plan) }, func() error { return t.bank(ctx, a, plan) }},
		// BELTFIX5: the bank is not out of reach when the belt is empty and the purse is thin (Gate 1 20261103-0338)
		{"withdraw", plan.Gold && (plan.Potions || plan.Scrolls), func(s *d2.Snapshot) bool {
			return plan.Potions && t.needWithdraw(s) || t.needShopWithdraw(s, plan)
		}, func() error { return t.withdraw(ctx, a, plan) }},
		{"shop", plan.Potions || plan.Scrolls || plan.Antidotes > 0, func(s *d2.Snapshot) bool {
			return plan.Potions && (t.needPotions(s) || len(t.bufferWant(s, plan)) > 0) || plan.Scrolls && t.needScrolls(s) || t.needAntidotes(plan, s)
		}, func() error { return t.shopVisit(ctx, a, plan, &rep) }},
		// F3 (BELTFIX): d2d purchases land in the pack, so the potions just bought go to the belt before the visit ends
		{"beltafter", plan.Potions, t.NeedsBeltFill, func() error { _, err := t.FillBelt(ctx); return err }},
		// last of the NPC chores: a healer opened for the shop has healed already, so this normally finds nothing to do
		{"heal", plan.Heal, t.needHeal, func() error { return t.heal(ctx, a, &rep) }},
		{"stash", plan.Stash || plan.Gold, func(s *d2.Snapshot) bool { return t.needStash(s, plan) }, func() error { return t.doStash(ctx, a, plan, &rep) }},
		// last: what the pickit chores left in the pack, by the tidy policy table (docs/tidy.md); never equipment or marked items
		{"tidy", plan.Stash || plan.Sell, t.needTidy, func() error { return t.tidyPass(ctx, a, &rep) }},
	}
	// town.plan >= 2 (invariant T2): the belt takes the pack's potions BEFORE the sell chore, so the sale never sees a
	// potion the belt still wants.
	if t.PlanStage() >= 2 {
		for i, st := range steps {
			if st.name == "sell" {
				bf := struct {
					name    string
					enabled bool
					need    func(*d2.Snapshot) bool
					run     func() error
				}{"beltfirst", plan.Potions, t.NeedsBeltFill, func() error { _, err := t.FillBelt(ctx); return err }}
				steps = slices.Insert(steps, i, bf)
				break
			}
		}
	}
	// A requested repair is paid before the supplies: it moves up behind the sale, so the potions and portal scroll
	// cannot spend its gold first (repairmanual fix, user report 2026-11-09).
	if g := t.repairGate; g != nil && g.Requested() {
		ri, si := -1, -1
		for i, st := range steps {
			switch st.name {
			case "repair":
				ri = i
			case "sell":
				si = i
			}
		}
		if ri > si && si >= 0 {
			rs := steps[ri]
			copy(steps[si+2:ri+1], steps[si+1:ri])
			steps[si+1] = rs
		}
	}
	// town.plan >= 5: the fixed list is retired; the enabled chores run in the order of the cheapest walk under the
	// precedence rules (route.go). Chores that are not enabled keep their place at the end (they only log "not planned").
	if t.PlanStage() >= 5 {
		boss := t.needBossPurse(s, plan)
		var names []string
		for _, st := range steps {
			if st.enabled && (st.name != "bosspurse" || boss) { // a boss purse nobody needs would force a stash stop
				names = append(names, st.name)
			}
		}
		settleFirst := boss || s.Player.Gold < t.purseSpend
		order := t.reorderChores(s, a, names, settleFirst)
		at := func(name string) int {
			if i := slices.Index(order, name); i >= 0 {
				return i
			}
			return len(order)
		}
		slices.SortStableFunc(steps, func(x, y struct {
			name    string
			enabled bool
			need    func(*d2.Snapshot) bool
			run     func() error
		}) int {
			return at(x.name) - at(y.name)
		})
	}
	steps = afterRepair(steps, "mercrevive", func(x struct {
		name    string
		enabled bool
		need    func(*d2.Snapshot) bool
		run     func() error
	}) string {
		return x.name
	})
	for _, st := range steps {
		if err := step(st.name, st.enabled, st.need, st.run); err != nil {
			return rep, err
		}
	}
	if wasEmpty {
		t.afterEmptyVisit()
	}
	t.logBudget(rep.GoldBefore, delta, plan.ReserveGold)
	if err := t.h.CloseAll(ctx); err != nil {
		rep.add("close", true, "", err)
	}
	if s, err := t.current(); err == nil {
		if lowAtStart && !rep.Healed && s.Player.Life >= s.Player.MaxLife && s.Player.Mana >= s.Player.MaxMana {
			rep.Healed = true // the vendor visit healed on opening
		}
		t.noteFutile(s)
		if lay, err := t.layout(s); err == nil {
			pack := t.h.Occupancy(s.Inventory, d2.ContInventory, lay.Inventory)
			stash := t.h.Occupancy(s.Inventory, d2.ContStash, lay.Stash)
			rep.PackFull = pack.UsedPct() >= t.tune().TripPackUsedPct
			rep.PackPct, rep.StashPct = pack.UsedPct(), stash.UsedPct()
			// stash cells read 0 when the stash was not opened this visit and the snapshot lists none
			t.e.Log.Info("inventory", "pct", rep.PackPct, "cells", fmt.Sprintf("%d/%d", lay.Inventory.Cols*lay.Inventory.Rows-pack.FreeCells(), lay.Inventory.Cols*lay.Inventory.Rows),
				"stashPct", rep.StashPct, "stashCells", fmt.Sprintf("%d/%d", lay.Stash.Cols*lay.Stash.Rows-stash.FreeCells(), lay.Stash.Cols*lay.Stash.Rows))
			t.e.Log.Info("inventory contents", "pack", t.contentsOf(s, d2.ContInventory), "stash", t.contentsOf(s, d2.ContStash))
		}
	}
	return rep, nil
}

func (t *Town) needSell(s *d2.Snapshot) bool {
	lay, err := t.layout(s)
	return err == nil && len(t.sellable(s, lay)) > 0
}

func (t *Town) needStash(s *d2.Snapshot, plan ChorePlan) bool {
	if plan.Gold && s.Player.Gold > max(t.goldKeep(s.Player.Level), plan.BossPurse) && s.Player.Gold > 0 {
		return true
	}
	if !plan.Stash {
		return false
	}
	if vj, ok := t.judge.(interface {
		Valuables(*d2.Snapshot) loot.ValuablesReport
	}); ok && plan.Insure && len(vj.Valuables(s).Stash) > 0 {
		return true
	}
	for _, u := range s.Inventory.Container(d2.ContInventory) {
		if t.stashRefused[u.ID] {
			continue
		}
		if v := t.judge.EvaluateUnit(u); t.wantsStash(s, u, v) {
			return true
		}
	}
	return false
}

func (t *Town) heal(ctx context.Context, a *Act, rep *ChoreReport) error {
	// The healer sometimes does not answer the first click (LIVEBOT soak: "healer did not restore"): open it again.
	var last error
	for try := 0; try < healTries; try++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		_, err := t.openNPC(ctx, a.Heal, t.npcPreset(a.Heal...))
		if err != nil {
			last = err
			_ = t.h.CloseAll(ctx)
			continue
		}
		_, ok, werr := t.h.Wait(ctx, t.uiTimeout(), func(s *d2.Snapshot) bool {
			return s.Player.Life >= s.Player.MaxLife && s.Player.Mana >= s.Player.MaxMana
		})
		if cerr := t.h.CloseAll(ctx); cerr != nil && werr == nil {
			werr = cerr
		}
		if werr != nil {
			return werr
		}
		if ok {
			rep.Healed = true
			return nil
		}
		last = fmt.Errorf("town: healer did not restore life and mana")
		t.e.Log.Info("town healer did not restore life and mana; reopening", "try", try+1)
	}
	return last
}

// sellCap is the SellMaxS limit (60 s for a tuning that never set it; a negative value means already expired, for tests).
func (t *Town) sellCap() time.Duration {
	n := t.tune().SellMaxS
	if n == 0 {
		n = 60
	}
	return time.Duration(n) * time.Second
}

// healTries is how often the healer is opened before the chore gives up.
const healTries = 3

// shopVisit buys the first town portal scroll, then potions and scrolls at the shop NPC in one visit.
func (t *Town) shopVisit(ctx context.Context, a *Act, plan ChorePlan, rep *ChoreReport) error {
	npc, err := t.openShop(ctx, a.Shop, t.npcPreset(a.Shop...))
	if err != nil {
		return err
	}
	// Recovery caps the visit by the purse of the trip start; a withdrawal that already lifted the purse to the kit
	// money lifts the cap too (codefix F5: Gate 1 0338, 6 gold in the pack and 1418 in the stash).
	if plan.PotionFloor > 0 && t.withdrew {
		if cs, err := t.current(); err == nil && cs.Player.Gold >= t.e.Tune.Resource.RecoveryKitGold {
			plan.PotionFloor = 0
		}
	}
	// potionsFirst (default): the kit potions, then the first scroll when allowed (tpAllowed), then the rest of the belt.
	// potionsFirst 0: the scroll first, as before (without one, potions eat the scroll money and the character stays portal-less).
	var first error
	if t.tune().PotionsFirst != 0 && plan.Potions {
		if err := t.buyFirstTP(ctx, npc, rep, true); err != nil {
			first = err
		}
		if err := t.buyPotions(ctx, npc, t.kitPotions(plan), rep); err != nil {
			first = err
		}
		if s, err := t.current(); err == nil && t.tpAllowed(s) {
			if err := t.buyFirstTP(ctx, npc, rep, false); err != nil && first == nil {
				first = err
			}
		}
	} else {
		first = t.buyFirstTP(ctx, npc, rep, false)
	}
	// The boss stage kit (Antidotes > 0) buys its portal scrolls before the potions beyond the kit column: a hero with
	// gold for one of the two bought potions and no way home ended 19 Andariel trips on ErrNoPortal (card stageportalfix).
	stageKit := plan.Scrolls && plan.Potions && plan.Antidotes > 0 && t.tune().PotionsFirst != 0
	if stageKit {
		if err := t.buyScrolls(ctx, npc, rep, true); err != nil && first == nil {
			first = err
		}
	}
	if plan.Potions {
		if err := t.buyPotions(ctx, npc, plan.PotionFloor, rep); err != nil && first == nil {
			first = err
		}
	}
	if plan.Scrolls && !stageKit {
		if err := t.buyScrolls(ctx, npc, rep, false); err != nil && first == nil {
			first = err
		}
	}
	if plan.Antidotes > 0 {
		if err := t.buyAntidotes(ctx, npc, plan.Antidotes, rep); err != nil && first == nil {
			first = err
		}
	}
	if plan.Potions {
		if err := t.buyBuffer(ctx, npc, plan, rep); err != nil && first == nil {
			first = err
		}
	}
	t.logKit(rep, first)
	return first
}

// logKit writes one summary line per shop visit, kit state included, for the soak harness (belt criterion): what was
// bought and what the pack and belt hold afterwards.
func (t *Town) logKit(rep *ChoreReport, err error) {
	s, serr := t.current()
	if serr != nil || s.Inventory == nil {
		t.e.Log.Info("shop: visit", "bought", rep.Bought, "spent", rep.Spent, "broke", rep.Broke, "err", err)
		return
	}
	st := belt.Read(t.e.Data, s.Inventory)
	tp, tome := t.scrollCount(s, "tsc", "tbk")
	t.e.Log.Info("shop: visit", "bought", rep.Bought, "spent", rep.Spent, "broke", rep.Broke, "err", err,
		"gold", s.Player.Gold, "beltHP", st.Count[belt.HP], "beltMP", st.Count[belt.MP], "beltRV", st.Count[belt.RV],
		"beltSlots", st.Slots, "tp", tp, "tome", tome)
}

// sellVisit runs the sell chore and logs what the player's marks came to: marked in the pack at the start, sold, left.
// junkToo false: the trip did not ask for the pickit's junk, only the marked items are sold.
func (t *Town) sellVisit(ctx context.Context, a *Act, rep *ChoreReport, marked int, junkToo bool) error {
	sold0 := rep.Sold
	t.sellMarksOnly = !junkToo
	defer func() { t.sellMarksOnly = false }()
	err := t.sell(ctx, a, rep)
	left, reason := 0, ""
	if s, e := t.current(); e == nil {
		left = t.markedSell(s)
	}
	switch {
	case err != nil:
		reason = err.Error()
	case left > 0:
		reason = "no vendor of this act would buy them"
	}
	t.e.Log.Info(fmt.Sprintf("sell: %d marked, %d sold, %d not sold (%s)", marked, rep.Sold-sold0, left, orNone(reason)),
		"marked", marked, "sold", rep.Sold-sold0, "notSold", left)
	return err
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}

// sell visits the act's vendors in order until nothing sellable is left.
func (t *Town) sell(parent context.Context, a *Act, rep *ChoreReport) error {
	// One sell chore never takes longer than SellMaxS (a vendor click loop that does not converge must not eat the
	// whole chore budget); the panels are closed with the caller's context.
	ctx, cancel := gclock.WithTimeout(parent, t.sellCap())
	defer cancel()
	var first error
	tried := map[int]bool{}
	for _, class := range a.Sell {
		if tried[class] {
			continue
		}
		tried[class] = true
		s, err := t.current()
		if err != nil {
			return err
		}
		lay, err := t.layout(s)
		if err != nil {
			return err
		}
		list := t.sellable(s, lay)
		if len(list) == 0 {
			break
		}
		if _, err := t.openShop(ctx, []int{class}, t.npcPreset(class)); err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		_, err = t.sellTo(ctx, list, rep)
		if err != nil && first == nil {
			first = err
		}
	}
	if err := ctx.Err(); err != nil && parent.Err() == nil && first == nil {
		first = fmt.Errorf("town: sell chore capped at %d s", t.tune().SellMaxS)
	}
	if s, err := t.current(); err == nil && parent.Err() == nil {
		if lay, err := t.layout(s); err == nil {
			if left := t.sellable(s, lay); len(left) > 0 && first == nil {
				var names []string
				for _, u := range left {
					names = append(names, t.nameOf(u))
				}
				t.e.Log.Info("sell: left unsold", "items", names)
				first = fmt.Errorf("town: %d item(s) no vendor would buy", len(left))
			}
		}
	}
	return first
}

// logDurability writes the durability of every worn item (diagnosis of repairs that change nothing).
func (t *Town) logDurability(msg string, s *d2.Snapshot, g0 int) {
	var rows []string
	for _, u := range s.Inventory.Container(d2.ContEquipment) {
		if pct, ok := t.durabilityPct(u); ok {
			rows = append(rows, fmt.Sprintf("%s=%d%%", t.nameOf(u), pct))
		}
	}
	t.e.Log.Info(msg, "worn", rows, "goldBefore", g0, "gold", s.Player.Gold)
}

// repair opens the repair NPC's shop and presses Repair All, then checks durability rose.
func (t *Town) repair(ctx context.Context, a *Act, rep *ChoreReport) error {
	s0, err := t.current()
	if err != nil {
		return err
	}
	if t.repairGate != nil && t.repairGate.Requested() {
		if est := t.repairEstimate(s0); s0.Player.Gold < est {
			n := t.repairStashGap(s0, est)
			if n <= 0 {
				return fmt.Errorf("town: repair needs %d gold, the pack has %d", est, s0.Player.Gold)
			}
			if err := t.withdrawAmount(ctx, a, s0, n, "for the repair"); err != nil {
				return err
			}
			if s0, err = t.current(); err != nil {
				return err
			}
		}
	}
	g0 := s0.Player.Gold
	low0, _ := t.lowestDurability(s0)
	sum0 := t.durabilitySum(s0) // before the click: the stats are read live
	if _, err := t.openShop(ctx, a.Repair, t.npcPreset(a.Repair...)); err != nil {
		return err
	}
	if err := t.pressRepairAll(); err != nil {
		_ = t.h.CloseAll(ctx)
		return err
	}
	s1, ok, err := t.h.Wait(ctx, t.uiTimeout(), func(s *d2.Snapshot) bool {
		return t.durabilitySum(s) > sum0 // any worn item rose: one that cannot be repaired must not hide the others
	})
	if err != nil {
		return err
	}
	t.markUnrepairable(s0, s1)
	if !ok {
		t.logDurability("repair: not confirmed", s1, g0)
		t.repairFail = repairLatch{set: true, gold: s1.Player.Gold, low: low0}
		err := fmt.Errorf("town: repair not confirmed (durability %d%% unchanged)", low0)
		if t.repairGate != nil {
			t.repairGate.Failed(err.Error())
		}
		return err
	}
	rep.Repaired = true
	t.repairFail = repairLatch{}
	if t.repairGate != nil {
		t.repairGate.Repaired(t.e.Clock.Now())
	}
	rep.Spent += g0 - s1.Player.Gold
	return nil
}

var _ = panel.Pt{}

// noteFutile remembers every trip reason a finished visit left standing (nothing sold, cannot afford, no stock), so
// NeedsTrip stops asking for them. Reasons that went away are forgotten. Percentages in a reason's text change
// between visits, so the key is the text up to the first digit.
func (t *Town) noteFutile(s *d2.Snapshot) {
	if t.futile == nil {
		t.futile = map[string]futileMark{}
	}
	now := t.e.Clock.Now()
	left := map[string]bool{}
	for _, r := range t.tripReasons(s) {
		left[r.key] = true
		if _, seen := t.futile[r.key]; !seen || !t.isFutile(r, s.Player.Gold) {
			t.futile[r.key] = futileMark{s.Player.Gold, now}
		}
	}
	for k := range t.futile {
		if !left[k] {
			delete(t.futile, k)
		}
	}
}

// tpTooPoor is the tpMinGold knob: a character under that gold buys potions before its first portal scroll.
func (t *Town) tpTooPoor(s *d2.Snapshot) bool {
	m := t.tune().TPMinGold
	return m > 0 && s.Player.Gold < m
}

// RepairEstimateForTest exposes repairEstimate for the price tests.
func (t *Town) RepairEstimateForTest() (int, error) {
	s, err := t.current()
	if err != nil {
		return 0, err
	}
	return t.repairEstimate(s), nil
}

// maxEmptyVisits is how many town visits in a row may start from "the game found no portal source" before the
// scroll trip goes quiet (FIXPROGRESS, Gate 1 rerun: 43 virtual minutes of walk, shop, walk with 600 gold).
const maxEmptyVisits = 2

// afterEmptyVisit closes a visit that began with an empty portal source. The flag is spent (the shop has had its
// chance to restock against the game's count). Two such visits in a row mean the purchases do not reach a usable
// source (U: the stat read or the tome); the "no town portal scroll" trip then stays quiet for FutileMinutes so the
// character fights on instead of looping walk, shop, walk. A portal that opens again resets the count (ToTown).
func (t *Town) afterEmptyVisit() {
	t.portalEmpty = false
	t.emptyStreak++
	if t.emptyStreak < maxEmptyVisits {
		return
	}
	quiet := time.Duration(t.tune().FutileMinutes) * time.Minute
	t.tscQuietUntil = t.e.Clock.Now().Add(quiet)
	t.emptyStreak = 0
	t.e.Log.Warn("town: portal source still empty after restocking, no scroll trip for a while", "quiet", quiet)
}

// NotePortalEmpty records that a portal cast found no usable source (an empty tome, no scroll). The next town visit
// restocks against that fact instead of the pack's stat read.
func (t *Town) NotePortalEmpty() { t.portalEmpty = true }

// emptyRestock is how many portal scrolls a visit buys when the game said "empty" but the tome's stat read still shows
// scrolls: enough to prove the source works, not a full refill. Gate 2 (docs/townshop.md) read 13 scrolls, bought 7
// more (700 gold) and was empty again two minutes later because the field read drops stat 70, not the scrolls.
const (
	emptyRestock = 2
	tomeCap      = 20 // a tome of town portal holds 20 scrolls (S: D2 rules)
)

// budgetHit reports whether the current Chores call is out of time. Called inside the buy loops, which the
// between-steps check cannot interrupt. The line is written once per Chores call.
func (t *Town) budgetHit(rep *ChoreReport) bool {
	if t.choreDeadline.IsZero() || t.e.Clock.Now().Before(t.choreDeadline) {
		return false
	}
	if !t.budgetLogged {
		t.budgetLogged = true
		t.e.Log.Warn("town: resupply budget hit", "budgetS", t.tune().ChoreBudgetS, "spent", rep.Spent, "bought", rep.Bought)
	}
	return true
}

// logBudget writes the one "town budget" line of a visit: the gold in, what each chore that ran added (sell, banked
// withdrawals) or took (shop, repair, belt, ...), the gold left and the merc revive money the plan asked to keep.
func (t *Town) logBudget(goldIn int, delta map[string]int, reserve int) {
	left := goldIn
	for _, d := range delta {
		left += d
	}
	if s, err := t.current(); err == nil {
		left = s.Player.Gold
	}
	earned, spent := 0, 0
	for _, d := range delta {
		if d > 0 {
			earned += d
		} else {
			spent -= d
		}
	}
	t.e.Log.Info("town budget", "in", goldIn, "sold", delta["sell"], "earned", earned, "spent", spent, "byChore", delta, "left", left, "mercReserve", reserve)
}

// skipWhy names why a chore that was planned found nothing to do (the "chores done" log line); only identify has a
// reason of its own, the rest keep "not needed".
func (t *Town) skipWhy(name string, s *d2.Snapshot) string {
	if name != "identify" {
		return "not needed"
	}
	if len(t.needIdentify(s)) == 0 {
		return "nothing to identify"
	}
	return "no scroll or tome and none to buy"
}

// unrepairableAfter: repairs that left a worn item at the same percent before it stops counting (one may only lack gold).
const unrepairableAfter = 2

// durabilitySum is the sum of the worn items' durability percents (every one that has durability, clamped to 100).
func (t *Town) durabilitySum(s *d2.Snapshot) int {
	n := 0
	for _, u := range s.Inventory.Container(d2.ContEquipment) {
		if pct, ok := t.durabilityPct(u); ok {
			n += min(pct, 100)
		}
	}
	return n
}

// markUnrepairable remembers the worn items the repair left below 100 where they were: the smith's Repair All does not take
// them (V live 2026-11-25 08:17 to 09:14 EST: a Hand Axe at 0% brought ten repair trips in an hour, "repair not confirmed",
// 160 to 570 gold each for the other pieces). They stop counting until their durability changes.
func (t *Town) markUnrepairable(before, after *d2.Snapshot) {
	if before == nil || after == nil {
		return
	}
	was := map[uint32]int{}
	for _, u := range before.Inventory.Container(d2.ContEquipment) {
		if pct, ok := t.durabilityPct(u); ok {
			was[u.ID] = pct
		}
	}
	for _, u := range after.Inventory.Container(d2.ContEquipment) {
		pct, ok := t.durabilityPct(u)
		p0, had := was[u.ID]
		if !ok || !had || pct >= 100 || pct > p0 {
			continue
		}
		if t.unrepairable == nil {
			t.unrepairable = map[uint32][2]int{}
		}
		n := 1
		if prev, ok := t.unrepairable[u.ID]; ok && prev[0] == pct {
			n = prev[1] + 1
		}
		t.unrepairable[u.ID] = [2]int{pct, n}
		t.e.Log.Info("repair: the smith left an item as it was", "item", t.nameOf(u), "durability", pct, "times", n)
	}
}

// afterRepair moves the step named name right behind the "repair" step, whatever order the earlier rules (a requested repair,
// the town.plan route) left: the merc revive must see the purse after the repair and before the shop. Without a repair step
// the list is unchanged.
func afterRepair[T any](steps []T, name string, nameOf func(T) string) []T {
	from := slices.IndexFunc(steps, func(x T) bool { return nameOf(x) == name })
	if from < 0 {
		return steps
	}
	st := steps[from]
	rest := slices.Delete(slices.Clone(steps), from, from+1)
	ri := slices.IndexFunc(rest, func(x T) bool { return nameOf(x) == "repair" })
	if ri < 0 {
		return steps
	}
	return slices.Insert(rest, ri+1, st)
}
