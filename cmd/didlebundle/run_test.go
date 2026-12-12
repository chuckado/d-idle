package main

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func testLayout() Layout {
	return Layout{Root: "/b", Bot: "/b/bin/d2bot", Tap: "/b/bin/d2dview", Daemon: "/b/d2d/d2d", Data: "/b/data"}
}

func testInput(saved bool, class *int) PlanInput {
	return PlanInput{L: testLayout(), Game: "/games/D2", Set: Settings{Game: "/games/D2", Name: "Zapp", Class: class},
		Saved: saved, Ports: Ports{40001, 40002, 40003, 40004}, RunDir: "/run/user/1000/didle-abcd", Token: "sekret", Realtime: true}
}

func TestBuildPlan(t *testing.T) {
	c := 2
	p, err := BuildPlan(testInput(false, &c))
	if err != nil {
		t.Fatal(err)
	}
	if p.Dashboard != "http://127.0.0.1:40001" || p.Ctl != pj("/run/user/1000/didle-abcd/d2d.sock.ctl") {
		t.Fatalf("%+v", p)
	}
	args := strings.Join(p.Bot.Args, " ")
	for _, w := range []string{"--backend d2d --managed", "--addr 127.0.0.1:40004", "--char Zapp", "--d2d-dial " + p.Ctl, "--d2d-class 2", "--goals " + DefaultGoals} {
		if !strings.Contains(args, w) {
			t.Errorf("bot args lack %q: %s", w, args)
		}
	}
	if strings.Contains(args, "lockstep") {
		t.Error("realtime run passes --lockstep")
	}
	env := strings.Join(p.Bot.Env, "\n")
	for _, w := range []string{"D2D_BIN=/b/d2d/d2d", "D2D_DATA=/games/D2", "D2BOT_WATCH_ADDR=127.0.0.1:40001", "D2BOT_WATCH_ANSWER_ADDR=127.0.0.1:40002",
		"D2DVIEW_ADDR=127.0.0.1:40003", "D2BOT_WATCH_TOKEN_FILE=" + pj("/b/data/watch.token"), "D2BOT_DATA=/b/data"} {
		if !strings.Contains(env, w) {
			t.Errorf("env lacks %q", w)
		}
	}
	// nothing may listen beyond this computer
	for _, e := range p.Bot.Env {
		if strings.Contains(e, "0.0.0.0") || strings.Contains(e, "[::]") {
			t.Errorf("wide address in %s", e)
		}
	}
	for _, a := range append(p.Tap.Args, p.Bot.Args...) {
		if strings.Contains(a, "0.0.0.0") {
			t.Errorf("wide address in %s", a)
		}
	}
	if m := p.Masked(); strings.Contains(m, "sekret") || !strings.Contains(m, "D2DVIEW_TOKEN=***") {
		t.Errorf("masked output leaks or lacks the mask:\n%s", m)
	}
}

// Build flexibility: the class is a number from the settings (any class), never a literal; a saved hero loads (-1).
func TestBuildPlanClasses(t *testing.T) {
	for _, c := range []int{0, 4, 6} {
		c := c
		p, err := BuildPlan(testInput(false, &c))
		if err != nil || !strings.Contains(strings.Join(p.Bot.Args, " "), "--d2d-class "+string(rune('0'+c))) {
			t.Errorf("class %d: %v %v", c, p.Bot.Args, err)
		}
	}
	p, err := BuildPlan(testInput(true, nil))
	if err != nil || !strings.Contains(strings.Join(p.Bot.Args, " "), "--d2d-class -1") {
		t.Errorf("saved hero: %v %v", p.Bot.Args, err)
	}
	if _, err := BuildPlan(testInput(false, nil)); err == nil || !strings.Contains(err.Error(), "--class") {
		t.Errorf("new hero without class: %v", err)
	}
	in := testInput(true, nil)
	in.Realtime = false
	if p, _ := BuildPlan(in); !strings.Contains(strings.Join(p.Bot.Args, " "), "--d2d-args --lockstep") {
		t.Error("lab clock lost")
	}
}

func TestBuildPlanRefusals(t *testing.T) {
	in := testInput(true, nil)
	in.Set.Access = AccessLAN
	if _, err := BuildPlan(in); err == nil {
		t.Error("lan access accepted")
	}
	in = testInput(true, nil)
	in.RunDir = "/run/" + strings.Repeat("x", 120)
	if _, err := BuildPlan(in); err == nil || !strings.Contains(err.Error(), "too long") {
		t.Errorf("long socket path: %v", err)
	}
	in = testInput(true, nil)
	in.Ports.Tap = 0
	if _, err := BuildPlan(in); err == nil {
		t.Error("port 0 accepted")
	}
}

