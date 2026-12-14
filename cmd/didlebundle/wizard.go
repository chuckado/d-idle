package main

import (
	"archive/zip"
	"bufio"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"d2lod-bot/internal/plandata"
)

// First-run wizard (terminal). It reuses the choices of cmd/d2dsetup (the class catalog and the game-folder verdicts;
// a package main cannot be imported, so classes.json and gamefiles.json are copies kept equal by tests) and writes
// the same Settings the flags write. It reads the user's game folder through an fs.FS (never writes it); a zip is
// unpacked into the bundle's data folder, the zip itself is only read.

//go:embed classes.json
var classesJSON []byte

// Class is one hero class of the catalog (cmd/d2dsetup/tables.json).
type Class struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	D2DIndex int    `json:"d2d_index"`
}

// LoadClasses returns the catalog classes that have a leveling table in plan (the plandata embed), and the default
// class id. A class with no table is not offered (build flexibility: the list is data, never a Go literal). An empty
// result is an error that says so.
func LoadClasses(plan fs.FS) ([]Class, string, error) {
	var cat struct {
		Classes      []Class `json:"classes"`
		DefaultClass string  `json:"default_class"`
	}
	if err := json.Unmarshal(classesJSON, &cat); err != nil {
		return nil, "", fmt.Errorf("classes.json: %w", err)
	}
	have, err := planClassIDs(plan)
	if err != nil {
		return nil, "", err
	}
	var out []Class
	for _, c := range cat.Classes {
		if have[c.ID] {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return nil, "", errors.New("no hero class has a leveling table in this build")
	}
	def := cat.DefaultClass
	if !have[def] {
		def = out[0].ID
	}
	return out, def, nil
}

// planClassIDs lists the classes named by build-*.json headers; a table without a class key is the Sorceress's (as in
// cmd/d2dsetup/wizardclass.go).
func planClassIDs(plan fs.FS) (map[string]bool, error) {
	ents, err := fs.ReadDir(plan, ".")
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	for _, e := range ents {
		n := e.Name()
		if !strings.HasPrefix(n, "build-") || !strings.HasSuffix(n, ".json") {
			continue
		}
		raw, err := fs.ReadFile(plan, n)
		if err != nil {
			return nil, err
		}
		var h struct {
			Class string `json:"class"`
		}
		if err := json.Unmarshal(raw, &h); err != nil {
			return nil, fmt.Errorf("plan table %s: %w", n, err)
		}
		c := strings.ToLower(h.Class)
		if c == "" {
			c = "sorceress"
		}
		have[c] = true
	}
	return have, nil
}

// macOS has no standard install of 1.14d: the user brings a copied folder or a Wine wrapper's prefix (S, U: no Mac
// checked). Desktop, Documents and Downloads are not probed on purpose: reading them raises a privacy prompt before the
// user chose anything (docs/standalone-macos.md).
var (
	darwinInstallDirs = []string{"/Applications/Diablo II", "/Applications/Games/Diablo II"}
	darwinHomeDirs    = [][]string{{"Applications", "Diablo II"}, {"Games", "Diablo II"}, {"Diablo II"}}
)

// darwinGlobDirs are patterns (a bottle or a mounted drive has a variable name); matches that exist are candidates.
func darwinGlobDirs(home string) []string {
	g := []string{"/Volumes/*/Diablo II"}
	if home != "" {
		for _, bottles := range []string{
			"Library/Containers/com.isaacmarovitz.Whisky/Bottles", // Whisky
			"Library/Application Support/CrossOver/Bottles",       // CrossOver
		} {
			for _, pf := range []string{"Program Files (x86)", "Program Files"} {
				g = append(g, filepath.Join(home, bottles, "*", "drive_c", pf, "Diablo II"))
			}
		}
	}
	return g
}

// CandidateDirs are the places a classic Diablo II install usually is (S: the installer's default folders and the
// usual Wine and Lutris prefixes; U: not checked on a clean machine of each kind). Only existing folders are used.
func CandidateDirs(goos, home string) []string {
	var c []string
	add := func(p ...string) { c = append(c, filepath.Join(p...)) }
	switch goos {
	case "windows":
		for _, b := range []string{`C:\Program Files (x86)`, `C:\Program Files`, `C:\Games`, `D:\Games`} {
			c = append(c, b+`\Diablo II`)
		}
	case "darwin":
		c = append(c, darwinInstallDirs...)
		if home != "" {
			for _, p := range darwinHomeDirs {
				add(append([]string{home}, p...)...)
			}
		}
		for _, g := range darwinGlobDirs(home) {
			m, _ := filepath.Glob(g)
			c = append(c, m...)
		}
	default:
		if home != "" {
			for _, b := range []string{".wine", "Games/diablo-ii", "Games/diablo2", ".local/share/lutris/runners/wine/default"} {
				for _, p := range []string{"Program Files (x86)", "Program Files"} {
					add(home, b, "drive_c", p, "Diablo II")
				}
			}
			add(home, "Games", "Diablo II")
			add(home, "Diablo II")
			add(home, "diablo2")
		}
		c = append(c, "/opt/Diablo II", "/usr/share/Diablo II")
	}
	return c
}

// ExtractZip unpacks zipPath into dest (new folder). It refuses names that leave dest, skips links, and stops at
// maxBytes of real output (a zip bomb). On any error dest is removed again.
func ExtractZip(zipPath, dest string, maxBytes int64) (err error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("%s is not a readable zip file (%v)", filepath.Base(zipPath), err)
	}
	defer zr.Close()
	if err := os.Mkdir(dest, 0o700); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dest)
		}
	}()
	var total int64
	for _, f := range zr.File {
		name := path.Clean(strings.ReplaceAll(f.Name, "\\", "/"))
		if name == "." || path.IsAbs(name) || name == ".." || strings.HasPrefix(name, "../") {
			return fmt.Errorf("the zip holds an unsafe path %q", f.Name)
		}
		target := filepath.Join(dest, filepath.FromSlash(name))
		switch {
		case f.FileInfo().IsDir():
			if err := os.MkdirAll(target, 0o700); err != nil {
				return err
			}
		case f.Mode().IsRegular():
			if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
				return err
			}
			rc, err := f.Open()
			if err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
			if err != nil {
				rc.Close()
				return err
			}
			n, err := io.Copy(out, io.LimitReader(rc, maxBytes-total+1))
			rc.Close()
			if cerr := out.Close(); err == nil {
				err = cerr
			}
			if err != nil {
				return err
			}
			if total += n; total > maxBytes {
				return fmt.Errorf("the zip is larger than %d GB when unpacked; this is not a Diablo II install", maxBytes>>30)
			}
		}
	}
	return nil
}

