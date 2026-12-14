package bot

import (
	"encoding/json"
	"fmt"
	"strings"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/task"
)

// StepGate is the optional "gate" object of a progression row: what the hero must have before the picker may send it
// there. A row without it behaves as before. Unknown keys and unknown capabilities are load errors.
//
//	"gate": {"quests_cleared": ["horadric_cube"], "quests_open": ["duriel"], "min_clvl": 24, "min_resist": 30, "needs": ["teleport"]}
//
// quests_cleared: stage cleared (the objective is met, not necessarily handed in) or later. quests_open: stage below cleared, an untouched quest included (the quest is not finished yet). min_resist: floor
// of fire, cold and lightning as stored (Player.Resist, before any display clamping; equal to the panel in Normal, the only gated
// difficulty today: a Nightmare or Hell row must convert first, review L1). needs: capabilities by name (gateCaps).
type StepGate struct {
	QuestsCleared []string `json:"quests_cleared,omitempty"`
	QuestsOpen    []string `json:"quests_open,omitempty"`
	MinClvl       int      `json:"min_clvl,omitempty"`
	MinResist     int      `json:"min_resist,omitempty"`
	Needs         []string `json:"needs,omitempty"`
}

// gateCaps maps a capability name to the skill the character must know, looked up by name in the skills table.
var gateCaps = map[string]string{"teleport": "Teleport"}

func parseStepGate(raw json.RawMessage) (*StepGate, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var g StepGate
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&g); err != nil {
		return nil, fmt.Errorf("gate: %w", err)
	}
	for _, n := range g.Needs {
		if _, ok := gateCaps[n]; !ok {
			return nil, fmt.Errorf("gate: unknown capability %q", n)
		}
	}
	return &g, nil
}

// GateReading is what a gate is checked against; the caller builds it from the snapshot (Runner.gateReading).
// A nil reading, or a missing part of one, fails closed for the rows that ask for that part.
type GateReading struct {
	Quest func(name string) (task.Stage, bool) // false: the quest reader has no word for it
	Has   func(capability string) bool
}

// met reports whether the gate holds for the hero (resists from Hero) and the reading.
func (g *StepGate) met(hero *plandata.HeroStats, r *GateReading) bool {
	if g == nil {
		return true
	}
	if g.MinResist != 0 && (hero == nil || min(hero.Fire, hero.Cold, hero.Lightning) < g.MinResist) {
		return false
	}
	if len(g.QuestsCleared)+len(g.QuestsOpen)+len(g.Needs) > 0 && r == nil {
		return false
	}
	for _, q := range g.QuestsCleared {
		if st, ok := r.Quest(q); !ok || st < task.StageCleared {
			return false
		}
	}
	for _, q := range g.QuestsOpen {
		if st, ok := r.Quest(q); !ok || st >= task.StageCleared {
			return false
		}
	}
	for _, c := range g.Needs {
		if !r.Has(c) {
			return false
		}
	}
	return true
}

// describe lists the parts of the gate with what the hero and the reading say for each, "name=have/want" style, for the
// "farm gate" log line (act2rerun: the Sanctuary rows assert on it). It reads the same inputs as met and changes nothing.
func (g *StepGate) describe(hero *plandata.HeroStats, r *GateReading) string {
	var b []string
	if g.MinResist != 0 {
		if hero == nil {
			b = append(b, fmt.Sprintf("resist=none/%d", g.MinResist))
		} else {
			b = append(b, fmt.Sprintf("resist=%d/%d", min(hero.Fire, hero.Cold, hero.Lightning), g.MinResist))
		}
	}
	for _, q := range g.QuestsCleared {
		b = append(b, "cleared:"+q+"="+gateStage(r, q))
	}
	for _, q := range g.QuestsOpen {
		b = append(b, "open:"+q+"="+gateStage(r, q))
	}
	for _, c := range g.Needs {
		b = append(b, fmt.Sprintf("needs:%s=%v", c, r != nil && r.Has(c)))
	}
	return strings.Join(b, ",")
}

