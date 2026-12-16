package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/watch"
)

// The action fixtures answer the app's POST verbs through the real handlers over stateful desks: the success path changes
// the next GET, the refusal path says the bot's words (card uifixture2).

type fxRig struct {
	t *testing.T
	h http.Handler
}

func newFxRig(t *testing.T, scenario, mercStart string) *fxRig {
	t.Helper()
	if err := setScenario(scenario, mercStart); err != nil {
		t.Fatal(err)
	}
	old := fxMercDelay
	fxMercDelay = 0
	t.Cleanup(func() { fxMercDelay = old; fxScenario, fxMercStart, vaultModeLast = "", "dead", "pop" })
	sim, err := watch.NewSim("sorceress", 0)
	if err != nil {
		t.Fatal(err)
	}
	sim.Step(30 * time.Second)
	for _, a := range []string{"Cold Plains", "Stony Field"} {
		if _, err := sim.Hub.GiveOrder(watch.OrderGo, a, 20); err != nil {
			t.Fatal(err)
		}
	}
	next := http.NewServeMux()
	next.Handle("/", sim.Hub.ViewHandler())
	next.HandleFunc(watch.GlanceRoute, glanceFixture(sim.Hub))
	h, err := newActionFx(sim.Hub, next)
	if err != nil {
		t.Fatal(err)
	}
	return &fxRig{t, h}
}

func (r *fxRig) do(method, path, body string) (int, map[string]any) {
	r.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, req)
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		r.t.Fatalf("%s %s: %d not JSON: %.200s", method, path, w.Code, w.Body)
	}
	return w.Code, m
}

func (r *fxRig) post(path, body string) (int, map[string]any) { return r.do("POST", path, body) }
func (r *fxRig) get(path string) map[string]any {
	c, m := r.do("GET", path, "")
	if c != 200 {
		r.t.Fatalf("GET %s: %d %v", path, c, m)
	}
	return m
}

func wantCode(t *testing.T, what string, got int, m map[string]any, status int, code string) {
	t.Helper()
	if got != status || (code != "" && m["code"] != code) {
		t.Fatalf("%s: %d %v, want %d %s", what, got, m, status, code)
	}
}

func TestActionFixtureMerc(t *testing.T) {
	r := newFxRig(t, "ok", "dead")
	if v := r.get("/api/merc"); v["state"] != "dead" || v["button"].(map[string]any)["enabled"] != true {
		t.Fatalf("dead merc: %v", v)
	}
	if c, m := r.post("/api/merc/revive", "{}"); c != 200 || m["ok"] != true {
		t.Fatalf("revive: %d %v", c, m)
	}
	if v := r.get("/api/merc"); v["state"] != "alive" || v["gold"].(float64) != 1240-fxRevive {
		t.Fatalf("after revive: %v", v)
	}
	c, m := r.post("/api/merc/claim", "{}")
	wantCode(t, "claim of a hired merc", c, m, 409, "state")
	if !strings.Contains(m["error"].(string), "free Rogue is not on offer") {
		t.Fatalf("claim words: %v", m)
	}

	r = newFxRig(t, "ok", "none")
	if c, m := r.post("/api/merc/claim", "{}"); c != 200 || m["ok"] != true {
		t.Fatalf("claim: %d %v", c, m)
	}
	if v := r.get("/api/merc"); v["state"] != "alive" {
		t.Fatalf("after claim: %v", v)
	}

	r = newFxRig(t, "refuse", "dead")
	c, m = r.post("/api/merc/revive", "{}")
	wantCode(t, "revive refused", c, m, 409, "state")
	if !strings.HasPrefix(m["error"].(string), "need ") {
		t.Fatalf("revive words: %v", m)
	}
}

