package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/appetite"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/loadout"
	"d2lod-bot/internal/loadoutwords"
	"d2lod-bot/internal/unlock"
	"d2lod-bot/internal/watch"
)

// The Loadout tab fixture (card loadouteditor): /watch/loadout against fake heroes, no game data. The mode comes from
// the page's lo= (the Referer for its API calls): paladin (the example, then whatever the click flow saves), sorceress,
// necro (a side-loop class: read-only with the ceiling line), off (no desk: the page says the loadout is not available).
// Writes go to the same origin, so a press shows the real reply. /__loadout?lo=MODE&step=N&w=&h= is the click flow:
// the page in an iframe of w by h, the first N steps of the flow run, PASS and FAIL lines below the frame.

type fxLoadoutRow struct {
	skill  string
	sealed []string
	state  string
}

type fxLoadout struct {
	mu      sync.Mutex
	class   string
	ceiling bool
	level   int
	example []fxLoadoutRow
	auto    []string
	tray    map[string]int // skill -> points; the state comes from the capability table
	cur     *loadout.File
	prev    *loadout.File
	saves   int
	usable  func(word string) bool // the words mode's lock check; nil: every word is locked
	amounts bool                   // choosing a word's amount is earned (card loadoutamounts)
}

// fxWordsMode is a Paladin with an own list and the real word account over a fake stash (3,000 gold, no reserve): the
// first champion revealed tough (free: the account's first word), level 12 revealed mana (2,500, affordable), close and
// far (4,000 each, short). Nothing is written to disk.
func fxWordsMode() *watch.LoadoutAPI {
	d := &fxLoadout{class: "paladin", level: 14,
		cur:  &loadout.File{Schema: loadout.Schema, Class: "paladin", Slots: []loadout.Slot{{Skill: "Zeal"}, {Skill: "Might"}, {Skill: "Holy Fire"}, {Skill: "Attack"}}},
		tray: map[string]int{"Attack": 1, "Zeal": 6, "Might": 3, "Holy Fire": 4, "Prayer": 1}}
	return fxWordsAPI(d, []unlock.Event{{Type: unlock.EvCodexFirst, Sub: "champion", Name: "Bishibosh"}, {Type: unlock.EvLevel, N: 12}})
}

// fxWordsAPI binds the desk d to the real word account over a fake stash of 3,000 gold, after the given reveals.
func fxWordsAPI(d *fxLoadout, events []unlock.Event) *watch.LoadoutAPI {
	acct, err := loadoutwords.New(nil, nil)
	if err != nil {
		panic(err)
	}
	clock := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	acct.Profile, acct.Hero = "fixture", func() string { return "Fixture" }
	acct.Now = func() time.Time { clock = clock.Add(time.Second); return clock }
	acct.Payer = &fxStash{gold: 3000}
	acct.Upkeep = func(context.Context) (appetite.Costs, int, error) { return appetite.Costs{}, 0, nil }
	for _, ev := range events {
		if err := acct.Observe(ev); err != nil {
			panic(err)
		}
	}
	d.usable = acct.Usable
	a := watch.NewLoadoutAPI()
	a.Bind(d)
	a.BindWords(acct)
	return a
}

// fxStash is the fake stash-gold path: idempotent by order id, never below zero.
type fxStash struct {
	mu   sync.Mutex
	gold int
	paid map[string]bool
}

func (s *fxStash) Stash(context.Context) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.gold, nil
}

func (s *fxStash) PayGold(_ context.Context, amount int, order string) (d2dctl.PayResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.paid[order] {
		return d2dctl.PayResult{Order: order, Already: true, StashAfter: s.gold}, nil
	}
	if amount > s.gold {
		return d2dctl.PayResult{}, d2dctl.ErrPayShort
	}
	if s.paid == nil {
		s.paid = map[string]bool{}
	}
	s.paid[order], s.gold = true, s.gold-amount
	return d2dctl.PayResult{Paid: amount, StashAfter: s.gold, Order: order}, nil
}

var (
	fxLoadoutMu    sync.Mutex
	fxLoadoutModes map[string]*watch.LoadoutAPI
	fxLoadoutCaps  *loadout.Caps
)

// fxLoadouts returns the fixture desks by mode; reset builds them anew (the click flow starts from the example).
func fxLoadouts(reset ...bool) map[string]*watch.LoadoutAPI {
	fxLoadoutMu.Lock()
	defer fxLoadoutMu.Unlock()
	if fxLoadoutModes == nil || len(reset) > 0 {
		c, err := loadout.DefaultCaps()
		if err != nil {
			panic(err)
		}
		fxLoadoutCaps = c
		bind := func(d *fxLoadout) *watch.LoadoutAPI { a := watch.NewLoadoutAPI(); a.Bind(d); return a }
		fxLoadoutModes = map[string]*watch.LoadoutAPI{
			"paladin": bind(&fxLoadout{class: "paladin", level: 14, example: []fxLoadoutRow{{skill: "Zeal"}, {skill: "Sacrifice", state: "not-learned"},
				{skill: "Holy Fire", sealed: []string{"groups"}}, {skill: "Might"}, {skill: "Prayer", sealed: []string{"resting", "hurt"}}},
				auto: []string{"Zeal", "Holy Fire"},
				tray: map[string]int{"Attack": 1, "Zeal": 6, "Might": 3, "Holy Fire": 4, "Prayer": 1, "Resist Fire": 1, "Vengeance": 1, "Smite": 1}}),
			"sorceress": bind(&fxLoadout{class: "sorceress", level: 18, example: []fxLoadoutRow{{skill: "Frozen Armor"}, {skill: "Blizzard", state: "not-learned"}, {skill: "Ice Bolt"}},
				auto: []string{"Ice Bolt", "Frozen Armor"}, tray: map[string]int{"Attack": 1, "Ice Bolt": 8, "Frozen Armor": 3, "Fire Bolt": 1, "Warmth": 1, "Lightning": 1, "Teleport": 1}}),
			"necro": bind(&fxLoadout{class: "necromancer", ceiling: true, level: 12, example: []fxLoadoutRow{{skill: "Teeth"}, {skill: "Bone Armor"}},
				tray: map[string]int{"Attack": 1, "Teeth": 5, "Bone Armor": 2, "Raise Skeleton": 4}}),
			"off": watch.NewLoadoutAPI(),
		}
		fxLoadoutModes["words"] = fxWordsMode()
		for _, k := range []string{"paladin", "sorceress", "words"} {
			bindFxPanels(fxLoadoutModes[k], false, false, false, "balanced")
		}
		fxLanesModes(fxLoadoutModes)
		fxPanelsModes(fxLoadoutModes)
	}
	return fxLoadoutModes
}

