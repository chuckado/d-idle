package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// The Flutter window (ui/, ADR 0038) travels in the bundle as bin/didle-ui.app (macOS, shipped) or bin/didle-ui[.exe]
// (Windows, Linux: the name is reserved, nothing builds it yet, U). When it is there the launcher opens it instead of a
// browser tab; DIDLE_NO_UI=1 keeps the browser. The app gets the dashboard address and the PATH of the token file
// (DIDLE_UI_ADDR, DIDLE_UI_TOKEN_FILE), never the token itself, so it is in no argv or environment dump.
const relUIApp = "bin/didle-ui"

// uiAppPath is the app inside the bundle rooted at root, "" when the bundle has none.
func uiAppPath(root, goos string) string {
	p := filepath.Join(root, filepath.FromSlash(relUIApp))
	switch goos {
	case "darwin":
		p += ".app"
	case "windows":
		p += ".exe"
	}
	if _, err := os.Stat(p); err != nil {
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
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, []byte(tok+"\n"), 0o600); err != nil {
		return "", err
	}
	_ = os.Chmod(tmp, 0o600) // WriteFile keeps the mode of an older file and the umask can only remove bits
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	securePath(dst, false)
	return dst, nil
}

// openUI starts the app for the dashboard at base and reports whether it did; false means "use the browser".
func (d deps) openUI(base, tokenFile string) bool {
	if tokenFile == "" || d.Getenv("DIDLE_NO_UI") != "" || d.Exe == "" {
		return false
	}
	goos := d.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	app := uiAppPath(filepath.Dir(d.Exe), goos)
	if app == "" {
		return false
	}
	if _, err := publishUIToken(d, tokenFile); err != nil && d.Stderr != nil {
		fmt.Fprintf(d.Stderr, "didle: could not write the app's token file (%v); the app still gets the launcher's own\n", err)
	}
	addr := base
	vars := []string{"DIDLE_UI_ADDR=" + addr, "DIDLE_UI_TOKEN_FILE=" + tokenFile}
	name, args, env := app, []string(nil), append(append([]string(nil), d.Environ...), vars...)
	if goos == "darwin" {
		// open(1) activates a running copy instead of starting a second window. --env needs macOS 10.15 or later (S: man page).
		name, args, env = "open", []string{"-a", app, "--env", vars[0], "--env", vars[1]}, nil
	}
	run := d.RunUI
	if run == nil {
		run = func(name string, args, env []string) error {
			c := exec.Command(name, args...)
			if env != nil {
				c.Env = env
			}
			return c.Start()
		}
	}
	if err := run(name, args, env); err != nil {
		if d.Stderr != nil {
			fmt.Fprintf(d.Stderr, "didle: could not start the app (%v); opening the browser instead\n", err)
		}
		return false
	}
	return true
}
