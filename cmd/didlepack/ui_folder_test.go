package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"d2lod-bot/internal/didleupdate"
)

// fakeFolder is a Flutter bundle folder: the entry binary, lib/ and data/.
func fakeFolder(t *testing.T, exe string) string {
	t.Helper()
	d := t.TempDir()
	write(t, d+"/"+exe, "exe")
	write(t, d+"/lib/libapp.so", "aot")
	write(t, d+"/data/icudtl.dat", "icu")
	if err := os.Chmod(d+"/"+exe, 0o755); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestUIFolderLinuxTarRoundTrip(t *testing.T) {
	in := fake(t)
	in.OS, in.UIDir = "linux", fakeFolder(t, "didle-ui")
	if err := Assemble(in); err != nil {
		t.Fatal(err)
	}
	for rel, mode := range map[string]os.FileMode{"bin/didle-ui/didle-ui": 0o755, "bin/didle-ui/lib/libapp.so": 0o600, "bin/didle-ui/data/icudtl.dat": 0o600} {
		fi, err := os.Stat(filepath.Join(in.Out, rel))
		if err != nil || (runtime.GOOS != "windows" && fi.Mode().Perm() != mode) {
			t.Errorf("%s: %v %v, want %v", rel, fi, err, mode)
		}
	}
	src, _ := os.ReadFile(filepath.Join(in.Out, "SOURCE.txt"))
	if !strings.Contains(string(src), "bin/didle-ui/didle-ui (the window") {
		t.Errorf("SOURCE.txt lacks the UI line:\n%s", src)
	}
	tgz := filepath.Join(t.TempDir(), "a.tar.gz")
	if err := WriteTarGz(in.Out, "didle-0.1.0", tgz); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(tgz)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lim := didleupdate.DefaultLimits
	lim.Wrapper = "didle-0.1.0"
	dst := filepath.Join(t.TempDir(), "x")
	if err := didleupdate.ExtractTarGz(f, dst, lim); err != nil {
		t.Fatalf("the updater's extractor refuses the tar: %v", err)
	}
	if fi, err := os.Stat(filepath.Join(dst, "bin/didle-ui/didle-ui")); err != nil || (runtime.GOOS != "windows" && fi.Mode().Perm()&0o111 == 0) {
		t.Errorf("exec bit lost after extraction: %v %v", fi, err)
	}
	if _, err := os.Stat(filepath.Join(dst, "bin/didle-ui/data/icudtl.dat")); err != nil {
		t.Error(err)
	}
}

func TestUIFolderWindowsZip(t *testing.T) {
	in := fake(t)
	in.OS, in.UIDir = "windows", fakeFolder(t, "didle-ui.exe")
	if err := Assemble(in); err != nil {
		t.Fatal(err)
	}
	z := filepath.Join(t.TempDir(), "a.zip")
	if err := WriteZip(in.Out, "didle-0.1.0", z); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(z)
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, f := range zr.File {
		have[f.Name] = true
	}
	for _, n := range []string{"didle-0.1.0/bin/didle-ui/didle-ui.exe", "didle-0.1.0/bin/didle-ui/lib/libapp.so", "didle-0.1.0/bin/didle-ui/data/icudtl.dat"} {
		if !have[n] {
			t.Errorf("zip lacks %s", n)
		}
	}
	dst := filepath.Join(t.TempDir(), "x")
	lim := didleupdate.DefaultLimits
	lim.Wrapper = "didle-0.1.0"
	if err := didleupdate.ExtractZip(bytes.NewReader(b), int64(len(b)), dst, lim); err != nil {
		t.Fatalf("the updater's extractor refuses the zip: %v", err)
	}
}

func TestUIFolderRefusals(t *testing.T) {
	for name, tc := range map[string]struct{ os, exe, want string }{
		"linux missing exe":   {"linux", "other", "didle-ui is missing"},
		"windows missing exe": {"windows", "didle-ui", "didle-ui.exe is missing"},
	} {
		t.Run(name, func(t *testing.T) {
			in := fake(t)
			in.OS, in.UIDir = tc.os, fakeFolder(t, tc.exe)
			err := Assemble(in)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
	for _, osName := range []string{"linux", "windows"} {
		t.Run("symlink "+osName, func(t *testing.T) {
			exe := "didle-ui"
			if osName == "windows" {
				exe += ".exe"
			}
			in := fake(t)
			in.OS, in.UIDir = osName, fakeFolder(t, exe)
			if err := os.Symlink("libapp.so", filepath.Join(in.UIDir, "lib/link.so")); err != nil {
				t.Skip(err)
			}
			err := Assemble(in)
			if err == nil || !strings.Contains(err.Error(), "link.so") || !strings.Contains(err.Error(), "symlink") {
				t.Fatalf("err = %v, want a symlink refusal naming link.so", err)
			}
			if _, e := os.Lstat(in.Out); e == nil {
				t.Error("a refused build must not leave the folder")
			}
		})
	}
}
