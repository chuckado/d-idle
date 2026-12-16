package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/delivery"
	"d2lod-bot/internal/loadout"
	"d2lod-bot/internal/watch"
)

// The combat loadout on the real bot (card loadoutwire; docs/loadout.md, design docs/design/combat-loadout-2026-11-28.md):
// the hero's file loadout-<hero>.json in the state dir writes the Fighter's rotation (a missing file is "follow the
// example", today's play), and the same wire is the desk of GET/PUT /api/loadout. No list skips a skill because its
// casts failed (card breakerdrop, user 2026-11-29); a skill known broken is blocked in the capability table instead.

const (
	loadoutAutoTTL  = time.Minute // the planner's Auto list is recomputed at most this often
	loadoutCeiling  = "Your hero follows its example for now."
	loadoutSurvival = "Your hero drinks, steps back, leaves the game and escapes on its own rules, whatever the loadout says."
	loadoutMoveWhen = "closes the gap on the move lane's own rules"
)

// Sealed words of a preset row, by the delivery.When field that carries them (the example's rules today; the word
// table of option B replaces this). Each has a one-line meaning for the tooltip; no number is shown.
var loadoutWords = []struct {
	word, meaning string
	on            func(delivery.When) bool
}{
	{"resting", "only while the hero rests and its life is low", func(w delivery.When) bool { return w.HeroLifeBelowPct > 0 }},
	{"hurt", "in a fight, when life is low and the belt runs short", func(w delivery.When) bool { return w.FightHeroLifeBelowPct > 0 }},
	{"groups", "only against a group", func(w delivery.When) bool { return w.CrowdKnob }},
	{"not immune", "unless the target is immune to it", func(w delivery.When) bool { return w.TargetNotImmuneTo != "" }},
}

var loadoutLanes = []watch.LoadoutLaneLabel{
	{ID: loadout.LaneCast, Label: "Casts", Hint: "the first that has something to do is cast"},
	{ID: loadout.LaneAura, Label: "Aura", Hint: "the first that applies is on"},
	{ID: loadout.LaneMove, Label: "Move", Hint: "closes gaps on its own rules"},
}

type loadoutWire struct {
	dir     string
	hero    func() string
	caps    *loadout.Caps
	snap    func() *d2.Snapshot
	db      *data.DB // item and hireling names for the merc and gear lines; nil: those lines say not read
	example func(p *d2.Player) (*combat.Profile, map[string]combat.SkillSpec, error)
	plan    func() (delivery.Rotation, error) // the planner's rotation (Auto); nil: no Auto offered
	now     func() time.Time
	log     *slog.Logger

	pmu   sync.Mutex // one write at a time
	mu    sync.Mutex // the caches below
	files map[string]loadoutCached
	auto  loadoutAuto
}

type loadoutCached struct {
	f   *loadout.File
	err error
}

type loadoutAuto struct {
	hero, class string
	level       int
	at          time.Time
	p           *loadout.Preset
	err         error
}

// wireLoadout gives the Fighter its loadout provider and returns the wire (the API desk). nil without a fighter or a
// state dir, or when the capability table does not load (one warning): the hero then plays its profile, as before.
func wireLoadout(dir string, hero func() string, f *combat.Fighter, ref *runnerRef, db *data.DB, log *slog.Logger) *loadoutWire {
	if db != nil {
		mercKindDB.Store(db)
	}
	if f == nil || dir == "" {
		return nil
	}
	caps, err := loadout.DefaultCaps()
	if err != nil {
		log.Warn("combat loadout off: the capability table does not load", "err", err)
		return nil
	}
	w := &loadoutWire{dir: dir, hero: hero, db: db, caps: caps, example: f.LoadoutExample, now: time.Now, log: log,
		snap: func() *d2.Snapshot {
			if r := ref.p.Load(); r != nil {
				return r.LastSnapshot()
			}
			return nil
		}}
	if ref.aw != nil {
		w.plan = ref.aw.rotation
	}
	f.Loadout = combat.NewLoadout(w.fileFor, caps, w.autoFor)
	return w
}

// api is the watch API bound to the wire; nil wire gives nil (the page then says the loadout is off).
func (w *loadoutWire) api() *watch.LoadoutAPI {
	if w == nil {
		return nil
	}
	a := watch.NewLoadoutAPI()
	a.Bind(w)
	return a
}

