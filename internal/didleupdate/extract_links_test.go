package didleupdate

import (
	"archive/tar"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func linkLimits() Limits {
	l := DefaultLimits
	l.AllowLinks = true
	l.LinkScope = "" // these tests exercise the generic link rules
	l.MaxLinks = 8
	return l
}

func lnk(name, target string) ent { return ent{name: name, typ: tar.TypeSymlink, link: target} }

func extractTar(t *testing.T, es []ent, lim Limits) (string, error) {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "new")
	return dst, ExtractTarGz(bytes.NewReader(mkTar(t, es)), dst, lim)
}

// The shape of a macOS framework: Versions/Current -> A, a top link and a Resources link through Current, plus a
// link that climbs out of its directory but stays in the program item.
func TestExtractSafeFrameworkLinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need a privilege on Windows; links are darwin-only")
	}
	const fw = "bin/ui.app/Contents/Frameworks/X.framework/"
	es := []ent{
		{name: fw + "Versions/A/X", body: "macho", mode: 0o755},
		{name: fw + "Versions/A/Resources/Info.plist", body: "plist"},
		lnk(fw+"Versions/Current", "A"),
		lnk(fw+"X", "Versions/Current/X"),
		lnk(fw+"Resources", "Versions/Current/Resources"),
		lnk("bin/ui.app/Contents/MacOS/x", "../Frameworks/X.framework/X"),
		lnk("d2d/alias", "../bin/ui.app"),
	}
	dst, err := extractTar(t, es, linkLimits())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range es {
		if c.typ != tar.TypeSymlink {
			continue
		}
		got, err := os.Readlink(filepath.Join(dst, c.name))
		if err != nil || got != c.link {
			t.Errorf("%s: link %q err %v, want %q", c.name, got, err, c.link)
		}
	}
	b, err := os.ReadFile(filepath.Join(dst, fw+"Resources/Info.plist"))
	if err != nil || string(b) != "plist" {
		t.Errorf("read through a link: %q %v", b, err)
	}
}

func TestExtractHostileLinksRefused(t *testing.T) {
	cases := map[string][]ent{
		"absolute":            {lnk("bin/l", "/etc/passwd")},
		"absolute to root":    {lnk("bin/l", "/")},
		"dot-dot escape":      {lnk("bin/l", "../../etc")},
		"deep dot-dot":        {lnk("bin/a/b/l", "../../../../etc/passwd")},
		"top-level escape":    {lnk("d2d", "../etc")},
		"late dot-dot":        {lnk("bin/l", "d2d/../../etc")},
		"late dot-dot inside": {lnk("bin/l", "d2d/lib/../x")},
		"only dot-dot":        {lnk("bin/a/l", "..")},
		"dot":                 {lnk("bin/l", ".")},
		"empty":               {lnk("bin/l", "")},
		"dot segment":         {lnk("bin/l", "./d2d")},
		"double slash":        {lnk("bin/l", "..//d2d")},
		"trailing slash":      {lnk("bin/l", "../d2d/")},
		"backslash":           {lnk("bin/l", `..\..\etc`)},
		"windows drive":       {lnk("bin/l", "C:foo")},
		"control char":        {lnk("bin/l", "../d2d\n")},
		"into data":           {lnk("bin/l", "../data")},
		"into data cased":     {lnk("bin/l", "../DATA/save")},
		"into upd":            {lnk("bin/l", "../.upd/new")},
		"into top-level file": {lnk("bin/l", "../etc")},
		"too long":            {lnk("bin/l", "../d2d/"+strings.Repeat("a", 300))},
		"wrapper itself":      {lnk("didle-0.2.0", "bin")},
		"hard link":           {{name: "bin/h", typ: tar.TypeLink, link: "bin/tool"}},
		"hard link absolute":  {{name: "bin/h", typ: tar.TypeLink, link: "/etc/passwd"}},
		"char device":         {{name: "bin/c", typ: tar.TypeChar}},
		"fifo":                {{name: "bin/f", typ: tar.TypeFifo}},
		"write through dir link": {
			lnk("bin/lnk", "../d2d"), {name: "bin/lnk/evil", body: "x"},
		},
		"dir through dir link": {
			lnk("bin/lnk", "../d2d"), {name: "bin/lnk/sub", typ: tar.TypeDir},
		},
		"write through chain": {
			lnk("bin/a", "b"), lnk("bin/b", "../d2d"), {name: "bin/a/evil", body: "x"},
		},
		"file then link of same name": {
			{name: "bin/lnk/f", body: "x"}, lnk("bin/lnk", "../d2d"),
		},
		"link over existing file":  {{name: "bin/f", body: "x"}, lnk("bin/f", "../d2d")},
		"link case collision":      {lnk("bin/L", "../d2d"), {name: "bin/l/evil", body: "x"}},
		"link then link over link": {lnk("bin/a", "../d2d"), lnk("bin/a", "../d2d")},
	}
	// These first create a legitimate link and are refused only at a later entry; Windows cannot create the
	// link without a privilege, so the later refusal is never reached there. Every other case is refused before
	// any os.Symlink call and runs on every OS.
	needsLink := map[string]bool{
		"write through dir link": true, "dir through dir link": true, "write through chain": true,
		"link case collision": true, "link then link over link": true,
	}
	for name, es := range cases {
		t.Run(name, func(t *testing.T) {
			if runtime.GOOS == "windows" && needsLink[name] {
				t.Skip("symlinks need a privilege on Windows; links are darwin-only")
			}
			dst, err := extractTar(t, es, linkLimits())
			wantRefused(t, dst, err)
		})
	}
}

