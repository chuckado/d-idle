package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func uiDeps(t *testing.T, goos string) (deps, string, *[][]string) {
	root := t.TempDir()
	home := t.TempDir()
	var runs [][]string
	d := deps{
		Exe: filepath.Join(root, "didle"), GOOS: goos, Home: home, Stderr: &bytes.Buffer{},
		Getenv: func(k string) string {
			return map[string]string{"XDG_CONFIG_HOME": "", "DISPLAY": ":0", "APPDATA": filepath.Join(home, "AppData")}[k]
		},
		Environ: []string{"A=1"},
		RunUI: func(name string, args, env []string, dir string) (<-chan struct{}, error) {
			runs = append(runs, append(append([]string{name}, args...), env...))
			return nil, nil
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

func TestUIAppPath(t *testing.T) {
	for _, c := range []struct {
		goos, rel string
		dir       bool // the entry is a folder (the .app)
	}{
		{"darwin", "bin/didle-ui.app", true},
		{"linux", "bin/didle-ui/didle-ui", false},
		{"windows", "bin/didle-ui/didle-ui.exe", false},
	} {
		root := t.TempDir()
		if got := uiAppPath(root, c.goos); got != "" {
			t.Errorf("%s: empty bundle gave %q", c.goos, got)
		}
		p := filepath.Join(root, filepath.FromSlash(c.rel))
		if c.dir {
			os.MkdirAll(p, 0o755)
		} else {
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.WriteFile(p, []byte("x"), 0o755)
		}
		if got := uiAppPath(root, c.goos); got != p {
			t.Errorf("%s: got %q want %q", c.goos, got, p)
		}
	}
	// The old single-file layout and a folder where the file should be are not a Flutter bundle.
	for _, goos := range []string{"linux", "windows"} {
		root := t.TempDir()
		old := filepath.Join(root, "bin", "didle-ui")
		os.MkdirAll(filepath.Dir(old), 0o755)
		os.WriteFile(old, []byte("x"), 0o755)
		os.WriteFile(old+".exe", []byte("x"), 0o755)
		if got := uiAppPath(root, goos); got != "" {
			t.Errorf("%s: single file accepted: %q", goos, got)
		}
		root = t.TempDir()
		os.MkdirAll(uiAppPathFor(root, goos), 0o755)
		if got := uiAppPath(root, goos); got != "" {
			t.Errorf("%s: folder in place of the binary accepted: %q", goos, got)
		}
	}
}

func uiAppPathFor(root, goos string) string {
	if goos == "windows" {
		return filepath.Join(root, "bin", "didle-ui", "didle-ui.exe")
	}
	return filepath.Join(root, "bin", "didle-ui", "didle-ui")
}

func TestOpenUIFolderBundle(t *testing.T) {
	for _, goos := range []string{"linux", "windows"} {
		d, tok, runs := uiDeps(t, goos)
		p := uiAppPathFor(filepath.Dir(d.Exe), goos)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o755) // not an ELF: the library check skips it
		var gotDir string
		d.RunUI = func(name string, args, env []string, dir string) (<-chan struct{}, error) {
			gotDir = dir
			*runs = append(*runs, append(append([]string{name}, args...), env...))
			return nil, nil
		}
		if !d.openUI("http://127.0.0.1:9", tok) || (*runs)[0][0] != p {
			t.Fatalf("%s: %v", goos, *runs)
		}
		if gotDir != filepath.Dir(p) {
			t.Errorf("%s: working dir %q want %q", goos, gotDir, filepath.Dir(p))
		}
		got := strings.Join((*runs)[0], " ")
		if !strings.Contains(got, "A=1") || !strings.Contains(got, "DIDLE_UI_TOKEN_FILE="+tok) || !strings.Contains(got, "DIDLE_UI_ADDR=http://127.0.0.1:9") {
			t.Errorf("%s env: %s", goos, got)
		}
		if strings.Contains(got, "secret-token") || strings.Contains(d.Stderr.(*bytes.Buffer).String(), "secret-token") {
			t.Errorf("%s: token leaked", goos)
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
		d.Getenv = real
		d.RunUI = func(string, []string, []string, string) (<-chan struct{}, error) { return nil, os.ErrPermission }
		if d.openUI("http://127.0.0.1:9", tok) {
			t.Errorf("%s: a start failure must fall back to the browser", goos)
		}
	}
}

func TestUILibHints(t *testing.T) {
	m := LibReport{Missing: []string{"libgtk-3.so.0", "libmpv.so.2"}}.MessageFor("the d.idle app")
	for _, want := range []string{"the d.idle app needs", "libgtk-3.so.0 (package libgtk-3-0", "libmpv.so.2 (package libmpv2"} {
		if !strings.Contains(m, want) {
			t.Errorf("message lacks %q: %s", want, m)
		}
	}
}

func linuxUI(t *testing.T, env map[string]string) (deps, string, *[][]string) {
	d, tok, runs := uiDeps(t, "linux")
	p := uiAppPathFor(filepath.Dir(d.Exe), "linux")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte("x"), 0o755)
	d.Getenv = func(k string) string { return env[k] }
	return d, tok, runs
}

func TestOpenUINeedsDisplay(t *testing.T) {
	d, tok, runs := linuxUI(t, nil)
	if d.openUI("http://127.0.0.1:9", tok) || len(*runs) != 0 {
		t.Fatal("no DISPLAY: the browser must be used and nothing started")
	}
	if !strings.Contains(d.Stderr.(*bytes.Buffer).String(), "no graphical session") {
		t.Errorf("message: %q", d.Stderr)
	}
	d, tok, runs = linuxUI(t, map[string]string{"WAYLAND_DISPLAY": "wayland-0"})
	if !d.openUI("http://127.0.0.1:9", tok) || len(*runs) != 1 {
		t.Fatal("WAYLAND_DISPLAY alone must allow the window")
	}
}

func TestOpenUILiveness(t *testing.T) {
	env := map[string]string{"DISPLAY": ":0"}
	run := func(env map[string]string, dies bool) (bool, string) {
		d, tok, _ := linuxUI(t, env)
		ch := make(chan struct{})
		if dies {
			close(ch)
		}
		d.RunUI = func(string, []string, []string, string) (<-chan struct{}, error) { return ch, nil }
		fire := make(chan time.Time, 1)
		if !dies {
			fire <- time.Time{} // the fake clock: the 3 s are up
		}
		d.UIGrace = func() <-chan time.Time { return fire }
		return d.openUI("http://127.0.0.1:9", tok), d.Stderr.(*bytes.Buffer).String()
	}
	if ok, msg := run(env, true); ok || !strings.Contains(msg, "closed within 3 seconds") || !strings.Contains(msg, "opening the browser") {
		t.Errorf("early exit must fall back: %v %q", ok, msg)
	}
	if ok, _ := run(env, false); !ok {
		t.Error("a window alive after the grace period is the UI")
	}
	env["DIDLE_UI"] = "app"
	if ok, msg := run(env, true); !ok || !strings.Contains(msg, "no browser") {
		t.Errorf("DIDLE_UI=app must not fall back: %v %q", ok, msg)
	}
}

func TestUIModeKnob(t *testing.T) {
	for _, c := range []struct{ ui, no, want string }{
		{"", "", "auto"}, {"auto", "", "auto"}, {"bogus", "", "auto"}, {"app", "", "app"}, {"APP", "", "app"},
		{"browser", "", "browser"}, {"app", "1", "browser"}, {"", "1", "browser"},
	} {
		got := uiMode(func(k string) string { return map[string]string{"DIDLE_UI": c.ui, "DIDLE_NO_UI": c.no}[k] })
		if got != c.want {
			t.Errorf("DIDLE_UI=%q NO_UI=%q: %s want %s", c.ui, c.no, got, c.want)
		}
	}
	d, tok, runs := uiDeps(t, "windows")
	p := uiAppPathFor(filepath.Dir(d.Exe), "windows")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte("x"), 0o755)
	d.Getenv = func(k string) string { return map[string]string{"DIDLE_UI": "browser"}[k] }
	if d.openUI("http://127.0.0.1:9", tok) || len(*runs) != 0 {
		t.Error("DIDLE_UI=browser must not start the window")
	}
	d.Getenv = func(k string) string { return map[string]string{"DIDLE_UI": "app"}[k] }
	os.Remove(p)
	if !d.openUI("http://127.0.0.1:9", tok) || !strings.Contains(d.Stderr.(*bytes.Buffer).String(), "no bin/didle-ui") {
		t.Error("DIDLE_UI=app with no app must say so and not open the browser")
	}
}
