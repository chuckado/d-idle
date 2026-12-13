//go:build darwin

package didleupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// APFS probes for the link-admitting extractor (card extractmac). APFS is case-insensitive and
// normalization-insensitive by default, so a name the extractor sees as different can be the same directory entry.
// Every case below must be REFUSED (or leave nothing outside the link's own tree) and must never write through a link.

func apfsLim() Limits {
	l := DefaultLimits
	l.AllowLinks = true
	l.LinkScope = "" // these tests exercise the generic link rules
	l.MaxLinks = 8
	return l
}

// foldsNormalization reports whether the volume under dir treats NFC and NFD names as one entry (V on the lab Mac).
func foldsNormalization(t *testing.T, dir string) bool {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "café"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := os.Lstat(filepath.Join(dir, "café"))
	return err == nil
}

func TestAPFSNameFoldingCannotWriteThroughLink(t *testing.T) {
	nfc, nfd := "café", "café"
	if !foldsNormalization(t, t.TempDir()) {
		t.Skip("this volume does not fold Unicode normalization")
	}
	lnk := func(n, to string) ent { return advLink(n, to) }
	cases := []struct {
		name string
		es   []ent
	}{
		{"NFD file under an NFC link", []ent{lnk("bin/"+nfc, "../d2d"), {name: "bin/" + nfd + "/evil", body: "x"}}},
		{"NFD link over an NFC link", []ent{lnk("bin/"+nfc, "../d2d"), lnk("bin/"+nfd, "../licenses")}},
		{"NFD dir entry over an NFC link", []ent{lnk("bin/"+nfc, "../d2d"), {name: "bin/" + nfd, typ: tar.TypeDir}, {name: "bin/" + nfd + "/evil", body: "x"}}},
		{"NFC link over an NFD regular file", []ent{{name: "bin/" + nfd, body: "x"}, lnk("bin/"+nfc, "../d2d")}},
		{"NFC link over an NFD directory", []ent{{name: "bin/" + nfd + "/", typ: tar.TypeDir}, lnk("bin/"+nfc, "../d2d")}},
		{"case: file under a link of another case", []ent{lnk("bin/lnk", "../d2d"), {name: "bin/LNK/evil", body: "x"}}},
		{"case: link over a file of another case", []ent{{name: "bin/f", body: "x"}, lnk("bin/F", "../d2d")}},
		{"case: link target names D2D", []ent{lnk("bin/x", "../D2D/end")}},
		{"case: link target names Data", []ent{lnk("bin/x", "../Data/x")}},
		{"case: link into DIDLE over the real one", []ent{lnk("bin/x", "../DIDLE/y")}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			dst := filepath.Join(root, "new")
			// the link target must exist for a write-through to show; d2d/ is the directory the first link points at
			es := append([]ent{{name: "d2d/end", body: "x"}, {name: "licenses/l", body: "x"}}, c.es...)
			err := ExtractTarGz(bytes.NewReader(mkTar(t, es)), dst, apfsLim())
			if err == nil {
				t.Errorf("ADMITTED (vulnerability candidate): %s", c.name)
			} else {
				t.Logf("refused: %v", err)
			}
			for _, bad := range []string{"d2d/evil", "licenses/evil"} {
				if _, e := os.Lstat(filepath.Join(dst, bad)); e == nil {
					t.Errorf("wrote through a link: %s", bad)
				}
			}
			if got, _ := os.ReadDir(root); len(got) > 1 { // the failed extract removes dst itself
				t.Errorf("something landed beside dst: %v", got)
			}
		})
	}
}

