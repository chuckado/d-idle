package bot

import (
	"fmt"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/questboard"
)

// Card bosscap (docs/research/earned-hero-broke-2026-12-10.md fix 2): a hero that keeps failing one optional quest draws no
// boss purse from the stash for it. Two classes. On the old code the purse stayed 3000 after any number of failures.
func TestBossPurseStopsAfterRepeatedFailuresOnAnOptionalQuest(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			g, x, _ := smBoardRig(t, class, nil)
			g.r.e.Tune.Boss.AndarielHold = 0
			var got string
			g.r.d.Town = profilePlanner{Townsman: g.r.d.Town, got: &got}
			g.w.set(func(w *world) { w.class = class; w.level = 20 })
			g.r.poll()
			const den, clr = "den_of_evil", "clear_den" // kind optional in data/questboard/act1.json
			if err := x.Accept(den, clr); err != nil {
				t.Fatal(err)
			}
			if p := g.r.bossPurse(); p != 3000 {
				t.Fatalf("purse %d before any failure, want 3000", p)
			}
			d := questboard.Decision{Quest: den, Chunk: clr}
			for i := 1; i <= 12; i++ {
				x.Report(d, questboard.StepResult{Outcome: questboard.StepFailed, Why: fmt.Sprintf("kit short %d", i)})
			}
			if p := g.r.bossPurse(); p != 0 {
				t.Fatalf("purse %d after 12 failed slices of an optional quest, want 0", p)
			}
			x.Unblock(den, clr) // the player's Try again
			x.Accept(den, clr)
			if p := g.r.bossPurse(); p != 3000 {
				t.Fatalf("purse %d after Try again, want 3000", p)
			}
		})
	}
}
