package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/charsel"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/watch"
)

// charsFixture serves /api/characters for the Characters page (internal/watch/web/characters.js): the page's query chars=
// picks the state (the poll carries it as the Referer). The shapes are the goldens of internal/watch/testdata/characters; the
// rules come from the real handler. Times are relative to now, so "3 h ago" stays true.
//
//	1 one hero, 3 (default) three, 8 eight of every class with a hardcore, a dead and a damaged one, long names, deleted (archives),
//	switching, creating, unsaved, empty, off, nosave, measured (the backend cannot change anything)
func charsFixture(w http.ResponseWriter, r *http.Request) {
	mode := "3"
	if ref, err := url.Parse(r.Referer()); err == nil && ref.Query().Get("chars") != "" {
		mode = ref.Query().Get("chars")
	}
	switch mode {
	case "off":
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"code":"off","error":"characters are not available"}`))
		return
	case "nosave":
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"code":"no_save_dir","error":"the save folder is not known yet (the first save creates it)"}`))
		return
	}
	ago := func(d time.Duration) string { return time.Now().Add(-d).UTC().Format(time.RFC3339) }
	hero := func(name, class, className string, level int, last time.Duration, extra map[string]any) map[string]any {
		m := map[string]any{"name": name, "class": class, "className": className, "level": level, "hardcore": false, "expansion": true, "lastPlayed": ago(last), "active": false, "archived": []any{}}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	arch := func(name, class string, level int, d time.Duration) map[string]any {
		return map[string]any{"id": name + "@20261114T120000Z", "name": name, "class": class, "level": level, "archivedAt": ago(d)}
	}
	chars := []any{
		hero("Holy", "paladin", "Paladin", 24, 5*time.Minute, map[string]any{"active": true}),
		hero("Zapp", "sorceress", "Sorceress", 9, 3*time.Hour, nil),
		hero("Arrow", "amazon", "Amazon", 31, 26*time.Hour, map[string]any{"expansion": false}),
	}
	deleted := []any{}
	caps := map[string]any{"create": true, "switch": true, "delete": true, "restore": true}
	v := map[string]any{"schema": "watch.characters/1", "active": "Holy", "caps": caps}
	switch mode {
	case "1":
		chars = chars[:1]
	case "8":
		chars = append(chars,
			hero("Bone", "necromancer", "Necromancer", 18, 3*24*time.Hour, nil),
			hero("Rage", "barbarian", "Barbarian", 40, 9*24*time.Hour, map[string]any{"hardcore": true}),
			hero("Wolf", "druid", "Druid", 12, 40*24*time.Hour, map[string]any{"hardcore": true, "died": true}),
			hero("Shade", "assassin", "Assassin", 27, 2*time.Hour, map[string]any{"damaged": "the save fails its check (checksum mismatch)"}),
			hero("Newb", "sorceress", "Sorceress", 1, 90*time.Second, map[string]any{"archived": []any{arch("Newb", "sorceress", 5, 48*time.Hour)}}))
		deleted = []any{arch("Mage", "sorceress", 33, 4*time.Hour), arch("Tank", "paladin", 20, 72*time.Hour)}
	case "long":
		chars = []any{
			hero("Mmmmmmmmmmmmmmm", "paladin", "Paladin", 24, 5*time.Minute, map[string]any{"active": true}),
			hero("Wolfgang-Amadeus", "sorceress", "Sorceress", 99, 3*time.Hour, map[string]any{"damaged": "the save fails its check: the file ends early (section sizes)"}),
			hero("Zzzzzzzzzzzzzzz", "necromancer", "Necromancer", 100, 26*time.Hour, map[string]any{"hardcore": true, "died": true}),
		}
		deleted = []any{arch("Iiiiiiiiiiiiiii", "druid", 12, 5*time.Hour)}
	case "deleted":
		deleted = []any{arch("Mage", "sorceress", 33, 4*time.Hour), arch("Tank", "paladin", 20, 72*time.Hour), arch("Zeta", "assassin", 7, 40*24*time.Hour)}
	case "switching":
		v["switch"] = map[string]any{"from": "Holy", "to": "Zapp", "since": ago(5 * time.Second)}
	case "creating":
		v["switch"] = map[string]any{"from": "Holy", "to": "Newb", "creating": true, "since": ago(5 * time.Second)}
	case "unsaved":
		// a new hero is playing but not saved yet, and a parked folder with no save (card uichars)
		chars[0].(map[string]any)["active"] = false
		v["active"], v["unsaved"] = "Newb", []any{"Ghost"}
	case "empty":
		chars, v["active"] = []any{}, ""
	case "measured":
		caps["create"], caps["switch"] = false, false
		caps["delete"], caps["restore"] = false, false
		caps["why"] = "a measured run is in progress (D2BOT_RUN)"
	}
	if r.Referer() == "" && mode == "3" { // the native app: the hero being played is the served class
		for _, h := range chars {
			m := h.(map[string]any)
			m["active"] = m["class"] == fxClass
			if m["active"] == true {
				v["active"] = m["name"]
			}
		}
	}
	v["characters"], v["deleted"] = chars, deleted
	js(w, v)
}