// TestAPFSFlutterBundleExtractsAndVerifies packs a Flutter-shaped .app (versioned framework, Current -> A and top-level
// links), signs it with the recorded ad-hoc recipe, extracts it with the real extractor and runs codesign --verify.
// The control proves the verify step can fail: one byte changed inside the extracted framework must break it.
func TestAPFSFlutterBundleExtractsAndVerifies(t *testing.T) {
	self, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	app := filepath.Join(t.TempDir(), "didle_ui.app")
	put := func(rel string, b []byte, mode os.FileMode) {
		p := filepath.Join(app, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, mode); err != nil {
			t.Fatal(err)
		}
	}
	plist := func(id, exe string) []byte {
		return []byte(`<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>CFBundleIdentifier</key><string>` + id +
			`</string><key>CFBundleExecutable</key><string>` + exe + `</string><key>CFBundlePackageType</key><string>` + map[bool]string{true: "APPL", false: "FMWK"}[exe == "didle_ui"] +
			`</string><key>CFBundleName</key><string>` + exe + `</string></dict></plist>`)
	}
	put("Contents/Info.plist", plist("test.didle.ui", "didle_ui"), 0o644)
	put("Contents/MacOS/didle_ui", self, 0o755)
	for _, fw := range []string{"App", "FlutterMacOS"} {
		base := "Contents/Frameworks/" + fw + ".framework/"
		put(base+"Versions/A/"+fw, self, 0o755)
		put(base+"Versions/A/Resources/Info.plist", plist("test.didle."+fw, fw), 0o644)
		put(base+"Versions/A/Resources/asset.txt", []byte(fw+" asset"), 0o644)
		for _, l := range [][2]string{{"Versions/Current", "A"}, {fw, "Versions/Current/" + fw}, {"Resources", "Versions/Current/Resources"}} {
			if err := os.Symlink(l[1], filepath.Join(app, base, l[0])); err != nil {
				t.Fatal(err)
			}
		}
	}
	// resign-adhoc.sh is the recorded recipe (docs/research/flutter-codesign-recipe-2026-12-10.md)
	if out, err := exec.Command("bash", "../../experiments/flutter-mac/resign-adhoc.sh", app).CombinedOutput(); err != nil {
		t.Fatalf("recipe on the source bundle: %v\n%s", err, out)
	}

	// pack as didlepack does: wrapper didle-spike/, bin/ holds the app, symlinks stay symlinks
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	tw.WriteHeader(&tar.Header{Name: "didle-spike/", Typeflag: tar.TypeDir, Mode: 0o755})
	tw.WriteHeader(&tar.Header{Name: "didle-spike/bin/", Typeflag: tar.TypeDir, Mode: 0o755})
	err = filepath.WalkDir(app, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(filepath.Dir(app), p)
		h := &tar.Header{Name: "didle-spike/bin/" + filepath.ToSlash(rel)}
		fi, _ := d.Info()
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			h.Typeflag = tar.TypeSymlink
			h.Linkname, _ = os.Readlink(p)
			h.Mode = 0o755
		case d.IsDir():
			h.Typeflag, h.Mode, h.Name = tar.TypeDir, 0o755, h.Name+"/"
		default:
			h.Typeflag, h.Mode, h.Size = tar.TypeReg, int64(fi.Mode().Perm()), fi.Size()
		}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if h.Typeflag == tar.TypeReg {
			f, err := os.Open(p)
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = io.Copy(tw, f)
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	tw.Close()
	zw.Close()

	lim := DefaultLimits
	lim.Wrapper, lim.AllowLinks, lim.LinkScope = "didle-spike", true, ""
	dst := filepath.Join(t.TempDir(), "out")
	if err := ExtractTarGz(&buf, dst, lim); err != nil {
		t.Fatalf("extract: %v", err)
	}
	got := filepath.Join(dst, "bin", "didle_ui.app")
	for _, l := range []string{"Contents/Frameworks/App.framework/Versions/Current", "Contents/Frameworks/App.framework/App", "Contents/Frameworks/FlutterMacOS.framework/Resources"} {
		if fi, err := os.Lstat(filepath.Join(got, l)); err != nil || fi.Mode()&fs.ModeSymlink == 0 {
			t.Errorf("%s is not a symlink after extraction: %v", l, err)
		}
	}
	if out, err := exec.Command("codesign", "--verify", "--strict", "--deep", "--verbose=2", got).CombinedOutput(); err != nil {
		t.Fatalf("extracted bundle does not verify: %v\n%s", err, out)
	}
	// control: the verify must be able to fail
	asset := filepath.Join(got, "Contents/Frameworks/App.framework/Versions/A/Resources/asset.txt")
	if err := os.WriteFile(asset, []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("codesign", "--verify", "--strict", "--deep", got).CombinedOutput(); err == nil {
		t.Errorf("a tampered bundle still verifies: %s", out)
	} else {
		t.Logf("tamper control failed as expected: %s", out)
	}
}
