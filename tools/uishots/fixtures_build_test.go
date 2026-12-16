package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBuildFixtureOK(t *testing.T) {
	r := newFxRig(t, "ok", "dead")
	v := r.get("/api/hero/build")
	st := v["state"].(map[string]any)
	if st["locked"] == true || len(v["builds"].([]any)) == 0 {
		t.Fatalf("fresh hero: %v", st)
	}
	first := v["builds"].([]any)[0].(map[string]any)["name"].(string)
	other := v["builds"].([]any)[1].(map[string]any)["name"].(string)
	if c, m := r.post("/api/hero/build", `{"build":"`+first+`"}`); c != 200 || m["ok"] != true {
		t.Fatalf("choose: %d %v", c, m)
	}
	st = r.get("/api/hero/build")["state"].(map[string]any)
	if st["locked"] != true || st["build"] != first {
		t.Fatalf("after choose: %v", st)
	}
	if c, m := r.post("/api/hero/build", `{"build":"`+other+`"}`); c != 409 || m["code"] != "locked" {
		t.Fatalf("second choose: %d %v", c, m)
	}
	c, m := r.post("/api/respec", `{"build":"`+other+`","confirm":false,"spend":"free"}`)
	wantCode(t, "respec unconfirmed", c, m, 409, "confirm")
	if c, m := r.post("/api/respec", `{"build":"`+other+`","confirm":true,"spend":"free"}`); c != 200 || m["ok"] != true {
		t.Fatalf("respec: %d %v", c, m)
	}
	sw := r.get("/api/hero/build")["respec"].(map[string]any)["switch"].(map[string]any)
	if sw["legal"] == true || !strings.Contains(sw["why"].(string), "already running") {
		t.Fatalf("after respec: %v", sw)
	}
}

func TestBuildFixtureRefuse(t *testing.T) {
	r := newFxRig(t, "refuse", "dead")
	v := r.get("/api/hero/build")
	if v["state"].(map[string]any)["locked"] != true {
		t.Fatalf("refuse hero is locked: %v", v["state"])
	}
	other := v["builds"].([]any)[len(v["builds"].([]any))-1].(map[string]any)["name"].(string)
	c, m := r.post("/api/hero/build", `{"build":"`+other+`"}`)
	wantCode(t, "choose", c, m, 409, "locked")
	c, m = r.post("/api/respec", `{"build":"`+other+`","confirm":true,"spend":"free"}`)
	wantCode(t, "respec", c, m, 409, "not_now")
	if !strings.Contains(m["reason"].(string), "free respec is used") {
		t.Fatalf("respec words: %v", m)
	}
}

func TestBuildFixtureRefererKeepsFrozen(t *testing.T) {
	r := newFxRig(t, "ok", "dead")
	req := httptest.NewRequest("GET", "/api/hero/build", nil)
	req.Header.Set("Referer", "http://x/watch/points?tab=build")
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, req)
	// the test rig's next handler has no build route: the point is the stateful desk is not asked
	if w.Code == http.StatusOK && strings.Contains(w.Body.String(), `"Fixture"`) {
		t.Fatalf("referer GET reached the stateful desk: %s", w.Body)
	}
}
