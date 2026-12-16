package plandata

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// GroupCommunity marks the builds that are skill orders of a public bot: listed folded under the vetted plans, each order
// by name, never preselected.
const GroupCommunity = "community"

// Roles of a skill in SkillWords: the ones a plan card may feature.
const (
	RoleAttack = "attack" // an attack the hero fights with
	RoleSummon = "summon" // minions that fight for the hero
	RoleAura   = "aura"   // an aura kept on
)

// Milestones are the hero levels a plan card says what the hero is doing at.
var Milestones = []int{12, 18, 30}

const maxSkillWords = 80

// SkillWord is the plain on-screen wording of one skill: what a player sees, never the skill's name (skill names belong on
// the road once the hero plays). Attack and summon words are a gerund phrase ("swinging hammers that spiral around it"),
// aura words a noun phrase ("a burning holy aura around it").
type SkillWord struct {
	Role  string `json:"role"`
	Words string `json:"words"`
}

func validateSkillWords(m map[string]SkillWord) error {
	if len(m) == 0 {
		return fmt.Errorf("catalog: no skillWords block")
	}
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		w := m[n]
		if w.Role != RoleAttack && w.Role != RoleSummon && w.Role != RoleAura {
			return fmt.Errorf("catalog: skillWords %q: role %q is not %s, %s or %s", n, w.Role, RoleAttack, RoleSummon, RoleAura)
		}
		if err := textOK("skillWords "+n, w.Words, maxSkillWords); err != nil {
			return fmt.Errorf("catalog: %w", err)
		}
		if rawIDWord.MatchString(w.Words) || strings.Contains(w.Words, "_") {
			return fmt.Errorf("catalog: skillWords %q: words are for players, not table ids", n)
		}
		for _, other := range names {
			if wordIn(w.Words, other) {
				return fmt.Errorf("catalog: skillWords %q: the words name the skill %q; a card says what is seen, not the skill", n, other)
			}
		}
	}
	return nil
}

// wordIn reports whether text contains the phrase as whole words, ignoring case.
func wordIn(text, phrase string) bool {
	re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(phrase) + `\b`)
	return re.MatchString(text)
}

// Milestone is one "You will see" line.
type Milestone struct {
	CLvl int    `json:"clvl"`
	Text string `json:"text"`
}

// Proof is what we know about how the plan does: empty text until a rating comes from a measured scenario.
type Proof struct {
	State string `json:"state"` // "untested" or "measured"
	Text  string `json:"text"`
}

// Facts is the player-facing set of a plan: facts only, no ratings and no promises about results.
type Facts struct {
	ShortName  string      `json:"shortName"`
	Sentence   string      `json:"sentence"`  // what the plan is, in one sentence
	PlaysLike  string      `json:"playsLike"` // what it plays like
	YouWillSee []Milestone `json:"youWillSee"`
	FromLevel  int         `json:"fromLevel"`
	ToLevel    int         `json:"toLevel"`
	// ContinuesTo is the level a later part of the plan reaches (0 when the plan ends at ToLevel).
	ContinuesTo int   `json:"continuesTo,omitempty"`
	Respecs     []int `json:"respecs"` // hero levels at which the table plans a re-spend of its skill points
	Proof       Proof `json:"proof"`
}

// planTable is the part of a plan table the facts read.
type planTable struct {
	Respec *struct {
		AtCLvl int `json:"at_clvl"`
	} `json:"respec"`
	Rows []struct {
		CLvl   int `json:"clvl"`
		Skills []struct {
			Skill  string `json:"skill"`
			Points int    `json:"points"`
		} `json:"skills"`
	} `json:"rows"`
}

var (
	tableMu    sync.Mutex
	tableCache = map[string]*planTable{}
)

// readTable parses a plan table of the embedded set; the tables are immutable, so the result is cached.
func readTable(fsys fs.FS, table string) (*planTable, error) {
	tableMu.Lock()
	defer tableMu.Unlock()
	key := fmt.Sprintf("%p/%s", fsys, table)
	if t := tableCache[key]; t != nil {
		return t, nil
	}
	raw, err := fs.ReadFile(fsys, "build-"+table+".json")
	if err != nil {
		return nil, fmt.Errorf("planfacts: plan table %q: %w", table, err)
	}
	var t planTable
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, fmt.Errorf("planfacts: plan table %q: %w", table, err)
	}
	sort.SliceStable(t.Rows, func(i, j int) bool { return t.Rows[i].CLvl < t.Rows[j].CLvl })
	tableCache[key] = &t
	return &t, nil
}

