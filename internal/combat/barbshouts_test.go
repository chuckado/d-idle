package combat

import (
	"sort"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/leveler"
)

// knownTableGaps lists, per class, the skills the default fresh table does not buy although its combat profile names
// them in a band or a buff group (card barbshouts, skill-usage review 2026-12-04 section 0 point 2). Each entry is a
// known gap owned by a later card; the test fails when an entry stops being a gap, so the list can only shrink.
var knownTableGaps = map[string][]string{
	"amazon":    {"Jab", "Valkyrie"},
	"paladin":   {"Holy Shield"},
	"sorceress": {"Charged Bolt", "Chilling Armor", "Shiver Armor"},
}

// profileSkillNames is every skill a profile's attack bands and buff groups name, minus the plain "Attack".
func profileSkillNames(p *Profile) map[string]bool {
	out := map[string]bool{}
	for _, b := range p.Bands {
		for _, n := range b.Attack {
			if n != "Attack" {
				out[n] = true
			}
		}
	}
	for _, g := range p.Buffs {
		for _, n := range g {
			out[n] = true
		}
	}
	return out
}

// Every class's default table must buy by clvl 30 each skill its own profile's bands and buff groups name (the
// Barbarian shipped Bash and Double Swing only while its profile wanted Frenzy, Shout and Battle Orders, and the
// shouts had to be set up by a memory write). Written over all seven classes, so a gap in another class shows too.
func TestDefaultTableBuysWhatItsProfileNames(t *testing.T) {
	for c := d2.Class(0); c < 7; c++ {
		class := strings.ToLower(c.String())
		name := leveler.SelectBuild(class, 1, nil)
		lb, err := leveler.LoadBuild(name, "")
		if err != nil {
			t.Errorf("%s: table %q: %v", class, name, err)
			continue
		}
		p, err := LookupProfile(c, Build(lb.Combat))
		if err != nil {
			t.Errorf("%s: table %q names combat %q: %v", class, name, lb.Combat, err)
			continue
		}
		bought := map[string]bool{}
		for _, r := range lb.Rows {
			if r.Clvl > 30 {
				break
			}
			for _, s := range r.Skills {
				bought[s.Skill] = true
			}
		}
		var missing []string
		for n := range profileSkillNames(p) {
			if !bought[n] {
				missing = append(missing, n)
			}
		}
		sort.Strings(missing)
		if got, want := strings.Join(missing, ","), strings.Join(knownTableGaps[class], ","); got != want {
			t.Errorf("%s (table %s, profile %s): profile names skills the table never buys: [%s], known gaps [%s]", class, name, p.ProfileID(), got, want)
		}
	}
}

// barbshouts: the default Barbarian marks Battle Orders vital (it ignores the in-fight share and the reserve); a second
// class's default profile is untouched.
func TestBarbarianVitalUpkeep(t *testing.T) {
	p, err := LookupProfile(d2.Barbarian, "barbarian")
	if err != nil {
		t.Fatal(err)
	}
	if u := p.upkeepParams(); len(u.Vital) != 2 || u.Vital[0] != "Battle Orders" || u.Vital[1] != "Shout" { // Shout since barbarianfull
		t.Errorf("barbarian vital %v", u.Vital)
	}
	q, err := LookupProfile(d2.Paladin, "paladin")
	if err != nil {
		t.Fatal(err)
	}
	if u := q.upkeepParams(); len(u.Vital) != 0 {
		t.Errorf("paladin vital %v, want none", u.Vital)
	}
}
