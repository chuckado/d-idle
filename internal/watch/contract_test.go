package watch

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/loadout"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/points"
	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/selfupdate"
	"d2lod-bot/internal/senses"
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
	checkShapeUnion(t, name, body)
}

// checkShapeUnion pins the union of several replies: the idle rig answers the floor, a rig loaded the way a live bot is
// (wirepin2) answers the optional fields, and the recorded client fixtures are richer than the idle one alone.
func checkShapeUnion(t *testing.T, name string, bodies ...[]byte) {
	t.Helper()
	seen := map[string]bool{}
	var got []string
	for _, b := range bodies {
		for _, s := range jsonShape(t, b) {
			if !seen[s] {
				seen[s] = true
				got = append(got, s)
			}
		}
	}
	sort.Strings(got)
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
	// One path per line: a JSON key may hold a space (".sealed.not immune:string").
	for _, want := range strings.Split(string(b), "\n") {
		if want = strings.TrimRight(want, "\r"); want != "" && !have[want] {
			t.Errorf("%s: the reply lost %s (a required path of the contract)", name, want)
		}
	}
}

func TestContractShapesConfigAndHero(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		r := newRig(t, class)
		rich := currencyRig(t, class, testMode)
		rich.sim.Hub.SetAnswerPort(8892)
		rich.sim.Hub.SetBuild("0.3.0")
		checkShapeUnion(t, "config-"+class, r.get("/api/config", nil).Body.Bytes(), rich.get("/api/config", nil).Body.Bytes())
		w := r.get("/api/hero", nil)
		if w.Code != 200 {
			t.Fatalf("%s: /api/hero %d", class, w.Code)
		}
		checkShapeUnion(t, "hero-"+class, w.Body.Bytes(), richHero(t, class))
	}
}

// richHero is /api/hero of a rig fed the way the live bot feeds it: difficulty, wallet chip, plan, stats with attributes,
// defense and damage, and a reason code.
func richHero(t *testing.T, class string) []byte {
	t.Helper()
	r := newRig(t, class)
	h := r.sim.Hub
	table := map[string]string{"paladin": "paladin-normal30-v2", "sorceress": "sorceress_normal30"}[class]
	h.SetHero(HeroInfo{Class: strings.ToUpper(class[:1]) + class[1:], Level: 17, Name: "Wire", Difficulty: "normal", Area: "Cathedral", Activity: "Walking to Cathedral"})
	h.SetEtherSource(func() string { return "Ether 205" })
	h.SetPlanSource(func() string { return table })
	def, stam, maxStam, ar := 10, 90, 120, 55
	h.SetHeroStatsSource(func() (HeroStats, bool) {
		return HeroStats{Attrs: &HeroAttrs{Str: 52, Dex: 21, Vit: 77, Energy: 15}, Defense: &def, Damage: &HeroDamage{Min: 2, Max: 7},
			Stamina: &stam, MaxStamina: &maxStam, AttackRating: &ar}, true
	})
	h.Whyline().Observe(goals.Why{Code: "walk", Params: map[string]string{"area": "Cathedral", "level": "17"}}, "", "g1", "")
	return r.get("/api/hero", nil).Body.Bytes()
}

