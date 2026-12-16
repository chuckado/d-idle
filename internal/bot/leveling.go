package bot

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/resource"
	"d2lod-bot/internal/task"
)

// Leveling pieces of the loop (docs/bot.md "Leveling"): spend points, wear better gear, farm gold when poor,
// the Run abstraction the planner works with, and the difficulty switch rules.

// ---- points --------------------------------------------------------------------------------------

func pointsPending(s *d2.Snapshot) bool {
	return s != nil && s.Player != nil && s.Player.StatPoints+s.Player.SkillPoints > 0
}

// pointsDue is the guard's check: points are unspent, nothing hostile is near and the retry gap has passed. It reads
// loop state that only the main goroutine writes, so it only looks at values that are stable while an action runs.
func (r *Runner) pointsDue(s *d2.Snapshot, now time.Time) bool {
	if r.d.Leveler == nil || !pointsPending(s) || !r.botMaySpendPoints() || r.loop.pointsFails >= 3 && r.loop.pointsFailLvl == s.Player.Level {
		return false
	}
	if t := r.loop.pointsTryAt; !t.IsZero() && now.Sub(t) < time.Duration(r.e.Tune.Bot.PointsRetrySec)*time.Second {
		return false
	}
	return r.hostileNear(s, r.e.Tune.Bot.ClearRadius) == 0
}

// pointsStep spends unspent stat and skill points through the Leveler: in town, or in the field while nothing hostile is
// near. It retries after PointsRetrySec when points are still unspent and gives up for the level after 3 attempts that
// spent nothing (the next level, or a new game, tries again). It reports whether it acted.
func (r *Runner) pointsStep(ctx context.Context, snap *d2.Snapshot, c control) bool {
	l := &r.loop
	p := snap.Player
	if r.d.Leveler == nil || !pointsPending(snap) || !r.botMaySpendPoints() {
		l.pointsFails = 0
		return false
	}
	if l.pointsFails >= 3 && l.pointsFailLvl == p.Level {
		return false
	}
	now := r.e.Clock.Now()
	if !l.pointsTryAt.IsZero() && now.Sub(l.pointsTryAt) < time.Duration(r.e.Tune.Bot.PointsRetrySec)*time.Second {
		return false
	}
	if !p.InTown() && r.hostileNear(snap, r.e.Tune.Bot.ClearRadius) > 0 {
		return false // never while a fight is on
	}
	l.pointsTryAt = now
	before := p.StatPoints + p.SkillPoints
	busy := false
	r.do(ctx, c, StateInTown, "Spending stat and skill points", sec(r.cfg.TownTimeoutSec), "level up", func(ctx context.Context) error {
		err := r.d.Leveler.Spend(ctx, snap)
		if errors.Is(err, leveler.ErrBusy) {
			busy = true // a fight showed up between the check and the spend: not a failure, retry when calm
			return nil
		}
		return err
	})
	after := before
	if s := r.poll(); s != nil && s.Player != nil {
		after = s.Player.StatPoints + s.Player.SkillPoints
		if r.e.Data != nil {
			r.e.Log.Info("skill block", "level", s.Player.Level, "skills", skillBlock(s.Player.Skills, r.e.Data.SkillByID))
		}
	}
	switch {
	case after == 0:
		l.pointsFails, l.pointsTryAt = 0, time.Time{}
	case after < before: // partial: try the rest soon
		l.pointsFails, l.pointsTryAt = 0, time.Time{}
	case busy: // the retry gap still applies (pointsTryAt), but a fight never freezes the level
	default:
		l.pointsFails++
		l.pointsFailLvl = p.Level
		r.e.Log.Warn("points not spent", "attempt", l.pointsFails, "stat", p.StatPoints, "skill", p.SkillPoints)
	}
	return true
}

// ---- gear ----------------------------------------------------------------------------------------

