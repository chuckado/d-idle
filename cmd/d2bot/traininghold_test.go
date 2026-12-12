package main

import (
	"encoding/json"
	"strings"
	"testing"

	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/task"
	"d2lod-bot/internal/watch"
)

func TestTrainingNeedWordsTheGuardNumbers(t *testing.T) {
	const why = "route guard (no merc, clvl 4 < 10)"
	for _, c := range []struct {
		name  string
		w     task.World
		want  string
		shown bool
	}{
		{"barbarian clvl 4 no merc", task.World{Difficulty: "normal", Level: 4, RouteMinLevel: 10, RouteMinLevelMerc: 10}, "Training: Sisters to the Slaughter opens at clvl 10 (you are clvl 4)", true},
		{"sorceress clvl 7 merc hired", task.World{Difficulty: "normal", Level: 7, HasMerc: true, RouteMinLevel: 10, RouteMinLevelMerc: 10}, "Training: Sisters to the Slaughter opens at clvl 10 (you are clvl 7)", true},
		{"clvl 10 clears", task.World{Difficulty: "normal", Level: 10, RouteMinLevel: 10, RouteMinLevelMerc: 10}, "", false},
	} {
		lv, closed := task.RouteLevelClosed(c.w)
		if closed != c.shown {
			t.Fatalf("%s: closed %v", c.name, closed)
		}
		if !closed {
			continue
		}
		n, ok := trainingNeed("Sisters to the Slaughter", why, lv)
		if !ok || n.Text != c.want || n.Kind != "info" || n.Sev != "info" || len(n.Actions) != 0 {
			t.Errorf("%s: %+v", c.name, n)
		}
	}
	if _, ok := trainingNeed("X", "is open", task.RouteLevel{Level: 1, Floor: 10}); ok {
		t.Error("a hold that is not the road guard must not show the line")
	}
}

// blockedEnv is a quest env whose chunks are not ready for a stated reason (the board shows it as the chunk's Missing text).
type blockedEnv struct {
	*questboard.Fake
	why string
}

func (e blockedEnv) Chunk(q questboard.Quest, c questboard.Chunk) questboard.ChunkFact {
	cf := e.Fake.Chunk(q, c)
	cf.Missing = e.why
	return cf
}

// trainingRows builds the real board (Exec + Desk) holding the first quest back for boardWhy, runs the registered glance
// extensions with the road guard at clvl and returns the Needs rows.
func trainingRows(t *testing.T, class string, clvl int, boardWhy string) ([]watch.GlanceNeed, string) {
	t.Helper()
	b, err := questboard.Load()
	if err != nil {
		t.Fatal(err)
	}
	st, err := questboard.Open(b, t.TempDir(), "Testy")
	if err != nil {
		t.Fatal(err)
	}
	f := questboard.NewFake(b, class, clvl)
	opt := questboard.DefaultAutoOptions()
	opt.All = true
	x := questboard.NewExec(b, st, blockedEnv{f, boardWhy}, f, questboard.Options{Enabled: true, Auto: opt})
	if _, err := x.AutoTick(questboard.AutoInput{Calm: true, Level: clvl}); err != nil {
		t.Fatal(err)
	}
	desk := questboard.NewDesk(b, questboard.DeskConfig{Exec: func() (*questboard.Exec, *questboard.Store) { return x, st }, Class: func() string { return class }})
	w := task.World{Difficulty: "normal", Level: clvl, RouteMinLevel: 10, RouteMinLevelMerc: 10}
	var src watch.GlanceSources
	deps := glanceDeps{Quests: func() *questboard.Desk { return desk }, RouteLevel: func() (task.RouteLevel, bool) { return task.RouteLevelClosed(w) }}
	for _, ex := range glanceExtra {
		ex(&src, deps)
	}
	if src.Needs == nil {
		t.Fatal("no Needs source registered")
	}
	title, _, _ := desk.NoReadyHold()
	return src.Needs(), title
}

func trainRowsOnly(rows []watch.GlanceNeed, _ string) []watch.GlanceNeed { return rows }

func trainingRow(rows []watch.GlanceNeed) *watch.GlanceNeed {
	for i := range rows {
		if strings.HasPrefix(rows[i].ID, "training:") {
			return &rows[i]
		}
	}
	return nil
}

func TestTrainingRowThroughTheGlanceWire(t *testing.T) {
	const guard = "route guard (no merc, clvl 4 < 10)"
	for _, class := range []string{"Barbarian", "Sorceress"} {
		rows, holdTitle := trainingRows(t, class, 4, guard)
		n := trainingRow(rows)
		if n == nil {
			t.Fatalf("%s clvl 4: no training row in %+v", class, rows)
		}
		if want := "Training: " + holdTitle + " opens at clvl 10 (you are clvl 4)"; holdTitle == "" || n.Text != want || n.Kind != "info" || len(n.Actions) != 0 {
			t.Errorf("%s: %+v", class, n)
		}
		if raw, err := json.Marshal(rows); err != nil || !strings.Contains(string(raw), "opens at clvl 10 (you are clvl 4)") {
			t.Errorf("%s: json %s %v", class, raw, err)
		}
		if n := trainingRow(trainRowsOnly(trainingRows(t, class, 10, guard))); n != nil {
			t.Errorf("%s clvl 10: guard open, row stays: %+v", class, n)
		}
		if n := trainingRow(trainRowsOnly(trainingRows(t, class, 4, "a gem is missing"))); n != nil {
			t.Errorf("%s: a hold for another reason shows %+v", class, n)
		}
	}
}