// richGlance is /api/glance of the glance test rig loaded the way a live bot is: a quest offer in "needs you", the merc
// and supplies lights with their tooltip, the observed intake, the quest board flag and four minutes of xp and gold series.
func richGlance(t *testing.T, class string) []byte {
	t.Helper()
	r := glanceRig(t, class, "daily")
	h := r.sim.Hub
	h.SetGlanceSources(GlanceSources{
		Needs: func() []GlanceNeed {
			return []GlanceNeed{{ID: "quest:offer:den_of_evil/clear_den", Kind: "quest_offer", Sev: "info", Text: "Den of Evil is ready: Start", Sub: "safe",
				Actions: []GlanceVerb{{Label: "Start", Post: "/api/quests/den_of_evil/start", Body: json.RawMessage(`{"chunk":"clear_den"}`)}}}}
		},
		Merc: func() (GlanceLight, bool) {
			return GlanceLight{Light: "warn", Word: "None", Detail: "No mercenary is hired"}, true
		},
		Supplies: func() (GlanceLight, bool) {
			return GlanceLight{Light: "bad", Word: "No potions", Detail: "healing 0 of 3"}, true
		},
		Intake:  func() (float64, int, bool) { return 95.2, 5, true },
		QuestOn: func() bool { return true },
	})
	hero, gold := glanceClass[class], 1000
	h.SetGoldSource(func() (int, int, bool) { return gold, 0, true })
	for i := 0; i < 4; i++ {
		if i > 0 {
			r.sim.Clock.Advance(time.Minute)
		}
		hero.XP += 600
		gold += 60
		h.SetHero(hero)
		h.Glance()
	}
	b, err := json.Marshal(h.Glance())
	if err != nil {
		t.Fatal(err)
	}
	return b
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
		// the same vault with the parts the bot binds (Keep, Reveal and Sell, Equip and Carry), each refused as in a bot
		// whose game build lacks the verbs: the blocks and their reasons are in the reply
		d := r.a.desk()
		d.Keep, d.Act, d.Equip = richKeeper{}, richActor{}, &fakeCarrier{fakeEquip: fakeEquip{on: false}}
		checkShapeUnion(t, tc.name, list, rawGet(t, r.a, "/api/vault"))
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

const noVerbs = "this game build cannot take items out of the vault: restart the game with the latest launcher"

type richKeeper struct{}

func (richKeeper) Gate(context.Context) (bool, string, string) { return false, "verbs", noVerbs }
func (richKeeper) Enqueue(context.Context, []string, string, bool) []VaultKeepResult {
	return nil
}
func (richKeeper) Progress() VaultKeepView { return VaultKeepView{Why: noVerbs} }

type richActor struct{}

func (richActor) GateReveal(context.Context) (bool, string, string)               { return false, "verbs", noVerbs }
func (richActor) GateSell(context.Context) (bool, string, string)                 { return false, "verbs", noVerbs }
func (richActor) EnqueueReveal(context.Context, []string, bool) []VaultKeepResult { return nil }
func (richActor) EnqueueSell(context.Context, []string, bool) []VaultKeepResult   { return nil }
func (richActor) Cancel([]string) []VaultKeepResult                               { return nil }
func (richActor) DismissOffer()                                                   {}
func (richActor) Act(context.Context) VaultActView {
	return VaultActView{
		Reveal: VaultRevealView{Why: noVerbs, Code: "verbs", Charges: 1, PerItem: 1, EtherPer: 1, Balance: 205, Methods: []string{"gold"}, Note: "Cain is not rescued yet: identify is manual"},
		Sell:   VaultSellView{All: &VaultSellAll{}, InstantWhy: "this game build cannot add gold or read prices", ConfirmAt: 2000, Why: noVerbs, Code: "verbs"}}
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

// The rest of the endpoints the Flutter client samples (ui/tools/botsample.sh, card wirepin). Each is served the way its own
// tests serve it; the ones the base rig cannot serve use that test's rig. Goldens are named app-<route>.
func checkApp(t *testing.T, name string, body []byte) {
	t.Helper()
	checkShape(t, "app-"+name, body)
}

func TestContractShapesAppFunRig(t *testing.T) {
	for _, class := range []string{"Sorceress", "Paladin"} {
		r := newFunRig(t, class, 5)
		// the second rig has played one expedition (codex entries, journal lines), as a live bot has by the time the client reads it
		rich := newFunRig(t, class, 5)
		rich.feed(funStream()...)
		rich.fun.OnWaypoint("Cold Plains", "r1:wp:3")
		rich.hub.Say("The hero reached Cold Plains.")
		for _, p := range []struct{ name, path string }{
			{"glance", "/api/glance"}, {"uptime", "/api/uptime"}, {"journal", "/api/journal?limit=80"},
			{"codex", "/api/codex"}, {"commands", "/api/commands"}, {"log-now", "/api/log?tab=now"},
		} {
			var bodies [][]byte
			for _, rg := range []*funRig{r, rich} {
				resp, b := rg.do("GET", rg.view, p.path, funToken, "")
				if resp.StatusCode != 200 {
					t.Fatalf("%s %s: %d %s", class, p.path, resp.StatusCode, b)
				}
				bodies = append(bodies, b)
			}
			if p.name == "glance" {
				bodies = append(bodies, richGlance(t, strings.ToLower(class)))
			}
			checkShapeUnion(t, "app-"+p.name+"-"+strings.ToLower(class), bodies...)
		}
	}
}

func TestContractShapesAppPause(t *testing.T) {
	r := newFunRigWith(t, "Paladin", 5, func(r *funRig, _ *FunConfig) {
		r.pause = NewPauseAPI()
		r.pause.Bind(&realPause{})
	})
	resp, b := r.do("GET", r.view, "/api/pause", funToken, "")
	if resp.StatusCode != 200 {
		t.Fatalf("/api/pause: %d %s", resp.StatusCode, b)
	}
	checkApp(t, "pause", b)
}

func TestContractShapesAppAlerts(t *testing.T) {
	r, eng := alertsRig(t, "Paladin", nil)
	_ = eng
	resp, b := r.do("GET", r.view, AlertsRoute, funToken, "")
	if resp.StatusCode != 200 {
		t.Fatalf("/api/alerts: %d %s", resp.StatusCode, b)
	}
	checkApp(t, "alerts", b)
}

// richQuestRig is newQuestRigLevel with the parts the bot wires into the desk: the full readiness of a chunk (reasons, old
// floor, sentence), the mode meter, the hero's level, a ledger for what a quest pays and the hero's latest refusal. The
// readiness answers are fixtures; the view built around them is the real desk.
func richQuestRig(t *testing.T, class string, clvl int) *questRig {
	t.Helper()
	b, err := questboard.Load()
	if err != nil {
		t.Fatal(err)
	}
	st, err := questboard.Open(b, t.TempDir(), "Testy")
	if err != nil {
		t.Fatal(err)
	}
	f := questboard.NewFake(b, class, clvl)
	x := questboard.NewExec(b, st, f, f, questboard.Options{Enabled: true, Ledger: func() questboard.Ledger { return ledgerFake{} }})
	r := &questRig{t: t, f: f, x: x, api: NewQuestsAPI(), now: time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)}
	r.desk = questboard.NewDesk(b, questboard.DeskConfig{
		Exec:  func() (*questboard.Exec, *questboard.Store) { return x, st },
		Class: func() string { return class },
		Level: func() int { return clvl },
		Now:   func() time.Time { r.mu.Lock(); defer r.mu.Unlock(); return r.now },
		Explain: func(questboard.Quest, questboard.Chunk) (questboard.Readiness, bool) {
			return questboard.Readiness{Word: questboard.ReadySafe, LegacyFloor: 1, FromLegacy: true,
				Reasons:  []questboard.Reason{{Code: "no_merc", Text: "have no merc"}, {Code: "legacy_only", Text: "are judged by the old level guide only"}},
				Sentence: "You have no merc and are judged by the old level guide only: safe"}, true
		},
		Meter: func(mode string, st questboard.Status) *questboard.Meter {
			m := questboard.BuildMeter(mode, mode, questboard.Target{Quest: "den_of_evil", Chunk: "clear_den", Title: "Den of Evil", Word: questboard.ReadyTooHard, Floor: 1}, true, clvl, "")
			return &m
		},
		Refusal: func() (questboard.RefusalFacts, bool) {
			return questboard.RefusalFacts{Need: "no_merc", Wake: "a mercenary is hired", Seen: r.now}, true
		},
	})
	r.api.Bind(r.desk)
	o := AnswerOptions{Token: "tok", Origins: []string{"http://ok.test"}}
	r.post, r.view = r.api.PostHandler(o), r.api.Handler()
	return r
}

func TestContractShapesAppQuests(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		r := newQuestRig(t, class, 12)
		bodies := [][]byte{[]byte(r.get())}
		// the board as a live bot serves it: the hero's level wired in (the meter), a ledger (what a quest pays), and a
		// quest the player started and stopped (the stopped list)
		rich := richQuestRig(t, class, 6)
		if _, err := rich.x.AutoTick(questboard.AutoInput{Calm: true, Level: 6}); err != nil { // the board's own line on why it waits
			t.Fatal(err)
		}
		bodies = append(bodies, []byte(rich.get()))
		rich.do("/api/quests/den_of_evil/start", `{}`)
		rich.tick(1)
		rich.do("/api/quests/den_of_evil/cancel", `{"chunk":"clear_den","confirm":true}`)
		bodies = append(bodies, []byte(rich.get()))
		checkShapeUnion(t, "app-quests-"+class, bodies...)
	}
}