// gearStep runs in town, at most every GearCheckSec: equip better items from the pack, and shop when there is gold
// (once per character level or when the gold doubled since the last pass). It reports whether it acted.
func (r *Runner) gearStep(ctx context.Context, snap *d2.Snapshot, c control) bool {
	l := &r.loop
	p := snap.Player
	if r.d.Gear == nil || !p.InTown() {
		return false
	}
	if pg := r.d.PlayerGear; pg != nil && pg.Pending() > 0 {
		// The player's own equips come first and ignore the check interval; the town is the calm point.
		r.do(ctx, c, StateInTown, "Gear: player equip", sec(r.cfg.TownTimeoutSec), "gear", func(ctx context.Context) error {
			for _, line := range pg.RunPending(ctx) {
				r.e.Log.Info("player " + line)
			}
			return ctx.Err()
		})
		return true
	}
	if !r.e.Tune.Resource.BotDecidesGear() {
		// The player owns equipment (docs/gear-policy.md): no equip, swap or buy here, only the advice line.
		r.adviseGear(snap)
		return false
	}
	t := r.e.Tune.Bot
	now := r.e.Clock.Now()
	if !l.gearAt.IsZero() && now.Sub(l.gearAt) < time.Duration(t.GearCheckSec)*time.Second {
		return false
	}
	swaps := r.d.Gear.PendingSwaps(snap)
	budget := 0
	// Early-gear policy (docs/sme/early-gear-policy.md): below earlyGearMax gold goes to the scroll and potions (the chores
	// and the weapon rebuy), never to vendor armor or magic items; wearing what dropped (swaps) stays free.
	early := resource.Early(p.Level, r.e.Tune.Resource.EarlyGearMax)
	if p.Gold >= t.GearMinGold && (p.Level != l.shopLevel || p.Gold >= 2*l.shopGold+t.GearMinGold) {
		if !early {
			budget = (p.Gold - t.GearReserve) * t.GearBudgetPct / 100
		} else {
			budget = r.earlyShopBudget(snap) // the kit is met: the weapon and missing pieces may be upgraded (povertyfarm.json earlyShop)
		}
	}
	if swaps == 0 && budget < 50 {
		return false
	}
	l.gearAt = now
	if budget >= 50 {
		l.shopLevel, l.shopGold = p.Level, p.Gold
	}
	r.do(ctx, c, StateInTown, "Gear: equip and shop", sec(r.cfg.TownTimeoutSec), "gear", func(ctx context.Context) error {
		// Failures here are logged, never escalated: gear is an upgrade, not a requirement.
		if budget >= 50 && r.scrollShort(snap) {
			budget = r.scrollFirst(ctx, snap, budget)
		}
		if budget >= 50 {
			rep, err := r.d.Gear.Shop(ctx, budget)
			r.e.Log.Info("gear shop", "budget", budget, "bought", rep.Bought, "spent", rep.Spent, "err", err)
		}
		rep, err := r.d.Gear.Equip(ctx)
		r.e.Log.Info("gear equip", "swaps", rep.Swaps, "err", err)
		return ctx.Err()
	})
	return true
}

// scrollShort is the g2g S1 check: the pack holds fewer town portal scrolls than the reserve (town.tpReserve) and the
// gold covers one. Without the Townsman's count (TPCount) the gear shop keeps its own kit reserve and nothing changes.
func (r *Runner) scrollShort(snap *d2.Snapshot) bool {
	d, ok := r.d.Town.(interface{ TPCount(*d2.Snapshot) int })
	return ok && d.TPCount(snap) < r.e.Tune.Town.TPReserve && snap.Player.Gold >= r.e.Tune.Resource.KitTPGold
}

// scrollFirst runs the town restock (shop NPC: scroll and kit potions in the town code's own order) before the gear
// shop and returns the gear budget recomputed from the gold that is left. Seed 17 of Gate 2 g2g left town with one scroll
// after a 156 gold gear pass, used it, and had none 15 virtual minutes from the next town (docs/research/g2g-diagnosis.md).
func (r *Runner) scrollFirst(ctx context.Context, snap *d2.Snapshot, budget int) int {
	t := r.e.Tune.Bot
	rep, err := r.townChores(ctx, ChorePlan{Reason: "scroll before gear", GoldFloor: t.GoldFloor})
	gold := snap.Player.Gold
	if s := r.poll(); s != nil && s.Player != nil {
		gold = s.Player.Gold
	}
	r.e.Log.Info("gear: scroll before gear", "done", rep.Done, "skipped", rep.Skipped, "err", err, "gold", gold)
	return min(budget, max((gold-t.GearReserve)*t.GearBudgetPct/100, 0))
}

