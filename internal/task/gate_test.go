package task_test

import (
	"strings"
	"testing"

	"d2lod-bot/internal/task"
)

// The Soaky log 11:05 to 11:12 (soak-analysis R1): clvl 6, belt 0 refuses; kit and clvl 8 allows.
func TestBossGateTable(t *testing.T) {
	kit := func(mut func(*task.World)) task.World {
		w := task.World{Level: 8, Potions: 4, HasTP: true, ManaPotions: 4, Caster: true, Gold: 300}
		if mut != nil {
			mut(&w)
		}
		return w
	}
	cases := []struct {
		name  string
		quest string
		w     task.World
		ready bool
	}{
		{"soaky 11:06 clvl 6 belt 0", task.QBurial, task.World{Level: 6, HasTP: true, Caster: true}, false},
		{"clvl 7 full kit", task.QBurial, kit(func(w *task.World) { w.Level = 7 }), false},
		{"clvl 8 full kit", task.QBurial, kit(nil), true},
		{"clvl 8 belt 0", task.QBurial, kit(func(w *task.World) { w.Potions = 0 }), false},
		{"clvl 8 no TP", task.QBurial, kit(func(w *task.World) { w.HasTP = false }), false},
		{"caster without mana potions", task.QBurial, kit(func(w *task.World) { w.ManaPotions = 0 }), false},
		{"melee needs no mana potions", task.QBurial, kit(func(w *task.World) { w.ManaPotions, w.Caster = 0, false }), true},
		{"sorc clvl 8 waits for 11", task.QBurial, kit(func(w *task.World) { w.BRHigh = true }), false},
		{"sorc clvl 9 waits for 11", task.QBurial, kit(func(w *task.World) { w.BRHigh, w.Level = true, 9 }), false},
		{"sorc clvl 10 waits for 11", task.QBurial, kit(func(w *task.World) { w.BRHigh, w.Level = true, 10 }), false},
		{"sorc clvl 11 kit", task.QBurial, kit(func(w *task.World) { w.BRHigh, w.Level = true, 11 }), true},
		{"sorc clvl 11 three mana potions", task.QBurial, kit(func(w *task.World) { w.BRHigh, w.Level, w.ManaPotions = true, 11, 3 }), false},
		{"paladin clvl 8 no mana potions", task.QBurial, kit(func(w *task.World) { w.ManaPotions, w.Caster = 0, false }), true},
		{"paladin clvl 7 stays out", task.QBurial, kit(func(w *task.World) { w.Level, w.ManaPotions, w.Caster = 7, 0, false }), false},
		{"paladin 3 healing", task.QBurial, kit(func(w *task.World) { w.Potions, w.ManaPotions, w.Caster = 3, 0, false }), false},
		{"gold 249", task.QBurial, kit(func(w *task.World) { w.Gold = 249 }), false},
		{"gold 250", task.QBurial, kit(func(w *task.World) { w.Gold = 250 }), true},
		{"one portal scroll", task.QBurial, kit(func(w *task.World) { w.TPKnown, w.TPCharges = true, 1 }), false},
		{"tome 2 charges", task.QBurial, kit(func(w *task.World) { w.TPKnown, w.TPCharges = true, 2 }), true},
		{"wait level after a failure", task.QBurial, kit(func(w *task.World) { w.BRWaitLevel = 9 }), false},
		{"knobs raise the floor", task.QBurial, kit(func(w *task.World) { w.BR = task.BRKnobs{MeleeLevel: 10} }), false},
		{"smith clvl 8 kit", task.QTools, kit(nil), true},
		{"countess clvl 13", task.QTower, kit(func(w *task.World) { w.Level = 13 }), false},
		{"andariel 3 potions", task.QAndariel, kit(func(w *task.World) { w.Level = 22; w.Potions = 3; w.ManaPotions = 3 }), false},
		{"andariel full", task.QAndariel, kit(func(w *task.World) { w.Level = 22; w.ManaPotions = 3; w.Gold = 0 }), true},
	}
	for _, c := range cases {
		g, ok := task.GateFor(c.quest)
		if !ok {
			t.Fatalf("no gate for %s", c.quest)
		}
		if why := g.NotReady(c.w); (why == "") != c.ready {
			t.Errorf("%s: NotReady = %q, want ready=%v", c.name, why, c.ready)
		}
	}
}

