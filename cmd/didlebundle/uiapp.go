package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// The Flutter window (ui/, ADR 0038) travels in the bundle as bin/didle-ui.app (macOS, shipped) or as the folder
// bin/didle-ui/ holding didle-ui[.exe] with its libs and data beside it (Linux, Windows; owner decision 2026-12-14; nothing
// builds the folder yet, U). When it is there the launcher opens it instead of a
// browser tab; DIDLE_UI=browser (or DIDLE_NO_UI=1) keeps the browser; DIDLE_UI=app never falls back to it. The app gets the dashboard address and the PATH of the token file
// (DIDLE_UI_ADDR, DIDLE_UI_TOKEN_FILE), never the token itself, so it is in no argv or environment dump.
const relUIApp = "bin/didle-ui"

// uiAppPath is the app inside the bundle rooted at root, "" when the bundle has none. Linux and Windows want the
// executable inside the folder bin/didle-ui/ (a plain file of that name is not a bundle and is ignored).
func uiAppPath(root, goos string) string {
	p := filepath.Join(root, filepath.FromSlash(relUIApp))
	switch goos {
	case "darwin":
		p += ".app"
	case "windows":
		p = filepath.Join(p, "didle-ui.exe")
	default:
		p = filepath.Join(p, "didle-ui")
	}
	if fi, err := os.Stat(p); err != nil || fi.IsDir() != (goos == "darwin") {
		return ""
	}
	return p
}

// uiTokenPath is where the app looks for the token when it is started without the environment (a Finder launch). On
// macOS it is the app's built-in default (ui/lib/data/token.dart tokenFilePath, V: read in docs/ui-rc.md); the other
// two are our choice and the app must be pointed at them with DIDLE_UI_TOKEN_FILE (U: it only knows the Mac path).
func uiTokenPath(goos string, getenv func(string) string, home string) string {
	switch goos {
	case "darwin":
		if home != "" {
			return filepath.Join(home, "Library", "Application Support", "d.idle", "ui-token")
		}
	case "windows":
		if a := getenv("APPDATA"); a != "" {
			return filepath.Join(a, "d.idle", "ui-token")
		}
	default:
		if x := getenv("XDG_CONFIG_HOME"); x != "" {
			return filepath.Join(x, "d.idle", "ui-token")
		}
		if home != "" {
			return filepath.Join(home, ".config", "d.idle", "ui-token")
		}
	}
	return ""
}

// publishUIToken copies the watch token to the app's per-user path (mode 0600, folder 0700, rewritten on every open so
// a regenerated token is picked up). Best effort: the launched app is also given the real token file.
func publishUIToken(d deps, tokenFile string) (string, error) {
	dst := uiTokenPath(d.GOOS, d.Getenv, d.Home)
	if dst == "" {
		return "", fmt.Errorf("no per-user folder known")
	}
	b, err := os.ReadFile(tokenFile)
	if err != nil {
		return "", err
	}
	tok := strings.TrimSpace(string(b))
	if tok == "" {
		return "", fmt.Errorf("token file is empty")
	}
	if err := writePrivate(dst, []byte(tok+"\n")); err != nil {
		return "", err
	}
	return dst, nil
}

// uiMode reads DIDLE_UI: "browser" never starts the window, "app" starts it with no browser fallback (drills), anything
// else is auto (window when present, browser otherwise). DIDLE_NO_UI stays an alias for browser.
func uiMode(getenv func(string) string) string {
	if getenv == nil {
		return "auto"
	}
	if getenv("DIDLE_NO_UI") != "" {
		return "browser"
	}
	switch m := strings.ToLower(strings.TrimSpace(getenv("DIDLE_UI"))); m {
	case "app", "browser":
		return m
	}
	return "auto"
}

// uiGrace is how long a window may take to die at launch (missing lib, no GL or sound) before the browser takes over.
const uiGrace = 3 * time.Second

// openUI starts the app for the dashboard at base and reports whether it did; false means "use the browser".
func (d deps) openUI(base, tokenFile string) bool {
	mode := uiMode(d.Getenv)
	if tokenFile == "" || mode == "browser" || d.Exe == "" {
		return false
	}
	// fail reports why there is no window: auto falls back to the browser, app (a drill) keeps the failure visible.
	fail := func(format string, a ...any) bool {
		if d.Stderr != nil {
			if mode == "app" {
				fmt.Fprintf(d.Stderr, "didle: "+format+" (DIDLE_UI=app: no browser)\n", a...)
			} else {
				fmt.Fprintf(d.Stderr, "didle: "+format+"; opening the browser instead\n", a...)
			}
		}
		return mode == "app"
	}
	goos := d.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	app := uiAppPath(filepath.Dir(d.Exe), goos)
	if app == "" {
		if mode == "app" {
			return fail("DIDLE_UI=app but the bundle has no %s", relUIApp)
		}
		return false
	}
	if goos == "linux" && d.Getenv != nil && d.Getenv("DISPLAY") == "" && d.Getenv("WAYLAND_DISPLAY") == "" {
		return fail("no graphical session (DISPLAY and WAYLAND_DISPLAY are empty), so no app window")
	}
	if _, err := publishUIToken(d, tokenFile); err != nil && d.Stderr != nil {
		fmt.Fprintf(d.Stderr, "didle: could not write the app's token file (%v); the app still gets the launcher's own\n", err)
	}
	addr := base
	vars := []string{"DIDLE_UI_ADDR=" + addr, "DIDLE_UI_TOKEN_FILE=" + tokenFile}
	name, args, env := app, []string(nil), append(append([]string(nil), d.Environ...), vars...)
	dir := filepath.Dir(app) // libs and data sit next to the binary
	if goos == "linux" {
		if lr := CheckLibs(app, filepath.Join(dir, "lib"), d.Getenv("LD_LIBRARY_PATH"), systemDirs()); !lr.OK() {
			return fail("%s", lr.MessageFor("the d.idle app"))
		}
	}
	if goos == "darwin" {
		dir = ""
		// open(1) activates a running copy instead of starting a second window. --env needs macOS 10.15 or later (S: man page).
		name, args, env = "open", []string{"-a", app, "--env", vars[0], "--env", vars[1]}, nil
	}
	run := d.RunUI
	if run == nil {
		run = realRunUI
	}
	exited, err := run(name, args, env, dir)
	if err != nil {
		return fail("could not start the app (%v)", err)
	}
	if exited == nil || goos == "darwin" { // open(1) returns at once: nothing to watch
		return true
	}
	grace := d.UIGrace
	if grace == nil {
		grace = func() <-chan time.Time { return time.After(uiGrace) }
	}
	select {
	case <-exited:
		return fail("the app window closed within %d seconds of starting (crash at launch?)", int(uiGrace/time.Second))
	case <-grace():
		return true
	}
}

// realRunUI starts the window; the channel closes when the process has exited.
func realRunUI(name string, args, env []string, dir string) (<-chan struct{}, error) {
	c := exec.Command(name, args...)
	c.Dir = dir
	if env != nil {
		c.Env = env
	}
	if err := c.Start(); err != nil {
		return nil, err
	}
	done := make(chan struct{})
	go func() { c.Wait(); close(done) }()
	return done, nil
}