// ---- poverty -------------------------------------------------------------------------------------

// updateStarvation is the poverty hysteresis (resource.PovertyCheck): a character without the minimal kit (a town
// portal and HPFirst healing potions) and with less gold than it costs is in poverty mode until the gold covers it.
// It logs one "poverty mode" line per state change, with the reason.
func (r *Runner) updateStarvation(s *d2.Snapshot) bool {
	l := &r.loop
	if _, _, known := r.beltAndInv(s); !known {
		return false
	}
	in := r.resInput(s)
	in.Gold = r.wealthFor(s)
	v := resource.PovertyCheck(in, resource.FromEnv(*r.e.Tune), l.starved)
	adv := resource.PovertyAdvice(in, v, r.e.Tune.Bot.SellMinItems)
	switch {
	case v.On && !l.starved:
		l.starveNote = false
		r.e.Log.Warn("poverty mode: on", "reason", v.Reason, "gold", s.Player.Gold, "missing", v.Missing)
	case !v.On && l.starved:
		r.e.Log.Info("poverty mode: off", "reason", v.Reason, "gold", s.Player.Gold)
	}
	l.starved = v.On
	r.obMu.Lock()
	r.ob.poor = v.On
	if adv.Action != r.ob.povertyPlan {
		r.e.Log.Info("poverty advice", "action", adv.Action.String(), "reason", adv.Reason)
	}
	r.ob.povertyPlan, r.ob.maxPackDanger = adv.Action, adv.MaxPackDanger
	if !v.On {
		r.ob.sellLeft = 0
	}
	r.obMu.Unlock()
	r.pushPoverty(v.On, adv.MaxPackDanger)
	return v.On
}

// savingFor names what a poor hero is saving for (resource.SavingFor); empty when it is not poor.
func (r *Runner) savingFor(s *d2.Snapshot) resource.Saving {
	if !r.inPoverty() {
		return resource.Saving{}
	}
	return resource.SavingFor(r.resInput(s), resource.FromEnv(*r.e.Tune), 0)
}

func (r *Runner) inPoverty() bool {
	r.obMu.Lock()
	defer r.obMu.Unlock()
	return r.ob.poor || r.ob.recovering
}

// starveArea is the area a poor character farms. Without a town portal the way back to town is a walk, which only
// works from the first field area of an act (town.townNeighbour), so that area is the only choice; with a portal it is
// the plan area for a character PovertyLevels lower, which the planner already keeps clear of dangerous ground. ok is
// false when nothing is open (cleared in this game or avoided).
func (r *Runner) starveArea(s *d2.Snapshot) (int, bool) {
	diff := difficultyName(s.Player.Difficulty)
	if a, ok := r.povertyFarmArea(s); ok && r.resInput(s).HasTP {
		return a, true // no potions, no gold: the best measured gold per minute the hero can survive (povertyfarm.json)
	}
	if r.resInput(s).HasTP {
		ex := map[int]bool{}
		for a := range r.loop.cleared {
			ex[a] = true
		}
		for a := range r.avoidedNow() {
			ex[a] = true
		}
		r.guardedAreas(s, ex)
		t := r.e.Tune.Bot
		if st, ok := r.d.Plan.Pick(diff, s.Player.Level-r.e.Tune.Resource.PovertyLevels, PickOptions{Margin: t.LevelMargin, Slack: t.LeaveSlack, Acts: r.allowedActs(s), Exclude: ex, FullKit: r.fullKit(s), Hero: farmHero(s), Gate: r.gateReading(s), Melee: MeleeTank(s.Player.Class)}); ok {
			return st.Area, true
		}
	}
	return r.starveStep(s, diff)
}

// avoidedNow lists the areas the death-spiral breaker currently bans.
func (r *Runner) avoidedNow() map[int]bool {
	m := map[int]bool{}
	r.obMu.Lock()
	defer r.obMu.Unlock()
	for a, until := range r.avoid {
		if until.After(r.e.Clock.Now()) {
			m[a] = true
		}
	}
	return m
}

