package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"d2lod-bot/internal/didleupdate"
	"d2lod-bot/internal/selfupdate"
)

// The working copy: d.idle.app carries a signed bundle folder in Contents/Resources/bundle. On first run it is copied
// to <support>/bundle (user space, writable), and the self-updater (cmd/didlebundle, internal/didleupdate) swaps THAT
// folder, never the signed app. Design: docs/research/mac-installer-2026-12-04.md.

const (
	dataDir   = "data"
	stateFile = "update/state.json" // the updater's floor, under data/ (cmd/didlebundle/update.go stateRel)
)

// Outcome says what Ensure did, for the log and the tests.
type Outcome int

const (
	Current   Outcome = iota // the working copy is as new as the app's: nothing changed
	Installed                // first install
	Refreshed                // the app carries a newer bundle (or the same version with a different BUILD stamp): the working copy was replaced, data/ kept
	Newer                    // the working copy is newer (self-updated): left alone
	Busy                     // a refresh is due but d.idle is running: left alone
)

const buildFile = "BUILD" // build identity stamp written by tools/macapp.sh (tools/buildstamp.sh: sha256 over every file and symlink)

func (o Outcome) String() string {
	return [...]string{"current", "installed", "refreshed", "newer-working-copy", "busy"}[o]
}

// Installer holds the two folders and the seam that says whether the working copy is in use.
type Installer struct {
	Src     string                 // Contents/Resources/bundle of the app
	Work    string                 // <support>/bundle
	Running func(work string) bool // a d.idle of this working copy is running (nil: never)
	Logf    func(string, ...any)
}

func (in *Installer) logf(f string, a ...any) {
	if in.Logf != nil {
		in.Logf(f, a...)
	}
}

func readVersion(dir string) (string, error) {
	b, err := os.ReadFile(filepath.Join(dir, "VERSION"))
	if err != nil {
		return "", err
	}
	first, _, _ := strings.Cut(string(b), "\n")
	first = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(first), "bundle "))
	if _, err := selfupdate.ParseVersion(first); err != nil {
		return "", fmt.Errorf("%s/VERSION: %w", dir, err)
	}
	return first, nil
}

// readBuild returns the BUILD stamp of a bundle folder, "" when absent or empty (an older app: unknown build).
func readBuild(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, buildFile))
	if err != nil {
		return ""
	}
	first, _, _ := strings.Cut(string(b), "\n")
	return strings.TrimSpace(first)
}

// floor is the updater's anti-rollback version in data/update/state.json ("" when absent).
func floor(work string) (string, error) {
	b, err := os.ReadFile(filepath.Join(work, dataDir, filepath.FromSlash(stateFile)))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var s struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return "", fmt.Errorf("%s is damaged: %w (the floor must not silently become zero)", stateFile, err)
	}
	return s.Version, nil
}

// checkSource refuses an app whose embedded bundle is not a complete, versioned bundle.
func (in *Installer) checkSource() (string, error) {
	v, err := readVersion(in.Src)
	if err != nil {
		return "", fmt.Errorf("the app's bundle is damaged: %w (download d.idle again)", err)
	}
	for _, rel := range []string{"didle", "bin/d2bot", "bin/d2dview", "d2d/d2d"} {
		fi, err := os.Stat(filepath.Join(in.Src, filepath.FromSlash(rel)))
		if err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm()&0o111 == 0 {
			return "", fmt.Errorf("the app's bundle is damaged: %s is missing or not executable (download d.idle again)", rel)
		}
	}
	if _, err := os.Stat(filepath.Join(in.Src, dataDir)); err == nil {
		return "", errors.New("the app's bundle contains a data folder; refusing to ship user data")
	}
	return v, nil
}

