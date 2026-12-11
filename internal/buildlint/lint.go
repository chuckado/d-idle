// Package buildlint validates every plan table (build) of every class against the game rules, so an impossible build
// cannot merge. Rules (tags: V verified, S secondary, U unverified):
//
//	B1 skill points: level points spent by clvl L never exceed L-1 (V: 1 point per level from clvl 2); quest points per
//	   quest never exceed the reward of quest-points.json times the difficulties the table reaches (U: 1 difficulty up to
//	   clvl 30, else 3).
//	B2 a skill's first point is spent at or above its required character level (capabilities.json reqLevel; V Sorceress, S others).
//	B3 both prerequisite skills hold a point before the dependent skill's first point (reqSkills, same sources as B2).
//	B4 the skill exists, belongs to the build's class, and never exceeds level 20 (S: skills.txt maxlvl, not read here).
//	B5 stat points spent by clvl L never exceed 5 per level from clvl 2 plus the stat quest rewards, one Lam Esen per
//	   difficulty credited only from clvl 20, 40, 60 (V: 5 per level; U: the quest levels).
//	B6 every class of the class traits table has a default build in the catalogue.
//	B7 every reference (catalogue tables, hotkey and main attack skills, respec target) resolves.
//	B8 per-skill cap: a point is bought only while clvl >= reqlevel + points already held, so the nth point needs
//	   clvl >= reqlevel+n-1 (V run: game.exe 1.14d FUN_0054bd90, docs/research/decomp71-skill-cap-2026-12-10.md).
//	B9 every hotkey and main-attack class skill gets at least one point in the table.
//	B10 a hotkey or main attack is not in use (from_clvl) before its skill's first point.
//
// Stat minimums for equipped kit are not checked: plan rows carry no kit (U, no warning can be derived).
package buildlint