func gateStage(r *GateReading, q string) string {
	if r == nil {
		return "noreading"
	}
	st, ok := r.Quest(q)
	if !ok {
		return "unknown"
	}
	switch st {
	case task.StageNone:
		return "none"
	case task.StageStarted:
		return "started"
	case task.StageCleared:
		return "cleared"
	case task.StageDone:
		return "done"
	}
	return fmt.Sprint(int(st))
}

// gateReading builds the reading from the runner's quest reader and the character's skills (by name, from the tables).
func (r *Runner) gateReading(s *d2.Snapshot) *GateReading {
	if s == nil || s.Player == nil {
		return nil
	}
	p := s.Player
	var quests map[string]task.QuestState
	answered := false
	if td := r.d.Task; td != nil && td.Quests != nil {
		if v, ok := td.Quests.Read(int(p.Difficulty)); ok {
			answered = true
			quests = make(map[string]task.QuestState, len(v.Quests))
			for q, st := range v.Quests {
				quests[q] = st
			}
		}
	}
	// The reader's word can lag the pack: what the task layer proxies from the pack and the kills counts here too.
	held := map[string]int{}
	r.scanQuestItems(s, held)
	raise := func(q string, st task.Stage) {
		if cur, ok := quests[q]; !ok || cur.Stage < st {
			if quests == nil {
				quests = map[string]task.QuestState{}
			}
			quests[q] = task.QuestState{Stage: st, Raw: cur.Raw}
		}
	}
	// The Cube has no quest word and the Staff's "cleared" bit is not proven (review 2026-12-13): the items are the evidence.
	// The reader's Cleared for the Staff is taken back to Started unless the Staff is held (pack, worn or stash) or placed.
	if st, ok := quests[task.QStaff]; ok && st.Stage == task.StageCleared {
		quests[task.QStaff] = task.QuestState{Stage: task.StageStarted, Raw: st.Raw, Ev: st.Ev}
	}
	if held[task.ItemCube] > 0 {
		raise(task.QCube, task.StageDone)
	}
	if held[task.ItemStaff] > 0 || r.staffInStash(s) {
		raise(task.QStaff, task.StageCleared)
	}
	if r.killedBoss(task.BossRadament) {
		raise(task.QRadament, task.StageCleared)
	}
	g := newGateReading(quests, p.Skills, func(name string) (int, bool) {
		if r.e.Data == nil {
			return 0, false
		}
		sk := r.e.Data.SkillByName(name)
		if sk == nil {
			return 0, false
		}
		return sk.ID, true
	})
	if !answered {
		// no quest reader: only what the pack proves is known, every other quest (Duriel untouched or not) stays unknown
		known := g.Quest
		g.Quest = func(n string) (task.Stage, bool) {
			if _, ok := quests[n]; !ok {
				return task.StageNone, false
			}
			return known(n)
		}
	}
	return g
}

// staffInStash: the Horadric Staff lies in the stash (the pack scan reads the pack and worn only).
func (r *Runner) staffInStash(s *d2.Snapshot) bool {
	if r.d.Catalog == nil || s.Inventory == nil {
		return false
	}
	for i := range s.Inventory.Items {
		u := &s.Inventory.Items[i]
		if u.Item == nil || u.Item.Where != d2.ContStash {
			continue
		}
		if m, ok := r.d.Catalog.Item(u.Class); ok && questItemCodes[m.Code] == task.ItemStaff {
			return true
		}
	}
	return false
}

func newGateReading(quests map[string]task.QuestState, skills []d2.Skill, skillID func(name string) (int, bool)) *GateReading {
	return &GateReading{
		// a reader that answered knows an untouched quest too (the view leaves it out): not started, hence open
		Quest: func(n string) (task.Stage, bool) {
			q, ok := quests[n]
			return q.Stage, ok || quests != nil
		},
		Has: func(c string) bool {
			name, ok := gateCaps[c]
			id, known := skillID(name)
			if !ok || !known {
				return false
			}
			for _, k := range skills {
				if k.ID == id && k.Effective() > 0 {
					return true
				}
			}
			return false
		},
	}
}
