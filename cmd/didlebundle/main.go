// Command didle is the launcher of the portable stand-alone d.idle folder (slice 1, Linux; docs/standalone-bundle.md).
// It checks the bundle and the user's game folder, then starts the tap (d2dview) and the bot (d2bot --managed, which
// starts the fork's d2d headless as its child over the control socket) and serves the dashboard on loopback only.
//
//	didle --game DIR --name HERO [--class N] [--goals SPEC]   first start (the choices are remembered in <data>/didle.json)
//	didle                                                       later starts
//	didle --check                                               validate the bundle and the game folder, start nothing
//	didle --dry-run [--json]                                    print the resolved commands (tokens masked), start nothing
//	didle status [--json]                                       is it running? exit 0 running, 3 starting/stopping/not answering, 4 not running, 5 crashed
//	didle stop                                                  ask the running launcher to stop through the normal ordered stop (the bot saves first)
//	didle open                                                  open the running dashboard in the browser (token in the address, never printed)
//	didle autostart on|off|status                               start at login, per user (Windows HKCU Run, Linux XDG autostart); no admin
//	didle tray [status|on|off]                                  the Windows tray icon (on by default; docs/standalone-bundle.md)
//	didle notify [list|on|off KIND|all|test]                    desktop notifications (docs/standalone-bundle.md)
//	didle --background | --console                              start with no console window and no browser | stay attached; a Windows double-click hides the console
//
// Other flags: --data DIR (default <bundle>/data, env DIDLE_DATA), --ignore-version, --open (open the dashboard in
// the default browser), --grace DURATION (how long the bot may take to save on stop, default 45s). Exit codes: 0 ok,
// 64 the setup is wrong (message says what to do), 1 a run failed.
//
// The binary is named didle in the bundle; the package directory is didlebundle so it does not collide with didleboot.
package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"d2lod-bot/internal/enginesave"
)

const (
	exitOK    = 0
	exitFail  = 1
	exitSetup = 64 // status and stop add 3, 4 and 5 (status.go)
)

// deps are the machine seams of run, so the whole start path is testable without a game.
type deps struct {
	Stdout, Stderr io.Writer
	Getenv         func(string) string
	Environ        []string
	Exe            string // path of the launcher: the bundle root is its folder
	Tmp            string
	UID            int
	Listen         func(network, addr string) (net.Listener, error)
	Token          func() string
	Interfaces     func() ([]NetIface, error) // nil: SystemInterfaces
	Rand           io.Reader                  // nil: crypto/rand; the access token source
	NewRunner      func(logDir string) Runner
	Open           func(url string)
	RunUI          func(name string, args, env []string, dir string) (<-chan struct{}, error) // nil: exec.Command(...).Start() in dir ("" = inherit); starts the bundled window, the channel closes when it exits (uiapp.go)
	UIGrace        func() <-chan time.Time                                                    // nil: 3 s; how long the window must live before the browser is given up
	Up             func(ctx context.Context, url string) bool                                 // nil: a real HTTP GET; the dashboard answers (openwait.go)
	Tick           func() <-chan time.Time                                                    // dashboard token poll
	Tables         func() (Tables, error)                                                     // nil: the embedded gamefiles.json; tests pass tiny sizes
	Stdin          io.Reader                                                                  // nil in tests: no wizard
	Interactive    bool                                                                       // Stdin is a terminal: the wizard may start by itself on a first run
	WebSetup       bool                                                                       // the first-run questions are a browser page (--terminal asks in the console instead)
	Home           string
	GOOS           string
	SaveDirs       []string                  // where d2d keeps hero saves outside the data folder (enginesave.EngineDirs)
	PatchSrc       PatchSource               // the pinned patch (zero: DefaultPatchSource)
	Upd            updSeams                  // self-update seams (update.go); zero is the real thing
	Now            func() time.Time          // nil: time.Now
	PidAlive       func(int) bool            // nil: pidAlive (the real process check)
	LockHeld       func(dataDir string) bool // nil: lockHeld (a probe of <data>/didle.lock)
	Beat           func() <-chan time.Time   // nil: 1 s; the launcher's heartbeat and stop-request poll
	Poll           func() <-chan time.Time   // nil: 200 ms; `didle stop` waiting for the launcher to go
	Orphan         *orphanOps                // nil: the real process scan (Linux); tests pass a fake
	HideLink       bool                      // do not print the login link (it holds the token): stdout is not a terminal, so it ends in a log

	StartTray   func(exe, data string)                                // nil: none; Windows: realStartTray, the hidden `didle tray run`
	Spawn       spawner                                               // nil: realSpawn; starts the hidden copy of --background
	DoubleClick func() bool                                           // nil: never; Windows: the launcher is the only process on its console
	NotifyStart notifyStart                                           // nil: realNotifyStart
	LookPath    func(string) (string, error)                          // nil: exec.LookPath; finds notify-send
	Reg         runKey                                                // nil: reg.exe
	MonTick     func() <-chan time.Time                               // nil: 15 s; the dashboard probe
	HTTPGet     func(context.Context, string, string) ([]byte, error) // nil: real; the probe's GET with the access token
	ReadyUpdate func(root string) (string, bool)                      // nil: a staged, verified update
}

