package combat

import (
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
)

// Pinned fights (card pinfight; trace detector "pinned": 49 fight records with 0 attacks and hostiles near, 6377 s in
// 26 Sorceress runs). A hero with hostiles in contact that has not attacked for pinIdleSec stands where it is and swings:
// every walk branch (approach, back-off, kite) failed to move it, so another one only repeats the loss.
const (
	pinIdleSec = 5   // no attack for this long with a hostile in contact
	pinContact = 3.5 // subtiles: the "dist 3 or less" of the detector, same as meleeGuard's contact ring
)

// pinFight attacks in place when the hero is wedged: a hostile within pinContact and no attack for pinIdleSec. It takes
// the first ready, affordable, in-reach attack skill of the build (the build's own order, no skill literal) and falls
// back to the free basic attack, so a hero without mana still swings. handled is true when it spent the tick.
func (f *Fighter) pinFight(snap *d2.Snapshot, cand []Target, st *fightState) (handled bool, err error) {
	p := snap.Player
	now := f.now()
	if p.InTown() || now.Sub(st.lastCastAt) < pinIdleSec*time.Second {
		return false, nil
	}
	var tg *Target
	for i := range cand {
		if cand[i].Dist <= pinContact && (tg == nil || cand[i].Dist < tg.Dist) {
			tg = &cand[i]
		}
	}
	if tg == nil {
		return false, nil
	}
	idle := now.Sub(st.lastCastAt)
	spec := meleeSpec()
	for _, sp := range f.attackSkills(p) {
		if sp.Kind == KindSelf || sp.Kind == KindBuff || sp.Cost > p.Mana || tg.Immune(sp.Elem) || !f.skillReady(sp) {
			continue
		}
		if sp.Kind != KindMelee && tg.Dist > float64(sp.Range) {
			continue
		}
		if sp.Hand == HandLeft && p.LeftSkill != sp.ID {
			continue // selecting it costs a tick of its own
		}
		spec = sp
		break
	}
	if tr := st.tracks[tg.Unit.ID]; tr != nil {
		tr.casts++
	}
	st.forced++
	st.noteCast(now)
	f.egAttack(st, spec.Name)
	f.decision(st, "pinfight", "wedged: swinging in place", "idle", int(idle.Seconds()), "skill", spec.Name)
	return true, f.cast(snap, spec, input.Point{X: tg.Unit.X, Y: tg.Unit.Y})
}
