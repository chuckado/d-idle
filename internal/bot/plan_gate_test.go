package bot

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/task"
)

const (
	areaSanctuary = 74
	skTeleportID  = 54 // the id the fake table answers; the production lookup is by name
)

func gateSkillID(name string) (int, bool) {
	if name == "Teleport" {
		return skTeleportID, true
	}
	return 0, false
}

// farmReady are the quests of a hero that has done the Cube, the Staff and Radament and has not killed Duriel.
func farmReady() map[string]task.QuestState {
	return map[string]task.QuestState{
		task.QCube:     {Stage: task.StageDone},
		task.QStaff:    {Stage: task.StageCleared},
		task.QRadament: {Stage: task.StageCleared},
		task.QDuriel:   {Stage: task.StageStarted},
	}
}

func withoutDuriel() map[string]task.QuestState {
	q := farmReady()
	delete(q, task.QDuriel)
	return q
}

func hasArea(steps []Step, area int) bool {
	for _, s := range steps {
		if s.Area == area {
			return true
		}
	}
	return false
}

// The shipped Normal Sanctuary row carries the gate; with every part met it is offered, and each missing part (Cube, resist,
// Teleport, Duriel done, no reading) takes it out. The Sorceress (Teleport) passes, the Paladin (no Teleport skill) does not.
func TestSanctuaryRowIsGated(t *testing.T) {
	p, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	hero := &plandata.HeroStats{Fire: 35, Cold: 40, Lightning: 30, MaxLife: 400}
	sorc := newGateReading(farmReady(), []d2.Skill{{ID: skTeleportID, Level: 1}}, gateSkillID)
	pally := newGateReading(farmReady(), []d2.Skill{{ID: 99, Level: 5}}, gateSkillID)
	noCube := farmReady()
	delete(noCube, task.QCube)
	durielDead := farmReady()
	durielDead[task.QDuriel] = task.QuestState{Stage: task.StageCleared}
	lowRes := &plandata.HeroStats{Fire: 35, Cold: 29, Lightning: 30, MaxLife: 400}
	cases := []struct {
		name string
		hero *plandata.HeroStats
		g    *GateReading
		want bool
	}{
		{"sorceress, all met", hero, sorc, true},
		{"paladin, no teleport", hero, pally, false},
		{"no cube", hero, newGateReading(noCube, []d2.Skill{{ID: skTeleportID, Level: 1}}, gateSkillID), false},
		{"duriel done", hero, newGateReading(durielDead, []d2.Skill{{ID: skTeleportID, Level: 1}}, gateSkillID), false},
		{"duriel untouched", hero, newGateReading(withoutDuriel(), []d2.Skill{{ID: skTeleportID, Level: 1}}, gateSkillID), true},
		{"no quest reader", hero, newGateReading(nil, []d2.Skill{{ID: skTeleportID, Level: 1}}, gateSkillID), false},
		{"cold 29", lowRes, sorc, false},
		{"no hero reading", nil, sorc, false},
		{"no gate reading", hero, nil, false},
	}
	for _, c := range cases {
		for _, class := range []string{"sorceress", ""} {
			got := hasArea(p.stepsOpt("normal", PickOptions{Class: class, Hero: c.hero, Gate: c.g}), areaSanctuary)
			// "" is the shipped rows as a class without its own plan reads them (the Paladin's v3 plan has no Sanctuary row)
			if got != c.want {
				t.Errorf("%s (class %q): Sanctuary offered %v, want %v", c.name, class, got, c.want)
			}
		}
	}
}

// The gate is data and class-free: the same row passes for any class that knows the capability's skill.
func TestStepGateByCapability(t *testing.T) {
	g := &StepGate{Needs: []string{"teleport"}}
	rd := func(skills ...d2.Skill) *GateReading { return newGateReading(nil, skills, gateSkillID) }
	if !g.met(nil, rd(d2.Skill{ID: skTeleportID, Level: 1})) {
		t.Error("a hero that knows Teleport fails the gate")
	}
	if g.met(nil, rd(d2.Skill{ID: 7, Level: 20})) || g.met(nil, rd()) {
		t.Error("a hero without Teleport passes the gate")
	}
	if g.met(nil, rd(d2.Skill{ID: skTeleportID})) {
		t.Error("a skill at level 0 counts")
	}
}

// min_clvl raises the entry level; a row without a gate is unchanged; an unknown capability or key is a load error that names it.
func TestStepGateLoadAndEntry(t *testing.T) {
	s := Step{EnterLvl: 22, LeaveLvl: 26, Gate: &StepGate{MinClvl: 24}}
	if got := s.entry(PickOptions{Merc: true}); got != 24 {
		t.Errorf("entry %d, want 24", got)
	}
	if got := (Step{EnterLvl: 22}).entry(PickOptions{Merc: true}); got != 22 {
		t.Errorf("ungated entry %d, want 22", got)
	}
	for _, bad := range []string{`{"needs":["flight"]}`, `{"quests_clear":["x"]}`} {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "progression-normal.json"), []byte(`{"normal":[{"area":74,"enter_clvl":22,"leave_clvl":26,"gate":`+bad+`}]}`), 0o644)
		_, err := LoadPlan(dir)
		if err == nil || !(strings.Contains(err.Error(), "flight") || strings.Contains(err.Error(), "quests_clear")) {
			t.Errorf("gate %s: err %v, want one naming the problem", bad, err)
		}
	}
}

// The picker logs one "farm gate" line per area when the answer changes; the Proving Ground rows labstat.sanctuary.* assert on it.
func TestFarmGateLine(t *testing.T) {
	p, err := LoadPlan("")
	if err != nil {
		t.Fatal(err)
	}
	var buf strings.Builder
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	defer slog.SetDefault(old)
	lastFarmGate.Delete(areaSanctuary)
	sorc := newGateReading(farmReady(), []d2.Skill{{ID: skTeleportID, Level: 1}}, gateSkillID)
	hi := &plandata.HeroStats{Fire: 30, Cold: 30, Lightning: 30, MaxLife: 400}
	lo := &plandata.HeroStats{MaxLife: 400}
	p.stepsOpt("normal", PickOptions{Class: "sorceress", Hero: hi, Gate: sorc})
	p.stepsOpt("normal", PickOptions{Class: "sorceress", Hero: hi, Gate: sorc}) // same answer: no second line
	p.stepsOpt("normal", PickOptions{Class: "sorceress", Hero: lo, Gate: sorc})
	out := buf.String()
	if n := strings.Count(out, "farm gate: area=74 open=true"); n != 1 {
		t.Errorf("open=true lines: %d, want 1\n%s", n, out)
	}
	if !strings.Contains(out, "farm gate: area=74 open=false parts=resist=0/30") {
		t.Errorf("no open=false line with the resist part\n%s", out)
	}
}