// The planner never hands Blood Raven to the executor below the floor, and a kit-less character at the floor gets a
// chores insert from the step's Ready, never the fight.
func TestBurialGateInPlanAndReady(t *testing.T) {
	c := task.NormalAct1(task.Act1Options{SkipTools: true, SkipTower: true})
	base := func(lvl, pots int, tp bool) task.World {
		return task.World{Act: 1, Level: lvl, Potions: pots, HasTP: tp, Gold: 300, Quests: map[string]task.QuestState{
			task.QDen: {Stage: task.StageDone}}}
	}
	if p := c.Plan(base(6, 0, true), nil); p.Group == task.QBurial || p.ID != "level.8" {
		t.Errorf("clvl 6 belt 0 plan %q group %q, want level.8", p.ID, p.Group)
	}
	if p := c.Plan(base(7, 9, true), nil); p.Group == task.QBurial {
		t.Errorf("clvl 7 plan %q", p.ID)
	}
	p := c.Plan(base(8, 0, true), nil)
	if p.Group != task.QBurial {
		t.Fatalf("clvl 8 plan %q", p.ID)
	}
	var travel task.Step
	for _, n := range p.Nodes {
		if n.Step.ID == "quest.sisters_burial/to-burial" {
			travel = n.Step
		}
	}
	if f := travel.Ready(base(8, 0, true)); f == nil || f.Kind != task.KindResource || len(f.Insert) != 1 {
		t.Errorf("belt 0 at the floor: %v", f)
	}
	if f := travel.Ready(base(8, 4, true)); f != nil {
		t.Errorf("clvl 8 with kit faulted: %v", f)
	}
}

// COMBATLOOP kit gate: the Barracks walk (Monastery Gate border deaths, attempt 11: 2 potions, no scroll) is not started
// with a short kit; the step's Ready inserts a chores trip, it is a planning block and no fault of the quest.
func TestBarracksKitGate(t *testing.T) {
	var travel task.Step
	for _, n := range task.Handler(task.QTools) {
		if n.Step.ID == "quest."+task.QTools+"/to-barracks" {
			travel = n.Step
		}
	}
	if travel.ID == "" {
		t.Fatal("no barracks step")
	}
	w := task.World{Act: 1, Level: 11, Potions: 2, HasTP: false, ManaPotions: 2, Caster: true}
	if f := travel.Ready(w); f == nil || f.Kind != task.KindResource || len(f.Insert) != 1 {
		t.Fatalf("2 potions, no scroll: %v", f)
	}
	w.Potions, w.HasTP = 4, true
	if f := travel.Ready(w); f != nil {
		t.Fatalf("full kit faulted: %v", f)
	}
	w.ManaPotions = 0
	if f := travel.Ready(w); f == nil {
		t.Fatal("a caster without mana potions went")
	}
}

// Blood Raven plan rules: a Sorceress levels to 11 before the quest, a short purse is a danger fault (the planner levels
// and farms, a chores trip would buy nothing) while a short kit is a chores insert.
func TestBurialClassFloorAndGoldFault(t *testing.T) {
	c := task.NormalAct1(task.Act1Options{SkipTools: true, SkipTower: true})
	w := task.World{Act: 1, Level: 8, Potions: 5, HasTP: true, Gold: 400, BRHigh: true, Caster: true, ManaPotions: 4,
		Quests: map[string]task.QuestState{task.QDen: {Stage: task.StageDone}}}
	if p := c.Plan(w, nil); p.ID != "level.11" {
		t.Errorf("sorceress clvl 8 plan %q, want level.11", p.ID)
	}
	w.BRHigh = false
	if p := c.Plan(w, nil); p.Group != task.QBurial {
		t.Errorf("necromancer clvl 8 plan %q, want the quest", p.ID)
	}
	var travel task.Step
	for _, n := range c.Plan(w, nil).Nodes {
		if n.Step.ID == "quest.sisters_burial/to-burial" {
			travel = n.Step
		}
	}
	w.Gold = 100
	if f := travel.Ready(w); f == nil || f.Kind != task.KindDanger || len(f.Insert) != 0 {
		t.Errorf("gold 100: %+v", f)
	}
	w.Gold, w.ManaPotions = 400, 0
	if f := travel.Ready(w); f == nil || f.Kind != task.KindResource || len(f.Insert) != 1 {
		t.Errorf("no mana potions: %+v", f)
	}
}