// charsRules is the real rules handler (the class table and the name rule of the backend).
var charsRules = func() http.Handler { a := watch.NewCharactersAPI(); return a.RulesHandler() }()

// ---- the stateful desk (-scenario ok / refuse; card uishotschar) ---------------------------------------------------------------------

// fxCharsDesk is a small fake desk behind the real watch.CharactersAPI handlers: create, switch, delete (archive first) and
// restore change the next GET. Names, classes and plans are checked with the bot's own rules (charsel.ValidName,
// charsel.ClassByID, the plan catalogue); the refusal words are charsel's own (V: charsel/manager.go). A switch or create
// takes effect at once (the real bot restarts the engine; the fixture has no engine to restart).
type fxCharsDesk struct {
	mu      sync.Mutex
	heroes  []fxHero
	deleted []charsel.ArchiveRef
	active  string
	seq     int
}

type fxHero struct {
	Name, Class string
	Level       int
	Played      time.Time
}

const fxCharsMeasured = "a measured run never changes characters (D2BOT_RUN is set)"

func newFxCharsDesk() *fxCharsDesk {
	now := time.Now()
	return &fxCharsDesk{active: "Holy", heroes: []fxHero{
		{"Holy", "paladin", 24, now.Add(-5 * time.Minute)},
		{"Zapp", "sorceress", 9, now.Add(-3 * time.Hour)},
		{"Arrow", "amazon", 31, now.Add(-26 * time.Hour)},
	}}
}

func (d *fxCharsDesk) find(name string) int {
	for i, h := range d.heroes {
		if strings.EqualFold(h.Name, name) {
			return i
		}
	}
	return -1
}

func (d *fxCharsDesk) List() (any, *charsel.Refusal) {
	d.mu.Lock()
	defer d.mu.Unlock()
	caps := map[string]any{"create": true, "switch": true, "delete": true, "restore": true}
	if fxRefusing() {
		caps = map[string]any{"create": false, "switch": false, "delete": false, "restore": false, "why": "a measured run is in progress (D2BOT_RUN)"}
	}
	chars := []any{}
	for _, h := range d.heroes {
		cn := h.Class
		if c, err := charsel.ClassByID(h.Class); err == nil {
			cn = c.Name
		}
		chars = append(chars, map[string]any{"name": h.Name, "class": h.Class, "className": cn, "level": h.Level, "hardcore": false,
			"expansion": true, "lastPlayed": h.Played.UTC().Format(time.RFC3339), "active": h.Name == d.active, "archived": []any{}})
	}
	del := d.deleted
	if del == nil {
		del = []charsel.ArchiveRef{}
	}
	return map[string]any{"schema": charsel.ListSchema, "active": d.active, "caps": caps, "characters": chars, "deleted": del}, nil
}

func (d *fxCharsDesk) leave(action, from, to string, creating bool) any {
	return charsel.Result{Schema: charsel.ResultSchema, Action: action, Name: to,
		Switch: &charsel.SwitchView{From: from, To: to, Creating: creating, Since: time.Now().UTC().Format(time.RFC3339)}}
}

