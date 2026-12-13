package didleupdate

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func init() { linkOS = "darwin" } // the link tests run on every OS; TestLinksRefusedOffDarwin restores the real one

func TestExtractLinkOutsideUIAppRefused(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need a privilege on Windows; links are darwin-only")
	}
	lim := DefaultLimits
	lim.AllowLinks = true
	cases := map[string][]ent{
		"top-level launcher redirected": {{name: "bin/x", body: "x"}, lnk("didle", "bin/x")},
		"link in d2d":                   {{name: "d2d/a", body: "x"}, lnk("d2d/b", "a")},
		"app link leaving the app":      {{name: "d2d/a", body: "x"}, lnk("bin/didle-ui.app/l", "../../d2d/a")},
	}
	for name, es := range cases {
		t.Run(name, func(t *testing.T) {
			if err := ExtractTarGz(bytes.NewReader(mkTar(t, es)), filepath.Join(t.TempDir(), "x"), lim); !errors.Is(err, ErrArchive) {
				t.Fatalf("accepted: %v", err)
			}
		})
	}
}

func TestExtractLinkInsideUIAppAccepted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need a privilege on Windows; links are darwin-only")
	}
	lim := DefaultLimits
	lim.AllowLinks = true
	es := []ent{{name: "bin/didle-ui.app/Contents/F/A/x", body: "x"}, lnk("bin/didle-ui.app/Contents/F/Current", "A")}
	if err := ExtractTarGz(bytes.NewReader(mkTar(t, es)), filepath.Join(t.TempDir(), "x"), lim); err != nil {
		t.Fatal(err)
	}
}

func TestLinksRefusedOffDarwin(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need a privilege on Windows")
	}
	old := linkOS
	linkOS = "linux"
	defer func() { linkOS = old }()
	lim := DefaultLimits
	lim.AllowLinks = true
	es := []ent{{name: "bin/didle-ui.app/a", body: "x"}, lnk("bin/didle-ui.app/l", "a")}
	if err := ExtractTarGz(bytes.NewReader(mkTar(t, es)), filepath.Join(t.TempDir(), "x"), lim); !errors.Is(err, ErrArchive) {
		t.Fatalf("link accepted off darwin: %v", err)
	}
}

func TestTotalCapRefusedBeforeWrite(t *testing.T) {
	made := 0
	old := createFile
	createFile = func(p string, m os.FileMode) (io.WriteCloser, error) { made++; return old(p, m) }
	defer func() { createFile = old }()
	lim := DefaultLimits
	lim.MaxFile, lim.MaxTotal = 100, 150
	es := []ent{{name: "bin/a", body: string(make([]byte, 100))}, {name: "bin/b", body: string(make([]byte, 100))}}
	err := ExtractTarGz(bytes.NewReader(mkTar(t, es)), filepath.Join(t.TempDir(), "x"), lim)
	if !errors.Is(err, ErrArchive) {
		t.Fatalf("accepted: %v", err)
	}
	if made != 1 {
		t.Fatalf("files created: %d, want 1 (the second must be refused before it is created)", made)
	}
}