// BRFIX: Blood Raven skipped in Act 1 (gold or kit short) must not be planned again once the character is in Act 2.
func TestBloodRavenNotRetriedFromAct2(t *testing.T) {
	c := task.NormalAct1(task.Act1Options{SkipTools: true, SkipTower: true})
	w := task.World{Act: 2, Level: 16, Gold: 0, Potions: 4, HasTP: true, Quests: map[string]task.QuestState{
		task.QDen: {Stage: task.StageDone}, task.QAndariel: {Stage: task.StageDone}, task.QAct1Done: {Stage: task.StageDone}}}
	if p := c.Plan(w, nil); p.Group == task.QBurial || p.Stuck {
		t.Errorf("act 2 plan %q group %q stuck=%v: Blood Raven must be skipped, not retried", p.ID, p.Group, p.Stuck)
	}
	w.Act, w.Quests[task.QAct1Done] = 1, task.QuestState{}
	w.Quests[task.QAndariel] = task.QuestState{}
	w.Gold = 300
	if p := c.Plan(w, nil); p.Group != task.QBurial {
		t.Errorf("act 1 with gold and kit: plan %q, want Blood Raven", p.ID)
	}
}

// The boss kit (supply profile "andariel", V live 2026-11-24: the hero re-entered the lair with 3 belt potions): the route guard
// that holds the Andariel chunk ("route guard (3 healing potions < 4)", kit-only so a chores trip restocks) reads the plan's 8
// healing: it stays closed below 8 in belt and pack and opens at 8. Two classes (caster and melee).
func TestRouteKitHoldsBelowTheBossKit(t *testing.T) {
	for _, caster := range []bool{true, false} {
		w := task.World{Level: 22, RouteMinLevel: 10, HasTP: true, Caster: caster, ManaPotions: 3,
			KitPlan: &task.KitPlan{Healing: 8, Mana: 3, Portals: 1}}
		w.Potions = 7
		if why := task.RouteKitWhy(w); why == "" {
			t.Errorf("caster=%v: 7 healing potions opened the road", caster)
		}
		w.Potions = 8
		if why := task.RouteKitWhy(w); why != "" {
			t.Errorf("caster=%v: 8 healing potions held the road: %q", caster, why)
		}
	}
}

// The plan row raises the Andariel wall (level, potions, antidotes) above the knob floor and the flat 4 potions; an unknown
// class holds with the error text; with the plan off nothing changes.
func TestAndarielWallFromPlan(t *testing.T) {
	base := task.World{Level: 12, Potions: 4, HasTP: true, ManaPotions: 4, Caster: true, Gold: 300, Antidotes: 3,
		AndarielMinLevel: 11, AndarielHold: false}
	g, _ := task.GateFor(task.QAndariel)
	if why := g.NotReady(base); strings.Contains(why, "clvl") || strings.Contains(why, "healing") {
		t.Fatalf("plan off: %q", why)
	}
	on := base
	on.AndarielPlan = task.AndarielPlan{On: true, Level: 18, LevelMerc: 17, Potions: 6, Antidotes: 3}
	if why := g.NotReady(on); !strings.Contains(why, "clvl 12 < 18") {
		t.Errorf("level: %q", why)
	}
	on.Level = 18
	if why := g.NotReady(on); !strings.Contains(why, "4 healing potions < 6") {
		t.Errorf("potions: %q", why)
	}
	on.Potions, on.Antidotes = 6, 1
	if why := g.NotReady(on); !strings.Contains(why, "1 antidotes < 3") {
		t.Errorf("antidotes: %q", why)
	}
	bad := base
	bad.AndarielPlan = task.AndarielPlan{On: true, Err: `unknown class "x"`}
	if why := g.NotReady(bad); !strings.Contains(why, `unknown class "x"`) {
		t.Errorf("err: %q", why)
	}
}
