package d2dsrc

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/leveler"
)

// The d2d reader fills Player.Resist with the char panel value (penalty and cap applied; docs/research/
// player-resist-raw-vs-displayed-2026-12-11.md, V-d2d). The fixture hero is a Nightmare Sorceress showing fire 20 and
// cold -10, i.e. raw 60 and 30. The leveler gate must undo the penalty once and add it once: post-penalty = shown.
func TestD2DResistIsNotPenalisedTwice(t *testing.T) {
	_, c := startScript(t, lateReplies(t))
	res, err := New(c, Options{Tables: fakeTables{}, Logf: quiet}).Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	p := res.Snap.Player
	if p.Difficulty != d2.Nightmare || p.Resist.Fire != 20 || p.Resist.Cold != -10 {
		t.Fatalf("fixture changed: %v fire %d cold %d", p.Difficulty, p.Resist.Fire, p.Resist.Cold)
	}
	if raw := leveler.RawResists(p); raw.Fire != 60 || raw.Cold != 30 {
		t.Errorf("RawResists fire %d cold %d, want raw 60 and 30 (shown 20 and -10 minus the Nightmare penalty -40)", raw.Fire, raw.Cold)
	}
	d := leveler.ResistGate(d2.Nightmare, leveler.RawResists(p))
	if d.Post[0] != 20 || d.Post[1] != -10 {
		t.Errorf("ResistGate post-penalty fire %d cold %d, want the shown 20 and -10 (a second penalty gives -20 and -50)", d.Post[0], d.Post[1])
	}
}
