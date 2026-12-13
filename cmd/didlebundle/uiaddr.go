package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// publishUIAddr writes the viewer address (one line, http://127.0.0.1:<port>) to ui-addr beside ui-token, so a window
// started from Finder (no environment) finds the bot: the ports are picked per run. Temp file at 0600, then rename.
// It returns a func that removes the file again (clean exit); a stale file is harmless, the app treats a refused
// connection as "bot not running". Best effort: the path is "" when no per-user folder is known.
func publishUIAddr(d deps, base string) func() {
	tok := uiTokenPath(d.GOOS, d.Getenv, d.Home)
	if tok == "" || base == "" {
		return func() {}
	}
	dst := filepath.Join(filepath.Dir(tok), "ui-addr")
	write := func() error {
		if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
			return err
		}
		tmp := dst + ".tmp"
		if err := os.WriteFile(tmp, []byte(base+"\n"), 0o600); err != nil {
			return err
		}
		_ = os.Chmod(tmp, 0o600)
		if err := os.Rename(tmp, dst); err != nil {
			_ = os.Remove(tmp)
			return err
		}
		securePath(dst, false)
		return nil
	}
	if err := write(); err != nil {
		if d.Stderr != nil {
			fmt.Fprintf(d.Stderr, "didle: could not write the app's address file (%v)\n", err)
		}
		return func() {}
	}
	return func() { _ = os.Remove(dst) }
}
