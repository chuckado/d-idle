package combat

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/input"
)

func evidenceLines(log string, rule string) []string {
	var out []string
	for _, l := range strings.Split(log, "\n") {
		if strings.Contains(l, `msg="combat evidence"`) && strings.Contains(l, "rule="+rule+" ") {
			out = append(out, l)
		}
	}
	return out
}

func TestEvidenceRateLimit(t *testing.T) {
	h := newHarness(t)
	buf := logTo(h)
	for range 5 {
		h.f.evidence("standOK", "kept", "unit", 7)
	}
	h.f.evidence("standOK", "other")
	if got := evidenceLines(buf.String(), "standOK"); len(got) != 2 || !strings.Contains(got[0], "outcome=kept unit=7") {
		t.Fatalf("want one line per outcome inside the gap: %q", got)
	}
	h.s.Sleep(evidenceGap + time.Second)
	h.f.evidence("standOK", "kept", "unit", 7)
	if got := evidenceLines(buf.String(), "standOK"); len(got) != 3 {
		t.Fatalf("a new line after the gap: %q", got)
	}
}

func TestMissileDodgeEvidence(t *testing.T) {
	missileKinds = func(c int) d2.MissileKind { return d2.MissileFireWall }
	defer func() { missileKinds = nil }()
	snap := &d2.Snapshot{Player: &d2.Player{ID: 1, X: 100, Y: 100, Life: 100, MaxLife: 100}, Missiles: []d2.Unit{
		{ID: 9, Class: 1, OwnerID: 50, OwnerType: 1, X: 102, Y: 100},
	}}
	for _, c := range []struct {
		knob int
		want []string
	}{{0, nil}, {1, []string{"outcome=sidestep", "outcome=held"}}} {
		h := newHarness(t, func(t *env.Tuning) { t.Combat.MissileDodge = c.knob })
		buf := logTo(h)
		n := 0
		h.f.sidestepMissiles(t.Context(), snap, &n) // moves
		h.f.lastDodge = h.f.now()
		h.f.sidestepMissiles(t.Context(), snap, &n) // inside the 800 ms gap
		h.f.sidestepMissiles(t.Context(), &d2.Snapshot{Player: snap.Player}, &n)
		got := evidenceLines(buf.String(), "missileDodge")
		if len(got) != len(c.want) {
			t.Fatalf("knob %d: %q", c.knob, got)
		}
		for i, w := range c.want {
			if !strings.Contains(got[i], w) {
				t.Errorf("knob %d line %d: %q lacks %s", c.knob, i, got[i], w)
			}
		}
	}
}

// Listed hostile missiles the sidestep does not act on say which gate dropped them (lab evid.missile-dodge: 0 lines
// with missiles listed). Kinds come from the names: the Gloam's two rows are lightning, a Fallen Shaman's is not.
func TestMissileDodgeUnmetEvidenceTwoBuilds(t *testing.T) {
	names := map[int]string{1: "willowisplightningbolt", 2: "chainlightning", 3: "shafire"}
	missileKinds = func(c int) d2.MissileKind { return d2.MissileKindByName(names[c]) }
	defer func() { missileKinds = nil }()
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		for _, c := range []struct {
			class, x, knob int
			want           string
		}{
			{1, 130, 1, "outcome=seen-far missiles=1 nearest=30 class=1"},
			{2, 120, 1, "outcome=seen-far missiles=1 nearest=20 class=2"},
			{3, 102, 1, "outcome=seen-other-kind missiles=1 class=3"},
			{1, 102, 1, "outcome=sidestep"},
			{1, 130, 0, ""},
		} {
			h := newHarness(t, func(t *env.Tuning) { t.Combat.MissileDodge = c.knob })
			buf := logTo(h)
			snap := &d2.Snapshot{Player: &d2.Player{ID: 1, Class: cls, X: 100, Y: 100, Life: 100, MaxLife: 100}, Missiles: []d2.Unit{
				{ID: 9, Class: c.class, OwnerID: 50, OwnerType: 1, X: c.x, Y: 100},
				{ID: 10, Class: 1, OwnerID: 1, OwnerType: 0, X: 101, Y: 100}, // the hero's own never counts
			}}
			n := 0
			h.f.sidestepMissiles(t.Context(), snap, &n)
			got := evidenceLines(buf.String(), "missileDodge")
			if c.want == "" && len(got) != 0 || c.want != "" && (len(got) != 1 || !strings.Contains(got[0], c.want)) {
				t.Errorf("%v class %d x %d knob %d: %q, want %q", cls, c.class, c.x, c.knob, got, c.want)
			}
		}
	}
	h := newHarness(t, func(t *env.Tuning) { t.Combat.MissileDodge = 1 })
	buf := logTo(h)
	h.f.noteMissilesUnmet(&d2.Snapshot{Player: &d2.Player{ID: 1, X: 100, Y: 100}, Missiles: []d2.Unit{{ID: 9, Class: 2, OwnerID: 50, OwnerType: 1, X: 103, Y: 100}}}, input.Point{X: 100, Y: 100}, "seen-no-cast")
	if got := evidenceLines(buf.String(), "missileDodge"); len(got) != 1 || !strings.Contains(got[0], "outcome=seen-no-cast missiles=1 nearest=3") {
		t.Errorf("no recent cast: %q", got)
	}
}

