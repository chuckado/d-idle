package bot

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/levelplan"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/task"
)

// Difficulty names used by the plan files.
var difficulties = []string{"normal", "nightmare", "hell"}

// FreshRule is the fresh_xp_ratio and fresh_xp_min_clvl of a class row (see Plan.freshBeatsFallback).
type FreshRule struct {
	Ratio   float64
	MinClvl int
}

// Step is one progression entry: farm Area while the character level is in [EnterLvl, LeaveLvl].
type Step struct {
	Area     int
	Name     string
	EnterLvl int
	LeaveLvl int
	Purpose  string
	// KitLvl (progression "kit_clvl") is the level below which the step is refused unless the character carries a full
	// kit (PickOptions.FullKit). Found in the Soaky soak 2026-10-29 (V): an empty-belt clvl 2-3 sorceress was sent to Cold
	// Plains whenever Blood Moor and the Den were held back, and chickened out every 2 minutes. 0 = no extra gate.
	KitLvl int
	// MeleeEnter (progression "melee_enter_clvl") is a lower entry level for the strong melee classes (Barbarian,
	// Paladin: PickOptions.Melee); 0 = same as EnterLvl. BUILDV2, SME: Stony Field at 7 for them, 8 for casters (U).
	MeleeEnter int
	// MeleeMin (progression "melee_min_clvl") is a HIGHER entry level for the melee classes: Blood Raven's Burial Grounds
	// at 8 (SME EXP 2026-11-12, docs/levelplan.md: she shreds a melee hero below that; casters kite her). 0 = none.
	MeleeMin int
	// FallbackKit (progression "xp_fallback_full_kit") keeps the step out of the XP fallback of Pick unless the character
	// has a full kit: Burial Grounds (Blood Raven) and its dead-end dungeons are no place for a thin kit (codereview2 R5).
	// The plan's own order is not affected.
	FallbackKit bool
	// Farm (progression "farm") marks an area the gold farm prefers while the merc is missing (merc.GoldFarm). Missing = false.
	Farm bool
	// EarlyGap (progression "early_gap") is how many levels below its entry level the step is refused as the "first
	// eligible" fallback while an excluded step (cleared, banned, Den floor) still covers the level: the character waits
	// or starts a fresh game instead. 0 = the package default earlyGap. Cold Plains sets 1 so that a clvl 4 caster is
	// never sent there because Blood Moor was cleared (Gate 2 g2f seed 13: died at clvl 4-5 to the Cold Plains pack, V).
	EarlyGap int
	// BossGuard (progression "boss_guard") names a boss whose level this step is: the picker keeps out of it while the boss's
	// act gate is unmet (bossguard.go). The area comes from the boss's encounter row, not from here.
	BossGuard string
	// NoMercAdd (level plan v3 "no_merc_add") raises the entry level without a living merc (PickOptions.Merc).
	NoMercAdd int
	// Gate (progression "gate") is what the hero must have for the picker to send it here (plan_gate.go); nil = none.
	Gate *StepGate
}

func (s Step) earlyGap(def int) int {
	if s.EarlyGap > 0 {
		return s.EarlyGap
	}
	if def > 0 {
		return def
	}
	return earlyGap
}

// enter is the entry level of the step for the character kind.
func (s Step) enter(melee bool) int {
	if melee && s.MeleeEnter > 0 && s.MeleeEnter < s.EnterLvl {
		return s.MeleeEnter
	}
	if melee && s.MeleeMin > s.EnterLvl {
		return s.MeleeMin
	}
	return s.EnterLvl
}

// entry is the entry level of the step under o: the melee rule of enter and the merc rule of NoMercAdd.
func (s Step) entry(o PickOptions) int {
	e := s.enter(o.Melee)
	if s.Gate != nil && s.Gate.MinClvl > e {
		e = s.Gate.MinClvl
	}
	if !o.Merc {
		e += s.NoMercAdd
	}
	return e
}

// planClass is the class key of the level plan (lowercased d2.Class name, as campaign and plandata use it).
func planClass(c d2.Class) string { return strings.ToLower(c.String()) }

// mercUp reports a living merc as the task layer reads it (false when unknown: the stricter entry applies).
func mercUp() bool {
	if task.MercAlive == nil {
		return false
	}
	alive, _ := task.MercAlive()
	return alive
}

