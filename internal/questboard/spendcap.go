package questboard

import "fmt"

// The gold spend cap (card bosscap, docs/questboard.md "Spend cap"). A hero that keeps failing one optional quest (the
// earned Paladins: 51 Tools of the Trade attempts, 22 merc revives, 15k of boss purse) bankrupted itself before Andariel
// (docs/research/earned-hero-broke-2026-12-10.md). After AutoOptions.SpendCap failed or died slices on one quest whose data
// kind is "optional" the plan records the cap; while a run of that quest is live the bot draws no boss purse and revives
// no merc by itself (SpendCapped), and the board never starts it by itself again (spendHold). The count lives in the plan
// file, so a park, a release or a Stop does not reset it. The cap lifts when the hero gained SpendRelevel levels or the
// player taps Try again (Unblock). Which quests count is data: kind "optional" in data/questboard, no quest id here.

// SpendRec is the failed-slice count of one optional quest in one difficulty.
type SpendRec struct {
	Quest string `json:"quest"`
	Diff  string `json:"difficulty"`
	Fails int    `json:"fails"`
	Level int    `json:"level,omitempty"` // the hero level when the cap was reached; 0 while under the cap
}

func (p Plan) spendOf(diff, quest string) *SpendRec {
	for i := range p.Spend {
		if p.Spend[i].Quest == quest && p.Spend[i].Diff == diff {
			return &p.Spend[i]
		}
	}
	return nil
}

// spendHold says why a quest does not start by itself ("" when it may): its gold cap is on at hero level level.
func (p Plan) spendHold(o AutoOptions, diff, quest string, level int) string {
	if o.SpendCap <= 0 {
		return ""
	}
	r := p.spendOf(diff, quest)
	if r == nil || r.Level == 0 || spendLifted(o, *r, level) {
		return ""
	}
	return fmt.Sprintf("gave up after %d failed tries; Try again lifts it", r.Fails)
}

func spendLifted(o AutoOptions, r SpendRec, level int) bool {
	return level > 0 && o.SpendRelevel > 0 && level >= r.Level+o.SpendRelevel
}

// noteSpendFail counts one failed or died slice of quest q (callers hold e.mu) and logs the slice that reaches the cap.
func (e *Exec) noteSpendFail(quest string) {
	o := e.o.Auto
	if o.SpendCap <= 0 || e.boardLegacy() {
		return
	}
	if q, err := e.b.Quest(quest); err != nil || q.Kind != "optional" {
		return
	}
	d := Difficulties[e.env.Diff()]
	e.ax.am.Lock()
	level := e.ax.lastIn.Level
	e.ax.am.Unlock()
	capped := false
	err := e.st.update(func(p *Plan) error {
		r := p.spendOf(d, quest)
		if r == nil {
			p.Spend = append(p.Spend, SpendRec{Quest: quest, Diff: d})
			r = &p.Spend[len(p.Spend)-1]
		}
		if r.Level != 0 && spendLifted(o, *r, level) {
			r.Fails, r.Level = 0, 0 // a new try after the lift counts from zero
		}
		r.Fails++
		if r.Fails >= o.SpendCap && r.Level == 0 {
			r.Level = max(level, 1)
			capped = true
		}
		return nil
	})
	if err != nil {
		e.o.Log("quest board: spend count not saved", "quest", quest, "err", err)
	} else if capped {
		e.o.Log("quest board: gave up spending gold on "+quest, "quest", quest, "after", o.SpendCap)
	}
}

// clearSpend forgets the count of a quest (the player's Try again; callers hold e.mu).
func (e *Exec) clearSpend(quest string) {
	d := Difficulties[e.env.Diff()]
	if plan, _, err := e.st.Load(); err != nil || plan.spendOf(d, quest) == nil {
		return
	}
	_ = e.st.update(func(p *Plan) error {
		out := p.Spend[:0]
		for _, r := range p.Spend {
			if r.Quest != quest || r.Diff != d {
				out = append(out, r)
			}
		}
		p.Spend = out
		return nil
	})
}

// SpendCapped reports whether a run of a capped quest is live now: the bot then draws no boss purse and revives no merc by
// itself. The player's own revive button and Start are never blocked by it.
func (e *Exec) SpendCapped() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.o.Enabled || e.o.Auto.SpendCap <= 0 || e.boardLegacy() {
		return false
	}
	plan, _, err := e.st.Load()
	if err != nil || len(plan.Spend) == 0 {
		return false
	}
	m, err := e.st.LoadSM(e.smDone())
	if err != nil {
		return false
	}
	d := Difficulties[e.env.Diff()]
	e.ax.am.Lock()
	level := e.ax.lastIn.Level
	e.ax.am.Unlock()
	for _, r := range m.Live(e.b, d) {
		if why := plan.spendHold(e.o.Auto, d, r.Quest, level); why != "" {
			return true
		}
	}
	return false
}

// GaveUp lists the optional quests the bot gave up on now in the current difficulty (cap on, not lifted by levels): the
// source of the Needs-you row quest:gaveup:<id>. A finished quest is dropped by the caller (Desk.needs).
func (e *Exec) GaveUp() []SpendRec {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.o.Enabled || e.o.Auto.SpendCap <= 0 || e.boardLegacy() {
		return nil
	}
	plan, _, err := e.st.Load()
	if err != nil {
		return nil
	}
	d := Difficulties[e.env.Diff()]
	e.ax.am.Lock()
	level := e.ax.lastIn.Level
	e.ax.am.Unlock()
	var out []SpendRec
	for _, r := range plan.Spend {
		if r.Diff == d && r.Level != 0 && !spendLifted(e.o.Auto, r, level) {
			out = append(out, r)
		}
	}
	return out
}

// LiftSpend is the player's Try again on a quest the bot gave up on (the one route: POST /api/quests/<id>/retry). It
// reports whether a cap stood; a quest that never failed is left alone.
func (e *Exec) LiftSpend(quest string) bool {
	for _, r := range e.GaveUp() {
		if r.Quest == quest {
			e.mu.Lock()
			e.clearSpend(quest)
			e.mu.Unlock()
			return true
		}
	}
	return false
}
