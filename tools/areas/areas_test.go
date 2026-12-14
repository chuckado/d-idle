package areas

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const module = "d2lod-bot/"

var codeLanes = map[string]bool{"ui": true, "api": true, "bot": true, "core": true, "lab": true, "ship": true, "ops": true}

func root(t *testing.T) string {
	t.Helper()
	r, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// manifests loads areas.tsv and the lane manifest: tools/lanes/lanes.tsv once
// it exists, the draft of the lanes proposal until then.
func manifests(t *testing.T) (areas, lanes []Rule) {
	t.Helper()
	areas, err := Load("areas.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"tools/lanes/lanes.tsv", "docs/research/lane-drafts/lanes-draft.tsv"} {
		if lanes, err = Load(filepath.Join(root(t), filepath.FromSlash(p))); err == nil {
			return areas, lanes
		}
	}
	t.Skip("no lane manifest (tools/lanes/lanes.tsv or the draft): the area checks need it")
	return nil, nil
}

// packages maps every Go package directory under the code trees to the
// module packages it imports (production and test files, every platform).
func packages(t *testing.T) map[string]map[string]bool {
	t.Helper()
	r := root(t)
	out := map[string]map[string]bool{}
	fset := token.NewFileSet()
	for _, top := range []string{"internal", "data", "cmd", "tools", "apps", "deploy", "release", "web"} {
		err := filepath.WalkDir(filepath.Join(r, top), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if n := d.Name(); n == "testdata" || n == "node_modules" || strings.HasPrefix(n, ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(p, ".go") {
				return nil
			}
			f, err := parser.ParseFile(fset, p, nil, parser.ImportsOnly)
			if err != nil {
				return nil // not this test's business; the compiler reports it
			}
			rel, _ := filepath.Rel(r, filepath.Dir(p))
			dir := filepath.ToSlash(rel)
			if out[dir] == nil {
				out[dir] = map[string]bool{}
			}
			for _, im := range f.Imports {
				s, _ := strconv.Unquote(im.Path.Value)
				if strings.HasPrefix(s, module) {
					out[dir][strings.TrimPrefix(s, module)] = true
				}
			}
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
	return out
}

func TestManifestIsWellFormed(t *testing.T) {
	areas, lanes := manifests(t)
	r := root(t)
	seen := map[string]bool{}
	for _, a := range areas {
		if seen[a.Prefix] {
			t.Errorf("areas.tsv: prefix %q is listed twice", a.Prefix)
		}
		seen[a.Prefix] = true
		lane, name, ok := strings.Cut(a.Value, "/")
		if !ok || !codeLanes[lane] || name == "" {
			t.Errorf("areas.tsv: %q maps to %q, want <lane>/<name> with a code lane", a.Prefix, a.Value)
			continue
		}
		// Every line must claim something, and what it claims must be in the
		// lane it names: an area never moves a path to another lane.
		var claimed []string
		if strings.HasSuffix(a.Prefix, "/") {
			if st, err := os.Stat(filepath.Join(r, filepath.FromSlash(a.Prefix))); err == nil && st.IsDir() {
				claimed = []string{a.Prefix + "x.go"}
			}
		} else {
			m, _ := filepath.Glob(filepath.Join(r, filepath.FromSlash(a.Prefix)) + "*")
			for _, p := range m {
				rel, _ := filepath.Rel(r, p)
				claimed = append(claimed, filepath.ToSlash(rel))
			}
		}
		if len(claimed) == 0 {
			t.Errorf("areas.tsv: prefix %q matches no file (a dead line: remove it or fix the path)", a.Prefix)
		}
		for _, p := range claimed {
			if got := LaneOf(lanes, p); got != lane {
				t.Errorf("areas.tsv: %q puts %s in area %s, but the lane manifest puts it in lane %q", a.Prefix, p, a.Value, got)
			}
		}
	}
}

// Every Go package of the bot lane belongs to an area: a new package must be
// placed, so "where does this go" is answered when it is created.
func TestEveryBotPackageHasAnArea(t *testing.T) {
	areas, lanes := manifests(t)
	for dir := range packages(t) {
		if LaneOf(lanes, dir+"/x.go") != "bot" {
			continue
		}
		if a := PackageArea(areas, lanes, dir); strings.HasSuffix(a, "/-") {
			t.Errorf("package %s is in the bot lane but in no area: add a line to tools/areas/areas.tsv", dir)
		}
	}
}
