package main

import (
	"os"
	"path/filepath"
	"testing"

	"d2lod-bot/internal/paths"
)

// The Game.exe backend wires the Vault root and a Characters desk (it used to leave both nil: 404 on /api/vault and
// /api/characters).
func TestWireGameExeDesks(t *testing.T) {
	dir := t.TempDir()
	saves := filepath.Join(dir, "save")
	os.MkdirAll(saves, 0o755)
	os.WriteFile(filepath.Join(saves, "Holy.d2s"), []byte("x"), 0o600)
	var l ladderOptions
	ip := paths.Layout{Root: dir}.MustInstance("i1")
	wireGameExeDesks(&l, dir, ip, func() string { return "Holy" }, saves, nil)
	if l.vaultRoot != filepath.Join(dir, "vaults") {
		t.Fatalf("vaultRoot = %q", l.vaultRoot)
	}
	if l.characters == nil {
		t.Fatal("no characters desk")
	}
	if _, no := l.characters.List(); no != nil && no.Code == "no_save_dir" {
		t.Fatalf("save dir was given: %v", no)
	}
	if _, no := l.characters.Switch("Zapp"); no == nil || no.Status == 200 {
		t.Fatal("switch must be refused without Leave")
	}
	wireGameExeDesks(&l, "", ip, nil, "", nil)
	if l.characters == nil {
		t.Fatal("desk must exist without a data dir")
	}
}
