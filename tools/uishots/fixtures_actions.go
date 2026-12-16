package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"d2lod-bot/internal/automation"
	"d2lod-bot/internal/currency"
	"d2lod-bot/internal/merc"
	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/watch"
)

// Action fixtures (card uifixture2): the POST verbs the app sends, answered by the real handlers of internal/watch over small
// stateful desks, so the success path changes what the next GET shows and the refusal path says the bot's own words. The
// pictures never use them: with no scenario nothing here is mounted and every route answers as before.
//
//	-scenario ok       every verb works and moves state (a sale removes the item and pays the stash, an equip moves the item,
//	                   a switch flips, a charter order needs approve, a merc revive takes a few seconds)
//	-scenario refuse   every verb is refused with the words the bot sends (409 state, 402 insufficient, locked, list_changed)
//	-merc none|dead|alive   the mercenary at the start (none shows Claim, dead shows Revive)
//
// Only requests without a page query (the native app) see the stateful answers; a page that carries its own state in the query
// (quests=, glance=, chars=, lo=) keeps its frozen picture.
var (
	fxScenario  string
	fxMercStart = "dead"
	fxClass     = "sorceress"
)

// setScenario checks the two flags of serve.
func setScenario(scenario, mercStart string) error {
	switch scenario {
	case "", "ok", "refuse":
	default:
		return fmt.Errorf("scenario %q: want ok or refuse", scenario)
	}
	switch mercStart {
	case "":
		mercStart = "dead"
	case "none", "dead", "alive":
	default:
		return fmt.Errorf("merc %q: want none, dead or alive", mercStart)
	}
	fxScenario, fxMercStart = scenario, mercStart
	if fxScenario != "" {
		vaultModeLast = "act" // the native app sends no vault= query: it gets the action vault
	}
	return nil
}

func fxActive() bool   { return fxScenario != "" }
func fxRefusing() bool { return fxScenario == "refuse" }

// fxPurse is the gold of the pack and of the stash, shared by Repair, the mercenary and the vault.
type fxPurse struct {
	mu          sync.Mutex
	gold, stash int
}

func (p *fxPurse) get() (int, int) { p.mu.Lock(); defer p.mu.Unlock(); return p.gold, p.stash }

var fxWallet = &fxPurse{gold: 1240, stash: 5300}

// fxRefusal is an error the watch routes turn into a 409 with the bot's code and words (watch.invRefusal).
type fxRefusal struct{ code, reason string }

func (r *fxRefusal) Error() string { return r.reason }
func (r *fxRefusal) Kind() string  { return r.code }

// ---- repair -------------------------------------------------------------------------------------------------------------------

type fxRepair struct {
	mu     sync.Mutex
	broken bool
	req    map[string]any
}

const fxRepairCost = 180

func (r *fxRepair) isBroken() bool { r.mu.Lock(); defer r.mu.Unlock(); return r.broken }

func (r *fxRepair) View() any {
	r.mu.Lock()
	defer r.mu.Unlock()
	gold, _ := fxWallet.get()
	gear := []any{}
	for _, g := range repairFixture["gear"].([]any) {
		m := map[string]any{}
		for k, v := range g.(map[string]any) {
			m[k] = v
		}
		if !r.broken {
			m["dur"], m["pct"] = m["max"], 100
			delete(m, "broken")
			delete(m, "warn")
		}
		gear = append(gear, m)
	}
	v := map[string]any{"schema": 2, "mode": "manual", "modes": []any{}, "warnPct": 25, "inTown": true, "gear": gear}
	btn := map[string]any{"action": "request", "label": "Repair now", "enabled": r.broken}
	if r.broken {
		v["estimate"], v["worst"] = fxRepairCost, "Short Staff is broken."
	} else {
		btn["action"], btn["reason"] = "none", "nothing worn is damaged"
	}
	if r.req != nil {
		v["request"] = r.req
	}
	v["trip"] = map[string]any{"state": "idle", "button": btn, "gold": gold, "maxTrips": 2}
	return v
}

// Request answers the Repair now button. The words are internal/repair's own (V repair.go Request).
func (r *fxRepair) Request() (any, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case fxRefusing():
		return nil, &fxRefusal{"pact", "a Pact forbids repairs"}
	case !r.broken:
		return nil, &fxRefusal{"undamaged", "nothing worn is damaged"}
	}
	fxWallet.mu.Lock()
	fxWallet.gold -= fxRepairCost
	fxWallet.mu.Unlock()
	r.broken = false
	r.req = map[string]any{"state": "done", "at": time.Now().Unix(), "doneAt": time.Now().Unix(), "kind": "repair"}
	return r.req, nil
}

func (r *fxRepair) Cancel() error { return &fxRefusal{"none", "no repair is requested"} }

// ---- mercenary ------------------------------------------------------------------------------------------------------------------

