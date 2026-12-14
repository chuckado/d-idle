package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/scenario"
)

// board is a fake watch server: the view JSON is swapped by the test, the POSTs are recorded.
type board struct {
	mu     sync.Mutex
	view   string
	got    []string
	bodies []string
}

func (b *board) handler(t *testing.T) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		if r.Method == http.MethodPost {
			bb, _ := io.ReadAll(r.Body)
			b.bodies = append(b.bodies, string(bb))
			b.got = append(b.got, r.URL.Path)
			w.WriteHeader(202)
			return
		}
		io.WriteString(w, b.view)
	})
}

func (b *board) set(v string) { b.mu.Lock(); b.view = v; b.mu.Unlock() }

func TestTapperTapsOnlyWhatIsAskedFor(t *testing.T) {
	b := &board{}
	srv := httptest.NewServer(b.handler(t))
	defer srv.Close()
	var log strings.Builder
	tp := newTapper(srv.URL, srv.URL, "tok", "search_for_cain", []string{"read"}, &log)
	ctx := context.Background()

	b.set(`{"quests":[{"id":"search_for_cain","chunks":[{"id":"scroll","state":"x","action":{"verb":"start"}}]}]}`)
	if tap, _, err := tp.Step(ctx); err != nil || tap != "" {
		t.Fatalf("scroll is not on the list: %q %v", tap, err)
	}
	b.set(`{"quests":[{"id":"search_for_cain","chunks":[{"id":"read","action":null}]},{"id":"den_of_evil","chunks":[{"id":"read","action":{"verb":"start"}}]}]}`)
	if tap, _, _ := tp.Step(ctx); tap != "" {
		t.Fatalf("not startable or another quest: %q", tap)
	}
	b.set(`{"quests":[{"id":"search_for_cain","chunks":[{"id":"read","state":"x","action":{"verb":"start"}}]}]}`)
	if tap, _, _ := tp.Step(ctx); tap != "start read" {
		t.Fatalf("tap %q", tap)
	}
	b.set(`{"running":{"quest":"search_for_cain","chunk":"read","state":"running"},"quests":[{"id":"search_for_cain","chunks":[{"id":"read","state":"x","action":{"verb":"cancel"}}]}]}`)
	if tap, _, _ := tp.Step(ctx); tap != "" {
		t.Fatal("a running chunk is not tapped again")
	}
	b.set(`{"awaiting":{"quest":"search_for_cain","chunk":"read","state":"awaiting"},"quests":[{"id":"search_for_cain","chunks":[{"id":"read","state":"x","action":{"verb":"handin"}}]}]}`)
	if tap, _, _ := tp.Step(ctx); tap != "handin read" {
		t.Fatalf("tap %q", tap)
	}
	b.set(`{"awaiting":{"quest":"search_for_cain","chunk":"read"},"handIn":{"state":"confirming"},"quests":[{"id":"search_for_cain","chunks":[{"id":"read","state":"x","action":{"verb":"handin""disabled":true}}]}]}`)
	if tap, _, _ := tp.Step(ctx); tap != "" {
		t.Fatal("hand-in already in progress")
	}
	b.set(`{"blocked":{"quest":"search_for_cain","chunk":"read","why":"x"}}`)
	if _, blocked, _ := tp.Step(ctx); !blocked {
		t.Fatal("a parked quest stops the tapper")
	}
	b.mu.Lock()
	got := strings.Join(b.got, ",")
	b.mu.Unlock()
	if got != "/api/quests/search_for_cain/start,/api/quests/search_for_cain/handin" || strings.Join(tp.Taps, ",") != "start read,handin read" {
		t.Fatalf("posts %s taps %v", got, tp.Taps)
	}
}

func TestTapperRunStopsWithTheContext(t *testing.T) {
	b := &board{view: `{"quests":[{"id":"q","chunks":[{"id":"a","state":"x","action":{"verb":"start"}}]}]}`}
	srv := httptest.NewServer(b.handler(t))
	defer srv.Close()
	tp := newTapper(srv.URL, srv.URL, "tok", "q", nil, io.Discard)
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	done := make(chan struct{})
	go func() { tp.Run(ctx, 20*time.Millisecond); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run ignored the context")
	}
	if len(tp.Taps) == 0 {
		t.Fatal("no tap made")
	}
}

