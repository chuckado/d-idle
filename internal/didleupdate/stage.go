package didleupdate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Names inside the bundle's staging folder (design 5 and 6).
const (
	StageDir    = ".upd"
	ReadyName   = "READY.json"
	journalName = "journal.json" // owned by the swap slice; staging never touches a folder that has one
	spaceFactor = 1.2
)

// ErrNoSpace is returned, with the numbers, before anything is written.
var ErrNoSpace = errors.New("not enough free disk space")

// freeBytes is a seam for tests.
var freeBytes = FreeBytes

// Ready is READY.json: written last, so its presence means a complete stage.
type Ready struct {
	Version        string `json:"version"`
	Seq            int64  `json:"seq"`
	Asset          string `json:"asset"`
	ManifestSHA256 string `json:"manifest_sha256"`
}

// StageOptions carries what only the launcher knows.
type StageOptions struct {
	Limits Limits // zero means DefaultLimits
	// Validate checks the staged tree (the launcher's FindLayout). Nil skips.
	Validate func(dir string) error
}

// StagePath returns <bundle>/.upd/<elem...>.
func StagePath(bundle string, elem ...string) string {
	return filepath.Join(append([]string{bundle, StageDir}, elem...)...)
}

// CheckSpace refuses when the bundle's volume cannot hold the archive plus its
// unpacked tree with a 20 percent margin (design 6, factor U).
func CheckSpace(dir string, size, unpacked int64) error {
	need := uint64(float64(size+unpacked) * spaceFactor)
	free, err := freeBytes(dir)
	if err != nil {
		return err
	}
	if free < need {
		return fmt.Errorf("%w: need %d MB free on the volume of %s, have %d MB", ErrNoSpace, need>>20, dir, free>>20)
	}
	return nil
}

// Stage extracts the verified archive at archivePath (named by the manifest's
// asset a, already size and hash checked by the fetcher) into .upd/new,
// validates it and writes READY.json last. On any failure the half stage is
// removed and the install is untouched. Safe while the game runs.
func Stage(bundle string, m Manifest, manifestSHA256, archivePath string, a Asset, opt StageOptions) (err error) {
	if opt.Limits == (Limits{}) {
		opt.Limits = DefaultLimits
	}
	// didlepack puts everything under didle-<version>/ (V: cmd/didlepack main.go).
	opt.Limits.Wrapper = "didle-" + m.Version
	opt.Limits = stageLimits(opt.Limits, runtime.GOOS)
	if _, jerr := os.Stat(StagePath(bundle, journalName)); jerr == nil {
		return errors.New("a swap journal exists; finish or roll back the previous update first")
	}
	if err := os.MkdirAll(StagePath(bundle), 0o755); err != nil {
		return err
	}
	if err := wipeStage(bundle); err != nil {
		return err
	}
	if err := CheckSpace(bundle, a.Size, a.UnpackedSize); err != nil {
		return err
	}
	newDir := StagePath(bundle, "new")
	defer func() {
		if err != nil {
			os.RemoveAll(newDir)
			os.Remove(StagePath(bundle, ReadyName))
		}
	}()
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()
	switch {
	case strings.HasSuffix(a.Name, ".tar.gz"):
		err = ExtractTarGz(f, newDir, opt.Limits)
	case strings.HasSuffix(a.Name, ".zip"):
		var st os.FileInfo
		if st, err = f.Stat(); err == nil {
			err = ExtractZip(f, st.Size(), newDir, opt.Limits)
		}
	default:
		err = fmt.Errorf("%w: unknown archive type %q", ErrArchive, a.Name)
	}
	if err != nil {
		return err
	}
	if err = checkVersionFile(newDir, m.Version); err != nil {
		return err
	}
	if opt.Validate != nil {
		if err = opt.Validate(newDir); err != nil {
			return fmt.Errorf("staged tree invalid: %w", err)
		}
	}
	b, err := json.MarshalIndent(Ready{Version: m.Version, Seq: m.Seq, Asset: a.Name, ManifestSHA256: manifestSHA256}, "", "  ")
	if err != nil {
		return err
	}
	if err = writeSynced(StagePath(bundle, ReadyName), b); err != nil {
		return err
	}
	return syncDir(StagePath(bundle))
}

func checkVersionFile(dir, want string) error {
	b, err := os.ReadFile(filepath.Join(dir, "VERSION"))
	if err != nil {
		return fmt.Errorf("staged VERSION: %w", err)
	}
	if got := ParseVersionFile(b); got != want {
		return fmt.Errorf("staged VERSION is %q, manifest says %q", got, want)
	}
	return nil
}

// ReadReady parses .upd/READY.json strictly. A missing file is os.ErrNotExist.
func ReadReady(bundle string) (Ready, error) {
	b, err := os.ReadFile(StagePath(bundle, ReadyName))
	if err != nil {
		return Ready{}, err
	}
	var r Ready
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil || dec.More() {
		return Ready{}, fmt.Errorf("%s: malformed", ReadyName)
	}
	if r.Version == "" || r.Asset == "" || len(r.ManifestSHA256) != 64 {
		return Ready{}, fmt.Errorf("%s: incomplete", ReadyName)
	}
	return r, nil
}

// WipeIncomplete removes a half-written stage: with no valid READY.json it
// deletes .upd/new and any .part download. It never touches a folder holding a
// swap journal (that is recovery's job) and never a complete stage.
func WipeIncomplete(bundle string) error {
	if _, err := os.Stat(StagePath(bundle, journalName)); err == nil {
		return nil
	}
	if _, err := ReadReady(bundle); err == nil {
		return nil
	}
	return wipeStage(bundle)
}

func wipeStage(bundle string) error {
	if err := os.RemoveAll(StagePath(bundle, "new")); err != nil {
		return err
	}
	if err := os.Remove(StagePath(bundle, ReadyName)); err != nil && !os.IsNotExist(err) {
		return err
	}
	parts, _ := filepath.Glob(StagePath(bundle, "dl", "*.part"))
	for _, p := range parts {
		if err := os.Remove(p); err != nil {
			return err
		}
	}
	return nil
}

func writeSynced(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// syncDir fsyncs a directory; Windows cannot, and the error is ignored there
// (V the same rule in internal/store/syncdir_windows.go).
func syncDir(dir string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

// stageLimits admits archive symlinks on macOS only (a .app bundle needs them); every other OS keeps the
// regular-files-only rule whatever the caller passed.
func stageLimits(l Limits, goos string) Limits {
	l.AllowLinks = goos == "darwin"
	if !l.AllowLinks {
		l.MaxLinks = 0
	}
	return l
}