// fxMerc is the player's mercenary orders (V internal/watch/mercapi.go, internal/merc/playerrevive.go). A revive or a claim
// stays queued for fxMercDelay, like the walk to the NPC, then settles.
type fxMerc struct {
	mu    sync.Mutex
	state string // none, dead, alive
	req   *merc.PlayerRequest
	kind  string // revive or claim
	since time.Time
}

// fxMercDelay is how long a revive or a claim stays queued (a variable so a test settles at once).
var fxMercDelay = 4 * time.Second

const (
	fxRevive     = 220
	fxReviveNeed = 330 // the policy's bar: price x the revive multiple plus the reserve
)

func newFxMerc() *fxMerc { return &fxMerc{state: fxMercStart} }

func (m *fxMerc) settle() {
	if m.req == nil || m.req.State != merc.ReqQueued || time.Since(m.since) < fxMercDelay {
		return
	}
	m.req.State, m.state = merc.ReqDone, "alive"
	if m.kind == "revive" {
		fxWallet.mu.Lock()
		fxWallet.gold -= fxRevive
		fxWallet.mu.Unlock()
	}
}

func (m *fxMerc) state2() string { m.mu.Lock(); defer m.mu.Unlock(); m.settle(); return m.state }

func (m *fxMerc) View() any {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.settle()
	gold, _ := fxWallet.get()
	v := merc.PlayerView{Schema: merc.ViewSchema, State: m.state, Gold: gold, Request: m.req}
	label := "Revive mercenary"
	switch {
	case m.state == "dead":
		v.Price, v.Need = fxRevive, fxReviveNeed
		switch {
		case m.req != nil && m.req.State == merc.ReqQueued:
			v.Button = merc.Button{Action: merc.ActionCancel, Label: "Cancel revive", Enabled: true}
		case gold < fxReviveNeed && !fxRefusing():
			v.Button = merc.Button{Action: merc.ActionNone, Label: label, Reason: fmt.Sprintf("need %d more gold", fxReviveNeed-gold)}
		default:
			v.Button = merc.Button{Action: merc.ActionRequest, Label: label, Enabled: true}
		}
	default:
		v.Button = merc.Button{Action: merc.ActionNone, Label: label, Reason: "the mercenary is alive"}
		if m.state == "none" {
			v.Button.Reason = "no mercenary is hired"
		}
	}
	return v
}

func (m *fxMerc) Request() (any, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.settle()
	gold, _ := fxWallet.get()
	switch {
	case m.state != "dead":
		return nil, &fxRefusal{"state", "the mercenary is alive"}
	case m.req != nil && m.req.State == merc.ReqQueued:
		return nil, &fxRefusal{"queued", "the bot is reviving him now"}
	case fxRefusing() || gold < fxReviveNeed:
		return nil, &fxRefusal{"state", fmt.Sprintf("need %d more gold", max(fxReviveNeed-gold, 1))}
	}
	m.req, m.kind, m.since = &merc.PlayerRequest{State: merc.ReqQueued, At: time.Now().Unix()}, "revive", time.Now()
	return *m.req, nil
}

func (m *fxMerc) Cancel() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.settle()
	if m.req == nil || m.req.State != merc.ReqQueued || m.kind != "revive" {
		return &fxRefusal{"none", "there is no waiting revive request"}
	}
	m.req.State = merc.ReqCancelled
	return nil
}

// Claim is the free Rogue (V cmd/d2bot/mercplayer.go: the same words).
func (m *fxMerc) Claim() (any, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.settle()
	if fxRefusing() || m.state != "none" {
		return nil, &fxRefusal{"state", "the free Rogue is not on offer: Blood Raven is not dead on Normal, or a mercenary was already hired"}
	}
	m.req, m.kind, m.since = &merc.PlayerRequest{State: merc.ReqQueued, At: time.Now().Unix()}, "claim", time.Now()
	return map[string]string{"state": "queued"}, nil
}

// ---- orders, with the charter -----------------------------------------------------------------------------------------------------

// fxPlacer is the charter sink of POST /api/orders: a go order to a zone above the hero costs tally, and only an approved
// order pays it (V funwire.go place, tallystrip.go PlaceOrder: 402 charter-needed, then the same body with approve).
type fxPlacer struct {
	hub     *watch.Hub
	mu      sync.Mutex
	tally   int64
	raven   bool // the Blood Raven proposal was answered with Go now
	charter map[string]int64
}

func newFxPlacer(hub *watch.Hub) *fxPlacer {
	p := &fxPlacer{hub: hub, tally: 60, charter: map[string]int64{"Dark Wood": 20, "Black Marsh": 40}}
	if fxRefusing() {
		p.tally = 5
	}
	return p
}

