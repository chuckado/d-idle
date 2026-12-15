// Package leveler spends stat and skill points per the plan data, evaluates and equips gear, and holds the
// point and gear rules the bot's loop calls. Everything that decides is pure and tested offline; everything that
// clicks goes through env.Env.In and proves its effect by re-reading memory (docs/leveler.md).
package leveler

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/gear"
	"d2lod-bot/internal/plandata"
)

// Attribute indexes in the order the character panel lists them.
const (
	Str = iota
	Dex
	Vit
	Ene
	numAttr
)

var attrNames = [numAttr]string{"strength", "dexterity", "vitality", "energy"}

// Row is one level of a build table: points spent when reaching clvl.
type Row struct {
	Clvl   int
	Attr   [numAttr]int
	Skills []SkillPts
}

// SkillPts is "Points" points into the skill named as in skills.txt. Quest names the quest whose bonus point pays for
// them (data/quest-points.json ids, e.g. den_of_evil): such points are bought only once the character holds more points
// than its levels grant, so a quest not done yet never shifts the later rows (Plan).
type SkillPts struct {
	Skill  string
	Points int
	Quest  string
}

// Build is a per-level allocation table (build-*.json).
type Build struct {
	Name string
	Rows []Row
	// Respec is the data's respec trigger level (0 = none). Not implemented: docs/leveler.md "Respec".
	Respec int
	// RespecPool is the data's post-respec allocation (documentation for a future respec flow; the planner ignores it).
	RespecPool []SkillPts
	// RespecSteps are the free-respec steps the data can act on (at most one per difficulty): only a step with a `to`
	// table. A documented pool without `to` stays in Respec/RespecPool and never acts (docs/design/respec-2026-11-30.md).
	RespecSteps []RespecStep
	// Class is the class this table is for ("sorceress" when the file says nothing, which keeps the old files valid).
	Class string
	// Hotkeys is the build's hotkey plan for the combat agent; the leveler never presses it.
	Hotkeys []Hotkey
	// Combat names the combat line the table is made for ("lightning"; "" = the class default). Data, so a new table
	// selects its combat profile without a Go change (BUILDV3).
	Combat string
	// Ammo is the ammunition path of the table's weapon line ("bow": arrows in a quiver, "javelin": a thrown stack,
	// "" for none). Data, so a new launcher or thrown table gets its town restock without a Go change.
	Ammo string
	// LadderOnly names runewords the table's gear and stat targets assume that cannot be made offline (ladder-only in
	// 1.14d, docs/points.md). They are tagged, not removed: the table is data the player may follow with other gear.
	LadderOnly []string
	// Unproven marks a table nobody has measured in a real run (data key "unproven"): the build picker lists it as
	// experimental and asks for the extra confirmation, whatever its skills' capability tiers say.
	Unproven bool
}

// Hotkey is one entry of a build's hotkey plan: bind Skill to Key on Hand ("left" or "right") from clvl FromClvl
// (until UntilClvl when set).
type Hotkey struct {
	Key       string `json:"key"`
	Skill     string `json:"skill"`
	Hand      string `json:"hand"`
	FromClvl  int    `json:"from_clvl,omitempty"`
	UntilClvl int    `json:"until_clvl,omitempty"`
}

type rawBuild struct {
	Build      string   `json:"build"`
	Class      string   `json:"class"`
	Combat     string   `json:"combat"`
	Ammo       string   `json:"ammo"`
	Hotkeys    []Hotkey `json:"hotkeys"`
	LadderOnly []string `json:"ladder_only"`
	Unproven   bool     `json:"unproven"`
	Rows       []struct {
		Clvl      int `json:"clvl"`
		Strength  int `json:"strength"`
		Dexterity int `json:"dexterity"`
		Vitality  int `json:"vitality"`
		Energy    int `json:"energy"`
		Skills    []struct {
			Skill  string `json:"skill"`
			Points int    `json:"points"`
			Quest  string `json:"quest"`
		} `json:"skills"`
	} `json:"rows"`
	Respec      *rawRespec  `json:"respec"`
	RespecSteps []rawRespec `json:"respec_steps"`
}