// MeleeTank says whether a class enters the harder early areas earlier (BUILDV2).
func MeleeTank(c d2.Class) bool { return c == d2.Paladin || c == d2.Barbarian }

// AreaInfo is a row of areas.json.
type AreaInfo struct {
	ID   int
	Name string
	Act  int // 1-based
	Town bool
}

// Run is a named boss/area run from runs.json.
type Run struct {
	Key       string
	Name      string
	Act       int
	WPArea    int
	Stops     []int
	FinalArea int
	Kill      []string
	MinLvl    map[string]int // by difficulty name
}

// Plan is the loaded progression data. Build it with LoadPlan; it is read-only afterwards and safe to share.
type Plan struct {
	Areas map[int]AreaInfo
	Steps map[string][]Step // by difficulty name, in progression order
	// ClassSteps are the farm steps of the active level plan v3 classes (levelplan-<difficulty>.json), by difficulty
	// and lowercased class; Pick uses them for PickOptions.Class instead of Steps (docs/levelplan3.md).
	ClassSteps map[string]map[string][]Step
	// knownClasses is set by ApplyFarmBand: the classes the schedule names. Once set, a class outside it has no rows
	// at all (stepsFor logs it) instead of silently walking the shared progression rows.
	knownClasses map[string]bool
	// FreshXP is the fresh_xp_ratio of each class row of levelplan-<difficulty>.json (even a review-only one), by
	// difficulty and lowercased class; see Pick.
	FreshXP   map[string]map[string]FreshRule
	Runs      map[string]Run // by normalised key
	Waypoints map[int]bool   // area ids with a waypoint
	Towns     map[int]int    // act (1-based) -> town area id
	Warnings  []string       // entries that were skipped or odd
	byName    map[string]int
	// Gated are the farm bands with stat gates (plandata Gates), by difficulty and class; Pick adds one only while
	// PickOptions.Hero meets its gates. Set by ApplyFarmBand.
	Gated map[string]map[string][]gatedStep
}

// LoadPlan reads areas.json, runs.json and progression-<difficulty>.json from dir, falling back per file to the
// embedded copies (dir "" uses only the embedded ones). The loader is tolerant: unknown fields are ignored, field
// aliases are accepted and malformed entries are skipped with a warning rather than failing the load; the one exception is a bad `gate` object, which
// fails the load (an unknown key or capability must not silently open a gated row).
func LoadPlan(dir string) (*Plan, error) {
	p := &Plan{
		Areas: map[int]AreaInfo{}, Steps: map[string][]Step{}, ClassSteps: map[string]map[string][]Step{}, FreshXP: map[string]map[string]FreshRule{}, Runs: map[string]Run{},
		Waypoints: map[int]bool{}, Towns: map[int]int{}, byName: map[string]int{},
	}
	read := func(name string) ([]byte, error) {
		if dir != "" {
			b, err := os.ReadFile(dir + string(os.PathSeparator) + name)
			if err == nil {
				return b, nil
			}
			if !os.IsNotExist(err) {
				return nil, err
			}
		}
		return fs.ReadFile(plandata.FS, name)
	}
	b, err := read("areas.json")
	if err != nil {
		return nil, err
	}
	if err := p.parseAreas(b); err != nil {
		return nil, fmt.Errorf("areas.json: %w", err)
	}
	for _, d := range difficulties {
		b, err := read("progression-" + d + ".json")
		if err != nil {
			p.warn("progression-%s.json missing: %v", d, err)
			continue
		}
		if err := p.parseSteps(d, b); err != nil {
			return nil, fmt.Errorf("progression-%s.json: %w", d, err)
		}
	}
	for _, d := range difficulties {
		b, err := read("levelplan-" + d + ".json")
		if err != nil {
			continue // only Normal has a v3 plan; the progression rows serve the rest
		}
		if err := p.parseLevelPlan(d, b); err != nil {
			return nil, fmt.Errorf("levelplan-%s.json: %w", d, err)
		}
	}
	if b, err := read("runs.json"); err == nil {
		if err := p.parseRuns(b); err != nil {
			return nil, fmt.Errorf("runs.json: %w", err)
		}
	}
	return p, nil
}

func (p *Plan) warn(format string, a ...any) {
	p.Warnings = append(p.Warnings, fmt.Sprintf(format, a...))
}

type rawObj map[string]json.RawMessage

