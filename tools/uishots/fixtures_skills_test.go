package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// GET /api/skills is the real handler over the fake tables, for the viewer's class (Paladin when the class is unknown), and the page
// routes answer too.
func TestSkillsFixture(t *testing.T) {
	for _, c := range []struct{ class, name, code string }{{"paladin", "Paladin", "pal"}, {"sorceress", "Sorceress", "sor"}, {"", "Paladin", "pal"}} {
		m := http.NewServeMux()
		mountSkills(m, c.class)
		w := httptest.NewRecorder()
		m.ServeHTTP(w, httptest.NewRequest("GET", "/api/skills", nil))
		if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "json") {
			t.Fatalf("%q: %d %v", c.class, w.Code, w.Header())
		}
		var v struct {
			Schema string `json:"schema"`
			Class  string `json:"class"`
			Trees  []any  `json:"trees"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatalf("%q: %v", c.class, err)
		}
		if v.Schema != "watch.skills/1" || len(v.Trees) != 3 || !strings.Contains(w.Body.String(), c.name) {
			t.Errorf("%q: schema %q, %d trees, want %s: %.200s", c.class, v.Schema, len(v.Trees), c.name, w.Body)
		}
		p := httptest.NewRecorder()
		m.ServeHTTP(p, httptest.NewRequest("GET", "/watch/skills", nil))
		if p.Code != 200 || !strings.Contains(p.Header().Get("Content-Type"), "html") {
			t.Errorf("%q page: %d", c.class, p.Code)
		}
	}
}
