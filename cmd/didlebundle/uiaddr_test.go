package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPublishUIAddr(t *testing.T) {
	for goos, sub := range map[string]string{"darwin": "Library/Application Support/d.idle", "linux": ".config/d.idle", "windows": "AppData/d.idle"} {
		d, _, _ := uiDeps(t, goos)
		dir := filepath.Join(d.Home, filepath.FromSlash(sub))
		os.MkdirAll(dir, 0o700)
		os.WriteFile(filepath.Join(dir, "ui-addr"), []byte("old\n"), 0o644)
		rm := publishUIAddr(d, "http://127.0.0.1:4242")
		p := filepath.Join(dir, "ui-addr")
		b, err := os.ReadFile(p)
		if err != nil || string(b) != "http://127.0.0.1:4242\n" {
			t.Fatalf("%s: %q %v", goos, b, err)
		}
		// Windows reports 0666 for every file; production calls securePath (an ACL) there instead.
		if fi, _ := os.Stat(p); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
			t.Errorf("%s mode %v", goos, fi.Mode().Perm())
		}
		if _, err := os.Stat(p + ".tmp"); err == nil {
			t.Errorf("%s: temp file left", goos)
		}
		rm()
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s: not removed", goos)
		}
	}
	d, _, _ := uiDeps(t, "linux")
	d.Home = ""
	publishUIAddr(d, "http://127.0.0.1:1")() // no per-user folder: nothing, no panic
}

// The browser fallback never puts the token on a command line: a private local page forwards to the login URL.
func TestBrowserTargetKeepsTokenOutOfArgv(t *testing.T) {
	home := t.TempDir()
	d := deps{GOOS: "linux", Getenv: func(string) string { return "" }, Home: home}
	url := "http://127.0.0.1:9/watch?t=TOKEN-ABC&x=1"
	got := d.browserTarget(url)
	if strings.Contains(got, "TOKEN-ABC") || !strings.HasPrefix(got, filepath.Join(home, ".config", "d.idle", loginPagePrefix)) {
		t.Fatalf("target %q", got)
	}
	b, err := os.ReadFile(got)
	if err != nil || !strings.Contains(string(b), "t=TOKEN-ABC&amp;x=1") {
		t.Fatalf("page %q %v", b, err)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(got); fi.Mode().Perm() != 0o600 {
			t.Errorf("page mode %v", fi.Mode())
		}
	}
	// the clean exit removes the page and the app's files
	d.Stderr = nil
	rm := publishUIAddr(d, "http://127.0.0.1:9")
	if _, err := publishUIToken(d, writeTok(t)); err != nil {
		t.Fatal(err)
	}
	rm()
	dir := filepath.Dir(got)
	left, _ := os.ReadDir(dir)
	if len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
	if d2 := (deps{GOOS: "linux", Getenv: func(string) string { return "" }}); d2.browserTarget(url) != "http://127.0.0.1:9/watch" {
		t.Error("no folder known: want the bare address")
	}
}

func writeTok(t *testing.T) string {
	p := filepath.Join(t.TempDir(), "watch.token")
	if err := os.WriteFile(p, []byte("TOKEN-ABC\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// Tray item, right-click item and `open` all end in openAppWhenUp -> browserTarget: whatever the platform, the opener's
// argv has the token only in the 0600 login file (neologin).
func TestBrowserTargetTokenOnlyInFileAllPlatforms(t *testing.T) {
	for _, goos := range []string{"linux", "darwin", "windows"} {
		home := t.TempDir()
		d := deps{GOOS: goos, Getenv: func(k string) string {
			if k == "APPDATA" {
				return filepath.Join(home, "AppData")
			}
			return ""
		}, Home: home}
		url := DashboardURL("http://127.0.0.1:9", "SECRET-TOK")
		got := d.browserTarget(url)
		if strings.Contains(got, "SECRET-TOK") || got == url {
			t.Errorf("%s: argv %q carries the token", goos, got)
			continue
		}
		if b, err := os.ReadFile(got); err != nil || !strings.Contains(string(b), "url=http://127.0.0.1:9/watch?t=SECRET-TOK") {
			t.Errorf("%s: login file %q %v", goos, b, err)
		}
	}
}
