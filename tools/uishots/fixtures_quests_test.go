package main

import (
	"d2lod-bot/internal/questboard"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// Every quest fixture variant builds, in both builds, and shows the state its name says.
func TestQuestFixtureVariants(t *testing.T) {
	for _, class := range []string{"Paladin", "Sorceress"} {
		for variant, want := range map[string]string{"offer": "offers", "running": "running", "awaiting": "awaiting", "handing": "handIn", "confirming": "handIn", "failed": "handIn", "blocked": "blocked", "training": "offers", "done": "offers", "auto": "autoOn", "countdown": "countdown", "away": "away", "mid": "offers", "journey": "finished", "journeyparked": "blocked", "journeychoice": "choice"} {
			v := questView(variant, class)
			if !v.Enabled {
				t.Fatalf("%s %s: the board is off", class, variant)
			}
			ok := false
			switch want {
			case "offers":
				ok = len(v.Offers) > 0
			case "autoOn":
				for _, r := range v.Quests {
					ok = ok || (r.ID == "den_of_evil" && r.Auto)
				}
			case "countdown":
				ok = v.AutoStart.Countdown != nil && v.AutoStart.Countdown.SecondsLeft == 10 && v.AutoStart.Countdown.Quest == "den_of_evil"
			case "away":
				ok = v.WhileAway != nil && len(v.WhileAway.Events) == 2
				has := false
				for _, n := range v.Needs {
					has = has || n.Kind == "quest_away"
				}
				ok = ok && has
			case "running":
				ok = v.Running != nil && v.Running.StepCount > 1 && v.Running.StepNo >= 1
			case "awaiting":
				ok = v.Awaiting != nil && v.Awaiting.NPC != ""
			case "handIn":
				ok = v.HandIn != nil && v.Awaiting != nil
			case "blocked":
				ok = v.Blocked != nil && v.Blocked.Why != ""
			case "finished": // the Journey: two quests done, one of them paid in Ether
				n, paid := 0, false
				for _, r := range v.Quests {
					if r.State == questboard.Done {
						n++
						paid = paid || len(r.Paid) > 0
					}
				}
				ok = n >= 2 && paid
			case "choice":
				ok = len(v.Choices) == 1 && v.Choices[0].Deferred
			}
			if !ok {
				t.Errorf("%s %s: view has no %s (needs %+v)", class, variant, want, v.Needs)
			}
		}
		if v := questView("off", class); v.Enabled || v.Reason == "" {
			t.Errorf("off view: %+v", v)
		}
	}
}

// Every quest defect, style or script, has a fit page and a verdict.
func TestQuestDefectsHavePages(t *testing.T) {
	sh, _ := os.ReadFile("../uishots.sh")
	names := map[string]bool{}
	for n := range defectCSS {
		if strings.HasPrefix(n, "q-") {
			names[n] = true
		}
	}
	for n := range questJS {
		names[n] = true
	}
	if len(names) != 4 {
		t.Errorf("want 4 quest defects, have %d", len(names))
	}
	for n := range names {
		rest := strings.TrimPrefix(n, "q-")
		if !strings.Contains(string(sh), "\nquestdefect-"+rest+" ") {
			t.Errorf("no fit page questdefect-%s", rest)
		}
		if _, ok := mustFail["fit-questdefect-"+rest+"-"]; !ok {
			t.Errorf("mustFail has no entry for questdefect-%s", rest)
		}
	}
}

// The native app asks /api/quests and /api/codex without a page Referer or query: both answer a fixture instead of 404,
// while a page request with a Referer and no variant keeps its 404.
func TestNativeAppRoutesAnswer(t *testing.T) {
	rr := httptest.NewRecorder()
	questsFixture(rr, httptest.NewRequest("GET", "/api/quests", nil))
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), `"quests"`) {
		t.Fatalf("quests without a Referer: %d %.80s", rr.Code, rr.Body.String())
	}
	rq := httptest.NewRequest("GET", "/api/quests", nil)
	rq.Header.Set("Referer", "http://x/watch")
	rr = httptest.NewRecorder()
	questsFixture(rr, rq)
	if rr.Code != 404 {
		t.Fatalf("quests with a Referer and no variant: %d", rr.Code)
	}
	rr = httptest.NewRecorder()
	codexFixture(rr, httptest.NewRequest("GET", "/api/codex", nil))
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "watch.codex/1") {
		t.Fatalf("codex: %d", rr.Code)
	}
}