func (t *planTable) last() int {
	if len(t.Rows) == 0 {
		return 0
	}
	return t.Rows[len(t.Rows)-1].CLvl
}

type spent struct {
	points int
	first  int // clvl of the first point
}

// leader is the skill of a role with the most points through clvl (ties: the one started first, then by name); "" when
// the table has put no point into a skill of that role.
func (t *planTable) leader(words map[string]SkillWord, clvl int, roles ...string) (name string, points int) {
	cum := map[string]*spent{}
	for _, r := range t.Rows {
		if r.CLvl > clvl {
			break
		}
		for _, s := range r.Skills {
			w, ok := words[s.Skill]
			if !ok || !hasRole(roles, w.Role) {
				continue
			}
			c := cum[s.Skill]
			if c == nil {
				c = &spent{first: r.CLvl}
				cum[s.Skill] = c
			}
			c.points += s.Points
		}
	}
	for n, c := range cum {
		if c.points <= 0 {
			continue
		}
		if name == "" || c.points > points || (c.points == points && (c.first < cum[name].first || (c.first == cum[name].first && n < name))) {
			name, points = n, c.points
		}
	}
	return name, points
}

func hasRole(roles []string, r string) bool {
	for _, x := range roles {
		if x == r {
			return true
		}
	}
	return false
}

// ShortName is the plan's name without the class in front ("Sorceress Fire Ball" is "Fire Ball").
func (b *Build) ShortName() string {
	n := strings.TrimSpace(b.Name)
	if len(n) > len(b.Class) && strings.EqualFold(n[:len(b.Class)], b.Class) && (n[len(b.Class)] == ' ' || n[len(b.Class)] == ',') {
		return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(n[len(b.Class):]), ","))
	}
	return n
}

// Facts builds the facts of one plan table of the build (the table a new hero starts on is b.DefaultVariant). The "You
// will see" lines come from the table's own rows and the catalogue's skill words; a class, table or skill without words
// is never guessed at.
func (d *CatalogDoc) Facts(b *Build, table string) (*Facts, error) {
	if _, err := b.Variant(table); err != nil {
		return nil, err
	}
	t, err := readTable(FS, table)
	if err != nil {
		return nil, err
	}
	f := &Facts{ShortName: b.ShortName(), Sentence: b.Identity, PlaysLike: b.PlayStyle, FromLevel: 1, ToLevel: t.last(),
		Respecs: []int{}, Proof: Proof{State: "untested"}}
	if t.Respec != nil && t.Respec.AtCLvl > 0 {
		f.Respecs = append(f.Respecs, t.Respec.AtCLvl)
	}
	for _, v := range b.Variants {
		if v.FromLevel > 0 {
			if vt, err := readTable(FS, v.Table); err == nil && vt.last() > f.ToLevel && vt.last() > f.ContinuesTo {
				f.ContinuesTo = vt.last()
			}
		}
	}
	if p := b.ProofLine(); p != "" {
		f.Proof = Proof{State: "measured", Text: p}
	}
	prevMain, prevAura, prevPts := "", "", 0
	for _, lv := range Milestones {
		if t.last() < lv {
			return nil, fmt.Errorf("planfacts: plan table %q ends at level %d, before %d", table, t.last(), lv)
		}
		main, pts := t.leader(d.SkillWords, lv, RoleAttack, RoleSummon)
		aura, _ := t.leader(d.SkillWords, lv, RoleAura)
		var what string
		switch {
		case main == "":
			what = "plain weapon attacks"
		case main == prevMain && pts > prevPts:
			what = "still " + d.SkillWords[main].Words + ", more points in it"
		case main == prevMain:
			what = "still " + d.SkillWords[main].Words
		case prevMain != "":
			what = "now " + d.SkillWords[main].Words
		default:
			what = d.SkillWords[main].Words
		}
		text := strings.ToUpper(what[:1]) + what[1:] // the card prints the level itself
		if aura != "" {
			with := ", with "
			if prevAura != "" && aura != prevAura {
				with = ", now with "
			}
			text += with + d.SkillWords[aura].Words
		}
		f.YouWillSee = append(f.YouWillSee, Milestone{CLvl: lv, Text: text + "."})
		prevMain, prevAura, prevPts = main, aura, pts
	}
	return f, nil
}

// Vetted lists the builds of a class that we vetted, in catalogue order; Community lists the community builds. Neither
// has a hidden order: the first vetted build is the one a new hero is offered.
func Vetted(bs []*Build) (vetted, community []*Build) {
	for _, b := range bs {
		if b.Group == GroupCommunity {
			community = append(community, b)
		} else {
			vetted = append(vetted, b)
		}
	}
	return vetted, community
}
