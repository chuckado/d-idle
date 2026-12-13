package didleupdate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/selfupdate"
)

// Adapter puts the portable updater behind the dashboard's update API (watch.Updater, design section 10). Rules
// (user decision D4): a check and a download happen only when a method is called, and the dashboard calls them
// only for a click (the opt-in startup check is the caller's one Check); nothing here installs. Apply never swaps:
// the running game is not touched, the staged update is installed by the launcher at the next start.

// Copy shown on the banner (it reads Available.Notes and Status.LastError).
const (
	CopyReady      = "Ready: close didle and start it again to install it."
	CopyNotEnabled = "updates are not enabled in this build"
)

// Errors of the adapter besides the Client's.
var (
	ErrNotEnabled = errors.New(CopyNotEnabled)
	ErrNoUpdate   = errors.New("no update has been found yet; check first")
	ErrNoInbox    = errors.New("a local update folder is not supported by the portable build")
	ErrRollback   = errors.New("roll back from a terminal with: didle --rollback")
)

// Fetcher is the part of *Client the adapter uses (a fake in tests).
type Fetcher interface {
	Check(ctx context.Context, etag, channel string) (Release, string, error)
	Download(ctx context.Context, r Release, goos, arch, dir string, progress func(n int64)) (string, error)
}

var _ Fetcher = (*Client)(nil)

// AdapterConfig wires an Adapter to one bundle folder.
type AdapterConfig struct {
	Fetcher      Fetcher
	Bundle       string // the bundle folder (DIDLE_BUNDLE_DIR)
	Running      string // installed version
	Install      Install
	Floor        func() (Floor, error) // anti-rollback floor (data/update/state.json); nil means none
	GOOS         string
	Arch         string // the manifest's name (x86_64, arm64)
	Validate     func(dir string) error
	DataDir      string // the data folder; when set, the settings row and the once-a-day stamp work
	CheckOnStart bool   // update_check as read at start
	Disabled     string // non-empty: updates are off in this build; every call returns ErrNotEnabled
	Now          func() time.Time
}

// Adapter implements watch.Updater.
type Adapter struct {
	cfg AdapterConfig

	mu      sync.Mutex
	state   string
	progr   float64
	avail   *selfupdate.Available
	rel     Release
	hasRel  bool
	last    time.Time
	lastErr string
	cancel  context.CancelFunc
	onStart bool // update_check, moved by SetCheckOnStart
}

// NewAdapter starts idle, or ready when a complete stage from an earlier download sits in the bundle.
func NewAdapter(cfg AdapterConfig) *Adapter {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	a := &Adapter{cfg: cfg, state: selfupdate.StateIdle, onStart: cfg.CheckOnStart}
	if cfg.Disabled == "" {
		if r, err := ReadReady(cfg.Bundle); err == nil && selfupdate.CompareVersions(r.Version, cfg.Running) > 0 {
			a.state = selfupdate.StateReady
			a.avail = &selfupdate.Available{Version: r.Version, Notes: CopyReady}
		}
	}
	return a
}

func (a *Adapter) Status() selfupdate.Status {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := selfupdate.Status{State: a.state, Progress: a.progr, Running: a.cfg.Running, Available: a.avail,
		LastCheck: a.last, LastError: a.lastErr, CheckEnabled: a.cfg.Disabled == "", Kind: selfupdate.KindBundle, Channel: a.channel()}
	if a.state == selfupdate.StateDownloading {
		s.Step = "download"
	}
	if a.cfg.Disabled != "" {
		s.LastError = a.cfg.Disabled // state stays idle, so the banner stays hidden; the status page says why
	}
	return s
}

// channel is the update_channel setting; empty means stable (the same rule Check applies).
func (a *Adapter) channel() string {
	if a.cfg.Install.Channel == ChannelRC {
		return ChannelRC
	}
	return ChannelStable
}

func (a *Adapter) disabledErr() error {
	if a.cfg.Disabled == CopyNotEnabled {
		return ErrNotEnabled
	}
	return errors.New(a.cfg.Disabled)
}

func (a *Adapter) busy() bool {
	return a.state == selfupdate.StateChecking || a.state == selfupdate.StateDownloading
}

// Check asks the feed (manifest and signature only; nothing else is downloaded).
func (a *Adapter) Check(ctx context.Context) error {
	if a.cfg.Disabled != "" {
		return a.disabledErr()
	}
	a.mu.Lock()
	if a.busy() {
		a.mu.Unlock()
		return errors.New("busy (" + a.state + ")")
	}
	prev := a.state
	a.state, a.lastErr = selfupdate.StateChecking, ""
	a.mu.Unlock()

	rel, err := a.check(ctx)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.last = a.cfg.Now()
	a.state = prev
	switch {
	case errors.Is(err, ErrNotNewer), errors.Is(err, ErrNoRelease):
		if prev != selfupdate.StateReady {
			a.avail, a.hasRel = nil, false
		}
		return nil
	case err != nil:
		a.lastErr = err.Error()
		return err
	}
	if prev == selfupdate.StateReady {
		return nil // a staged update stays what the banner offers
	}
	a.rel, a.hasRel = rel, true
	a.avail = &selfupdate.Available{Version: rel.Manifest.Version, Notes: rel.Manifest.Notes}
	if as, e := rel.Manifest.PickAsset(a.cfg.GOOS, a.cfg.Arch); e == nil {
		a.avail.Size = as.Size
	}
	return nil
}