func realDeps() deps {
	exe, _ := os.Executable()
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	return deps{
		Stdout: os.Stdout, Stderr: os.Stderr, Getenv: os.Getenv, Environ: os.Environ(), Exe: exe, Tmp: os.TempDir(), UID: os.Getuid(),
		Listen: net.Listen,
		Token: func() string {
			b := make([]byte, 24)
			_, _ = rand.Read(b)
			return hex.EncodeToString(b)
		},
		NewRunner: func(dir string) Runner { return ExecRunner{LogDir: dir} },
		Open: func(u string) {
			name, args := browserCmd(runtime.GOOS, u)
			if err := exec.Command(name, args...).Start(); err != nil {
				fmt.Fprintln(os.Stderr, "didle: could not open a browser; open the address above yourself")
			}
		},
		Tick:  func() <-chan time.Time { return time.After(250 * time.Millisecond) },
		Stdin: os.Stdin, Interactive: isTerminal(os.Stdin), WebSetup: true, GOOS: runtime.GOOS, Home: home(),
		SaveDirs: enginesave.EngineDirs(runtime.GOOS, os.Getenv, enginesave.Documents()),
		Spawn:    realSpawn, StartTray: realStartTray, DoubleClick: doubleClicked, HideLink: !isTerminal(os.Stdout),
	}
}

func home() string { h, _ := os.UserHomeDir(); return h }

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func main() {
	// Pdeathsig belongs to the thread that starts a child (proc_linux.go): start them from this goroutine, pinned.
	runtime.LockOSThread()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	d := realDeps()
	code := run(ctx, os.Args[1:], d)
	holdConsole(d, os.Args[1:], code)
	os.Exit(code)
}

// holdConsole keeps the window of a failed double-click start open until Enter, so the one-line error can be read.
// The exit code is not touched. Only when Explorer made the console (DoubleClick) and the launcher was not asked to run
// windowless (--background, --check, --dry-run, --version never have a window to hold).
func holdConsole(d deps, args []string, code int) {
	if code == exitOK || d.DoubleClick == nil || !d.DoubleClick() || d.Stdin == nil {
		return
	}
	for _, a := range args {
		switch strings.TrimLeft(a, "-") {
		case "background", "check", "dry-run", "version":
			return
		}
	}
	fmt.Fprintln(d.Stderr, "\nPress Enter to close this window.")
	_, _ = bufio.NewReader(d.Stdin).ReadString('\n')
}

