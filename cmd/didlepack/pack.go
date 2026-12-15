package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"d2lod-bot/internal/didleupdate"
)

// Inputs are the things somebody already built or wrote. Nothing here is read from the repository except by path.
type Inputs struct {
	Out, Version               string
	OS                         string // "linux" (default), "windows" or "darwin": file names and where the libraries go
	Didle, D2Bot, D2DView, D2D string
	Libs                       []string
	Licenses                   string
	UIDir                      string // optional: darwin a signed didle-ui.app (bin/didle-ui.app, symlinks kept); linux/windows a Flutter bundle folder (bin/didle-ui/, no symlinks)
	FFmpeg                     string // optional: the ffmpeg binary of the H.264 live video (docs/ffmpeg-packaging.md); goes to bin/ffmpeg[.exe]
	FFmpegSHA256               string // optional: the sha256 the FFmpeg file must have (the pinned entry of data/ffmpeg/manifest.json)
	FFmpegSource               string // public https URL of the source of that exact build (the LGPL offer); required with FFmpeg
	Overlay                    string // folder with excel/*.txt: the d.idle table fragments (data/overlay/didle-v1), goes to d2d/overlay
	D2DRepo, D2DCommit, D2DTag string
	BotRepo, BotCommit, BotTag string
}

var (
	commitRE  = regexp.MustCompile(`^[0-9a-f]{40}$`)
	versionRE = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._-]*$`)
)

// Layout of the folder, the same names cmd/didlebundle/layout.go looks for.
const (
	relDidle  = "didle"
	relBot    = "bin/d2bot"
	relTap    = "bin/d2dview"
	relD2D    = "d2d/d2d"
	relFFmpeg = "bin/ffmpeg"
	relLibs   = "d2d/lib"
	relLic    = "licenses"
	// relOverlay sits inside d2d/ on purpose: d2d is a top-level name every installed launcher's update allow-list and swap
	// already know, so a bundle with the overlay can still be installed by an older launcher.
	relOverlay = "d2d/overlay"
)

// names are the folder's file names for the target OS: Windows programs end in .exe and the DLLs sit next to d2d.exe
// (the loader searches the exe's folder first; the launcher also adds d2d/lib to PATH, docs/standalone-windows.md).
func (in Inputs) names() (didle, bot, tap, d2d, libs string) {
	if in.OS == "windows" {
		return relDidle + ".exe", relBot + ".exe", relTap + ".exe", relD2D + ".exe", "d2d"
	}
	return relDidle, relBot, relTap, relD2D, relLibs
}

func (in Inputs) validate() error {
	if in.OS != "" && in.OS != "linux" && in.OS != "windows" && in.OS != "darwin" {
		return fmt.Errorf("--os %q must be linux, windows or darwin", in.OS)
	}
	if in.Out == "" {
		return errors.New("--out is required")
	}
	if !versionRE.MatchString(in.Version) {
		return fmt.Errorf("--version %q must be letters, digits, dot, dash or underscore", in.Version)
	}
	for _, c := range []struct{ flag, v string }{{"--didle", in.Didle}, {"--d2bot", in.D2Bot}, {"--d2dview", in.D2DView}, {"--d2d", in.D2D}} {
		fi, err := os.Stat(c.v)
		if c.v == "" || err != nil || !fi.Mode().IsRegular() {
			return fmt.Errorf("%s %q is not a file", c.flag, c.v)
		}
	}
	for _, l := range in.Libs {
		if fi, err := os.Stat(l); err != nil || !fi.Mode().IsRegular() {
			return fmt.Errorf("--lib %q is not a file", l)
		}
	}
	if err := in.validateFFmpeg(); err != nil {
		return err
	}
	if err := in.validateUI(); err != nil {
		return err
	}
	if fi, err := os.Stat(filepath.Join(in.Licenses, "GPL-3.0.txt")); err != nil || !fi.Mode().IsRegular() {
		return fmt.Errorf("--licenses %q must hold GPL-3.0.txt (the bundle ships GPL programs)", in.Licenses)
	}
	if ents, err := filepath.Glob(filepath.Join(in.Overlay, "excel", "*.txt")); in.Overlay == "" || err != nil || len(ents) == 0 {
		return fmt.Errorf("--overlay %q must hold excel/*.txt (the d.idle table fragments; the app runs in d.idle mode)", in.Overlay)
	}
	for _, c := range []struct{ name, repo, commit string }{{"d2d", in.D2DRepo, in.D2DCommit}, {"bot", in.BotRepo, in.BotCommit}} {
		if !strings.HasPrefix(c.repo, "https://") {
			return fmt.Errorf("--%s-repo must be a public https URL, got %q", c.name, c.repo)
		}
		if !commitRE.MatchString(c.commit) {
			return fmt.Errorf("--%s-commit must be a full 40 digit lowercase hex hash, got %q", c.name, c.commit)
		}
	}
	return nil
}

// Assemble creates in.Out. It refuses an existing folder (never merges into one) and removes a half-built one on
// failure.
func Assemble(in Inputs) (err error) {
	if err := in.validate(); err != nil {
		return err
	}
	if _, err := os.Lstat(in.Out); err == nil {
		return fmt.Errorf("%s already exists; pick a new folder", in.Out)
	}
	if err := os.MkdirAll(in.Out, 0o755); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(in.Out)
		}
	}()
	put := func(src, rel string, mode os.FileMode) error { return copyFile(src, filepath.Join(in.Out, rel), mode) }
	nDidle, nBot, nTap, nD2D, libDir := in.names()
	for _, p := range []struct{ src, rel string }{{in.Didle, nDidle}, {in.D2Bot, nBot}, {in.D2DView, nTap}, {in.D2D, nD2D}} {
		if err = put(p.src, p.rel, 0o755); err != nil {
			return err
		}
	}
	seen := map[string]bool{}
	for _, l := range in.Libs {
		b := filepath.Base(l)
		if seen[b] {
			return fmt.Errorf("two --lib files are named %s", b)
		}
		seen[b] = true
		if err = put(l, filepath.Join(libDir, b), 0o644); err != nil {
			return err
		}
	}
	ents, err := os.ReadDir(in.Licenses)
	if err != nil {
		return err
	}
	for _, e := range ents {
		if e.Type().IsRegular() { // symlinks and folders in the licence dir are not followed
			if err = put(filepath.Join(in.Licenses, e.Name()), filepath.Join(relLic, e.Name()), 0o644); err != nil {
				return err
			}
		}
	}
	frags, _ := filepath.Glob(filepath.Join(in.Overlay, "excel", "*.txt"))
	for _, f := range frags {
		if err = put(f, filepath.Join(relOverlay, "excel", filepath.Base(f)), 0o644); err != nil {
			return err
		}
	}
	if in.FFmpeg != "" {
		name := relFFmpeg
		if in.OS == "windows" {
			name += ".exe"
		}
		if err = put(in.FFmpeg, name, 0o755); err != nil {
			return err
		}
	}
	if in.UIDir != "" {
		if in.uiFolder() {
			err = copyUIFolder(in.UIDir, filepath.Join(in.Out, relUIDir))
		} else {
			err = copyUIApp(in.UIDir, filepath.Join(in.Out, relUIApp))
		}
		if err != nil {
			return err
		}
	}
	if err = os.WriteFile(filepath.Join(in.Out, "SOURCE.txt"), []byte(SourceText(in)), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(in.Out, "VERSION"), []byte(VersionText(in)), 0o644)
}

func ref(repo, tag, commit string) string {
	s := "Source: " + repo
	if tag != "" {
		s += ", tag " + tag
	}
	return s + ", commit " + commit + "."
}

// SourceText is the GPLv3 section 6 source offer (docs/research/standalone-licence-checklist-2026-11-30.md section 3,
// U: wording to be confirmed by the owner before the first public release).
func SourceText(in Inputs) string {
	nDidle, nBot, nTap, nD2D, libDir := in.names()
	return fmt.Sprintf(`d.idle bundle %s

