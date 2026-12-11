package bot

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/plandata"
)

// gatedPlan is a plan whose class steps hold a plain band at area 1 and a gated band at area 2 (clvl 31-45).
func gatedPlan(class string) *Plan {
	p := &Plan{Areas: map[int]AreaInfo{1: {Name: "a"}, 2: {Name: "b"}}, Steps: map[string][]Step{}, ClassSteps: map[string]map[string][]Step{
		"normal": {class: {{Area: 1, EnterLvl: 31, LeaveLvl: 45}}}}}
	p.Gated = map[string]map[string][]gatedStep{"normal": {class: {{ID: "gated", Gates: plandata.Gates{MinFire: 50, MinLife: 300},
		Step: Step{Area: 2, EnterLvl: 31, LeaveLvl: 45}}}}}
	return p
}

func snapWith(fire, life int) *d2.Snapshot {
	return &d2.Snapshot{Player: &d2.Player{MaxLife: life, Resist: d2.Resists{Fire: fire}}}
}

func TestFarmGatesRuntimePick(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		p := gatedPlan(class)
		pick := func(s *d2.Snapshot) int {
			st, ok := p.Pick("normal", 35, PickOptions{Class: class, Hero: farmHero(s), FullKit: true, Merc: true})
			if !ok {
				t.Fatalf("%s: no pick", class)
			}
			return st.Area
		}
		if got := pick(snapWith(49, 400)); got != 1 {
			t.Errorf("%s low resist: area %d, want 1", class, got)
		}
		if got := pick(snapWith(50, 300)); got != 2 {
			t.Errorf("%s gates met: area %d, want 2", class, got)
		}
	}
}

func TestFarmGatesMissingReaderFailsClosed(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	defer slog.SetDefault(old)
	warnedGate.Delete("gated")
	p := gatedPlan("sorceress")
	for i := 0; i < 3; i++ {
		st, ok := p.Pick("normal", 35, PickOptions{Class: "sorceress", Hero: farmHero(&d2.Snapshot{Player: &d2.Player{}}), FullKit: true})
		if !ok || st.Area != 1 {
			t.Fatalf("no reading: %+v ok=%v, want the previous band", st, ok)
		}
	}
	if n := strings.Count(buf.String(), "band=gated"); n != 1 {
		t.Fatalf("want one log line naming the gate, got %d: %q", n, buf.String())
	}
}
