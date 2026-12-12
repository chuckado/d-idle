package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"d2lod-bot/internal/didleupdate"
)

// TestUIAppRoundTripCodesign is the macOS proof of docs/ui-build.md: pack a REAL signed app (D2_UI_APP, built and signed
// by tools/macsign.sh --app), extract it with the update extractor (links admitted as the macOS stage path does) and
// verify the signature; then touch one file and expect the verification to fail. Skipped everywhere else.
func TestUIAppRoundTripCodesign(t *testing.T) {
	app := os.Getenv("D2_UI_APP")
	if runtime.GOOS != "darwin" || app == "" {
		t.Skip("needs macOS and D2_UI_APP=<signed didle-ui.app>")
	}
	in := fake(t)
	in.OS, in.UIDir = "darwin", app
	if err := Assemble(in); err != nil {
		t.Fatal(err)
	}
	tgz := filepath.Join(t.TempDir(), "a.tar.gz")
	if err := WriteTarGz(in.Out, "didle-0.1.0", tgz); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(tgz)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lim := didleupdate.DefaultLimits
	lim.Wrapper, lim.AllowLinks = "didle-0.1.0", true
	dst := filepath.Join(t.TempDir(), "x")
	if err := didleupdate.ExtractTarGz(f, dst, lim); err != nil {
		t.Fatalf("extract: %v", err)
	}
	got := filepath.Join(dst, relUIApp)
	verify := func() ([]byte, error) {
		return exec.Command("codesign", "--verify", "--strict", "--deep", "--verbose=2", got).CombinedOutput()
	}
	if out, err := verify(); err != nil {
		t.Fatalf("extracted app does not verify: %v\n%s", err, out)
	}
	tamper := filepath.Join(got, "Contents/Resources/BUILD")
	h, err := os.OpenFile(tamper, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatalf("no BUILD stamp in the app (macsign --stamp-ui): %v", err)
	}
	h.WriteString("tampered\n")
	h.Close()
	if out, err := verify(); err == nil {
		t.Fatalf("a touched file must fail verification:\n%s", out)
	}
}