This bundle contains these programs.
  - %s, %s and %s (the launcher and the bot), GPL-3.0-or-later.
    %s
  - %s (the game engine), GPL-3.0-or-later, our modified version of d2decomped by psi29a.
    %s
    The build recipe is in that commit.
%s%sThird-party libraries and their licences are in licenses/. The libraries in %s are loaded by d2d at run time
and can be replaced by a build of your own.
You can get the source of everything in this bundle at the addresses above. We keep these addresses available for as
long as we offer this bundle and for at least three years after we last distribute it.
`, in.Version, nDidle, nBot, nTap, ref(in.BotRepo, in.BotTag, in.BotCommit), nD2D, ref(in.D2DRepo, in.D2DTag, in.D2DCommit), ffmpegText(in), in.uiText(), libDir+"/")
}

func VersionText(in Inputs) string {
	return didleupdate.VersionFileText(in.Version, in.D2DCommit, in.BotCommit)
}

func copyFile(src, dst string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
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
	return os.Chmod(dst, mode) // umask must not decide the mode
}

// entry is one file or folder of the bundle, in the order both archive writers use.
type entry struct {
	path, name string // on disk; inside the archive under the top folder, slash separated, no trailing slash
	dir        bool
	link       string // symlink target, only inside bin/didle-ui.app and only in a tar
	size       int64
	perm       os.FileMode
}

// entries lists dir sorted by path, refusing anything that is not a plain file or folder.
func entries(dir, top string, links bool) ([]entry, error) {
	var names []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p != dir {
			names = append(names, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	var out []entry
	for _, p := range names {
		fi, err := os.Lstat(p)
		if err != nil {
			return nil, err
		}
		rel, _ := filepath.Rel(dir, p)
		e := entry{path: p, name: top + "/" + filepath.ToSlash(rel), dir: fi.IsDir(), size: fi.Size(), perm: fi.Mode().Perm()}
		if fi.Mode()&os.ModeSymlink != 0 && links {
			target, err := os.Readlink(p)
			if err != nil {
				return nil, err
			}
			if err := checkUILink(filepath.ToSlash(rel), target); err != nil {
				return nil, err
			}
			e.link, e.size, e.perm = target, 0, 0o777
		} else if !e.dir && !fi.Mode().IsRegular() {
			return nil, fmt.Errorf("%s is not a plain file or folder", p)
		}
		out = append(out, e)
	}
	return out, nil
}

// WriteTarGz packs dir under top/ with sorted names, fixed times and owners, so the same inputs give the same bytes.
func WriteTarGz(dir, top, dest string) error {
	es, err := entries(dir, top, true)
	if err != nil {
		return err
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewWriterLevel(f, gzip.BestCompression)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(gz)
	for _, e := range es {
		h := &tar.Header{Name: e.name, ModTime: time.Unix(0, 0), Format: tar.FormatPAX}
		if e.dir {
			h.Typeflag, h.Name, h.Mode = tar.TypeDir, h.Name+"/", 0o755
		} else if e.link != "" {
			h.Typeflag, h.Linkname, h.Mode = tar.TypeSymlink, e.link, 0o755
		} else {
			h.Typeflag, h.Size, h.Mode = tar.TypeReg, e.size, int64(e.perm)
		}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if !e.dir && e.link == "" {
			if err := copyInto(tw, e.path); err != nil {
				return err
			}
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	return f.Close()
}

// zipEpoch is the earliest time a zip can store (1980-01-01, MS-DOS); a fixed time keeps the bytes the same.
var zipEpoch = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

// WriteZip packs dir under top/ as a .zip (the Windows download) with sorted names, a fixed time and modes 0755 for
// folders, so the same inputs give the same bytes. Entries are deflated; names use slashes as the format requires.
func WriteZip(dir, top, dest string) error {
	es, err := entries(dir, top, false)
	if err != nil {
		return err
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for _, e := range es {
		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate, Modified: zipEpoch}
		if e.dir {
			h.Name += "/"
			h.Method = zip.Store
			h.SetMode(fs.ModeDir | 0o755)
		} else {
			h.SetMode(e.perm)
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		if !e.dir {
			if err := copyInto(w, e.path); err != nil {
				return err
			}
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return f.Close()
}

func copyInto(w io.Writer, path string) error {
	src, err := os.Open(path)
	if err != nil {
		return err
	}
	defer src.Close()
	_, err = io.Copy(w, src)
	return err
}

// ffmpegLicence is the licence text a bundle with ffmpeg must carry in licenses/ (the release process provides it with the build).
const ffmpegLicence = "FFmpeg-LICENSE.txt"

var sha256RE = regexp.MustCompile(`^[0-9a-f]{64}$`)

// validateFFmpeg checks the optional ffmpeg inputs: a file, the pinned sha256 when given, a public source URL and the
// licence text. Without --ffmpeg nothing else of the ffmpeg flags may be set.
func (in Inputs) validateFFmpeg() error {
	if in.FFmpeg == "" {
		if in.FFmpegSHA256 != "" || in.FFmpegSource != "" {
			return errors.New("--ffmpeg-sha256 and --ffmpeg-source need --ffmpeg")
		}
		return nil
	}
	fi, err := os.Stat(in.FFmpeg)
	if err != nil || !fi.Mode().IsRegular() {
		return fmt.Errorf("--ffmpeg %q is not a file", in.FFmpeg)
	}
	if in.FFmpegSHA256 != "" {
		if !sha256RE.MatchString(in.FFmpegSHA256) {
			return fmt.Errorf("--ffmpeg-sha256 must be 64 lowercase hex digits")
		}
		f, err := os.Open(in.FFmpeg)
		if err != nil {
			return err
		}
		defer f.Close()
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return err
		}
		if got := hex.EncodeToString(h.Sum(nil)); got != in.FFmpegSHA256 {
			return fmt.Errorf("--ffmpeg %q has sha256 %s, the pinned one is %s", in.FFmpeg, got, in.FFmpegSHA256)
		}
	}
	if !strings.HasPrefix(in.FFmpegSource, "https://") {
		return errors.New("--ffmpeg-source must be the public https URL of the source of that ffmpeg build (the LGPL offer)")
	}
	if fi, err := os.Stat(filepath.Join(in.Licenses, ffmpegLicence)); err != nil || !fi.Mode().IsRegular() {
		return fmt.Errorf("--licenses %q must hold %s when --ffmpeg is given", in.Licenses, ffmpegLicence)
	}
	return nil
}

func ffmpegText(in Inputs) string {
	if in.FFmpeg == "" {
		return ""
	}
	name := "bin/ffmpeg"
	if in.OS == "windows" {
		name += ".exe"
	}
	return "  - " + name + " (encodes the live H.264 video), a separate program under its own licence (licenses/" + ffmpegLicence + ").\n    Source of this exact build: " + in.FFmpegSource + "\n"
}