// num returns the first key present as a number or numeric string.
func (o rawObj) num(keys ...string) (int, bool) {
	for _, k := range keys {
		raw, ok := o[k]
		if !ok {
			continue
		}
		var f float64
		if json.Unmarshal(raw, &f) == nil {
			return int(f), true
		}
		var s string
		if json.Unmarshal(raw, &s) == nil {
			if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
				return n, true
			}
		}
	}
	return 0, false
}

func (o rawObj) str(keys ...string) string {
	for _, k := range keys {
		var s string
		if raw, ok := o[k]; ok && json.Unmarshal(raw, &s) == nil {
			return s
		}
	}
	return ""
}

func (o rawObj) boolean(keys ...string) bool {
	for _, k := range keys {
		var v bool
		if raw, ok := o[k]; ok && json.Unmarshal(raw, &v) == nil {
			return v
		}
	}
	return false
}

func (o rawObj) ints(keys ...string) []int {
	for _, k := range keys {
		var v []int
		if raw, ok := o[k]; ok && json.Unmarshal(raw, &v) == nil {
			return v
		}
	}
	return nil
}

func (o rawObj) list(keys ...string) []rawObj {
	for _, k := range keys {
		var v []rawObj
		if raw, ok := o[k]; ok && json.Unmarshal(raw, &v) == nil {
			return v
		}
	}
	return nil
}

func (p *Plan) parseAreas(b []byte) error {
	var top rawObj
	if err := json.Unmarshal(b, &top); err != nil {
		return err
	}
	for _, a := range top.list("areas") {
		id, ok := a.num("id", "area", "area_id")
		if !ok {
			p.warn("areas.json: entry without id")
			continue
		}
		info := AreaInfo{ID: id, Name: a.str("name"), Town: a.boolean("town")}
		info.Act, _ = a.num("act")
		p.Areas[id] = info
		if info.Name != "" {
			p.byName[normName(info.Name)] = id
		}
	}
	var tb map[string]int
	if raw, ok := top["town_by_act"]; ok && json.Unmarshal(raw, &tb) == nil {
		for k, v := range tb {
			if act, err := strconv.Atoi(k); err == nil {
				p.Towns[act] = v
			}
		}
	}
	var wp map[string][]int
	if raw, ok := top["waypoints_by_act"]; ok && json.Unmarshal(raw, &wp) == nil {
		for _, ids := range wp {
			for _, id := range ids {
				p.Waypoints[id] = true
			}
		}
	}
	for id, a := range p.Areas {
		if a.Town {
			if _, ok := p.Towns[a.Act]; !ok {
				p.Towns[a.Act] = id
			}
		}
	}
	return nil
}

func (p *Plan) parseSteps(diff string, b []byte) error {
	var top rawObj
	if err := json.Unmarshal(b, &top); err != nil {
		return err
	}
	alias := map[string][]string{"normal": {"normal", "n"}, "nightmare": {"nightmare", "nm"}, "hell": {"hell", "h"}}
	for _, e := range top.list(alias[diff]...) {
		id, ok := e.num("area", "area_id", "id")
		if !ok {
			p.warn("progression-%s: step without area", diff)
			continue
		}
		s := Step{Area: id, Name: e.str("name"), Purpose: e.str("purpose", "note")}
		s.EnterLvl, _ = e.num("enter_clvl", "min_clvl", "enter")
		s.KitLvl, _ = e.num("kit_clvl")
		s.MeleeEnter, _ = e.num("melee_enter_clvl")
		s.MeleeMin, _ = e.num("melee_min_clvl")
		s.FallbackKit = e.boolean("xp_fallback_full_kit")
		s.Farm = e.boolean("farm")
		s.BossGuard = e.str("boss_guard")
		s.EarlyGap, _ = e.num("early_gap")
		g, err := parseStepGate(e["gate"])
		if err != nil {
			return fmt.Errorf("progression-%s: step %d: %w", diff, id, err)
		}
		s.Gate = g
		s.LeaveLvl, ok = e.num("leave_clvl", "target_clvl", "leave")
		if !ok || s.LeaveLvl < s.EnterLvl {
			p.warn("progression-%s: step %d has no usable leave level", diff, id)
			continue
		}
		if s.Name == "" {
			s.Name = p.Areas[id].Name
		}
		p.Steps[diff] = append(p.Steps[diff], s)
	}
	return nil
}