func TestLoopback(t *testing.T) {
	for a, want := range map[string]bool{"127.0.0.1:1": true, "localhost:8": true, "[::1]:9": true, "0.0.0.0:1": false, "example.org:1": false,
		":8891": false, "example.com:80": false, "nonsense": false} {
		if Loopback(a) != want {
			t.Errorf("Loopback(%q) = %v", a, !want)
		}
	}
}

func TestPickPortsDistinct(t *testing.T) {
	p, err := PickPorts(net.Listen)
	if err != nil {
		t.Skip("no loopback networking here:", err)
	}
	seen := map[int]bool{p.Watch: true, p.Answer: true, p.Tap: true, p.API: true}
	if len(seen) != 4 || seen[0] {
		t.Fatalf("%+v", p)
	}
	_, err = PickPorts(func(string, string) (net.Listener, error) { return nil, errors.New("boom") })
	if err == nil {
		t.Fatal("listen error swallowed")
	}
}

func TestRunDir(t *testing.T) {
	env := func(k string) string {
		if k == "XDG_RUNTIME_DIR" {
			return "/run/user/7"
		}
		return ""
	}
	a := RunDir(env, "/tmp", 7, "/data/a")
	if !strings.HasPrefix(a, pj("/run/user/7/didle-")) || a == RunDir(env, "/tmp", 7, "/data/b") {
		t.Fatalf("%s", a)
	}
	if b := RunDir(func(string) string { return "" }, "/tmp", 7, "/data/a"); !strings.HasPrefix(b, pj("/tmp/didle-7/didle-")) {
		t.Fatalf("%s", b)
	}
}

func TestDashboardURL(t *testing.T) {
	if got := DashboardURL("http://127.0.0.1:1", " tok\n"); got != "http://127.0.0.1:1/watch?t=tok" {
		t.Error(got)
	}
	if got := DashboardURL("http://127.0.0.1:1", ""); got != "http://127.0.0.1:1/watch" {
		t.Error(got)
	}
}

// fakeRunner records starts and signals; a child ends when told to (or on its own through exit).
type fakeRunner struct {
	mu       sync.Mutex
	log      []string
	procs    map[string]*fakeProc
	failOn   string
	stubborn map[string]bool // ignores SIGTERM, ends only on Kill
}

type fakeProc struct {
	r    *fakeRunner
	name string
	end  chan error
}

func newFake() *fakeRunner {
	return &fakeRunner{procs: map[string]*fakeProc{}, stubborn: map[string]bool{}}
}

func (r *fakeRunner) note(s string) { r.mu.Lock(); r.log = append(r.log, s); r.mu.Unlock() }

func (r *fakeRunner) events() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return strings.Join(r.log, ",")
}

func (r *fakeRunner) Start(c Cmd) (Proc, error) {
	if c.Name == r.failOn {
		return nil, errors.New("no such file")
	}
	p := &fakeProc{r: r, name: c.Name, end: make(chan error, 1)}
	r.mu.Lock()
	r.procs[c.Name] = p
	r.mu.Unlock()
	r.note("start " + c.Name)
	return p, nil
}

func (r *fakeRunner) proc(n string) *fakeProc { r.mu.Lock(); defer r.mu.Unlock(); return r.procs[n] }

func (p *fakeProc) Wait() error { return <-p.end }
func (p *fakeProc) Signal(os.Signal) error {
	p.r.note("term " + p.name)
	if !p.r.stubborn[p.name] {
		p.end <- nil
	}
	return nil
}
func (p *fakeProc) Kill() error {
	p.r.note("kill " + p.name)
	p.end <- errors.New("killed")
	return nil
}

func testPlan() Plan { return Plan{Tap: Cmd{Name: "d2dview"}, Bot: Cmd{Name: "d2bot"}} }

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	for i := 0; i < 2000 && !ok(); i++ {
		time.Sleep(time.Millisecond)
	}
	if !ok() {
		t.Fatal("condition never became true")
	}
}

func TestRunStopOrder(t *testing.T) {
	r := newFake()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, r, testPlan(), RunOpts{}) }()
	waitFor(t, func() bool { return strings.HasSuffix(r.events(), "start d2bot") })
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	// the bot first and alone, then the tap
	if got := r.events(); got != "start d2dview,start d2bot,term d2bot,term d2dview" {
		t.Fatalf("events %s", got)
	}
}

