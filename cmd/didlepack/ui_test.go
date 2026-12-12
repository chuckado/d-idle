package main

import (
	"archive/tar"
	"compress/gzip"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeApp builds a tiny app tree with the shape that matters: a versioned framework with symlinks.
func fakeApp(t *testing.T) string {
	t.Helper()
	app := filepath.Join(t.TempDir(), "didle_ui.app")
	write(t, app+"/Contents/Info.plist", "plist")
	write(t, app+"/Contents/MacOS/didle_ui", "exe")
	write(t, app+"/Contents/Frameworks/App.framework/Versions/A/App", "aot")
	for _, l := range [][2]string{
		{"A", "Contents/Frameworks/App.framework/Versions/Current"},
		{"Versions/Current/App", "Contents/Frameworks/App.framework/App"},
	} {
		if err := os.Symlink(l[0], filepath.Join(app, l[1])); err != nil {
			t.Skipf("no symlinks here: %v", err)
		}
	}
	return app
}

func tarLinks(t *testing.T, tgz string) map[string]string {
	t.Helper()
	f, err := os.Open(tgz)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(zr)
	got := map[string]string{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return got
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeSymlink {
			got[h.Name] = h.Linkname
		}
	}
}

func TestUIDirKeepsSymlinksInTar(t *testing.T) {
	in := fake(t)
	in.OS, in.UIDir = "darwin", fakeApp(t)
	if err := Assemble(in); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(filepath.Join(in.Out, "bin/didle-ui.app/Contents/Frameworks/App.framework/App")); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the copy lost the symlink: %v %v", fi, err)
	}
	tgz := filepath.Join(t.TempDir(), "a.tar.gz")
	if err := WriteTarGz(in.Out, "didle-0.1.0", tgz); err != nil {
		t.Fatal(err)
	}
	got := tarLinks(t, tgz)
	if got["didle-0.1.0/bin/didle-ui.app/Contents/Frameworks/App.framework/App"] != "Versions/Current/App" || len(got) != 2 {
		t.Errorf("tar symlinks = %v", got)
	}
	if err := WriteZip(in.Out, "didle-0.1.0", filepath.Join(t.TempDir(), "a.zip")); err == nil {
		t.Error("a zip must still refuse symlinks")
	}
}

func TestUIDirRefusals(t *testing.T) {
	for name, tc := range map[string]struct {
		os   string
		link [2]string // extra symlink: target, path inside the app
		want string
	}{
		"linux":          {"linux", [2]string{}, "needs --os darwin"},
		"escape":         {"darwin", [2]string{"../../../../d2d/d2d", "Contents/Frameworks/x"}, "leaves"},
		"absolute":       {"darwin", [2]string{"/etc/passwd", "Contents/x"}, "absolute"},
		"late dot dot":   {"darwin", [2]string{"A/../../../..", "Contents/Frameworks/y"}, ""},
		"not an app dir": {"darwin", [2]string{}, "not an app bundle"},
	} {
		t.Run(name, func(t *testing.T) {
			in := fake(t)
			in.OS, in.UIDir = tc.os, fakeApp(t)
			if name == "not an app dir" {
				in.UIDir = t.TempDir()
			}
			if tc.link[0] != "" {
				if err := os.Symlink(tc.link[0], filepath.Join(in.UIDir, tc.link[1])); err != nil {
					t.Fatal(err)
				}
			}
			err := Assemble(in)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
			if _, e := os.Lstat(in.Out); e == nil {
				t.Error("a refused build must not leave the folder")
			}
		})
	}
}

// A symlink anywhere else in the folder is still not archived.
func TestTarStillRefusesOtherSymlinks(t *testing.T) {
	in := fake(t)
	if err := Assemble(in); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("didle", filepath.Join(in.Out, "bin/link")); err != nil {
		t.Skip(err)
	}
	if err := WriteTarGz(in.Out, "didle-0.1.0", filepath.Join(t.TempDir(), "a.tar.gz")); err == nil {
		t.Error("a symlink outside bin/didle-ui.app must refuse the archive")
	}
}

func script(t *testing.T, name string, args ...string) (string, error) {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	out, err := exec.Command("bash", append([]string{filepath.Join("..", "..", "tools", name)}, args...)...).CombinedOutput()
	return string(out), err
}

