package didleupdate

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

func put(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

// snap hashes the program items under root (never data/ or .upd/).
func snap(t *testing.T, root string) string {
	t.Helper()
	var lines []string
	for name := range programItems {
		filepath.WalkDir(filepath.Join(root, name), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			b, _ := os.ReadFile(p)
			rel, _ := filepath.Rel(root, p)
			h := sha256.Sum256(b)
			lines = append(lines, rel+":"+hex.EncodeToString(h[:4]))
			return nil
		})
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

func dataHash(t *testing.T, bundle string) string {
	t.Helper()
	var lines []string
	filepath.WalkDir(filepath.Join(bundle, "data"), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := os.ReadFile(p)
			rel, _ := filepath.Rel(bundle, p)
			lines = append(lines, fmt.Sprintf("%s:%x", rel, sha256.Sum256(b)))
		}
		return nil
	})
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

type fixture struct {
	bundle, oldSnap, newSnap, data string
}

// newFixture: version 0.1.0 installed (no SOURCE.txt, so that item is fresh in
// 0.2.0), 0.2.0 staged with READY.json, user data present.
func newFixture(t *testing.T) fixture {
	t.Helper()
	b := t.TempDir()
	for _, g := range []struct{ v, root string }{{"0.1.0", b}, {"0.2.0", filepath.Join(b, ".upd", "new")}} {
		put(t, g.root, "didle", "launcher "+g.v)
		put(t, g.root, "bin/tool", "tool "+g.v)
		put(t, g.root, "d2d/lib/a.so", "d2d "+g.v)
		put(t, g.root, "d2d/b", "d2d-b "+g.v)
		put(t, g.root, "licenses/L", "lic "+g.v)
		put(t, g.root, "VERSION", g.v+"\n")
	}
	put(t, filepath.Join(b, ".upd", "new"), "SOURCE.txt", "src")
	// Link entries in the staged tree (a macOS app bundle): they must survive the swap, the crash replays and the
	// rollback as links. Skipped where links cannot be made.
	nw := filepath.Join(b, ".upd", "new")
	os.Symlink("tool", filepath.Join(nw, "bin", "alias"))
	os.Symlink("../bin/tool", filepath.Join(nw, "d2d", "lib", "t"))
	put(t, b, "data/didle.json", "{}")
	put(t, b, "data/save/hero.d2s", "hero")
	put(t, b, "data/watch.token", "tok")
	put(t, b, "data/patch/big.exe", "big")
	put(t, b, "data/logs/x.log", "log")
	rd := Ready{Version: "0.2.0", Seq: 2, Asset: "a.tar.gz", ManifestSHA256: strings.Repeat("a", 64)}
	if err := stageReady(b, rd); err != nil {
		t.Fatal(err)
	}
	return fixture{b, snap(t, b), snap(t, filepath.Join(b, ".upd", "new")), dataHash(t, b)}
}

func stageReady(b string, rd Ready) error {
	return OSFS{}.WriteFileSync(StagePath(b, ReadyName), []byte(fmt.Sprintf(
		`{"version":%q,"seq":%d,"asset":%q,"manifest_sha256":%q}`, rd.Version, rd.Seq, rd.Asset, rd.ManifestSHA256)))
}

func passTest(calls *[]string) func(string, string) error {
	return func(b, to string) error {
		if calls != nil {
			*calls = append(*calls, to)
		}
		return nil
	}
}

// opts: the fixture's launcher is a plain file nobody runs, so it can be renamed on every OS. On Windows the real
// file system reports that a running launcher cannot be renamed, which would send every swap to the helper path;
// AsHelper (the helper's own mode, no delegation) is what a swap of a free file means there.
func opts(st func(string, string) error) Options {
	return Options{SelfTest: st, Launcher: "didle", AsHelper: runtime.GOOS == "windows"}
}

// faultFS wraps the real disk and fails or "kills" at the n-th mutating call.
type faultFS struct {
	OSFS
	n       int
	at      int    // -1: never
	mode    string // "error", "before", "after"
	err     error
	dead    bool
	persist bool // error mode: keep failing from at on
}

var errKilled = errors.New("killed")

func (f *faultFS) step(do func() error) error {
	if f.dead {
		return errKilled
	}
	i := f.n
	f.n++
	if f.at < 0 || i < f.at || (i > f.at && !(f.persist && f.mode == "error")) {
		return do()
	}
	switch f.mode {
	case "before":
		f.dead = true
		return errKilled
	case "after":
		do()
		f.dead = true
		return errKilled
	}
	return f.err
}

func (f *faultFS) Rename(o, n string) error {
	return f.step(func() error { return f.OSFS.Rename(o, n) })
}
func (f *faultFS) RemoveAll(p string) error {
	return f.step(func() error { return f.OSFS.RemoveAll(p) })
}
func (f *faultFS) MkdirAll(p string) error { return f.step(func() error { return f.OSFS.MkdirAll(p) }) }
func (f *faultFS) WriteFileSync(p string, b []byte) error {
	return f.step(func() error { return f.OSFS.WriteFileSync(p, b) })
}
func (f *faultFS) CopyTree(s, d string) error {
	return f.step(func() error { return f.OSFS.CopyTree(s, d) })
}
func (f *faultFS) ReadFile(p string) ([]byte, error) {
	if f.dead {
		return nil, errKilled
	}
	return f.OSFS.ReadFile(p)
}

func TestApplyHappy(t *testing.T) {
	fx := newFixture(t)
	var calls []string
	r, err := Apply(OSFS{}, fx.bundle, opts(passTest(&calls)))
	if err != nil || r.From != "0.1.0" || r.To != "0.2.0" {
		t.Fatalf("%+v %v", r, err)
	}
	if got := snap(t, fx.bundle); got != fx.newSnap {
		t.Fatalf("not new:\n%s", got)
	}
	if len(calls) != 1 || calls[0] != "0.2.0" {
		t.Fatalf("self-test calls %v", calls)
	}
	if runtime.GOOS != "windows" {
		if l, err := os.Readlink(filepath.Join(fx.bundle, "bin", "alias")); err != nil || l != "tool" {
			t.Fatalf("link lost in the swap: %q %v", l, err)
		}
		if l, err := os.Readlink(filepath.Join(fx.bundle, "d2d", "lib", "t")); err != nil || l != "../bin/tool" {
			t.Fatalf("nested link lost in the swap: %q %v", l, err)
		}
	}
	if got := snap(t, StagePath(fx.bundle, "prev-0.1.0")); got != fx.oldSnap {
		t.Fatalf("previous generation wrong:\n%s", got)
	}
	if dataHash(t, fx.bundle) != fx.data {
		t.Fatal("data changed")
	}
	for _, gone := range []string{"journal.json", "new", "old", ReadyName} {
		if _, err := os.Stat(StagePath(fx.bundle, gone)); err == nil {
			t.Fatalf("%s left behind", gone)
		}
	}
	b, err := os.ReadFile(StagePath(fx.bundle, "data-backup-0.1.0", "save", "hero.d2s"))
	if err != nil || string(b) != "hero" {
		t.Fatalf("data backup: %v", err)
	}
	if _, err := os.Stat(StagePath(fx.bundle, "data-backup-0.1.0", "patch")); err == nil {
		t.Fatal("the large patch folder must not be backed up")
	}
}

func TestSelfTestFailureRollsBack(t *testing.T) {
	fx := newFixture(t)
	_, err := Apply(OSFS{}, fx.bundle, opts(func(string, string) error { return errors.New("exit 1") }))
	if !errors.Is(err, ErrSelfTest) {
		t.Fatalf("err %v", err)
	}
	if snap(t, fx.bundle) != fx.oldSnap || dataHash(t, fx.bundle) != fx.data {
		t.Fatal("not rolled back")
	}
	if _, err := os.Stat(StagePath(fx.bundle, ReadyName)); err == nil {
		t.Fatal("READY.json must be cleared so the failed update is not retried")
	}
	if _, err := os.Stat(StagePath(fx.bundle, "failed", "didle")); err != nil {
		t.Fatalf("failed launcher kept for diagnosis: %v", err)
	}
	if _, err := os.Stat(StagePath(fx.bundle, "journal.json")); err == nil {
		t.Fatal("journal left")
	}
}

// replay runs scenario with a kill or error at every mutating step and checks
// the tree is fully old or fully new afterwards, data/ unchanged, nothing
// pending. It returns how many ended old and new.
func replay(t *testing.T, mode string, err error, persist bool, prep func(fx fixture), scenario func(fx fixture, f FS) error) (nOld, nNew int) {
	t.Helper()
	count := newFixture(t)
	if prep != nil {
		prep(count)
	}
	cf := &faultFS{at: -1}
	if err := scenario(count, cf); err != nil {
		t.Fatalf("clean run: %v", err)
	}
	total := cf.n
	if total < 10 {
		t.Fatalf("only %d steps counted", total)
	}
	for k := 0; k < total; k++ {
		fx := newFixture(t)
		if prep != nil {
			prep(fx)
		}
		f := &faultFS{at: k, mode: mode, err: err, persist: persist}
		scenario(fx, f)
		if _, rerr := Recover(OSFS{}, fx.bundle); rerr != nil {
			t.Fatalf("k=%d %s: recover: %v", k, mode, rerr)
		}
		switch got := snap(t, fx.bundle); got {
		case fx.oldSnap:
			nOld++
		case fx.newSnap:
			nNew++
		default:
			t.Fatalf("k=%d %s: tree is neither old nor new:\n%s", k, mode, got)
		}
		if dataHash(t, fx.bundle) != fx.data {
			t.Fatalf("k=%d %s: data/ changed", k, mode)
		}
		if _, serr := os.Stat(StagePath(fx.bundle, "journal.json")); serr == nil {
			t.Fatalf("k=%d %s: journal left after recovery", k, mode)
		}
		if note, _ := Recover(OSFS{}, fx.bundle); note != "" {
			t.Fatalf("k=%d %s: second recovery found work: %s", k, mode, note)
		}
	}
	return
}

func applyScenario(fx fixture, f FS) error {
	_, err := Apply(f, fx.bundle, opts(passTest(nil)))
	return err
}

func TestCrashAtEveryStep(t *testing.T) {
	for _, mode := range []string{"before", "after"} {
		o, n := replay(t, mode, nil, false, nil, applyScenario)
		if o == 0 || n == 0 {
			t.Fatalf("%s: expected both outcomes, old=%d new=%d", mode, o, n)
		}
	}
}

func TestDiskFullAtEveryStep(t *testing.T) {
	for _, persist := range []bool{false, true} {
		o, _ := replay(t, "error", syscall.ENOSPC, persist, nil, applyScenario)
		if o == 0 {
			t.Fatal("a failed swap must leave the old version")
		}
	}
}

func TestPermissionErrorAtEveryStep(t *testing.T) {
	replay(t, "error", fs.ErrPermission, false, nil, applyScenario)
	replay(t, "error", fs.ErrPermission, true, nil, applyScenario)
}

// Rollback to the kept generation is crash-safe too: old and new swap roles.
func TestRollbackCrashAtEveryStep(t *testing.T) {
	prep := func(fx fixture) {
		if _, err := Apply(OSFS{}, fx.bundle, opts(passTest(nil))); err != nil {
			t.Fatal(err)
		}
	}
	scenario := func(fx fixture, f FS) error {
		_, err := Rollback(f, fx.bundle, opts(passTest(nil)))
		return err
	}
	for _, mode := range []string{"before", "after"} {
		if o, n := replay(t, mode, nil, false, prep, scenario); o == 0 || n == 0 {
			t.Fatalf("%s: old=%d new=%d", mode, o, n)
		}
	}
	replay(t, "error", syscall.ENOSPC, false, prep, scenario)
}

func TestCorruptJournalAtEveryStep(t *testing.T) {
	count := newFixture(t)
	cf := &faultFS{at: -1}
	applyScenario(count, cf)
	for k := 0; k < cf.n; k++ {
		fx := newFixture(t)
		applyScenario(fx, &faultFS{at: k, mode: "before"})
		jp := StagePath(fx.bundle, "journal.json")
		if _, err := os.Stat(jp); err != nil {
			continue
		}
		os.WriteFile(jp, []byte(`{"from":"0.1`), 0o644)
		note, err := Recover(OSFS{}, fx.bundle)
		if err != nil || !strings.Contains(note, "corrupt") {
			t.Fatalf("k=%d: %q %v", k, note, err)
		}
		if got := snap(t, fx.bundle); got != fx.oldSnap && got != fx.newSnap {
			t.Fatalf("k=%d: mixed tree after corrupt journal:\n%s", k, got)
		}
		if dataHash(t, fx.bundle) != fx.data {
			t.Fatalf("k=%d: data changed", k)
		}
		if _, err := os.Stat(jp + ".corrupt"); err != nil {
			t.Fatalf("k=%d: corrupt journal not kept: %v", k, err)
		}
	}
}

func TestDataBackupFailureStopsBeforeSwap(t *testing.T) {
	fx := newFixture(t)
	bad := &copyFail{}
	_, err := Apply(bad, fx.bundle, opts(passTest(nil)))
	if !errors.Is(err, syscall.ENOSPC) {
		t.Fatalf("err %v", err)
	}
	if snap(t, fx.bundle) != fx.oldSnap || dataHash(t, fx.bundle) != fx.data {
		t.Fatal("changed")
	}
	for _, left := range []string{"journal.json", "old"} {
		if _, err := os.Stat(StagePath(fx.bundle, left)); err == nil {
			t.Fatalf("%s left", left)
		}
	}
}

type copyFail struct{ OSFS }

func (copyFail) CopyTree(string, string) error { return syscall.ENOSPC }

func TestRenameRetry(t *testing.T) {
	fx := newFixture(t)
	r := &flakyRename{want: 2}
	var slept int
	o := opts(passTest(nil))
	o.RenameRetries, o.Sleep = 3, func(time.Duration) { slept++ }
	if _, err := Apply(r, fx.bundle, o); err != nil {
		t.Fatal(err)
	}
	if slept != 2 || snap(t, fx.bundle) != fx.newSnap {
		t.Fatalf("slept %d", slept)
	}
	// without retries the same fault rolls back
	fx = newFixture(t)
	if _, err := Apply(&flakyRename{want: 2}, fx.bundle, opts(passTest(nil))); !errors.Is(err, fs.ErrPermission) {
		t.Fatal(err)
	}
	if snap(t, fx.bundle) != fx.oldSnap {
		t.Fatal("not rolled back")
	}
}

type flakyRename struct {
	OSFS
	want, seen int
}

func (f *flakyRename) Rename(o, n string) error {
	if filepath.Base(o) == "bin" && f.seen < f.want {
		f.seen++
		return fs.ErrPermission
	}
	return f.OSFS.Rename(o, n)
}

func TestRollbackAndClean(t *testing.T) {
	fx := newFixture(t)
	if _, err := Rollback(OSFS{}, fx.bundle, opts(passTest(nil))); !errors.Is(err, ErrNothing) {
		t.Fatalf("no previous generation: %v", err)
	}
	if _, err := Apply(OSFS{}, fx.bundle, opts(passTest(nil))); err != nil {
		t.Fatal(err)
	}
	r, err := Rollback(OSFS{}, fx.bundle, opts(passTest(nil)))
	if err != nil || r.From != "0.2.0" || r.To != "0.1.0" {
		t.Fatalf("%+v %v", r, err)
	}
	if snap(t, fx.bundle) != fx.oldSnap || dataHash(t, fx.bundle) != fx.data {
		t.Fatal("not back on 0.1.0")
	}
	ents, _ := os.ReadDir(StagePath(fx.bundle))
	var prev []string
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), "prev-") {
			prev = append(prev, e.Name())
		}
	}
	if len(prev) != 1 || prev[0] != "prev-0.2.0" {
		t.Fatalf("exactly one previous generation expected, have %v", prev)
	}
	if err := CleanUpdate(OSFS{}, fx.bundle); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(StagePath(fx.bundle)); err == nil {
		t.Fatal(".upd remains")
	}
	if snap(t, fx.bundle) != fx.oldSnap {
		t.Fatal("clean touched the install")
	}
}

