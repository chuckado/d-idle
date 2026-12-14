package areas

import (
	"sort"
	"strings"
	"testing"
)

// isLibrary: rule 2 binds libraries only; mains under cmd/ and tools/ wire areas together by design.
func isLibrary(dir string) bool {
	return strings.HasPrefix(dir, "internal/") || strings.HasPrefix(dir, "data/")
}

// The closed areas of rules.tsv keep their two rules; allow.tsv lists the
// edges that break them today and may only shrink.
func TestClosedAreasKeepTheirImportRules(t *testing.T) {
	areas, lanes := manifests(t)
	rules, err := Load("rules.tsv")
	if err != nil {
		t.Fatal(err)
	}
	allowed, err := Load("allow.tsv")
	if err != nil {
		t.Fatal(err)
	}
	allow := map[string]bool{}
	for _, a := range allowed {
		if a.Note == "" {
			t.Errorf("allow.tsv: %s -> %s has no reason (third column)", a.Prefix, a.Value)
		}
		allow[a.Prefix+" -> "+a.Value] = false
	}
	pk := packages(t)
	areaOf := func(dir string) string { return PackageArea(areas, lanes, dir) }
	var bad []string
	for _, rule := range rules {
		area := rule.Prefix
		lane, _, _ := strings.Cut(area, "/")
		may := map[string]bool{area: true}
		for _, m := range strings.Split(rule.Value, ",") {
			may[strings.TrimSpace(m)] = true
		}
		members := 0
		for dir, imports := range pk {
			from := areaOf(dir)
			if from == area {
				members++
			}
			for q := range imports {
				to := areaOf(q)
				toLane, _, _ := strings.Cut(to, "/")
				edge := dir + " -> " + q
				var why string
				switch {
				case from == area && !may[to] && !may[toLane]:
					why = "rule 1: " + area + " may import only " + rule.Value + " and itself, and " + q + " is " + to
				case to == area && from != area && isLibrary(dir) && strings.HasPrefix(from, lane+"/"):
					why = "rule 2: " + dir + " (" + from + ") is a library of the same lane and reaches into " + area
				default:
					continue
				}
				if _, ok := allow[edge]; ok {
					allow[edge] = true
					continue
				}
				bad = append(bad, edge+"\n      "+why)
			}
		}
		if members == 0 {
			t.Errorf("rules.tsv: area %s has no package (see areas.tsv)", area)
		}
	}
	sort.Strings(bad)
	for _, b := range bad {
		t.Errorf("new import edge across a closed area:\n    %s\n      Use what the area already exports, move the code, or (with a reason in your card) add the line to tools/areas/allow.tsv.", b)
	}
	for edge, used := range allow {
		if !used {
			t.Errorf("allow.tsv: %s no longer exists or no longer breaks a rule: delete the line (the list only shrinks)", edge)
		}
	}
}