// parseLevelPlan loads the v3 plan of diff, validated against this plan's areas and waypoints, and turns the farm
// slices of each active class into steps: one per area, in slice order, with the slice's band and gates.
func (p *Plan) parseLevelPlan(diff string, b []byte) error {
	refs, err := levelplan.ShippedRefs()
	if err != nil {
		return err
	}
	refs.Area = func(id int) bool { a, ok := p.Areas[id]; return ok && !a.Town }
	refs.WP = func(id int) bool { return p.Waypoints[id] }
	lp, err := levelplan.Parse(b, refs)
	if err != nil {
		return err
	}
	byClass := map[string][]Step{}
	fresh := map[string]FreshRule{}
	for name, c := range lp.Classes {
		if c.FreshXPRatio > 0 {
			fresh[name] = FreshRule{Ratio: c.FreshXPRatio, MinClvl: c.FreshXPMinClvl}
		}
		if !c.Active {
			continue
		}
		for _, sl := range c.Farms() {
			for _, a := range sl.Areas {
				byClass[name] = append(byClass[name], Step{Area: a, Name: p.Areas[a].Name, EnterLvl: sl.Entry, LeaveLvl: sl.Exit,
					KitLvl: sl.KitClvl, NoMercAdd: sl.NoMercAdd, Farm: true, Purpose: "level plan v3 " + sl.ID + ": " + sl.Why})
			}
		}
	}
	p.ClassSteps[diff] = byClass
	p.FreshXP[diff] = fresh
	return nil
}

// candidateLine lists the plan rows of the class whose entry level (with the margin) the character has reached, as
// "area:name[enter-leave]" in plan order, for the picker's log line: which rows existed before any exclusion.
func (p *Plan) candidateLine(diff, class string, level, margin int) []string {
	var out []string
	for _, s := range p.stepsFor(diff, class) {
		if s.EnterLvl+margin > level {
			continue
		}
		out = append(out, fmt.Sprintf("%d:%s[%d-%d]", s.Area, s.Name, s.EnterLvl, s.LeaveLvl))
	}
	return out
}

// stepsFor are the steps Pick walks: the class's v3 steps when the class has an active plan for diff, else the
// progression rows (a class without a v3 plan keeps them; it is never given another class's plan).
var loggedUnknownPlanClass sync.Map

func (p *Plan) stepsFor(diff, class string) []Step {
	if p.knownClasses != nil && !p.knownClasses[class] {
		if _, seen := loggedUnknownPlanClass.LoadOrStore(class, true); !seen {
			slog.Error("plan: no level plan rows for an unknown class (no fallback to another class)", "class", class)
		}
		return nil
	}
	if st, ok := p.ClassSteps[diff][class]; ok && class != "" {
		return st
	}
	return p.Steps[diff]
}

func (p *Plan) parseRuns(b []byte) error {
	var top rawObj
	if err := json.Unmarshal(b, &top); err != nil {
		return err
	}
	for _, r := range top.list("runs") {
		name := r.str("name")
		if name == "" {
			continue
		}
		run := Run{Name: name, Key: normName(name), Stops: r.ints("stops"), Kill: nil, MinLvl: map[string]int{}}
		run.Act, _ = r.num("act")
		run.WPArea, _ = r.num("wp_area")
		run.FinalArea, _ = r.num("final_area")
		if run.FinalArea == 0 && len(run.Stops) > 0 {
			run.FinalArea = run.Stops[len(run.Stops)-1]
		}
		var k []string
		if raw, ok := r["kill"]; ok && json.Unmarshal(raw, &k) == nil {
			run.Kill = k
		}
		if raw, ok := r["min_clvl"]; ok {
			var m map[string]int
			if json.Unmarshal(raw, &m) == nil {
				run.MinLvl["normal"], run.MinLvl["nightmare"], run.MinLvl["hell"] = m["n"], m["nm"], m["h"]
			}
		}
		if run.FinalArea == 0 {
			p.warn("runs.json: %s has no final area", name)
			continue
		}
		p.Runs[run.Key] = run
	}
	return nil
}

func normName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Act of an area (1-based), 0 if unknown.
func (p *Plan) Act(area int) int { return p.Areas[area].Act }