// rawRespec is the respec object of a build file: the old shape (at_clvl, respend_pool, enabled) plus the free-respec
// keys of the design (difficulty, to, stats, why). Stats are points above the class base, in the order of the rows.
type rawRespec struct {
	Enabled    *bool  `json:"enabled"`
	Difficulty string `json:"difficulty"`
	AtClvl     int    `json:"at_clvl"`
	To         string `json:"to"`
	Pool       []struct {
		Skill  string `json:"skill"`
		Points int    `json:"points"`
	} `json:"respend_pool"`
	Stats struct {
		Strength  int `json:"strength"`
		Dexterity int `json:"dexterity"`
		Vitality  int `json:"vitality"`
		Energy    int `json:"energy"`
	} `json:"stats"`
	Why string `json:"why"`
	// Refund is what the reset gives back: "both" (default, the game's Akara reset), "skills" or "stats" (the d.idle fork's split, NOT game behaviour, only through the `debug respec` verb).
	Refund string `json:"refund"`
	// WhenOwned: items that must be owned (>= min) as well as at_clvl (respecwhen.go).
	WhenOwned []rawGearNeed `json:"when_owned"`
}

// ParseBuild decodes a build-*.json file.
func ParseBuild(b []byte) (*Build, error) {
	var rb rawBuild
	if err := json.Unmarshal(b, &rb); err != nil {
		return nil, err
	}
	out := &Build{Name: rb.Build, Class: strings.ToLower(rb.Class), Hotkeys: rb.Hotkeys, Combat: rb.Combat, Ammo: rb.Ammo, LadderOnly: rb.LadderOnly, Unproven: rb.Unproven}
	if !ammoPaths[rb.Ammo] {
		return nil, fmt.Errorf("build %s: unknown ammo path %q", rb.Build, rb.Ammo)
	}
	if out.Class == "" {
		out.Class = "sorceress"
	}
	if err := parseRespec(&rb, out); err != nil {
		return nil, err
	}
	last := 0
	for _, r := range rb.Rows {
		if r.Clvl <= last {
			return nil, fmt.Errorf("build %s: rows not ascending at clvl %d", rb.Build, r.Clvl)
		}
		last = r.Clvl
		row := Row{Clvl: r.Clvl, Attr: [numAttr]int{r.Strength, r.Dexterity, r.Vitality, r.Energy}}
		for _, s := range r.Skills {
			if s.Points > 0 {
				row.Skills = append(row.Skills, SkillPts{Skill: s.Skill, Points: s.Points, Quest: s.Quest})
			}
		}
		out.Rows = append(out.Rows, row)
	}
	if len(out.Rows) == 0 {
		return nil, fmt.Errorf("build %s: no rows", rb.Build)
	}
	return out, nil
}

