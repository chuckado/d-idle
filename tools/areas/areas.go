// Package areas reads the area manifest (areas.tsv) and the lane manifest it
// sits under. An area is the second level under a lane, "<lane>/<name>"
// (bot/vault): the set of paths one focused session works in. The numbers
// behind the split come from areagraph.py in this directory; the rules a
// closed area keeps are checked by the tests of this package.
package areas

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// Rule is one manifest line: a path prefix and what it maps to.
type Rule struct {
	Prefix string
	Value  string
	Note   string
}

// Load reads a tab-separated manifest. Blank lines and lines that start with
// "#" are skipped. Rules come back longest prefix first, so the first match
// wins.
func Load(path string) ([]Rule, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rules []Rule
	for i, line := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) < 2 || f[0] == "" || f[1] == "" {
			return nil, fmt.Errorf("%s:%d: want <prefix><TAB><value>, got %q", path, i+1, line)
		}
		r := Rule{Prefix: f[0], Value: f[1]}
		if len(f) > 2 {
			r.Note = f[2]
		}
		rules = append(rules, r)
	}
	sort.SliceStable(rules, func(i, j int) bool { return len(rules[i].Prefix) > len(rules[j].Prefix) })
	return rules, nil
}

// LaneOf is the lane manifest's matcher: an exact file, or a tree prefix that
// ends in "/". It returns "" when no rule matches.
func LaneOf(lanes []Rule, path string) string {
	for _, r := range lanes {
		if path == r.Prefix || (strings.HasSuffix(r.Prefix, "/") && strings.HasPrefix(path, r.Prefix)) {
			return r.Value
		}
	}
	return ""
}

// AreaOf is the area manifest's matcher: the longest plain prefix, which may
// end inside a file name. A path no area claims is "<lane>/-".
func AreaOf(areas, lanes []Rule, path string) string {
	for _, r := range areas {
		if strings.HasPrefix(path, r.Prefix) {
			return r.Value
		}
	}
	return LaneOf(lanes, path) + "/-"
}

// PackageArea is the area of a package directory (slash path relative to the
// module root, no trailing slash).
func PackageArea(areas, lanes []Rule, dir string) string {
	return AreaOf(areas, lanes, dir+"/")
}