func run(ctx context.Context, args []string, d deps) int {
	fl := flag.NewFlagSet("didle", flag.ContinueOnError)
	fl.SetOutput(d.Stderr)
	d.Stdout = &syncWriter{w: d.Stdout} // the dashboard announcement and the update check print from goroutines
	var (
		game   = fl.String("game", "", "your classic Diablo II 1.14d folder (read only; remembered)")
		data   = fl.String("data", firstNonEmpty(d.Getenv("DIDLE_DATA")), "data folder (default <bundle>/data)")
		name   = fl.String("name", "", "hero name (remembered)")
		class  = fl.String("class", "", "class of a NEW hero, by name (Sorceress, Paladin, ...); a d2d class number also works (remembered; unused once the hero has a save)")
		goals  = fl.String("goals", "", "goal spec (remembered)")
		access = fl.String("access", "", "dashboard access: loopback (default, this computer only), lan or tailscale (remembered; needs the access token)")
		iface  = fl.String("iface", "", "with access lan: the network interface to listen on when there are several (remembered)")
		ignore = fl.Bool("ignore-version", false, "continue although Patch_D2.mpq is not a known 1.14d file")
		check  = fl.Bool("check", false, "validate the bundle and the game folder, start nothing (never asks questions)")
		dry    = fl.Bool("dry-run", false, "print the resolved commands and the variables the launcher adds, start nothing (never asks questions)")
		asJSON = fl.Bool("json", false, "with --dry-run: print the plan as JSON (tokens masked) instead of text")
		ver    = fl.Bool("version", false, "print the bundle version and the bot commit, then exit")
		open   = fl.Bool("open", false, "open the dashboard in the default browser")
		grace  = fl.Duration("grace", DefaultGrace, "how long the bot may take to save the hero on stop")
		setup  = fl.Bool("setup", false, "run the first-run questions again in the browser (change the game folder, hero or class)")
		termQ  = fl.Bool("terminal", false, "ask the first-run questions in this window instead of the browser page")
		offer  = fl.Bool("offer-patch", false, "in the questions, offer to download the official patch when the game folder is not 1.14d (you still have to type the confirmation)")
		update = fl.Bool("update", false, "check for a newer release, download it, verify it and stage it (nothing else ever downloads); with --check only say whether one exists")
		rollbk = fl.Bool("rollback", false, "go back to the version kept before the last update")
		clean  = fl.Bool("clean-update", false, "delete the kept previous version, data backups and any staged update")
		selftu = fl.String("selftest-update", "", "internal: the old launcher runs this on a freshly swapped-in version")
		swapFr = fl.String("swap-from", "", "internal: the update helper process, given the bundle folder")
		bg     = fl.Bool("background", false, "start with no console window and no browser, then return (what autostart runs); --open adds the browser")
		cons   = fl.Bool("console", false, "stay attached to this console (no hidden start, also for a double-click on Windows)")
		rssMB  = fl.Int("d2d-rss-mb", DefaultRSSLimit>>20, "stop d2d when it stays above this many MB of memory (0 = no limit); the bot then restarts it")
	)
	if err := fl.Parse(args); err != nil {
		return exitSetup
	}
	if *ver {
		fmt.Fprintln(d.Stdout, VersionLine())
		return exitOK
	}
	if *asJSON && !*dry {
		fmt.Fprintln(d.Stderr, "didle: --json goes with --dry-run")
		return exitSetup
	}
	if *swapFr != "" {
		return helperMain(d, *swapFr, firstNonEmpty(d.GOOS, runtime.GOOS), *rollbk)
	}
	if *update && (*rollbk || *clean) || *rollbk && *clean {
		fmt.Fprintln(d.Stderr, "didle: --update, --rollback and --clean-update are separate commands")
		return exitSetup
	}
	if *check && !*update && (*rollbk || *clean) {
		fmt.Fprintln(d.Stderr, "didle: --check goes with --update")
		return exitSetup
	}
	fail := func(code int, format string, a ...any) int {
		fmt.Fprintf(d.Stderr, "didle: "+format+"\n", a...)
		return code
	}

	root := filepath.Dir(d.Exe)
	goos := firstNonEmpty(d.GOOS, runtime.GOOS)
	l, err := FindLayoutOS(os.DirFS(root), root, goos)
	if err != nil {
		return fail(exitSetup, "%v", err)
	}
	if err := CheckBundlePath(os.DirFS(root), root, goos); err != nil {
		return fail(exitSetup, "%v", err)
	}
	patchSrc := d.PatchSrc
	if patchSrc.SHA256 == "" {
		patchSrc = DefaultPatchSource
	}
	if *data != "" {
		if l.Data, err = filepath.Abs(*data); err != nil {
			return fail(exitSetup, "%v", err)
		}
	}
	if fl.NArg() > 0 {
		if fl.Arg(0) == "status" {
			newUpdater(d, root, l.Data, Settings{}, goos).printLastSwap() // stderr: --json on stdout stays clean
		}
		return subcommand(ctx, d, fl.Args(), l.Data, *grace, *data != "")
	}
	if err := os.MkdirAll(l.Data, 0o700); err != nil {
		return fail(exitSetup, "cannot use the data folder %s: %v (pass --data with a folder you can write to)", l.Data, err)
	}
	securePath(l.Data, true) // Windows: owner-only ACL (the 0700 above means nothing there); no-op elsewhere

	setFile := filepath.Join(l.Data, "didle.json")
	set, err := LoadSettings(setFile)
	if err != nil {
		return fail(exitSetup, "%v", err)
	}
	upd := newUpdater(d, root, l.Data, set, goos)
	if *selftu == "" && !*clean {
		upd.printLastSwap()
		if d.Tmp != "" {
			cleanSwapHelpers(d.Tmp, upd.now(), d.alive())
		}
	}
	switch {
	case *selftu != "":
		return upd.selfTest(*selftu)
	case *update:
		return upd.cmdUpdate(ctx, *check)
	case *rollbk:
		return upd.cmdRollback()
	case *clean:
		return upd.cmdClean()
	}
	hasHero := firstNonEmpty(*game, set.Game) != "" && firstNonEmpty(*name, set.Name) != ""
	if !*check && !*dry && !*cons {
		// A double-click on Windows hides the console, but only once the first-run questions are answered (they need it).
		dbl := !*bg && d.DoubleClick != nil && d.DoubleClick() && hasHero
		// Windows, user decision 2026-12-03 (ux review I8): once the first-run questions are answered a start from any
		// console runs hidden too, so closing a console window can no longer kill the bot. --console opts out.
		if goos == "windows" && hasHero && !*bg && !*setup {
			dbl = true
		}
		if *bg && !hasHero {
			return fail(exitSetup, "--background needs a game folder and a hero name; start didle once without it to answer the first-run questions")
		}
		if *bg || dbl {
			return startBackground(d, args, l.Data, dbl, dbl || *open)
		}
	}
	if !*check && !*dry {
		if done, code := upd.startupApply(args); done {
			return code
		}
	}
	if *game != "" {
		if set.Game, err = filepath.Abs(*game); err != nil {
			return fail(exitSetup, "%v", err)
		}
	}
	set.Name = firstNonEmpty(*name, set.Name)
	if *name == "" { // a plain start or reopen resumes the hero last played, not the first one typed into the wizard
		if a := ActiveHero(os.DirFS(l.Data)); a != "" {
			set.Name = a
		}
	}
	set.Goals = firstNonEmpty(*goals, set.Goals)
	set.Access = firstNonEmpty(*access, set.Access)
	set.Iface = firstNonEmpty(*iface, set.Iface)
	if *class != "" {
		c, err := ParseClass(*class)
		if err != nil {
			return fail(exitSetup, "%v", err)
		}
		set.Class = &c
	}
	load := d.Tables
	if load == nil {
		load = LoadTables
	}
	tables, err := load()
	if err != nil {
		return fail(exitFail, "%v", err)
	}
	// --check and --dry-run never ask: they say what is missing, one sentence per item.
	if *check || *dry {
		if m := set.Missing(!*check); len(m) > 0 {
			for _, s := range m {
				fmt.Fprintf(d.Stderr, "didle: missing: %s\n", s)
			}
			return exitSetup
		}
	}
	// First run (or --setup): ask. Only on a terminal; a script that passes no game folder still gets the sentence.
	// The browser page and the terminal questions write the same didle.json.
	var web *WebSetup
	if d.Stdin != nil && !*check && !*dry && (*setup || d.Interactive && (set.Game == "" || set.Name == "")) {
		w, err := newWizard(d, l.Data, tables, *offer)
		if err != nil {
			return fail(exitFail, "%v", err)
		}
		if d.WebSetup && !*termQ {
			if web, err = StartWebSetup(d.Listen, w, set, func(s Settings) error { return SaveSettings(setFile, s) }); err != nil {
				return fail(exitFail, "%v", err)
			}
			defer web.Close()
			fmt.Fprintf(d.Stdout, "Setup is open in your browser: %s\nIf it did not open, copy that link into a browser on this computer. To answer here instead, press Ctrl+C and run: didle --terminal\n", web.URL())
			if d.Open != nil {
				d.Open(web.URL())
			}
			if set, err = web.Wait(ctx); err != nil {
				return fail(exitSetup, "%v", err)
			}
			*open = false // the setup tab follows the launcher to the dashboard
		} else {
			if set, err = w.Run(ctx, set); err != nil {
				return fail(exitSetup, "%v", err)
			}
			if err := SaveSettings(setFile, set); err != nil {
				return fail(exitFail, "cannot save the settings: %v", err)
			}
		}
		if goos == "windows" && !*cons && !*check && !*dry && set.Game != "" && set.Name != "" {
			return startBackground(d, args, l.Data, true, true) // the answers are saved: carry on hidden (I8)
		}
	}
	if *check {
		set, err = set.ValidateFolder()
	} else {
		set, err = set.Validate()
	}
	if err != nil {
		return fail(exitSetup, "%v", err)
	}
	rep := CheckGame(os.DirFS(set.Game), tables)
	info := d.Stdout
	if *asJSON {
		info = d.Stderr // stdout carries the JSON only
	}
	fmt.Fprintf(info, "game folder: %s (%s)\n", rep.Headline(), rep.Summary)
	// A verified patch installer in the data folder replaces the folder's own Patch_D2.mpq as the version (patchuse.go).
	patched := rep.Verdict == VerdictWrongVersion && PatchVerified(l.Data, patchSrc)
	if patched {
		fmt.Fprintf(info, "the pinned 1.14d patch installer in %s is used as the patch layer\n", PatchDir(l.Data))
	}
	ntf := newNotifier(d, set, l.Data)
	if rep.Verdict != VerdictOK && !*check && !*dry {
		ntf.Notify("game-files", rep.Verdict, "d.idle: game folder problem", firstNonEmpty(rep.Fix, rep.Summary))
	}
	if !rep.Launchable(*ignore || patched) {
		return fail(exitSetup, "%s", rep.Fix)
	}
	if rep.Verdict != VerdictOK && !patched {
		fmt.Fprintf(info, "warning: %s Patch_D2.mpq fingerprint %s\n", rep.Fix, rep.SHA256)
	}
	gameDir := filepath.Join(set.Game, rep.Sub)
	if firstNonEmpty(d.GOOS, runtime.GOOS) == "linux" {
		if lr := CheckLibs(l.Daemon, filepath.Join(filepath.Dir(l.Daemon), "lib"), d.Getenv("LD_LIBRARY_PATH"), systemDirs()); !lr.OK() {
			return fail(exitSetup, "%s", lr.Message())
		}
	}
	if *check {
		return exitOK
	}

	bind, watchTok, err := d.exposure(set, filepath.Join(l.Data, "watch.token"))
	if err != nil {
		return fail(exitSetup, "%v", err)
	}
	saved := HasSave(os.DirFS(l.Data), set.Name)
	if !saved && (HasLegacySave(os.DirFS(l.Data), set.Name) || enginesave.HasSave(d.SaveDirs, set.Name)) {
		// winfix2 rule: never create a level-1 hero over an existing save.
		return fail(exitSetup, "hero %s has a saved game outside the bundle (%s), but this launcher keeps heroes in %s. "+
			"Copy %s.d2s (and its .key/.ma0 files) from that folder into %s, or pick another --name; nothing was started or created.",
			set.Name, legacyWhere(d.SaveDirs, l.Data), filepath.Join(l.Data, "save"), set.Name, filepath.Join(l.Data, "save"))
	}
	if stale := StaleMeasured(d.Environ); len(stale) > 0 {
		fmt.Fprintf(d.Stderr, "didle: warning: %s is set in this environment (a measured-run marker); it is removed for the game and the bot, which would otherwise refuse paygold and direct equip. Unset it to silence this.\n", strings.Join(stale, ", "))
	}
	runDir := RunDir(d.Getenv, d.Tmp, d.UID, l.Data)
	ports, err := PickPorts(d.Listen)
	if err != nil {
		return fail(exitFail, "%v", err)
	}
	patch := PatchPath(l.Data)
	if fi, err := os.Stat(patch); err != nil || !fi.Mode().IsRegular() {
		patch = ""
	}
	plan, err := BuildPlan(PlanInput{L: l, Patch: patch, Game: gameDir, Set: set, Saved: saved, Ports: ports, RunDir: runDir,
		Token: d.Token(), BaseEnv: d.Environ, Realtime: true, Bind: bind, WatchToken: watchTok})
	if err != nil {
		return fail(exitSetup, "%v", err)
	}
	if web != nil {
		web.Ready(plan.Dashboard, func() string { b, _ := os.ReadFile(plan.TokenFile); return string(b) })
	}
	withLibPath(&plan, filepath.Join(filepath.Dir(l.Daemon), "lib"), firstNonEmpty(d.GOOS, runtime.GOOS))
	if *dry {
		if *asJSON {
			if err := plan.WriteJSON(d.Stdout); err != nil {
				return fail(exitFail, "%v", err)
			}
			return exitOK
		}
		fmt.Fprint(d.Stdout, plan.Masked())
		return exitOK
	}

	if err := os.MkdirAll(filepath.Join(runDir, "shots"), 0o700); err != nil {
		return fail(exitFail, "cannot create %s: %v", runDir, err)
	}
	release, err := AcquireLock(filepath.Join(l.Data, "didle.lock"))
	if err != nil {
		return fail(exitSetup, "%v", err)
	}
	defer release()
	// The lock proves no launcher runs on this data folder, so any program of it that still runs is an orphan of a
	// crashed one. Two engines on one save corrupt it: end them, or refuse to start.
	if left := d.orphans().sweep(l.Data, *grace, func(f string, a ...any) { fmt.Fprintf(d.Stderr, "didle: "+f+"\n", a...) }); len(left) > 0 {
		return fail(exitFail, "a launcher that died left processes of this data folder running (%s) and they would not stop; end them (kill <pid>), then start again", orphanNote(left))
	}
	if err := recordDataVersion(l.Data); err != nil {
		fmt.Fprintf(d.Stderr, "didle: cannot record the bundle version in %s: %v\n", l.Data, err)
	}
	if err := SaveSettings(setFile, set); err != nil {
		return fail(exitFail, "cannot save the settings: %v", err)
	}

	if set.UpdateCheck {
		var wg sync.WaitGroup
		cctx, stopCheck := context.WithCancel(ctx)
		wg.Add(1)
		go func() { defer wg.Done(); newUpdater(d, root, l.Data, set, goos).startupCheck(cctx) }()
		defer func() { stopCheck(); wg.Wait() }()
	}
	// The dashboard address is known now; the token appears once d2bot has created it.
	// run waits for announce before returning, so nothing writes to d.Stdout after run is done.
	actx, stopAnnounce := context.WithCancel(ctx)
	announced := make(chan struct{})
	go func() { defer close(announced); announce(actx, d, plan, set, *open) }()
	defer func() { stopAnnounce(); <-announced }()
	logDir := filepath.Join(l.Data, "logs")
	if old, err := readState(filepath.Join(l.Data, "state.json")); err == nil && old.PID != os.Getpid() && !d.alive()(old.PID) {
		removeUIFiles(d) // the dead run left the app's token copy and address behind
		ntf.Notify("crash", fmt.Sprint("stale-", old.PID), "d.idle stopped unexpectedly", "The last run ended without a clean stop (pid "+fmt.Sprint(old.PID)+"). d.idle is starting again; logs are in "+logDir+".")
	}
	_ = os.Remove(filepath.Join(l.Data, stopRequestFile)) // a request from before this start is not for us
	_ = os.Remove(filepath.Join(l.Data, "last-exit.json"))
	keeper := newStateKeeper(filepath.Join(l.Data, "state.json"), stateDoc{PID: os.Getpid(), Dashboard: plan.Dashboard, Ports: ports,
		Started: d.clock().UTC().Format(time.RFC3339), Version: bundleVersion, Data: l.Data, Game: rep.Verdict}, d.clock)
	keeper.write()
	defer publishUIAddr(d, plan.Dashboard)()
	if d.StartTray != nil && trayWanted(d, goos) && trayEnabled(set, d.Getenv) {
		d.StartTray(d.Exe, l.Data) // the hidden tray helper (every platform: it outlives the launcher and `didle stop`, one per data folder, until Quit d.idle, `didle tray off` or logoff)
	}
	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()
	var stopAsked atomic.Bool
	hbDone := make(chan struct{})
	go func() {
		defer close(hbDone)
		heartbeat(runCtx, d, keeper, l.Data, plan.TokenFile, func() { stopAsked.Store(true); cancelRun() })
	}()
	// finish records why the launcher ended (last-exit.json), then retires state.json; the order lets a reader that
	// sees no state file find the reason.
	pr := &probe{Dash: plan.Dashboard, TokenFile: plan.TokenFile, Root: root, Keeper: keeper, N: ntf,
		Get: httpGet, Ready: readyUpdate, Tick: func() <-chan time.Time { return time.After(probeEvery) }}
	if d.HTTPGet != nil {
		pr.Get = d.HTTPGet
	}
	if d.ReadyUpdate != nil {
		pr.Ready = d.ReadyUpdate
	}
	if d.MonTick != nil {
		pr.Tick = d.MonTick
	}
	monDone := make(chan struct{})
	go func() { defer close(monDone); pr.loop(runCtx) }()
	finish := func(code int, reason string) int {
		cancelRun()
		<-hbDone
		<-monDone
		if code != exitOK {
			ntf.Notify("crash", fmt.Sprint(os.Getpid()), "d.idle stopped unexpectedly", clip(reason, 200)+" Logs: "+logDir)
		}
		_ = writeLastExit(l.Data, lastExit{Time: d.clock().UTC().Format(time.RFC3339), Code: code, Reason: reason, PID: os.Getpid(), Version: bundleVersion, Logs: logDir})
		keeper.close()
		if code == exitOK {
			_ = os.RemoveAll(runDir) // sockets and screenshots of this run; every child is gone by now
		}
		return code
	}

	logf := func(f string, a ...any) { fmt.Fprintf(d.Stderr, "didle: "+f+"\n", a...) }
	if err := Run(runCtx, d.NewRunner(logDir), plan, RunOpts{Grace: *grace, Logf: logf, Watch: ProcWatch(uint64(max(*rssMB, 0))<<20, logf)}); err != nil {
		code := fail(exitFail, "%v (logs in %s)", err, logDir)
		return finish(code, err.Error())
	}
	reason := "the bot exited cleanly"
	switch {
	case stopAsked.Load():
		reason = "stopped by didle stop"
	case ctx.Err() != nil:
		reason = "stopped by Ctrl+C or a termination signal"
	}
	return finish(exitOK, reason)
}

