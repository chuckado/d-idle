package didleupdate

import (
	"archive/tar"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Adversarial admission cases for the darwin-gated symlink support. Only cases the extractor must ADMIT live here (the
// refusal side passes on the old code too: it refused every link). Each admitted tree is checked for nothing beside
// dst and no file resolving outside it. The NFC/NFD rows are Linux behaviour: APFS folds them, so on darwin the
// extractor must refuse those two trees (the names collide), which only the lab Mac can show (U).

func advLim(max int) Limits {
	l := DefaultLimits
	l.AllowLinks = true
	l.LinkScope = "" // these tests exercise the generic link rules
	l.MaxLinks = max
	return l
}

func advLink(name, target string) ent { return ent{name: name, typ: tar.TypeSymlink, link: target} }

func advChain(n int) []ent {
	es := []ent{advLink("bin/c0", "../d2d/end"), {name: "d2d/end", body: "x"}}
	for i := 1; i < n; i++ {
		es = append(es, advLink(fmt.Sprintf("bin/c%d", i), fmt.Sprintf("c%d", i-1)))
	}
	return es
}

func TestExtractAdversarialLinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need a privilege on Windows; links are darwin-only")
	}
	nfc, nfd := "caf\u00e9", "cafe\u0301"
	cases := []struct {
		name  string
		es    []ent
		lim   Limits
		links int // links expected on disk when admitted
		// foldRefused: on darwin the names fold together and the extractor must refuse the tree.
		foldRefused bool
	}{
		{"chain at the cap of 256 is admitted", advChain(255), advLim(256), 255, false},
		{"link to a link inside the bundle", []ent{advLink("bin/a", "../d2d/b"), advLink("d2d/b", "../bin/a")}, advLim(8), 2, false},
		{"dangling link is data, not followed", []ent{advLink("bin/a", "missing")}, advLim(8), 1, false},
		{"NFC and NFD names are different on Linux, links stay links", []ent{advLink("bin/"+nfc, "../d2d"), advLink("bin/"+nfd, "../d2d")}, advLim(8), 2, true},
		{"file under a link whose name differs in normalization", []ent{advLink("bin/"+nfc, "../d2d"), {name: "bin/" + nfd + "/evil", body: "x"}}, advLim(8), 1, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// macOS temp dirs sit under /var, which is /private/var: resolve it so the prefix check compares like with like.
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			dst := filepath.Join(root, "new")
			err = ExtractTarGz(bytes.NewReader(mkTar(t, c.es)), dst, c.lim)
			if c.foldRefused && runtime.GOOS == "darwin" {
				if err == nil {
					t.Fatal("darwin folds the names: the extractor must refuse this tree")
				}
				if got, _ := os.ReadDir(root); len(got) != 0 {
					t.Errorf("something landed beside dst: %v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got, _ := os.ReadDir(root); len(got) != 1 {
				t.Errorf("something landed beside dst: %v", got)
			}
			n := 0
			filepath.WalkDir(dst, func(p string, d os.DirEntry, _ error) error {
				if d.Type()&os.ModeSymlink != 0 {
					n++
					return nil
				}
				if !d.IsDir() {
					if rp, err := filepath.EvalSymlinks(p); err != nil || !strings.HasPrefix(rp, dst) {
						t.Errorf("%s resolves outside dst: %q %v", p, rp, err)
					}
				}
				return nil
			})
			if n != c.links {
				t.Errorf("%d links on disk, want %d", n, c.links)
			}
		})
	}
}
