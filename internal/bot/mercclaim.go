package bot

import (
	"sync/atomic"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/task"
)

// Player-managed mercenary (merc.auto 0, card mercplayer, docs/research/merc-player-managed-spec-2026-12-10.md): the bot
// does not claim, hire or revive by itself until the Andariel unlock lays merc.auto 1. The free Rogue becomes the player's
// order: the Claim row of the needs list posts it, the claim steps then run once and spend it.

// MercClaimOrder is the player's order to take Kashya's free Rogue. One hero per process, like MercGoldFarm.
var MercClaimOrder atomic.Bool

// MercManual is mercManual for the needs rows.
func (r *Runner) MercManual() bool { return r.mercManual() }

// mercManual says merc.auto is 0. A nil tuning (bare test runners) keeps the old, automatic behaviour.
func (r *Runner) mercManual() bool {
	return r.e != nil && r.e.Tune != nil && r.e.Tune.Merc.Auto == 0
}

// mercNoHire says merc.autoHire is 0: hiring and rehiring stay the player's. A nil tuning keeps the old behaviour.
func (r *Runner) mercNoHire() bool {
	return r.e != nil && r.e.Tune != nil && r.e.Tune.Merc.AutoHire == 0
}

// MercClaimOffer says the Claim row should be shown: the bot waits for the player (merc.auto 0), Blood Raven is dead on
// Normal, no merc was ever seen and no order is open.
func (r *Runner) MercClaimOffer() bool {
	if !r.mercManual() || r.e.Tune.Merc.Enabled == 0 || MercClaimOrder.Load() {
		return false
	}
	return r.mercClaimable()
}

// mercClaimable is the shared precondition of the offer and of the order: the facts of rogueClaimStep without its place
// and timing checks.
func (r *Runner) mercClaimable() bool {
	td := r.d.Task
	if td == nil || td.ClaimMerc == nil {
		return false
	}
	s := r.latest()
	if s == nil || s.Player == nil || s.Player.Difficulty != 0 {
		return false
	}
	r.merc.mu.Lock()
	known := r.merc.known
	r.merc.mu.Unlock()
	if known || d2.FindMerc(s).Present {
		return false
	}
	met, ok := r.questObjectiveMet(task.QBurial)
	return ok && met
}

// OrderMercClaim opens the player's claim order; false when the free Rogue is not on offer.
func (r *Runner) OrderMercClaim() bool {
	if !r.mercClaimable() {
		return false
	}
	MercClaimOrder.Store(true)
	return true
}

// claimErrandGap is the pause after an errand trip for the free Rogue: the claim step runs on arrival, so a second trip
// inside it would only repeat a claim that something else blocks.
const claimErrandGap = 30 * time.Minute

// rogueErrandDue says an untended Act 1 hero in the field should go home once for the free Rogue: the claim is open (Blood
// Raven dead, no merc ever seen, Normal) and the hero is below merc.claimErrandClvl or the claim has been open
// merc.claimErrandWaitMin virtual minutes. Town trips for chores claim on arrival (mercChore), so this only covers a hero
// that stays in the field. It never runs without a claim backend, below Act 1, or inside the claim backoff.
func (r *Runner) rogueErrandDue(snap *d2.Snapshot) bool {
	l := &r.loop
	if snap == nil || snap.Player == nil || r.e.Tune == nil || (r.e.Tune.Merc.Enabled == 0 && !MercClaimOrder.Load()) ||
		snap.Player.Difficulty != 0 || data.ActOfArea(snap.Player.Area) != 1 || !r.mercClaimable() {
		l.rogueOpenAt = time.Time{}
		return false
	}
	now := r.e.Clock.Now()
	if l.rogueOpenAt.IsZero() {
		l.rogueOpenAt = now
	}
	t := r.e.Tune.Merc
	if snap.Player.InTown() || now.Before(l.rogueClaimUntil) || (!l.rogueErrandAt.IsZero() && now.Sub(l.rogueErrandAt) < claimErrandGap) {
		return false
	}
	byLevel := t.ClaimErrandClvl > 0 && snap.Player.Level < t.ClaimErrandClvl
	byWait := t.ClaimErrandWaitMin > 0 && now.Sub(l.rogueOpenAt) >= time.Duration(t.ClaimErrandWaitMin)*time.Minute
	return byLevel || byWait
}
