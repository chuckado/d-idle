package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Background start (user decision 2026-12-02): `didle --background`, and a double-click on Windows, run the launcher
// without a console window and open the dashboard (a double-click only). The console subsystem stays: the clean stop
// needs a console (docs/standalone-windows.md section 2), so the launcher re-runs itself as a hidden child that OWNS a
// console without a window (Windows: CREATE_NO_WINDOW; Linux: a new session with its output in logs/didle.log). The
// child gets --console so it does not hide itself again. `didle stop` and stop.request need no console at all.

const bgWait = 20 * time.Second // how long the starting process waits to see the child's state.json

// spawner starts the hidden copy and returns its pid.
type spawner func(exe string, args []string, logFile string) (pid int, err error)

// backgroundArgs turns the command line of the starting process into the child's: --background becomes --console,
// and --open is added for a double-click (a login start must not open a browser).
func backgroundArgs(args []string, openBrowser bool) []string {
	out := make([]string, 0, len(args)+2)
	seen := false
	for _, a := range args {
		switch a {
		case "--background", "-background", "--background=true":
			a = "--console"
		case "--setup", "-setup", "--setup=true":
			continue // the answers are saved before the hidden copy starts; it must not ask again
		}
		if a == "--console" {
			if seen {
				continue
			}
			seen = true
		}
		out = append(out, a)
	}
	if !seen {
		out = append(out, "--console")
	}
	if openBrowser && !slices.Contains(out, "--open") {
		out = append(out, "--open")
	}
	return out
}

// startBackground is the starting process's side: if a launcher already runs it only opens the dashboard (a second
// double-click), else it spawns the hidden child and waits until that child has written state.json.
func startBackground(d deps, args []string, dataDir string, addOpen, openBrowser bool) int {
	st := loadStatus(dataDir, d.clock(), d.alive(), d.lockHeld(), filepath.Join(dataDir, "logs"))
	if st.Running {
		fmt.Fprintf(d.Stdout, "didle: already running (pid %d)\n", st.PID)
		if openBrowser {
			return cmdOpen(d, dataDir)
		}
		return exitOK
	}
	spawn := d.Spawn
	if spawn == nil {
		spawn = realSpawn
	}
	logs := filepath.Join(dataDir, "logs")
	if err := os.MkdirAll(logs, 0o700); err != nil {
		fmt.Fprintf(d.Stderr, "didle: cannot create %s: %v\n", logs, err)
		return exitFail
	}
	pid, err := spawn(d.Exe, backgroundArgs(args, addOpen), filepath.Join(logs, "didle.log"))
	if err != nil {
		fmt.Fprintf(d.Stderr, "didle: cannot start in the background: %v\n", err)
		return exitFail
	}
	deadline := d.clock().Add(bgWait)
	for {
		if s, err := readState(filepath.Join(dataDir, "state.json")); err == nil && s.PID == pid {
			fmt.Fprintf(d.Stdout, "didle: started in the background (pid %d); didle status, didle open, didle stop\n", pid)
			return exitOK
		}
		if !d.alive()(pid) {
			fmt.Fprintf(d.Stderr, "didle: the background copy ended before it started; read %s\n", filepath.Join(logs, "didle.log"))
			return exitFail
		}
		if !d.clock().Before(deadline) {
			fmt.Fprintf(d.Stderr, "didle: no sign of the background copy (pid %d) after %s; check %s\n", pid, bgWait, logs)
			return exitFail
		}
		<-d.poll()
	}
}

// cmdOpen is `didle open`: the dashboard in the default browser, with the access token in the address (the way
// --open does; the token is not printed). It needs a running launcher.
func cmdOpen(d deps, dataDir string) int {
	st := loadStatus(dataDir, d.clock(), d.alive(), d.lockHeld(), filepath.Join(dataDir, "logs"))
	if !st.Running || st.Dashboard == "" {
		fmt.Fprintf(d.Stderr, "didle: not running (%s); start it first\n", st.Summary)
		return exitStopped
	}
	if d.Open == nil {
		fmt.Fprintln(d.Stderr, "didle: no way to open a browser here")
		return exitFail
	}
	// Running includes "starting": wait (bounded) for the token file, then for the server to answer, before opening.
	tokFile := filepath.Join(dataDir, "watch.token")
	read := func() string { b, _ := os.ReadFile(tokFile); return string(b) }
	ctx, cancel := context.WithTimeout(context.Background(), openWaitMax)
	defer cancel()
	tok, ok := d.waitFor(ctx, read)
	if !ok {
		fmt.Fprintln(d.Stderr, "didle: the dashboard has no token yet (still starting); try again in a few seconds")
		return exitStarting
	}
	if !d.openAppWhenUp(context.Background(), st.Dashboard, tokFile, DashboardURL(st.Dashboard, tok), d.poll) {
		fmt.Fprintln(d.Stderr, "didle: the dashboard did not answer within "+openWaitMax.String()+"; opened the page anyway, refresh it in a moment")
		return exitOK
	}
	fmt.Fprintln(d.Stdout, "didle: opened the dashboard in your browser")
	return exitOK
}