// The guard's pass in mode 1 and its refusal each write one line, for a caster and a melee class.
func TestPortalGuardEvidenceTwoBuilds(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		h := newHarness(t)
		buf := logTo(h)
		a, in := portalDecision(cls, 1, 200, guardTargets(3, guardMon(3), false))
		h.f.noteCastGuard(in, a)
		if got := evidenceLines(buf.String(), "portalGuard"); len(got) != 1 || !strings.Contains(got[0], "outcome=allowed adjacent=3") || !strings.Contains(got[0], "mode=1") {
			t.Fatalf("%v allowed: %q", cls, buf.String())
		}
		a, in = portalDecision(cls, 1, 200, guardTargets(1, guardMon(120), true))
		h.f.noteCastGuard(in, a)
		if !strings.Contains(buf.String(), "portal cast refused: expected damage") {
			t.Fatalf("%v refused: %q", cls, buf.String())
		}
		buf.Reset()
		a, in = portalDecision(cls, 0, 200, guardTargets(1, guardMon(3), false))
		h.f.noteCastGuard(in, a)
		if buf.Len() != 0 {
			t.Fatalf("%v mode 0 pass must stay silent: %q", cls, buf.String())
		}
	}
}

func TestThreatDodgeEvidence(t *testing.T) {
	h := newHarness(t)
	buf := logTo(h)
	h.f.noteThreat(Incoming{}, false)
	h.f.noteThreat(Incoming{Dodge: []input.Point{{X: 1, Y: 1}}}, true)
	h.f.noteThreat(Incoming{Dodge: []input.Point{{X: 1, Y: 1}}}, false)
	h.f.noteThreat(Incoming{Shooters: []uint32{5}}, false)
	got := evidenceLines(buf.String(), "threatDodge")
	if len(got) != 3 {
		t.Fatalf("%q", got)
	}
	for i, w := range []string{"outcome=dodge missiles=1", "outcome=no-room", "outcome=kill-shooter missiles=0 shooters=1"} {
		if !strings.Contains(got[i], w) {
			t.Errorf("line %d: %q lacks %s", i, got[i], w)
		}
	}
}

func TestStandKept(t *testing.T) {
	fallen, zombie := &data.Monster{AI: "Fallen"}, &data.Monster{AI: "Zombie", Run: 3}
	if !standKept(1, fallen) || standKept(0, fallen) || standKept(1, zombie) || standKept(1, nil) {
		t.Fatal("only a stander is kept, and only with the knob on")
	}
}

// The evid.missile-dodge scenario asserted `rule=` before `outcome=`; the lab logger writes the attributes sorted, so
// `outcome=` comes first and the assert could never match (readycombat 2026-12-03). The pattern now takes both orders.
func TestMissileDodgeScenarioPatternMatchesBothOrders(t *testing.T) {
	raw, err := os.ReadFile("../../tools/provingground/scenarios/evidence.json")
	if err != nil {
		t.Skip(err)
	}
	var f struct {
		Scenarios []struct {
			ID     string `json:"id"`
			Assert []struct {
				Pattern string `json:"pattern"`
			} `json:"assert"`
		} `json:"scenarios"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	var re *regexp.Regexp
	for _, s := range f.Scenarios {
		if s.ID == "evid.missile-dodge" && len(s.Assert) > 0 {
			re = regexp.MustCompile(s.Assert[0].Pattern)
		}
	}
	if re == nil {
		t.Fatal("evid.missile-dodge has no assert")
	}
	for _, l := range []string{
		"combat evidence class=lightning missiles=1 nearest=3 outcome=sidestep rule=missileDodge",
		"combat evidence rule=missileDodge outcome=held missiles=2",
		"combat evidence missiles=1 outcome=no-room rule=missileDodge",
	} {
		if !re.MatchString(l) {
			t.Errorf("no match: %s", l)
		}
	}
	if re.MatchString("combat evidence missiles=1 nearest=9 outcome=seen-far rule=missileDodge") {
		t.Error("a diagnostic outcome counted as acting")
	}
}

// The stander list is data (classdata/standers.json), keyed by the monstats AI name and not by the hero: the same rows
// decide for the Sorceress and the Paladin, and a row with another AI is dropped as before.
func TestStandersAreData(t *testing.T) {
	if len(standerAIs()) == 0 || !standerAIs()["fallen"] {
		t.Fatalf("classdata/standers.json lost the Fallen AI: %v", standerAIs())
	}
	for _, class := range []string{"Sorceress", "Paladin"} {
		for _, ai := range []string{"fallen", "FALLEN"} {
			if !standKept(1, &data.Monster{Name: class + " sees", AI: ai}) {
				t.Errorf("%s: AI %q not kept", class, ai)
			}
		}
		if standKept(1, &data.Monster{AI: "Goatman"}) || standKept(1, &data.Monster{AI: ""}) {
			t.Errorf("%s: a non-stander was kept", class)
		}
	}
}