// richPoints is /api/hero/points of the real desk the way the live bot runs it: a plan locked by default (so the road is
// there, with rows, the respec price and the hand-off; by default or chosen), worn gear that asks for strength, and unspent points or none. The
// plan tables and rows are fixtures; the road is built by points.BuildRoad.
func richPoints(t *testing.T, class d2.Class, statPts int, byDefault bool) []byte {
	t.Helper()
	cls := strings.ToLower(class.String())
	table := map[string]string{"paladin": "paladin-normal30-v2", "sorceress": "sorceress_normal30"}[cls]
	skills := map[string][]string{"paladin": {"Might", "Holy Fire"}, "sorceress": {"Fire Bolt", "Frozen Armor"}}[cls]
	p := d2.Player{Class: class, Level: 10, Strength: 20, Vitality: 20, StatPoints: statPts, SkillPoints: 1, Gold: 300}
	tb := points.Tables{
		Classes: []*data.CharClass{{Name: "Sorceress", Code: "sor", Str: 10, LifePerVit: 8, ManaPerEnergy: 8, StaminaPerVit: 4}, {Name: "Paladin", Code: "pal", Str: 25, LifePerVit: 12, ManaPerEnergy: 6, StaminaPerVit: 4}},
		Skills: []*data.Skill{
			{ID: 36, Key: "Fire Bolt", Name: "Fire Bolt", Class: "sor", Page: 1, ReqLevel: 1, MaxLevel: 20},
			{ID: 42, Key: "Frozen Armor", Name: "Frozen Armor", Class: "sor", Page: 1, ReqLevel: 1, MaxLevel: 20},
			{ID: 96, Key: "Might", Name: "Might", Class: "pal", Page: 1, ReqLevel: 1, MaxLevel: 20, Aura: true},
			{ID: 123, Key: "Holy Fire", Name: "Holy Fire", Class: "pal", Page: 1, ReqLevel: 1, MaxLevel: 20, Aura: true},
		},
	}
	rows := []points.PreviewRow{
		{Clvl: 2, Skills: []points.PreviewSkill{{Skill: skills[0], Points: 1}}},
		{Clvl: 4, Skills: []points.PreviewSkill{{Skill: skills[1], Points: 1}}, Stats: map[string]int{"str": 5}},
		{Clvl: 12, Skills: []points.PreviewSkill{{Skill: skills[0], Points: 2}}},
	}
	// the catalogue's later tables of the build are listed too, so the road can name the level where the plan moves on
	infos := []points.BuildInfo{{Name: table, Label: cls, Class: cls, Tier: points.BuildSupported, Preview: rows}}
	if doc, err := plandata.Catalog(); err == nil {
		if cb, err := doc.BuildForTable(table); err == nil {
			for _, v := range cb.Variants {
				if v.Table != table {
					infos = append(infos, points.BuildInfo{Name: v.Table, Label: cls, Class: cls, Tier: points.BuildSupported, Preview: rows})
				}
			}
		}
	}
	desk := points.NewDesk(points.Config{
		Hero: "Wire", T: tb, Dir: t.TempDir(), Now: func() time.Time { return time.Unix(1_800_000_000, 0) },
		Player:      func() *d2.Player { q := p; return &q },
		Fresh:       func(context.Context) (*d2.Player, error) { q := p; return &q, nil },
		Verbs:       func() points.Verbs { return points.Verbs{Stat: true, Skill: true, Via: "d2d verbs"} },
		Gear:        func() []points.GearReq { return []points.GearReq{{Slot: "weapon", Item: "Crystal Sword", Str: 43}} },
		Builds:      func() []points.BuildInfo { return infos },
		Next:        func(string, string, *d2.Player) ([]points.Step, error) { return nil, nil },
		Respec:      func() points.RespecParams { return points.RespecParams{BaseGold: 500, PerLevel: 100, MinGold: 1000} },
		DefaultPlan: func(string, int) (string, error) { return table, nil },
	})
	if byDefault {
		desk.AutoAllocOnce(context.Background()) // a hero with no plan adopts the class default (user decision 2026-12-08)
	} else if r := desk.SetBuild(table, false); !r.OK {
		t.Fatalf("lock %s: %+v", table, r)
	}
	api := NewPointsAPI()
	api.Bind(desk)
	w := httptest.NewRecorder()
	api.Handler().ServeHTTP(w, httptest.NewRequest("GET", PointsRoute, nil))
	if w.Code != 200 {
		t.Fatalf("/api/hero/points %s: %d %s", cls, w.Code, w.Body)
	}
	return w.Body.Bytes()
}