// sellable counts pack items the Looter would sell (a starving character carries loot it could turn into gold).
func (r *Runner) sellable(s *d2.Snapshot) int {
	if r.d.Loot == nil || s.Inventory == nil {
		return 0
	}
	// the town's own count first: the chore's predicate (starting items, scroll surplus, the rules engine) is the one that decides
	// what is sold, so the advice must not count what the chore will skip
	if c, ok := r.d.Town.(interface{ SellableCount(*d2.Snapshot) int }); ok {
		if n := c.SellableCount(s); n >= 0 {
			return n
		}
	}
	n := 0
	if rc, ok := r.d.Town.(interface{ ReconcileMarks(*d2.Snapshot) }); ok {
		rc.ReconcileMarks(s)
	}
	ue, _ := r.d.Loot.(UnitEvaluator)
	for i := range s.Inventory.Items {
		u := &s.Inventory.Items[i]
		if u.Item == nil || u.Item.Where != d2.ContInventory {
			continue
		}
		v := r.d.Loot.Evaluate(*u.Item)
		if ue != nil {
			v = ue.EvaluateUnit(*u, s.Player.Level, s.Player.Gold)
		}
		// The player's marks from the inventory screen decide first: a marked item is sold (or kept) at the next visit
		// whatever the looter thinks, so "nothing worth a sell trip" must count it.
		if m, ok := r.d.Town.(interface{ MarkOf(d2.Unit) string }); ok {
			switch m.MarkOf(*u) {
			case "sell":
				n++
				continue
			case "keep":
				continue
			}
		}
		if v == VerdictSell {
			n++
		}
	}
	return n
}

// ---- runs ----------------------------------------------------------------------------------------

// RunKind says what a Run asks of the bot.
type RunKind string

const (
	RunClear RunKind = "clear" // explore and kill everything in the area
	RunQuest RunKind = "quest" // clear a quest area, then claim the reward in town
	RunBoss  RunKind = "boss"  // clear the area on the way to a named boss (the boss itself is killed by the sweep, UNVERIFIED)
)

// LevelRun is one unit of leveling work the planner picks: a place, what to do there, and what follows. The planner
// (Plan.Pick) chooses a Step by character level; runFor turns the Step into a Run.
type LevelRun struct {
	Key   string
	Name  string
	Kind  RunKind
	Area  int
	Quest string // RunQuest: quest id of data/quest-points.json
	Boss  string // RunBoss
}

// Special areas of the Normal plan. Ids are levels.txt ids (Plan data); the quest and boss names come from
// quest-points.json and the Act I plan.
const (
	areaDenOfEvil       = 8
	areaBurialGround    = 17
	areaRogueEncampment = 1
)

func (r *Runner) runFor(diff string, st Step) LevelRun {
	run := LevelRun{Key: fmt.Sprintf("clear:%d", st.Area), Name: st.Name, Kind: RunClear, Area: st.Area}
	switch {
	case diff == "normal" && st.Area == areaDenOfEvil:
		run.Key, run.Kind, run.Quest = "den_of_evil", RunQuest, "den_of_evil"
	case diff == "normal" && st.Area == areaBurialGround:
		run.Key, run.Kind, run.Boss = "blood_raven", RunBoss, "Blood Raven"
	}
	return run
}

// Quest objective gating (found live on the Paladin, Assassin and Druid: every Den run was declared cleared by the sweep
// while monsters were left, and the reward claim then failed).
const (
	questSweepRetries = 3               // sweeps that may end with the objective open before the area is given up
	claimBackoff      = 5 * time.Minute // after a failed claim trip or claim, no new attempt for this long
)

// questObjectiveMet reads the live quest word (the reader must see in-session changes). known is false without such a
// reader, then the sweep result is all there is. A quest the reader lists as Cleared or Done counts as met.
func (r *Runner) questObjectiveMet(q string) (met, known bool) {
	td := r.d.Task
	if td == nil || td.Quests == nil || !td.QuestsLive {
		return false, false
	}
	s := r.latest()
	if s == nil || s.Player == nil {
		return false, false
	}
	v, ok := td.Quests.Read(int(s.Player.Difficulty))
	if !ok {
		return false, false
	}
	st, has := v.Quests[q]
	return has && st.Stage >= task.StageCleared, true
}

