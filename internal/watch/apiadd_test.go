package watch

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	item "d2lod-bot/internal/status"
)

// The additive API of the native client (docs/watch.md "Native client additions"). Every check reads the reply as a
// generic JSON tree, so the tests compile on a tree without the fields and fail there at run time.

func jsonPath(t *testing.T, body []byte, path ...string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatalf("not JSON: %v: %s", err, body)
	}
	for _, p := range path {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[p]
	}
	return v
}

func TestConfigCarriesContract(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		r := newRig(t, class)
		b := r.get("/api/config", nil).Body.Bytes()
		if got := jsonPath(t, b, "contract"); got != "1.4" {
			t.Errorf("%s: contract %v, want 1.4", class, got)
		}
		if got := jsonPath(t, b, "contractMin"); got != "1.0" {
			t.Errorf("%s: contractMin %v", class, got)
		}
		if jsonPath(t, b, "schema") != "watch.config/1" || jsonPath(t, b, "fadeSec") == nil {
			t.Errorf("%s: old fields changed: %s", class, b)
		}
	}
}

func TestSSEChangeCarriesTopics(t *testing.T) {
	r := newRig(t, "paladin")
	srv := httptest.NewServer(r.view)
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	lines := make(chan string, 64)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	next := func(prefix string) string {
		t.Helper()
		for {
			select {
			case l, ok := <-lines:
				if !ok {
					t.Fatalf("stream ended before %q", prefix)
				}
				if strings.HasPrefix(l, prefix) {
					return l
				}
			case <-time.After(3 * time.Second):
				t.Fatalf("no %q line", prefix)
			}
		}
	}
	next("data:") // hello
	r.must("/api/orders", map[string]any{"kind": "fight", "minutes": 5})
	next("event: change")
	data := strings.TrimPrefix(next("data:"), "data: ")
	if jsonPath(t, []byte(data), "schema") != "watch.event/1" || jsonPath(t, []byte(data), "seq") == nil {
		t.Fatalf("old fields changed: %s", data)
	}
	topics, _ := jsonPath(t, []byte(data), "topics").([]any)
	var got []string
	for _, x := range topics {
		got = append(got, x.(string))
	}
	if !strings.Contains(strings.Join(got, ","), "orders") {
		t.Errorf("topics %v, want orders among them: %s", got, data)
	}
}

func TestVaultDetailCarriesTipView(t *testing.T) {
	s := testVault(t, 10, 100)
	a := vaultAPI(s, true)
	d := a.desk()
	d.Tip = func(in VaultTipIn) VaultTip {
		return VaultTip{Base: &item.ItemBase{Name: "Broad Sword", MinDam: 7, MaxDam: 14, Speed: 10, ReqStr: 48, ReqLvl: 5}, Sell: 40}
	}
	a.Bind(*d)
	_, v := getVault(t, a, "/api/vault")
	id := v.Items[0].ID
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/api/vault/item/"+url.PathEscape(id), nil))
	b := w.Body.Bytes()
	if jsonPath(t, b, "tipView", "title") == nil {
		t.Fatalf("no tipView: %s", b)
	}
	text := ""
	lines, _ := jsonPath(t, b, "tipView", "lines").([]any)
	for _, l := range lines {
		m := l.(map[string]any)
		text += m["k"].(string) + ":" + m["t"].(string) + "|"
	}
	for _, want := range []string{"base:One-Hand damage: 7 to 14", "base:Base weapon speed: 10", "req:Required strength: 48", "req:Required level: 5"} {
		if !strings.Contains(text, want) {
			t.Errorf("tip lacks %q: %s", want, text)
		}
	}
	if cls, _ := jsonPath(t, b, "tipView", "cls").(string); !strings.HasPrefix(cls, "q-") || jsonPath(t, b, "tipView", "badges") == nil {
		t.Errorf("cls %q: %s", cls, b)
	}
	// old fields unchanged
	if jsonPath(t, b, "item", "id") != id || jsonPath(t, b, "actions", "pin") == nil {
		t.Errorf("old fields: %s", b)
	}
}

// The words the board serves are the page's own: node runs panel.js (captionOf, stripModel with no local state) on the
// same view and Go must say the same. Skipped without node.
func TestQuestWordsMatchThePage(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	panel, _ := filepath.Abs("web/panels/quest-board/panel.js")
	script := filepath.Join(t.TempDir(), "w.mjs")
	os.WriteFile(script, []byte(`import { stripModel, captionOf, resetShared } from `+jsonString(panel)+`;
let s = ''; process.stdin.on('data', (d) => s += d).on('end', () => {
  const out = JSON.parse(s).map((v) => { resetShared(); const m = stripModel(v); return { caption: captionOf(v), strip: { kind: m.kind, label: m.label, head: m.head, sub: m.sub } }; });
  console.log(JSON.stringify(out));
});`), 0o644)
	var views []json.RawMessage
	for _, class := range []string{"Sorceress", "Paladin"} {
		r := newQuestRig(t, class, 6)
		views = append(views, json.RawMessage(r.get()))
		r.do("/api/quests/den_of_evil/start", `{}`)
		r.tick(1)
		views = append(views, json.RawMessage(r.get()))
		r.tick(3)
		views = append(views, json.RawMessage(r.get()))
		r2 := newQuestRig(t, class, 1)
		views = append(views, json.RawMessage(r2.get()))
	}
	in, _ := json.Marshal(views)
	cmd := exec.Command(node, script)
	cmd.Stdin = strings.NewReader(string(in))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("node: %v", err)
	}
	var want []map[string]any
	if err := json.Unmarshal(out, &want); err != nil || len(want) != len(views) {
		t.Fatalf("node output %s: %v", out, err)
	}
	kinds := map[string]bool{}
	for i, raw := range views {
		got := jsonPath(t, raw, "words")
		if got == nil {
			t.Fatalf("view %d: the route serves no words", i)
		}
		if k, _ := jsonPath(t, raw, "words", "strip", "kind").(string); k != "" {
			kinds[k] = true
		}
		g, _ := json.Marshal(got)
		w, _ := json.Marshal(want[i])
		if string(g) != string(w) {
			t.Errorf("view %d: go %s, page %s", i, g, w)
		}
	}
	for _, k := range []string{"offer", "running", "awaiting"} {
		if !kinds[k] {
			t.Errorf("no fixture reached %q (%v)", k, kinds)
		}
	}
}

func jsonString(s string) string { b, _ := json.Marshal(s); return string(b) }
