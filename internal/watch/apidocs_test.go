package watch

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// docs/watch-api.md lists the needs kinds, the refusal codes and the vault query parameters; these tests walk the code that
// produces them and fail when one is missing from the doc.

func docText(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../docs/watch-api.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// grepFiles returns the first group of re over every non-test Go file under the globs.
func grepFiles(t *testing.T, re *regexp.Regexp, globs ...string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, g := range globs {
		files, _ := filepath.Glob(g)
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range re.FindAllStringSubmatch(string(b), -1) {
				out[m[1]] = f
			}
		}
	}
	return out
}

func mustList(t *testing.T, doc string, found map[string]string, what string, min int) {
	t.Helper()
	if len(found) < min {
		t.Errorf("%s: the walk found only %d (%v); the pattern is stale", what, len(found), found)
	}
	for k, f := range found {
		if !strings.Contains(doc, "`"+k+"`") {
			t.Errorf("%s %q (%s) is missing from docs/watch-api.md", what, k, f)
		}
	}
}

func TestDocNeedsKinds(t *testing.T) {
	re := regexp.MustCompile(`(?s)(?:GlanceNeed|NeedRow)\{[^}]*?Kind: *"([a-z_]+)"`)
	found := grepFiles(t, re, "../../cmd/d2bot/*.go", "*.go", "../questboard/*.go")
	mustList(t, docText(t), found, "needs kind", 10)
}

func TestDocRefusalCodes(t *testing.T) {
	doc := docText(t)
	mustList(t, doc, grepFiles(t, regexp.MustCompile(`(?:withCode\(r, |Code: *)"([a-z-]+)"`), "http_answer.go"), "answer code", 5)
	mustList(t, doc, grepFiles(t, regexp.MustCompile(`fail\(http\.Status\w+, "([a-z-]+)"`), "http_answer.go"), "gate code", 5)
	mustList(t, doc, grepFiles(t, regexp.MustCompile(`no\((?:\d+|http\.Status\w+), "([a-z_]+)"`), "../charsel/*.go"), "characters code", 15)
}

func TestDocVaultQueryParams(t *testing.T) {
	re := regexp.MustCompile(`(?:get|num|flag)\("([A-Za-z]+)"`)
	found := grepFiles(t, re, "vaultapi.go")
	delete(found, "") // none expected
	mustList(t, docText(t), found, "vault query parameter", 12)
}
