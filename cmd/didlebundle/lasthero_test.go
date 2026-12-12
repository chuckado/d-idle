package main

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The packaged app reopens on the hero the player last switched to (active-char, written by the switcher), not on the
// first hero ever typed into the wizard (didle.json "name"). An explicit --name still wins.
func TestRunResumesLastPlayedHero(t *testing.T) {
	d, _, out, errb, game := setupMachine(t)
	d.SaveDirs = []string{t.TempDir()}
	root := filepath.Dir(d.Exe)
	for _, n := range []string{"Holy", "Barb"} { // Paladin first, Barbarian played last
		writeFile(t, filepath.Join(root, "data", "save", n+".d2s"), "x", 0o644)
	}
	writeFile(t, filepath.Join(root, "data", "didle.json"), `{"game":`+strconv.Quote(game)+`,"name":"Holy"}`, 0o600)
	active := filepath.Join(root, "data", "instances", "i0", "active-char")
	writeFile(t, active, "Barb\n", 0o600)

	if rc := run(context.Background(), []string{"--dry-run"}, d); rc != exitOK || !strings.Contains(out.String(), "--char Barb ") {
		t.Fatalf("reopen did not resume the last hero: rc %d\n%s\n%s", rc, out, errb)
	}
	out.Reset()
	if rc := run(context.Background(), []string{"--name", "Holy", "--dry-run"}, d); rc != exitOK || !strings.Contains(out.String(), "--char Holy ") {
		t.Fatalf("an explicit --name must win: rc %d\n%s", rc, out)
	}
	out.Reset()
	os.WriteFile(active, []byte("Ghost\n"), 0o600) // no save: ignored
	if rc := run(context.Background(), []string{"--dry-run"}, d); rc != exitOK || !strings.Contains(out.String(), "--char Holy ") {
		t.Fatalf("active-char without a save must be ignored: rc %d\n%s", rc, out)
	}
}
