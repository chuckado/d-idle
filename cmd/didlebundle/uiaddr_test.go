package main

import (
	"os"
	"path/filepath"
	"runtime"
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
