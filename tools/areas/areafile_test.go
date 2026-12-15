package areas

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// maxAreaFileLines keeps an area file a one-screen brief. A longer file is a
// sign that docs are being copied into it instead of linked.
const maxAreaFileLines = 60

var codeSpan = regexp.MustCompile("`([^`]+)`")

// Every closed area has its instruction file at lanes/<lane>/<name>/CLAUDE.md,
// short, and every repository path it names exists: a file that points a
// session at a path that moved is worse than no file.
func TestClosedAreasHaveATrueAreaFile(t *testing.T) {
	rules, err := Load("rules.tsv")
	if err != nil {
		t.Fatal(err)
	}
	r := root(t)
	for _, rule := range rules {
		rel := "lanes/" + rule.Prefix + "/CLAUDE.md"
		b, err := os.ReadFile(filepath.Join(r, filepath.FromSlash(rel)))
		if err != nil {
			t.Errorf("area %s has rules but no area file: %v", rule.Prefix, err)
			continue
		}
		if n := strings.Count(string(b), "\n"); n > maxAreaFileLines {
			t.Errorf("%s has %d lines, the limit is %d: link to docs instead of copying them", rel, n, maxAreaFileLines)
		}
		for _, m := range codeSpan.FindAllStringSubmatch(string(b), -1) {
			p := m[1]
			if strings.ContainsAny(p, " <>|$") || !strings.Contains(p, "/") || !repoTop[strings.SplitN(p, "/", 2)[0]] {
				continue // a command, a knob, a branch name: not a path of this repository
			}
			matches, _ := filepath.Glob(filepath.Join(r, filepath.FromSlash(p)))
			if len(matches) == 0 {
				t.Errorf("%s names `%s`, which does not exist", rel, p)
			}
		}
	}
}

var repoTop = map[string]bool{"internal": true, "cmd": true, "data": true, "docs": true, "tools": true, "ui": true, "lanes": true, "web": true, "apps": true, "deploy": true, "release": true, "packaging": true}