func (a *Adapter) check(ctx context.Context) (Release, error) {
	var fl Floor
	if a.cfg.Floor != nil {
		var err error
		if fl, err = a.cfg.Floor(); err != nil {
			return Release{}, err
		}
	}
	rel, _, err := a.cfg.Fetcher.Check(ctx, "", a.cfg.Install.Channel)
	if err != nil {
		return rel, err
	}
	if err := rel.Manifest.Admit(a.cfg.Install, fl); err != nil {
		return rel, err
	}
	if _, err := rel.Manifest.PickAsset(a.cfg.GOOS, a.cfg.Arch); err != nil {
		return rel, err
	}
	return rel, nil
}

// Download is the user-clicked download: fetch, verify, stage. It returns when the stage is READY or failed.
func (a *Adapter) Download(ctx context.Context) error {
	if a.cfg.Disabled != "" {
		return a.disabledErr()
	}
	a.mu.Lock()
	if a.busy() || a.state == selfupdate.StateReady {
		st := a.state
		a.mu.Unlock()
		return errors.New("busy (" + st + ")")
	}
	if !a.hasRel {
		a.mu.Unlock()
		return ErrNoUpdate
	}
	rel := a.rel
	ctx, cancel := context.WithCancel(ctx)
	a.cancel = cancel
	a.state, a.progr, a.lastErr = selfupdate.StateDownloading, 0, ""
	a.mu.Unlock()
	defer cancel()

	err := a.download(ctx, rel)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cancel = nil
	if err != nil {
		a.state = selfupdate.StateIdle
		if ctx.Err() == nil { // a cancel is not an error to show
			a.state, a.lastErr = selfupdate.StateError, err.Error()
		}
		return err
	}
	a.state, a.progr = selfupdate.StateReady, 1
	a.avail = &selfupdate.Available{Version: rel.Manifest.Version, Size: a.avail.Size, Notes: CopyReady}
	return nil
}

func (a *Adapter) download(ctx context.Context, rel Release) error {
	m := rel.Manifest
	as, err := m.PickAsset(a.cfg.GOOS, a.cfg.Arch)
	if err != nil {
		return err
	}
	if err := CheckSpace(a.cfg.Bundle, as.Size, as.UnpackedSize); err != nil {
		return err
	}
	dl := StagePath(a.cfg.Bundle, "dl")
	path, err := a.cfg.Fetcher.Download(ctx, rel, a.cfg.GOOS, a.cfg.Arch, dl, func(n int64) {
		if as.Size > 0 {
			a.mu.Lock()
			a.progr = float64(n) / float64(as.Size)
			a.mu.Unlock()
		}
	})
	if err != nil {
		return err
	}
	defer os.Remove(path)
	raw, err := m.Marshal()
	if err != nil {
		return err
	}
	sum := sha256.Sum256(raw)
	return Stage(a.cfg.Bundle, m, hex.EncodeToString(sum[:]), path, as, StageOptions{Validate: a.cfg.Validate})
}

// Apply never swaps in this process (design section 10): it confirms the staged version and leaves the install to
// the launcher's next start, so a running hero is never interrupted.
func (a *Adapter) Apply(confirm string, force bool) error {
	if a.cfg.Disabled != "" {
		return a.disabledErr()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state != selfupdate.StateReady || a.avail == nil {
		return selfupdate.ErrNotReady
	}
	if strings.TrimPrefix(confirm, "v") != a.avail.Version {
		return selfupdate.ErrConfirm
	}
	return nil
}

// Cancel stops a running download, or discards a staged update the person no longer wants.
func (a *Adapter) Cancel() {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch a.state {
	case selfupdate.StateDownloading:
		if a.cancel != nil {
			a.cancel()
		}
	case selfupdate.StateReady:
		if wipeStage(a.cfg.Bundle) == nil {
			a.state, a.avail = selfupdate.StateIdle, nil
		}
	case selfupdate.StateError:
		a.state, a.lastErr = selfupdate.StateIdle, ""
	}
}

func (a *Adapter) Rollback() error { return ErrRollback }
func (a *Adapter) Inbox() error    { return ErrNoInbox }
func (a *Adapter) MarkSeen() error { return nil }

// CheckOnStart is the update_check setting as the Settings row shows it.
func (a *Adapter) CheckOnStart() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.onStart
}

// SettingsAvailable is false when the build cannot update or has no data folder to keep the setting in.
func (a *Adapter) SettingsAvailable() bool { return a.cfg.Disabled == "" && a.cfg.DataDir != "" }

// Channel is the update channel of this install (stable when the setting is empty); DataDir is the data folder.
func (a *Adapter) Channel() string { return a.channel() }

func (a *Adapter) DataDir() string { return a.cfg.DataDir }

// SetCheckOnStart saves update_check to data/didle.json. It takes effect at the next start; nothing is fetched now.
func (a *Adapter) SetCheckOnStart(on bool) error {
	if !a.SettingsAvailable() {
		return ErrNotEnabled
	}
	if err := SetUpdateCheck(a.cfg.DataDir, on); err != nil {
		return err
	}
	a.mu.Lock()
	a.onStart = on
	a.mu.Unlock()
	return nil
}