func TestContractShapesAppPoints(t *testing.T) {
	for _, c := range []struct {
		class d2.Class
		name  string
	}{{d2.Sorceress, "sorceress"}, {d2.Paladin, "paladin"}} {
		r := newPointsRig(t, c.class)
		code, body := r.get()
		if code != 200 {
			t.Fatalf("/api/hero/points %s: %d %s", c.name, code, body)
		}
		// with points to place, and with none (the + buttons then say why they are off)
		checkShapeUnion(t, "app-points-"+c.name, []byte(body), richPoints(t, c.class, 3, false), richPoints(t, c.class, 0, true))
	}
}

func TestContractShapesAppCharacters(t *testing.T) {
	var bodies [][]byte
	// measured: Create and Switch are off and caps.why says why
	for _, measured := range []bool{false, true} {
		a, _ := charRig(t, measured)
		w := httptest.NewRecorder()
		a.Handler().ServeHTTP(w, httptest.NewRequest("GET", CharactersRoute, nil))
		if w.Code != 200 {
			t.Fatalf("/api/characters: %d %s", w.Code, w.Body)
		}
		bodies = append(bodies, w.Body.Bytes())
	}
	checkShapeUnion(t, "app-characters", bodies...)
}

// richLoadoutDesk answers what the bot's desk answers once the hero is in a game: the slots the hero plays with their sealed
// words, the tray with a skill the loadout cannot use, the presets, the lanes, and the merc and gear lines. The skill names per
// class are data of this fixture; their lane, label and tactic come from the real capability table.
type richLoadoutDesk struct{ class string }

