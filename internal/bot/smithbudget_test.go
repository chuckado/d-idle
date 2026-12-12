package bot

import (
	"context"
	"testing"

	"d2lod-bot/internal/boss"
	"d2lod-bot/internal/d2"
)

// The Smith's run ends by the hero's own town portal again and again (51 attempts in an earned-hero run): the third own
// exit spends the encounter row's ownExitBudget and flags the boss for the board adapter, which parks the chunk.
func TestKillBossCountsOwnExits(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			a, bw := bossRig(t, class, 0)
			bw.g.r.d.Task.Boss = func(context.Context, string) error { return ErrPortalOpened }
			r := a.r
			if boss.OwnExitBudget(boss.NameSmith) != 3 {
				t.Fatalf("budget %d", boss.OwnExitBudget(boss.NameSmith))
			}
			for i := 1; i <= 5; i++ {
				delete(r.bossStart, boss.NameSmith) // the restart gap is not under test
				if err := a.KillBoss(context.Background(), boss.NameSmith); err == nil {
					t.Fatal("kill step reported done")
				}
				if spent := r.loop.bossSpent == boss.NameSmith; spent != (i >= 3) {
					t.Fatalf("after exit %d: spent=%v", i, spent)
				}
			}
		})
	}
}

// A cancelled run that was no own exit (a pause) is no attempt.
func TestKillBossPauseIsNoOwnExit(t *testing.T) {
	a, bw := bossRig(t, d2.Sorceress, 0)
	bw.g.r.d.Task.Boss = func(ctx context.Context, _ string) error { return ctx.Err() }
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(errPause)
	delete(a.r.bossStart, boss.NameSmith)
	_ = a.KillBoss(ctx, boss.NameSmith)
	if a.r.loop.bossExits[boss.NameSmith] != 0 {
		t.Fatal("a pause counted")
	}
}