// Build files by selector name.
var buildFiles = map[string]string{
	"primary":  "build-primary-blizzard.json",
	"fallback": "build-fallback-lightning.json",
	// BUILDV2: tables for fresh characters (SelectBuild); the names above stay what existing characters run.
	FallbackV2: "build-fallback-lightning-v2.json",
	// BUILDV3: SME rows (Lightning at 12, Chain Lightning from 19), opt-in by name until a live soak; docs/buildv3.md.
	FallbackV3: "build-fallback-lightning-v3.json",
	PaladinV2:  "build-paladin-normal30-v2.json",
	// Paladin, Normal to clvl 30 (docs/plan/data/build-paladin-normal30.json; sources and tags inside the file).
	"paladin-normal30": "build-paladin-normal30.json",
	// GEARWIRE: Necromancer and Amazon tables from internal/gear (same files, copied to plandata and docs/plan/data).
	"necromancer_leveling_normal30": "build-necromancer_leveling_normal30.json",
	"necromancer_summoner_normal30": "build-necromancer_summoner_normal30.json",
	"amazon_bow_normal30":           "build-amazon_bow_normal30.json",
	"amazon_javelin_normal30":       "build-amazon_javelin_normal30.json",
	"druid_fire_normal30":           "build-druid_fire_normal30.json",
	"assassin_fireblast_normal30":   "build-assassin_fireblast_normal30.json",
	"barbarian_melee_normal30":      "build-barbarian_melee_normal30.json",
	// ENDBUILD: clvl 2..90 tables (docs/builds-endgame.md), opt-in by name or by the "endgame" alias; never a default.
	"sorceress_blizzard_endgame90":     "build-sorceress_blizzard_endgame90.json",
	"paladin_hammerdin_endgame90":      "build-paladin_hammerdin_endgame90.json",
	"paladin_hammerdin_zeal_endgame90": "build-paladin_hammerdin_zeal_endgame90.json",
	"necromancer_summoner_endgame90":   "build-necromancer_summoner_endgame90.json",
	"amazon_multishot_endgame90":       "build-amazon_multishot_endgame90.json",
	"druid_tornado_endgame90":          "build-druid_tornado_endgame90.json",
	"assassin_sentry_endgame90":        "build-assassin_sentry_endgame90.json",
	"barbarian_warcry_endgame90":       "build-barbarian_warcry_endgame90.json",
}

// tableMeta is the self-description a plandata build table may carry: Selector is its `--build` name, EndgameFor and
// DefaultForClass name a class (audit S4). registerDataTables only fills what the Go maps below leave empty, so
// no existing class changes its default or endgame table.
type tableMeta struct {
	Selector        string `json:"selector"`
	EndgameFor      string `json:"endgame_for"`
	DefaultForClass string `json:"default_for_class"`
}

func init() { registerDataTables(plandata.FS) }

func registerDataTables(fsys fs.FS) {
	ents, _ := fs.ReadDir(fsys, ".")
	for _, e := range ents {
		if !strings.HasPrefix(e.Name(), "build-") || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := fs.ReadFile(fsys, e.Name())
		if err != nil {
			continue
		}
		var m tableMeta
		if json.Unmarshal(raw, &m) != nil || m.Selector == "" {
			continue
		}
		if _, taken := buildFiles[m.Selector]; taken {
			continue
		}
		buildFiles[m.Selector] = e.Name()
		if c := strings.ToLower(m.EndgameFor); c != "" && endgameBuild[c] == "" {
			endgameBuild[c] = m.Selector
		}
		if c := strings.ToLower(m.DefaultForClass); c != "" && defaultBuild[c] == "" && gear.DefaultBuild(c) == "" {
			defaultBuild[c] = m.Selector
		}
	}
}

// ammoPaths are the ammunition paths the town knows (internal/town/ammo.go).
var ammoPaths = map[string]bool{"": true, "bow": true, "javelin": true}

// TableAmmo is the ammunition path a table declares in its data ("ammo" key), "" for none or an unknown table.
func TableAmmo(name string) string {
	bd, err := LoadBuild(name, "")
	if err != nil {
		return ""
	}
	return bd.Ammo
}

// TableCombat is the combat line a table declares in its data ("combat" key), "" for none or an unknown table.
func TableCombat(name string) string {
	bd, err := LoadBuild(name, "")
	if err != nil {
		return ""
	}
	return bd.Combat
}

// EndgameAlias is the build selector ("--build endgame", config levelerBuild) that means "the endgame table of the
// character's class".
const EndgameAlias = "endgame"