func (d richLoadoutDesk) View() (LoadoutView, error) {
	caps, err := loadout.DefaultCaps()
	if err != nil {
		return LoadoutView{}, err
	}
	names := map[string][]string{"paladin": {"Zeal", "Attack", "Holy Fire", "Might"}, "sorceress": {"Blizzard", "Attack", "Frozen Armor", "Static Field"}}[d.class]
	v := LoadoutView{Schema: LoadoutSchema, Hero: "Wire", Class: d.class, Level: 17, Follow: loadout.FollowExample, Origin: "example", Editable: true,
		Survival: "Your hero drinks, steps back, leaves the game and escapes on its own rules, whatever the loadout says.",
		Sealed:   map[string]string{"groups": "only against a group", "resting": "only while the hero rests and its life is low", "hurt": "in a fight, when life is low and the belt runs short", "not immune": "only against a target the element does not spare"},
		Lanes:    []LoadoutLaneLabel{{ID: "cast", Label: "Casts", Hint: "the first that has something to do is cast"}, {ID: "aura", Label: "Aura", Hint: "the first that applies is on"}},
		Presets:  []LoadoutPreset{{Follow: "example", Label: "Example"}, {Follow: "auto", Label: "Auto: the hero's own guess"}}}
	for i, n := range names {
		u, _ := caps.Use(n)
		row := LoadoutRow{Skill: n, Lane: u.Lane, Label: u.Label, When: u.Tactic, State: "usable"}
		switch i {
		case 2:
			row.State = "not-learned"
		case 3:
			row.Sealed = []string{"resting", "hurt"}
		}
		v.Slots = append(v.Slots, row)
		v.Tray = append(v.Tray, LoadoutSkill{Skill: n, Points: i + 1, State: "usable", Lane: u.Lane, Label: u.Label, When: u.Tactic})
	}
	v.Tray = append(v.Tray, LoadoutSkill{Skill: "Charge", Points: 1, State: "unsupported"})
	alive := true
	v.Merc = &LoadoutMerc{Type: "Desert Mercenary", Level: 17, Alive: &alive}
	v.Gear = &LoadoutGear{Weapon: "Gnarled Staff", Armor: "Quilted Armor", Tier: "2"}
	return v, nil
}

func (richLoadoutDesk) Put(string, []byte) (LoadoutView, error) {
	return LoadoutView{}, ErrLoadoutNotReady
}
func (richLoadoutDesk) Undo(string) (LoadoutView, error) { return LoadoutView{}, ErrLoadoutNotReady }