func stampOf(t *testing.T, app string) string {
	t.Helper()
	if out, err := script(t, "macsign.sh", "--stamp-ui", "--version", "0.1.0", "--commit", "abc", "--date", "2026-12-11T00:00:00Z", app); err != nil {
		t.Fatalf("stamp: %v\n%s", err, out)
	}
	b, err := os.ReadFile(filepath.Join(app, "Contents/Resources/BUILD"))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "stamp=sha256:") {
			return l
		}
	}
	t.Fatalf("no stamp in %q", b)
	return ""
}

// The BUILD stamp moves with every UI file and with nothing else: restamping, a signature folder and the BUILD file
// itself do not change it; a one-byte change, a new file, a changed link target or a changed mode does.
func TestUIStamp(t *testing.T) {
	app := fakeApp(t)
	base := stampOf(t, app)
	b, _ := os.ReadFile(filepath.Join(app, "Contents/Resources/BUILD"))
	for _, want := range []string{"didle-ui BUILD\n", "version=0.1.0\n", "commit=abc\n", "date=2026-12-11T00:00:00Z\n"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("BUILD lacks %q: %q", want, b)
		}
	}
	if again := stampOf(t, app); again != base {
		t.Errorf("restamp changed the stamp: %s vs %s", again, base)
	}
	write(t, app+"/Contents/_CodeSignature/CodeResources", "sig")
	if s := stampOf(t, app); s != base {
		t.Errorf("a signature folder changed the stamp")
	}
	mutations := map[string]func(){
		"file content": func() { write(t, app+"/Contents/MacOS/didle_ui", "exe2") },
		"new file":     func() { write(t, app+"/Contents/Resources/new.txt", "x") },
		"link target": func() {
			p := app + "/Contents/Frameworks/App.framework/Versions/Current"
			os.Remove(p)
			os.Symlink("B", p)
		},
		"mode": func() { os.Chmod(app+"/Contents/MacOS/didle_ui", 0o700) },
	}
	last := base
	for _, name := range []string{"file content", "new file", "link target", "mode"} {
		mutations[name]()
		s := stampOf(t, app)
		if s == last {
			t.Errorf("%s did not change the stamp", name)
		}
		last = s
	}
}

// Default behaviour of tools/macapp.sh is unchanged: the plan carries no UI step unless --ui-app is given.
func TestMacappUIIsOptional(t *testing.T) {
	// macapp.sh refuses --adhoc-test when CI or GITHUB_ACTIONS is set (the guard is right); this test is a local mechanics test.
	t.Setenv("CI", "")
	t.Setenv("GITHUB_ACTIONS", "")
	d := t.TempDir()
	write(t, d+"/b/VERSION", "bundle 0.1.0\n")
	write(t, d+"/launcher", "x")
	write(t, d+"/menubar", "x")
	ui := fakeApp(t)
	args := []string{"--dry-run", "--adhoc-test", "--launcher", d + "/launcher", "--menubar", d + "/menubar", "--out", d + "/out"}
	plain, err := script(t, "macapp.sh", append(args, d+"/b")...)
	if err != nil {
		t.Fatalf("%v\n%s", err, plain)
	}
	if strings.Contains(plain, "didle-ui") || strings.Contains(plain, "stamp-ui") {
		t.Errorf("the default plan mentions the UI app:\n%s", plain)
	}
	with, err := script(t, "macapp.sh", append(args, "--ui-app", ui, d+"/b")...)
	if err != nil {
		t.Fatalf("%v\n%s", err, with)
	}
	i, j, k := strings.Index(with, "--stamp-ui"), strings.Index(with, "bin/didle-ui.app"), strings.Index(with, "macsign.sh --adhoc-test --sign-only")
	if i < 0 || j < i || k < j {
		t.Errorf("want stamp, then place in the bundle, then sign:\n%s", with)
	}
	if out, err := script(t, "macapp.sh", append(args, "--ui-app", ui, "--build-ui", d+"/b")...); err == nil {
		t.Errorf("--ui-app with --build-ui must be refused:\n%s", out)
	}
}