// IsTown reports whether area is a town.
func (p *Plan) IsTown(area int) bool {
	if a, ok := p.Areas[area]; ok {
		return a.Town
	}
	for _, t := range p.Towns {
		if t == area {
			return true
		}
	}
	return false
}

// Resolve turns a farm_area target into an area id: an explicit id, a "run:<key>" (the run's final area), or a name
// from the game tables (cat, may be nil) or the plan's areas.json. A name that is only known by a nonzero goals
// catalog id can be passed as fallbackID.
func (p *Plan) Resolve(name string, id int, cat Catalog, fallback func(string) int) (int, error) {
	if id > 0 {
		return id, nil
	}
	name = strings.TrimSpace(name)
	if key, ok := strings.CutPrefix(strings.ToLower(name), "run:"); ok {
		if r, ok := p.Runs[normName(key)]; ok {
			return r.FinalArea, nil
		}
		return 0, fmt.Errorf("unknown run %q", name)
	}
	if cat != nil {
		if a, ok := cat.AreaByName(name); ok {
			return a, nil
		}
	}
	if a, ok := p.byName[normName(name)]; ok {
		return a, nil
	}
	if fallback != nil {
		if a := fallback(name); a > 0 {
			return a, nil
		}
	}
	return 0, fmt.Errorf("unknown area %q", name)
}

// PickOptions tunes the planner.
type PickOptions struct {
	Margin  int          // Tuning.Bot.LevelMargin
	Slack   int          // Tuning.Bot.LeaveSlack
	Acts    map[int]bool // acts the bot can reach (1-based); nil = all
	Exclude map[int]bool // areas to skip (cleared in this game, too dangerous)
	Cleared map[int]bool // with Floor: only these count as "excluded window" (nil: all of Exclude)
	// Floor > 0 refuses the "most advanced eligible step" fallback when that step's leave level is more than Floor
	// levels below the character while an excluded step still covers the level: farming monsters that far below the
	// character gives next to no experience (LIVE: Den of Evil at clvl 12 yielded 8 XP in 12 minutes), so Pick reports
	// nothing eligible and the caller starts a fresh game instead.
	Floor int
	// EarlyGap is the package default for steps without their own early_gap (campaign.earlyGap); 0 = the constant earlyGap.
	EarlyGap int
	// FullKit says the character has a full belt and a town portal: steps with a KitLvl above the level are allowed.
	FullKit bool
	// Melee: the character is a Barbarian or Paladin (steps with a MeleeEnter level open earlier).
	Melee bool
	// Hero is the stat reading the gated farm bands are checked against; nil (no reading) leaves them out.
	Hero *plandata.HeroStats
	// Class (lowercased d2.Class name) selects the class's level plan v3 steps when it has an active one.
	Class string
	// Gate is the reading the rows' "gate" objects are checked against; nil fails every gated row closed.
	Gate *GateReading
	// Merc: a living merc; without one a step's NoMercAdd raises its entry level.
	Merc bool
	// XP estimates the experience of one kill in a step for this character. When set and the area the plan would
	// prefer is excluded (unreachable, cleared, guarded), the fallback is the eligible step with the best XP per kill
	// instead of the last one in progression order (Gate 1 0628: Cold Plains at 3.4 XP per kill at clvl 13 while Crypt
	// and Cave Level 1 were open). A negative value means the estimate is unknown (no monster level for the area): such a
	// step ranks after every known one, and when no step is known the plan order stands. Ties go to the later step.
	XP func(Step) float64
}