// A real link on disk that the name bookkeeping does not know about (APFS folds Unicode normalization forms that
// the lower-casing in tree.seen keeps apart): admit must still refuse a path below it.
func TestAdmitRefusesPathThroughRealLink(t *testing.T) {
	dst := t.TempDir()
	tr, err := newTree(filepath.Join(dst, "new"), linkLimits())
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(tr.dst, "bin"), 0o755)
	if err := os.Symlink("../d2d", filepath.Join(tr.dst, "bin", "lnk")); err != nil {
		t.Skip("no symlinks here:", err)
	}
	tr.links = 1
	for _, n := range []string{"bin/lnk/evil", "bin/lnk/a/b"} {
		if _, err := tr.admit(n, false); !errors.Is(err, ErrArchive) {
			t.Errorf("%s: %v, want ErrArchive", n, err)
		}
	}
	if _, err := tr.admit("bin/lnk", true); !errors.Is(err, ErrArchive) {
		t.Errorf("a directory over a link: %v", err)
	}
	if _, err := tr.admit("bin/ok", false); err != nil {
		t.Errorf("a sibling is fine: %v", err)
	}
}

func TestExtractLinksOffByDefaultAndOnZip(t *testing.T) {
	safe := []ent{{name: "bin/tool", body: "x"}, lnk("bin/alias", "tool")}
	t.Run("AllowLinks unset", func(t *testing.T) {
		dst, err := extractTar(t, safe, DefaultLimits)
		wantRefused(t, dst, err)
	})
	t.Run("MaxLinks zero", func(t *testing.T) {
		l := linkLimits()
		l.MaxLinks = 0
		dst, err := extractTar(t, safe, l)
		wantRefused(t, dst, err)
	})
	t.Run("zip stays refused", func(t *testing.T) {
		dst := filepath.Join(t.TempDir(), "new")
		b := mkZip(t, safe)
		err := ExtractZip(bytes.NewReader(b), int64(len(b)), dst, linkLimits())
		wantRefused(t, dst, err)
	})
}

