package bot

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

type planTown struct {
	Townsman
	got []ChorePlan
}

func (p *planTown) Chores(ctx context.Context, plan ChorePlan) (ChoreReport, error) {
	p.got = append(p.got, plan)
	return p.Townsman.Chores(ctx, plan)
}

// Card andykit: a hero tapped into Andariel at clvl 13 (below the level antidotesWanted starts at) ran the gate's chores,
// bought no antidote and parked the quest (lab run level.fresh-andariel-sorc-a seed 2711). The gate's chores buy the
// Andariel stock at any level; plain task chores at that level still buy none. Sorceress and Paladin.
func TestGateChoresBuyAntidotesBelowTheKitLevel(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g := newRig(t)
		g.r.e.Tune.Quests.AndarielGateLevel = 0 // the data row (18): the default gate level is 11 since card deathrules
		pt := &planTown{Townsman: g.r.d.Town}
		g.r.d.Town = pt
		setSnap(g.r, &d2.Snapshot{Player: &d2.Player{Class: class, Level: 13, Difficulty: d2.Normal}})
		if n := g.r.antidotesWanted(); n != 0 {
			t.Fatalf("%v: setup: clvl 13 wants %d antidotes, want 0 (below the kit level)", class, n)
		}
		acts := taskActs{r: g.r}
		if err := acts.Chores(context.Background()); err != nil {
			t.Fatal(err)
		}
		if err := acts.Chores(task.WithAntidotes(context.Background(), 2)); err != nil {
			t.Fatal(err)
		}
		if len(pt.got) != 2 {
			t.Fatalf("%v: %d chores calls", class, len(pt.got))
		}
		if pt.got[0].Antidotes != 0 {
			t.Errorf("%v: plain task chores buy %d antidotes at clvl 13, want 0", class, pt.got[0].Antidotes)
		}
		if want := g.r.antidoteStock(); pt.got[1].Antidotes != want || want < 2 {
			t.Errorf("%v: gate chores buy %d antidotes, want the stock %d (at least the gate's 2)", class, pt.got[1].Antidotes, want)
		}
	}
}
