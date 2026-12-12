package watch

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/vault"
)

// Second batch of the additive native-client API (docs/watch.md "Native client additions", contract 1.2). The checks read
// JSON as generic trees or poll real routes, so they compile on a tree without the additions and fail there at run time.

// sseReader reads the data lines of /api/events of a running funRig.
type sseReader struct {
	t     *testing.T
	lines chan string
}

func openSSE(t *testing.T, r *funRig) *sseReader {
	t.Helper()
	req, _ := http.NewRequest("GET", r.view+"/api/events", nil)
	req.Header.Set("Authorization", "Bearer "+funToken)
	cl := &http.Client{}
	resp, err := cl.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	s := &sseReader{t: t, lines: make(chan string, 256)}
	go func() {
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			s.lines <- sc.Text()
		}
		close(s.lines)
	}()
	return s
}

// topicsWithin reads change events until one names want (true) or the time is up (false).
func (s *sseReader) topicsWithin(want string, d time.Duration) bool {
	end := time.After(d)
	for {
		select {
		case l, ok := <-s.lines:
			if !ok {
				return false
			}
			if !strings.HasPrefix(l, "data: ") {
				continue
			}
			tp, _ := jsonPath(s.t, []byte(strings.TrimPrefix(l, "data: ")), "topics").([]any)
			for _, x := range tp {
				if x == want {
					return true
				}
			}
		case <-end:
			return false
		}
	}
}

func TestSSEAlertsTopic(t *testing.T) {
	for _, class := range []string{"Sorceress", "Paladin"} {
		t.Run(class, func(t *testing.T) {
			r, _ := alertsRig(t, class, &AlertsConfig{})
			sse := openSSE(t, r)
			time.Sleep(900 * time.Millisecond) // the first probe pass records the starting versions
			r.feed(death(1))
			if !sse.topicsWithin("alerts", 5*time.Second) {
				t.Error("no change event named the alerts topic after a death alert")
			}
		})
	}
}

func TestSSEVaultTopic(t *testing.T) {
	for _, class := range []string{"Sorceress", "Paladin"} {
		t.Run(class, func(t *testing.T) {
			var st *vault.Store
			r := newFunRigWith(t, class, 5, func(r *funRig, _ *FunConfig) {
				r.post = func(f *Fun) {
					a, s, _ := tipVaultWith(t)
					f.Vault, st = a, s
				}
			})
			sse := openSSE(t, r)
			time.Sleep(900 * time.Millisecond)
			if _, err := st.Add(vault.Item{Hero: "Sorc", Raw: "cc01", Code: "zvb", Name: "zvb", Quality: 4, Ilvl: 30, Identified: true}); err != nil {
				t.Fatal(err)
			}
			if !sse.topicsWithin("vault", 5*time.Second) {
				t.Error("no change event named the vault topic after a record was added")
			}
		})
	}
}

func TestSSEQuestsTopic(t *testing.T) {
	for _, class := range []string{"Sorceress", "Paladin"} {
		t.Run(class, func(t *testing.T) {
			q := newQuestRig(t, class, 6)
			r := newFunRigWith(t, class, 5, func(r *funRig, _ *FunConfig) { r.post = func(f *Fun) { f.QuestBoard = q.api } })
			sse := openSSE(t, r)
			time.Sleep(900 * time.Millisecond)
			if w := q.do("/api/quests/den_of_evil/start", `{}`); w.Code != 200 {
				t.Fatalf("start: %d %s", w.Code, w.Body)
			}
			q.tick(1)
			if !sse.topicsWithin("quests", 5*time.Second) {
				t.Error("no change event named the quests topic after a quest started")
			}
		})
	}
}

func TestLogRowsCarryASeqCursor(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		r := newRig(t, class)
		r.must("/api/orders", map[string]any{"kind": "fight", "minutes": 5})
		var first struct {
			Seq  float64 `json:"seq"`
			Rows []struct {
				ID  string  `json:"id"`
				Seq float64 `json:"seq"`
			} `json:"rows"`
		}
		_ = r // the viewer mux has no /api/log; use the hub's handler over it
		w := doGet(r.sim.Hub.LogHandler(r.view), "/api/log?tab=now")
		if err := json.Unmarshal(w, &first); err != nil {
			t.Fatal(err)
		}
		if first.Seq == 0 || len(first.Rows) == 0 || first.Rows[0].Seq == 0 {
			t.Fatalf("%s: no seq on the log: %s", class, w)
		}
		for i := 1; i < len(first.Rows); i++ {
			if first.Rows[i].Seq >= first.Rows[i-1].Seq {
				t.Errorf("%s: rows are newest first, seq must fall: %s", class, w)
			}
		}
		// a cursor at the newest row returns nothing; one below returns the newest
		h := r.sim.Hub.LogHandler(r.view)
		none := doGet(h, "/api/log?tab=now&since="+itoa(uint64(first.Seq)))
		if n, _ := jsonPath(t, none, "rows").([]any); len(n) != 0 {
			t.Errorf("%s: since=newest returned %s", class, none)
		}
	}
}