// questClaimed says the reward of quest q was taken: this runner claimed it, or the live quest word is Done (the task
// layer's claim does not go through claimStep). The word survives a fresh game; the runner's own map does not need to.
// docs/hourfix.md: the Den was claimed at 02:38 and farmed as a quest run again until a failed claim trip at 03:03.
func (r *Runner) questClaimed(q string) bool {
	if r.loop.questDone[q] {
		return true
	}
	td := r.d.Task
	s := r.latest()
	if td == nil || td.Quests == nil || !td.QuestsLive || s == nil || s.Player == nil {
		return false
	}
	v, ok := td.Quests.Read(int(s.Player.Difficulty))
	if !ok {
		return false
	}
	st, has := v.Quests[q]
	return has && st.Stage >= task.StageDone
}

// sweepEndsQuest decides whether an exhausted sweep of the run's area really completes the run. A quest run needs the
// quest word (Den of Evil: "all monsters dead") when a live reader exists: otherwise the bot walks to a leftover monster
// (the fighter sets some aside) a few times and then gives the area up without claiming (ended true, complete false).
func (r *Runner) sweepEndsQuest(ctx context.Context, run *LevelRun) (ended, complete bool) {
	if run == nil || run.Kind != RunQuest {
		return true, true
	}
	met, known := r.questObjectiveMet(run.Quest)
	if !known || met {
		return true, true
	}
	l := &r.loop
	if l.questTries == nil {
		l.questTries = map[string]int{}
	}
	l.questTries[run.Quest]++
	if l.questTries[run.Quest] > questSweepRetries {
		r.e.Log.Warn("quest area explored but the quest is not complete; giving it up", "quest", run.Quest, "area", run.Area)
		return true, false
	}
	if s := r.latest(); s != nil {
		if left := r.aliveHostiles(s); len(left) > 0 {
			u := left[0]
			r.e.Log.Info("quest objective open: hunting a leftover", "quest", run.Quest, "left", len(left), "x", u.X, "y", u.Y)
			l.futile = false
			_ = r.d.Mover.GoTo(ctx, input.Point{X: u.X, Y: u.Y})
		}
	}
	return false, false
}

// runFinished is called when the sweep declared the run's area cleared in this game.
func (r *Runner) runFinished(run *LevelRun) {
	if run == nil {
		return
	}
	l := &r.loop
	r.e.Log.Info("run finished", "run", run.Key, "kind", run.Kind, "area", run.Area)
	if run.Kind == RunQuest && !r.questClaimed(run.Quest) {
		if l.questPending == nil {
			l.questPending = map[string]bool{}
		}
		l.questPending[run.Quest] = true
	}
}

// claimStep claims pending quest rewards in town. Without a Quester the reward is logged as unclaimed (stub).
func (r *Runner) claimStep(ctx context.Context, snap *d2.Snapshot, c control) bool {
	l := &r.loop
	if r.rogueClaimStep(ctx, snap, c) {
		return true
	}
	if len(l.questPending) == 0 || !snap.Player.InTown() {
		return false
	}
	for q := range l.questPending {
		execStep("", "") // loads the embedded chains once
		if _, player := execPlayerNPC[q]; player {
			r.e.Log.Info("quest reward left to the player: not claimed", "quest", q)
			r.noteStanding("quest reward", "the reward of "+q+" waits for you; the bot does not claim it")
			delete(l.questPending, q)
			continue
		}
		if met, known := r.questObjectiveMet(q); known && !met {
			r.e.Log.Info("quest reward not claimed: the quest word says the objective is open", "quest", q)
			delete(l.questPending, q)
			continue
		}
		if r.d.Quester == nil {
			r.e.Log.Warn("quest reward not claimed: no quester wired (stub, UNVERIFIED)", "quest", q)
			delete(l.questPending, q)
			return false
		}
		ok := r.do(ctx, c, StateInTown, "Claiming the "+q+" reward", sec(r.cfg.TownTimeoutSec), "claim "+q, func(ctx context.Context) error {
			return r.d.Quester.Claim(ctx, q)
		})
		if ok {
			if l.questDone == nil {
				l.questDone = map[string]bool{}
			}
			l.questDone[q] = true
			delete(l.questPending, q)
			r.e.Log.Info("quest claimed", "quest", q)
		} else {
			delete(l.questPending, q) // one attempt per clear; the next fresh game's run tries again
			l.claimSkipUntil = r.e.Clock.Now().Add(claimBackoff)
		}
		return true
	}
	return false
}