func (p *fxPlacer) PlaceOrder(r watch.OrderRequest, approve bool) (watch.Order, currency.Quote, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var q currency.Quote
	if price, ok := p.charter[r.Area]; ok && r.Kind == watch.OrderGo {
		q = currency.Quote{Area: r.Area, Min: 10, Max: 14, Level: 6, Above: 4, Price: price,
			Text: fmt.Sprintf("%s is meant for levels 10 to 14 and I am level 6. A charter costs %d tally.", r.Area, price)}
		if !approve {
			return watch.Order{}, q, fmt.Errorf("%w: %s", currency.ErrCharterNeeded, q.Text)
		}
		if p.tally < price {
			return watch.Order{}, q, fmt.Errorf("%w: a charter costs %d, you have %d", currency.ErrInsufficient, price, p.tally)
		}
	}
	o, err := p.hub.Give(r)
	if err != nil {
		return o, q, err
	}
	p.tally -= q.Price
	if r.Area == "Burial Grounds" {
		p.raven = true
	}
	return o, q, nil
}

func (p *fxPlacer) ravenDone() bool { p.mu.Lock(); defer p.mu.Unlock(); return p.raven }

// ---- automation ------------------------------------------------------------------------------------------------------------------

// newFxAutomation is the real gate over the shipped catalog: two automations earned by a hero feat, one waiting for the
// account (1 of 3 heroes), so a switch can flip and a locked one refuses with 409 locked.
func newFxAutomation(dir string) (watch.AutomationDesk, error) {
	cat, err := automation.Shipped()
	if err != nil {
		return nil, err
	}
	led := &automation.Ledger{Path: filepath.Join(dir, "ledger.jsonl")}
	now := time.Now()
	for _, a := range cat.Automations {
		switch a.ID {
		case "auto_quests", "auto_vault_tidy", "auto_merc":
			led.Record("Sorc", a.Feat, false, now)
		case "auto_equip":
			led.Record("Zapp", a.Feat, false, now)
		}
	}
	g := automation.NewGate(cat, led, func() string { return "Sorc" }, filepath.Join(dir, "switches.json"), func(string) string { return "" })
	if fxRefusing() {
		return fxLockedDesk{g}, nil
	}
	return g, nil
}