func TestShippedBuildFieldStartIsBlockedBeforeRunning(t *testing.T) {
	scs, err := loadAll(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := findScenario(scs, "cain.stones.shipped")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("D2D_BIN_SANDBOX", "/x")
	why := blockedBefore(s, scenario.Run{ID: s.ID, Class: "Paladin", Seed: 11})
	if !strings.Contains(why, "field start") {
		t.Fatalf("reason %q", why)
	}
}

func TestEveryRunnableScenarioIsBuildable(t *testing.T) {
	scs, err := loadAll(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range scs {
		if s.Pending() || s.Build == "sandbox" {
			continue
		}
		for _, c := range s.Matrix.Classes {
			su, err := scenario.BuildSetup(s, c, s.Matrix.Seeds[0])
			if err != nil || len(su.Unsupported) > 0 {
				t.Errorf("%s/%s: not buildable: %v %v", s.ID, c, err, su.Unsupported)
			}
		}
	}
}

func TestAddTrailReadsTheBotLog(t *testing.T) {
	f := t.TempDir() + "/x.bot.log"
	if err := os.WriteFile(f, []byte(`{"msg":"zone entry","area":1}`+"\n"+`{"msg":"zone entry","area":5}`+"\n"+`{"msg":"zone entry","area":1}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var st scenario.State
	addTrail(&st, f)
	if st.AreaChanges == nil || *st.AreaChanges != 2 || len(st.AreaTrail) != 3 {
		t.Fatalf("%+v", st)
	}
	var none scenario.State
	addTrail(&none, f+".missing")
	if none.AreaChanges != nil {
		t.Fatal("no log: not observed")
	}
}

// vboard serves /api/thoughts with a virtual clock the test advances and a board that offers the chunk from a given
// virtual second on; it records the virtual second of each POST.
type vboard struct {
	mu      sync.Mutex
	now     float64
	offerAt float64
	posts   []float64
}

func (b *vboard) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b.mu.Lock()
		defer b.mu.Unlock()
		switch {
		case r.Method == http.MethodPost:
			b.posts = append(b.posts, b.now)
			w.WriteHeader(202)
		case r.URL.Path == "/api/thoughts":
			fmt.Fprintf(w, `{"now":%v}`, b.now)
		case len(b.posts) > 0:
			io.WriteString(w, `{"running":{"quest":"q","chunk":"a","state":"running"}}`)
		case b.now >= b.offerAt:
			io.WriteString(w, `{"quests":[{"id":"q","chunks":[{"id":"a","state":"x","action":{"verb":"start"}}]}]}`)
		default:
			io.WriteString(w, `{"offers":[]}`)
		}
	})
}

func (b *vboard) advance(to float64) { b.mu.Lock(); b.now = to; b.mu.Unlock() }

// The tap lands on the first grid point of VIRTUAL time at or after the offer, however fast the wall poll runs and
// however far the clock jumped between two polls.
func TestRunVirtualTapsOnTheVirtualGrid(t *testing.T) {
	for _, poll := range []time.Duration{2 * time.Millisecond, 15 * time.Millisecond} {
		b := &vboard{offerAt: 47}
		srv := httptest.NewServer(b.handler())
		tp := newTapper(srv.URL, srv.URL, "tok", "q", nil, io.Discard)
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() { tp.RunVirtual(ctx, 30, poll, time.Minute); close(done) }()
		for _, v := range []float64{5, 29, 46, 47, 55, 61, 62, 100} {
			b.advance(v)
			time.Sleep(60 * time.Millisecond)
		}
		cancel()
		<-done
		srv.Close()
		if len(tp.Taps) != 1 || tp.Taps[0] != "start a" {
			t.Fatalf("poll %v: taps %v", poll, tp.Taps)
		}
		if len(tp.TapsAt) != 1 || tp.TapsAt[0] < 60 || tp.TapsAt[0] >= 90 {
			t.Fatalf("poll %v: the tap must land on the grid point 60 (first read at or after it), got %v", poll, tp.TapsAt)
		}
	}
}

func TestRunVirtualFallsBackToTheWallClock(t *testing.T) {
	b := &board{view: `{"quests":[{"id":"q","chunks":[{"id":"a","state":"x","action":{"verb":"start"}}]}]}`}
	srv := httptest.NewServer(b.handler(t)) // its GET /api/thoughts reply has no "now"
	defer srv.Close()
	var log strings.Builder
	tp := newTapper(srv.URL, srv.URL, "tok", "q", nil, &log)
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	tp.RunVirtual(ctx, 30, 5*time.Millisecond, 50*time.Millisecond)
	if !strings.Contains(log.String(), "falling back") {
		t.Fatalf("log %q", log.String())
	}
}

// A quest that is on the board but never startable says why in the taps log, once per change (card andariel1).
func TestTapperLogsWhyAChunkIsNotStartable(t *testing.T) {
	b := &board{}
	srv := httptest.NewServer(b.handler(t))
	defer srv.Close()
	var log strings.Builder
	tp := newTapper(srv.URL, srv.URL, "tok", "sisters_to_the_slaughter", []string{"andariel"}, &log)
	b.set(`{"quests":[{"id":"sisters_to_the_slaughter","state":"available","chunks":[{"id":"andariel","state":"available","readiness":"too_hard","why":"You have no merc: too hard"}]}]}`)
	for i := 0; i < 3; i++ {
		if tap, _, err := tp.Step(context.Background()); err != nil || tap != "" {
			t.Fatalf("tap %q %v", tap, err)
		}
	}
	got := log.String()
	if strings.Count(got, "not startable") != 1 || !strings.Contains(got, `readiness "too_hard"`) || !strings.Contains(got, "no merc") {
		t.Fatalf("log %q", got)
	}
}

// The Kashya case (2026-11-21): the part reads awaiting_handin with no run, so the view has no `awaiting` object; the row's
// button is Start and that is the tap, then Hand in once the run waits for it.
func TestTapperPressesTheRowsButton(t *testing.T) {
	b := &board{}
	srv := httptest.NewServer(b.handler(t))
	defer srv.Close()
	tp := newTapper(srv.URL, srv.URL, "tok", "sisters_burial_grounds", nil, io.Discard)
	ctx := context.Background()
	b.set(`{"quests":[{"id":"sisters_burial_grounds","chunks":[{"id":"blood_raven","state":"awaiting_handin","action":{"verb":"start","label":"Start"}}]}]}`)
	if tap, _, _ := tp.Step(ctx); tap != "start blood_raven" {
		t.Fatalf("tap %q", tap)
	}
	b.set(`{"awaiting":{"quest":"sisters_burial_grounds","chunk":"blood_raven"},"quests":[{"id":"sisters_burial_grounds","chunks":[{"id":"blood_raven","state":"awaiting_handin","action":{"verb":"handin","label":"Hand in"}}]}]}`)
	if tap, _, _ := tp.Step(ctx); tap != "handin blood_raven" {
		t.Fatalf("tap %q", tap)
	}
}

// necro drill (blocker 2): "*" taps every quest of the board in its own order, the row's own button, one chunk at a time, and
// logs why each skipped chunk is not startable once per change. A list taps only the named quests.
func TestTapperCampaignDriver(t *testing.T) {
	b := &board{}
	srv := httptest.NewServer(b.handler(t))
	defer srv.Close()
	var log strings.Builder
	tp := newTapper(srv.URL, srv.URL, "tok", "*", nil, &log)
	ctx := context.Background()
	b.set(`{"quests":[{"id":"den_of_evil","chunks":[{"id":"clear_den","state":"offered","action":{"verb":"start","label":"Start"}}]},
	 {"id":"sisters_burial_grounds","chunks":[{"id":"blood_raven","state":"locked","readiness":"too hard","why":"clvl 14 of 16","action":{"verb":"start","disabled":true}}]}]}`)
	if tap, _, _ := tp.Step(ctx); tap != "start clear_den" {
		t.Fatalf("first tap %q", tap)
	}
	if tap, _, _ := tp.Step(ctx); tap != "start clear_den" { // still offered: the fake does not change state
		t.Fatalf("second tap %q", tap)
	}
	b.set(`{"running":{"quest":"den_of_evil","chunk":"clear_den"},"quests":[{"id":"sisters_burial_grounds","chunks":[{"id":"blood_raven","state":"locked","readiness":"too hard","why":"clvl 14 of 16","action":{"verb":"start","disabled":true}}]}]}`)
	b.set(`{"quests":[{"id":"sisters_burial_grounds","chunks":[{"id":"blood_raven","state":"locked","readiness":"too hard","why":"clvl 14 of 16","action":{"verb":"start","disabled":true}}]}]}`)
	for i := 0; i < 3; i++ {
		if tap, _, _ := tp.Step(ctx); tap != "" {
			t.Fatalf("a disabled button must not be tapped: %q", tap)
		}
	}
	if n := strings.Count(log.String(), "not startable sisters_burial_grounds/blood_raven"); n != 1 {
		t.Fatalf("the reason is logged once per change, got %d:\n%s", n, log.String())
	}
	// A named list leaves the other quests alone (a stage of a campaign).
	b2 := &board{}
	srv2 := httptest.NewServer(b2.handler(t))
	defer srv2.Close()
	tl := newTapper(srv2.URL, srv2.URL, "tok", "search_for_cain,den_of_evil", nil, io.Discard)
	b2.set(`{"quests":[{"id":"sisters_burial_grounds","chunks":[{"id":"blood_raven","state":"offered","action":{"verb":"start"}}]}]}`)
	if tap, _, _ := tl.Step(ctx); tap != "" {
		t.Fatalf("a quest outside the list was tapped: %q", tap)
	}
}

// necro.act1-stage1 (2026-11-23): the driver tapped Start on the next chunk the moment it tapped Hand in, which cancelled the
// hand-in dialogue and left the Den unfinished. The next Start waits until the board no longer shows the hand-in.
func TestTapperWaitsForTheHandInBeforeTheNextStart(t *testing.T) {
	b := &board{}
	srv := httptest.NewServer(b.handler(t))
	defer srv.Close()
	tp := newTapper(srv.URL, srv.URL, "tok", "den_of_evil,sisters_burial_grounds", nil, io.Discard)
	ctx := context.Background()
	hand := `{"quests":[{"id":"den_of_evil","chunks":[{"id":"clear_den","state":"awaiting_handin","action":{"verb":"handin"}}]},
	 {"id":"sisters_burial_grounds","chunks":[{"id":"blood_raven","state":"ready","action":{"verb":"start"}}]}]}`
	b.set(hand)
	if tap, _, _ := tp.Step(ctx); tap != "handin clear_den" {
		t.Fatalf("first tap %q", tap)
	}
	for i := 0; i < 3; i++ { // the board still shows the hand-in: no Start for the other quest
		if tap, _, _ := tp.Step(ctx); tap != "" {
			t.Fatalf("tapped %q while the hand-in is pending", tap)
		}
	}
	b.set(`{"quests":[{"id":"den_of_evil","chunks":[{"id":"clear_den","state":"done"}]},
	 {"id":"sisters_burial_grounds","chunks":[{"id":"blood_raven","state":"ready","action":{"verb":"start"}}]}]}`)
	if tap, _, _ := tp.Step(ctx); tap != "start blood_raven" {
		t.Fatalf("after the hand-in: %q", tap)
	}
}

// --- scripted taps (card pgtaps step 2): the engine decides on the bot's virtual second, with no wall clock ---

func boardWith(quest, chunk, verb string) questboard.View {
	return questboard.View{Quests: []questboard.QuestRow{{ID: quest, Chunks: []questboard.ChunkRow{{ID: chunk, Action: &questboard.ActionView{Verb: verb}}}}}}
}

func TestTapEngineTapsOnTheVirtualGridPoint(t *testing.T) {
	// two builds' quests: a caster's den and a melee's blood raven chunk (the engine is data-driven, no class in it)
	for _, c := range []struct{ quest, chunk string }{{"den_of_evil", "den"}, {"sisters_burial_grounds", "scroll"}} {
		e := scenario.NewTapEngine(scenario.TapScript{Quest: c.quest, EveryS: 30})
		var pressed []string
		press := func(verb, q, ch string) { pressed = append(pressed, verb+" "+q+"/"+ch) }
		v := boardWith(c.quest, c.chunk, "start")
		if got := e.Poll(v, 29.9, press); got != "" || len(pressed) != 0 {
			t.Fatalf("%s: tapped before the first grid point: %q", c.quest, got)
		}
		if got := e.Poll(v, 41, press); got != "start "+c.chunk {
			t.Fatalf("%s: first grid point after the offer: %q", c.quest, got)
		}
		if e.Poll(v, 44, press) != "" {
			t.Fatalf("%s: tapped twice inside one grid cell", c.quest)
		}
		if len(pressed) != 1 || e.Taps[0].At != 41 {
			t.Fatalf("%s: %v %v", c.quest, pressed, e.Taps)
		}
	}
}

func TestTapEngineRulesMatchTheHTTPTapper(t *testing.T) {
	press := func(string, string, string) {}
	// another quest is not tapped; a chunk outside the list is not tapped; "*" taps every quest
	e := scenario.NewTapEngine(scenario.TapScript{Quest: "a", Chunks: []string{"x"}, EveryS: 10})
	if e.Poll(boardWith("b", "x", "start"), 10, press) != "" || e.Poll(boardWith("a", "y", "start"), 20, press) != "" {
		t.Fatal("tapped a quest or chunk that is not wanted")
	}
	if e.Poll(boardWith("a", "x", "start"), 30, press) != "start x" {
		t.Fatal("wanted chunk not tapped")
	}
	star := scenario.NewTapEngine(scenario.TapScript{Quest: "*", EveryS: 10})
	if star.Poll(boardWith("zz", "q", "start"), 10, press) != "start q" {
		t.Fatal("* must tap any quest")
	}
	// a Start waits while a chunk runs; a hand-in is held until its button is gone
	run := boardWith("a", "x", "start")
	run.Running = &questboard.RunView{Quest: "a", Chunk: "x"}
	e = scenario.NewTapEngine(scenario.TapScript{Quest: "a", EveryS: 10})
	if e.Poll(run, 10, press) != "" {
		t.Fatal("Start tapped while a chunk runs")
	}
	hv := boardWith("a", "x", "handin")
	if e.Poll(hv, 20, press) != "handin x" {
		t.Fatal("hand-in not tapped")
	}
	next := boardWith("a", "x", "start")
	next.Quests[0].Chunks[0].State = "awaiting_handin"
	if e.Poll(next, 30, press) != "" {
		t.Fatal("Start tapped while the hand-in dialogue still waits")
	}
	next.Quests[0].Chunks[0].State = "done"
	if e.Poll(next, 40, press) != "start x" {
		t.Fatal("hold not released after the hand-in")
	}
}

func TestParseTapScript(t *testing.T) {
	s, err := scenario.ParseTapScript([]byte(`{"quest":"a,b","chunks":["x"]}`))
	if err != nil || s.EveryS != 30 || s.Quest != "a,b" {
		t.Fatalf("%+v %v", s, err)
	}
	for _, bad := range []string{`{}`, `{"quest":"a","every_s":-1}`, `{"quest":"a","nope":1}`, `x`} {
		if _, err := scenario.ParseTapScript([]byte(bad)); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
}

func TestReadScriptedTaps(t *testing.T) {
	f := t.TempDir() + "/x.taps.json"
	if taps, at := readScriptedTaps(f); taps != nil || at != nil {
		t.Fatal("a missing file must read as no taps")
	}
	if err := os.WriteFile(f, []byte(`[{"tap":"start scroll","at":30},{"tap":"handin read","at":90}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	taps, at := readScriptedTaps(f)
	if len(taps) != 2 || taps[1] != "handin read" || at[0] != 30 || at[1] != 90 {
		t.Fatalf("%v %v", taps, at)
	}
}

// A parked chunk ends the tapper unless the scenario says the player tries again: tap_retry_min virtual minutes after the
// park the retry button is pressed, at most tapRetryMax times (card smithfix: a hero too weak for the Smith parks the
// chunk; the player levels and taps Try again).
func TestTapperTapsTryAgainAfterThePark(t *testing.T) {
	b := &board{}
	srv := httptest.NewServer(b.handler(t))
	defer srv.Close()
	parked := `{"blocked":{"quest":"tools_of_the_trade","chunk":"malus","why":"gave up"},"quests":[]}`
	var log strings.Builder
	ctx := context.Background()

	tp := newTapper(srv.URL, srv.URL, "tok", "tools_of_the_trade", nil, &log)
	b.set(parked)
	if _, blocked, _ := tp.Step(ctx); !blocked {
		t.Fatal("without tap_retry_min a park ends the tapper")
	}

	tp = newTapper(srv.URL, srv.URL, "tok", "tools_of_the_trade", nil, &log)
	tp.retryEvery = 600
	tp.vnow = 100
	if tap, blocked, _ := tp.Step(ctx); tap != "" || blocked {
		t.Fatalf("first sight of the park: tap %q blocked %v, want a wait", tap, blocked)
	}
	tp.vnow = 600
	if tap, blocked, _ := tp.Step(ctx); tap != "" || blocked {
		t.Fatalf("before the wait is over: tap %q blocked %v", tap, blocked)
	}
	tp.vnow = 700
	if tap, blocked, _ := tp.Step(ctx); tap != "retry malus" || blocked {
		t.Fatalf("after the wait: tap %q blocked %v, want retry malus", tap, blocked)
	}
	if got := fmt.Sprint(b.got); got != "[/api/quests/tools_of_the_trade/retry]" {
		t.Fatalf("posted %s", got)
	}
	for i := 0; i < tapRetryMax; i++ {
		tp.vnow += 10000
		tp.Step(ctx)
		tp.vnow += 10000
		tp.Step(ctx)
	}
	if _, blocked, _ := tp.Step(ctx); !blocked {
		t.Fatal("after tapRetryMax retries the park stands")
	}
}

// Card parkedhead (job 20261206-200220-173a4b-f1fcec): a campaign list whose earlier quest the board parked never started
// Andariel, although the act gate lifted its word to risky and the row read ready: the parked head holds the board, so no
// row offers Start. The player taps Stop on the parked chunk, plays the other quests, and comes back to it later. The tapper
// holds no class: the two cases are the Paladin evidence (the Smith parked) and a Sorceress-shaped one (the Countess parked).
func TestTapperCampaignStopsAParkedHead(t *testing.T) {
	for _, c := range []struct{ class, parkedQuest, parkedChunk string }{
		{"Paladin", "tools_of_the_trade", "malus"},
		{"Sorceress", "forgotten_tower", "countess"},
	} {
		b := &board{}
		srv := httptest.NewServer(b.handler(t))
		var log strings.Builder
		tp := newTapper(srv.URL, srv.URL, "tok", c.parkedQuest+",sisters_to_the_slaughter", nil, &log)
		ctx := context.Background()
		held := fmt.Sprintf(`{"blocked":{"quest":%q,"chunk":%q,"why":"gave up after 3 tries"},
		 "offers":[{"quest":"sisters_to_the_slaughter","chunk":"andariel","why":"held","startable":false}],
		 "quests":[{"id":%q,"chunks":[{"id":%q,"state":"blocked","action":{"verb":"retry"}}]},
		 {"id":"sisters_to_the_slaughter","chunks":[{"id":"andariel","state":"ready","readiness":"risky"}]}]}`, c.parkedQuest, c.parkedChunk, c.parkedQuest, c.parkedChunk)
		freed := fmt.Sprintf(`{"quests":[{"id":%q,"chunks":[{"id":%q,"state":"ready","readiness":"risky","action":{"verb":"start"}}]},
		 {"id":"sisters_to_the_slaughter","chunks":[{"id":"andariel","state":"ready","readiness":"risky","action":{"verb":"start"}}]}]}`, c.parkedQuest, c.parkedChunk)
		b.set(held)
		tp.vnow = 100
		if tap, blocked, _ := tp.Step(ctx); tap != "stop "+c.parkedChunk || blocked {
			t.Fatalf("%s: a parked head of a campaign: tap %q blocked %v, want stop", c.class, tap, blocked)
		}
		tp.vnow = 130
		if tap, _, _ := tp.Step(ctx); tap != "" {
			t.Fatalf("%s: stop tapped twice before the board moved: %q", c.class, tap)
		}
		b.set(freed)
		tp.vnow = 160
		if tap, _, _ := tp.Step(ctx); tap != "start andariel" {
			t.Fatalf("%s: after the stop the risky Andariel row must be tapped, not the stopped chunk: %q", c.class, tap)
		}
		tp.vnow = 100 + tapParkSkipS + 1
		if tap, _, _ := tp.Step(ctx); tap != "start "+c.parkedChunk {
			t.Fatalf("%s: after the skip the stopped chunk is tapped again in board order: %q", c.class, tap)
		}
		b.mu.Lock()
		got := strings.Join(b.got, ",")
		b.mu.Unlock()
		if want := "/api/quests/" + c.parkedQuest + "/cancel,/api/quests/sisters_to_the_slaughter/start,/api/quests/" + c.parkedQuest + "/start"; got != want {
			t.Fatalf("%s: posts %s, want %s", c.class, got, want)
		}
		// after tapRetryMax stops the chunk stays skipped for the rest of the run
		for i := 1; i < tapRetryMax; i++ {
			b.set(held)
			tp.vnow += 2 * tapParkSkipS
			tp.Step(ctx)
		}
		b.set(freed)
		tp.vnow += 10 * tapParkSkipS
		if tap, _, _ := tp.Step(ctx); tap != "start andariel" {
			t.Fatalf("%s: a chunk stopped %d times stays skipped: %q", c.class, tapRetryMax, tap)
		}
		srv.Close()
	}
}

// The why-not line of a ready row with no button carries the offer's reason (the evidence log read only `why ""`).
func TestTapperLogsTheOfferReasonOfAHeldRow(t *testing.T) {
	b := &board{}
	srv := httptest.NewServer(b.handler(t))
	defer srv.Close()
	var log strings.Builder
	tp := newTapper(srv.URL, srv.URL, "tok", "sisters_to_the_slaughter", nil, &log)
	b.set(`{"offers":[{"quest":"sisters_to_the_slaughter","chunk":"andariel","why":"Tools of the Trade is paused and holds the board.","startable":false}],
	 "quests":[{"id":"sisters_to_the_slaughter","chunks":[{"id":"andariel","state":"ready","readiness":"risky"}]}]}`)
	tp.Step(context.Background())
	if !strings.Contains(log.String(), `offer "Tools of the Trade is paused and holds the board."`) {
		t.Fatalf("log %s", log.String())
	}
}

// Job 20261206-225729-3dcf12-8cf1c8 (Paladin seed 2600): the Den hand-in finished at minute 13 and the board kept it as its
// last hand-in (state done). That view held every later Hand in tap, so The Search for Cain waited for its report hand-in
// until the bot's 60-minute stall watchdog ended the run. A finished hand-in must not block the next one; a running one must.
func TestTapperHandsInAgainAfterAFinishedHandIn(t *testing.T) {
	b := &board{}
	srv := httptest.NewServer(b.handler(t))
	defer srv.Close()
	ctx := context.Background()
	for _, quests := range []string{"*", "den_of_evil,search_for_cain"} {
		tp := newTapper(srv.URL, srv.URL, "tok", quests, nil, io.Discard)
		rows := `"quests":[{"id":"den_of_evil","chunks":[{"id":"clear_den","state":"done"}]},
		 {"id":"search_for_cain","chunks":[{"id":"report","state":"awaiting_handin","action":{"verb":"handin","label":"Hand in"}}]}]`
		for _, st := range []string{"done", "failed", "blocked", "confirming"} {
			b.set(`{"awaiting":{"quest":"search_for_cain","chunk":"report","state":"awaiting_handin"},
			 "handIn":{"quest":"den_of_evil","chunk":"clear_den","state":"` + st + `"},` + rows + `}`)
			if tap, _, _ := tp.Step(ctx); tap != "handin report" {
				t.Fatalf("%s: last hand-in %s: tap %q, want handin report", quests, st, tap)
			}
			tp.handing = ""
		}
		for _, st := range []string{"running"} {
			b.set(`{"awaiting":{"quest":"search_for_cain","chunk":"report","state":"awaiting_handin"},
			 "handIn":{"quest":"den_of_evil","chunk":"clear_den","state":"` + st + `"},` + rows + `}`)
			if tap, _, _ := tp.Step(ctx); tap != "" {
				t.Fatalf("%s: hand-in %s: tapped %q while a dialogue is on", quests, st, tap)
			}
		}
	}
}

// Jobs 20261206-235208-415bd-0c750d and 20261207-001529-87ea4-d7b582 (Paladin arm A, seeds 2600 and 2601): the Cain read
// hand-in ended "confirming" (dialogue over, evidence pending) and the board kept it; the report chunk then RAN awaiting its
// tap, and with a run in the view the tapper pressed nothing for 30 virtual minutes.
func TestTapperHandsInTheRunningReportAfterAConfirmingHandIn(t *testing.T) {
	b := &board{}
	srv := httptest.NewServer(b.handler(t))
	defer srv.Close()
	tp := newTapper(srv.URL, srv.URL, "tok", "*", nil, io.Discard)
	b.set(`{"running":{"quest":"search_for_cain","chunk":"report","state":"running"},
	 "handIn":{"quest":"search_for_cain","chunk":"read","state":"confirming"},
	 "quests":[{"id":"search_for_cain","chunks":[{"id":"read","state":"done"},
	  {"id":"report","state":"awaiting_handin","action":{"verb":"handin","label":"Hand in"}}]}]}`)
	if tap, _, _ := tp.Step(context.Background()); tap != "handin report" {
		t.Fatalf("tap %q, want handin report", tap)
	}
}

// The scripted-taps engine had the same hold as the HTTP tapper: a finished hand-in kept in the view blocked the next one.
func TestTapEngineHandsInAgainAfterAFinishedHandIn(t *testing.T) {
	press := func(string, string, string) {}
	for i, st := range []string{"done", "failed", "blocked", "confirming", "running"} {
		e := scenario.NewTapEngine(scenario.TapScript{Quest: "*", EveryS: 10})
		v := boardWith("search_for_cain", "report", "handin")
		v.Quests[0].Chunks[0].State = "awaiting_handin"
		v.Awaiting = &questboard.RunView{Quest: "search_for_cain", Chunk: "report"}
		v.HandIn = &questboard.HandInView{Quest: "den_of_evil", Chunk: "clear_den", State: st}
		want := "handin report"
		if i >= 4 {
			want = "" // a dialogue is still on
		}
		if got := e.Poll(v, 10, press); got != want {
			t.Fatalf("last hand-in %s: tap %q, want %q", st, got, want)
		}
	}
}

// Card tapperrearm: a chunk whose stop budget is spent is left alone only until the hero levels up or an hour of virtual time
// passes, and never past tapStopHardMax stops. The tapper holds no class: a Paladin-shaped and a Sorceress-shaped campaign.
func TestTapperRearmsASpentStopBudget(t *testing.T) {
	for _, c := range []struct{ class, quest, chunk string }{
		{"Paladin", "sisters_to_the_slaughter", "andariel"},
		{"Sorceress", "seven_tombs", "duriel"},
	} {
		var mu sync.Mutex
		level := 20
		posts := 0
		var view string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			defer mu.Unlock()
			switch {
			case r.Method == http.MethodPost:
				posts++
				w.WriteHeader(202)
			case r.URL.Path == "/api/hero":
				fmt.Fprintf(w, `{"level":%d}`, level)
			default:
				io.WriteString(w, view)
			}
		}))
		held := fmt.Sprintf(`{"blocked":{"quest":%q,"chunk":%q,"why":"gave up"},"quests":[{"id":%q,"chunks":[{"id":%q,"state":"blocked"}]}]}`, c.quest, c.chunk, c.quest, c.chunk)
		freed := fmt.Sprintf(`{"quests":[{"id":%q,"chunks":[{"id":%q,"state":"ready","action":{"verb":"start"}}]}]}`, c.quest, c.chunk)
		var log strings.Builder
		tp := newTapper(srv.URL, srv.URL, "tok", c.quest+",other", nil, &log)
		ctx := context.Background()
		step := func(v string, dv float64) string {
			mu.Lock()
			view = v
			mu.Unlock()
			tp.vnow += dv
			tap, _, _ := tp.Step(ctx)
			return tap
		}
		tp.vnow = 100
		for i := 0; i < tapRetryMax; i++ {
			if tap := step(held, 2*tapParkSkipS); tap != "stop "+c.chunk {
				t.Fatalf("%s: stop %d: %q", c.class, i+1, tap)
			}
		}
		// spent: no Start, no re-arm without a trigger (less than an hour, same level)
		if tap := step(freed, 10); tap != "" {
			t.Fatalf("%s: spent budget but tapped %q", c.class, tap)
		}
		if tap := step(freed, 2*tapParkSkipS); tap != "" || strings.Contains(log.String(), "re-armed") {
			t.Fatalf("%s: re-armed without a trigger: %q\n%s", c.class, tap, log.String())
		}
		// level up re-arms
		mu.Lock()
		level = 21
		mu.Unlock()
		if tap := step(freed, 10); tap != "start "+c.chunk || !strings.Contains(log.String(), "re-armed (level up 20 to 21") {
			t.Fatalf("%s: level up did not re-arm: %q\n%s", c.class, tap, log.String())
		}
		// the cap: a long wait re-arms too, but never past tapStopHardMax stops
		for tp.stops[c.quest+"/"+c.chunk] < tapStopHardMax {
			step(held, 2*tapParkSkipS)
			if tp.spent(c.quest + "/" + c.chunk) {
				step(freed, tapRearmEveryS+1) // first sight of the spent budget
				step(freed, tapRearmEveryS+1)
			}
		}
		if !strings.Contains(log.String(), "s waited") {
			t.Fatalf("%s: no re-arm by waiting:\n%s", c.class, log.String())
		}
		if tap := step(freed, 100*tapRearmEveryS); tap != "" {
			t.Fatalf("%s: tapped after the hard cap: %q", c.class, tap)
		}
		if n := tp.stops[c.quest+"/"+c.chunk]; n != tapStopHardMax {
			t.Fatalf("%s: %d stops, want the cap %d", c.class, n, tapStopHardMax)
		}
		srv.Close()
	}
}

// The play-time cap parks a hero that nobody taps; the runner's stand-in player must POST Resume on the virtual cadence.
// Without RunResume (or with every 0) the fake board sees no resume POST and this test fails.
func TestRunResumeTapsOnTheVirtualCadence(t *testing.T) {
	var mu sync.Mutex
	var now float64
	var posts int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Method == http.MethodPost && r.URL.Path == "/api/playcap/resume" {
			posts++
			io.WriteString(w, `{"ok":true}`)
			return
		}
		fmt.Fprintf(w, `{"now":%v}`, now)
	}))
	defer srv.Close()
	var log strings.Builder
	tp := newTapper(srv.URL, srv.URL, "tok", "x", nil, &log)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { tp.RunResume(ctx, 600, 5*time.Millisecond); close(done) }()
	for _, v := range []float64{100, 650, 900, 1300} {
		mu.Lock()
		now = v
		mu.Unlock()
		time.Sleep(60 * time.Millisecond)
	}
	cancel()
	<-done
	mu.Lock()
	defer mu.Unlock()
	if posts != 2 {
		t.Fatalf("resume posts = %d, want 2 (virtual 650 and 1300)", posts)
	}
	posts = 0
	ctx2 := context.Background()
	tp.RunResume(ctx2, 0, time.Millisecond) // every 0: returns at once, no tap
	if posts != 0 {
		t.Fatal("every 0 must not tap")
	}
}

