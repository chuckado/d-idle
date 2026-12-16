package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixture writes a minimal 64-bit Mach-O (header and load commands only, enough for debug/macho) and returns its path.
func fixture(t *testing.T, dir, name string, cpu uint32, minos uint32, libs ...string) string {
	t.Helper()
	le := binary.LittleEndian
	var cmds bytes.Buffer
	for _, l := range libs {
		sz := (24 + len(l) + 1 + 7) &^ 7
		b := make([]byte, sz)
		le.PutUint32(b[0:], 0xc) // LC_LOAD_DYLIB
		le.PutUint32(b[4:], uint32(sz))
		le.PutUint32(b[8:], 24)
		copy(b[24:], l)
		cmds.Write(b)
	}
	if minos != 0 {
		b := make([]byte, 24)
		le.PutUint32(b[0:], lcBuildVersion)
		le.PutUint32(b[4:], 24)
		le.PutUint32(b[8:], 1) // macOS
		le.PutUint32(b[12:], minos)
		cmds.Write(b)
	}
	h := make([]byte, 32)
	le.PutUint32(h[0:], 0xfeedfacf)
	le.PutUint32(h[4:], cpu)
	le.PutUint32(h[12:], 2) // executable
	le.PutUint32(h[16:], uint32(len(libs)+btoi(minos != 0)))
	le.PutUint32(h[20:], uint32(cmds.Len()))
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, append(h, cmds.Bytes()...), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

const arm64, amd64 = 0x0100000c, 0x01000007

func TestCheck(t *testing.T) {
	good := t.TempDir()
	fixture(t, good, "d2d", arm64, 15<<16, "@executable_path/lib/libSDL3.0.dylib", "/usr/lib/libc++.1.dylib", "/System/Library/Frameworks/Cocoa.framework/Cocoa")
	fixture(t, good, "libsdl.dylib", arm64, 15<<16, "@loader_path/libx.dylib")
	os.WriteFile(filepath.Join(good, "VERSION"), []byte("0.1.0\n"), 0o644)
	n, probs, err := check([]string{good}, "15.0", &bytes.Buffer{})
	if err != nil || n != 2 || len(probs) != 0 {
		t.Fatalf("good bundle: n=%d probs=%v err=%v", n, probs, err)
	}

	for name, c := range map[string]struct {
		cpu, minos uint32
		libs       []string
		want       string
	}{
		"homebrew path": {arm64, 15 << 16, []string{"/opt/homebrew/opt/sdl3/lib/libSDL3.0.dylib"}, "not a system library"},
		"intel":         {amd64, 15 << 16, nil, "want arm64"},
		"too new":       {arm64, 26 << 16, nil, "newer than 15.0.0"},
		"no version":    {arm64, 0, nil, "no minimum macOS version"},
		"rpath":         {arm64, 15 << 16, []string{"@rpath/libx.dylib"}, "not a system library"},
	} {
		d := t.TempDir()
		fixture(t, d, "d2d", c.cpu, c.minos, c.libs...)
		_, probs, err := check([]string{d}, "15.0", &bytes.Buffer{})
		if err != nil || len(probs) == 0 || !strings.Contains(strings.Join(probs, "\n"), c.want) {
			t.Errorf("%s: probs %v err %v, want %q", name, probs, err, c.want)
		}
	}
	// a lower ceiling than the file's minimum is caught by the flag
	d := t.TempDir()
	fixture(t, d, "d2d", arm64, 15<<16)
	if _, probs, _ := check([]string{d}, "14.0", &bytes.Buffer{}); len(probs) != 1 {
		t.Errorf("ceiling 14.0: %v", probs)
	}
	if n, _, _ := check([]string{t.TempDir()}, "15.0", &bytes.Buffer{}); n != 0 {
		t.Error("empty folder counted files")
	}
	if _, err := parseVersion("15.x"); err == nil {
		t.Error("bad version accepted")
	}
}

// machoAt writes an arm64 Mach-O of the given file type (2 exec, 6 dylib) at path with LC_RPATH entries and imports.
func machoAt(t *testing.T, path string, ftype uint32, rpaths []string, libs ...string) {
	t.Helper()
	le := binary.LittleEndian
	var cmds bytes.Buffer
	cmd := func(c uint32, s string) {
		sz := (12 + len(s) + 1 + 7) &^ 7
		off := uint32(12)
		if c == 0xc {
			sz, off = (24+len(s)+1+7)&^7, 24
		}
		b := make([]byte, sz)
		le.PutUint32(b[0:], c)
		le.PutUint32(b[4:], uint32(sz))
		le.PutUint32(b[8:], off)
		copy(b[off:], s)
		cmds.Write(b)
	}
	for _, r := range rpaths {
		cmd(0x8000001c, r) // LC_RPATH
	}
	for _, l := range libs {
		cmd(0xc, l)
	}
	b := make([]byte, 24)
	le.PutUint32(b[0:], lcBuildVersion)
	le.PutUint32(b[4:], 24)
	le.PutUint32(b[8:], 1)
	le.PutUint32(b[12:], 15<<16)
	cmds.Write(b)
	h := make([]byte, 32)
	le.PutUint32(h[0:], 0xfeedfacf)
	le.PutUint32(h[4:], arm64)
	le.PutUint32(h[12:], ftype)
	le.PutUint32(h[16:], uint32(len(rpaths)+len(libs)+1))
	le.PutUint32(h[20:], uint32(cmds.Len()))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(h, cmds.Bytes()...), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestRpath(t *testing.T) {
	const fw = "@rpath/F.framework/Versions/A/F"
	// layout builds an app bundle at root/b with a framework binary and returns the app binary's path.
	layout := func(t *testing.T) (root, app string) {
		root = t.TempDir()
		b := filepath.Join(root, "b", "x.app", "Contents")
		app = filepath.Join(b, "MacOS", "x")
		machoAt(t, filepath.Join(b, "Frameworks", "F.framework", "Versions", "A", "F"), 6, nil)
		return filepath.Join(root, "b"), app
	}
	run := func(root, want string) {
		t.Helper()
		_, probs, err := check([]string{root}, "15.0", &bytes.Buffer{})
		got := strings.Join(probs, "\n")
		if err != nil || (want == "" && got != "") || (want != "" && !strings.Contains(got, want)) {
			t.Errorf("probs %q err %v, want %q", got, err, want)
		}
	}
	t.Run("ok", func(t *testing.T) {
		root, app := layout(t)
		machoAt(t, app, 2, []string{"@executable_path/../Frameworks"}, fw)
		run(root, "")
	})
	t.Run("missing", func(t *testing.T) {
		root, app := layout(t)
		machoAt(t, app, 2, []string{"@executable_path/../Frameworks"}, "@rpath/G.framework/G")
		run(root, "not found")
	})
	t.Run("outside", func(t *testing.T) {
		root, app := layout(t)
		out := t.TempDir()
		machoAt(t, filepath.Join(out, "F.framework", "Versions", "A", "F"), 6, nil)
		machoAt(t, app, 2, []string{out}, fw)
		run(root, "outside the bundle")
	})
	t.Run("dotdot escape", func(t *testing.T) {
		root, app := layout(t)
		machoAt(t, filepath.Join(filepath.Dir(root), "F.framework", "Versions", "A", "F"), 6, nil)
		machoAt(t, app, 2, []string{"@executable_path/../../../.."}, fw)
		run(root, "outside the bundle")
	})
	t.Run("no rpath", func(t *testing.T) {
		root, app := layout(t)
		machoAt(t, app, 2, nil, fw)
		run(root, "no LC_RPATH")
	})
	t.Run("loader_path", func(t *testing.T) {
		root, app := layout(t)
		machoAt(t, app, 2, []string{"@loader_path/../Frameworks"}, fw)
		run(root, "")
	})
	t.Run("nested framework uses app MacOS for executable_path", func(t *testing.T) {
		root, app := layout(t)
		machoAt(t, app, 2, []string{"@executable_path/../Frameworks"}, fw)
		machoAt(t, filepath.Join(root, "x.app", "Contents", "Frameworks", "G.framework", "G"), 6,
			[]string{"@executable_path/../Frameworks"}, fw)
		run(root, "")
	})
	t.Run("symlinked Versions/Current", func(t *testing.T) {
		root, app := layout(t)
		fwDir := filepath.Join(root, "x.app", "Contents", "Frameworks", "F.framework")
		if err := os.Symlink("A", filepath.Join(fwDir, "Versions", "Current")); err != nil {
			t.Skip("symlinks unavailable:", err)
		}
		machoAt(t, app, 2, []string{"@executable_path/../Frameworks"}, "@rpath/F.framework/Versions/Current/F")
		run(root, "")
	})
}

func TestRpathMainExecutable(t *testing.T) {
	const fw = "@rpath/F.framework/Versions/A/F"
	const sib = "@rpath/S.framework/Versions/A/S"
	// layout: app x with F and S frameworks; F imports S and has the given rpaths of its own.
	layout := func(t *testing.T, fRpaths []string, withS bool) (root, app string) {
		root = t.TempDir()
		c := filepath.Join(root, "b", "x.app", "Contents")
		app = filepath.Join(c, "MacOS", "x")
		machoAt(t, filepath.Join(c, "Frameworks", "F.framework", "Versions", "A", "F"), 6, fRpaths, sib)
		if withS {
			machoAt(t, filepath.Join(c, "Frameworks", "S.framework", "Versions", "A", "S"), 6, nil)
		}
		return filepath.Join(root, "b"), app
	}
	run := func(root, want string) {
		t.Helper()
		_, probs, err := check([]string{root}, "15.0", &bytes.Buffer{})
		got := strings.Join(probs, "\n")
		if err != nil || (want == "" && got != "") || (want != "" && !strings.Contains(got, want)) {
			t.Errorf("probs %q err %v, want %q", got, err, want)
		}
	}
	t.Run("sibling via main executable", func(t *testing.T) {
		root, app := layout(t, nil, true)
		machoAt(t, app, 2, []string{"@executable_path/../Frameworks"}, fw)
		run(root, "")
	})
	t.Run("sibling missing", func(t *testing.T) {
		root, app := layout(t, nil, false)
		machoAt(t, app, 2, []string{"@executable_path/../Frameworks"}, fw)
		run(root, "not found through any LC_RPATH")
	})
	t.Run("main rpath outside bundle", func(t *testing.T) {
		root, app := layout(t, nil, false)
		out := t.TempDir()
		machoAt(t, filepath.Join(out, "S.framework", "Versions", "A", "S"), 6, nil)
		machoAt(t, app, 2, []string{out}, fw)
		run(root, "outside the bundle")
	})
	t.Run("main executable without rpath", func(t *testing.T) {
		root, app := layout(t, nil, true)
		machoAt(t, app, 2, nil, fw)
		run(root, "main executable has no matching rpath")
	})
	t.Run("bare tree keeps old behaviour", func(t *testing.T) {
		root := t.TempDir()
		machoAt(t, filepath.Join(root, "Frameworks", "F.framework", "Versions", "A", "F"), 6, nil, sib)
		machoAt(t, filepath.Join(root, "Frameworks", "S.framework", "Versions", "A", "S"), 6, nil)
		machoAt(t, filepath.Join(root, "MacOS", "x"), 2, []string{"@executable_path/../Frameworks"}, fw)
		run(root, "no LC_RPATH")
	})
	t.Run("own failing rpath then main rpath", func(t *testing.T) {
		root, app := layout(t, []string{"@loader_path/nowhere"}, true)
		machoAt(t, app, 2, []string{"@executable_path/../Frameworks"}, fw)
		run(root, "")
	})
}

// fat wraps thin Mach-O files in a universal container (big-endian fat header, 20 bytes per arch, 4 KiB aligned).
func fat(t *testing.T, path string, thin ...string) {
	t.Helper()
	be := binary.BigEndian
	hdr := make([]byte, 8+20*len(thin))
	be.PutUint32(hdr[0:], 0xcafebabe)
	be.PutUint32(hdr[4:], uint32(len(thin)))
	body := []byte{}
	off := (len(hdr) + 4095) &^ 4095
	for i, tp := range thin {
		b, err := os.ReadFile(tp)
		if err != nil {
			t.Fatal(err)
		}
		e := hdr[8+20*i:]
		be.PutUint32(e[0:], binary.LittleEndian.Uint32(b[4:])) // cputype of the slice
		be.PutUint32(e[8:], uint32(off+len(body)))
		be.PutUint32(e[12:], uint32(len(b)))
		be.PutUint32(e[16:], 12)
		body = append(body, b...)
		body = append(body, make([]byte, (4096-len(body)%4096)%4096)...)
	}
	out := append(hdr, make([]byte, off-len(hdr))...)
	if err := os.WriteFile(path, append(out, body...), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestFat(t *testing.T) {
	// slice writes a thin arm64 Mach-O (or x86_64 when cpu is amd64) outside the checked folder.
	slice := func(t *testing.T, name string, cpu, minos uint32, libs ...string) string {
		return fixture(t, t.TempDir(), name, cpu, minos, libs...)
	}
	for _, c := range []struct {
		name string
		make func(t *testing.T, dir string)
		want string // "" = clean
	}{
		{"one arm64 slice", func(t *testing.T, d string) {
			fat(t, filepath.Join(d, "libx.dylib"), slice(t, "a", arm64, 15<<16, "/usr/lib/libc++.1.dylib"))
		}, ""},
		{"arm64 and x86_64", func(t *testing.T, d string) {
			fat(t, filepath.Join(d, "libx.dylib"), slice(t, "a", arm64, 15<<16), slice(t, "b", amd64, 15<<16))
		}, "universal binary (arm64 only expected; slices: CpuArm64, CpuAmd64)"},
		{"single x86_64 slice", func(t *testing.T, d string) {
			fat(t, filepath.Join(d, "libx.dylib"), slice(t, "b", amd64, 15<<16))
		}, "universal binary (arm64 only expected"},
		{"arm64 slice import outside bundle", func(t *testing.T, d string) {
			fat(t, filepath.Join(d, "libx.dylib"), slice(t, "a", arm64, 15<<16, "/opt/homebrew/lib/libz.dylib"))
		}, "not a system library"},
		{"arm64 slice too new", func(t *testing.T, d string) {
			fat(t, filepath.Join(d, "libx.dylib"), slice(t, "a", arm64, 26<<16))
		}, "newer than 15.0.0"},
		{"arm64 slice with resolvable rpath", func(t *testing.T, d string) {
			machoAt(t, filepath.Join(d, "Frameworks", "F.framework", "F"), 6, nil)
			thin := filepath.Join(t.TempDir(), "a")
			machoAt(t, thin, 6, []string{"@loader_path/Frameworks"}, "@rpath/F.framework/F")
			fat(t, filepath.Join(d, "libx.dylib"), thin)
		}, ""},
	} {
		d := t.TempDir()
		c.make(t, d)
		_, probs, err := check([]string{d}, "15.0", &bytes.Buffer{})
		got := strings.Join(probs, "\n")
		if err != nil || (c.want == "" && got != "") || (c.want != "" && !strings.Contains(got, c.want)) {
			t.Errorf("%s: probs %q err %v, want %q", c.name, got, err, c.want)
		}
	}
}
