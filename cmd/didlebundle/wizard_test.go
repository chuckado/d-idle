package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"d2lod-bot/internal/plandata"
)

func writeGame(t *testing.T, dir, patchBody string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for n, b := range map[string]string{"d2data.mpq": "data-data", "Patch_D2.mpq": patchBody} {
		if err := os.WriteFile(filepath.Join(dir, n), append([]byte("MPQ\x1a"), b...), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

type wizRig struct {
	w         *Wizard
	out       *bytes.Buffer
	data      string
	downloads []PatchSource
}

func newWiz(t *testing.T, input string, cands ...string) *wizRig {
	t.Helper()
	cls, def, err := LoadClasses(plandata.FS)
	if err != nil {
		t.Fatal(err)
	}
	r := &wizRig{out: &bytes.Buffer{}, data: t.TempDir()}
	r.w = &Wizard{
		In: bufio.NewReader(strings.NewReader(input)), Out: r.out, Data: r.data, Candidates: cands,
		Open:   func(d string) fs.FS { return os.DirFS(d) },
		IsDir:  func(p string) bool { fi, err := os.Stat(p); return err == nil && fi.IsDir() },
		IsFile: func(p string) bool { fi, err := os.Stat(p); return err == nil && fi.Mode().IsRegular() },
		Tables: tinyTables("patch-114d"), Classes: cls, DefaultCls: def,
		Download: func(_ context.Context, s PatchSource, dest string) (string, error) {
			r.downloads = append(r.downloads, s)
			return filepath.Join(dest, s.Name), nil
		},
		Unzip: func(z, d string) error { return ExtractZip(z, d, 1<<20) },
	}
	return r
}

func TestWizardDetectsAndAsks(t *testing.T) {
	d := t.TempDir()
	good, empty := filepath.Join(d, "Diablo II"), filepath.Join(d, "empty")
	writeGame(t, good, "patch-114d")
	os.MkdirAll(empty, 0o755)
	r := newWiz(t, "1\nx\nZapp\nsorceress\n", filepath.Join(d, "nope"), empty, good)
	set, err := r.w.Run(context.Background(), Settings{})
	if err != nil {
		t.Fatal(err)
	}
	if set.Game != good || set.Name != "Zapp" || set.Class == nil || *set.Class != 4 {
		t.Fatalf("set %+v", set)
	}
	out := r.out.String()
	if !strings.Contains(out, "Found on this computer") || strings.Contains(out, "nope") {
		t.Errorf("detection list wrong:\n%s", out)
	}
	if strings.Index(out, good) > strings.Index(out, empty) {
		t.Errorf("the working install must be listed first:\n%s", out)
	}
	if !strings.Contains(out, "is not allowed") { // the bad name "x" was explained, not accepted
		t.Errorf("no name verdict:\n%s", out)
	}
	if _, err := set.Validate(); err != nil {
		t.Errorf("the wizard produced settings that do not validate: %v", err)
	}
}

func makeZip(t *testing.T, file string, files map[string]string) {
	t.Helper()
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for n, b := range files {
		w, _ := zw.Create(n)
		w.Write([]byte(b))
	}
	zw.Close()
	f.Close()
}

func TestWizardAcceptsZip(t *testing.T) {
	d := t.TempDir()
	z := filepath.Join(d, "my install.zip")
	makeZip(t, z, map[string]string{"Diablo II/d2data.mpq": "MPQ\x1adata-data", "Diablo II/Patch_D2.mpq": "MPQ\x1apatch-114d"})
	before, _ := os.ReadFile(z)
	r := newWiz(t, z+"\nHero\npaladin\n")
	set, err := r.w.Run(context.Background(), Settings{})
	if err != nil {
		t.Fatalf("%v\n%s", err, r.out)
	}
	if set.Game != filepath.Join(r.data, "game") || set.Class == nil || *set.Class != 2 {
		t.Fatalf("set %+v", set)
	}
	if rep := CheckGame(os.DirFS(set.Game), r.w.Tables); rep.Verdict != VerdictOK || rep.Sub != "Diablo II" {
		t.Errorf("unpacked folder: %+v", rep)
	}
	if after, _ := os.ReadFile(z); !bytes.Equal(before, after) {
		t.Error("the zip was changed")
	}
}

func TestExtractZipRefusals(t *testing.T) {
	d := t.TempDir()
	evil := filepath.Join(d, "evil.zip")
	makeZip(t, evil, map[string]string{"ok.txt": "x", "../escape.txt": "pwn"})
	if err := ExtractZip(evil, filepath.Join(d, "out1"), 1<<20); err == nil || !strings.Contains(err.Error(), "unsafe") {
		t.Errorf("zip slip: %v", err)
	}
	if _, err := os.Stat(filepath.Join(d, "escape.txt")); err == nil {
		t.Error("a file escaped the target folder")
	}
	if _, err := os.Stat(filepath.Join(d, "out1")); err == nil {
		t.Error("half-unpacked folder left behind")
	}
	big := filepath.Join(d, "big.zip")
	makeZip(t, big, map[string]string{"a": strings.Repeat("a", 5000)})
	if err := ExtractZip(big, filepath.Join(d, "out2"), 1000); err == nil || !strings.Contains(err.Error(), "larger") {
		t.Errorf("size cap: %v", err)
	}
	if err := ExtractZip(filepath.Join(d, "missing.zip"), filepath.Join(d, "out3"), 1000); err == nil {
		t.Error("missing zip accepted")
	}
}

func TestWizardWrongVersionNeverDownloadsByDefault(t *testing.T) {
	d := t.TempDir()
	other := filepath.Join(d, "other")
	writeGame(t, other, "patch-other")
	r := newWiz(t, other+"\n"+other+"\n"+other+"\n")
	if _, err := r.w.Run(context.Background(), Settings{}); err == nil {
		t.Fatal("a wrong_version folder was accepted")
	}
	if len(r.downloads) != 0 {
		t.Fatal("a download started without --offer-patch")
	}
	if !strings.Contains(r.out.String(), "not the 1.14d") && !strings.Contains(r.out.String(), "Patch_D2") {
		t.Errorf("no sentence about the version:\n%s", r.out)
	}
}

func TestWizardOfferPatch(t *testing.T) {
	d := t.TempDir()
	other := filepath.Join(d, "other")
	writeGame(t, other, "patch-other")
	src := PatchSource{URL: "https://patch.example.invalid/p.exe", SHA256: strings.Repeat("a", 64), Name: "p.exe"}

	// typed word: one download, into <data>/patch, then the folder is accepted (the installer is the patch layer)
	r := newWiz(t, other+"\ndownload\nZapp\nsorceress\n")
	r.w.OfferPatch, r.w.Patch = true, src
	set, err := r.w.Run(context.Background(), Settings{})
	if err != nil || set.Game != other {
		t.Fatalf("folder after download: %+v %v\n%s", set, err, r.out)
	}
	if len(r.downloads) != 1 || r.downloads[0] != src {
		t.Fatalf("downloads %v", r.downloads)
	}
	if !strings.Contains(r.out.String(), "Your game folder was not changed") {
		t.Errorf("output:\n%s", r.out)
	}

	// Enter skips
	r = newWiz(t, other+"\n\n\n\n\n\n")
	r.w.OfferPatch, r.w.Patch = true, src
	r.w.Run(context.Background(), Settings{})
	if len(r.downloads) != 0 || !strings.Contains(r.out.String(), "nothing was downloaded") {
		t.Errorf("skip: %v\n%s", r.downloads, r.out)
	}

	// no source configured: a sentence, no download
	r = newWiz(t, other+"\n\n\n")
	r.w.OfferPatch = true
	r.w.Run(context.Background(), Settings{})
	if len(r.downloads) != 0 || !strings.Contains(r.out.String(), "no vendor address") {
		t.Errorf("unset: %v\n%s", r.downloads, r.out)
	}
}

func TestWizardRemembersAndSkipsSavedHero(t *testing.T) {
	d := t.TempDir()
	good := filepath.Join(d, "g")
	writeGame(t, good, "patch-114d")
	r := newWiz(t, "\n")
	save := filepath.Join(r.data, "save")
	os.MkdirAll(save, 0o755)
	os.WriteFile(filepath.Join(save, "Zapp.d2s"), []byte("x"), 0o644)
	c := 4
	in := Settings{Game: good, Name: "Zapp", Class: &c}
	set, err := r.w.Run(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(set, in) {
		t.Errorf("set %+v, want %+v", set, in)
	}
	if o := r.out.String(); !strings.Contains(o, "saved game") || strings.Contains(o, "Classes:") {
		t.Errorf("a saved hero must not be asked for a class:\n%s", o)
	}
}

func TestWizardInputEnds(t *testing.T) {
	r := newWiz(t, "")
	if _, err := r.w.Run(context.Background(), Settings{}); err == nil || !strings.Contains(err.Error(), "input ended") {
		t.Fatalf("%v", err)
	}
}

func TestClasses(t *testing.T) {
	cls, def, err := LoadClasses(plandata.FS)
	if err != nil || len(cls) == 0 || def == "" {
		t.Fatalf("%v %v %q", cls, err, def)
	}
	// a plan folder with only an Amazon table offers only the Amazon; none is an error that says so
	one := fstest.MapFS{"build-x.json": {Data: []byte(`{"class":"Amazon"}`)}}
	cls, def, err = LoadClasses(one)
	if err != nil || len(cls) != 1 || cls[0].ID != "amazon" || def != "amazon" {
		t.Fatalf("%v %q %v", cls, def, err)
	}
	if _, _, err := LoadClasses(fstest.MapFS{}); err == nil {
		t.Error("no tables, no error")
	}
}

func TestClassesMatchSetup(t *testing.T) {
	raw := readRepoFile(t, "../d2dsetup/tables.json")
	var setup, mine struct {
		Classes      []Class `json:"classes"`
		DefaultClass string  `json:"default_class"`
	}
	if err := json.Unmarshal(raw, &setup); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(classesJSON, &mine); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(setup, mine) {
		t.Fatalf("classes.json differs from cmd/d2dsetup/tables.json:\n%+v\n%+v", mine, setup)
	}
}

func TestCandidateDirs(t *testing.T) {
	if got := CandidateDirs("linux", ""); len(got) == 0 {
		t.Error("no candidates without a home")
	}
	hm := t.TempDir()
	l := CandidateDirs("linux", hm)
	found := false
	for _, c := range l {
		if strings.HasPrefix(c, filepath.Join(hm, ".wine", "drive_c", "Program Files (x86)")) {
			found = true
		}
	}
	if !found {
		t.Errorf("no wine prefix candidate: %v", l)
	}
	if w := CandidateDirs("windows", ""); !strings.Contains(strings.Join(w, "|"), `Program Files (x86)\Diablo II`) {
		t.Errorf("windows: %v", w)
	}
	if m := CandidateDirs("darwin", hm); m[0] != "/Applications/Diablo II" {
		t.Errorf("darwin: %v", m)
	}
}

func TestRunFirstRunWizard(t *testing.T) {
	d, fr, out, errb, game := setupMachine(t)
	d.Interactive = true
	d.GOOS, d.Home = "linux", t.TempDir()
	d.Stdin = strings.NewReader(game + "\nZapp\nsorceress\n")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() { done <- run(ctx, nil, d) }()
	waitFor(t, func() bool { return strings.HasSuffix(fr.events(), "start d2bot") })
	cancel()
	if rc := <-done; rc != exitOK {
		t.Fatalf("rc %d: %s\n%s", rc, errb, out)
	}
	// remembered: the second start asks nothing and has no terminal
	d.Interactive, d.Stdin = false, nil
	if rc := run(context.Background(), []string{"--dry-run"}, d); rc != exitOK {
		t.Fatalf("second start rc %d: %s", rc, errb)
	}
	set, _ := LoadSettings(filepath.Join(filepath.Dir(d.Exe), "data", "didle.json"))
	if set.Game != game || set.Name != "Zapp" || set.Class == nil || *set.Class != 4 {
		t.Errorf("remembered %+v", set)
	}
}

func TestRunNoTerminalNoWizard(t *testing.T) {
	d, _, _, errb, _ := setupMachine(t)
	d.Stdin = strings.NewReader("anything\n") // not a terminal: Interactive stays false
	if rc := run(context.Background(), []string{"--dry-run"}, d); rc != exitSetup || !strings.Contains(errb.String(), "missing: the game folder") {
		t.Errorf("rc %d: %s", rc, errb)
	}
}

func TestWithLibPath(t *testing.T) {
	lib := t.TempDir()
	p := Plan{Bot: Cmd{Env: []string{"A=1", "LD_LIBRARY_PATH=/usr/x"}}}
	withLibPath(&p, lib, "linux")
	if got := strings.Join(p.Bot.Env, ";"); got != "A=1;LD_LIBRARY_PATH="+lib+":/usr/x" {
		t.Errorf("env %s", got)
	}
	w := Plan{Bot: Cmd{Env: []string{"A=1", "Path=C:\\Windows"}}} // Windows spells it Path
	withLibPath(&w, lib, "windows")
	if got := strings.Join(w.Bot.Env, "|"); got != "A=1|PATH="+lib+";C:\\Windows" {
		t.Errorf("windows env %s", got)
	}
	q := Plan{Bot: Cmd{Env: []string{"A=1"}}}
	withLibPath(&q, filepath.Join(lib, "missing"), "linux")
	if len(q.Bot.Env) != 1 {
		t.Errorf("a missing lib folder changed the env: %v", q.Bot.Env)
	}
}

func TestParseClass(t *testing.T) {
	for in, want := range map[string]int{"Sorceress": 4, "paladin": 2, "4": 4, "AMAZON": 3} {
		if got, err := ParseClass(in); err != nil || got != want {
			t.Errorf("ParseClass(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	if _, err := ParseClass("wizard"); err == nil || !strings.Contains(err.Error(), "Sorceress") {
		t.Errorf("unknown class error should list the names: %v", err)
	}
	if _, err := ParseClass("-1"); err == nil {
		t.Error("a negative class number must be refused")
	}
}

func TestWizardSaysWhatItIsAndHidesEngineWords(t *testing.T) {
	d := t.TempDir()
	good := filepath.Join(d, "Diablo II")
	writeGame(t, good, "patch-114d")
	r := newWiz(t, "1\nZapp\nPaladin\n\n", good)
	set, err := r.w.Run(context.Background(), Settings{})
	if err != nil {
		t.Fatal(err)
	}
	if set.Class == nil || *set.Class != 2 {
		t.Fatalf("the class name Paladin should be remembered as its index: %+v", set.Class)
	}
	out := r.out.String()
	for _, want := range []string{"d.idle plays classic Diablo II", "only read, never changed", "Nothing is uploaded", "your own copy", "1) Sorceress"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	if strings.Index(out, "d.idle plays") > strings.Index(out, "Found on this computer") {
		t.Error("the preamble must come before the first question")
	}
	for _, bad := range []string{"d2d class index", "d2d"} {
		if strings.Contains(out, bad) {
			t.Errorf("engine wording %q shown to the player:\n%s", bad, out)
		}
	}
}

func TestHeadlineIsPlainForAnEmptyFolder(t *testing.T) {
	r := CheckGame(fstest.MapFS{}, tinyTables("x"))
	if h := r.Headline(); strings.Contains(h, "resurrected") || h == "" {
		t.Errorf("headline %q", h)
	}
}

func TestWizardTerminalExpandsHome(t *testing.T) {
	home := t.TempDir()
	good := filepath.Join(home, "Games", "x", "Program Files (x86)", "Diablo II")
	writeGame(t, good, "patch-114d")
	r := newWiz(t, "~/missing\n~/Games/x/Program Files (x86)/Diablo II\nZapp\nsorceress\n")
	r.w.Home = home
	set, err := r.w.Run(context.Background(), Settings{})
	if err != nil {
		t.Fatal(err)
	}
	if set.Game != good {
		t.Errorf("game %q, want %q", set.Game, good)
	}
	if !strings.Contains(r.out.String(), "~/missing is not a folder") {
		t.Errorf("the message must name what was typed:\n%s", r.out)
	}
}