// rogueClaimStep takes Kashya's free Rogue once Blood Raven is dead (ADR 0006). The leveling loop runs Burial Grounds as
// a boss run, which has no reward claim of its own, so without this the claim step of the campaign layer was the only
// way to a merc and a reach-level hero never got one (docs/research/sorceress-merc-2026-12-01.md). One try per backoff;
// merc.auto does not gate it (owner 2026-12-14: the free reward is part of the quest; paid hire and revive stay the
// player's). A merc that was ever seen (r.merc.known, also a dead Rogue) ends it for the run, the reward is spent at the first grant.
func (r *Runner) rogueClaimStep(ctx context.Context, snap *d2.Snapshot, c control) bool {
	td := r.d.Task
	p := snap.Player
	if p == nil || p.Difficulty != 0 || p.Area != areaRogueEncampment {
		return false
	}
	order := MercClaimOrder.Load() // the player's claim order (the Claim row) overrides merc.enabled 0
	switch {
	case td == nil || td.ClaimMerc == nil:
		return r.rogueGate("no claim backend wired")
	case (r.e.Tune == nil || r.e.Tune.Merc.Enabled == 0) && !order:
		return r.rogueGate("merc.enabled is 0")
	case r.e.Clock.Now().Before(r.loop.rogueClaimUntil):
		return false
	}
	r.merc.mu.Lock()
	known := r.merc.known
	r.merc.mu.Unlock()
	if known || d2.FindMerc(snap).Present {
		MercClaimOrder.Store(false) // an open order is moot once a merc exists
		return r.rogueGate("a merc is already known")
	}
	if met, ok := r.questObjectiveMet(task.QBurial); !ok {
		return r.rogueGate("quest word unreadable (no live reader or no word)")
	} else if !met {
		return r.rogueGate("Blood Raven quest word below cleared")
	}
	r.loop.rogueClaimUntil = r.e.Clock.Now().Add(claimBackoff)
	r.e.Log.Info("merc: claiming the free rogue", "clvl", p.Level, "class", p.Class.String())
	r.do(ctx, c, StateInTown, "Claiming the free Rogue", sec(r.cfg.TownTimeoutSec), "claim merc", func(ctx context.Context) error {
		err := td.ClaimMerc(ctx)
		if err == nil {
			MercClaimOrder.Store(false)
		}
		return err
	})
	return true
}

// mercDebtStep is the bot's own Blood Raven errand for the free Rogue. The quest board owns Blood Raven when it offers
// the chunk, but a player who parks it twice drops it as optional for the rest of the run (cmd/d2scenario/tap.go,
// tapOptionalParks), and then nothing kills her: seed 6104 of the 2026-12-16 Andariel arm (docs/probes/earned-andariel-treatment-2026-12-16.md)
// levelled to clvl 18 with the quest word below cleared (344 "free rogue claim blocked" lines, no merc at 17 Andariel
// entries). Andariel needs the merc (andarielFloor), so a leveling slice on Normal with no merc, a readable quest word
// below cleared and the Blood Raven gate and budget open walks to her itself; brAttempt still spends the budget and
// waits for a level after a failed attempt. done is true when the step used the slice (err is then its result).
func (a taskActs) mercDebtStep(ctx context.Context, s *d2.Snapshot) (done bool, err error) {
	r := a.r
	if !r.mercDebtDue(s) {
		return false, nil
	}
	worldFn := taskEnv{r}.World
	if r.loop.brWorldFn != nil {
		worldFn = r.loop.brWorldFn
	}
	w, werr := worldFn(ctx)
	if werr != nil || r.brWouldRefuse(w) {
		return false, nil
	}
	r.loop.mercDebtUntil = r.e.Clock.Now().Add(claimBackoff)
	r.e.Log.Info("merc: Blood Raven errand (the free Rogue is owed and the board does not offer her)", "clvl", s.Player.Level, "class", s.Player.Class.String())
	if cur := r.curArea(); cur != areaBurialGround {
		if err := a.Travel(ctx, task.Area(areaBurialGround)); err != nil {
			return true, err
		}
	}
	return true, a.KillBoss(ctx, task.BossBR)
}

