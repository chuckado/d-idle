package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func write(t *testing.T, p, s string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), mode); err != nil {
		t.Fatal(err)
	}
	os.Chmod(p, mode)
}

// bundle builds a complete fake bundle folder of the given version.
func bundle(t *testing.T, dir, ver, tag string) {
	t.Helper()
	write(t, filepath.Join(dir, "VERSION"), ver+"\nd2d-commit x\n", 0o644)
	write(t, filepath.Join(dir, "didle"), "didle "+tag, 0o755)
	write(t, filepath.Join(dir, "bin/d2bot"), "bot "+tag, 0o755)
	write(t, filepath.Join(dir, "bin/d2dview"), "tap "+tag, 0o755)
	write(t, filepath.Join(dir, "d2d/d2d"), "d2d "+tag, 0o755)
	write(t, filepath.Join(dir, "d2d/lib/libx.0.dylib"), "lib "+tag, 0o755)
	if err := os.Symlink("libx.0.dylib", filepath.Join(dir, "d2d/lib/libx.dylib")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "licenses/L.txt"), "gpl", 0o644)
}

func newInst(t *testing.T, appVer string) *Installer {
	t.Helper()
	root := t.TempDir()
	src := filepath.Join(root, "App/Contents/Resources/bundle")
	bundle(t, src, appVer, "app-"+appVer)
	return &Installer{Src: src, Work: filepath.Join(root, "support/bundle")}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestFirstInstall(t *testing.T) {
	old := syscall.Umask(0o077) // a strict umask must not strip the execute bits
	defer syscall.Umask(old)
	in := newInst(t, "0.1.5")
	o, err := in.Ensure()
	if err != nil || o != Installed {
		t.Fatalf("got %v %v", o, err)
	}
	for _, rel := range []string{"didle", "bin/d2bot", "bin/d2dview", "d2d/d2d", "d2d/lib/libx.0.dylib"} {
		fi, err := os.Stat(filepath.Join(in.Work, rel))
		if err != nil || fi.Mode().Perm()&0o111 == 0 {
			t.Errorf("%s: %v %v", rel, fi, err)
		}
	}
	if l, err := os.Readlink(filepath.Join(in.Work, "d2d/lib/libx.dylib")); err != nil || l != "libx.0.dylib" {
		t.Errorf("symlink not kept: %q %v", l, err)
	}
	if _, err := os.Stat(in.Work + ".new"); err == nil {
		t.Error("staging folder left behind")
	}
	if o, err := in.Ensure(); err != nil || o != Current {
		t.Errorf("second start: %v %v", o, err)
	}
}

func TestRefreshKeepsData(t *testing.T) {
	in := newInst(t, "0.1.5")
	bundle(t, in.Work, "0.1.4", "old")
	write(t, filepath.Join(in.Work, "data/didle.json"), `{"hero":"x"}`, 0o600)
	write(t, filepath.Join(in.Work, "data/save/Hero.d2s"), "SAVE", 0o600)
	write(t, filepath.Join(in.Work, "data/update/state.json"), `{"seq":5,"version":"0.1.4"}`, 0o600)
	o, err := in.Ensure()
	if err != nil || o != Refreshed {
		t.Fatalf("got %v %v", o, err)
	}
	if got := read(t, filepath.Join(in.Work, "didle")); got != "didle app-0.1.5" {
		t.Errorf("didle not refreshed: %q", got)
	}
	if got := read(t, filepath.Join(in.Work, "data/save/Hero.d2s")); got != "SAVE" {
		t.Errorf("data lost: %q", got)
	}
	read(t, filepath.Join(in.Work, "data/update/state.json"))
	if _, err := os.Stat(in.Work + ".old"); err == nil {
		t.Error("old copy left behind")
	}
}

func stamp(t *testing.T, dir, b string) {
	t.Helper()
	if b != "" {
		write(t, filepath.Join(dir, "BUILD"), b+"\n", 0o644)
	}
}

func TestSameVersionBuildStamp(t *testing.T) {
	cases := []struct {
		name        string
		src, work   string
		want        Outcome
		wantRefresh bool
	}{
		{"different BUILD refreshes", "b2", "b1", Refreshed, true},
		{"equal BUILD stays", "b1", "b1", Current, false},
		{"copy without BUILD refreshes", "b2", "", Refreshed, true},
		{"app without BUILD stays", "", "b1", Current, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := newInst(t, "0.1.4")
			stamp(t, in.Src, c.src)
			bundle(t, in.Work, "0.1.4", "old")
			stamp(t, in.Work, c.work)
			write(t, filepath.Join(in.Work, "data/save/Hero.d2s"), "SAVE", 0o600)
			o, err := in.Ensure()
			if err != nil || o != c.want {
				t.Fatalf("got %v %v", o, err)
			}
			got := read(t, filepath.Join(in.Work, "didle"))
			if c.wantRefresh != (got == "didle app-0.1.4") {
				t.Errorf("didle %q", got)
			}
			if read(t, filepath.Join(in.Work, "data/save/Hero.d2s")) != "SAVE" {
				t.Error("data lost")
			}
			if c.wantRefresh && read(t, filepath.Join(in.Work+".prev", "didle")) != "didle old" {
				t.Error("previous copy not kept")
			}
		})
	}
}