// rotation is the planner's rotation from its last snapshot (Auto, design 4.7).
func (w *agencyWire) rotation() (delivery.Rotation, error) {
	w.mu.Lock()
	s := w.snap
	w.mu.Unlock()
	if s == nil || s.Player == nil {
		return delivery.Rotation{}, errors.New("the planner has no snapshot yet")
	}
	_, pl, err := w.eval(s)
	if err != nil {
		return delivery.Rotation{}, err
	}
	return pl.Rotation(), nil
}

func (w *loadoutWire) store() (*loadout.Store, error) { return loadout.StoreFor(w.dir, w.hero()) }

// fileFor is the Fighter's file source: the hero's stored file, read once and kept until a write. A file that does not
// parse is logged once and returned as the error, so the Fighter plays the profile.
func (w *loadoutWire) fileFor(class string) (*loadout.File, error) {
	hero := w.hero()
	w.mu.Lock()
	defer w.mu.Unlock()
	if c, ok := w.files[hero]; ok {
		return c.f, c.err
	}
	st, err := loadout.StoreFor(w.dir, hero)
	var f *loadout.File
	if err == nil {
		f, _, err = st.Load(class)
	}
	if err != nil {
		w.log.Warn("combat loadout unreadable, the hero follows its example", "hero", hero, "err", err)
	}
	if w.files == nil {
		w.files = map[string]loadoutCached{}
	}
	w.files[hero] = loadoutCached{f, err}
	return f, err
}

func (w *loadoutWire) forget() {
	w.mu.Lock()
	w.files = nil
	w.mu.Unlock()
}

// autoFor is the Auto preset of the hero, recomputed at most once a minute or when the level changes.
func (w *loadoutWire) autoFor(p *d2.Player, class string) (*loadout.Preset, error) {
	if w.plan == nil {
		return nil, errors.New("no planner on this bot")
	}
	hero := w.hero()
	w.mu.Lock()
	defer w.mu.Unlock()
	a := w.auto
	if a.hero == hero && a.class == class && a.level == p.Level && w.now().Sub(a.at) < loadoutAutoTTL {
		return a.p, a.err
	}
	r, err := w.plan()
	a = loadoutAuto{hero: hero, class: class, level: p.Level, at: w.now(), err: err}
	if err == nil {
		a.p = loadout.AutoPreset(class, r)
	}
	w.auto = a
	return a.p, a.err
}

// stored reads the raw file and its revision; no file is rev "".
func stored(st *loadout.Store) (raw []byte, rev string, err error) {
	raw, err = os.ReadFile(st.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:8]), nil
}

func (w *loadoutWire) player() (*d2.Player, error) {
	s := w.snap()
	if s == nil || s.Player == nil {
		return nil, watch.ErrLoadoutNotReady
	}
	return s.Player, nil
}

func (w *loadoutWire) library(p *d2.Player, pr *combat.Profile) (*loadout.Library, error) {
	var auto func() (*loadout.Preset, error)
	if w.plan != nil {
		auto = func() (*loadout.Preset, error) { return w.autoFor(p, pr.Class) }
	}
	return combat.ClassLibrary(pr, auto)
}

// View is GET /api/loadout.
func (w *loadoutWire) View() (watch.LoadoutView, error) {
	p, err := w.player()
	if err != nil {
		return watch.LoadoutView{}, err
	}
	return w.view(p)
}