func (d *fxLoadout) file() *loadout.File {
	if d.cur == nil {
		return loadout.Example(d.class)
	}
	return d.cur
}

func (d *fxLoadout) rev() string {
	if d.cur == nil {
		return ""
	}
	return "r" + strconv.Itoa(d.saves)
}

func (d *fxLoadout) row(skill string, sealed []string, state string) watch.LoadoutRow {
	u, why := fxLoadoutCaps.Use(skill)
	r := watch.LoadoutRow{Skill: skill, Lane: u.Lane, Label: u.Label, When: u.Tactic, State: "usable", Sealed: sealed}
	if _, ok := d.tray[skill]; !ok {
		r.State = "not-learned"
	}
	if state != "" {
		r.State = state
	}
	if why != "" && u.Lane != loadout.LaneMove && sealed == nil && state == "" {
		r.State, r.When = "unsupported", ""
	}
	return r
}

func (d *fxLoadout) View() (watch.LoadoutView, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.view(), nil
}

func (d *fxLoadout) view() watch.LoadoutView {
	f := d.file()
	v := watch.LoadoutView{Schema: watch.LoadoutSchema, Rev: d.rev(), Saved: d.cur != nil, CanUndo: d.prev != nil,
		Hero: "Fixture", Class: d.class, Level: d.level, Follow: f.Follow, Origin: "example", Editable: !d.ceiling,
		Survival: "Your hero drinks, steps back, leaves the game and escapes on its own rules, whatever the loadout says.",
		Sealed:   map[string]string{"groups": "only against a group", "resting": "only while the hero rests and its life is low", "hurt": "in a fight, when life is low and the belt runs short"},
		Lanes: []watch.LoadoutLaneLabel{{ID: "cast", Label: "Casts", Hint: "the first that has something to do is cast"},
			{ID: "aura", Label: "Aura", Hint: "the first that applies is on"}, {ID: "move", Label: "Move", Hint: "closes gaps on its own rules"}}}
	// the Sorceress fixture reads merc and gear in full, the Paladin only the merc (its gear shows "not read yet")
	alive := true
	switch d.class {
	case "sorceress":
		v.Merc = &watch.LoadoutMerc{Name: "Greiz", Type: "Desert Mercenary", Level: 17, Alive: &alive}
		v.Gear = &watch.LoadoutGear{Weapon: "Gnarled Staff", Armor: "Quilted Armor", Tier: "2"}
	case "paladin":
		v.Merc = &watch.LoadoutMerc{None: true}
	}
	if d.ceiling {
		v.Ceiling = "Your hero follows its example for now."
	}
	switch f.Follow {
	case loadout.FollowExample:
		for _, r := range d.example {
			v.Slots = append(v.Slots, d.row(r.skill, r.sealed, r.state))
		}
	case loadout.FollowAuto:
		v.Origin = "auto"
		for _, s := range d.auto {
			v.Slots = append(v.Slots, d.row(s, nil, ""))
		}
	default:
		v.Origin = "own"
		for _, s := range f.Slots {
			r := d.row(s.Skill, nil, "")
			for _, w := range s.When {
				r.Words = append(r.Words, w.Word)
				if w.N != 0 {
					if r.Amounts == nil {
						r.Amounts = map[string]int{}
					}
					r.Amounts[w.Word] = w.N
				}
			}
			v.Slots = append(v.Slots, r)
		}
	}
	names := make([]string, 0, len(d.tray))
	for n := range d.tray {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		s := watch.LoadoutSkill{Skill: n, Points: d.tray[n], State: "usable"}
		row, ok := fxLoadoutCaps.Row(n)
		u, why := fxLoadoutCaps.Use(n)
		switch {
		case ok && row.Delivery != nil && row.Delivery.Purpose == "passive":
			s.State = "passive"
		case !ok || (why != "" && u.Lane != loadout.LaneMove):
			s.State = "unsupported"
			if ok {
				s.Lane = u.Lane // the lane page lists a blocked skill under its own lane
			}
		default:
			s.Lane, s.Label, s.When = u.Lane, u.Label, u.Tactic
		}
		v.Tray = append(v.Tray, s)
	}
	v.Presets = []watch.LoadoutPreset{{Follow: "example", Label: "Example"}}
	if d.auto != nil {
		v.Presets = append(v.Presets, watch.LoadoutPreset{Follow: "auto", Label: "Auto: the hero's own guess"})
	}
	return v
}

