package main

import (
	"bytes"
	"context"
	"d2lod-bot/internal/logx"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// procTable is the fake process table: pids with names and start times, and what each signal does.
type procTable struct {
	mu      sync.Mutex
	procs   []procInfo
	sent    []string
	ignore  map[int]bool // survives SIGTERM, dies on SIGKILL
	stubb   map[int]bool // survives everything
	reuse   map[int]uint64
	clockCh chan time.Time
}

func newTable(ps ...procInfo) *procTable {
	return &procTable{procs: append([]procInfo(nil), ps...), ignore: map[int]bool{}, stubb: map[int]bool{}, clockCh: make(chan time.Time)}
}

func (t *procTable) ops() *orphanOps {
	return &orphanOps{
		List: func(string) []procInfo {
			t.mu.Lock()
			defer t.mu.Unlock()
			return append([]procInfo(nil), t.procs...)
		},
		Signal: func(pid int, sig syscall.Signal) error {
			t.mu.Lock()
			defer t.mu.Unlock()
			t.sent = append(t.sent, sig.String()[:4]+" "+itoa(pid))
			if t.stubb[pid] || sig == syscall.SIGTERM && t.ignore[pid] {
				return nil
			}
			for i, p := range t.procs {
				if p.PID == pid {
					t.procs = append(t.procs[:i], t.procs[i+1:]...)
					break
				}
			}
			return nil
		},
		// every wait is over at once: the fake clock
		After: func(time.Duration) <-chan time.Time { c := make(chan time.Time, 1); c <- time.Now(); return c },
		Poll:  time.Millisecond,
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func (t *procTable) log() string { t.mu.Lock(); defer t.mu.Unlock(); return strings.Join(t.sent, ",") }

var orphanSet = []procInfo{{PID: 30, Name: "d2dview", Start: 3}, {PID: 10, Name: "d2bot", Start: 1}, {PID: 20, Name: "d2d", Start: 2}}

func TestSweepOrderBotFirst(t *testing.T) {
	tb := newTable(orphanSet...)
	left := tb.ops().sweep("/data", time.Minute, func(string, ...any) {})
	if len(left) != 0 {
		t.Fatalf("left %v", left)
	}
	if got := tb.log(); got != "term 10,term 20,term 30" {
		t.Fatalf("order: %s", got)
	}
}

func TestSweepKillsWhatIgnoresTerm(t *testing.T) {
	tb := newTable(orphanSet...)
	tb.ignore[20] = true
	left := tb.ops().sweep("/data", time.Minute, func(string, ...any) {})
	if len(left) != 0 || tb.log() != "term 10,term 20,kill 20,term 30" {
		t.Fatalf("left %v log %s", left, tb.log())
	}
}

func TestSweepReportsUnkillable(t *testing.T) {
	tb := newTable(procInfo{PID: 20, Name: "d2d", Start: 2})
	tb.stubb[20] = true
	left := tb.ops().sweep("/data", time.Minute, func(string, ...any) {})
	if len(left) != 1 || left[0].PID != 20 {
		t.Fatalf("left %v", left)
	}
}

// A pid that is reused by another process (same pid, new start time) between the SIGTERM and the grace end is not
// killed: only the process that was asked gets the SIGKILL.
func TestSweepPidReuse(t *testing.T) {
	tb := newTable(procInfo{PID: 20, Name: "d2d", Start: 2})
	tb.ignore[20] = true
	ops := tb.ops()
	sig := ops.Signal
	ops.Signal = func(pid int, s syscall.Signal) error {
		err := sig(pid, s)
		tb.mu.Lock()
		tb.procs = []procInfo{{PID: 20, Name: "d2d", Start: 999}} // the old one is gone, a new d2d has the pid
		tb.mu.Unlock()
		return err
	}
	ops.sweep("/data", time.Minute, func(string, ...any) {})
	if got := tb.log(); got != "term 20" {
		t.Fatalf("the reused pid was signalled again: %s", got)
	}
}

func TestSweepNothing(t *testing.T) {
	tb := newTable()
	if left := tb.ops().sweep("/data", time.Minute, func(string, ...any) {}); len(left) != 0 || tb.log() != "" {
		t.Fatal("signalled in an empty table")
	}
	var nilOps *orphanOps
	if nilOps.sweep("/d", time.Second, nil) != nil || nilOps.list("/d") != nil {
		t.Fatal("nil ops must be a no-op (Windows)")
	}
}

// kill -9 simulation: state.json names a dead launcher, three of its programs still run.
func TestStatusAndStopWithOrphans(t *testing.T) {
	d, _, _, _, _ := setupMachine(t)
	data := filepath.Join(filepath.Dir(d.Exe), "data")
	doc := stateDoc{Schema: 2, State: stRunning, PID: 99999, Dashboard: "http://127.0.0.1:1", Started: ts(-time.Hour), Updated: ts(-time.Minute)}
	writeFile(t, filepath.Join(data, "state.json"), string(mustJSON(t, doc)), 0o600)
	d.PidAlive = no
	tb := newTable(orphanSet...)
	d.Orphan = tb.ops()

	rc, out, _ := runSub(t, d, "status")
	if rc != exitCrashed || !strings.Contains(out, "d2bot 10, d2d 20, d2dview 30") || !strings.Contains(out, "didle stop ends them") {
		t.Errorf("status: rc %d %q", rc, out)
	}
	rc, js, _ := runSub(t, d, "status", "--json")
	var s Status
	if rc != exitCrashed || json.Unmarshal([]byte(js), &s) != nil || s.Level != lvCrashed || s.Running || len(s.Orphans) != 3 {
		t.Errorf("json: rc %d %s", rc, js)
	}
	if tb.log() != "" {
		t.Fatal("status must never signal")
	}

	rc, out, errs := runSub(t, d, "stop")
	if rc != exitOK || !strings.Contains(out, "stopped") || tb.log() != "term 10,term 20,term 30" {
		t.Fatalf("stop: rc %d %q %q log %s", rc, out, errs, tb.log())
	}
	// no launcher and no orphan left: the old stale-file answer
	if rc, out, _ := runSub(t, d, "stop"); rc != exitStopped || !strings.Contains(out, "nothing to stop") {
		t.Errorf("second stop: rc %d %q", rc, out)
	}
}

// A launcher that is alive owns its children: the scan is not even asked, nothing is called an orphan.
func TestLiveLauncherChildrenAreNotOrphans(t *testing.T) {
	d, _, _, _, _ := setupMachine(t)
	data := filepath.Join(filepath.Dir(d.Exe), "data")
	doc := stateDoc{Schema: 2, State: stRunning, PID: 4242, Dashboard: "http://127.0.0.1:1", Started: ts(-time.Hour), Updated: ts(0)}
	writeFile(t, filepath.Join(data, "state.json"), string(mustJSON(t, doc)), 0o600)
	d.PidAlive = yes
	d.Now = func() time.Time { return t0 }
	d.Orphan = &orphanOps{List: func(string) []procInfo { t.Error("scanned while the launcher lives"); return nil }}
	if rc, _, _ := runSub(t, d, "status"); rc != exitOK {
		t.Errorf("rc %d", rc)
	}
}

// Start after a crash: the orphans are ended before anything is spawned; if they cannot be ended the start is refused
// with the pids and nothing is started.
func TestStartEndsOrphansOrRefuses(t *testing.T) {
	d, _, _, _, game := setupMachine(t)
	tb := newTable(orphanSet...)
	d.Orphan = tb.ops()
	fr := newFake()
	l := startLauncher(t, d, fr, game)
	if tb.log() != "term 10,term 20,term 30" || !strings.Contains(l.errb.String(), "ending the leftover d2bot (pid 10)") {
		t.Fatalf("log %s / %s", tb.log(), l.errb)
	}
	l.cancel()
	<-l.done

	d2, _, _, _, game2 := setupMachine(t)
	tb2 := newTable(orphanSet...)
	tb2.stubb[20] = true
	d2.Orphan = tb2.ops()
	d2, _, errb := sub(d2)
	fr2 := newFake()
	d2.NewRunner = func(string) Runner { return fr2 }
	rc := run(context.Background(), []string{"--game", game2, "--name", "Zapp", "--class", "4"}, d2)
	if rc != exitFail || !strings.Contains(errb.String(), "d2d 20") || fr2.events() != "" {
		t.Fatalf("rc %d err %s events %q", rc, errb, fr2.events())
	}
}

func TestDataFlagAfterTheWord(t *testing.T) {
	d, _, _, _, _ := setupMachine(t)
	other := t.TempDir()
	writeFile(t, filepath.Join(other, "state.json"), string(mustJSON(t, stateDoc{Schema: 2, State: stRunning, PID: 7, Dashboard: "http://127.0.0.1:1", Started: ts(-time.Hour), Updated: ts(0)})), 0o600)
	d.PidAlive = yes
	d.Now = func() time.Time { return t0 }
	for _, args := range [][]string{{"status", "--data", other}, {"status", "--data=" + other}, {"status", "-data", other, "--json"}} {
		if rc, out, errs := runSub(t, d, args...); rc != exitOK || !strings.Contains(out+errs, "running") && !strings.Contains(out, `"running": true`) {
			t.Errorf("%v: rc %d %q %q", args, rc, out, errs)
		}
	}
	if rc, _, errs := runSub(t, d, "status", "--data"); rc != exitSetup || !strings.Contains(errs, "needs a folder") {
		t.Errorf("missing value: rc %d %q", rc, errs)
	}
	if rest, dd, err := dataAfterWord([]string{"--json", "--data", "x"}); err != nil || !reflect.DeepEqual(rest, []string{"--json"}) || filepath.Base(dd) != "x" {
		t.Errorf("%v %q %v", rest, dd, err)
	}
}

func TestRedactWriter(t *testing.T) {
	var b bytes.Buffer
	w := logx.NewRedactWriter(&b)
	// the link arrives in two writes, as a pipe may deliver it
	w.Write([]byte("watch: token created; open http://127.0.0.1:1/watch?t=SECRET-"))
	w.Write([]byte("abc_123\nsecond line ?t=X&a=1\ntail ?t=Y"))
	w.Flush()
	got := b.String()
	if strings.Contains(got, "SECRET") || strings.Contains(got, "abc_123") || strings.Contains(got, "=X&") || strings.Contains(got, "=Y") || !strings.Contains(got, "watch?t=<token>\n") || !strings.Contains(got, "&a=1") {
		t.Fatalf("%q", got)
	}
}

// The login link goes to a terminal only; when stdout is a log it is replaced by the way to get it.
func TestAnnounceHidesLinkInLog(t *testing.T) {
	d, _, _, _, _ := setupMachine(t)
	var out bytes.Buffer
	d.Stdout = &out
	tf := filepath.Join(t.TempDir(), "watch.token")
	writeFile(t, tf, "SECRETTOKEN0123456789\n", 0o600)
	p := Plan{Dashboard: "http://127.0.0.1:9", TokenFile: tf}
	opened := ""
	d.Open = func(u string) { opened = u }
	d.Up = func(context.Context, string) bool { return true }
	d.Tick = fast
	d.HideLink = true
	announce(context.Background(), d, p, Settings{}, true)
	if strings.Contains(out.String(), "SECRETTOKEN") || !strings.Contains(out.String(), "didle open") {
		t.Errorf("link in the log: %q", out.String())
	}
	if strings.Contains(opened, "SECRETTOKEN") {
		t.Errorf("the token is in the browser's argv: %q", opened)
	}
}

// A clean stop removes the per-run socket folder; no file the launcher writes holds the token.
func TestCleanStopRemovesRunDirAndLeaksNoToken(t *testing.T) {
	d, _, _, _, game := setupMachine(t)
	xdg := shortRunBase(t)
	d.Getenv = func(k string) string {
		if k == "XDG_RUNTIME_DIR" {
			return xdg
		}
		return ""
	}
	d.HideLink = true
	d.PidAlive = func(int) bool { return true }
	fr := newFake()
	l := startLauncher(t, d, fr, game)
	runDir := RunDir(d.Getenv, d.Tmp, d.UID, l.data)
	if _, err := os.Stat(filepath.Join(runDir, "shots")); err != nil {
		t.Fatalf("run dir not made: %v", err)
	}
	secret := "WATCH-TOK-0123456789abcdef"
	writeFile(t, filepath.Join(l.data, "watch.token"), secret, 0o600)
	waitFor(t, func() bool { return l.state(t).State == stRunning })
	l.cancel()
	if rc := <-l.done; rc != exitOK {
		t.Fatalf("rc %d: %s", rc, l.errb)
	}
	if _, err := os.Stat(runDir); err == nil {
		t.Error("the socket folder is still there after a clean stop")
	}
	filepath.WalkDir(l.data, func(p string, e os.DirEntry, err error) error {
		if err == nil && !e.IsDir() && filepath.Base(p) != "watch.token" {
			if b, _ := os.ReadFile(p); strings.Contains(string(b), secret) {
				t.Errorf("token in %s", p)
			}
		}
		return nil
	})
	if strings.Contains(l.out.String()+l.errb.String(), secret) {
		t.Error("token on the launcher's output")
	}
	if _, err := os.Stat(filepath.Join(l.data, "last-exit.json")); err != nil {
		t.Error("no last-exit.json")
	}
}