import (
	"d2lod-bot/internal/plandata"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Rule ids.
const (
	RulePoints   = "B1"
	RuleReqLevel = "B2"
	RulePrereq   = "B3"
	RuleSkill    = "B4"
	RuleStats    = "B5"
	RuleDefault  = "B6"
	RuleRefs     = "B7"
	RuleCap      = "B8"
	RuleUnbought = "B9"
	RuleEarly    = "B10"
)

// lamEsenFrom is the character level from which each further Lam Esen's Tome is credited to the B5 stat allowance, one
// per difficulty (U: Act 3 of Normal, Nightmare and Hell; the levels are a conservative reading of the usual clvl at
// that point, not a measured value). Before this a table cannot hold the quest's 5 points.
var lamEsenFrom = [...]int{20, 40, 60}

const maxSkillLevel = 20

// Violation is one broken rule. Key is the stable part of its identity (a skill, a quest, "stats") for the allowlist.
type Violation struct {
	Build  string
	Class  string
	Level  int
	Rule   string
	Key    string
	Detail string
	Late   int // B8: levels the point is bought too early (needs clvl minus the row's clvl)
}

// Skill is the slice of the capability table the lint needs.
type Skill struct {
	Class     string
	ReqLevel  int
	ReqSkills []string
}

// Quest is what a quest pays in points (parsed from quest-points.json reward text).
type Quest struct{ SkillPoints, StatPoints int }

// Tables is everything the rules read.
type Tables struct {
	Skills  map[string]Skill // by skill name
	Generic map[string]bool  // class-less skills ("Attack")
	Quests  map[string]Quest
	Classes []string // lower-case class names of the class traits table
}

// Row is one level of a plan table.
type Row struct {
	Clvl               int
	Str, Dex, Vit, Ene int
	Skills             []Spend
}

// Use is a hotkey or main-attack reference: the skill and the clvl it is first used at.
type Use struct {
	Skill string
	From  int
	Kind  string // "hotkey" or "main attack"
}

// Spend is points put into one skill at a level; Quest is the quest tag, empty for level points.
type Spend struct {
	Skill  string
	Points int
	Quest  string
}

// Build is a parsed plan table.
type Build struct {
	Name, Class string
	Rows        []Row
	Refs        []string // skill names referenced by hotkeys and main_attack
	Uses        []Use    // the same references with the level they take effect
	RespecTo    string
}

var (
	skillRe = regexp.MustCompile(`(\d+) skill point`)
	statRe  = regexp.MustCompile(`(\d+) stat point`)
)

// ParseQuests reads quest-points.json.
func ParseQuests(raw []byte) (map[string]Quest, error) {
	var d struct {
		Quests []struct{ ID, Reward string } `json:"quests"`
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("buildlint: quest-points.json: %w", err)
	}
	out := map[string]Quest{}
	for _, q := range d.Quests {
		var v Quest
		if m := skillRe.FindStringSubmatch(q.Reward); m != nil {
			fmt.Sscan(m[1], &v.SkillPoints)
		}
		if m := statRe.FindStringSubmatch(q.Reward); m != nil {
			fmt.Sscan(m[1], &v.StatPoints)
		}
		out[q.ID] = v
	}
	return out, nil
}

// ParseBuild reads one build-*.json plan table.
func ParseBuild(raw []byte) (Build, error) {
	var d struct {
		Build string `json:"build"`
		Class string `json:"class"`
		Rows  []struct {
			Clvl   int `json:"clvl"`
			Str    int `json:"strength"`
			Dex    int `json:"dexterity"`
			Vit    int `json:"vitality"`
			Ene    int `json:"energy"`
			Skills []Spend
		} `json:"rows"`
		Hotkeys []struct {
			Skill string
			From  int `json:"from_clvl"`
		} `json:"hotkeys"`
		Main []struct {
			Skill string
			From  int `json:"from_clvl"`
		} `json:"main_attack"`
		Respec *struct{ To string } `json:"respec"`
	}
	// Spend has no tags: decode its fields by their json names.
	type spend struct {
		Skill  string `json:"skill"`
		Points int    `json:"points"`
		Quest  string `json:"quest"`
	}
	var alt struct {
		Rows []struct {
			Skills []spend `json:"skills"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		return Build{}, err
	}
	if err := json.Unmarshal(raw, &alt); err != nil {
		return Build{}, err
	}
	b := Build{Name: d.Build, Class: strings.ToLower(d.Class)}
	for i, r := range d.Rows {
		row := Row{Clvl: r.Clvl, Str: r.Str, Dex: r.Dex, Vit: r.Vit, Ene: r.Ene}
		for _, s := range alt.Rows[i].Skills {
			row.Skills = append(row.Skills, Spend{Skill: s.Skill, Points: s.Points, Quest: s.Quest})
		}
		b.Rows = append(b.Rows, row)
	}
	for _, h := range d.Hotkeys {
		b.Refs = append(b.Refs, h.Skill)
		b.Uses = append(b.Uses, Use{h.Skill, h.From, "hotkey"})
	}
	for _, h := range d.Main {
		b.Refs = append(b.Refs, h.Skill)
		b.Uses = append(b.Uses, Use{h.Skill, h.From, "main attack"})
	}
	if d.Respec != nil {
		b.RespecTo = d.Respec.To
	}
	return b, nil
}

// LintBuild checks one build against rules B1 to B5 and the skill references of B7. It reports each (rule, key) once, at
// the first level it breaks.
func LintBuild(t Tables, b Build) []Violation {
	var out []Violation
	seen := map[string]bool{}
	add := func(lvl int, rule, key, format string, a ...any) {
		id := rule + "|" + key
		if seen[id] {
			return
		}
		seen[id] = true
		out = append(out, Violation{Build: b.Name, Class: b.Class, Level: lvl, Rule: rule, Key: key, Detail: fmt.Sprintf(format, a...)})
	}
	known := false
	for _, c := range t.Classes {
		known = known || c == b.Class
	}
	if !known {
		add(0, RuleSkill, "class:"+b.Class, "class %q is not in the class traits table", b.Class)
	}
	last := 0
	for _, r := range b.Rows {
		if r.Clvl > last {
			last = r.Clvl
		}
	}
	diffs := 1
	if last > 30 {
		diffs = 3
	}
	held := map[string]int{}
	first := map[string]int{} // clvl of a skill's first point
	levelPts, statPts := 0, 0
	questPts := map[string]int{}
	rows := append([]Row(nil), b.Rows...)
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Clvl < rows[j].Clvl })
	statQuest := 0 // stat points of one difficulty's quests
	for _, q := range t.Quests {
		statQuest += q.StatPoints
	}
	for _, r := range rows {
		for _, s := range r.Skills {
			sk, ok := t.Skills[s.Skill]
			switch {
			case !ok:
				add(r.Clvl, RuleSkill, s.Skill+"/unknown", "skill %q is not in the skill table", s.Skill)
			case sk.Class != b.Class:
				add(r.Clvl, RuleSkill, s.Skill+"/class", "skill %q belongs to class %q, build class is %q", s.Skill, sk.Class, b.Class)
			}
			if s.Points <= 0 {
				add(r.Clvl, RuleSkill, s.Skill+"/points", "skill %q spends %d points", s.Skill, s.Points)
				continue
			}
			if ok && held[s.Skill] == 0 {
				if r.Clvl < sk.ReqLevel {
					add(r.Clvl, RuleReqLevel, s.Skill, "%s first raised at clvl %d, needs clvl %d", s.Skill, r.Clvl, sk.ReqLevel)
				}
				for _, p := range sk.ReqSkills {
					if held[p] == 0 {
						add(r.Clvl, RulePrereq, s.Skill+"<-"+p, "%s first raised with no point in prerequisite %s", s.Skill, p)
					}
				}
			}
			if ok && (held[s.Skill] > 0 || s.Points > 1) {
				if need := plandata.SkillCapClvl(sk.ReqLevel, held[s.Skill]+s.Points); r.Clvl < need {
					n := len(out)
					add(r.Clvl, RuleCap, s.Skill, "%s holds %d at clvl %d, the cap is %d (needs clvl %d)", s.Skill, held[s.Skill]+s.Points, r.Clvl, r.Clvl-sk.ReqLevel+1, need)
					if len(out) > n {
						out[n].Late = need - r.Clvl
					}
				}
			}
			if held[s.Skill] == 0 {
				first[s.Skill] = r.Clvl
			}
			held[s.Skill] += s.Points
			if held[s.Skill] > maxSkillLevel {
				add(r.Clvl, RuleSkill, s.Skill+"/max", "%s reaches level %d, the maximum is %d", s.Skill, held[s.Skill], maxSkillLevel)
			}
			if s.Quest == "" {
				levelPts += s.Points
				if levelPts > r.Clvl-1 {
					add(r.Clvl, RulePoints, "level-points", "%d level points spent by clvl %d, only %d exist", levelPts, r.Clvl, r.Clvl-1)
				}
				continue
			}
			q, ok := t.Quests[s.Quest]
			questPts[s.Quest] += s.Points
			if !ok || q.SkillPoints == 0 {
				add(r.Clvl, RulePoints, "quest:"+s.Quest, "quest %q pays no skill points in quest-points.json", s.Quest)
			} else if questPts[s.Quest] > q.SkillPoints*diffs {
				add(r.Clvl, RulePoints, "quest:"+s.Quest, "quest %q spends %d points, it pays %d per difficulty (%d difficulties)", s.Quest, questPts[s.Quest], q.SkillPoints, diffs)
			}
		}
		for _, v := range []int{r.Str, r.Dex, r.Vit, r.Ene} {
			if v < 0 {
				add(r.Clvl, RuleStats, "negative", "negative stat points in the row of clvl %d", r.Clvl)
			}
			statPts += v
		}
		credited := 0
		for d := 0; d < diffs && d < len(lamEsenFrom); d++ {
			if r.Clvl >= lamEsenFrom[d] {
				credited++
			}
		}
		if limit := 5*(r.Clvl-1) + statQuest*credited; statPts > limit {
			add(r.Clvl, RuleStats, "stat-points", "%d stat points spent by clvl %d, only %d exist (5 per level plus %d quest tome(s) credited from clvl %v)", statPts, r.Clvl, limit, credited, lamEsenFrom)
		}
	}
	for _, n := range b.Refs {
		sk, ok := t.Skills[n]
		switch {
		case ok && sk.Class != b.Class:
			add(0, RuleRefs, "ref:"+n, "hotkey or main attack %q belongs to class %q, build class is %q", n, sk.Class, b.Class)
		case !ok && !t.Generic[n]:
			add(0, RuleRefs, "ref:"+n, "hotkey or main attack %q is not in the skill table", n)
		}
	}
	for _, u := range b.Uses {
		sk, ok := t.Skills[u.Skill]
		if !ok || sk.Class != b.Class || t.Generic[u.Skill] {
			continue // B4 and B7 report these
		}
		switch f, bought := first[u.Skill]; {
		case !bought:
			add(0, RuleUnbought, u.Skill, "%s %q is never bought in the table", u.Kind, u.Skill)
		case u.From < f:
			add(u.From, RuleEarly, u.Skill, "%s %q is used from clvl %d, its first point is at clvl %d", u.Kind, u.Skill, u.From, f)
		}
	}
	return out
}

// Catalog is the part of the build catalogue the lint reads.
type Catalog struct {
	Err       error               // non-nil when the catalogue failed its own validation
	Default   map[string]string   // class to default build id
	Tables    map[string][]string // build id to its plan tables
	TableName map[string]bool     // plan tables that exist
}

// LintAll runs every rule over all builds and the catalogue. Builds are linted in name order.
func LintAll(t Tables, builds []Build, c Catalog) []Violation {
	var out []Violation
	have := map[string]bool{}
	sort.Slice(builds, func(i, j int) bool { return builds[i].Name < builds[j].Name })
	for _, b := range builds {
		have[b.Name] = true
		out = append(out, LintBuild(t, b)...)
	}
	for _, b := range builds {
		if b.RespecTo != "" && !have[b.RespecTo] {
			out = append(out, Violation{Build: b.Name, Class: b.Class, Rule: RuleRefs, Key: "respec:" + b.RespecTo, Detail: fmt.Sprintf("respec target %q is not a plan table", b.RespecTo)})
		}
	}
	if c.Err != nil {
		out = append(out, Violation{Build: "(catalogue)", Rule: RuleRefs, Key: "catalogue", Detail: c.Err.Error()})
	}
	var ids []string
	for id := range c.Tables {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		for _, tb := range c.Tables[id] {
			if !have[tb] {
				out = append(out, Violation{Build: id, Rule: RuleRefs, Key: "table:" + tb, Detail: fmt.Sprintf("catalogue build %q names plan table %q that does not exist", id, tb)})
			}
		}
	}
	for _, cl := range t.Classes {
		def, ok := c.Default[cl]
		if !ok {
			out = append(out, Violation{Build: "(class " + cl + ")", Class: cl, Rule: RuleDefault, Key: "default:" + cl, Detail: fmt.Sprintf("class %q has no default build", cl)})
			continue
		}
		for _, tb := range c.Tables[def] {
			if !have[tb] {
				out = append(out, Violation{Build: def, Class: cl, Rule: RuleDefault, Key: "default-table:" + tb, Detail: fmt.Sprintf("default build %q of %q has no plan table %q", def, cl, tb)})
			}
		}
		if len(c.Tables[def]) == 0 {
			out = append(out, Violation{Build: def, Class: cl, Rule: RuleDefault, Key: "default-empty", Detail: fmt.Sprintf("default build %q of %q has no plan table", def, cl)})
		}
	}
	return out
}