func TestSameVersionBuildBusyAndFloor(t *testing.T) {
	in := newInst(t, "0.1.4")
	stamp(t, in.Src, "b2")
	bundle(t, in.Work, "0.1.4", "old")
	stamp(t, in.Work, "b1")
	in.Running = func(string) bool { return true }
	if o, err := in.Ensure(); err != nil || o != Busy {
		t.Fatalf("busy: %v %v", o, err)
	}
	in.Running = nil
	write(t, filepath.Join(in.Work, "data/update/state.json"), `{"seq":9,"version":"0.1.7"}`, 0o600)
	if o, err := in.Ensure(); err != nil || o != Newer {
		t.Fatalf("floor: %v %v", o, err)
	}
}

func TestHigherUpdaterVersionNotDowngradedDespiteBuild(t *testing.T) {
	in := newInst(t, "0.1.4")
	stamp(t, in.Src, "b2")
	bundle(t, in.Work, "0.1.5", "updated")
	stamp(t, in.Work, "b9")
	if o, err := in.Ensure(); err != nil || o != Newer {
		t.Fatalf("got %v %v", o, err)
	}
	if read(t, filepath.Join(in.Work, "didle")) != "didle updated" {
		t.Error("downgraded")
	}
}

func TestSelfUpdatedCopyIsLeftAlone(t *testing.T) {
	in := newInst(t, "0.1.5")
	bundle(t, in.Work, "0.1.6", "self-updated")
	if o, err := in.Ensure(); err != nil || o != Newer {
		t.Fatalf("got %v %v", o, err)
	}
	if got := read(t, filepath.Join(in.Work, "didle")); got != "didle self-updated" {
		t.Errorf("downgraded: %q", got)
	}
}

func TestFloorBlocksRefresh(t *testing.T) {
	in := newInst(t, "0.1.5")
	bundle(t, in.Work, "0.1.4", "old")
	write(t, filepath.Join(in.Work, "data/update/state.json"), `{"seq":9,"version":"0.1.7"}`, 0o600)
	if o, err := in.Ensure(); err != nil || o != Newer {
		t.Fatalf("got %v %v", o, err)
	}
	if got := read(t, filepath.Join(in.Work, "didle")); got != "didle old" {
		t.Errorf("installed below the floor: %q", got)
	}
}

func TestDamagedFloorRefuses(t *testing.T) {
	in := newInst(t, "0.1.5")
	bundle(t, in.Work, "0.1.4", "old")
	write(t, filepath.Join(in.Work, "data/update/state.json"), `{nope`, 0o600)
	if _, err := in.Ensure(); err == nil || !strings.Contains(err.Error(), "floor") {
		t.Fatalf("want a floor error, got %v", err)
	}
}

