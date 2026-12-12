package main

import (
	"testing"

	"d2lod-bot/internal/task"
)

// The Blood Raven word after the kill, before and after Kashya's reward, through the real reader (rogue claim gate).
func TestBurialWordStages(t *testing.T) {
	for _, tc := range []struct {
		word uint16
		want task.Stage
	}{
		{0x0010, task.StageStarted},
		{0x2012, task.StageCleared}, // V d2d-quest-save-reader-2026-12-07: word after the kill, reward pending
		{0x2011, task.StageDone},    // V provingground-act1more-2026-11-20
	} {
		r := newSaveQuestReader(func() string { return "" }, func() string { return "" })
		r.mem = fakeMem{words: map[string]uint16{"sisters_burial_grounds": tc.word}}
		v, ok := r.Read(0)
		if !ok || v.Quests[task.QBurial].Stage < tc.want || (tc.want == task.StageCleared && v.Quests[task.QBurial].Stage != tc.want) {
			t.Errorf("word 0x%04x: stage %v ok %v, want %v", tc.word, v.Quests[task.QBurial].Stage, ok, tc.want)
		}
	}
}
