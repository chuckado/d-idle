package didleupdate

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/selfupdate"
	"d2lod-bot/internal/watch"
)

var _ watch.Updater = (*Adapter)(nil)

type fakeFetcher struct {
	rel       Release
	checkErr  error
	archive   string // file to copy on Download
	checks    int
	downloads int
	hold      chan struct{} // Download waits for it to close when set
}

func (f *fakeFetcher) Check(ctx context.Context, etag, channel string) (Release, string, error) {
	f.checks++
	return f.rel, "", f.checkErr
}

func (f *fakeFetcher) Download(ctx context.Context, r Release, goos, arch, dir string, progress func(int64)) (string, error) {
	f.downloads++
	if f.hold != nil {
		select {
		case <-f.hold:
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	os.MkdirAll(dir, 0o755)
	b, err := os.ReadFile(f.archive)
	if err != nil {
		return "", err
	}
	dst := filepath.Join(dir, filepath.Base(f.archive))
	progress(50)
	return dst, os.WriteFile(dst, b, 0o644)
}

func adapterFixture(t *testing.T) (*Adapter, *fakeFetcher, string) {
	t.Helper()
	bundle, ar, _, _ := stageFixture(t, "0.2.0")
	m := sample()
	m.Notes = "fixes"
	for i := range m.Assets {
		if m.Assets[i].OS == "linux" {
			m.Assets[i].Name = filepath.Base(ar)
			m.Assets[i].Size, m.Assets[i].UnpackedSize = 100, 100
		}
	}
	m.Revoke = Revoke{}
	ff := &fakeFetcher{rel: Release{Tag: "didle-v0.2.0", Manifest: m}, archive: ar}
	ad := NewAdapter(AdapterConfig{Fetcher: ff, Bundle: bundle, Running: "0.1.0", Install: Install{Version: "0.1.0", DataSchema: 1},
		GOOS: "linux", Arch: "x86_64"})
	return ad, ff, bundle
}

func TestAdapterCheckDownloadReadyApply(t *testing.T) {
	ad, ff, bundle := adapterFixture(t)
	ctx := context.Background()
	if err := ad.Download(ctx); !errors.Is(err, ErrNoUpdate) || ff.downloads != 0 {
		t.Fatalf("download before check: %v (%d downloads)", err, ff.downloads)
	}
	if err := ad.Check(ctx); err != nil {
		t.Fatal(err)
	}
	if s := ad.Status(); s.Available == nil || s.Available.Version != "0.2.0" || s.State != selfupdate.StateIdle || ff.downloads != 0 {
		t.Fatalf("after check: %+v (a check must download nothing)", s)
	}
	if err := ad.Download(ctx); err != nil {
		t.Fatal(err)
	}
	s := ad.Status()
	if s.State != selfupdate.StateReady || s.Available.Notes != CopyReady {
		t.Fatalf("after download: %+v", s)
	}
	if r, err := ReadReady(bundle); err != nil || r.Version != "0.2.0" {
		t.Fatalf("ready = %+v, %v", r, err)
	}
	if _, err := os.Stat(StagePath(bundle, "dl", "didle-0.2.0-linux-x86_64.tar.gz")); !os.IsNotExist(err) {
		t.Error("archive kept after staging")
	}
	if err := ad.Apply("9.9.9", false); !errors.Is(err, selfupdate.ErrConfirm) {
		t.Errorf("wrong confirm: %v", err)
	}
	if err := ad.Apply("0.2.0", false); err != nil {
		t.Errorf("apply: %v", err)
	}
	if ad.Status().State != selfupdate.StateReady {
		t.Error("apply must only confirm, not change state")
	}
	// A new process finds the stage and shows it ready without any network call.
	ad2 := NewAdapter(AdapterConfig{Fetcher: ff, Bundle: bundle, Running: "0.1.0"})
	if s := ad2.Status(); s.State != selfupdate.StateReady || s.Available.Version != "0.2.0" {
		t.Errorf("restart status: %+v", s)
	}
	ad2.Cancel()
	if _, err := ReadReady(bundle); err == nil || ad2.Status().State != selfupdate.StateIdle {
		t.Error("cancel kept the stage")
	}
}

func TestAdapterCheckOutcomes(t *testing.T) {
	ctx := context.Background()
	ad, ff, _ := adapterFixture(t)
	ff.rel.Manifest.Version = "0.1.0"
	if err := ad.Check(ctx); err != nil || ad.Status().Available != nil {
		t.Errorf("same version: err %v, status %+v", err, ad.Status())
	}
	ff.rel.Manifest.Version = "0.2.0"
	ff.rel.Manifest.Channel = ChannelRC
	if err := ad.Check(ctx); !errors.Is(err, ErrChannel) || ad.Status().LastError == "" {
		t.Errorf("rc without channel: %v", err)
	}
	ff.rel.Manifest.Channel = ""
	ff.checkErr = ErrRateLimited
	if err := ad.Check(ctx); !errors.Is(err, ErrRateLimited) {
		t.Errorf("rate limit: %v", err)
	}
	ff.checkErr = nil
	ad.cfg.Floor = func() (Floor, error) { return Floor{Seq: 99}, nil }
	if err := ad.Check(ctx); !errors.Is(err, ErrDowngrade) {
		t.Errorf("floor: %v", err)
	}
}

func TestAdapterDisabled(t *testing.T) {
	ad, ff, _ := adapterFixture(t)
	ad.cfg.Disabled = CopyNotEnabled
	ctx := context.Background()
	for name, err := range map[string]error{"check": ad.Check(ctx), "download": ad.Download(ctx), "apply": ad.Apply("0.2.0", false)} {
		if !errors.Is(err, ErrNotEnabled) {
			t.Errorf("%s: %v", name, err)
		}
	}
	s := ad.Status()
	if ff.checks != 0 || s.CheckEnabled || s.State != selfupdate.StateIdle || !strings.Contains(s.LastError, "not enabled") {
		t.Errorf("status %+v, %d checks", s, ff.checks)
	}
}

func TestAdapterCancelDownload(t *testing.T) {
	ad, ff, bundle := adapterFixture(t)
	ff.hold = make(chan struct{})
	ctx := context.Background()
	if err := ad.Check(ctx); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- ad.Download(ctx) }()
	for ad.Status().State != selfupdate.StateDownloading {
		select {
		case err := <-done:
			t.Fatalf("finished early: %v", err)
		default:
		}
	}
	ad.Cancel()
	if err := <-done; err == nil {
		t.Fatal("cancelled download reported success")
	}
	if s := ad.Status(); s.State != selfupdate.StateIdle || s.LastError != "" {
		t.Errorf("after cancel: %+v", s)
	}
	if _, err := ReadReady(bundle); err == nil {
		t.Error("a cancelled download left a READY stage")
	}
}

func TestFromEnv(t *testing.T) {
	get := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	if a, _, err := FromEnv(get(nil), "0.1.0", "linux", "amd64", nil); a != nil || err != nil {
		t.Fatalf("no bundle dir must leave the container path alone: %v %v", a, err)
	}
	bundle := t.TempDir()
	os.WriteFile(filepath.Join(bundle, "VERSION"), []byte("0.1.0\n"), 0o644)
	os.MkdirAll(filepath.Join(bundle, "data", "update"), 0o755)
	os.WriteFile(filepath.Join(bundle, "data", "didle.json"), []byte(`{"schema":1,"update_check":true,"update_channel":"rc"}`), 0o644)
	os.WriteFile(filepath.Join(bundle, "data", "update", "state.json"), []byte(`{"seq":4,"version":"0.1.0"}`), 0o644)
	env := map[string]string{EnvBundleDir: bundle}

	if _, _, err := FromEnv(get(map[string]string{EnvBundleDir: bundle, EnvDev: "1", EnvUpdateBase: "http://example.invalid"}), "0.1.0", "linux", "amd64", nil); err == nil {
		t.Error("a bad drill base must be an error, not a fall back to GitHub")
	}
	a, check, err := FromEnv(get(env), "dev", "linux", "amd64", nil)
	if err != nil || a == nil {
		t.Fatal(a, err)
	}
	if s := a.Status(); s.Running != "0.1.0" || !s.CheckEnabled {
		t.Errorf("status %+v", s)
	}
	if !check || a.cfg.Install.Channel != "rc" || a.cfg.Arch != "x86_64" {
		t.Errorf("check %v, cfg %+v", check, a.cfg)
	}
	if f, _ := a.cfg.Floor(); f.Seq != 4 {
		t.Errorf("floor %+v", f)
	}

	restore := ReplaceKeys() // no key embedded: disabled, no startup check
	defer restore()
	a, check, _ = FromEnv(get(env), "dev", "linux", "amd64", nil)
	if check || a.Status().CheckEnabled || a.Status().LastError != CopyNotEnabled {
		t.Errorf("no key: check %v, %+v", check, a.Status())
	}
	if err := a.Check(context.Background()); !errors.Is(err, ErrNotEnabled) {
		t.Errorf("no key check: %v", err)
	}

	os.WriteFile(filepath.Join(bundle, "data", "didle.json"), []byte(`{broken`), 0o644)
	if _, _, err := FromEnv(get(env), "dev", "linux", "amd64", nil); err == nil {
		t.Error("damaged didle.json accepted")
	}
}

func TestAdapterStatusKindIsBundle(t *testing.T) {
	ad, _, _ := adapterFixture(t)
	if k := ad.Status().Kind; k != selfupdate.KindBundle {
		t.Fatalf("kind %q, want %q", k, selfupdate.KindBundle)
	}
}

func TestAdapterStatusChannel(t *testing.T) {
	for _, c := range []struct{ set, want string }{{"", "stable"}, {"stable", "stable"}, {"rc", "rc"}, {"bogus", "stable"}} {
		ad := NewAdapter(AdapterConfig{Running: "0.1.0", Install: Install{Channel: c.set}})
		if got := ad.Status().Channel; got != c.want {
			t.Errorf("update_channel %q: status channel %q, want %q", c.set, got, c.want)
		}
		b, err := json.Marshal(ad.Status())
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), `"channel":"`+c.want+`"`) || strings.Contains(string(b), "dataDir") {
			t.Errorf("json %s", b)
		}
	}
}

func TestAdapterChannelAndDataDir(t *testing.T) {
	ad, _, _ := adapterFixture(t)
	if ad.Channel() != ChannelStable || ad.DataDir() != ad.cfg.DataDir {
		t.Fatalf("%q %q", ad.Channel(), ad.DataDir())
	}
	ad.cfg.Install.Channel = ChannelRC
	if ad.Channel() != ChannelRC {
		t.Fatal(ad.Channel())
	}
}