// MaxZipBytes bounds an unpacked game zip (a full install with the CD music is about 3 GB).
const MaxZipBytes = 8 << 30

// Wizard asks the questions. All machine access is a field so tests run it on fakes.
// expandHome turns a leading ~ or ~/ (also ~\ on Windows) into the home folder; ~user and a ~ inside the path stay as typed.
func (w *Wizard) expandHome(in string) string {
	if in != "~" && !strings.HasPrefix(in, "~/") && !strings.HasPrefix(in, `~\`) {
		return in
	}
	home := w.Home
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	if home == "" {
		return in
	}
	return filepath.Join(home, filepath.FromSlash(strings.ReplaceAll(in[1:], `\`, "/")))
}

type Wizard struct {
	In         *bufio.Reader
	Out        io.Writer
	Data       string                 // the bundle's data folder
	Home       string                 // the user's home folder, for a typed ~ (empty: os.UserHomeDir)
	Candidates []string               // CandidateDirs
	Open       func(dir string) fs.FS // os.DirFS
	IsDir      func(string) bool      // is this an existing folder
	IsFile     func(string) bool      // is this an existing file
	Tables     Tables                 // game file rules
	Classes    []Class                // from LoadClasses
	DefaultCls string                 // class id
	SaveDirs   []string               // engine save folders outside Data (enginesave.EngineDirs)
	OfferPatch bool                   // --offer-patch: a wrong_version folder may be offered the vendor patch
	Patch      PatchSource            // where the patch is
	Download   func(context.Context, PatchSource, string) (string, error)
	Unzip      func(zipPath, dest string) error
}

const maxTries = 3

func (w *Wizard) say(f string, a ...any) { fmt.Fprintf(w.Out, f+"\n", a...) }

func (w *Wizard) ask(q string) (string, error) {
	fmt.Fprint(w.Out, q+" ")
	line, err := w.In.ReadString('\n')
	if err != nil && line == "" {
		return "", errors.New("the input ended before the setup was finished; run the setup again")
	}
	return strings.TrimSpace(line), nil
}

// Run walks the questions and returns the settings to remember. Choices already in set are offered as the default,
// so "change game folder later" is just running the wizard again (--setup).
func (w *Wizard) Run(ctx context.Context, set Settings) (Settings, error) {
	w.preamble()
	set, err := w.hero(ctx, set)
	if err != nil {
		return set, err
	}
	return set, nil
}

// preamble says what the setup is before the first question (the review's I3: the first words were an error-like line).
func (w *Wizard) preamble() {
	w.say("d.idle plays classic Diablo II (1.14d) for you while you watch from a browser, and you can step in when you like.")
	w.say("Setup asks three short questions: where your game files are, a name for your hero, and its class. The dashboard opens on this computer only (change that later with --access).")
	w.say("Your game folder is only read, never changed. Your hero's saves and d.idle's own files stay in this program's data folder: %s", w.Data)
	w.say("Nothing is uploaded; this program makes no internet call unless you turn on update checks or ask for the patch download.")
	w.say("You need your own copy of classic Diablo II: Lord of Destruction (not Diablo II: Resurrected).")
	w.say("")
}

// ParseClass reads the --class flag: a class name (any case) or a d2d class number. The number stays accepted for scripts.
func ParseClass(v string) (int, error) {
	if n, err := strconv.Atoi(v); err == nil {
		if n < 0 {
			return 0, fmt.Errorf("--class %q: a class number is 0 or more; use a class name such as Sorceress", v)
		}
		return n, nil
	}
	cls, _, err := LoadClasses(plandata.FS)
	if err != nil {
		return 0, err
	}
	names := make([]string, len(cls))
	for i, c := range cls {
		names[i] = c.Name
		if strings.EqualFold(v, c.Name) || strings.EqualFold(v, c.ID) {
			return c.D2DIndex, nil
		}
	}
	return 0, fmt.Errorf("--class %q is not a class this build can play; use one of: %s", v, strings.Join(names, ", "))
}

func (w *Wizard) hero(ctx context.Context, set Settings) (Settings, error) {
	game, err := w.chooseGame(ctx, set.Game)
	if err != nil {
		return set, err
	}
	set.Game = game
	saved := func(name string) bool {
		return name != "" && (HasSave(os.DirFS(w.Data), name))
	}
	if ValidName(set.Name) == nil && saved(set.Name) {
		w.say("Hero %s has a saved game and will be loaded.", set.Name)
		return set, nil
	}
	if set.Name, err = w.chooseName(set.Name); err != nil {
		return set, err
	}
	if saved(set.Name) {
		w.say("Hero %s has a saved game and will be loaded.", set.Name)
		return set, nil
	}
	cls, err := w.chooseClass(set.Class)
	if err != nil {
		return set, err
	}
	set.Class = &cls
	return set, nil
}

func (w *Wizard) report(dir string) GameReport { return CheckGame(w.Open(dir), w.Tables) }

func (w *Wizard) chooseGame(ctx context.Context, current string) (string, error) {
	if current != "" && w.IsDir(current) {
		if r := w.report(current); r.Launchable(false) {
			w.say("Your game folder is %s. It is fine: %s", current, r.Summary)
			a, err := w.ask("Keep it? [Y/n]")
			if err != nil {
				return "", err
			}
			if a == "" || strings.EqualFold(a, "y") || strings.EqualFold(a, "yes") {
				return current, nil
			}
		}
	}
	found := w.detect()
	for try := 0; try < maxTries; try++ {
		if len(found) > 0 {
			w.say("Found on this computer:")
			for i, f := range found {
				w.say("  %d) %s: %s", i+1, f.dir, f.rep.Summary)
			}
		} else {
			w.say("No Diablo II install was found in the usual places.")
		}
		a, err := w.ask("Type a number, or the path of your classic Diablo II 1.14d folder or a .zip of it:")
		if err != nil {
			return "", err
		}
		dir := strings.Trim(a, `"'`)
		if n, e := strconv.Atoi(a); e == nil && n >= 1 && n <= len(found) {
			dir = found[n-1].dir
		}
		if dir == "" {
			w.say("Nothing was entered.")
			continue
		}
		typed := dir
		dir = w.expandHome(dir)
		if !w.IsDir(dir) && w.IsFile(dir) && strings.EqualFold(filepath.Ext(dir), ".zip") {
			into, err := w.unpack(dir)
			if err != nil {
				w.say("%v", err)
				continue
			}
			dir = into
		}
		if !w.IsDir(dir) {
			w.say("%s is not a folder or a .zip file on this computer.", typed)
			continue
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return "", err
		}
		r := w.report(abs)
		w.say("Game folder: %s", r.Summary)
		if r.Launchable(false) {
			return abs, nil
		}
		w.say("%s", r.Fix)
		if r.Verdict == VerdictWrongVersion && w.OfferPatch && w.offerPatch(ctx) {
			// The installer is the patch layer now, so the folder's own Patch_D2.mpq no longer decides (patchuse.go).
			w.say("The folder is accepted with the downloaded patch.")
			return abs, nil
		}
	}
	return "", errors.New("no usable game folder was chosen; run the setup again with the folder of your classic Diablo II 1.14d install")
}