// endgameBuild is the clvl 2..90 table per class. The Sorceress table (Blizzard, Ice Bolt line from clvl 2) has no
// respec in its data (V: respec.enabled false in the file), so it is a safe choice for a new character; the Lightning
// "fallback" table stops at clvl 30 and cannot be continued, so it is not the endgame choice. A mid-game switch of an
// existing character is not supported (the lines differ, docs/gear.md "Endgame tables").
var endgameBuild = map[string]string{
	"sorceress":   "sorceress_blizzard_endgame90",
	"paladin":     "paladin_hammerdin_endgame90",
	"necromancer": "necromancer_summoner_endgame90",
	"amazon":      "amazon_multishot_endgame90",
	"druid":       "druid_tornado_endgame90",
	"assassin":    "assassin_sentry_endgame90",
	"barbarian":   "barbarian_warcry_endgame90",
}

// EndgameBuildName returns the endgame table of a class (case-insensitive), "" for an unknown class.
func EndgameBuildName(class string) string { return endgameBuild[strings.ToLower(class)] }

// ResolveBuild turns a configured selector into a table name: "" stays "" (the caller then uses DefaultBuildName, so
// the default selection is unchanged), "endgame" becomes the class's endgame table, anything else passes through.
func ResolveBuild(name, class string) string {
	if name == EndgameAlias {
		return EndgameBuildName(class)
	}
	return name
}

// BUILDV2 table names.
const (
	FallbackV2 = "fallback-lightning-v2"
	FallbackV3 = "fallback-lightning-v3"
	PaladinV2  = "paladin-normal30-v2"
	// SorceressNormal30 is the cold Charged Bolt table, the fresh Sorceress table from sorcready2 (2026-11-10) to
	// 2026-12-04; now an opt-in selected by name (owner decision 2026-12-04, card sorcfireball).
	SorceressNormal30 = "sorceress_normal30"
	// SorceressFireBall is the fresh Sorceress table since 2026-12-04 (owner decision, card sorcfireball; evidence
	// docs/probes/sorceress-atk-arena-2026-12-03.md): Fire Bolt then Fire Ball, profile sorceress/fire.
	SorceressFireBall = "sorceress_normal30_atk"
	// DruidFireV2 buys Arctic Blast and Cyclone Armor at clvl 17 and 18 (owner decision 2026-12-14, card drudefault).
	DruidFireV2 = "druid_fire_normal30-v2"
	// AssassinFireblastV2 buys one Fade point at clvl 18 (card assfade; owner no objection 2026-12-15).
	AssassinFireblastV2 = "assassin_fireblast_normal30-v2"
)

// v2Rows is the last clvl whose rows the BUILDV2 tables changed.
const v2Rows = 15

// freshBuild is the BUILDV2 table of a class that has one; a fresh character gets it, an existing one keeps its table.
var freshBuild = map[string]string{"sorceress": SorceressFireBall, "paladin": PaladinV2, "druid": DruidFireV2, "assassin": AssassinFireblastV2}

// OwnedSkills maps the skills the player owns to their levels by skills.txt name (nil without tables).
func OwnedSkills(db *data.DB, p *d2.Player) map[string]int {
	m := map[string]int{}
	if db == nil || p == nil {
		return m
	}
	for _, s := range p.Skills {
		if sk := db.SkillByID(s.ID); sk != nil {
			m[sk.Key] = s.Level
		}
	}
	return m
}