func TestActionFixtureOrders(t *testing.T) {
	r := newFxRig(t, "ok", "")
	body := `{"kind":"go","area":"Dark Wood","minutes":10}`
	c, m := r.post("/api/orders", body)
	wantCode(t, "charter", c, m, 402, "charter-needed")
	ch, _ := m["charter"].(map[string]any)
	if ch["price"].(float64) != 20 || ch["text"] == "" {
		t.Fatalf("charter: %v", m)
	}
	c, m = r.post("/api/orders", `{"kind":"go","area":"Dark Wood","minutes":10,"approve":true}`)
	if c != 200 || m["ok"] != true {
		t.Fatalf("approved: %d %v", c, m)
	}
	if c, m = r.post("/api/orders", `{"kind":"go","area":"Burial Grounds","minutes":20,"replace":true}`); c != 200 {
		t.Fatalf("go now: %d %v", c, m)
	}
	if n := len(r.get("/api/glance")["needs"].([]any)); n == 0 {
		t.Fatal("glance lost every row")
	}
	for _, n := range r.get("/api/glance")["needs"].([]any) {
		if n.(map[string]any)["id"] == "raven" {
			t.Fatalf("the Blood Raven row stays after Go now")
		}
	}
	id := m["order"].(map[string]any)["id"].(float64)
	if c, m = r.post("/api/orders/cancel", `{"id":`+fmt.Sprint(int(id))+`}`); c != 200 {
		t.Fatalf("cancel: %d %v", c, m)
	}

	r = newFxRig(t, "refuse", "")
	c, m = r.post("/api/orders", `{"kind":"go","area":"Blood Moor","minutes":10}`)
	wantCode(t, "queue full", c, m, 409, "order-state")
	c, m = r.post("/api/orders", `{"kind":"go","area":"Black Marsh","minutes":10,"approve":true}`)
	wantCode(t, "no tally", c, m, 402, "insufficient")
}

func TestActionFixtureRepair(t *testing.T) {
	r := newFxRig(t, "ok", "")
	if g := r.get("/api/glance"); !hasNeed(g, "gear") {
		t.Fatalf("no gear row before the repair: %v", g["needs"])
	}
	if c, m := r.post("/api/repair/request", "{}"); c != 200 || m["ok"] != true {
		t.Fatalf("repair: %d %v", c, m)
	}
	if hasNeed(r.get("/api/glance"), "gear") {
		t.Fatal("the gear row stays after Repair now")
	}
	if v := r.get("/api/repair"); v["estimate"] != nil || v["worst"] != nil {
		t.Fatalf("gear still damaged: %v", v)
	}
	c, m := r.post("/api/repair/request", "{}")
	wantCode(t, "second repair", c, m, 409, "undamaged")

	r = newFxRig(t, "refuse", "")
	c, m = r.post("/api/repair/request", "{}")
	wantCode(t, "pact", c, m, 409, "pact")
	// the recorded glance rows post to /api/repair itself
	c, m = r.post("/api/repair", `{}`)
	wantCode(t, "alias", c, m, 409, "pact")
}

func hasNeed(g map[string]any, id string) bool {
	for _, n := range g["needs"].([]any) {
		if n.(map[string]any)["id"] == id {
			return true
		}
	}
	return false
}

func TestActionFixtureAutomation(t *testing.T) {
	r := newFxRig(t, "ok", "")
	on := func(id string) bool {
		for _, a := range r.get("/api/automation")["automations"].([]any) {
			if a.(map[string]any)["id"] == id {
				return a.(map[string]any)["on"].(bool)
			}
		}
		t.Fatalf("no automation %s", id)
		return false
	}
	if !on("auto_quests") {
		t.Fatal("auto_quests starts on")
	}
	if c, m := r.post("/api/automation/switch", `{"id":"auto_quests","on":false}`); c != 200 || m["ok"] != true {
		t.Fatalf("switch: %d %v", c, m)
	}
	if on("auto_quests") {
		t.Fatal("the switch did not flip")
	}
	c, m := r.post("/api/automation/switch", `{"id":"auto_equip","on":true}`)
	wantCode(t, "locked", c, m, 409, "locked")

	r = newFxRig(t, "refuse", "")
	c, m = r.post("/api/automation/switch", `{"id":"auto_quests","on":false}`)
	wantCode(t, "refused", c, m, 409, "locked")
}