// mercDebtDue is the cheap part of mercDebtStep: Normal in Act 1, no merc ever seen, the live quest word readable and
// below cleared, and the errand not in its backoff.
func (r *Runner) mercDebtDue(s *d2.Snapshot) bool {
	td, p := r.d.Task, s.Player
	if td == nil || td.Quests == nil || !td.QuestsLive || p == nil || p.Difficulty != 0 || p.Act != 0 {
		return false
	}
	if r.e.Clock.Now().Before(r.loop.mercDebtUntil) || r.loop.br.active {
		return false
	}
	r.merc.mu.Lock()
	known := r.merc.known
	r.merc.mu.Unlock()
	if known || d2.FindMerc(s).Present {
		return false
	}
	met, ok := r.questObjectiveMet(task.QBurial)
	return ok && !met
}

// brWouldRefuse mirrors the refusals of brAttempt without spending an attempt: the level wait after a failed try, the
// kit and level gate, and the spent budget.
func (r *Runner) brWouldRefuse(w task.World) bool {
	b, t := &r.loop.br, r.e.Tune.Resource
	if w.Level < b.waitLvl {
		return true
	}
	if g, ok := task.GateFor(task.QBurial); ok && g.NotReady(w) != "" {
		return true
	}
	return t.BRAttempts > 0 && b.attempts >= t.BRAttempts && w.Level < b.lastLvl+t.BRLevelGap
}

// rogueGate names the gate that stopped the free Rogue claim in the Rogue Encampment on Normal, once per gate change and
// at most every claimBackoff otherwise (Mac soak run F: the step returned silently for 38 minutes). Always false.
func (r *Runner) rogueGate(gate string) bool {
	now := r.e.Clock.Now()
	if gate == r.loop.rogueGateLast && now.Before(r.loop.rogueGateAt) {
		return false
	}
	r.loop.rogueGateLast, r.loop.rogueGateAt = gate, now.Add(claimBackoff)
	r.e.Log.Info("merc: free rogue claim blocked", "gate", gate)
	return false
}

// ---- difficulty ----------------------------------------------------------------------------------

// verifyDifficulty runs after a NewGame asked for want: it bans the wish when the game stayed in the old difficulty.
func (r *Runner) verifyDifficulty(want string) {
	deadline := r.e.Clock.Now().Add(20 * time.Second)
	for r.e.Clock.Now().Before(deadline) {
		if s := r.poll(); s != nil && s.Player != nil {
			if rank(want) == int(s.Player.Difficulty) {
				r.e.Log.Info("difficulty switched", "to", want)
				return
			}
			break
		}
		r.e.Clock.Sleep(300 * time.Millisecond)
	}
	if r.loop.diffBan == nil {
		r.loop.diffBan = map[string]time.Time{}
	}
	r.loop.diffBan[want] = r.e.Clock.Now().Add(time.Duration(r.e.Tune.Bot.DifficultyBanMin) * time.Minute)
	r.e.Log.Warn("difficulty switch did not happen; staying put", "want", want, "banMin", r.e.Tune.Bot.DifficultyBanMin)
}

// skillBlock renders the learned base points as "Name=n,..." in skill id order (empty when none), so a run log shows
// which skills the points went to after each spend (paladinhammer2: was Blessed Hammer learned).
func skillBlock(sk []d2.Skill, byID func(int) *data.Skill) string {
	idx := make([]d2.Skill, 0, len(sk))
	for _, k := range sk {
		if k.Level > 0 {
			idx = append(idx, k)
		}
	}
	sort.Slice(idx, func(i, j int) bool { return idx[i].ID < idx[j].ID })
	parts := make([]string, 0, len(idx))
	for _, k := range idx {
		name := fmt.Sprintf("id%d", k.ID)
		if d := byID(k.ID); d != nil {
			name = d.Name
		}
		parts = append(parts, fmt.Sprintf("%s=%d", name, k.Level))
	}
	return strings.Join(parts, ",")
}
