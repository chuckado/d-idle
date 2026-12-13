package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func uiDeps(t *testing.T, goos string) (deps, string, *[][]string) {
	root := t.TempDir()
	home := t.TempDir()
	var runs [][]string
	d := deps{
		Exe: filepath.Join(root, "didle"), GOOS: goos, Home: home, Stderr: &bytes.Buffer{},
		Getenv: func(k string) string {
			return map[string]string{"XDG_CONFIG_HOME": "", "APPDATA": filepath.Join(home, "AppData")}[k]
		},
		Environ: []string{"A=1"},
		RunUI: func(name string, args, env []string) error {
			runs = append(runs, append(append([]string{name}, args...), env...))
			return nil
		},
	}
	tok := filepath.Join(root, "data", "watch.token")
	os.MkdirAll(filepath.Dir(tok), 0o700)
	os.WriteFile(tok, []byte("secret-token\n"), 0o600)
	return d, tok, &runs
}

func TestOpenUIDarwin(t *testing.T) {
	d, tok, runs := uiDeps(t, "darwin")
	if d.openUI("http://127.0.0.1:9", tok) {
		t.Fatal("no app in the bundle: the browser must be used")
	}
	os.MkdirAll(filepath.Join(filepath.Dir(d.Exe), "bin", "didle-ui.app"), 0o755)
	if !d.openUI("http://127.0.0.1:9", tok) || len(*runs) != 1 {
		t.Fatalf("app not started: %v", *runs)
	}
	line := strings.Join((*runs)[0], " ")
	if !strings.HasPrefix(line, "open -a ") || !strings.Contains(line, "DIDLE_UI_ADDR=http://127.0.0.1:9") || !strings.Contains(line, "DIDLE_UI_TOKEN_FILE="+tok) {
		t.Errorf("argv: %s", line)
	}
	if strings.Contains(line, "secret-token") {
		t.Error("the token must not be in argv or environment")
	}
	pub := filepath.Join(d.Home, "Library", "Application Support", "d.idle", "ui-token")
	b, err := os.ReadFile(pub)
	if err != nil || string(b) != "secret-token\n" {
		t.Fatalf("published token: %q %v", b, err)
	}
	if fi, _ := os.Stat(pub); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", fi.Mode().Perm())
	}
	if fi, _ := os.Stat(filepath.Dir(pub)); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o700 {
		t.Errorf("dir mode %v", fi.Mode().Perm())
	}
}

func TestOpenUIOptOutAndOthers(t *testing.T) {
	for goos, rel := range map[string]string{"linux": "bin/didle-ui", "windows": "bin/didle-ui.exe"} {
		d, tok, runs := uiDeps(t, goos)
		p := filepath.Join(filepath.Dir(d.Exe), filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o755)
		if !d.openUI("http://127.0.0.1:9", tok) || (*runs)[0][0] != p {
			t.Fatalf("%s: %v", goos, *runs)
		}
		if got := strings.Join((*runs)[0], " "); !strings.Contains(got, "A=1") || !strings.Contains(got, "DIDLE_UI_TOKEN_FILE="+tok) {
			t.Errorf("%s env: %s", goos, got)
		}
		want := map[string]string{"linux": filepath.Join(d.Home, ".config", "d.idle", "ui-token"), "windows": filepath.Join(d.Home, "AppData", "d.idle", "ui-token")}[goos]
		if _, err := os.Stat(want); err != nil {
			t.Errorf("%s: token not published at %s", goos, want)
		}
		real := d.Getenv
		d.Getenv = func(k string) string {
			if k == "DIDLE_NO_UI" {
				return "1"
			}
			return real(k)
		}
		if d.openUI("http://127.0.0.1:9", tok) {
			t.Errorf("%s: DIDLE_NO_UI must keep the browser", goos)
		}
	}
}