func TestActionFixtureQuests(t *testing.T) {
	r := newFxRig(t, "ok", "")
	v := r.get("/api/quests")
	ch, _ := v["choice"].(map[string]any)
	if ch == nil {
		t.Fatalf("no item choice waiting: %.300v", v)
	}
	if c, m := r.post("/api/quests/mode", `{"mode":"farm"}`); c != 200 || m["ok"] != true {
		t.Fatalf("mode: %d %v", c, m)
	}
	if r.get("/api/quests")["mode"] != "farm" {
		t.Fatal("the mode did not change")
	}
	if c, m := r.post("/api/quests/den_of_evil/start", `{"chunk":""}`); c != 200 || m["ok"] != true {
		t.Fatalf("start: %d %v", c, m)
	}
	pick := `{"chunk":"` + ch["chunk"].(string) + `","item":101,"nonce":"` + ch["nonce"].(string) + `","confirm":true}`
	if c, m := r.post("/api/quests/"+ch["quest"].(string)+"/choose", pick); c != 200 && c != 202 || m["ok"] != true {
		t.Fatalf("choose: %d %v", c, m)
	}
	// hand in: tick the world until Den of Evil waits at Akara
	for i := 0; i < 12 && r.get("/api/quests")["awaiting"] == nil; i++ {
		r.fxTick()
	}
	if r.get("/api/quests")["awaiting"] == nil {
		t.Fatal("Den of Evil never reached its hand-in")
	}
	if c, m := r.post("/api/quests/den_of_evil/handin", `{"chunk":"clear_den"}`); c != 200 && c != 202 || m["ok"] != true {
		t.Fatalf("handin: %d %v", c, m)
	}

	r = newFxRig(t, "refuse", "")
	c, m := r.post("/api/quests/den_of_evil/start", `{}`)
	wantCode(t, "start", c, m, 409, "not_ready")
	c, m = r.post("/api/quests/mode", `{"mode":"farm"}`)
	wantCode(t, "mode", c, m, 409, "paused")
	c, m = r.post("/api/quests/den_of_evil/auto", `{"on":true}`)
	wantCode(t, "auto", c, m, 409, "auto_never")
	ch, _ = r.get("/api/quests")["choice"].(map[string]any)
	pick = `{"chunk":"` + ch["chunk"].(string) + `","item":101,"nonce":"` + ch["nonce"].(string) + `","confirm":true}`
	c, m = r.post("/api/quests/"+ch["quest"].(string)+"/choose", pick)
	wantCode(t, "pick", c, m, 409, "list_changed")
}

func (r *fxRig) fxTick() {
	r.t.Helper()
	r.h.(*actionFx).quests.tick(true)
}

