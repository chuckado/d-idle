package watch

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/automation"
)

func lights(l ...string) GlanceHealth {
	g := func(s string) GlanceLight { return GlanceLight{Light: s, Word: s} }
	return GlanceHealth{Life: g(l[0]), Gear: g(l[1]), Readiness: g(l[2]), Merc: g(l[3]), Supplies: g(l[4])}
}

func TestGlanceVerdict(t *testing.T) {
	need := []GlanceNeed{{ID: "a", Text: "pick a gem"}}
	for _, c := range []struct {
		name  string
		needs []GlanceNeed
		h     GlanceHealth
		want  string
	}{
		{"waiting beats lights", need, lights("bad", "ok", "ok", "ok", "ok"), VerdictNeedsYou},
		{"warn light", nil, lights("ok", "warn", "ok", "unknown", "ok"), VerdictCheck},
		{"bad light", nil, lights("bad", "ok", "ok", "ok", "ok"), VerdictCheck},
		{"all ok", nil, lights("ok", "ok", "ok", "unknown", "ok"), VerdictGoingWell},
		{"nothing known", nil, lights("unknown", "unknown", "unknown", "unknown", "unknown"), VerdictUnknown},
	} {
		w, r := glanceVerdict(c.needs, c.h)
		if w != c.want || r == "" {
			t.Errorf("%s: got %q %q, want %q with a reason", c.name, w, r, c.want)
		}
	}
}

func TestDeathRecords(t *testing.T) {
	evs := []AwayEvent{
		{T: 10, Kind: AwayLevel, Level: 17},
		{T: 80, Kind: AwayPotion, Potion: "Greater Healing Potion"},
		{T: 90, Kind: AwayClose, LifePct: 12, Potions: 2, Damage: 300, Left: "chicken"},
		{T: 100, Kind: AwayDeath, Monster: "Andariel", Area: "Catacombs Level 4"},
		{T: 500, Kind: AwayDeath},
	}
	j := []JournalLine{{T: 95, Kind: "missed", Text: "took the default"}, {T: 300, Kind: "missed", Text: "too early"}}
	got := buildDeathRecords(evs, evs, j)
	if len(got) != 2 {
		t.Fatalf("records %d", len(got))
	}
	d := got[0]
	if d.Level != 17 || d.Monster != "Andariel" || d.LastFight == nil || d.LastFight.LifePct != 12 || len(d.Potions) != 1 || len(d.Decisions) != 1 {
		t.Errorf("first record: %+v", d)
	}
	e := got[1]
	if e.LastFight != nil || e.Potions != nil || e.Decisions != nil || e.Monster != "" {
		t.Errorf("a death with no data around it must carry nothing but T, cause and level: %+v", e)
	}
}

func TestReturnSinceIsNoLook(t *testing.T) {
	r := newRetRig(t, "sorceress", "")
	r.get("/watch?live=1", "") // one look, then an absence
	r.wall = r.wall.Add(30 * time.Minute)
	before, _ := r.cfg.Visit.Away()
	for _, p := range []string{"/api/return?since=3600", "/api/return?since=60", "/api/return"} {
		w := r.get(p, "")
		var d ReturnData
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &d) != nil || d.DeathRecords == nil {
			t.Fatalf("%s: %d %s", p, w.Code, w.Body.String())
		}
	}
	if after, _ := r.cfg.Visit.Away(); after != before {
		t.Errorf("/api/return counted as a look: away %v then %v", before, after)
	}
	if !r.cfg.Absent() {
		t.Error("still absent after reading the digest")
	}
	var d ReturnData
	json.Unmarshal(r.get("/api/return?since=7200", "").Body.Bytes(), &d)
	if d.Now-d.Since < 7000 && d.Since != 0 {
		t.Errorf("since=7200 gave window %v..%v", d.Since, d.Now)
	}
}

func TestAwayLogLen(t *testing.T) {
	var nilLog *AwayLog
	if nilLog.Len() != 0 {
		t.Fatal("nil log")
	}
	l := NewAwayLog(func() float64 { return 1 })
	l.Add(AwayEvent{Kind: AwayKill})
	if l.Len() != 1 {
		t.Fatal("len")
	}
}

type fakeAutoDesk struct{ st []automation.Status }

func (f *fakeAutoDesk) Statuses() []automation.Status        { return f.st }
func (f *fakeAutoDesk) SetSwitch(string, bool) (bool, error) { return false, nil }

func TestAutomationAndReturnTopics(t *testing.T) {
	old := ProbeEvery
	ProbeEvery = 0
	t.Cleanup(func() { ProbeEvery = old })
	h := newRig(t, "sorceress").sim.Hub
	d := &fakeAutoDesk{st: []automation.Status{{ID: "a", On: true}}}
	h.AddAutomationProbe(d)
	log := h.AwayLog()
	f := &Fun{Hub: h, Away: log}
	h.AddProbe(TopicReturn, f.returnVersion)
	h.PollProbes()
	at := h.Seq()
	d.st[0].On = false
	h.PollProbes()
	if got := strings.Join(h.topicsSince(at), ","); got != TopicAutomation {
		t.Errorf("after a switch: %q", got)
	}
	at = h.Seq()
	log.Add(AwayEvent{Kind: AwayKill, Monster: "Fallen"})
	h.PollProbes()
	if got := strings.Join(h.topicsSince(at), ","); got != TopicReturn {
		t.Errorf("after an event: %q", got)
	}
}