func TestCleanRefusesWithJournal(t *testing.T) {
	fx := newFixture(t)
	applyScenario(fx, &faultFS{at: 12, mode: "before"})
	if err := CleanUpdate(OSFS{}, fx.bundle); err == nil {
		t.Fatal("must refuse")
	}
	if _, err := Recover(OSFS{}, fx.bundle); err != nil {
		t.Fatal(err)
	}
	if err := CleanUpdate(OSFS{}, fx.bundle); err != nil {
		t.Fatal(err)
	}
}

type noRunRename struct{ OSFS }

func (noRunRename) Caps() Caps { return Caps{RenameRunning: false} }

func TestRunningLauncherFallback(t *testing.T) {
	fx := newFixture(t)
	o := opts(passTest(nil))
	o.AsHelper = false // this test is about the delegation itself
	if _, err := Apply(noRunRename{}, fx.bundle, o); !errors.Is(err, ErrNoHelper) {
		t.Fatalf("%v", err)
	}
	var helped string
	o.Helper = func(b string) error { helped = b; return nil }
	if _, err := Apply(noRunRename{}, fx.bundle, o); !errors.Is(err, ErrDelegated) || helped != fx.bundle {
		t.Fatalf("%v %q", err, helped)
	}
	if snap(t, fx.bundle) != fx.oldSnap {
		t.Fatal("the delegating process must not swap")
	}
	o.AsHelper = true
	if _, err := Apply(noRunRename{}, fx.bundle, o); err != nil {
		t.Fatal(err)
	}
	if snap(t, fx.bundle) != fx.newSnap {
		t.Fatal("helper did not swap")
	}
}

func TestRunSelfTest(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script launcher")
	}
	b := t.TempDir()
	script := func(body string) { put(t, b, "didle", "#!/bin/sh\n"+body+"\n") }
	script(`[ "$1" = "--selftest-update" ] && [ "$2" = "0.2.0" ]`)
	if err := RunSelfTest(b, "didle", "0.2.0", 5*time.Second); err != nil {
		t.Fatal(err)
	}
	script(`echo broken; exit 1`)
	if err := RunSelfTest(b, "didle", "0.2.0", 5*time.Second); err == nil || !strings.Contains(err.Error(), "broken") {
		t.Fatalf("%v", err)
	}
	script(`exec sleep 30`)
	if err := RunSelfTest(b, "didle", "0.2.0", 200*time.Millisecond); err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("%v", err)
	}
	if err := RunSelfTest(b, "missing", "0.2.0", time.Second); err == nil {
		t.Fatal("a launcher that cannot start must fail")
	}
}