func TestRunKillsAfterGrace(t *testing.T) {
	r := newFake()
	r.stubborn["d2bot"] = true
	tick := make(chan time.Time)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, r, testPlan(), RunOpts{After: func(time.Duration) <-chan time.Time { return tick }})
	}()
	waitFor(t, func() bool { return strings.HasSuffix(r.events(), "start d2bot") })
	cancel()
	waitFor(t, func() bool { return strings.HasSuffix(r.events(), "term d2bot") })
	if strings.Contains(r.events(), "kill") {
		t.Fatal("killed before the grace ran out")
	}
	tick <- time.Now()                                 // the fake clock: grace is over
	if err := <-done; !errors.Is(err, errNotStopped) { // a killed bot is not a clean stop
		t.Fatalf("err %v", err)
	}
	if got := r.events(); got != "start d2dview,start d2bot,term d2bot,kill d2bot,term d2dview" {
		t.Fatalf("events %s", got)
	}
}

func TestRunBotExits(t *testing.T) {
	r := newFake()
	done := make(chan error, 1)
	go func() { done <- Run(context.Background(), r, testPlan(), RunOpts{}) }()
	waitFor(t, func() bool { return r.proc("d2bot") != nil })
	r.proc("d2bot").end <- errors.New("exit status 6")
	err := <-done
	if err == nil || !strings.Contains(err.Error(), "d2bot exited") {
		t.Fatalf("err %v", err)
	}
	if !strings.HasSuffix(r.events(), "term d2dview") {
		t.Fatalf("tap not stopped: %s", r.events())
	}
}

func TestRunTapDies(t *testing.T) {
	r := newFake()
	done := make(chan error, 1)
	go func() { done <- Run(context.Background(), r, testPlan(), RunOpts{}) }()
	waitFor(t, func() bool { return r.proc("d2bot") != nil })
	r.proc("d2dview").end <- errors.New("crash")
	if err := <-done; err == nil || !strings.Contains(err.Error(), "d2dview exited") {
		t.Fatalf("err %v", err)
	}
	if !strings.Contains(r.events(), "term d2bot") {
		t.Fatalf("bot not stopped: %s", r.events())
	}
}

func TestRunStartFailure(t *testing.T) {
	r := newFake()
	r.failOn = "d2bot"
	err := Run(context.Background(), r, testPlan(), RunOpts{})
	if err == nil || !strings.Contains(err.Error(), "cannot start d2bot") {
		t.Fatalf("err %v", err)
	}
	if !strings.Contains(r.events(), "term d2dview") {
		t.Fatalf("tap left running: %s", r.events())
	}
}

func TestWaitToken(t *testing.T) {
	n := 0
	read := func() string {
		n++
		if n < 3 {
			return " \n"
		}
		return "abc\n"
	}
	tick := func() <-chan time.Time { c := make(chan time.Time, 1); c <- time.Now(); return c }
	if tok, ok := waitToken(context.Background(), read, tick); !ok || tok != "abc" {
		t.Fatalf("%q %v", tok, ok)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, ok := waitToken(ctx, func() string { return "" }, func() <-chan time.Time { return nil }); ok {
		t.Fatal("token from nowhere")
	}
}

// The real runner, with a harmless child: start, signal, wait, log file written.
func TestExecRunner(t *testing.T) {
	sh, err := os.Stat("/bin/sh")
	if err != nil || sh.IsDir() {
		t.Skip("no /bin/sh")
	}
	dir := t.TempDir()
	r := ExecRunner{LogDir: filepath.Join(dir, "logs")}
	p, err := r.Start(Cmd{Name: "kid", Path: "/bin/sh", Args: []string{"-c", "echo hello; exec sleep 60"}, Env: []string{"PATH=/usr/bin:/bin"}})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- p.Wait() }()
	if err := p.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err == nil {
		t.Error("an interrupted child reported success")
	}
	if _, err := os.Stat(filepath.Join(dir, "logs", "kid.log")); err != nil {
		t.Error(err)
	}
	if _, err := r.Start(Cmd{Name: "nope", Path: filepath.Join(dir, "missing")}); err == nil {
		t.Error("missing binary started")
	}
}