// Pick chooses the area to level in for difficulty diff at character level. Rule: among steps (in progression order)
// in reachable acts, not towns, not excluded, with enter+margin <= level, take the last one whose leave+slack >= level
// (the most advanced area that is still worth it); if the character is past every window, the last eligible step; if
// below every entry level, the first eligible step. ok is false when nothing is eligible.
func (p *Plan) Pick(diff string, level int, o PickOptions) (Step, bool) {
	xpFallback := false // the preferred step is excluded: the fallback runs, thin-kit steps stay out of it
	if o.XP != nil && len(o.Exclude) > 0 {
		free := o
		free.Exclude, free.Cleared, free.Floor, free.XP = nil, nil, 0, nil
		if pref, ok := p.Pick(diff, level, free); ok && o.Exclude[pref.Area] {
			xpFallback = true
			st, ok, refused := p.pickByXP(diff, level, o)
			if ok {
				return st, true
			}
			if refused {
				return Step{}, false
			}
		}
	}
	eligible := p.eligible(diff, level, o, xpFallback)
	if len(eligible) == 0 {
		return Step{}, false
	}
	var best *Step
	var last *Step
	for i := range eligible {
		s := &eligible[i]
		if s.entry(o)+o.Margin > level {
			continue
		}
		last = s
		if level <= s.LeaveLvl+o.Slack {
			best = s
		}
	}
	switch {
	case best != nil:
		return *best, true
	case last != nil:
		if o.Floor > 0 && level-last.LeaveLvl > o.Floor && p.windowExcluded(diff, level, o) {
			return Step{}, false
		}
		return *last, true
	}
	// Below every entry level: the first step is still better than nothing, but not when it is far above the character
	// and an excluded (cleared) step covers the level: a clvl 3 Sorceress with no potions was sent to Burial Grounds
	// (enter 6) after Blood Moor was cleared (live 2026-10-29, Soaky). The caller starts a fresh game instead.
	if first := eligible[0]; o.Floor > 0 && first.entry(o)-level >= first.earlyGap(o.EarlyGap) {
		strict := o
		if first.EarlyGap > 0 {
			strict.Cleared = nil // a step with its own gap counts every excluded step, not only the cleared ones
		}
		if p.windowExcluded(diff, level, strict) {
			return Step{}, false
		}
	}
	return eligible[0], true
}

// eligible lists the steps of the class's plan that the character may be sent to: not a town, not excluded, kit and
// act allowed (the first filter of Pick).
func (p *Plan) eligible(diff string, level int, o PickOptions, xpFallback bool) []Step {
	var out []Step
	for _, s := range p.stepsOpt(diff, o) {
		if p.IsTown(s.Area) || o.Exclude[s.Area] {
			continue
		}
		if (s.KitLvl > level || xpFallback && s.FallbackKit) && !o.FullKit {
			continue
		}
		if o.Acts != nil && !o.Acts[p.Act(s.Area)] {
			continue
		}
		out = append(out, s)
	}
	return out
}

// pickByXP is the fallback of Pick: among the eligible steps whose window holds the level (else all that the level may
// enter) the one with the best XP per kill; ties go to the later step. ok is false when nothing is eligible; the
// Floor rule of Pick still applies to a step past its window.
func (p *Plan) pickByXP(diff string, level int, o PickOptions) (st Step, ok, refused bool) {
	var inWin, entered []Step
	for _, s := range p.stepsOpt(diff, o) {
		if p.IsTown(s.Area) || o.Exclude[s.Area] || (s.KitLvl > level && !o.FullKit) || (s.FallbackKit && !o.FullKit) || (o.Acts != nil && !o.Acts[p.Act(s.Area)]) || s.entry(o)+o.Margin > level {
			continue
		}
		entered = append(entered, s)
		if level <= s.LeaveLvl+o.Slack {
			inWin = append(inWin, s)
		}
	}
	pool := inWin
	if len(pool) == 0 {
		pool = entered
	}
	if len(pool) == 0 {
		return Step{}, false, false
	}
	best, bestXP := Step{}, -1.0
	for _, s := range pool {
		if x := o.XP(s); x >= 0 && x >= bestXP {
			best, bestXP = s, x
		}
	}
	if bestXP < 0 {
		return Step{}, false, false // no estimate for any step: the caller keeps the plan order
	}
	if len(inWin) == 0 && o.Floor > 0 && level-best.LeaveLvl > o.Floor && p.windowExcluded(diff, level, o) {
		return Step{}, false, false
	}
	if p.freshBeatsFallback(diff, level, o, bestXP) {
		return Step{}, false, true
	}
	return best, true, false
}

// freshBeatsFallback reports whether a fresh game is worth more than the best open field (XP per kill bestXP): the
// class row's fresh_xp_ratio is set and bestXP is under that share of the best field that is cleared in this game and
// still in its window (a fresh game refills it). Only cleared fields count, never guarded or avoided ones: a fresh
// game does not open a closed road. Without an estimate for a cleared field the plan order stands.
func (p *Plan) freshBeatsFallback(diff string, level int, o PickOptions, bestXP float64) bool {
	rule := p.FreshXP[diff][o.Class]
	if rule.Ratio <= 0 || level < rule.MinClvl || o.Cleared == nil {
		return false
	}
	ref := 0.0
	for _, s := range p.stepsOpt(diff, o) {
		if !o.Cleared[s.Area] || p.IsTown(s.Area) || o.Acts != nil && !o.Acts[p.Act(s.Area)] ||
			s.entry(o)+o.Margin > level || level > s.LeaveLvl+max(o.Slack, o.Floor) {
			continue
		}
		ref = max(ref, o.XP(s))
	}
	return ref > 0 && bestXP < rule.Ratio*ref
}

