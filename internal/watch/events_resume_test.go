package watch

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// streamOnce opens /api/events with a context that is already cancelled: the handler writes the hello and the replay,
// then leaves at its first pass of the loop, so the test needs no timer and no reader goroutine.
func streamOnce(t *testing.T, h *Hub, target, lastID string) string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, target, nil).WithContext(ctx)
	if lastID != "" {
		req.Header.Set("Last-Event-ID", lastID)
	}
	rec := httptest.NewRecorder()
	h.events(rec, req)
	return rec.Body.String()
}

func bump(h *Hub, topics ...string) {
	h.mu.Lock()
	for _, tp := range topics {
		h.notifyLocked(tp)
	}
	h.mu.Unlock()
}

// frames splits a stream into {event, id, data} blocks.
func frames(body string) []map[string]string {
	var out []map[string]string
	for _, blk := range strings.Split(body, "\n\n") {
		f := map[string]string{}
		for _, l := range strings.Split(blk, "\n") {
			if k, v, ok := strings.Cut(l, ": "); ok {
				f[k] = v
			}
		}
		if len(f) > 0 {
			out = append(out, f)
		}
	}
	return out
}

func TestEventsResume(t *testing.T) {
	for _, build := range []string{"sorceress", "paladin"} {
		cases := []struct {
			name, lastID, query string
			wantFlag            string   // key in hello: resumed, gap or "" (no cursor)
			wantIDs             []string // ids of the change events after hello
			wantTopics          []string // topics of the last change event
		}{
			{"no cursor", "", "", "", nil, nil},
			{"in ring", "3", "", "resumed", []string{"4", "5", "6"}, []string{"orders"}},
			{"at head", "6", "", "resumed", nil, nil},
			{"query spelling", "", "?since=4", "resumed", []string{"5", "6"}, []string{"orders"}},
			{"header wins over query", "5", "?since=1", "resumed", []string{"6"}, []string{"orders"}},
			{"ahead of head", "999", "", "gap", []string{"6"}, []string{"glance", "hero", "orders"}},
			{"garbage header", "abc", "", "", nil, nil},
			{"negative", "-1", "", "", nil, nil},
			{"garbage header, good query", "x", "?since=5", "resumed", []string{"6"}, []string{"orders"}},
		}
		for _, c := range cases {
			t.Run(build+"/"+c.name, func(t *testing.T) {
				h := newRig(t, build).sim.Hub
				bump(h, TopicHero, TopicGlance, TopicOrders)
				// make the head 6 whatever the rig did before
				for h.Seq() < 6 {
					bump(h, TopicOrders)
				}
				if h.Seq() != 6 {
					t.Skipf("rig head already %d", h.Seq())
				}
				fr := frames(streamOnce(t, h, "/api/events"+c.query, c.lastID))
				if len(fr) == 0 || fr[0]["event"] != "hello" {
					t.Fatalf("no hello first: %v", fr)
				}
				var hello map[string]any
				if err := json.Unmarshal([]byte(fr[0]["data"]), &hello); err != nil {
					t.Fatal(err)
				}
				if hello["seq"] != float64(6) {
					t.Errorf("hello seq %v, want the head 6", hello["seq"])
				}
				for _, k := range []string{"resumed", "gap"} {
					if (hello[k] == true) != (k == c.wantFlag) {
						t.Errorf("hello %s = %v, want flag %q", k, hello[k], c.wantFlag)
					}
				}
				var ids []string
				for _, f := range fr[1:] {
					if f["event"] == "change" {
						ids = append(ids, f["id"])
					}
				}
				if strings.Join(ids, ",") != strings.Join(c.wantIDs, ",") {
					t.Errorf("replayed ids %v, want %v", ids, c.wantIDs)
				}
				if c.wantTopics != nil {
					last := fr[len(fr)-1]
					var d struct {
						Topics []string `json:"topics"`
					}
					json.Unmarshal([]byte(last["data"]), &d)
					if strings.Join(d.Topics, ",") != strings.Join(c.wantTopics, ",") {
						t.Errorf("last change topics %v, want %v", d.Topics, c.wantTopics)
					}
				}
			})
		}
	}
}

// A cursor that fell out of the 64-bump ring is a gap: one change at the head naming every topic.
func TestEventsResumeOlderThanRing(t *testing.T) {
	h := newRig(t, "paladin").sim.Hub
	h.AddProbe(TopicVault, func() string { return "" })
	for i := 0; i < topicRing+5; i++ {
		bump(h, TopicHero)
	}
	head := h.Seq()
	fr := frames(streamOnce(t, h, "/api/events", "2"))
	if !strings.Contains(fr[0]["data"], `"gap":true`) || len(fr) != 2 {
		t.Fatalf("want hello with gap and one change, got %v", fr)
	}
	var d struct {
		Seq    uint64   `json:"seq"`
		Topics []string `json:"topics"`
	}
	json.Unmarshal([]byte(fr[1]["data"]), &d)
	if d.Seq != head || strings.Join(d.Topics, ",") != "glance,hero,orders,vault" {
		t.Errorf("gap change %+v, want head %d and every topic", d, head)
	}
	// the oldest retained cursor still resumes
	fr = frames(streamOnce(t, h, "/api/events", "")) // no cursor: unchanged hello, no replay
	if len(fr) != 1 || strings.Contains(fr[0]["data"], "resumed") {
		t.Errorf("no cursor must not resume: %v", fr)
	}
	fr = frames(streamOnce(t, h, "/api/events", jsonUint(head-topicRing+1)))
	if !strings.Contains(fr[0]["data"], `"resumed":true`) || len(fr) != topicRing {
		t.Errorf("oldest retained cursor: %d frames, want hello + %d changes", len(fr), topicRing-1)
	}
}

func jsonUint(n uint64) string { b, _ := json.Marshal(n); return string(b) }

// A client of contract 1.3 reads hello and change into its own small structs; the new keys must not break that.
func TestEventsOldContractClientStillParses(t *testing.T) {
	h := newRig(t, "sorceress").sim.Hub
	bump(h, TopicHero)
	type oldHello struct {
		Schema string `json:"schema"`
		Seq    uint64 `json:"seq"`
	}
	for _, last := range []string{"", "0", "999"} {
		fr := frames(streamOnce(t, h, "/api/events", last))
		for _, f := range fr {
			var v oldHello
			if err := json.Unmarshal([]byte(f["data"]), &v); err != nil || v.Schema != "watch.event/1" {
				t.Errorf("last-id %q: %s does not parse as a 1.3 event: %v", last, f["data"], err)
			}
		}
	}
	if Contract != "1.4" || ContractMin != "1.0" {
		t.Errorf("contract %s/%s", Contract, ContractMin)
	}
}