type found struct {
	dir string
	rep GameReport
}

// detect lists the existing candidate folders that look like an install (a folder with none of the files is not
// listed, so the list never fills with empty folders).
func (w *Wizard) detect() []found {
	var out []found
	seen := map[string]bool{}
	for _, c := range w.Candidates {
		if seen[c] || !w.IsDir(c) {
			continue
		}
		seen[c] = true
		r := w.report(c)
		if r.Verdict == VerdictNoFolder {
			continue
		}
		out = append(out, found{c, r})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].rep.Launchable(false) && !out[j].rep.Launchable(false) })
	return out
}

func (w *Wizard) unpack(zipPath string) (string, error) {
	var dest string
	for i := 1; ; i++ {
		dest = filepath.Join(w.Data, "game")
		if i > 1 {
			dest += "-" + strconv.Itoa(i)
		}
		if _, err := os.Lstat(dest); os.IsNotExist(err) {
			break
		}
	}
	w.say("Unpacking %s into %s (your zip is not changed)...", filepath.Base(zipPath), dest)
	if err := w.Unzip(zipPath, dest); err != nil {
		return "", err
	}
	return dest, nil
}

// offerPatch is the only caller of the download. It needs --offer-patch and the typed word.
func (w *Wizard) offerPatch(ctx context.Context) bool {
	if err := w.Patch.validate(); err != nil {
		w.say("Patch download: %v", err)
		w.say("%s", ManualPatchMessage(DefaultPatchSource, w.Data))
		return false
	}
	w.say("The official patch can be downloaded from the vendor's server (%s). Nothing is sent but the request.", hostOf(w.Patch.URL))
	line, err := w.ask(fmt.Sprintf("Type %q to download it now, or press Enter to skip:", ConfirmWord))
	if !Confirm(line, err) {
		w.say("Skipped; nothing was downloaded.")
		return false
	}
	p, err := w.Download(ctx, w.Patch, PatchDir(w.Data))
	if err != nil {
		w.say("Download failed: %v", err)
		w.say("%s", ManualPatchMessage(w.Patch, w.Data))
		return false
	}
	w.say("Saved %s after checking its fingerprint. Your game folder was not changed; the launcher hands it to the game engine by itself.", p)
	return true
}