func (d *fxLoadout) Put(rev string, b []byte) (watch.LoadoutView, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if rev != d.rev() {
		return watch.LoadoutView{}, watch.LoadoutConflict{Rev: d.rev()}
	}
	f, err := loadout.Decode(b)
	if err != nil {
		return watch.LoadoutView{}, &loadout.Error{Problems: []loadout.Problem{{Code: "bad_file", Slot: -1, Text: err.Error()}}}
	}
	if d.ceiling && f.Follow != loadout.FollowExample {
		return watch.LoadoutView{}, watch.ErrLoadoutCeiling
	}
	lib := &loadout.Library{Class: d.class, Example: &loadout.Preset{ID: d.class, Class: d.class}, Auto: func() (*loadout.Preset, error) { return &loadout.Preset{Class: d.class}, nil }}
	if err := loadout.Validate(f, d.class, fxLoadoutCaps, lib); err != nil {
		return watch.LoadoutView{}, err
	}
	if err := loadout.CheckLocked(f, d.usable); err != nil {
		return watch.LoadoutView{}, err
	}
	if !d.amounts {
		if w, err := loadout.ShippedWords(); err == nil {
			if err := loadout.CheckAmounts(w, f); err != nil {
				return watch.LoadoutView{}, err
			}
		}
	}
	d.prev, d.cur = d.file(), f
	d.saves++
	return d.view(), nil
}

func (d *fxLoadout) Undo(rev string) (watch.LoadoutView, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if rev != d.rev() {
		return watch.LoadoutView{}, watch.LoadoutConflict{Rev: d.rev()}
	}
	if d.prev == nil {
		return watch.LoadoutView{}, watch.ErrLoadoutNoUndo
	}
	d.cur, d.prev = d.prev, d.cur
	d.saves++
	return d.view(), nil
}

func loadoutModeOf(r *http.Request) string {
	mode := r.URL.Query().Get("lo")
	if mode == "" {
		if ref, err := url.Parse(r.Referer()); err == nil {
			mode = ref.Query().Get("lo")
		}
	}
	if _, ok := fxLoadouts()[mode]; !ok {
		mode = "paladin"
		if r.Referer() == "" && fxClass == "sorceress" { // the native app: the loadout of the served hero, not the page default
			mode = "sorceress"
		}
	}
	return mode
}