func TestLock(t *testing.T) {
	f := filepath.Join(t.TempDir(), "l")
	rel, err := AcquireLock(f)
	if err != nil {
		t.Skip("no flock here:", err)
	}
	if _, err := AcquireLock(f); err == nil || !strings.Contains(err.Error(), "already running") {
		t.Fatalf("second lock: %v", err)
	}
	rel()
	rel2, err := AcquireLock(f)
	if err != nil {
		t.Fatalf("after release: %v", err)
	}
	rel2()
}

// ---- the whole start path over a temp bundle, a tiny fake game folder and the fake runner ----

func writeFile(t *testing.T, p, body string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
}

func setupMachine(t *testing.T) (deps, *fakeRunner, *bytes.Buffer, *bytes.Buffer, string) {
	t.Helper()
	root := t.TempDir()
	for _, f := range []string{"bin/d2bot", "bin/d2dview", "d2d/d2d", "didle"} {
		writeFile(t, filepath.Join(root, f), "x", 0o755)
	}
	writeFile(t, filepath.Join(root, "licenses", "GPL.txt"), "x", 0o644)
	writeFile(t, filepath.Join(root, "SOURCE.txt"), "x", 0o644)
	game := filepath.Join(t.TempDir(), "My Game ü") // a space and a non-ASCII letter: the 0.1.2 installer break
	writeFile(t, filepath.Join(game, "d2data.mpq"), "MPQ\x1adata-data", 0o644)
	writeFile(t, filepath.Join(game, "Patch_D2.mpq"), "MPQ\x1apatch-114d", 0o644)
	fr := newFake()
	var out, errb bytes.Buffer
	d := deps{Stdout: &out, Stderr: &errb, Getenv: func(k string) string {
		if k == "XDG_RUNTIME_DIR" {
			return shortRunBase(t)
		}
		return ""
	}, Environ: []string{"PATH=/bin"}, Exe: filepath.Join(root, "didle"), Tmp: t.TempDir(), UID: 1,
		Listen: func(string, string) (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") },
		Token:  func() string { return "t0k" }, NewRunner: func(string) Runner { return fr },
		Tick:   func() <-chan time.Time { return nil },
		Tables: func() (Tables, error) { return tinyTables("patch-114d"), nil }}
	// nothing in a test may show a real notification or reach a real dashboard
	d.Up = func(context.Context, string) bool { return true }
	d.GOOS = "linux"
	d.LookPath = func(string) (string, error) { return "/usr/bin/notify-send", nil }
	d.NotifyStart = func(string, []string, []string) error { return nil }
	d.HTTPGet = func(context.Context, string, string) ([]byte, error) { return nil, errors.New("no dashboard in tests") }
	d.ReadyUpdate = func(string) (string, bool) { return "", false }
	return d, fr, &out, &errb, game
}

func TestRunEndToEnd(t *testing.T) {
	d, fr, out, errb, game := setupMachine(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() { done <- run(ctx, []string{"--game", game, "--name", "Zapp", "--class", "4"}, d) }()
	waitFor(t, func() bool { return strings.HasSuffix(fr.events(), "start d2bot") })
	cancel()
	if rc := <-done; rc != exitOK {
		t.Fatalf("rc %d: %s", rc, errb)
	}
	if !strings.Contains(out.String(), "dashboard (this computer only): http://127.0.0.1:") {
		t.Errorf("no dashboard line: %s", out)
	}
	// the choices are remembered: a second start needs no arguments
	root := filepath.Dir(d.Exe)
	set, err := LoadSettings(filepath.Join(root, "data", "didle.json"))
	if err != nil || set.Name != "Zapp" || set.Class == nil || *set.Class != 4 || set.Game != game {
		t.Fatalf("settings %+v %v", set, err)
	}
	if _, err := os.Stat(filepath.Join(root, "data", "state.json")); err == nil {
		t.Error("state.json left behind after a clean stop")
	}
	// the game folder was only read
	if ents, _ := os.ReadDir(game); len(ents) != 2 {
		t.Errorf("game folder changed: %v", ents)
	}
	fr2 := newFake()
	d.NewRunner = func(string) Runner { return fr2 }
	ctx2, cancel2 := context.WithCancel(context.Background())
	go func() { done <- run(ctx2, nil, d) }()
	waitFor(t, func() bool { return strings.HasSuffix(fr2.events(), "start d2bot") })
	cancel2()
	if rc := <-done; rc != exitOK {
		t.Fatalf("second start rc %d: %s", rc, errb)
	}
}

func TestRunRefusals(t *testing.T) {
	d, fr, _, errb, game := setupMachine(t)
	ctx := context.Background()
	if rc := run(ctx, []string{"--game", game, "--name", "Zapp"}, d); rc != exitSetup || !strings.Contains(errb.String(), "--class") {
		t.Errorf("new hero without class: rc %d %s", rc, errb)
	}
	errb.Reset()
	if rc := run(ctx, []string{"--game", filepath.Join(game, "nope"), "--name", "Zapp", "--class", "1"}, d); rc != exitSetup {
		t.Errorf("missing game: rc %d %s", rc, errb)
	}
	errb.Reset()
	if rc := run(ctx, []string{"--game", game, "--name", "Zapp", "--class", "1", "--access", "lan"}, withIfaces(d, nil)); rc != exitSetup || !strings.Contains(errb.String(), "no private network address") {
		t.Errorf("lan: rc %d %s", rc, errb)
	}
	errb.Reset()
	writeFile(t, filepath.Join(game, "Patch_D2.mpq"), "MPQ\x1apatch-other", 0o644)
	if rc := run(ctx, []string{"--game", game, "--name", "Zapp", "--class", "1"}, d); rc != exitSetup || !strings.Contains(errb.String(), "--ignore-version") {
		t.Errorf("wrong version: rc %d %s", rc, errb)
	}
	if rc := run(ctx, []string{"--game", game, "--name", "Zapp", "--class", "1", "--ignore-version", "--check"}, d); rc != exitOK {
		t.Errorf("--ignore-version --check: rc %d", rc)
	}
	// checking the folder needs no hero name or class
	if rc := run(ctx, []string{"--game", game, "--ignore-version", "--check"}, d); rc != exitOK {
		t.Errorf("--check without --name and --class: rc %d %s", rc, errb)
	}
	if fr.events() != "" {
		t.Errorf("a refused start launched %s", fr.events())
	}
	// an incomplete bundle
	os.Remove(filepath.Join(filepath.Dir(d.Exe), "d2d", "d2d"))
	errb.Reset()
	if rc := run(ctx, []string{"--check"}, d); rc != exitSetup || !strings.Contains(errb.String(), "d2d/d2d is missing") {
		t.Errorf("bundle: rc %d %s", rc, errb)
	}
}

func TestRunDryRun(t *testing.T) {
	d, fr, out, errb, game := setupMachine(t)
	rc := run(context.Background(), []string{"--game", game, "--name", "Zapp", "--class", "1", "--dry-run"}, d)
	if rc != exitOK || fr.events() != "" {
		t.Fatalf("rc %d %s %s", rc, errb, fr.events())
	}
	if s := out.String(); !strings.Contains(s, "--managed") || strings.Contains(s, "t0k") {
		t.Errorf("dry run output:\n%s", s)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(d.Exe), "data", "didle.lock")); err == nil {
		t.Error("a dry run took the lock")
	}
}

func TestHoldConsoleOnFailedDoubleClick(t *testing.T) {
	dbl := func() bool { return true }
	for _, c := range []struct {
		name string
		d    func() bool
		args []string
		code int
		hold bool
	}{
		{"failed double-click", dbl, nil, exitSetup, true},
		{"success", dbl, nil, exitOK, false},
		{"run from a terminal", func() bool { return false }, nil, exitSetup, false},
		{"no double-click hook", nil, nil, exitSetup, false},
		{"background has no window", dbl, []string{"--background"}, exitSetup, false},
		{"check never holds", dbl, []string{"--check"}, exitSetup, false},
	} {
		var errb bytes.Buffer
		in := strings.NewReader("\nleft over")
		holdConsole(deps{Stderr: &errb, Stdin: in, DoubleClick: c.d}, c.args, c.code)
		if got := strings.Contains(errb.String(), "Press Enter"); got != c.hold {
			t.Errorf("%s: prompt shown %v, want %v", c.name, got, c.hold)
		}
		if c.hold && in.Len() == len("\nleft over") {
			t.Errorf("%s: did not wait for Enter", c.name)
		}
	}
}

func TestBuildPlanEngineArgs(t *testing.T) {
	c := 2
	for _, rt := range []bool{true, false} {
		in := testInput(false, &c)
		in.Realtime = rt
		p, err := BuildPlan(in)
		if err != nil {
			t.Fatal(err)
		}
		args := strings.Join(p.Bot.Args, " ")
		for _, w := range []string{"--item-verbs", "--vault-verbs", "--vault-pay", "--read-combat"} {
			if !strings.Contains(args, w) {
				t.Errorf("realtime %v: bot args lack %s: %s", rt, w, args)
			}
		}
		for _, w := range []string{"--lab-verbs", "--no-save", "--respec-verb"} {
			if strings.Contains(args, w) {
				t.Errorf("realtime %v: bot args carry %s", rt, w)
			}
		}
		if rt && strings.Contains(args, "--lockstep") {
			t.Errorf("realtime plan has --lockstep")
		}
	}
}

func TestBuildPlanStripsMeasuredEnv(t *testing.T) {
	c := 2
	in := testInput(false, &c)
	in.BaseEnv = []string{"PATH=/bin", "D2BOT_RUN=old", "D2D_MEASURED_RUN=x", "D2BOT_RUNNER=keep"}
	if got := StaleMeasured(in.BaseEnv); len(got) != 2 {
		t.Errorf("StaleMeasured = %v", got)
	}
	p, err := BuildPlan(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range [][]string{p.Bot.Env, p.Tap.Env} {
		all := strings.Join(e, "\n")
		if strings.Contains(all, "D2BOT_RUN=") || strings.Contains(all, "D2D_MEASURED_RUN") || !strings.Contains(all, "D2BOT_RUNNER=keep") {
			t.Errorf("env %v", e)
		}
	}
}

// d.idle mode (user decision 2026-12-08): a bundle that carries the overlay hands it to d2bot, which forwards it to d2d
// and turns the ladder runewords on from it; a bundle without one plays vanilla as before. The ladder runewords have
// no switch of their own here (one route: the knob, cmd/d2bot TestDIdleTuningLadderRunewords).
func TestBuildPlanOverlay(t *testing.T) {
	in := testInput(true, nil)
	in.L.Overlay = pj("/b/d2d/overlay")
	p, err := BuildPlan(in)
	if err != nil {
		t.Fatal(err)
	}
	args := strings.Join(p.Bot.Args, " ")
	if !strings.Contains(args, "--overlay-dir "+absPath(in.L.Overlay)) {
		t.Errorf("bot args lack the overlay: %s", args)
	}
	if strings.Contains(args, "--ladder-runewords") || strings.Contains(args, "items.ladderRunewords") {
		t.Errorf("the ladder runewords must come from the knob, not a second switch: %s", args)
	}
	in.L.Overlay = ""
	if p, err = BuildPlan(in); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(p.Bot.Args, " "), "overlay") {
		t.Errorf("a bundle without the overlay passes one: %v", p.Bot.Args)
	}
}

func TestFindLayoutOverlay(t *testing.T) {
	defer func(old bool) { hostHasModeBits = old }(hostHasModeBits)
	hostHasModeBits = true
	fsys := goodBundle()
	if l, err := FindLayoutOS(fsys, "/b", "linux"); err != nil || l.Overlay != "" {
		t.Fatalf("no overlay folder: %+v, %v", l, err)
	}
	fsys["d2d/overlay/excel/Misc.txt"] = plain()
	if l, err := FindLayoutOS(fsys, "/b", "linux"); err != nil || l.Overlay != pj("/b/d2d/overlay") {
		t.Fatalf("with overlay: %+v, %v", l, err)
	}
	win := winBundle()
	win["d2d/overlay/excel/Misc.txt"] = plain()
	if l, err := FindLayoutOS(win, `C:\didle`, "windows"); err != nil || l.Overlay == "" {
		t.Fatalf("windows: %+v, %v", l, err)
	}
}

func TestRunDirShortensLongBase(t *testing.T) {
	none := func(string) string { return "" }
	long := "/tmp/" + strings.Repeat("deep/", 20)
	got := RunDir(none, long, 7, "/data/a")
	if len(got)+len("/d2d.sock.ctl") > maxSockPath {
		t.Errorf("run dir %q (%d) leaves no room for the socket under %d", got, len(got), maxSockPath)
	}
	if got != RunDir(none, long, 7, "/data/a") || got == RunDir(none, long, 7, "/data/b") {
		t.Errorf("fallback must be stable per data root and differ between roots: %q", got)
	}
	env := func(k string) string {
		if k == "XDG_RUNTIME_DIR" {
			return long
		}
		return ""
	}
	if g := RunDir(env, "/tmp", 7, "/data/a"); len(g)+len("/d2d.sock.ctl") > maxSockPath {
		t.Errorf("long XDG_RUNTIME_DIR not shortened: %q", g)
	}
}