func (w *loadoutWire) view(p *d2.Player) (watch.LoadoutView, error) {
	pr, known, err := w.example(p)
	if err != nil {
		return watch.LoadoutView{}, err
	}
	st, err := w.store()
	if err != nil {
		return watch.LoadoutView{}, err
	}
	raw, rev, err := stored(st)
	if err != nil {
		return watch.LoadoutView{}, err
	}
	v := watch.LoadoutView{Schema: watch.LoadoutSchema, Rev: rev, Saved: raw != nil, Hero: w.hero(), Class: pr.Class, Level: p.Level,
		Editable: !pr.SideLoops(), Survival: loadoutSurvival, Lanes: loadoutLanes, Sealed: map[string]string{}}
	if _, err := os.Stat(st.Path + ".bak"); err == nil {
		v.CanUndo = true
	}
	if !v.Editable {
		v.Ceiling = loadoutCeiling
	}
	f := loadout.Example(pr.Class)
	if raw != nil {
		if g, err := loadout.Decode(raw); err != nil {
			v.Problem = "The saved loadout could not be read, so your hero follows its example."
		} else {
			f = g
		}
	}
	lib, err := w.library(p, pr)
	if err != nil {
		return watch.LoadoutView{}, err
	}
	has := func(n string) bool { _, ok := known[n]; return ok || n == combat.BasicAttack() }
	c, err := loadout.Compile(f, pr.Class, w.caps, lib, p.Level, has)
	if err != nil {
		v.Problem = "That loadout cannot be played right now, so your hero follows its example."
		if f.Follow == loadout.FollowAuto {
			v.Problem = "Auto has no list for your hero yet, so your hero follows its example."
		}
		if c, err = loadout.Compile(loadout.Example(pr.Class), pr.Class, w.caps, lib, p.Level, has); err != nil {
			return watch.LoadoutView{}, err
		}
	}
	v.Follow, v.Origin, v.Notes = f.Follow, string(c.Origin), c.Notes
	if c.Origin == loadout.OriginOwn {
		for _, s := range f.Slots {
			r := w.row(s.Skill, "", delivery.When{}, has, true)
			for _, wd := range s.When {
				r.Words = append(r.Words, wd.Word)
				if wd.N != 0 {
					if r.Amounts == nil {
						r.Amounts = map[string]int{}
					}
					r.Amounts[wd.Word] = wd.N
				}
			}
			v.Slots = append(v.Slots, r)
		}
	} else {
		for _, s := range c.Rotation.Slots {
			r := w.row(s.Skill, s.Role, s.When, has, false)
			for _, wd := range r.Sealed {
				for _, x := range loadoutWords {
					if x.word == wd {
						v.Sealed[wd] = x.meaning
					}
				}
			}
			v.Slots = append(v.Slots, r)
		}
	}
	if s := w.snap(); s != nil {
		v.Merc, v.Gear = loadoutMerc(s, w.db), loadoutGear(s, w.db)
	}
	v.Tray = w.tray(known)
	v.Presets = presetsOf(pr, lib, w.plan != nil)
	return v, nil
}

// row is one slot for the page. An own slot that cannot be compiled is unsupported; a preset slot always plays (the
// profile drives it), its conditions are sealed words.
func (w *loadoutWire) row(skill, role string, when delivery.When, has func(string) bool, own bool) watch.LoadoutRow {
	u, why := w.caps.Use(skill)
	r := watch.LoadoutRow{Skill: skill, Lane: u.Lane, Label: u.Label, When: u.Tactic, State: "usable"}
	switch role {
	case delivery.RoleAura:
		r.Lane = loadout.LaneAura
	case delivery.RoleAttack, delivery.RoleUpkeep:
		r.Lane = loadout.LaneCast
	}
	if u.Lane == loadout.LaneMove {
		r.When = loadoutMoveWhen
	}
	if r.Label == "" {
		r.Label = "Use"
	}
	for _, x := range loadoutWords {
		if x.on(when) {
			r.Sealed = append(r.Sealed, x.word)
		}
	}
	switch {
	case own && why != "" && u.Lane != loadout.LaneMove:
		r.State, r.When = "unsupported", ""
	case !has(skill):
		r.State = "not-learned"
	}
	return r
}

// tray lists every skill the hero can use, by name: usable (slottable), unsupported or passive. No hint beyond that.
func (w *loadoutWire) tray(known map[string]combat.SkillSpec) []watch.LoadoutSkill {
	names := make([]string, 0, len(known)+1)
	for n := range known {
		names = append(names, n)
	}
	if _, ok := known[combat.BasicAttack()]; !ok {
		names = append(names, combat.BasicAttack())
	}
	sort.Strings(names)
	out := make([]watch.LoadoutSkill, 0, len(names))
	for _, n := range names {
		s := watch.LoadoutSkill{Skill: n, Points: known[n].Level, State: "usable"}
		row, ok := w.caps.Row(n)
		u, why := w.caps.Use(n)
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
			if u.Lane == loadout.LaneMove {
				s.When = loadoutMoveWhen
			}
		}
		out = append(out, s)
	}
	return out
}

