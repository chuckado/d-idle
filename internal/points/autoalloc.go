package points

import (
	"context"
	"d2lod-bot/internal/d2"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

// The automatic allocator and the build lock (docs/autoalloc.md). The desk holds no build tables: the wiring hands it
// the list of builds and a planner (Config.Builds, Config.Next), so this file knows no class, skill or build name.

// Build tiers shown to the player; "experimental" needs one extra confirmation when the build is chosen.
const (
	BuildSupported    = "supported"
	BuildExperimental = "experimental"
)

// BuildInfo is one build file a hero of Class may follow.
type BuildInfo struct {
	Name    string       `json:"name"`
	Label   string       `json:"label"`
	Class   string       `json:"class"`
	Tier    string       `json:"tier"`
	Note    string       `json:"note,omitempty"`
	Preview []PreviewRow `json:"preview"`
	Needs   []Need       `json:"needs,omitempty"`
}

// PreviewRow is what the build spends at one character level.
type PreviewRow struct {
	Clvl   int            `json:"clvl"`
	Skills []PreviewSkill `json:"skills,omitempty"`
	Stats  map[string]int `json:"stats,omitempty"`
}

// PreviewSkill is a skill of a preview row with its capability tier.
type PreviewSkill struct {
	Skill  string `json:"skill"`
	Points int    `json:"points"`
	Tier   string `json:"tier,omitempty"`
	// Quest names the quest whose bonus point pays for this entry ("" for a level point); copied from the table row.
	Quest string `json:"quest,omitempty"`
}

// Need is a skill of the build the hero cannot use well yet (the capability table says so).
type Need struct {
	Skill  string `json:"skill"`
	Tier   string `json:"tier"`
	Reason string `json:"reason"`
}

// Step is one point the build wants next. Kind is "stat" (Stat is the sheet key) or "skill" (Skill is the skills.txt id).
type Step struct {
	Kind  string
	Stat  string
	Skill int
	Name  string
	// Prereq: the point goes into a prerequisite of a planned skill (Sacrifice before Zeal); it is spent without the
	// unsupported-attack confirmation, because the hero needs it to learn the skill it will use.
	Prereq bool
}

// RespecParams is the price model (env.RespecTuning; placeholders, docs/autoalloc.md section 3).
type RespecParams struct{ BaseGold, PerLevel, PerRespecPct, FirstFree, MinGold, MaxGold int }

// RespecPrice is clamp(min, max, base + perLevel x clvl) x (1 + perRespecPct/100 x paid respecs). The first FirstFree
// respecs of a hero are free and do not count for the escalation.
func RespecPrice(p RespecParams, clvl, respecs int) int {
	if respecs < p.FirstFree {
		return 0
	}
	base := p.BaseGold + p.PerLevel*max(clvl, 0)
	base = max(base, p.MinGold)
	if p.MaxGold > 0 {
		base = min(base, p.MaxGold)
	}
	paid := max(respecs-p.FirstFree, 0)
	return base + base*p.PerRespecPct*paid/100
}

// Held is a point the allocator did not spend, with the reason the player reads.
type Held struct {
	Clvl   int    `json:"clvl"`
	Skill  string `json:"skill"`
	Reason string `json:"reason"`
}

// BuildState is the hero's stored choice.
type BuildState struct {
	Build         string `json:"build,omitempty"`
	Label         string `json:"label,omitempty"`
	Tier          string `json:"tier,omitempty"`
	Locked        bool   `json:"locked"`
	LockedAtLevel int    `json:"lockedAtLevel,omitempty"`
	Respecs       int    `json:"respecs"`
	// Source is "default" while the app chose the class default plan for a hero with none (the page says so).
	Source string `json:"source,omitempty"`
	// AutoSpend is the player's per-hero switch (on unless paused; meaningful only while locked). Rev is the revision
	// a toggle must name (POST /api/hero/build/autospend).
	AutoSpend bool `json:"autoSpend"`
	Rev       int  `json:"rev"`
}

// RespecView is the respec line of the build page. Available stays false until the fork verb exists (next card).
type RespecView struct {
	Price     int    `json:"price"`
	Available bool   `json:"available"`
	Note      string `json:"note"`
	// Switch is the player's plan switch (switch.go); nil while the knob respec.planSwitch is 0.
	Switch *SwitchView `json:"switch,omitempty"`
}

// BuildView is GET /api/hero/build.
type BuildView struct {
	Class     string      `json:"class,omitempty"`
	Level     int         `json:"level,omitempty"`
	AutoAlloc bool        `json:"autoAlloc"` // always true since the graduation (knob agency.autoAlloc gone); older pages read it
	State     BuildState  `json:"state"`
	Builds    []BuildInfo `json:"builds"`
	Cards     []BuildCard `json:"cards"`
	CardsErr  string      `json:"cardsError,omitempty"`
	Held      []Held      `json:"held,omitempty"`
	OffBuild  []string    `json:"offBuild,omitempty"`
	// Unspent, Spent and Waiting say plainly what the allocator is doing: points still on the sheet, points it spent
	// since the bot started, and why nothing was spent last tick ("a fight is on").
	Unspent UnspentView `json:"unspent"`
	Spent   int         `json:"spent"`
	Waiting string      `json:"waiting,omitempty"`
	// Plan says which plan the hero follows and what happens at the end of the table (plan.go); NoPlan is set, with the
	// reason, when the build has no supported plan at all.
	Plan   string     `json:"plan,omitempty"`
	NoPlan string     `json:"noPlan,omitempty"`
	Respec RespecView `json:"respec"`
	// Road (card planroad) is the plan band: status, level meter, next point, the whole road, who spends, the respec
	// price against the gold, and the one Auto-spend switch. Words maps table ids and codes to player words. The fields
	// above stay for the old pages until card uiplanpage lands: State.AutoSpend, Plan, NoPlan, Waiting, Held, OffBuild,
	// Respec.Note, Builds[].Label (a table id), Cards ratings (now empty) are DEPRECATED, read Road and Words instead.
	Road  *Road     `json:"road,omitempty"`
	Words RoadWords `json:"words,omitempty"`
}

// UnspentView is the hero's unspent points as the game shows them.
type UnspentView struct {
	Stat  int `json:"stat"`
	Skill int `json:"skill"`
}

type autoState struct {
	mu            sync.Mutex
	held          []Held
	logged        map[string]bool // held skill and reason already logged (logHeld)
	spent         int
	waiting       string
	defaultWarned bool // the "no class default" line was logged
}

// PausedWaiting is the Waiting line while the player has Auto-spend off.
const PausedWaiting = "Paused by the player: points are banked until Auto-spend is turned back on."

// Locked says whether a build is locked and the allocator owns the hero's points (the leveler's own spending then stays
// closed so the two never double-spend). It stays true while Auto-spend is paused, so a pause banks every point.
func (d *Desk) Locked() bool {
	s := d.store.Get()
	return s.Locked && s.Build != ""
}

// SetAutoSpend is the player's ONE Auto-spend switch (the Points page's Autopilot route writes the same value). rev is the revision the page read (BuildState.Rev);
// a stale one is a 409 "conflict" carrying the current revision. Without a locked build there is nothing to switch.
func (d *Desk) SetAutoSpend(on bool, rev int) Reply {
	s := d.store.Get()
	out, changed, err := d.store.SetAutoSpend(on, rev, d.c.Now())
	if errors.Is(err, ErrStale) {
		r := refuse(http.StatusConflict, "conflict", fmt.Sprintf("the settings changed since the page read them (revision %d, now %d); reload and try again", rev, out.Rev))
		r.Rev = out.Rev
		return r
	}
	if err != nil {
		return refuse(http.StatusInternalServerError, "store", "could not save the switch: "+err.Error())
	}
	if changed {
		word := map[bool]string{true: "resumed", false: "paused"}[on]
		d.logf("auto-alloc: "+word+" by the player (build "+s.Build+")", "build", s.Build)
		if on {
			d.setWaiting("")
		} else {
			d.setWaiting(PausedWaiting)
		}
	}
	return Reply{OK: true, Already: !changed, Rev: out.Rev}
}

func (d *Desk) buildsOf(class string) []BuildInfo {
	var out []BuildInfo
	if d.c.Builds == nil {
		return out
	}
	for _, b := range d.c.Builds() {
		if strings.EqualFold(b.Class, class) {
			out = append(out, b)
		}
	}
	return out
}

// BuildView is the picker and the state.
func (d *Desk) BuildView() BuildView {
	v := BuildView{Builds: []BuildInfo{}, Cards: []BuildCard{}, AutoAlloc: true}
	s := d.store.Get()
	v.State = BuildState{Build: s.Build, Locked: s.Locked, LockedAtLevel: s.LockedAtLevel, Respecs: s.Respecs, Source: s.Source, AutoSpend: s.AutoOn(), Rev: s.Rev}
	var p *d2.Player
	if d.c.Player != nil {
		p = d.c.Player()
	}
	level := 0
	if p != nil {
		v.Class, v.Level, level = p.Class.String(), p.Level, p.Level
		v.Builds = append(v.Builds, d.buildsOf(v.Class)...)
		var err error
		if v.Cards, err = d.Cards(v.Class); err != nil {
			v.Cards, v.CardsErr = []BuildCard{}, err.Error()
		}
	}
	for _, b := range v.Builds {
		if b.Name == s.Build {
			v.State.Label, v.State.Tier = b.Label, b.Tier
		}
	}
	rp := RespecParams{}
	if d.c.Respec != nil {
		rp = d.c.Respec()
	}
	v.Respec = RespecView{Price: RespecPrice(rp, level, s.Respecs), Note: "Respec is not available yet. The price shown is what it will cost."}
	if d.sw != nil {
		sv := d.switchState(p, s)
		v.Respec.Switch, v.Respec.Available = &sv, sv.Legal
		v.Respec.Note = strings.TrimSpace(sv.Sentence + " " + sv.Why)
	}
	d.auto.mu.Lock()
	v.Held = append(v.Held, d.auto.held...)
	v.Spent, v.Waiting = d.auto.spent, d.auto.waiting
	d.auto.mu.Unlock()
	if s.Locked && !s.AutoOn() {
		v.Waiting = PausedWaiting
	}
	if p != nil {
		v.Unspent = UnspentView{Stat: p.StatPoints, Skill: p.SkillPoints}
	}
	if p != nil && s.Locked && d.c.OffBuild != nil {
		b, a := tableOf(s)
		v.OffBuild = d.c.OffBuild(b, a, p)
	}
	if p != nil {
		v.Plan = planLine(s, level, v.Builds)
		if cb := catalogBuild(s.Build); cb != nil && s.Locked {
			if ok, why := PlanStatus(cb, v.Builds); !ok {
				v.NoPlan = "No supported plan: " + why + "."
			}
		}
	}
	if r, ok := d.Road(&v); ok {
		v.Road = &r
		v.Words = d.Words(v.Class)
	}
	return v
}

// adoptDefault locks the class default plan for a hero with no plan (user decision 2026-12-08), so an unattended hero
// never stalls on unspent points, and returns the settings after. It spends nothing itself: the allocator then follows
// the plan like any chosen one. A class with no default is logged once and left alone.
func (d *Desk) adoptDefault(s Settings) Settings {
	if d.c.DefaultPlan == nil || d.c.Player == nil {
		return s
	}
	p := d.c.Player()
	if p == nil {
		return s
	}
	table, err := d.c.DefaultPlan(p.Class.String(), p.Level)
	if err != nil {
		d.auto.mu.Lock()
		warned := d.auto.defaultWarned
		d.auto.defaultWarned = true
		d.auto.mu.Unlock()
		if !warned {
			d.logf("plan: no plan chosen and no class default: "+err.Error(), "class", p.Class.String())
		}
		return s
	}
	changed, err := d.store.LockDefault(table, p.Level, d.c.Now())
	if err != nil {
		d.logf("plan: could not store the class default: "+err.Error(), "table", table)
		return s
	}
	if changed {
		d.logf("plan: no plan chosen, using the class default "+planWord(table), "table", table, "clvl", p.Level)
	}
	return d.store.Get()
}

// SetBuild chooses a build and locks it. The same build again is ok (already). Another build while locked is refused:
// the lock ends only with a paid respec.
func (d *Desk) SetBuild(name string, confirm bool) Reply {
	var p *d2.Player
	if d.c.Player != nil {
		p = d.c.Player()
	}
	if p == nil {
		return refuse(http.StatusServiceUnavailable, "no_hero", "the hero is not in a game yet")
	}
	s := d.store.Get()
	var pick *BuildInfo
	for _, b := range d.c.builds() {
		if b.Name == name {
			b := b
			pick = &b
		}
	}
	if pick == nil {
		return refuse(http.StatusBadRequest, "unknown_build", fmt.Sprintf("no build named %q", name))
	}
	if !strings.EqualFold(pick.Class, p.Class.String()) {
		return refuse(http.StatusConflict, "other_class", fmt.Sprintf("build %q is for the %s, this hero is a %s", name, pick.Class, p.Class.String()))
	}
	if s.Locked && s.Source != "default" { // a default lock is the app's, not the player's: choosing replaces it
		if s.Build == name {
			return Reply{OK: true, Already: true}
		}
		rp := RespecParams{}
		if d.c.Respec != nil {
			rp = d.c.Respec()
		}
		if d.sw != nil {
			return refuse(http.StatusConflict, "locked", fmt.Sprintf("this hero follows %s since level %d; changing plan is a respec, order it with POST /api/respec", planWord(s.Build), s.LockedAtLevel))
		}
		return refuse(http.StatusConflict, "locked", fmt.Sprintf("this hero follows %s since level %d; a respec (%d gold) is the only way to change it, and respec is not available yet", planWord(s.Build), s.LockedAtLevel, RespecPrice(rp, p.Level, s.Respecs)))
	}
	if pick.Tier == BuildExperimental && !confirm {
		r := refuse(http.StatusConflict, "confirm", fmt.Sprintf("%s is experimental: some of its skills are not proven in the fighter yet. Confirm to lock it anyway", pick.Label))
		r.NeedsConfirm, r.Tier = true, pick.Tier
		return r
	}
	if _, err := d.store.LockBuild(name, p.Level, d.c.Now()); err != nil {
		return refuse(http.StatusInternalServerError, "store", "could not save the build: "+err.Error())
	}
	d.logf("auto-alloc: build locked", "build", name, "clvl", p.Level)
	return Reply{OK: true, Tier: pick.Tier}
}

func (c Config) builds() []BuildInfo {
	if c.Builds == nil {
		return nil
	}
	return c.Builds()
}

func (d *Desk) logf(msg string, kv ...any) {
	if d.c.Logf != nil {
		d.c.Logf(msg, kv...)
	}
}

// AutoAllocOnce spends at most one point from the locked build when the moment is calm and the player has not paused
// Auto-spend. It returns what it did ("" when nothing). A skill the hero cannot use yet is held with its reason, never
// spent silently.
func (d *Desk) AutoAllocOnce(ctx context.Context) (did string) {
	s := d.store.Get()
	if !s.Locked && d.c.Next != nil {
		s = d.adoptDefault(s)
	}
	if !s.Locked || s.Build == "" || d.c.Next == nil {
		return ""
	}
	if !s.AutoOn() {
		d.setWaiting(PausedWaiting)
		return ""
	}
	p, bad := d.precheck()
	if bad != nil {
		d.setWaiting(bad.Reason)
		return ""
	}
	if p.StatPoints+p.SkillPoints <= 0 {
		d.setWaiting("")
		return ""
	}
	d.setWaiting("")
	table, active := tableOf(s)
	if active == "" {
		table = d.handoff(&s, p)
	}
	steps, err := d.c.Next(table, active, p)
	if err != nil {
		d.setHeld([]Held{{Clvl: p.Level, Reason: "the build cannot be read: " + err.Error()}})
		return ""
	}
	var held []Held
	defer func() { d.setHeld(held) }()
	for _, st := range steps {
		switch st.Kind {
		case "stat":
			if p.StatPoints <= 0 {
				continue
			}
			if r := d.SpendStat(ctx, st.Stat); r.OK {
				d.countSpent()
				d.logf("auto-alloc: clvl "+fmt.Sprint(p.Level)+" -> +1 "+st.Stat+" (build "+s.Build+")", "build", s.Build)
				return "stat " + st.Stat
			} else if r.Code == CodeNotReady {
				d.setWaiting("game not ready")
				return ""
			} else if r.Code == "busy" || r.Code == "no_verb" || r.Code == "verb_failed" || r.Code == "not_taken" || r.Code == "read_failed" || r.Code == CodeNotReady {
				return ""
			}
		case "skill":
			if p.SkillPoints <= 0 {
				continue
			}
			r := d.SpendSkill(ctx, st.Skill, st.Prereq)
			if r.OK {
				d.countSpent()
				d.logf("auto-alloc: clvl "+fmt.Sprint(p.Level)+" -> skill "+st.Name+" (build "+s.Build+")", "build", s.Build)
				return "skill " + st.Name
			}
			switch r.Code {
			case "busy", "no_verb", "verb_failed", "not_taken", "read_failed", CodeNotReady:
				return ""
			}
			reason := r.Reason
			if r.NeedsConfirm {
				reason = "Held for you, spend it on the Skills page to confirm: " + r.Reason
			}
			held = append(held, Held{Clvl: p.Level, Skill: st.Name, Reason: reason})
			d.logHeld(st.Name, reason)
		}
	}
	return ""
}

// logHeld writes one line per skill and reason the allocator holds, not one per tick.
func (d *Desk) logHeld(skill, reason string) {
	d.auto.mu.Lock()
	if d.auto.logged == nil {
		d.auto.logged = map[string]bool{}
	}
	k := skill + "\x00" + reason
	seen := d.auto.logged[k]
	d.auto.logged[k] = true
	d.auto.mu.Unlock()
	if !seen {
		d.logf("auto-alloc: held "+skill+": "+reason, "skill", skill)
	}
}

func (d *Desk) setHeld(h []Held) {
	d.auto.mu.Lock()
	d.auto.held = h
	d.auto.mu.Unlock()
}

func (d *Desk) setWaiting(why string) {
	d.auto.mu.Lock()
	d.auto.waiting = why
	d.auto.mu.Unlock()
}

func (d *Desk) countSpent() {
	d.auto.mu.Lock()
	d.auto.spent++
	d.auto.mu.Unlock()
}

// handoff returns the table to follow now; when the build's next supported table is due it switches to it, stores the
// choice and logs it (once: the stored plan makes the next call a no-op).
func (d *Desk) handoff(s *Settings, p *d2.Player) string {
	cur := followed(*s)
	cb := catalogBuild(s.Build)
	if cb == nil {
		return cur
	}
	have := d.buildsOf(p.Class.String())
	exhausted := false
	if steps, err := d.c.Next(cur, "", p); err == nil && len(steps) == 0 {
		exhausted = true
	}
	next := nextPlan(cb, cur, p.Level, have, exhausted)
	if next == "" {
		return cur
	}
	if err := d.store.SetPlan(next, p.Level, d.c.Now()); err != nil {
		d.logf("auto-alloc: handoff not saved: "+err.Error(), "build", s.Build)
		return cur
	}
	s.Plan = next
	d.logf("auto-alloc: handoff "+shortTable(cb, cur)+" -> "+shortTable(cb, next)+" at clvl "+fmt.Sprint(p.Level), "build", s.Build)
	return next
}

// planWord names a plan table for a player: the catalogue's label of the table, else its build's name, else "your plan".
func planWord(table string) string {
	cb := catalogBuild(table)
	if cb == nil {
		return "your plan"
	}
	for _, v := range cb.Variants {
		if v.Table == table && v.Label != "" {
			return cb.Name + ", " + v.Label
		}
	}
	return cb.Name
}