func TestActionFixtureVault(t *testing.T) {
	r := newFxRig(t, "ok", "")
	vaultFixture()
	api := vaultAPIs["act"]
	if api == nil {
		t.Fatal("no act vault state")
	}
	post := func(route, body string) (int, map[string]any) {
		w := httptest.NewRecorder()
		rq := httptest.NewRequest("POST", route, strings.NewReader(body))
		rq.Header.Set("Content-Type", "application/json")
		api.PostHandler(watch.AnswerOptions{}, route).ServeHTTP(w, rq)
		var m map[string]any
		json.Unmarshal(w.Body.Bytes(), &m)
		return w.Code, m
	}
	list := func() (total int, ids map[string]string) {
		w := httptest.NewRecorder()
		api.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/api/vault?limit=200", nil))
		var v struct {
			Total int `json:"total"`
			Items []struct {
				ID   string `json:"id"`
				Code string `json:"code"`
				Name string `json:"name"`
				Pin  bool   `json:"pin"`
				Ok   bool   `json:"identified"`
			} `json:"items"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		ids = map[string]string{}
		for _, it := range v.Items {
			switch {
			case it.Pin:
				ids["pin"] = it.ID
			case it.Code == "cap" && ids["cap"] == "":
				ids["cap"] = it.ID
			case it.Code == "jew" && it.Ok && ids["jew"] == "":
				ids["jew"] = it.ID
			case !it.Ok && ids["unid"] == "":
				ids["unid"] = it.ID
			}
		}
		return v.Total, ids
	}
	total, ids := list()
	if total != 40 {
		t.Fatalf("total %d", total)
	}
	// Sell: the quote asks, the sale removes the record and pays the stash
	c, q := post(watch.VaultSellQuote, `{"ids":["`+ids["jew"]+`"]}`)
	if c != 200 || q["count"].(float64) != 1 || q["total"].(float64) <= 0 {
		t.Fatalf("quote: %d %v", c, q)
	}
	_, stash := fxWallet.get()
	c, m := post(watch.VaultSellRoute, `{"ids":["`+ids["jew"]+`"],"confirm":true,"orderId":"t1"}`)
	if c != 200 || m["sale"] == nil {
		t.Fatalf("sell: %d %v", c, m)
	}
	if n, _ := list(); n != total-1 {
		t.Fatalf("a sold item stays: %d of %d", n, total)
	}
	if _, after := fxWallet.get(); after != stash+int(q["total"].(float64)) {
		t.Fatalf("stash %d, want %d", after, stash+int(q["total"].(float64)))
	}
	// a pinned item is never sold
	c, q = post(watch.VaultSellQuote, `{"ids":["`+ids["pin"]+`"]}`)
	if c != 200 || q["count"].(float64) != 0 {
		t.Fatalf("pinned quote: %d %v", c, q)
	}
	// Equip: the piece leaves the vault and what was worn comes back
	total, _ = list()
	c, m = post(watch.VaultEquipRoute, `{"ids":["`+ids["cap"]+`"],"slot":"auto"}`)
	eq, _ := m["equipped"].([]any)
	if c != 200 || len(eq) != 1 || eq[0].(map[string]any)["slot"] != "head" {
		t.Fatalf("equip: %d %v", c, m)
	}
	if n, _ := list(); n != total {
		t.Fatalf("equip moved %d items, want the worn Skull Cap back (%d)", n, total)
	}
	// Identify with stash gold
	c, m = post(watch.VaultRevealGoldRoute, `{"ids":["`+ids["unid"]+`"],"confirm":true}`)
	if c != 200 || m["order"] == nil {
		t.Fatalf("identify: %d %v", c, m)
	}
	c, m = post(watch.VaultDiscardRoute, `{"ids":["`+ids["cap"]+`"],"confirm":true}`)
	if c != 200 && c != 409 {
		t.Fatalf("discard: %d %v", c, m)
	}

	// the refusal scenario: every verb answers with a reason and the store stays
	fxScenario = "refuse"
	total, ids = list()
	c, m = post(watch.VaultSellRoute, `{"ids":["`+ids["cap"]+`"],"confirm":true,"orderId":"t2"}`)
	if c != 409 || !strings.Contains(failedWhy(m), "no room in the stash") {
		t.Fatalf("sell refused: %d %v", c, m)
	}
	c, m = post(watch.VaultEquipRoute, `{"ids":["`+ids["cap"]+`"]}`)
	if c != 409 || !strings.Contains(failedWhy(m), "only a Paladin") {
		t.Fatalf("equip refused: %d %v", c, m)
	}
	c, m = post(watch.VaultRevealGoldRoute, `{"ids":["`+ids["unid"]+`"],"confirm":true}`)
	if c != 409 {
		t.Fatalf("identify refused: %d %v", c, m)
	}
	if n, _ := list(); n != total {
		t.Fatalf("a refused verb changed the vault: %d of %d", n, total)
	}
	_ = r
}

func failedWhy(m map[string]any) string {
	f, _ := m["failed"].([]any)
	if len(f) == 0 {
		return ""
	}
	return f[0].(map[string]any)["error"].(string)
}

// With no scenario only the two Unlocks reads are mounted: the frozen pictures keep their routes.
func TestActionFixtureOffByDefault(t *testing.T) {
	if err := setScenario("", ""); err != nil {
		t.Fatal(err)
	}
	next := http.NewServeMux()
	next.HandleFunc("/api/repair", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(`{"next":true}`)) })
	h, err := newActionFx(nil, next)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/repair", nil)) // only the two unlock routes are added
	if w.Body.String() != `{"next":true}` {
		t.Fatalf("a scenario-less run changed another route: %s", w.Body)
	}
	if setScenario("maybe", "") == nil || setScenario("ok", "away") == nil {
		t.Fatal("a bad flag is accepted")
	}
	fxScenario = ""
}

func TestUnlocksFixtureDefault(t *testing.T) {
	r := newFxRig(t, "", "")
	var on, off, locked int
	for _, a := range r.get("/api/automation")["automations"].([]any) {
		m := a.(map[string]any)
		switch {
		case m["unlocked"] != true:
			locked++
			if m["unlockText"] == "" || m["need"].(float64) <= m["have"].(float64) {
				t.Fatalf("locked row without condition or progress: %v", m)
			}
		case m["on"] == true:
			on++
		default:
			off++
		}
	}
	if on == 0 || off == 0 || locked == 0 {
		t.Fatalf("want on, off and locked rows, got %d %d %d", on, off, locked)
	}
	if n, _ := r.get("/api/unlocks/next")["next"].(map[string]any); n == nil || n["teaser"] == "" {
		t.Fatal("no next-unlock teaser")
	}
	req := httptest.NewRequest("GET", "/api/automation", nil)
	req.Header.Set("Referer", "http://x/watch/")
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, req)
	if w.Code != 404 {
		t.Fatalf("a Referer request must stay next's, got %d", w.Code)
	}
	r = newFxRig(t, "ok", "")
	if r.get("/api/unlocks/next")["next"] == nil {
		t.Fatal("scenario ok lacks the teaser")
	}
}

func TestActionFixtureCharacters(t *testing.T) {
	r := newFxRig(t, "ok", "")
	if v := r.get("/api/characters/rules"); len(v["classes"].([]any)) == 0 || v["name"] == nil {
		t.Fatalf("rules: %v", v)
	}
	// /api/plans takes the class NAME (watch/setupapi.go: cat.ForClass); the create body takes the class id (charsel.ClassByID, which also accepts the name)
	if v := r.get("/api/plans?class=Sorceress"); v["default"] == "" || len(v["plans"].([]any)) == 0 {
		t.Fatalf("plans: %v", v)
	}
	heroes := func() int { return len(r.get("/api/characters")["characters"].([]any)) }
	if heroes() != 3 {
		t.Fatalf("start: %d heroes", heroes())
	}
	if c, m := r.post("/api/characters", `{"name":"Newb","class":"sorceress","plan":"","hardcore":false}`); c != 200 || m["action"] != "create" {
		t.Fatalf("create: %d %v", c, m)
	}
	if v := r.get("/api/characters"); heroes() != 4 || v["active"] != "Newb" {
		t.Fatalf("after create: %v", v)
	}
	c, m := r.post("/api/characters", `{"name":"Newb","class":"sorceress"}`)
	wantCode(t, "duplicate", c, m, 409, "exists")
	c, m = r.post("/api/characters/delete", `{"name":"Newb","confirm":"Newb"}`)
	wantCode(t, "delete active", c, m, 409, "active")
	if c, m := r.post("/api/characters/switch", `{"name":"Zapp"}`); c != 200 || r.get("/api/characters")["active"] != "Zapp" {
		t.Fatalf("switch: %d %v", c, m)
	}
	c, m = r.post("/api/characters/delete", `{"name":"Arrow","confirm":"arrow"}`)
	wantCode(t, "confirm", c, m, 400, "confirm_mismatch")
	c, m = r.post("/api/characters/delete", `{"name":"Arrow","confirm":"Arrow"}`)
	if c != 200 || m["archive"] == "" {
		t.Fatalf("delete: %d %v", c, m)
	}
	if v := r.get("/api/characters"); heroes() != 3 || len(v["deleted"].([]any)) != 1 {
		t.Fatalf("after delete: %v", v)
	}
	if c, m := r.post("/api/characters/restore", `{"archive":"`+m["archive"].(string)+`"}`); c != 200 || heroes() != 4 {
		t.Fatalf("restore: %d %v", c, m)
	}
	c, m = r.post("/api/characters", `{"name":"Bad1","class":"sorceress"}`)
	wantCode(t, "name", c, m, 400, "bad_name")
	c, m = r.post("/api/characters", `{"name":"Okay","class":"monk"}`)
	wantCode(t, "class", c, m, 400, "bad_class")
}

func TestActionFixtureCharactersRefuse(t *testing.T) {
	r := newFxRig(t, "refuse", "")
	if v := r.get("/api/characters"); v["caps"].(map[string]any)["create"] != false {
		t.Fatalf("caps: %v", v["caps"])
	}
	for path, body := range map[string]string{
		"/api/characters":         `{"name":"Newb","class":"sorceress"}`,
		"/api/characters/switch":  `{"name":"Zapp"}`,
		"/api/characters/delete":  `{"name":"Zapp","confirm":"Zapp"}`,
		"/api/characters/restore": `{"archive":"Zapp@20261114T120000Z"}`,
	} {
		c, m := r.post(path, body)
		wantCode(t, path, c, m, 409, "measured_run")
		if !strings.Contains(m["error"].(string), "a measured run never changes characters") {
			t.Fatalf("%s words: %v", path, m)
		}
	}
	if n := len(r.get("/api/characters")["characters"].([]any)); n != 3 {
		t.Fatalf("a refusal changed the roster: %d", n)
	}
}