// heartbeat rewrites state.json every HeartbeatEvery, marks the launcher running once d2bot has made the dashboard
// token (existence only; the content is never read here), and turns a stop request into the normal stop.
func heartbeat(ctx context.Context, d deps, k *stateKeeper, dataDir, tokenFile string, onStop func()) {
	last := d.clock()
	for {
		select {
		case <-ctx.Done():
			return
		case <-d.beat():
		}
		stopFile := filepath.Join(dataDir, stopRequestFile)
		if _, err := os.Stat(stopFile); err == nil {
			// Windows refuses to delete a file its writer (`didle stop`) still has open; retry, as for state.json.
			_ = retrySharing(func() error { return os.Remove(stopFile) })
			k.setState(stStopping)
			onStop()
			return
		}
		if _, err := os.Stat(tokenFile); err == nil {
			k.setState(stRunning)
		}
		if now := d.clock(); now.Sub(last) >= HeartbeatEvery {
			k.write()
			last = now
		}
	}
}

// subcommand runs `didle status [--json]` and `didle stop`; both only read or signal through the data folder.
func subcommand(ctx context.Context, d deps, args []string, dataDir string, grace time.Duration, customData bool) int {
	switch args[0] {
	case "open", "status", "stop", "tray":
		// --data after the word is accepted like the one before it
		rest, dd, err := dataAfterWord(args[1:])
		if err != nil {
			fmt.Fprintf(d.Stderr, "didle: %v\n", err)
			return exitSetup
		}
		args = append([]string{args[0]}, rest...)
		if dd != "" {
			dataDir = dd
		}
	}
	switch args[0] {
	case "open":
		if len(args) > 1 {
			break
		}
		return cmdOpen(d, dataDir)
	case "notify":
		return cmdNotify(d, dataDir, args[1:])
	case "tray":
		return cmdTray(ctx, d, dataDir, grace, args[1:])
	case "autostart":
		e := autostartEnv{GOOS: firstNonEmpty(d.GOOS, runtime.GOOS), Home: d.Home, Getenv: d.Getenv, Exe: d.Exe, Reg: d.Reg}
		if customData {
			e.Data = dataDir
		}
		if e.Reg == nil {
			e.Reg = regExe{Run: realReg}
		}
		return cmdAutostart(d, e, args[1:])
	}
	fs := flag.NewFlagSet("didle "+args[0], flag.ContinueOnError)
	fs.SetOutput(d.Stderr)
	asJSON := fs.Bool("json", false, "status: print JSON")
	switch args[0] {
	case "status", "stop":
	default:
		fmt.Fprintf(d.Stderr, "didle: unknown command %q (commands: status [--json], stop, open, autostart on|off|status, notify, tray)\n", args[0])
		return exitSetup
	}
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 || *asJSON && args[0] != "status" {
		fmt.Fprintf(d.Stderr, "didle: usage: didle status [--json] | didle stop\n")
		return exitSetup
	}
	if args[0] == "status" {
		return cmdStatus(d, dataDir, *asJSON)
	}
	return cmdStop(ctx, d, dataDir, grace)
}