// presetsOf is the picker: the example, Auto when a planner is wired, then the other shipped profiles of the class.
func presetsOf(pr *combat.Profile, lib *loadout.Library, auto bool) []watch.LoadoutPreset {
	out := []watch.LoadoutPreset{{Follow: loadout.FollowExample, Label: "Example" + buildLabel(pr.ProfileID())}}
	if auto {
		out = append(out, watch.LoadoutPreset{Follow: loadout.FollowAuto, Label: "Auto: the hero's own guess"})
	}
	ids := make([]string, 0, len(lib.Presets))
	for id := range lib.Presets {
		if id != pr.ProfileID() {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	for _, id := range ids {
		out = append(out, watch.LoadoutPreset{Follow: "preset:" + id, Label: strings.TrimPrefix(buildLabel(id), " ")})
	}
	return out
}

// buildLabel is " (Blizzard)" for "sorceress/blizzard", "" for a class default without a build name.
func buildLabel(id string) string {
	_, b, ok := strings.Cut(id, "/")
	if !ok || b == "" {
		return ""
	}
	return " (" + strings.ToUpper(b[:1]) + b[1:] + ")"
}

// Put is PUT /api/loadout: rev is the revision the player loaded ("" = no file yet).
func (w *loadoutWire) Put(rev string, body []byte) (watch.LoadoutView, error) {
	w.pmu.Lock()
	defer w.pmu.Unlock()
	p, err := w.player()
	if err != nil {
		return watch.LoadoutView{}, err
	}
	pr, _, err := w.example(p)
	if err != nil {
		return watch.LoadoutView{}, err
	}
	st, err := w.store()
	if err != nil {
		return watch.LoadoutView{}, err
	}
	if _, cur, err := stored(st); err != nil {
		return watch.LoadoutView{}, err
	} else if cur != rev {
		return watch.LoadoutView{}, watch.LoadoutConflict{Rev: cur}
	}
	f, err := loadout.Decode(body)
	if err != nil {
		return watch.LoadoutView{}, &loadout.Error{Problems: []loadout.Problem{{Code: "bad_file", Slot: -1, Text: err.Error()}}}
	}
	if pr.SideLoops() && f.Follow != loadout.FollowExample {
		return watch.LoadoutView{}, watch.ErrLoadoutCeiling
	}
	lib, err := w.library(p, pr)
	if err != nil {
		return watch.LoadoutView{}, err
	}
	if err := loadout.Validate(f, pr.Class, w.caps, lib); err != nil {
		return watch.LoadoutView{}, plainProblems(err, f)
	}
	if err := loadout.CheckLocked(f, wordUsable); err != nil { // card wordsreveal: only the words this hero may use
		return watch.LoadoutView{}, err
	}
	if err := st.Save(f); err != nil {
		return watch.LoadoutView{}, fmt.Errorf("loadout: save: %w", err)
	}
	w.forget()
	w.log.Info("combat loadout saved", "hero", w.hero(), "follow", f.Follow, "slots", len(f.Slots))
	return w.view(p)
}

// plainProblems keeps the player-facing text of an unsupported skill to "not supported yet": the engine's reason is
// an engineering fact, not a hint for the player (design 5.2).
func plainProblems(err error, f *loadout.File) error {
	var le *loadout.Error
	if !errors.As(err, &le) {
		return err
	}
	for i := range le.Problems {
		if q := &le.Problems[i]; q.Code == loadout.CodeSkillUnsupported && q.Slot >= 0 && q.Slot < len(f.Slots) {
			q.Text = f.Slots[q.Slot].Skill + ": not supported yet"
		}
	}
	return le
}

// Undo is POST /api/loadout/undo: back one step (the .bak file).
func (w *loadoutWire) Undo(rev string) (watch.LoadoutView, error) {
	w.pmu.Lock()
	defer w.pmu.Unlock()
	p, err := w.player()
	if err != nil {
		return watch.LoadoutView{}, err
	}
	st, err := w.store()
	if err != nil {
		return watch.LoadoutView{}, err
	}
	if _, cur, err := stored(st); err != nil {
		return watch.LoadoutView{}, err
	} else if cur != rev {
		return watch.LoadoutView{}, watch.LoadoutConflict{Rev: cur}
	}
	if _, err := os.Stat(st.Path + ".bak"); err != nil {
		return watch.LoadoutView{}, watch.ErrLoadoutNoUndo
	}
	if err := st.Undo(); err != nil {
		return watch.LoadoutView{}, fmt.Errorf("loadout: undo: %w", err)
	}
	w.forget()
	w.log.Info("combat loadout undone", "hero", w.hero())
	return w.view(p)
}