func TestEngineBlockAbsentWhileRunning(t *testing.T) {
	r := newRig(t, "paladin")
	if got := jsonPath(t, r.get("/api/config", nil).Body.Bytes(), "engine"); got != nil {
		t.Errorf("engine block while running: %v", got)
	}
}

// choiceViews are the quest views of a hero whose item choice waits, then is deferred, as the page reads them.
func TestQuestChoiceWordsMatchThePage(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	panel, _ := filepath.Abs("web/panels/quest-board/panel.js")
	choice, _ := filepath.Abs("web/panels/quest-board/choice.js")
	script := filepath.Join(t.TempDir(), "c.mjs")
	os.WriteFile(script, []byte(`import { stripModel, resetShared } from `+jsonString(panel)+`;
import { titleOf, buttonOf, statusLine, lineOf } from `+jsonString(choice)+`;
let s = ''; process.stdin.on('data', (d) => s += d).on('end', () => {
  const out = JSON.parse(s).map((v) => { resetShared(); const m = stripModel(v);
    const cs = (v.choices && v.choices.length ? v.choices : v.choice ? [v.choice] : []).map((c) => ({ quest: c.quest, chunk: c.chunk, title: titleOf(c), button: buttonOf(c), status: statusLine(c), line: lineOf(c) }));
    return { kind: m.kind, head: m.head, sub: m.sub, primary: m.primary ? m.primary.label : '', secondary: m.secondary ? m.secondary.label : '', choices: cs }; });
  console.log(JSON.stringify(out));
});`), 0o644)
	var views []json.RawMessage
	for _, class := range []string{"Sorceress", "Paladin"} {
		cr := newChoiceRig(t, class)
		views = append(views, json.RawMessage(cr.get()))
		if rep := cr.reply("/api/quests/tools_of_the_trade/choose/skip", `{"chunk":"malus"}`, 200); !rep.OK {
			t.Fatalf("skip: %+v", rep)
		}
		views = append(views, json.RawMessage(cr.get()))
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
	sawChoosing := false
	for i, raw := range views {
		if want[i]["kind"] == "choosing" {
			sawChoosing = true
			for _, k := range []string{"head", "sub"} {
				if g := jsonPath(t, raw, "words", "strip", k); g != want[i][k] {
					t.Errorf("view %d: strip %s %q, page %q", i, k, g, want[i][k])
				}
			}
			if g := jsonPath(t, raw, "words", "strip", "primary"); g != want[i]["primary"] {
				t.Errorf("view %d: primary %v, page %v", i, g, want[i]["primary"])
			}
			if g := jsonPath(t, raw, "words", "strip", "secondary"); g != want[i]["secondary"] {
				t.Errorf("view %d: secondary %v, page %v", i, g, want[i]["secondary"])
			}
		}
		got, _ := json.Marshal(jsonPath(t, raw, "words", "choices"))
		wc, _ := json.Marshal(want[i]["choices"])
		if string(got) != string(wc) {
			t.Errorf("view %d: choices go %s, page %s", i, got, wc)
		}
	}
	if !sawChoosing {
		t.Error("no fixture reached the choosing strip")
	}
}

func doGet(h http.Handler, path string) []byte {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w.Body.Bytes()
}

// tipVaultWith is an empty vault behind a VaultAPI, with the store so a test can add records.
func tipVaultWith(t *testing.T) (*VaultAPI, *vault.Store, error) {
	t.Helper()
	s, err := vault.OpenHero(t.TempDir(), "Sorc", vault.Options{Capacity: func() int { return 100 }, NoSync: true,
		Now: func() time.Time { return time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC) }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	tiers, _ := vault.DefaultTiers()
	a := NewVaultAPI()
	a.Bind(VaultDesk{On: func() bool { return true }, Store: func() *vault.Store { return s }, Tiers: tiers})
	return a, s, nil
}