func (d *fxCharsDesk) Create(name, class, plan string, hardcore bool) (any, *charsel.Refusal) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if fxRefusing() {
		return nil, &charsel.Refusal{Status: 409, Code: "measured_run", Error: fxCharsMeasured}
	}
	if hardcore {
		return nil, &charsel.Refusal{Status: 409, Code: "hardcore_unbuilt", Error: "hardcore characters are not built yet"}
	}
	if err := charsel.ValidName(name); err != nil {
		return nil, &charsel.Refusal{Status: 400, Code: "bad_name", Error: err.Error()}
	}
	cl, err := charsel.ClassByID(class)
	if err != nil {
		return nil, &charsel.Refusal{Status: 400, Code: "bad_class", Error: err.Error()}
	}
	if plan != "" {
		cat, cerr := plandata.Catalog()
		if cerr != nil {
			return nil, &charsel.Refusal{Status: 500, Code: "plan_failed", Error: "the plan catalogue is not available"}
		}
		b, berr := cat.Build(plan)
		if berr != nil {
			return nil, &charsel.Refusal{Status: 400, Code: "bad_plan", Error: "there is no plan named " + plan}
		}
		if !strings.EqualFold(b.Class, cl.ID) {
			return nil, &charsel.Refusal{Status: 400, Code: "bad_plan", Error: "the plan " + b.Name + " is for the " + b.Class + ", not the " + cl.Name}
		}
	}
	if d.find(name) >= 0 {
		return nil, &charsel.Refusal{Status: 409, Code: "exists", Error: "a character named " + name + " exists (names are not case sensitive)"}
	}
	from := d.active
	d.heroes = append(d.heroes, fxHero{name, cl.ID, 1, time.Now()})
	d.active = name
	return d.leave("create", from, name, true), nil
}

func (d *fxCharsDesk) Switch(name string) (any, *charsel.Refusal) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if fxRefusing() {
		return nil, &charsel.Refusal{Status: 409, Code: "measured_run", Error: fxCharsMeasured}
	}
	i := d.find(name)
	if i < 0 {
		return nil, &charsel.Refusal{Status: 404, Code: "not_found", Error: "no character named " + name}
	}
	h := d.heroes[i]
	if h.Name == d.active {
		return nil, &charsel.Refusal{Status: 409, Code: "already_active", Error: h.Name + " is already playing"}
	}
	from := d.active
	d.heroes[i].Played, d.active = time.Now(), h.Name
	return d.leave("switch", from, h.Name, false), nil
}

func (d *fxCharsDesk) Delete(name, confirm string) (any, *charsel.Refusal) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if fxRefusing() {
		return nil, &charsel.Refusal{Status: 409, Code: "measured_run", Error: fxCharsMeasured}
	}
	if confirm != name {
		return nil, &charsel.Refusal{Status: 400, Code: "confirm_mismatch", Error: "type the exact name of the character to delete it"}
	}
	i := d.find(name)
	if i < 0 {
		return nil, &charsel.Refusal{Status: 404, Code: "not_found", Error: "no character named " + name}
	}
	h := d.heroes[i]
	if h.Name == d.active {
		return nil, &charsel.Refusal{Status: 409, Code: "active", Error: h.Name + " is playing: switch to another character first"}
	}
	d.seq++
	ref := charsel.ArchiveRef{ID: fmt.Sprintf("%s@%s%02d", h.Name, "20261216T120000Z"[:15], d.seq), Name: h.Name, Class: h.Class, Level: h.Level,
		ArchivedAt: time.Now().UTC().Format(time.RFC3339)}
	d.heroes = append(d.heroes[:i], d.heroes[i+1:]...)
	d.deleted = append([]charsel.ArchiveRef{ref}, d.deleted...)
	return charsel.Result{Schema: charsel.ResultSchema, Action: "delete", Name: h.Name, Archive: ref.ID}, nil
}

func (d *fxCharsDesk) Restore(archive string) (any, *charsel.Refusal) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if fxRefusing() {
		return nil, &charsel.Refusal{Status: 409, Code: "measured_run", Error: fxCharsMeasured}
	}
	if strings.ContainsAny(archive, `/\`) || strings.HasPrefix(archive, ".") {
		return nil, &charsel.Refusal{Status: 400, Code: "bad_archive", Error: "bad archive id"}
	}
	for i, a := range d.deleted {
		if a.ID != archive {
			continue
		}
		if d.find(a.Name) >= 0 {
			return nil, &charsel.Refusal{Status: 409, Code: "exists", Error: "a character named " + a.Name + " exists; delete or rename it first"}
		}
		d.heroes = append(d.heroes, fxHero{a.Name, a.Class, a.Level, time.Now()})
		d.deleted = append(d.deleted[:i], d.deleted[i+1:]...)
		return charsel.Result{Schema: charsel.ResultSchema, Action: "restore", Name: a.Name, Archive: a.ID}, nil
	}
	return nil, &charsel.Refusal{Status: 404, Code: "not_found", Error: "no such archive"}
}