// earlyGap is how many levels below its entry level a step is refused when a cleared step still covers the character.
const earlyGap = 2

// windowExcluded reports whether an excluded, reachable-act step still has the level inside its window, or at most
// Floor levels past it: a cleared field that is itself still worth farming (the Sorceress Catacombs 4 row ends at 18, a clvl
// 20 to 22 hero still earns there) beats a field below the floor, so the caller starts a fresh game instead (plateau2).
func (p *Plan) windowExcluded(diff string, level int, o PickOptions) bool {
	excl := o.Exclude
	if o.Cleared != nil {
		excl = o.Cleared // an area that is only avoided for a while or held back (Den rule) is not a cleared one
	}
	for _, s := range p.stepsOpt(diff, o) {
		if !excl[s.Area] || p.IsTown(s.Area) || o.Acts != nil && !o.Acts[p.Act(s.Area)] {
			continue
		}
		if s.entry(o)+o.Margin <= level && level <= s.LeaveLvl+max(o.Slack, o.Floor) {
			return true
		}
	}
	return false
}

// DifficultyFor suggests the difficulty for a character level: the highest difficulty whose first step the character
// qualifies for (with margin) and whose resist gate the raw resists res pass (nil: not checked). Switching difficulty needs a new game, so callers treat it as a wish.
func (p *Plan) DifficultyFor(level, margin int, res *d2.Resists) string {
	best := "normal"
	for _, d := range difficulties {
		if st := p.Steps[d]; len(st) > 0 && level >= st[0].EnterLvl+margin && p.EntryAllowed(d, level, st[0].Area, res).OK {
			best = d
		}
	}
	return best
}

// FarmAreas is the set of areas whose step carries the farm flag in diff. A missing table (nil plan, or no steps for
// diff) is an error, never an empty or a built-in set.
func (p *Plan) FarmAreas(diff string) (map[int]bool, error) {
	if p == nil || len(p.Steps[diff]) == 0 {
		return nil, fmt.Errorf("plan: no progression table for %q", diff)
	}
	out := map[int]bool{}
	for _, s := range p.Steps[diff] {
		if s.Farm {
			out[s.Area] = true
		}
	}
	return out, nil
}

// StepAreas lists the ids of all steps of a difficulty (for tests and docs).
func (p *Plan) StepAreas(diff string) []int {
	var out []int
	for _, s := range p.Steps[diff] {
		out = append(out, s.Area)
	}
	sort.Ints(out)
	return out
}

// EntryAllowed is combat.EntryGate for a plan area (docs/difficulty.md 2.2): Nightmare and Hell are refused below the
// recommended level of the area's act. The area monster level is not known here (0), so only the act floor and the
// Hell act 1 dungeon floor apply. Unknown areas and Normal pass. res are the raw resists (leveler.RawResists) for the
// resist gate of an ENTRY into diff (leveler.ResistGate); nil skips it. The planner passes nil for the difficulty the
// character already stands in: refusing every area there would only pause it, it keeps farming instead.
func (p *Plan) EntryAllowed(diff string, level, area int, res *d2.Resists) combat.EntryDecision {
	a, ok := p.Areas[area]
	if !ok || a.Act < 1 {
		return combat.EntryDecision{OK: true}
	}
	// Act 1 ids 2-7 and 17 (Burial Grounds) are outdoors; the rest are caves, crypts and towers (S: levels.tsv ids).
	dungeon := a.Act == 1 && area > 7 && area != 17
	d := combat.EntryGate(d2.Difficulty(rank(diff)), a.Act, level, 0, dungeon)
	if d.OK && res != nil {
		if g := leveler.ResistGate(d2.Difficulty(rank(diff)), *res); !g.OK {
			return combat.EntryDecision{Why: g.Why}
		}
	}
	return d
}