func TestContractShapesAppLoadout(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		var bodies [][]byte
		for _, desk := range []LoadoutDesk{&fakeLoadoutDesk{class: class}, richLoadoutDesk{class}} {
			api := NewLoadoutAPI()
			view, _ := loadoutMuxes(api, AnswerOptions{Token: "tok", Origins: []string{"http://view"}})
			api.Bind(desk)
			w := httptest.NewRecorder()
			view.ServeHTTP(w, httptest.NewRequest("GET", "/api/loadout", nil))
			if w.Code != 200 {
				t.Fatalf("/api/loadout %s: %d %s", class, w.Code, w.Body)
			}
			bodies = append(bodies, w.Body.Bytes())
		}
		checkShapeUnion(t, "app-loadout-"+class, bodies...)
	}
}

func TestContractShapesAppHistory(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 1, 0, 0, time.UTC)
	src := histSrc{SensesSource: sensesFixture(t), now: now, s: []senses.Sample{
		{At: now.Add(-10 * time.Second), Life: 100, Mana: 80, Area: 1, Act: senses.ActWalk, Why: "walk", Level: 5, XP: 900},
		{At: now.Add(-2 * time.Second), Life: 62, Mana: 40, Area: 1, Act: senses.ActCombat, Why: "fight", Level: 5, XP: 960}}}
	w := httptest.NewRecorder()
	(&Senses{Src: src, Lock: FixedTier(1)}).Handler().ServeHTTP(w, httptest.NewRequest("GET", "/api/history", nil))
	if w.Code != 200 {
		t.Fatalf("/api/history: %d %s", w.Code, w.Body)
	}
	checkApp(t, "history", w.Body.Bytes())
}

func TestContractShapesAppUpdate(t *testing.T) {
	u := &fakeUpdater{status: selfupdate.Status{State: "idle", Running: "0.3.0", Available: &selfupdate.Available{Version: "0.4.0", Notes: "n"}}}
	view, _ := serveUpdate(t, "tok", u)
	for _, p := range []string{"status", "settings"} {
		code, body := req(t, "GET", view+"/api/update/"+p, "tok", "", nil)
		if code != 200 {
			t.Fatalf("/api/update/%s: %d %s", p, code, body)
		}
		checkApp(t, "update-"+p, []byte(body))
	}
}

// Wirepin ratchet: every path botsample.sh samples must have a shape golden (or be in appNoGolden with the reason). The list
// is read from the script, so a path the app starts reading shows up here as a missing golden instead of passing unseen.
var appGolden = map[string]string{
	"config": "config-paladin", "hero": "hero-paladin", "vault": "vault-tabs-on", "glance": "app-glance-paladin",
	"uptime": "app-uptime-paladin", "quests": "app-quests-paladin", "alerts": "app-alerts", "journal": "app-journal-paladin",
	"characters": "app-characters", "codex": "app-codex-paladin", "commands": "app-commands-paladin", "history": "app-history",
	"loadout": "app-loadout-paladin", "pause": "app-pause", "update/status": "app-update-status",
	"update/settings": "app-update-settings", "hero/points": "app-points-paladin", "log?tab=now": "app-log-now-paladin",
}

var appNoGolden = map[string]string{}

func TestContractCoversEveryBotsamplePath(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "ui", "tools", "botsample.sh"))
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, l := range strings.Split(string(b), "\n") {
		if rest, ok := strings.CutPrefix(l, "paths=\""); ok {
			paths = strings.Fields(strings.TrimSuffix(rest, "\""))
		}
	}
	if len(paths) < 17 {
		t.Fatalf("botsample.sh paths= line not found or shrank: %v", paths)
	}
	for _, p := range paths {
		if why, ok := appNoGolden[p]; ok {
			t.Logf("%s: no golden: %s", p, why)
			continue
		}
		name, ok := appGolden[p]
		if !ok {
			t.Errorf("%s: botsample.sh samples it but no shape golden is registered (add it to appGolden, or to appNoGolden with the reason)", p)
			continue
		}
		if _, err := os.Stat(filepath.Join("testdata", "contract", name+".shape")); err != nil {
			t.Errorf("%s: golden %s.shape is missing", p, name)
		}
	}
}