func hostOf(u string) string {
	if i := strings.Index(u, "://"); i >= 0 {
		u = u[i+3:]
	}
	if i := strings.IndexByte(u, '/'); i >= 0 {
		u = u[:i]
	}
	return u
}

func (w *Wizard) chooseName(current string) (string, error) {
	for try := 0; try < maxTries; try++ {
		q := "Hero name (2 to 15 letters):"
		if current != "" {
			q = fmt.Sprintf("Hero name (2 to 15 letters, Enter keeps %s):", current)
		}
		a, err := w.ask(q)
		if err != nil {
			return "", err
		}
		if a == "" {
			a = current
		}
		if err := ValidName(a); err != nil {
			w.say("%v", err)
			continue
		}
		return a, nil
	}
	return "", errors.New("no valid hero name was entered; run the setup again")
}

func (w *Wizard) chooseClass(current *int) (int, error) {
	def := -1
	for i, c := range w.Classes {
		if current != nil && c.D2DIndex == *current || current == nil && c.ID == w.DefaultCls {
			def = i
		}
	}
	w.say("Classes (type the name, or the number in this list):")
	for i, c := range w.Classes {
		mark := ""
		if i == def {
			mark = " (default)"
		}
		w.say("  %d) %s%s", i+1, c.Name, mark)
	}
	for try := 0; try < maxTries; try++ {
		a, err := w.ask("Class name or list number:")
		if err != nil {
			return 0, err
		}
		pick := func(c Class) (int, error) {
			w.say("Class: %s", c.Name)
			return c.D2DIndex, nil
		}
		if a == "" && def >= 0 {
			return pick(w.Classes[def])
		}
		for _, c := range w.Classes { // a name wins over a number
			if strings.EqualFold(a, c.Name) || strings.EqualFold(a, c.ID) {
				return pick(c)
			}
		}
		if n, e := strconv.Atoi(a); e == nil && n >= 1 && n <= len(w.Classes) {
			return pick(w.Classes[n-1])
		}
		w.say("%q is not one of the classes above.", a)
	}
	return 0, errors.New("no class was chosen; run the setup again")
}

func newWizard(d deps, data string, t Tables, offer bool) (*Wizard, error) {
	cls, def, err := LoadClasses(plandata.FS)
	if err != nil {
		return nil, err
	}
	return &Wizard{
		In: bufio.NewReader(d.Stdin), Out: d.Stdout, Data: data, Home: d.Home, SaveDirs: d.SaveDirs, Candidates: CandidateDirs(d.GOOS, d.Home),
		Open:   func(dir string) fs.FS { return os.DirFS(dir) },
		IsDir:  func(p string) bool { fi, err := os.Stat(p); return err == nil && fi.IsDir() },
		IsFile: func(p string) bool { fi, err := os.Stat(p); return err == nil && fi.Mode().IsRegular() },
		Tables: t, Classes: cls, DefaultCls: def, OfferPatch: offer, Patch: DefaultPatchSource,
		Download: func(ctx context.Context, s PatchSource, dest string) (string, error) {
			return DownloadPatch(ctx, nil, s, dest)
		},
		Unzip: func(z, dest string) error { return ExtractZip(z, dest, MaxZipBytes) },
	}, nil
}