// Ensure installs or refreshes the working copy and says what it did.
func (in *Installer) Ensure() (Outcome, error) {
	srcV, err := in.checkSource()
	if err != nil {
		return Current, err
	}
	fi, err := os.Lstat(in.Work)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if err := os.MkdirAll(filepath.Dir(in.Work), 0o755); err != nil {
			return Current, fmt.Errorf("cannot create %s: %w", filepath.Dir(in.Work), err)
		}
		return Installed, in.replace("", srcV)
	case err != nil:
		return Current, err
	case fi.Mode()&fs.ModeSymlink != 0 || !fi.IsDir():
		return Current, fmt.Errorf("%s is not a plain folder; move it away and start d.idle again", in.Work)
	}
	workV, err := readVersion(in.Work)
	if err != nil {
		return Current, fmt.Errorf("the working copy is damaged: %w (move %s away to reinstall from the app; your data folder inside it holds your hero)", err, in.Work)
	}
	c := selfupdate.CompareVersions(srcV, workV)
	if c < 0 {
		return Newer, nil
	}
	// Equal versions: refresh only when the app carries a build stamp that the copy lacks or differs from. An app
	// without BUILD never refreshes an equal version (nothing to compare).
	if c == 0 {
		if sb := readBuild(in.Src); sb == "" || sb == readBuild(in.Work) {
			return Current, nil
		}
	}
	// Anti-rollback: never install below the floor the updater recorded (cannot happen with srcV > workV unless the
	// floor is above both, e.g. after a rollback).
	fl, err := floor(in.Work)
	if err != nil {
		return Current, err
	}
	if fl != "" && selfupdate.CompareVersions(srcV, fl) < 0 {
		return Newer, nil
	}
	if in.Running != nil && in.Running(in.Work) {
		in.logf("a newer version (%s) is in the app but d.idle is running; run `d.idle stop`, then start the app again to refresh", srcV)
		return Busy, nil
	}
	return Refreshed, in.replace(workV, srcV)
}

// replace builds <work>.new from the app's bundle, moves data/ across (a rename on the same volume), then swaps the
// folders. A failure before the swap leaves the old working copy untouched; a failure in the swap puts it back.
func (in *Installer) replace(oldV, newV string) error {
	neu, old := in.Work+".new", in.Work+".old"
	for _, p := range []string{neu, old} {
		if err := os.RemoveAll(p); err != nil {
			return fmt.Errorf("cannot clear %s: %w", p, err)
		}
	}
	if err := copyTree(in.Src, neu); err != nil {
		os.RemoveAll(neu)
		return fmt.Errorf("copying the bundle: %w", err)
	}
	if oldV == "" {
		return os.Rename(neu, in.Work)
	}
	oldData := filepath.Join(in.Work, dataDir)
	if _, err := os.Lstat(oldData); err == nil {
		if err := os.Rename(oldData, filepath.Join(neu, dataDir)); err != nil {
			os.RemoveAll(neu)
			return fmt.Errorf("moving the data folder: %w", err)
		}
	}
	if err := os.Rename(in.Work, old); err != nil {
		in.putDataBack(neu)
		os.RemoveAll(neu)
		return err
	}
	if err := os.Rename(neu, in.Work); err != nil {
		os.Rename(old, in.Work)
		in.putDataBack(neu)
		os.RemoveAll(neu)
		return err
	}
	in.logf("refreshed the working copy %s -> %s (data kept; the previous copy is %s.prev)", oldV, newV, in.Work)
	// Keep the previous program files as <work>.prev for a manual rollback (no data/ inside; one generation).
	prev := in.Work + ".prev"
	if err := os.RemoveAll(prev); err != nil || os.Rename(old, prev) != nil {
		return os.RemoveAll(old)
	}
	return nil
}

func (in *Installer) putDataBack(neu string) {
	if _, err := os.Lstat(filepath.Join(neu, dataDir)); err == nil {
		os.Rename(filepath.Join(neu, dataDir), filepath.Join(in.Work, dataDir))
	}
}

// copyTree copies regular files (content and permission bits), directories and relative symlinks. Extended attributes
// are not copied (a copy made by Go never has com.apple.quarantine, and the code signature lives inside the Mach-O).
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		to := filepath.Join(dst, rel)
		fi, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return os.MkdirAll(to, fi.Mode().Perm()|0o700)
		case fi.Mode()&fs.ModeSymlink != 0:
			t, err := os.Readlink(p)
			if err != nil {
				return err
			}
			if err := didleupdate.CheckLink(didleupdate.UIAppScope+"/"+filepath.ToSlash(rel), t, 0, didleupdate.UIAppScope); err != nil {
				return fmt.Errorf("%s: refusing a symlink that leaves the bundle (%s): %w", p, t, err)
			}
			return os.Symlink(t, to)
		case fi.Mode().IsRegular():
			return copyFile(p, to, fi.Mode().Perm())
		}
		return fmt.Errorf("%s: unexpected file type %v", p, fi.Mode().Type())
	})
}

func copyFile(src, dst string, perm fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Chmod(dst, perm) // the umask must not strip the execute bits
}