// parkAndFree drives one park of a quest/chunk and then the freed board after the skip wait; it returns the tap made on
// the freed board.
func parkAndFree(t *testing.T, tp *tapper, b *board, quest, chunk string) string {
	t.Helper()
	b.set(fmt.Sprintf(`{"blocked":{"quest":%q,"chunk":%q,"why":"gave up"},"quests":[{"id":%q,"chunks":[{"id":%q,"state":"blocked","action":{"verb":"retry"}}]}]}`, quest, chunk, quest, chunk))
	tp.vnow += 2 * tapParkSkipS
	tp.Step(context.Background())
	b.set(fmt.Sprintf(`{"quests":[{"id":%q,"chunks":[{"id":%q,"state":"ready","action":{"verb":"start"}}]}]}`, quest, chunk))
	tp.vnow += 2 * tapParkSkipS
	tap, _, _ := tp.Step(context.Background())
	return tap
}

// An optional quest (kind "optional": the Smith) the hero parked on twice is given up for the rest of the run, with the
// reason in the taps log (earned-hero-broke-2026-12-10: 51 and 35 Smith attempts burned the gold).
func TestTapperGivesUpAnOptionalQuestAfterTwoParks(t *testing.T) {
	b := &board{}
	srv := httptest.NewServer(b.handler(t))
	defer srv.Close()
	var log strings.Builder
	tp := newTapper(srv.URL, srv.URL, "tok", "*", nil, &log)
	tp.vnow = 100
	if got := parkAndFree(t, tp, b, "tools_of_the_trade", "malus"); got != "start malus" {
		t.Fatalf("after the first park the optional quest is tried again: %q", got)
	}
	if got := parkAndFree(t, tp, b, "tools_of_the_trade", "malus"); got != "" {
		t.Fatalf("after the second park the optional quest must stay untapped: %q", got)
	}
	for i := 0; i < 5; i++ {
		tp.vnow += 10 * tapRearmEveryS
		if tap, _, _ := tp.Step(context.Background()); tap != "" {
			t.Fatalf("an optional quest given up was tapped again (%d): %q", i, tap)
		}
	}
	if !strings.Contains(log.String(), "tap: skipped optional quest Tools of the Trade after 2 parks") {
		t.Fatalf("log lacks the skip line:\n%s", log.String())
	}
}

