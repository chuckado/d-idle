package watch

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// Shape goldens of the routes a native client reads (card apigolden, A2 of docs/research/flutter-client-api-gaps-2026-12-10.md).
// A golden lists every JSON path of a reply with its type ("hero.name:string"; array elements are "[]"). A reply that drops a
// listed path or changes its type fails the test; a path that is new is allowed (additive changes only). UPDATE_CONTRACT=1
// rewrites the files; read the diff before committing it. Values are never compared, only the shape.

func jsonShape(t *testing.T, body []byte) []string {
	t.Helper()
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatalf("not JSON: %v: %s", err, body)
	}
	set := map[string]bool{}
	var walk func(p string, v any)
	walk = func(p string, v any) {
		switch x := v.(type) {
		case map[string]any:
			set[p+":object"] = true
			for k, e := range x {
				walk(p+"."+k, e)
			}
		case []any:
			set[p+":array"] = true
			for _, e := range x {
				walk(p+"[]", e)
			}
		case string:
			set[p+":string"] = true
		case float64:
			set[p+":number"] = true
		case bool:
			set[p+":bool"] = true
		case nil:
			set[p+":null"] = true
		}
	}
	walk("", v)
	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func checkShape(t *testing.T, name string, body []byte) {
	t.Helper()
	got := jsonShape(t, body)
	file := filepath.Join("testdata", "contract", name+".shape")
	if os.Getenv("UPDATE_CONTRACT") == "1" {
		if err := os.WriteFile(file, []byte(strings.Join(got, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("no golden %s (UPDATE_CONTRACT=1 writes it): %v", file, err)
	}
	have := map[string]bool{}
	for _, s := range got {
		have[s] = true
	}
	for _, want := range strings.Fields(string(b)) {
		if !have[want] {
			t.Errorf("%s: the reply lost %s (a required path of the contract)", name, want)
		}
	}
}

func TestContractShapesConfigAndHero(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		r := newRig(t, class)
		checkShape(t, "config-"+class, r.get("/api/config", nil).Body.Bytes())
		w := r.get("/api/hero", nil)
		if w.Code != 200 {
			t.Fatalf("%s: /api/hero %d", class, w.Code)
		}
		checkShape(t, "hero-"+class, w.Body.Bytes())
	}
}

func TestContractShapeEventsTranscript(t *testing.T) {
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
					return strings.TrimPrefix(l, prefix)
				}
			case <-time.After(3 * time.Second):
				t.Fatalf("no %q line", prefix)
			}
		}
	}
	if next("event: ") != "hello" {
		t.Fatal("first event is not hello")
	}
	hello := next("data: ")
	r.must("/api/orders", map[string]any{"kind": "fight", "minutes": 5})
	if next("event: ") != "change" {
		t.Fatal("no change event")
	}
	change := next("data: ")
	checkShape(t, "events-hello", []byte(hello))
	checkShape(t, "events-change", []byte(change))
}

func TestContractShapesVault(t *testing.T) {
	r := newTabsRig(t)
	for _, tc := range []struct {
		name string
		on   bool
	}{{"vault-tabs-on", true}, {"vault-tabs-off", false}} {
		*r.on = tc.on
		list := rawGet(t, r.a, "/api/vault")
		checkShape(t, tc.name, list)
		var v struct {
			Items []struct {
				ID string `json:"id"`
			} `json:"items"`
		}
		if err := json.Unmarshal(list, &v); err != nil || len(v.Items) == 0 {
			t.Fatalf("%s: no rows: %v %s", tc.name, err, list)
		}
		path := "/api/vault/item/" + v.Items[0].ID
		checkShape(t, "vault-item-"+strings.TrimPrefix(tc.name, "vault-"), rawGet(t, r.a, path))
	}
}

// A config reply from an engine older than the handshake has no contract fields: it must still parse, and the client
// reads the missing fields as contract 0 (docs/research/flutter-client-api-gaps-2026-12-10.md section 5, rule 3).
func TestOldConfigFixtureStillParses(t *testing.T) {
	old := `{"schema":"watch.config/1","answerBase":"http://x","fadeSec":8,"build":"0.1.5"}`
	var v ConfigView
	if err := json.Unmarshal([]byte(old), &v); err != nil {
		t.Fatal(err)
	}
	if v.Schema != "watch.config/1" || v.FadeSec != 8 || v.Contract != "" || v.ContractMin != "" {
		t.Errorf("old fixture parsed as %+v", v)
	}
}