// fxUnlocksNext is GET /api/unlocks/next: the first locked ladder entry as its teaser (shape V: watch.UnlocksNext; the words are U).
func fxUnlocksNext(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"schema":"watch.unlocks.next/1","next":{"id":"vault_tab_2","group":"vault","tier":2,"open":false,"title":"A second vault tab","teaser":"Clear Act II on Normal with any hero.","price":400,"how":"Earn it, or pay 400 tally."}}`))
}

// newFxUnlocksOnly is the default mode: the two read routes of the Unlocks panel over the same desk as the scenarios, so a
// plain fixture shows On, Off and Locked rows and the teaser. A request with a Referer (a picture page) is next's, as before.
func newFxUnlocksOnly(dir string, next http.Handler) (http.Handler, error) {
	desk, err := newFxAutomation(dir)
	if err != nil {
		return nil, err
	}
	auto := watch.AutomationHandler(desk)
	// the default state shows one Off row: the viewer starts with every earned switch On, so turn one off here
	if _, err := desk.SetSwitch("auto_vault_tidy", false); err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	for _, p := range watch.AutomationRoutes[:1] {
		mux.Handle(p, auto)
	}
	mux.HandleFunc(watch.UnlocksNextRoute, fxUnlocksNext)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.Referer() == "" {
			if _, pattern := mux.Handler(r); pattern != "" {
				mux.ServeHTTP(w, r)
				return
			}
		}
		next.ServeHTTP(w, r)
	}), nil
}

// fxLockedDesk shows the switches but refuses every change, like a bot whose automation was locked after the page loaded.
type fxLockedDesk struct{ watch.AutomationDesk }

func (fxLockedDesk) SetSwitch(string, bool) (bool, error) { return false, nil }

// ---- quests -------------------------------------------------------------------------------------------------------------------------

// fxChoice is the item choice source (the Imbue of Tools of the Trade): three candidates, one spend.
type fxChoice struct {
	mu    sync.Mutex
	spent bool
}

func (c *fxChoice) Candidates(string) (questboard.CandidateList, error) {
	return questboard.CandidateList{AsOf: time.Now(), Items: []questboard.Candidate{
		{Item: 101, Name: "Quilted Armor", Slot: "body", Where: "pack", Quality: "normal", Adds: questboard.Adds{Text: "becomes rare"}},
		{Item: 102, Name: "Short Staff", Slot: "weapon", Where: "worn", Quality: "normal", Adds: questboard.Adds{Text: "becomes rare"}, Warns: []string{"worn: it is taken off first"}},
		{Item: 103, Name: "Cap", Slot: "helm", Where: "pack", Quality: "normal", Adds: questboard.Adds{Text: "becomes rare"}},
	}}, nil
}

func (c *fxChoice) Spend(_ context.Context, _ string, _ uint32) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.spent {
		return questboard.SpendError{Code: "reward_unavailable"}
	}
	c.spent = true
	return nil
}

func (c *fxChoice) Reward(string) (questboard.RewardState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.spent {
		return questboard.RewardState{Granted: true}, nil
	}
	return questboard.RewardState{Pending: true}, nil
}

// fxQuests is the real quest desk over the scripted world. It moves one step per request at most once a second, so a started
// quest walks to its hand-in while the app polls.
type fxQuests struct {
	mu   sync.Mutex
	d    *questboard.Desk
	x    *questboard.Exec
	f    *questboard.Fake
	last time.Time
	skew atomic.Int64 // nanoseconds added to the clock after a press, so the desk's one-second view cache is stale at once
}

func (q *fxQuests) now() time.Time { return time.Now().Add(time.Duration(q.skew.Load())) }

func newFxQuests(dir string) (*fxQuests, error) {
	b, err := questboard.Load()
	if err != nil {
		return nil, err
	}
	st, err := questboard.Open(b, dir, "Sorc")
	if err != nil {
		return nil, err
	}
	class := "Sorceress"
	if fxClass == "paladin" {
		class = "Paladin"
	}
	f := questboard.NewFake(b, class, 30)
	f.PendingBit = true
	q := &fxQuests{f: f}
	x := questboard.NewExec(b, st, f, f, questboard.Options{Enabled: true, SM: true, Auto: questboard.DefaultAutoOptions(), Now: q.now})
	src := &fxChoice{}
	d := questboard.NewDesk(b, questboard.DeskConfig{
		Now:    q.now,
		Exec:   func() (*questboard.Exec, *questboard.Store) { return x, st },
		Class:  func() string { return class },
		Level:  func() int { return f.Level },
		Choice: func() questboard.ChoiceSource { return src },
	})
	q.d, q.x = d, x
	// the Imbue quest starts walking now and waits for the player's pick; the first board shows it
	if r := d.Start("tools_of_the_trade", ""); r.OK {
		for i := 0; i < 8; i++ {
			x.Tick(context.Background(), f.Step)
		}
	}
	return q, nil
}

func (q *fxQuests) tick(force bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if force {
		q.skew.Add(int64(2 * time.Second))
	}
	if force || time.Since(q.last) > time.Second {
		q.x.Tick(context.Background(), q.f.Step)
		q.last = time.Now()
		q.skew.Add(int64(2 * time.Second))
	}
}

// fxQuestDesk adds the refusal scenario: the verbs answer with the desk's own codes and words, without changing the board.
type fxQuestDesk struct{ *fxQuests }

func (d fxQuestDesk) View() questboard.View { d.tick(false); return d.d.View() }
func (d fxQuestDesk) after(r questboard.Reply) questboard.Reply {
	d.tick(true)
	return r
}
func (d fxQuestDesk) no(code, reason string, status int) questboard.Reply {
	return questboard.Reply{Code: code, Reason: reason, Status: status}
}
func (d fxQuestDesk) Start(q, c string) questboard.Reply {
	if fxRefusing() {
		return d.no(questboard.CodeNotReady, "Den of Evil is not ready: she would likely kill you. Train first.", http.StatusConflict)
	}
	return d.after(d.d.Start(q, c))
}
func (d fxQuestDesk) StartAnyway(q, c string) questboard.Reply { return d.after(d.d.StartAnyway(q, c)) }
func (d fxQuestDesk) HandIn(q, c string) questboard.Reply {
	if fxRefusing() {
		return d.no(questboard.CodeNotAwait, "Den of Evil is not waiting for the hand-in.", http.StatusConflict)
	}
	return d.after(d.d.HandIn(q, c))
}
func (d fxQuestDesk) Choose(q, c string, item uint32, nonce string) questboard.Reply {
	if fxRefusing() {
		nonce = "stale" // the list changed since the player looked: the desk's own list_changed answer
	}
	return d.after(d.d.Choose(q, c, item, nonce))
}
func (d fxQuestDesk) ChooseCancel(q, c string) questboard.Reply {
	return d.after(d.d.ChooseCancel(q, c))
}
func (d fxQuestDesk) ChooseSkip(q, c string) questboard.Reply { return d.after(d.d.ChooseSkip(q, c)) }
func (d fxQuestDesk) Cancel(q, c string) questboard.Reply     { return d.after(d.d.Cancel(q, c)) }
func (d fxQuestDesk) Retry(q, c string) questboard.Reply      { return d.after(d.d.Retry(q, c)) }
func (d fxQuestDesk) SetMode(m string) questboard.Reply {
	if fxRefusing() {
		return d.no(questboard.CodePaused, "The bot is paused; resume it before changing the mode.", http.StatusConflict) // U: the words of this refusal
	}
	return d.d.SetMode(m)
}
func (d fxQuestDesk) SetAuto(q string, on bool) questboard.Reply {
	if fxRefusing() {
		return d.no(questboard.CodeAutoNever, "Den of Evil starts by itself while the quest board is on and the hero is ready; there is no switch for it.", http.StatusConflict)
	}
	return d.d.SetAuto(q, on)
}
func (d fxQuestDesk) DismissAway() questboard.Reply  { return d.d.DismissAway() }
func (d fxQuestDesk) Record(e questboard.AuditEvent) { d.d.Record(e) }

// ---- the wrapper --------------------------------------------------------------------------------------------------------------------

type actionFx struct {
	hub    *watch.Hub
	next   http.Handler
	repair *fxRepair
	merc   *fxMerc
	placer *fxPlacer
	quests *fxQuests
	mux    *http.ServeMux
}

func ao(r *http.Request) watch.AnswerOptions {
	return watch.AnswerOptions{Origins: []string{"http://" + r.Host}}
}

// newActionFx builds the desks and the routes in front of next. It returns next itself when no scenario is set.
func newActionFx(hub *watch.Hub, next http.Handler) (http.Handler, error) {
	dir, err := os.MkdirTemp("", "uishots-actions-")
	if err != nil {
		return nil, err
	}
	if !fxActive() {
		return newFxUnlocksOnly(dir, next)
	}
	fxWallet.mu.Lock()
	fxWallet.gold, fxWallet.stash = 1240, 5300
	fxWallet.mu.Unlock()
	fx := &actionFx{hub: hub, next: next, repair: &fxRepair{broken: true}, merc: newFxMerc(), placer: newFxPlacer(hub), mux: http.NewServeMux()}
	hub.SetOrderPlacer(fx.placer)
	if fxRefusing() { // fill the queue: the orders refuse with the hub's own "at most 5 open orders"
		for i := 0; i < watch.MaxOpenOrders; i++ {
			if _, err := hub.Give(watch.OrderRequest{Kind: watch.OrderGo, Area: "Blood Moor", Minutes: 20}); err != nil {
				break
			}
		}
	}
	if fx.quests, err = newFxQuests(filepath.Join(dir, "quests")); err != nil {
		return nil, err
	}
	desk, err := newFxAutomation(dir)
	if err != nil {
		return nil, err
	}

	rm := watch.NewRepairAPI()
	rm.Bind(fx.repair)
	mercAPI := watch.NewMercAPI()
	mercAPI.Bind(fx.merc)
	qa := watch.NewQuestsAPI()
	qa.Bind(fxQuestDesk{fx.quests})

	both := func(get, post func(*http.Request) http.Handler) http.HandlerFunc { // GET and POST of one path
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				post(r).ServeHTTP(w, r)
			} else {
				get(r).ServeHTTP(w, r)
			}
		}
	}
	forward := func(*http.Request) http.Handler { return fx.next }
	answer := func(r *http.Request) http.Handler { return hub.AnswerHandler(ao(r)) }
	for _, p := range []string{"/api/orders", "/api/orders/cancel", "/api/answer", "/api/confirm", "/api/revoke", "/api/revoke-all"} {
		fx.mux.HandleFunc(p, both(forward, answer))
	}
	fx.mux.HandleFunc("/api/repair/request", func(w http.ResponseWriter, r *http.Request) { rm.PostHandler(ao(r)).ServeHTTP(w, r) })
	fx.mux.HandleFunc("/api/repair/cancel", func(w http.ResponseWriter, r *http.Request) { rm.PostHandler(ao(r)).ServeHTTP(w, r) })
	fx.mux.HandleFunc("/api/repair", both(func(r *http.Request) http.Handler { return rm.Handler() },
		func(r *http.Request) http.Handler { // the recorded glance rows post here: the same Repair now
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/api/repair/request"
			return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { rm.PostHandler(ao(r)).ServeHTTP(w, r2) })
		}))
	fx.mux.Handle("/api/merc", mercAPI.Handler())
	for _, p := range watch.MercPostRoutes {
		fx.mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) { mercAPI.PostHandler(ao(r)).ServeHTTP(w, r) })
	}
	for _, p := range watch.AutomationRoutes {
		fx.mux.Handle(p, watch.AutomationHandler(desk))
	}
	fx.mux.HandleFunc(watch.UnlocksNextRoute, fxUnlocksNext)
	fx.mux.HandleFunc("/api/automation/switch", func(w http.ResponseWriter, r *http.Request) {
		watch.AutomationAnswerHandler(desk, ao(r)).ServeHTTP(w, r)
	})
	fx.mux.HandleFunc("/api/quests", func(w http.ResponseWriter, r *http.Request) {
		if r.Referer() != "" { // a page with its own variant keeps the frozen picture
			fx.next.ServeHTTP(w, r)
			return
		}
		qa.Handler().ServeHTTP(w, r)
	})
	fx.mux.HandleFunc("/api/quests/", func(w http.ResponseWriter, r *http.Request) { qa.PostHandler(ao(r)).ServeHTTP(w, r) })
	// Characters: the page's own variants (a Referer) keep the frozen picture; the native app gets the stateful desk.
	ca := watch.NewCharactersAPI()
	ca.Bind(newFxCharsDesk())
	fx.mux.HandleFunc(watch.CharactersRoute, both(func(r *http.Request) http.Handler {
		if r.Referer() != "" {
			return fx.next
		}
		return ca.Handler()
	}, func(r *http.Request) http.Handler { return ca.PostHandler(ao(r), watch.CharactersRoute) }))
	for _, p := range watch.CharactersPostRoutes[1:] {
		fx.mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) { ca.PostHandler(ao(r), p).ServeHTTP(w, r) })
	}
	if err := mountFxBuild(fx, dir); err != nil {
		return nil, err
	}
	fx.mux.Handle(watch.CharactersRulesRoute, ca.RulesHandler())
	fx.mux.Handle(watch.PlansRoute, watch.NewSetupAPI().PlansHandler())
	fx.mux.HandleFunc(watch.GlanceRoute, fx.glance)
	return fx, nil
}

func (fx *actionFx) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if _, pattern := fx.mux.Handler(r); pattern != "" {
		fx.mux.ServeHTTP(w, r)
		return
	}
	fx.next.ServeHTTP(w, r)
}

// glance is the frozen glance with the rows and lights the desks above give: the gear row until Repair now ran, the Blood
// Raven proposal until Go now ran, the mercenary row of its state and the quest rows of the real board.
func (fx *actionFx) glance(w http.ResponseWriter, r *http.Request) {
	if r.Referer() != "" {
		fx.next.ServeHTTP(w, r)
		return
	}
	rec := httptest.NewRecorder()
	fx.next.ServeHTTP(rec, r)
	var v map[string]any
	if json.Unmarshal(rec.Body.Bytes(), &v) != nil {
		fx.next.ServeHTTP(w, r)
		return
	}
	var needs []watch.GlanceNeed
	light := func(l, word, detail string) map[string]any {
		return map[string]any{"light": l, "word": word, "detail": detail}
	}
	health, _ := v["health"].(map[string]any)
	if health == nil {
		health = map[string]any{}
	}
	if fx.repair.isBroken() {
		needs = append(needs, watch.GlanceNeed{ID: "gear", Kind: "gear", Sev: "danger", Text: "Weapon broken", Sub: "repair is about 180 gold",
			Actions: []watch.GlanceVerb{{Label: "Repair now", Post: "/api/repair/request", Body: json.RawMessage(`{}`)}}})
		health["gear"] = light("bad", "broken", "The weapon is broken; a repair is about 180 gold.")
	} else {
		health["gear"] = light("ok", "sound", "")
	}
	if !fx.placer.ravenDone() {
		needs = append(needs, watch.GlanceNeed{ID: "raven", Kind: "proposal", Sev: "warn", Text: "Go for Blood Raven at level 9? The level guide says so",
			Actions: []watch.GlanceVerb{{Label: "Go now", Post: "/api/orders", Body: json.RawMessage(`{"kind":"go","area":"Burial Grounds","minutes":20,"replace":true}`)}}})
	}
	switch fx.merc.state2() {
	case "dead":
		needs = append(needs, watch.GlanceNeed{ID: "merc", Kind: "merc", Sev: "warn", Text: "Mercenary is dead",
			Actions: []watch.GlanceVerb{{Label: "Revive", Post: "/api/merc/revive", Body: json.RawMessage(`{}`)}}})
		health["merc"] = light("bad", "Dead", "The mercenary is dead and the hero fights without him")
	case "none":
		needs = append(needs, watch.GlanceNeed{ID: "merc:claim", Kind: "merc_hire", Sev: "info", Text: "Kashya offers a free Rogue for killing Blood Raven. Take her now?",
			Sub:     "Hiring any mercenary first forfeits her. Once you tap, the hero walks to Kashya at the next safe moment.",
			Actions: []watch.GlanceVerb{{Label: "Take her", Post: "/api/merc/claim", Body: json.RawMessage(`{}`)}}})
		health["merc"] = light("warn", "None", "No mercenary is hired")
	default:
		health["merc"] = light("ok", "Alive", "")
	}
	for _, n := range fx.quests.d.View().Needs { // the same shapes cmd/d2bot/questwire.go builds
		g := watch.GlanceNeed{ID: n.ID, Kind: n.Kind, Sev: n.Sev, Text: n.Text, Sub: n.Sub, Actions: []watch.GlanceVerb{}}
		for _, a := range n.Actions {
			body, _ := json.Marshal(a.Body)
			g.Actions = append(g.Actions, watch.GlanceVerb{Label: a.Label, Post: a.Post, Body: body})
		}
		needs = append(needs, g)
	}
	v["needs"], v["health"] = needs, health
	js(w, v)
}

// ---- the vault: instant sale, Equip and Identify with gold -----------------------------------------------------------------------

const fxConfirmAt = 2000 // loot.vaultSellConfirm: a sale at or above this asks for the second tap

// fxVaultActor is the instant sale and the gold identify of the bot's Vault page over the real store: a sale removes the
// records and pays the stash, an identify reveals the record and charges the stash. The refusal scenario leaves the store alone.
type fxVaultActor struct{ *fixtureActor }

func (a *fxVaultActor) Act(ctx context.Context) watch.VaultActView {
	v := a.fixtureActor.Act(ctx)
	v.Sell.Instant, v.Sell.ConfirmAt = true, fxConfirmAt
	v.Reveal.Methods = []string{"gold"}
	return v
}

func (a *fxVaultActor) SaleOn(context.Context) (bool, string) { return true, "" }

func (a *fxVaultActor) SaleQuote(_ context.Context, ids []string) watch.VaultSaleQuote {
	_, stash := fxWallet.get()
	q := watch.VaultSaleQuote{Asked: len(ids), Lines: []watch.VaultSaleLine{}, Stash: stash, ConfirmAt: fxConfirmAt}
	pinned := 0
	for _, id := range ids {
		r, ok := a.st.Get(id)
		switch {
		case !ok:
		case r.Pin:
			pinned++
		default:
			q.Count, q.Total = q.Count+1, q.Total+r.Value
			q.Lines = append(q.Lines, watch.VaultSaleLine{ID: id, Gold: r.Value})
		}
	}
	if pinned > 0 {
		q.Reasons = append(q.Reasons, watch.VaultSaleReason{Code: "pinned", N: pinned, Why: "pinned items are never sold"})
	}
	q.StashAfter, q.NeedConfirm = stash+q.Total, q.Total >= fxConfirmAt
	return q
}

func (a *fxVaultActor) SellNow(ctx context.Context, ids []string, ack bool) ([]watch.VaultKeepResult, *watch.VaultSale) {
	q := a.SaleQuote(ctx, ids)
	var out []watch.VaultKeepResult
	switch {
	case fxRefusing():
		for _, id := range ids {
			out = append(out, watch.VaultKeepResult{ID: id, Code: "room", Why: "no room in the stash"})
		}
		return out, nil
	case q.NeedConfirm && !ack:
		for _, id := range ids {
			out = append(out, watch.VaultKeepResult{ID: id, Code: "ack", Why: fmt.Sprintf("a sale of %d gold or more needs the second tap", fxConfirmAt)})
		}
		return out, nil
	}
	done, gold := 0, 0
	for _, l := range q.Lines {
		if err := a.st.SellNow(l.ID, l.Gold, "ui"); err != nil {
			out = append(out, watch.VaultKeepResult{ID: l.ID, Code: "state", Why: err.Error()})
			continue
		}
		done, gold = done+1, gold+l.Gold
		out = append(out, watch.VaultKeepResult{ID: l.ID, OK: true})
	}
	for _, id := range ids {
		if r, ok := a.st.Get(id); ok && r.Pin {
			out = append(out, watch.VaultKeepResult{ID: id, Code: "pinned", Why: vaultPinnedWhy})
		}
	}
	fxWallet.mu.Lock()
	fxWallet.stash += gold
	after := fxWallet.stash
	fxWallet.mu.Unlock()
	if done == 0 {
		return out, nil
	}
	return out, &watch.VaultSale{ID: "ui", State: "done", Items: len(ids), Done: done, Gold: gold, StashBefore: after - gold, StashAfter: after,
		Line: fmt.Sprintf("Sold %d for %d gold. Stash: %d.", done, gold, after)}
}

const vaultPinnedWhy = "pinned items are never sold" // V internal/vault ErrPinned

func (a *fxVaultActor) GoldInfo(context.Context) watch.VaultGoldInfo {
	_, stash := fxWallet.get()
	n := 0
	for _, r := range a.st.Dump() {
		if r.State == vault.Recorded && !r.Identified {
			n++
		}
	}
	return watch.VaultGoldInfo{On: true, ScrollGold: 80, Stash: stash, ConfirmAt: fxConfirmAt, Decode: true, Unrevealed: n}
}

func (a *fxVaultActor) EnqueueRevealGold(_ context.Context, ids []string, _ int, _ bool) ([]watch.VaultKeepResult, *watch.VaultGoldOrder) {
	var out []watch.VaultKeepResult
	done := 0
	for _, id := range ids {
		_, stash := fxWallet.get()
		r, ok := a.st.Get(id)
		switch {
		case !ok:
			out = append(out, watch.VaultKeepResult{ID: id, Code: "missing", Why: "no such item"})
		case r.Identified:
			out = append(out, watch.VaultKeepResult{ID: id, Code: "state", Why: "it is identified already"})
		case fxRefusing() || stash < 80:
			out = append(out, watch.VaultKeepResult{ID: id, Code: "gold", Why: fmt.Sprintf("the stash holds %d gold; an identify costs 80", stash)})
		default:
			it := r.Item
			it.Identified, it.Name = true, "Fine "+r.Name
			if err := a.st.Reveal(id, it); err != nil {
				out = append(out, watch.VaultKeepResult{ID: id, Code: "state", Why: err.Error()})
				continue
			}
			fxWallet.mu.Lock()
			fxWallet.stash -= 80
			fxWallet.mu.Unlock()
			done++
			out = append(out, watch.VaultKeepResult{ID: id, OK: true})
		}
	}
	if done == 0 {
		return out, nil
	}
	_, after := fxWallet.get()
	return out, &watch.VaultGoldOrder{ID: "ui", State: "revealed", Total: done, Want: len(ids), Done: done, Paid: 80 * done, StashAfter: after,
		Line: fmt.Sprintf("Identified %d for %d gold. Stash: %d.", done, 80*done, after)}
}

func (a *fxVaultActor) EnqueueRevealGoldAll(ctx context.Context, max int, confirm bool, _ string) ([]watch.VaultKeepResult, *watch.VaultGoldOrder) {
	var ids []string
	for _, r := range a.st.Dump() {
		if r.State == vault.Recorded && !r.Identified {
			ids = append(ids, r.ID)
		}
	}
	return a.EnqueueRevealGold(ctx, ids, max, confirm)
}

func (a *fxVaultActor) CancelGold() (watch.VaultGoldOrder, bool) {
	return watch.VaultGoldOrder{}, false
}

// fxEquipper is one-tap Equip (Equip v2, direct): the piece leaves the vault and is worn; what was worn in the slot comes back
// into the vault. The refusal words are the fixture page's own ("only a Paladin can use it").
type fxEquipper struct {
	fixtureEquip
	mu   sync.Mutex
	worn map[string]string // slot to the name worn there
	seq  int
}

func newFxEquipper(st *vault.Store) *fxEquipper {
	return &fxEquipper{fixtureEquip: fixtureEquip{st: st}, worn: map[string]string{"head": "Skull Cap", "rhand": "Short Staff"}}
}

var fxSlots = map[string]string{"cap": "head", "wsp": "rhand", "lrg": "lhand", "lgl": "gloves", "rin": "lring", "amu": "neck", "bow": "rhand", "hax": "rhand", "vbt": "feet"}

func (e *fxEquipper) Gate(context.Context) (bool, string, string) { return true, "", "" }
func (e *fxEquipper) Direct(context.Context) bool                 { return true }

func (e *fxEquipper) Preview(id string) (any, bool) {
	v, ok := e.fixtureEquip.Preview(id)
	if m, isMap := v.(map[string]any); ok && isMap {
		m["enabled"] = true
		delete(m, "offWhy")
	}
	return v, ok
}

func (e *fxEquipper) one(id string) watch.VaultKeepResult {
	r, ok := e.st.Get(id)
	switch {
	case !ok:
		return watch.VaultKeepResult{ID: id, Code: "missing", Why: "no such item"}
	case fxRefusing():
		return watch.VaultKeepResult{ID: id, Code: "class", Why: "only a Paladin can use it"}
	}
	slot, wearable := fxSlots[r.Code]
	if !wearable {
		return watch.VaultKeepResult{ID: id, Code: "wear", Why: "this item is not worn"}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	old := e.worn[slot]
	if err := e.st.Discard(id, "equipped"); err != nil {
		return watch.VaultKeepResult{ID: id, Code: "state", Why: err.Error()}
	}
	e.worn[slot] = r.Name
	res := watch.VaultKeepResult{ID: id, OK: true, Direct: true, Slot: slot, Where: "vault"}
	if old != "" { // the piece that was worn goes back into the vault
		e.seq++
		back := r.Item
		back.ID, back.Name, back.Quality, back.Identified = "", old, 2, true
		back.Raw = fmt.Sprintf("%08x%08x", 0xe0000+e.seq, 0xb0000+e.seq)
		if nr, err := e.st.Add(back); err == nil {
			res.Removed = []string{nr.ID}
		}
	}
	return res
}

func (e *fxEquipper) Enqueue(_ context.Context, id, _ string, _ bool) watch.VaultKeepResult {
	return e.one(id)
}

func (e *fxEquipper) EnqueueSet(_ context.Context, ids []string, _ bool) []watch.VaultKeepResult {
	var out []watch.VaultKeepResult
	for _, id := range ids {
		out = append(out, e.one(id))
	}
	return out
}

func (e *fxEquipper) Cancel(id string) watch.VaultKeepResult {
	return watch.VaultKeepResult{ID: id, Code: "state", Why: "nothing is queued for it"}
}