// A required (story) quest keeps retrying up to the Stop limit.
func TestTapperKeepsRetryingARequiredQuestToTheLimit(t *testing.T) {
	b := &board{}
	srv := httptest.NewServer(b.handler(t))
	defer srv.Close()
	var log strings.Builder
	tp := newTapper(srv.URL, srv.URL, "tok", "*", nil, &log)
	tp.vnow = 100
	for i := 1; i <= tapRetryMax; i++ {
		if got := parkAndFree(t, tp, b, "sisters_to_the_slaughter", "andariel"); got != "start andariel" && i < tapRetryMax {
			t.Fatalf("park %d: required quest must be tried again: %q", i, got)
		} else if i == tapRetryMax && got != "" {
			t.Fatalf("after %d stops the chunk stays skipped: %q", tapRetryMax, got)
		}
	}
	if strings.Contains(log.String(), "skipped optional quest") {
		t.Fatalf("a required quest was given up as optional:\n%s", log.String())
	}
}

// tapOptionalParksOf is the switch D2SCEN_TAPSKIP: unset keeps tapOptionalParks, 0 never gives up, N gives up after N parks.
func TestTapSkipFromEnv(t *testing.T) {
	for _, c := range []struct {
		val  string
		set  bool
		want int
		err  bool
	}{
		{set: false, want: tapOptionalParks},
		{val: "", set: true, want: tapOptionalParks},
		{val: "2", set: true, want: 2},
		{val: "0", set: true, want: 0},
		{val: "5", set: true, want: 5},
		{val: "-1", set: true, err: true},
		{val: "abc", set: true, err: true},
		{val: "1.5", set: true, err: true},
	} {
		if c.set {
			t.Setenv("D2SCEN_TAPSKIP", c.val)
		} else {
			os.Unsetenv("D2SCEN_TAPSKIP")
		}
		got, err := tapSkipFromEnv()
		if c.err {
			if err == nil || !strings.Contains(err.Error(), "D2SCEN_TAPSKIP") {
				t.Fatalf("%q: want an error naming D2SCEN_TAPSKIP, got %v", c.val, err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Fatalf("%q: got %d, %v; want %d", c.val, got, err, c.want)
		}
	}
}

// With the switch at 0 an optional quest is never given up; at 5 it is given up after the fifth park.
func TestTapperSkipSwitch(t *testing.T) {
	for _, c := range []struct {
		skip   int
		parks  int
		giveUp bool
	}{{0, 7, false}, {5, 4, false}, {5, 5, true}} {
		b := &board{}
		srv := httptest.NewServer(b.handler(t))
		var log strings.Builder
		tp := newTapper(srv.URL, srv.URL, "tok", "*", nil, &log)
		tp.optionalParks = c.skip
		tp.vnow = 100
		got := "start"
		for i := 0; i < c.parks; i++ {
			got = parkAndFree(t, tp, b, "tools_of_the_trade", "malus")
		}
		srv.Close()
		if c.giveUp != (got == "") {
			t.Fatalf("skip %d after %d parks: tap %q, want given up %v", c.skip, c.parks, got, c.giveUp)
		}
		if strings.Contains(log.String(), "skipped optional quest") != c.giveUp {
			t.Fatalf("skip %d after %d parks: log %q", c.skip, c.parks, log.String())
		}
	}
}

// The board waits for the player's item choice (imbue) after the Malus: the stand-in player picks the first candidate and
// confirms, exactly the choose route of the panel (card act2fix3: act1.tools.malus ended at record 3 word 0x204e because the
// tapper had no choose tap).
func TestTapperChoosesTheFirstCandidate(t *testing.T) {
	b := &board{}
	srv := httptest.NewServer(b.handler(t))
	defer srv.Close()
	tp := newTapper(srv.URL, srv.URL, "tok", "tools_of_the_trade", []string{"malus"}, io.Discard)
	ctx := context.Background()
	view := `{"quests":[{"id":"tools_of_the_trade","chunks":[{"id":"malus","state":"awaiting_choice","action":{"verb":"choose"}}]}],` +
		`"choices":[{"quest":"tools_of_the_trade","chunk":"malus","service":"imbue","nonce":"n1","candidates":[{"item":77,"name":"Cap"},{"item":78,"name":"Buckler"}]}]}`
	b.set(view)
	if tap, _, err := tp.Step(ctx); err != nil || tap != "choose malus" {
		t.Fatalf("tap %q %v", tap, err)
	}
	b.mu.Lock()
	got, body := strings.Join(b.got, ","), b.bodies[0]
	b.mu.Unlock()
	if got != "/api/quests/tools_of_the_trade/choose" {
		t.Fatalf("posts %s", got)
	}
	for _, w := range []string{`"item":77`, `"nonce":"n1"`, `"confirm":true`, `"chunk":"malus"`} {
		if !strings.Contains(body, w) {
			t.Fatalf("body %s lacks %s", body, w)
		}
	}
	// recorded (202): tapped once, not on every poll
	if tap, _, _ := tp.Step(ctx); tap != "" {
		t.Fatalf("second choose tap: %q", tap)
	}
	// a choice that is being applied (button disabled) or already recorded is not tapped again
	b.set(`{"quests":[{"id":"tools_of_the_trade","chunks":[{"id":"malus","action":{"verb":"choose","disabled":true}}]}]}`)
	if tap, _, _ := tp.Step(ctx); tap != "" {
		t.Fatalf("disabled choose tapped: %q", tap)
	}
	// no candidates: nothing to pick, no tap
	b.set(`{"quests":[{"id":"tools_of_the_trade","chunks":[{"id":"malus","action":{"verb":"choose"}}]}],"choices":[{"quest":"tools_of_the_trade","chunk":"malus","nonce":"n","candidates":[]}]}`)
	if tap, _, _ := tp.Step(ctx); tap != "" {
		t.Fatalf("empty list tapped: %q", tap)
	}
}

// The stand-in player takes the free Rogue when the glance lists the claim row, and only then (card earnedrogue).
func TestTapperTakesTheFreeRogueRow(t *testing.T) {
	var mu sync.Mutex
	var posts []string
	glance := `{"needs":[]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Method == http.MethodPost {
			posts = append(posts, r.URL.Path)
			w.WriteHeader(200)
			return
		}
		if r.URL.Path == "/api/glance" {
			io.WriteString(w, glance)
			return
		}
		io.WriteString(w, `{"quests":[]}`)
	}))
	defer srv.Close()
	tp := newTapper(srv.URL, srv.URL, "tok", "x", nil, io.Discard)
	if _, _, err := tp.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(posts) != 0 {
		t.Fatalf("no row, no tap: %v", posts)
	}
	mu.Lock()
	glance = `{"needs":[{"id":"merc:claim","actions":[{"label":"Take her","post":"/api/merc/claim"}]}]}`
	mu.Unlock()
	tp.vnow = 100
	if _, _, err := tp.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	tp.vnow = 200 // inside the 5 minute pause
	if _, _, err := tp.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 || posts[0] != "/api/merc/claim" || len(tp.Taps) != 1 || tp.Taps[0] != "claim rogue" {
		t.Fatalf("posts %v taps %v", posts, tp.Taps)
	}
}