// mountLoadout serves the page, GET and PUT /api/loadout (one path, by method) and the undo route, plus the click flow.
func mountLoadout(m *http.ServeMux) {
	o := func(r *http.Request) watch.AnswerOptions {
		return watch.AnswerOptions{Origins: []string{"http://" + r.Host}}
	}
	for _, p := range watch.LoadoutRoutes {
		route := p
		m.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			api := fxLoadouts()[loadoutModeOf(r)]
			if slices.Contains(watch.LoadoutPutRoutes, route) && r.Method == http.MethodPut || route == "/api/loadout" && r.Method != http.MethodGet && r.Method != http.MethodHead {
				api.PutHandler(o(r)).ServeHTTP(w, r)
				return
			}
			if route == watch.LoadoutWordsRoute && r.Method == http.MethodPost { // one mux here: the bot splits viewer and answer
				api.PostHandler(o(r)).ServeHTTP(w, r)
				return
			}
			if route == "/watch/loadout" && r.URL.Query().Get("frame") == "1" {
				// the click flow frames the page: the same page with the page CSP's frame-ancestors relaxed to this origin
				rec := httptest.NewRecorder()
				api.Handler().ServeHTTP(rec, r)
				for k, v := range rec.Header() {
					w.Header()[k] = v
				}
				w.Header().Set("Content-Security-Policy", strings.Replace(rec.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'", "frame-ancestors 'self'", 1))
				w.WriteHeader(rec.Code)
				w.Write(rec.Body.Bytes())
				return
			}
			api.Handler().ServeHTTP(w, r)
		})
	}
	for _, p := range watch.LoadoutPostRoutes {
		if p == watch.LoadoutWordsRoute {
			continue // served above by method
		}
		m.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			fxLoadouts()[loadoutModeOf(r)].PostHandler(o(r)).ServeHTTP(w, r)
		})
	}
	m.HandleFunc("/__loadout", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		fxLoadouts(true)
		wd, _ := strconv.Atoi(q.Get("w"))
		ht, _ := strconv.Atoi(q.Get("h"))
		if wd <= 0 {
			wd = 390
		}
		if ht <= 0 {
			ht = 844
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!DOCTYPE html><html><head><meta charset="utf-8"><title>loadout flow</title></head><body style="margin:0;background:#111;color:#ddd;font:12px monospace">`+
			`<iframe id="f" width="%d" height="%d" style="border:0;display:block"></iframe><pre id="out"></pre><script src="/__loadout.js"></script></body></html>`, wd, ht)
	})
	m.HandleFunc("/__loadout.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(loadoutFlowJS))
	})
}

// panelsFlowJS is the panels' part of the click flow (modes panels and panelsapply): preview, reorder, advisor, survival.
const panelsFlowJS = `
  const panelsFlow = (earned) => [
    ['the preview: intro, six situations, the first one picked', async () => {
      ok(await until(() => !$('#lopreviewc').hidden && /It would use/.test($('#lopvout').textContent)), 'preview drawn');
      ok($('#lopvintro').textContent === 'This shows which skill your loadout would pick. It does not predict how the fight goes.', 'intro line');
      ok($$('#lopvpresets [data-preset]').length === 6 && $$('#lopvtweaks select').length === 6, 'six situations and six tweaks');
      ok(/It would use Zeal/.test($('#lopvhead').textContent) && /Same choice/.test($('#lopvdiff').textContent), 'boss: ' + $('#lopvhead').textContent);
    }],
    ['low mana and a caster at range', async () => {
      $('#lopvpresets [data-preset=lowmana]').click();
      ok(await until(() => /plain attack/.test($('#lopvhead').textContent)), 'low mana: ' + $('#lopvhead').textContent);
      $('#lopvpresets [data-preset=caster]').click();
      ok(await until(() => /after walking up/.test($('#lopvhead').textContent)), 'caster: ' + $('#lopvhead').textContent);
      change($('#lopv-distance'), 'close');
      ok(await until(() => !!$('#lopvcustom')), 'a tweak makes it Custom');
    }],
    ['a reorder updates the preview and the saved-versus-edited line', async () => {
      const g0 = laneRows('cast')[0].querySelector('[data-grip]'); g0.focus();
      key(g0, 'ArrowDown', true);
      ok(await until(() => /Holy Bolt/.test($('#lopvhead').textContent) && /saved list would use Zeal/.test($('#lopvdiff').textContent)), 'edited: ' + $('#lopvhead').textContent + ' / ' + $('#lopvdiff').textContent);
      $('#loundo').click();
      ok(await until(() => /Same choice/.test($('#lopvdiff').textContent)), 'undo: same again');
    }],
    ['advisor notes: shown, Apply ' + (earned ? 'earned' : 'not yet earned'), async () => {
      ok(await until(() => $$('#loadvnotes [data-note]').length >= 2), 'notes: ' + $$('#loadvnotes [data-note]').map((n) => n.dataset.note).join());
      const a = $('#loadvnotes [data-apply^="melee_first"]');
      ok(!!a && a.disabled === !earned, 'Apply ' + (earned ? 'enabled' : 'greyed'));
      ok(earned ? !$('#loadvnotes [data-lockcap]') : /Not yet earned/.test($('#loadvnotes [data-lockcap]').textContent), 'caption');
      ok(!/[0-9]/.test($('#loadvnotes').textContent.replace(/Show [0-9]+ dismissed/, '')), 'no number in a note');
      if (earned) {
        a.click(); await wait(100);
        ok(names()[0] === 'Holy Bolt' && /Not saved/.test($('#losave').textContent), 'Apply edited the draft: ' + names().join());
        $('#loundo').click(); await wait(100);
      }
      $('#loadvnotes [data-dismiss=all_mana]').click();
      ok(await until(() => !$('#loadvnotes [data-note=all_mana]') && !!$('#loadvrestore')), 'dismissed, restore offered');
    }],
    ['survival: dial words, a slider makes it Custom, the comparison in words', async () => {
      ok($$('#lodial [data-dial]').map((b) => b.textContent).join() === 'Cautious,Balanced,Aggressive', 'dial words');
      ok($('#lodial [data-dial=aggressive]').getAttribute('aria-pressed') === 'true', 'Aggressive is on');
      const s = $('#losl-drink'); s.value = '0'; s.dispatchEvent(new Event('input', { bubbles: true })); await wait(50);
      ok(!$('#lodialcustom').hidden && /Reads as/.test($('#losvread').textContent), 'custom: ' + $('#losvread').textContent);
      ok(!/[0-9]/.test($('#losurvp').textContent), 'no number on the survival panel');
      $('#losvsave').click();
      ok(await until(() => /Saved/.test($('#msg').textContent) && $('#losvsave').disabled), 'saved');
      $('#lodial [data-dial=balanced]').click(); await wait(50);
      ok($('#lodialcustom').hidden && !$('#losvsave').disabled, 'back to Balanced, not saved yet');
      $('#losvrevert').click(); await wait(50);
      ok(!$('#lodialcustom').hidden, 'revert');
    }],
  ];
`

// loadoutFlowJS is the click flow: every step acts on the page in the frame the way a player does (clicks, keys, a
// drag, picker changes) and checks what the page then shows. The frame's mode resets each run (?reset=1 on load).
const loadoutFlowJS = `(async () => {
  const q = new URLSearchParams(location.search), N = +(q.get('step') || 99), mode = q.get('lo') || 'paladin';
  const out = document.getElementById('out'), f = document.getElementById('f'), R = [];
  const ok = (c, m) => R.push((c ? 'PASS ' : 'FAIL ') + m);
  const wait = (ms) => new Promise((r) => setTimeout(r, ms));
  const until = async (fn, ms = 4000) => { for (let t = 0; t < ms; t += 50) { try { if (fn()) return true; } catch (e) {} await wait(50); } return false; };
  f.src = '/watch/loadout?lo=' + mode + '&theme=' + (q.get('theme') || 'dark') + '&frame=1';
  await new Promise((r) => f.addEventListener('load', r, { once: true }));
  const d = f.contentDocument, $ = (s) => d.querySelector(s), $$ = (s) => [...d.querySelectorAll(s)];
  const names = () => $$('#lobar [data-slot]').map((li) => { const s = li.querySelector('select'); return s ? s.value : li.querySelector('.lo-name').textContent; });
  const change = (el, v) => { el.value = v; el.dispatchEvent(new Event('change', { bubbles: true })); };
  const lane = (l) => $$('#lobar ul[data-lane=' + l + '] [data-slot]').map((li) => { const x = li.querySelector('select'); return x ? x.value : li.querySelector('.lo-name').textContent; });
  const rowOf = (skill) => $$('#lobar [data-slot]').find((li) => { const x = li.querySelector('select'); return (x ? x.value : li.querySelector('.lo-name').textContent) === skill; });
  const laneRows = (l) => $$('#lobar ul[data-lane=' + l + '] [data-slot]');
  const key = (el, k, alt) => el.dispatchEvent(new KeyboardEvent('keydown', { key: k, altKey: !!alt, bubbles: true, cancelable: true }));
  // a drag by the grip with pointer events: from the row's grip to the row at the target position (0-based, in its lane)
  const dragTo = async (li, to) => {
    const g = li.querySelector('[data-grip]'), rows = [...li.parentNode.querySelectorAll('[data-slot]')], tr = rows[to].getBoundingClientRect(), sr = li.getBoundingClientRect();
    const ev = (t, y) => new PointerEvent(t, { bubbles: true, cancelable: true, pointerId: 7, clientX: sr.left + 8, clientY: y });
    g.dispatchEvent(ev('pointerdown', sr.top + 4)); g.dispatchEvent(ev('pointermove', tr.top + 4)); g.dispatchEvent(ev('pointerup', tr.top + 4)); await wait(80);
  };
  const noNumber = (el) => !/[0-9]/.test(el.textContent);
  await until(() => $('#lofollow').textContent !== '');
` + panelsFlowJS + `
  const lanesFlow = (earned) => [
    ['the lanes: headers, rows by lane, grips, chips, the plain attack, a blocked skill named', async () => {
      ok(await until(() => $$('#lobar [data-slot]').length === 5), 'five rows: ' + names().join());
      ok($$('#lobar .lo-lane-h').map((h) => h.childNodes[0].textContent).join() === 'Casts,Aura,Move', 'lane headers');
      ok(lane('cast').join() === 'Zeal,Holy Bolt,Smite' && lane('aura').join() === 'Might,Holy Fire', 'rows by lane: ' + lane('cast').join() + ' | ' + lane('aura').join());
      ok(/No rows in this lane\./.test($('#lobar ul[data-lane=move]').textContent), 'an empty Move lane says so');
      ok($$('#lobar [data-fixed]').length === 1 && /Plain attack/.test($('#lobar [data-fixed]').textContent), 'the plain attack row stays last in Casts');
      ok($$('#lobar [data-grip]').length === 5 && $$('#lobar [data-up]').length === 5 && $$('#lobar [data-remove]').length === 5, 'a grip, arrows and remove on every row');
      ok(/^tough/.test($('#lobar [data-slot="0"] .lo-myword[data-word=tough]').textContent) && /always applies/.test($('#lobar [data-slot="1"] [data-addw]').textContent), 'a chip on Zeal, "always applies" on Might');
      ok(!/weak|better|viab|unplayed|damage/i.test(d.body.textContent), 'no game-knowledge hint on the page');
    }],
    ['reorder only inside a lane: grip drag with pointer events, Alt+arrows, buttons; the preview follows', async () => {
      const aura = lane('aura').join();
      await dragTo(laneRows('cast')[2], 0);
      ok(lane('cast').join() === 'Smite,Zeal,Holy Bolt' && lane('aura').join() === aura, 'drag put Smite first, the Aura lane is untouched: ' + lane('cast').join());
      await dragTo(laneRows('cast')[0], 0);
      ok(lane('cast')[0] === 'Smite', 'a drop in place changes nothing');
      ok(await until(() => /saved list would use Zeal/.test($('#lopvdiff').textContent)), 'the preview follows the reorder: ' + $('#lopvhead').textContent + ' / ' + $('#lopvdiff').textContent);
      const g = laneRows('aura')[0].querySelector('[data-grip]'); g.focus();
      key(g, 'ArrowUp', true); await wait(50);
      ok(lane('aura').join() === aura, 'Alt+Up on the top row does nothing');
      key(g, 'ArrowDown', true); await wait(50);
      ok(lane('aura').join() === aura.split(',').reverse().join() && d.activeElement.classList.contains('lo-grip'), 'Alt+Down moved the aura, the focus stayed on a grip');
      laneRows('cast')[1].querySelector('[data-down]').click(); await wait(50);
      ok(lane('cast').join() === 'Smite,Holy Bolt,Zeal', 'the down button: ' + lane('cast').join());
      $('#loundo').click(); await wait(50); $('#loundo').click(); await wait(50);
      ok(lane('cast').join() === 'Smite,Zeal,Holy Bolt', 'Undo change steps back');
    }],
    ['the word picker: owned, Learn, not yet earned; a chip says its amount in words', async () => {
      rowOf('Smite').querySelector('[data-addw]').click(); await wait(80);
      const pk = rowOf('Smite').querySelector('[data-picker]'), st = (id) => { const o = pk.querySelector('[data-word=' + id + ']'); return o && o.dataset.state; };
      ok(st('tough') === 'owned' && st('hurt') === 'revealed' && st('mana') === 'revealed' && st('opening') === 'hidden', 'states: ' + [...pk.querySelectorAll('.lo-wopt')].map((o) => o.dataset.word + ':' + o.dataset.state).join());
      ok(/Not yet earned/.test(pk.querySelector('[data-word=opening]').textContent), 'the earned caption on opening');
      ok(/1,500 gold/.test(pk.querySelector('[data-word=hurt]').textContent), 'hurt costs 1,500 gold');
      pk.querySelector('[data-learn=hurt]').click();
      ok(await until(() => { const o = rowOf('Smite').querySelector('[data-picker] [data-word=hurt]'); return o && o.dataset.state === 'owned'; }), 'hurt learned');
      rowOf('Smite').querySelector('[data-toggle=hurt]').click(); await wait(80);
      const chip = rowOf('Smite').querySelector('.lo-myword[data-word=hurt]');
      ok(!!chip && /^hurt: half/.test(chip.textContent) && !/[0-9]/.test(chip.textContent.replace(/\u2715/, '')), 'the chip reads in words: ' + (chip && chip.textContent));
      const sel = rowOf('Smite').querySelector('[data-amount=hurt]');
      if (earned) {
        ok(sel && !sel.disabled && !rowOf('Smite').querySelector('[data-lockcap=amounts]'), 'amounts earned: the choice is open');
        ok([...sel.options].map((o) => o.textContent).join() === 'a quarter,half,three quarters', 'the choices are words');
        change(sel, '25'); await wait(80);
        ok(/^hurt: a quarter/.test(rowOf('Smite').querySelector('.lo-myword[data-word=hurt]').textContent), 'the chip now says a quarter');
        $('#losavebtn').click();
        ok(await until(() => /Saved/.test($('#losave').textContent)), 'saved with a chosen amount');
        ok(/^hurt: a quarter/.test(rowOf('Smite').querySelector('.lo-myword[data-word=hurt]').textContent), 'the amount came back from the bot');
      } else {
        ok(sel && sel.disabled && /not yet earned/.test(rowOf('Smite').querySelector('[data-lockcap=amounts]').textContent), 'amounts locked: the select is disabled with the earned caption');
        ok(/five times/.test(rowOf('Smite').querySelector('[data-teaser=amounts]').textContent), 'the teaser says how it is earned');
        $('#losavebtn').click();
        ok(await until(() => /Saved/.test($('#losave').textContent)), 'saved with the default amount');
      }
      rowOf('Smite').querySelector('[data-removeword=hurt]').click(); await wait(80);
      ok(!rowOf('Smite').querySelector('.lo-myword[data-word=hurt]'), 'the chip is removed with its x');
    }],
    ['keyboard: the picker opens with Enter, closes with Escape, Done returns the focus', async () => {
      const add = rowOf('Zeal').querySelector('[data-addw]'); add.focus(); add.click(); await wait(80);
      ok(!!rowOf('Zeal').querySelector('[data-picker]'), 'open');
      rowOf('Zeal').querySelector('[data-picker]').dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })); await wait(80);
      ok(!rowOf('Zeal').querySelector('[data-picker]') && d.activeElement && d.activeElement.hasAttribute('data-addw'), 'Escape closed it and kept the focus on its chip');
    }],
  ];

  const flows = {
    paladin: [
      ['example is read-only with greyed, unlockable parts', async () => {
        ok(/Following: Example/.test($('#lofollow').textContent), 'follows the example: ' + $('#lofollow').textContent);
        ok(names().join() === 'Zeal,Sacrifice,Holy Fire,Might,Prayer', 'bar ' + names().join());
        ok($$('#lobar select').length === 0, 'no picker on the example');
        ok($$('.lo-word').length === 3 && $$('.lo-locked').length >= 5, 'sealed words and greyed parts');
        ok(!!$('#lomine') && !!$('#loauto'), 'Make it mine and Auto offered');
        ok($$('#lotray .lo-chip[data-state=unsupported]').length === 1 && /not supported yet/.test($('#lotray').textContent), 'not supported yet beside Vengeance');
        ok(!/weak|better|viab|unplayed|damage/i.test(d.body.textContent), 'no game-knowledge hint on the page');
      }],
      ['the sealed word explains itself', async () => {
        const w = $$('.lo-word')[1]; w.dispatchEvent(new MouseEvent('mouseenter'));
        await wait(100);
        ok(!$('#lo-tip').hidden && /not yours yet/.test($('#lo-tip').textContent), 'tooltip: ' + $('#lo-tip').textContent);
        const l = $$('#lobar .lo-chips .lo-locked')[0]; l.dispatchEvent(new MouseEvent('mouseenter')); await wait(100);
        ok(/unlocked later/.test($('#lo-tip').textContent), 'when tooltip: ' + $('#lo-tip').textContent);
        l.dispatchEvent(new MouseEvent('mouseleave'));
      }],
      ['Make it mine starts a draft with pickers', async () => {
        $('#lomine').click(); await wait(100);
        ok($$('#lobar select.lo-name').length === 5 && $('#lobar').dataset.mode === 'edit', 'pickers on every slot');
        ok(/Not saved/.test($('#losave').textContent) && /conditions stay with the example/.test($('#lonotes').textContent), 'draft line and the copy note');
        const opts = [...$$('#lobar select.lo-name')[0].options].map((o) => o.value);
        ok(!opts.includes('Vengeance') && !opts.includes('Bone Armor') && opts.includes('Smite'), 'picker lists only the hero\'s own usable skills: ' + opts.join());
      }],
      ['reorder in the lanes by keyboard, grip drag and buttons; add, remove, undo a change', async () => {
        ok($$('#lobar .lo-lane-h').map((h) => h.childNodes[0].textContent).join() === 'Casts,Aura,Move', 'lane headers');
        const g0 = laneRows('cast')[0].querySelector('[data-grip]'); g0.focus();
        key(g0, 'ArrowDown', false); await wait(50);
        ok(lane('cast')[0] === 'Zeal', 'a plain arrow does not move the row');
        key(g0, 'ArrowDown', true); await wait(50);
        ok(lane('cast').slice(0, 2).join() === 'Sacrifice,Zeal', 'Alt+Down moved Zeal: ' + lane('cast').join());
        ok(d.activeElement && d.activeElement.dataset.grip === '1' && d.activeElement.classList.contains('lo-grip'), 'focus follows the moved grip');
        const aura0 = lane('aura').join(), last = lane('aura').slice(-1)[0];
        await dragTo(laneRows('aura').slice(-1)[0], 0);
        ok(lane('aura')[0] === last && lane('aura').length === aura0.split(',').length, 'the grip drag put ' + last + ' first in its lane: ' + lane('aura').join());
        ok(lane('cast').slice(0, 2).join() === 'Sacrifice,Zeal', 'the cast lane did not change');
        await dragTo(laneRows('aura')[0], 0);
        ok(lane('aura')[0] === last, 'a drop in place changes nothing');
        const up = laneRows('cast')[1].querySelector('[data-up]'); up.click(); await wait(50);
        ok(lane('cast').slice(0, 2).join() === 'Zeal,Sacrifice', 'the up button moved Zeal back: ' + lane('cast').join());
        ok(laneRows('cast')[0].querySelector('[data-up]').disabled && laneRows('cast').slice(-1)[0].querySelector('[data-down]').disabled, 'the ends of a lane have a disabled arrow');
        change($('#loadd'), 'Smite'); await wait(50);
        ok(names().length === 6 && lane('cast').includes('Smite'), 'added Smite to the cast lane: ' + lane('cast').join());
        rowOf('Sacrifice').querySelector('[data-remove]').click(); await wait(50);
        ok(names().length === 5 && !names().includes('Sacrifice'), 'removed Sacrifice: ' + names().join());
        $('#loundo').click(); await wait(50);
        ok(names().includes('Sacrifice') && names().length === 6, 'Undo change brought it back: ' + names().join());
        change(laneRows('cast').slice(-1)[0].querySelector('select.lo-name'), 'Zeal'); await wait(50);
        ok(lane('cast').filter((n) => n === 'Zeal').length === 2, 'a slot picker set Zeal: ' + lane('cast').join());
      }],
      ['Save writes the own list', async () => {
        $('#losavebtn').click();
        ok(await until(() => /Your own list$/.test($('#lofollow').textContent)), 'saved: ' + $('#lofollow').textContent);
        ok(/Saved/.test($('#losave').textContent) && $('#lobar').dataset.mode === 'edit', 'saved and still editable');
        ok(!/set aside|keeps failing/.test($('#lonotes').textContent), 'no demotion note (card breakerdrop)');
      }],
      ['Auto, then undo the save, then back to the example', async () => {
        $('#loauto').click();
        ok(await until(() => /Auto/.test($('#lofollow').textContent)), 'Auto: ' + $('#lofollow').textContent);
        ok(names().join() === 'Zeal,Holy Fire' && $$('#lobar select').length === 0, 'Auto is read-only: ' + names().join());
        $('#loundo').click();
        ok(await until(() => /Your own list$/.test($('#lofollow').textContent)), 'Undo last save: ' + $('#lofollow').textContent);
        $('#loback').click();
        ok(await until(() => /Following: Example/.test($('#lofollow').textContent)), 'back to the example');
        ok(!!$('#lomine') && $$('#lobar select').length === 0, 'read-only again');
      }],
    ],
    words: [
      ['the Words card lists the revealed words with meaning, how and price', async () => {
        ok(await until(() => !$('#lowordsc').hidden), 'Words card shown');
        const rows = $$('#lowords .lo-wordrow:not([data-state=hidden])'), st = (id) => { const r = $('#lowords [data-word=' + id + ']'); return r && r.dataset.state; };
        ok(rows.length === 4 && st('tough') === 'owned' && st('mana') === 'revealed' && st('far') === 'revealed', 'four words: ' + rows.map((r) => r.dataset.word + ':' + r.dataset.state).join());
        ok(/first word was free/.test($('#lowords [data-word=tough]').textContent) && !/not active yet/.test($('#lowords [data-word=tough]').textContent), 'tough: yours, free, active');
        const mana = $('#lowords [data-word=mana]'), far = $('#lowords [data-word=far]');
        ok(/2,500 gold/.test(mana.textContent) && !mana.querySelector('button').disabled, 'mana: 2,500 gold, Buy enabled');
        ok(far.querySelector('button').disabled && /stash holds 3,000/.test(far.textContent), 'far: Buy disabled, says why');
        const how = mana.querySelector('.lo-how'); how.dispatchEvent(new MouseEvent('mouseenter')); await wait(100);
        ok(/level 6/.test($('#lo-tip').textContent), '[?] says how: ' + $('#lo-tip').textContent);
        how.dispatchEvent(new MouseEvent('mouseleave'));
        const hint = $('#lo').textContent.match(/.{0,30}(damage|weak|better|viab).{0,30}/i);
        ok(!hint, 'no purpose or viability hint on the page' + (hint ? ': ' + hint[0] : ''));
      }],
      ['the word picker offers owned words, a Learn for revealed ones, the earned caption for the rest', async () => {
        const add = $('#lobar [data-slot="0"] [data-addw]'); add.click(); await wait(80);
        const pk = $('#lobar [data-slot="0"] [data-picker]');
        ok(!!pk, 'the picker opened');
        const st = (id) => { const o = pk.querySelector('[data-word=' + id + ']'); return o && o.dataset.state; };
        ok(st('tough') === 'owned' && !pk.querySelector('[data-toggle=tough]').disabled, 'tough: owned, can be added');
        ok(st('mana') === 'revealed' && /2,500 gold/.test(pk.querySelector('[data-word=mana]').textContent) && !pk.querySelector('[data-learn=mana]').disabled, 'mana: revealed, 2,500 gold, Learn enabled');
        ok(st('far') === 'revealed' && pk.querySelector('[data-learn=far]').disabled, 'far: Learn disabled on an Attack slot');
        ok(st('opening') === 'hidden' && /Not yet earned/.test(pk.querySelector('[data-word=opening]').textContent) && /Shows up|shows up/.test(pk.querySelector('[data-word=opening]').textContent), 'opening: not yet earned with its caption: ' + pk.querySelector('[data-word=opening]').textContent);
        pk.querySelector('[data-done]').click(); await wait(50);
        const aura = $('#lobar [data-slot="2"] [data-addw]'); aura.click(); await wait(80);
        const pa = $('#lobar [data-slot="2"] [data-picker]');
        ok(pa && pa.querySelector('[data-word=tough]') && !pa.querySelector('[data-word=far]'), 'far does not fit the Aura slot');
        pa.querySelector('[data-done]').click(); await wait(50);
      }],
      ['pick tough on slot 1 and save', async () => {
        $('#lobar [data-slot="0"] [data-addw]').click(); await wait(80);
        $('#lobar [data-slot="0"] [data-toggle=tough]').click(); await wait(80);
        ok(!!$('#lobar [data-slot="0"] .lo-myword[data-word=tough]'), 'tough chip on slot 1');
        $('#losavebtn').click();
        ok(await until(() => /Saved/.test($('#losave').textContent)), 'saved');
        ok(!/not active yet/.test($('#lobar [data-slot="0"] .lo-chips').textContent), 'the saved slot plays its word (no not-active note)');
      }],
      ['buy mana with stash gold', async () => {
        $('#lowords [data-word=mana] button').click();
        ok(await until(() => $('#lowords [data-word=mana]').dataset.state === 'owned'), 'mana is owned');
        ok(/Learned: mana/.test($('#msg').textContent) && /500 gold/.test($('#lowordsmeta').textContent), 'note and stash: ' + $('#lowordsmeta').textContent);
        if (!$('#lobar [data-slot="0"] [data-picker]')) $('#lobar [data-slot="0"] [data-addw]').click();
        await wait(80);
        const t = $('#lobar [data-slot="0"] [data-toggle=mana]');
        ok(t && !t.disabled, 'mana is now addable on slot 1');
      }],
    ],
    lanes: lanesFlow(false), lanesopen: lanesFlow(true), lanessorc: [
      ['Sorceress lanes: reorder in the cast lane, the word picker fits the slot, blocked skills named', async () => {
        ok(await until(() => $$('#lobar [data-slot]').length === 4), 'four rows: ' + names().join());
        ok($$('#lobar .lo-lane-h').map((h) => h.childNodes[0].textContent).join() === 'Casts,Aura,Move', 'lane headers');
        ok(!!$('#lobar [data-blocked=Lightning]') && /Lightning: not supported yet/.test($('#lobar [data-blocked=Lightning]').textContent), 'a blocked skill named in its lane: Lightning');
        const before = lane('cast').join(), g = laneRows('cast')[0].querySelector('[data-grip]'); g.focus();
        key(g, 'ArrowDown', true); await wait(50);
        ok(lane('cast').join() !== before && lane('cast').length === 4, 'Alt+Down reordered: ' + lane('cast').join());
        ok(await until(() => $$('#lopvout [data-lane]').length >= 1), 'the preview is still drawn');
        rowOf('Frost Nova').querySelector('[data-addw]').click(); await wait(80);
        const atk = rowOf('Frost Nova').querySelector('[data-picker]');
        ok(!!atk && atk.querySelector('[data-word=tough]') && atk.querySelector('[data-word=far]'), 'an Attack slot offers tough and far');
        rowOf('Frost Nova').querySelector('[data-done]').click(); await wait(50);
        rowOf('Frozen Armor').querySelector('[data-addw]').click(); await wait(80);
        const keep = rowOf('Frozen Armor').querySelector('[data-picker]');
        ok(!!keep && keep.querySelector('[data-word=tough]') && !keep.querySelector('[data-word=far]'), 'a Keep up slot does not offer far');
      }],
    ],
    panelssorc: [
      ['blocked skills: greyed in the tray and the add picker, the dial words', async () => {
        ok(await until(() => !$('#lopreviewc').hidden), 'preview shown');
        const tray = $$('#lotray .lo-chip[data-state=unsupported]').map((c) => c.querySelector('.lo-name').textContent);
        ok(tray.includes('Lightning') && tray.includes('Chain Lightning'), 'tray greys Lightning and Chain Lightning: ' + tray.join());
        const dis = [...$('#loadd').options].filter((o) => o.disabled && /not supported yet/.test(o.textContent)).map((o) => o.value);
        ok(dis.includes('Lightning') && dis.includes('Chain Lightning'), 'add picker lists them disabled: ' + dis.join());
        ok(await until(() => $$('#lodial [data-dial]').map((b) => b.textContent).join() === 'Cautious,Balanced,Aggressive'), 'dial words');
      }],
    ],
    necro: [['side-loop class is read-only with the ceiling line', async () => {
      ok(!$('#loceiling').hidden && /follows its example for now/.test($('#loceiling').textContent), 'ceiling line');
      ok(!$('#lomine') && !$('#loauto') && $$('#lobar select').length === 0, 'no Make it mine, no Auto, no picker');
    }]],
    off: [['the loadout is off: the page says so and draws no bar', async () => {
      ok(/not available/.test($('#lofollow').textContent) && $('#lobar').hidden, 'off: ' + $('#lofollow').textContent);
    }]],
  };
  const steps = flows[mode] || [];
  for (let i = 0; i < Math.min(N, steps.length); i++) {
    R.push('-- step ' + (i + 1) + ': ' + steps[i][0]);
    try { await steps[i][1](); } catch (e) { ok(false, 'step threw ' + e); }
    await wait(150);
  }
  const fails = R.filter((l) => l.startsWith('FAIL')).length;
  out.textContent = R.join('\n') + '\nRESULT ' + (fails ? 'FAIL ' + fails : 'PASS');
  document.title = 'DONE';
})();`
