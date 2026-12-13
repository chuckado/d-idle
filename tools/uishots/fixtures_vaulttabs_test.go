package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

// The tab states of the vault fixture answer with the tabs block and the layout their comment says.
func TestVaultTabsFixtures(t *testing.T) {
	h := vaultFixture()
	for _, c := range []struct {
		mode         string
		shelfAtLeast int
		shelfAtMost  int
	}{{"tabs", 1, 39}, {"tabs-shelf", 40, 40}, {"tabs-full", 0, 39}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/vault?vault="+c.mode+"&limit=1", nil))
		var v struct {
			Tabs *struct {
				Version uint64 `json:"version"`
				Shelf   int    `json:"shelf"`
				Tabs    []struct {
					ID     string            `json:"id"`
					Used   int               `json:"used"`
					Places []json.RawMessage `json:"places"`
				} `json:"tabs"`
			} `json:"tabs"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || v.Tabs == nil {
			t.Fatalf("%s: no tabs block (%v): %.200s", c.mode, err, w.Body)
		}
		if len(v.Tabs.Tabs) != 4 || v.Tabs.Tabs[0].ID != "main" {
			t.Fatalf("%s: tabs %+v", c.mode, v.Tabs.Tabs)
		}
		if v.Tabs.Shelf < c.shelfAtLeast || v.Tabs.Shelf > c.shelfAtMost {
			t.Fatalf("%s: shelf %d want %d..%d", c.mode, v.Tabs.Shelf, c.shelfAtLeast, c.shelfAtMost)
		}
		placed := 0
		for _, tb := range v.Tabs.Tabs {
			placed += len(tb.Places)
		}
		if placed+v.Tabs.Shelf != 40 {
			t.Fatalf("%s: placed %d + shelf %d is not 40", c.mode, placed, v.Tabs.Shelf)
		}
		if c.mode == "tabs" && v.Tabs.Tabs[0].Used == 0 {
			t.Fatalf("%s: Main is empty", c.mode)
		}
	}
}

// tabs-art: every placed record carries an icon name and a name on its place (a dimmed place draws them), and the art route the
// page asks serves the placeholder picture (never game art) when the page's address names fx=vaultart.
func TestVaultTabsArtFixture(t *testing.T) {
	h := vaultFixture()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/vault?vault=tabs-art&limit=1", nil))
	var v struct {
		Tabs struct {
			Tabs []struct {
				Places []struct{ Code, Name, Art string } `json:"places"`
			} `json:"tabs"`
		} `json:"tabs"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || len(v.Tabs.Tabs) == 0 {
		t.Fatalf("%v: %.200s", err, w.Body)
	}
	n := 0
	for _, tb := range v.Tabs.Tabs {
		for _, p := range tb.Places {
			n++
			if p.Art != "inv"+p.Code || p.Name == "" || p.Name == p.Code {
				t.Errorf("place %+v", p)
			}
		}
	}
	if n == 0 {
		t.Fatal("no places")
	}
	r := httptest.NewRequest("GET", "/watch/art/item-invqui.png", nil)
	r.Header.Set("Referer", "http://x/watch/vault?vault=tabs-art&fx=vaultart")
	w = httptest.NewRecorder()
	if !artFor(w, r) || w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("art route: %d %s", w.Code, w.Header().Get("Content-Type"))
	}
}

// The Flutter app has no Referer but a token header: the art route serves it; a bare request with neither stays 404.
func TestArtForFlutterApp(t *testing.T) {
	get := func(auth string) int {
		r := httptest.NewRequest("GET", "/watch/art/item-invqui.png", nil)
		if auth != "" {
			r.Header.Set("Authorization", auth)
		}
		w := httptest.NewRecorder()
		if !artFor(w, r) {
			return 404
		}
		return w.Code
	}
	if c := get("Bearer x"); c != 200 {
		t.Errorf("with a token header: %d", c)
	}
	if c := get(""); c != 404 {
		t.Errorf("without Referer and token: %d", c)
	}
}
