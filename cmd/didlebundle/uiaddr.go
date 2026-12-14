package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// writePrivate writes data to dst atomically: a fresh temp file with a random name in the same folder (created 0600
// by os.CreateTemp, the folder 0700), then rename over dst, so an older file or a planted temp name is never reused.
func writePrivate(dst string, data []byte) error {
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".tmp-"+filepath.Base(dst)+"-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, werr := f.Write(data)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		_ = os.Remove(tmp)
		return werr
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	securePath(dst, false)
	return nil
}

// removeUIFiles deletes the app's copies of the address and the token and any login page the browser fallback left.
// Called on a clean exit and when a stale state file shows the last run did not clean up; the next start writes them
// again. Best effort.
func removeUIFiles(d deps) {
	tok := uiTokenPath(d.GOOS, d.Getenv, d.Home)
	if tok == "" {
		return
	}
	dir := filepath.Dir(tok)
	_ = os.Remove(tok)
	_ = os.Remove(filepath.Join(dir, "ui-addr"))
	if m, _ := filepath.Glob(filepath.Join(dir, loginPagePrefix+"*")); len(m) > 0 {
		for _, f := range m {
			_ = os.Remove(f)
		}
	}
}

// publishUIAddr writes the viewer address (one line, http://127.0.0.1:<port>) to ui-addr beside ui-token, so a window
// started from Finder (no environment) finds the bot: the ports are picked per run. The app sends the token only to
// a loopback address that proves it holds the token (ui/lib/data/client.dart), so a stale file just fails.
// It returns a func for the clean exit that removes ui-addr and ui-token again. Best effort: nothing is written when
// no per-user folder is known.
func publishUIAddr(d deps, base string) func() {
	tok := uiTokenPath(d.GOOS, d.Getenv, d.Home)
	if tok == "" || base == "" {
		return func() {}
	}
	if err := writePrivate(filepath.Join(filepath.Dir(tok), "ui-addr"), []byte(base+"\n")); err != nil {
		if d.Stderr != nil {
			fmt.Fprintf(d.Stderr, "didle: could not write the app's address file (%v)\n", err)
		}
		return func() {}
	}
	return func() { removeUIFiles(d) }
}

const loginPagePrefix = "login-"

// browserLoginPath writes a small local page that sends the browser to the dashboard login URL and returns its path.
// The token is in the file (0600, in the private folder next to ui-token), not in the argv of the program that opens
// the browser, where other accounts could read it with ps. Pages older than two minutes are swept first; a clean exit
// removes the rest (removeUIFiles).
func browserLoginPath(d deps, loginURL string) (string, error) {
	if d.Getenv == nil {
		return "", fmt.Errorf("no environment")
	}
	tok := uiTokenPath(d.GOOS, d.Getenv, d.Home)
	if tok == "" {
		return "", fmt.Errorf("no per-user folder known")
	}
	dir := filepath.Dir(tok)
	old, _ := filepath.Glob(filepath.Join(dir, loginPagePrefix+"*.html"))
	for _, f := range old {
		if fi, err := os.Stat(f); err == nil && time.Since(fi.ModTime()) > 2*time.Minute {
			_ = os.Remove(f)
		}
	}
	name := loginPagePrefix + randHex() + ".html"
	page := "<!doctype html><meta charset=\"utf-8\"><meta name=\"referrer\" content=\"no-referrer\">" +
		"<meta http-equiv=\"refresh\" content=\"0;url=" + htmlAttr(loginURL) + "\"><title>d.idle</title><p>Opening d.idle ...</p>\n"
	p := filepath.Join(dir, name)
	if err := writePrivate(p, []byte(page)); err != nil {
		return "", err
	}
	return p, nil
}

func htmlAttr(s string) string {
	return strings.NewReplacer("&", "&amp;", "\"", "&quot;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func randHex() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