// SelectBuild is the table of a class when the config names none: the BUILDV2 table for a fresh character (level 1, or
// every owned skill also in the new table), else the class default (DefaultBuildName). A character that already owns a
// skill the new table dropped (Sorceress: Charged Bolt, since the Fire Ball table buys Static Field; Paladin: Holy Fire or Resist Fire) keeps its old table, so a table
// switch never spends points differently from what the character has already bought. The check uses the embedded tables.
func SelectBuild(class string, level int, owned map[string]int) string {
	class = strings.ToLower(class)
	legacy := DefaultBuildName(class)
	v2 := freshBuild[class]
	if v2 == "" || legacy == "" {
		return legacy
	}
	if level <= 1 {
		return v2
	}
	lb, err1 := LoadBuild(legacy, "")
	nb, err2 := LoadBuild(v2, "")
	if err1 != nil || err2 != nil {
		return legacy
	}
	// A skill the new table buys at any level keeps the hero on it: the old check looked at the new table's rows up to
	// clvl v2Rows only, so a Fire Ball Sorceress who bought the table's own clvl 23 Telekinesis moved to the legacy
	// Charged Bolt table at clvl 23 (BUILDDRIFT, TestEveryTableStaysOnItsRows). Only a skill the new table never buys
	// and the legacy rows up to v2Rows do (Charged Bolt, Holy Fire) marks a hero that began on the legacy table.
	inNew := map[string]bool{}
	for _, r := range nb.Rows {
		for _, s := range r.Skills {
			inNew[s.Skill] = true
		}
	}
	for _, r := range lb.Rows {
		if r.Clvl > v2Rows {
			break
		}
		for _, s := range r.Skills {
			if owned[s.Skill] > 0 && !inNew[s.Skill] {
				return legacy
			}
		}
	}
	return v2
}

// defaultBuild is the build a class gets when the config names none. Sorceress stays on "fallback" (unchanged behaviour).
var defaultBuild = map[string]string{
	"sorceress": "fallback",
	"paladin":   "paladin-normal30",
}

// DefaultBuildName returns the default build selector for a class name (case-insensitive); unknown classes get ""
// so the caller fails loudly instead of guessing.
func DefaultBuildName(class string) string {
	class = strings.ToLower(class)
	if n := defaultBuild[class]; n != "" {
		return n
	}
	return gear.DefaultBuild(class)
}

// LoadBuild loads "primary" (Blizzard) or "fallback" (Lightning) from dir, else from the embedded copies.
func LoadBuild(name, dir string) (*Build, error) {
	f, ok := buildFiles[name]
	if !ok {
		return nil, fmt.Errorf("leveler: unknown build %q (primary, fallback, paladin-normal30, or a name from gear.Builds)", name)
	}
	var b []byte
	var err error
	if dir != "" {
		if b, err = os.ReadFile(filepath.Join(dir, f)); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	if b == nil {
		if b, err = fs.ReadFile(plandata.FS, f); err != nil {
			return nil, err
		}
	}
	// A table names its class and its combat profile itself (review 8 B3, C12): no key, no table. Without the check a
	// table without "class" was a Sorceress table and one without "combat" fought with whatever the class default was.
	var keys struct{ Class, Combat string }
	if err := json.Unmarshal(b, &keys); err != nil {
		return nil, fmt.Errorf("leveler: build %q (%s): %w", name, f, err)
	}
	if keys.Class == "" || keys.Combat == "" {
		return nil, fmt.Errorf("leveler: build %q (%s) needs a \"class\" and a \"combat\" key (class %q, combat %q)", name, f, keys.Class, keys.Combat)
	}
	bd, err := ParseBuild(b)
	if err != nil {
		return nil, err
	}
	if name == "fallback" && bd.Class == "sorceress" {
		withEnergy(bd, sorcEnergyPerRow)
	}
	return bd, nil
}

// sorcEnergyPerRow: the Lightning table had 0 energy in every row, so a clvl 12 Sorceress had 60 mana and rested 30-40 s
// per pack (V, docs/leveler.md "Why Booti stayed at clvl 12"). Two of the five points of every vitality row go to
// energy (U whether 2 is the best split; 2 energy = +4 mana per level). The data file lives in plandata (not ours),
// so the shift is applied at load time.
const sorcEnergyPerRow = 2

// withEnergy moves n points per row from vitality to energy in rows that put more than n into vitality, so the
// strength rows and the total points per level stay as the table has them.
func withEnergy(b *Build, n int) {
	for i := range b.Rows {
		r := &b.Rows[i]
		if r.Attr[Vit] > n {
			r.Attr[Vit] -= n
			r.Attr[Ene] += n
		}
	}
}