func TestExtractLinkLoopAndCount(t *testing.T) {
	t.Run("loops are extracted and never followed", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("symlinks need a privilege on Windows; links are darwin-only")
		}
		es := []ent{lnk("bin/a", "b"), lnk("bin/b", "a"), lnk("bin/self", "self"), {name: "bin/ok", body: "x"}}
		dst, err := extractTar(t, es, linkLimits())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(filepath.Join(dst, "bin/a")); err != nil {
			t.Error(err)
		}
	})
	t.Run("count cap", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("symlinks need a privilege on Windows; links are darwin-only")
		}
		var es []ent
		for i := 0; i < 9; i++ {
			es = append(es, lnk(fmt.Sprintf("bin/l%d", i), "../d2d"))
		}
		dst, err := extractTar(t, es, linkLimits()) // MaxLinks is 8
		wantRefused(t, dst, err)
		if !strings.Contains(err.Error(), "too many links") {
			t.Errorf("wrong refusal: %v", err)
		}
	})
	t.Run("count at cap passes", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("symlinks need a privilege on Windows; links are darwin-only")
		}
		var es []ent
		for i := 0; i < 8; i++ {
			es = append(es, lnk(fmt.Sprintf("bin/l%d", i), "../d2d"))
		}
		if _, err := extractTar(t, es, linkLimits()); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("long chain over the cap", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("symlinks need a privilege on Windows; links are darwin-only")
		}
		l := linkLimits()
		l.MaxLinks = 100
		var es []ent
		for i := 0; i < 200; i++ {
			es = append(es, lnk(fmt.Sprintf("bin/c%d", i), fmt.Sprintf("c%d", i+1)))
		}
		dst, err := extractTar(t, es, l)
		wantRefused(t, dst, err)
	})
}

func TestSafeLinkTarget(t *testing.T) {
	ok := []struct{ rel, target, top string }{
		{"bin/l", "tool", "bin"},
		{"bin/l", "../d2d/x", "d2d"},
		{"bin/a/b/l", "../../../d2d", "d2d"},
		{"bin/a/b/l", "../c", "bin"},
		{"l", "bin/x", "bin"},
		{"bin/l", "．．/etc", "bin"}, // lookalike dots and %2e are plain names below the link's folder
		{"bin/l", "%2e%2e/%2e%2e/etc", "bin"},
		{"Contents/l", "../Other/x", "Other"}, // the install copy does not restrict top-level names
	}
	for _, c := range ok {
		top, err := SafeLinkTarget(c.rel, c.target, 0)
		if err != nil || top != c.top {
			t.Errorf("%s -> %s: top %q err %v", c.rel, c.target, top, err)
		}
	}
	for _, c := range [][2]string{{"l", "../x"}, {"bin/l", "../../x"}, {"bin/l", "/x"}, {"bin/l", ".."}, {"bin/l", "a/../b"}, {"bin/l", "../d2d\x00/../../etc"}} {
		if _, err := SafeLinkTarget(c[0], c[1], 0); !errors.Is(err, ErrArchive) {
			t.Errorf("%s -> %q accepted", c[0], c[1])
		}
	}
}

func TestStageLimitsGate(t *testing.T) {
	in := DefaultLimits
	in.AllowLinks = true // a caller cannot switch links on elsewhere
	for _, goos := range []string{"linux", "windows", "freebsd"} {
		if g := stageLimits(in, goos); g.AllowLinks || g.MaxLinks != 0 {
			t.Errorf("%s: %+v", goos, g)
		}
	}
	d := stageLimits(DefaultLimits, "darwin")
	if !d.AllowLinks || d.MaxLinks != DefaultLimits.MaxLinks || d.MaxLinks == 0 {
		t.Errorf("darwin: %+v", d)
	}
}

// A link is never created over an existing path, and the refusal must not depend on os.Symlink returning EEXIST
// (Windows returns "access denied" without the symlink privilege).
func TestLinkOverExistingRefusedBeforeSymlink(t *testing.T) {
	old := makeSymlink
	defer func() { makeSymlink = old }()
	makeSymlink = func(string, string) error { return os.ErrPermission }
	for name, es := range map[string][]ent{
		"over file": {{name: "bin/f", body: "x"}, lnk("bin/f", "../d2d")},
		"over dir":  {{name: "bin/lnk/f", body: "x"}, lnk("bin/lnk", "../d2d")},
	} {
		t.Run(name, func(t *testing.T) {
			dst, err := extractTar(t, es, linkLimits())
			wantRefused(t, dst, err)
		})
	}
}