// exposure resolves the listen address and the access token for the access setting. Loopback needs neither (d2bot
// makes its own token). lan or tailscale returns the interface address and a stored token of MinTokenLen or more,
// created when missing; any failure refuses the start.
func (d deps) exposure(set Settings, tokenFile string) (bind, token string, err error) {
	if !Exposed(set.Access) {
		return "127.0.0.1", "", nil
	}
	ifs := d.Interfaces
	if ifs == nil {
		ifs = SystemInterfaces
	}
	list, err := ifs()
	if err != nil {
		return "", "", fmt.Errorf("cannot list the network interfaces: %v", err)
	}
	if bind, err = ResolveBind(set, list); err != nil {
		return "", "", err
	}
	r := d.Rand
	if r == nil {
		r = RandomSource
	}
	if token, err = EnsureToken(tokenFile, r); err != nil {
		return "", "", err
	}
	return bind, token, nil
}

// announce prints the dashboard address and, once d2bot has written the token file, the URL that logs the owner in.
func announce(ctx context.Context, d deps, p Plan, set Settings, open bool) {
	if Exposed(set.Access) {
		fmt.Fprintf(d.Stdout, "dashboard (%s): %s\nthis is plain http: anyone on that network who gets the link below can open the dashboard; prefer tailscale\n", set.Access, p.Dashboard)
	} else {
		fmt.Fprintf(d.Stdout, "dashboard (this computer only): %s\n", p.Dashboard)
	}
	tok, ok := waitToken(ctx, func() string { b, _ := os.ReadFile(p.TokenFile); return string(b) }, d.Tick)
	if !ok {
		return
	}
	securePath(p.TokenFile, false) // d2bot wrote it with mode 0600, which Windows ignores
	u := DashboardURL(p.Dashboard, tok)
	if d.HideLink {
		fmt.Fprintln(d.Stdout, "open: run didle open for the login link (it holds your access token, so it is not written to the log)")
	} else {
		fmt.Fprintf(d.Stdout, "open: %s\n(the link holds your access token: do not share it)\n", u)
	}
	if open && d.Open != nil {
		d.openAppWhenUp(ctx, p.Dashboard, p.TokenFile, u, d.Tick)
	}
}