func TestBusyRefusesRefresh(t *testing.T) {
	in := newInst(t, "0.1.5")
	bundle(t, in.Work, "0.1.4", "old")
	in.Running = func(string) bool { return true }
	if o, err := in.Ensure(); err != nil || o != Busy {
		t.Fatalf("got %v %v", o, err)
	}
	if got := read(t, filepath.Join(in.Work, "didle")); got != "didle old" {
		t.Errorf("replaced while running: %q", got)
	}
}

func TestRefusals(t *testing.T) {
	t.Run("source without VERSION", func(t *testing.T) {
		in := newInst(t, "0.1.5")
		os.Remove(filepath.Join(in.Src, "VERSION"))
		if _, err := in.Ensure(); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("source not executable", func(t *testing.T) {
		in := newInst(t, "0.1.5")
		os.Chmod(filepath.Join(in.Src, "d2d/d2d"), 0o644)
		if _, err := in.Ensure(); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("source ships data", func(t *testing.T) {
		in := newInst(t, "0.1.5")
		write(t, filepath.Join(in.Src, "data/x"), "x", 0o600)
		if _, err := in.Ensure(); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("dev version", func(t *testing.T) {
		in := newInst(t, "dev")
		if _, err := in.Ensure(); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("working copy is a symlink", func(t *testing.T) {
		in := newInst(t, "0.1.5")
		os.MkdirAll(filepath.Dir(in.Work), 0o755)
		os.Symlink(t.TempDir(), in.Work)
		if _, err := in.Ensure(); err == nil {
			t.Fatal("accepted")
		}
	})
	t.Run("working copy without VERSION", func(t *testing.T) {
		in := newInst(t, "0.1.5")
		os.MkdirAll(in.Work, 0o755)
		if _, err := in.Ensure(); err == nil {
			t.Fatal("accepted")
		}
	})
	// The shared SafeLinkTarget resolves a link against its own folder: a ".." that stays inside the bundle is a
	// framework layout (old check: any target starting with ".." was refused), one that leaves it is not.
	t.Run("nested symlink staying inside the bundle", func(t *testing.T) {
		in := newInst(t, "0.1.5")
		os.MkdirAll(filepath.Join(in.Src, "d2d/lib/deep"), 0o755)
		if err := os.Symlink("../../../bin", filepath.Join(in.Src, "d2d/lib/deep/up")); err != nil {
			t.Fatal(err)
		}
		if _, err := in.Ensure(); err != nil {
			t.Fatal(err)
		}
		if l, err := os.Readlink(filepath.Join(in.Work, "d2d/lib/deep/up")); err != nil || l != "../../../bin" {
			t.Errorf("link not kept: %q %v", l, err)
		}
	})
	for name, target := range map[string]string{
		"nested symlink leaving the bundle":    "../../../../etc",
		"symlink with a late dot-dot":          "lib/../../../etc",
		"symlink into a link then dot-dot out": "../deep/../../../../etc",
	} {
		t.Run(name, func(t *testing.T) {
			in := newInst(t, "0.1.5")
			os.MkdirAll(filepath.Join(in.Src, "d2d/lib/deep"), 0o755)
			os.Symlink(target, filepath.Join(in.Src, "d2d/lib/deep/up"))
			if _, err := in.Ensure(); err == nil {
				t.Fatal("accepted")
			}
			if _, err := os.Stat(in.Work); err == nil {
				t.Error("a half install was left in place")
			}
		})
	}
	t.Run("symlink leaving the bundle", func(t *testing.T) {
		in := newInst(t, "0.1.5")
		os.Symlink("/etc/passwd", filepath.Join(in.Src, "evil"))
		if _, err := in.Ensure(); err == nil {
			t.Fatal("accepted")
		}
		if _, err := os.Stat(in.Work); err == nil {
			t.Error("a half install was left in place")
		}
	})
}
