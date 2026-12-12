package bot

import (
	"context"
	"log/slog"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/task"
)

// The Smith's run ends by the hero's own town portal again and again (51 attempts in an earned-hero run). Each own exit
// is counted against the budget of the Smith's encounter row (found through the real boss-name lookup, the name the quest
// plan passes): the log names the count and the budget.
func TestKillBossCountsOwnExits(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		t.Run(class.String(), func(t *testing.T) {
			a, bw := bossRig(t, class, 0)
			buf := &lockedBuf{}
			a.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
			bw.g.r.d.Task.Boss = func(context.Context, string) error { return ErrPortalOpened }
			for i := 0; i < 3; i++ {
				delete(a.r.bossStart, task.BossSmith) // the restart gap is not under test
				if err := a.KillBoss(context.Background(), task.BossSmith); err == nil {
					t.Fatal("kill step reported done")
				}
			}
			if !strings.Contains(buf.String(), "own exit 3/3") {
				t.Fatalf("third own exit not counted against budget 3:\n%s", buf.String())
			}
		})
	}
}

// A cancelled run that was no own exit (a pause) is no attempt.
func TestKillBossPauseIsNoOwnExit(t *testing.T) {
	a, bw := bossRig(t, d2.Sorceress, 0)
	buf := &lockedBuf{}
	a.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
	bw.g.r.d.Task.Boss = func(ctx context.Context, _ string) error { return ctx.Err() }
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(errPause)
	delete(a.r.bossStart, task.BossSmith)
	_ = a.KillBoss(ctx, task.BossSmith)
	if strings.Contains(buf.String(), "own exit") {
		t.Fatal("a pause counted")
	}
}