// waitToken polls read until it returns a non-blank token or ctx ends. tick yields one wake-up per call.
func waitToken(ctx context.Context, read func() string, tick func() <-chan time.Time) (string, bool) {
	for {
		if t := strings.TrimSpace(read()); t != "" {
			return t, true
		}
		select {
		case <-ctx.Done():
			return "", false
		case <-tick():
		}
	}
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

// withLibPath lets d2d find the libraries the bundle ships in d2d/lib (U: the fork's binary has no rpath for them
// that has been checked; LD_LIBRARY_PATH works either way). The system's own path stays behind it.
// On Windows the variable is PATH (matched without case) and the separator is ";"; the DLLs sit next to d2d.exe there
// (didlepack --os windows), which the loader searches first, so this is the second route.
func withLibPath(p *Plan, lib, goos string) {
	if fi, err := os.Stat(lib); err != nil || !fi.IsDir() {
		return
	}
	name, sep := libPathVar(goos), ":"
	if goos == "windows" {
		sep = ";"
	}
	env := append([]string(nil), p.Bot.Env...)
	val := lib
	for i, e := range env {
		if k, rest, ok := strings.Cut(e, "="); ok && envKeyEqual(goos, k, name) {
			if rest != "" {
				val += sep + rest
			}
			env = append(env[:i], env[i+1:]...)
			break
		}
	}
	env = append(env, name+"="+val)
	p.Bot.Env = env
}

// legacyWhere names the folders that may hold the old save, for the refusal message.
func legacyWhere(dirs []string, data string) string {
	out := append([]string(nil), dirs...)
	out = append(out, filepath.Join(data, "config", "d2d", "save"))
	return strings.Join(out, " or ")
}

// dataAfterWord takes `--data DIR` (also -data DIR and --data=DIR) out of the words after a subcommand.
func dataAfterWord(args []string) (rest []string, data string, err error) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, val, hasVal := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if name != "data" || !strings.HasPrefix(a, "-") {
			rest = append(rest, a)
			continue
		}
		if !hasVal {
			if i+1 >= len(args) {
				return nil, "", fmt.Errorf("--data needs a folder")
			}
			i++
			val = args[i]
		}
		if data, err = filepath.Abs(val); err != nil {
			return nil, "", err
		}
	}
	return rest, data, nil
}
