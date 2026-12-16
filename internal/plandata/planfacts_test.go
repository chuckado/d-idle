package plandata

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// combatKinds reads the combat package's skill view (generated) so the catalogue's skill words cover every attack a table
// can lead with; plandata cannot import combat.
func combatKinds(t *testing.T) map[string]string {
	t.Helper()
	raw, err := os.ReadFile("../combat/classdata/skills.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct{ Skills []struct{ Name, Kind string } }
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	for _, s := range v.Skills {
		m[s.Name] = s.Kind
	}
	return m
}

// Every plan table of every build has the three lines, in the milestone order, and no line leaks a table id, an
// underscore or a skill name.
func TestEveryPlanHasThreeCleanLines(t *testing.T) {
	d, err := Catalog()
	if err != nil {
		t.Fatal(err)
	}
	ids := regexp.MustCompile(`(?i)[a-z]+[-_][a-z0-9_-]*\d|normal30|endgame90|\bsme\b|_`)
	seen := map[string]bool{}
	for i := range d.Builds {
		b := &d.Builds[i]
		for _, v := range b.Variants {
			f, err := d.Facts(b, v.Table)
			if err != nil {
				t.Errorf("%s/%s: %v", b.ID, v.Table, err)
				continue
			}
			if len(f.YouWillSee) != len(Milestones) {
				t.Fatalf("%s/%s: %d lines", b.ID, v.Table, len(f.YouWillSee))
			}
			for k, m := range f.YouWillSee {
				if m.CLvl != Milestones[k] || strings.TrimSpace(m.Text) == "" || strings.Contains(m.Text, "level ") || !strings.HasSuffix(m.Text, ".") || len(m.Text) > 130 {
					t.Errorf("%s/%s: line %d %+v", b.ID, v.Table, k, m)
				}
				if ids.MatchString(m.Text) || strings.Contains(m.Text, v.Table) || strings.Contains(m.Text, b.ID) {
					t.Errorf("%s/%s: a raw id leaks into %q", b.ID, v.Table, m.Text)
				}
				for n := range d.SkillWords {
					if wordIn(m.Text, n) {
						t.Errorf("%s/%s: skill name %q in %q", b.ID, v.Table, n, m.Text)
					}
				}
				seen[m.Text] = true
			}
			if f.ToLevel < 30 || f.FromLevel != 1 {
				t.Errorf("%s/%s: levels %d to %d", b.ID, v.Table, f.FromLevel, f.ToLevel)
			}
		}
		if strings.TrimSpace(b.PlayStyle) == "" {
			t.Errorf("%s: no playStyle", b.ID)
		}
		if f, _ := d.Facts(b, b.DefaultVariant); f == nil || f.ShortName == "" || strings.HasPrefix(strings.ToLower(f.ShortName), b.Class) || f.Sentence == "" {
			t.Errorf("%s: facts %+v", b.ID, f)
		}
	}
	if len(seen) < 40 {
		t.Errorf("only %d distinct lines over the whole catalogue: the lines do not tell plans apart", len(seen))
	}
}

// The style words differ from plan to plan (review problem 3), and the community group is the only one that shares one.
func TestPlayStylesAreDistinct(t *testing.T) {
	d, _ := Catalog()
	by := map[string]string{}
	for _, b := range d.Builds {
		if b.Group == GroupCommunity {
			continue
		}
		if prev := by[b.PlayStyle]; prev != "" {
			t.Errorf("%s and %s share the style %q", prev, b.ID, b.PlayStyle)
		}
		by[b.PlayStyle] = b.ID
	}
}

// Skill words cover every attack, summon and aura that leads a table at a milestone: a missing word would silently
// show the next skill instead.
func TestSkillWordsCoverLeadingSkills(t *testing.T) {
	d, _ := Catalog()
	kinds := combatKinds(t)
	role := map[string]string{"melee": RoleAttack, "bolt": RoleAttack, "ground": RoleAttack, "self": RoleAttack, "summon": RoleSummon, "aura": RoleAura}
	for n, w := range d.SkillWords {
		if k, ok := kinds[n]; ok && role[k] != "" && role[k] != w.Role {
			t.Errorf("skill %q: words say %s, the combat table says %s", n, w.Role, k)
		}
	}
	for _, b := range d.Builds {
		for _, v := range b.Variants {
			tb, err := readTable(FS, v.Table)
			if err != nil {
				t.Fatal(err)
			}
			for _, lv := range Milestones {
				cum := map[string]int{}
				for _, r := range tb.Rows {
					if r.CLvl > lv {
						break
					}
					for _, s := range r.Skills {
						cum[s.Skill] += s.Points
					}
				}
				for _, want := range []string{RoleAttack + RoleSummon, RoleAura} {
					best, bp := "", 0
					for n, p := range cum {
						r := role[kinds[n]]
						if r == "" || (want == RoleAura) != (r == RoleAura) {
							continue
						}
						if p > bp || (p == bp && n < best) {
							best, bp = n, p
						}
					}
					if best != "" {
						if _, ok := d.SkillWords[best]; !ok {
							t.Errorf("%s/%s at %d: %q leads and has no entry in skillWords", b.ID, v.Table, lv, best)
						}
					}
				}
			}
		}
	}
}

func TestFactsForThreeClasses(t *testing.T) {
	d, _ := Catalog()
	for class, short := range map[string]string{"paladin": "Hammerdin", "sorceress": "Fire Ball", "necromancer": "Summoner"} {
		bs, err := d.ForClass(class)
		if err != nil {
			t.Fatal(err)
		}
		vetted, community := Vetted(bs)
		if len(vetted) == 0 || len(community) == 0 {
			t.Fatalf("%s: %d vetted, %d community", class, len(vetted), len(community))
		}
		found := false
		for _, b := range vetted {
			found = found || b.ShortName() == short
			f, err := d.Facts(b, b.DefaultVariant)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%s: %s | %s | %v", class, f.ShortName, f.PlaysLike, f.YouWillSee)
		}
		if !found {
			t.Errorf("%s: no vetted plan short-named %q", class, short)
		}
	}
	b, _ := d.Build("paladin_hammerdin")
	f, _ := d.Facts(b, b.DefaultVariant)
	if f.ContinuesTo != 90 || f.ToLevel != 30 {
		t.Errorf("hammerdin reaches %d and continues to %d", f.ToLevel, f.ContinuesTo)
	}
	if f.Proof.State != "untested" || f.Proof.Text != "" {
		t.Errorf("proof %+v", f.Proof)
	}
}

func TestFactsRefuseUnknownTable(t *testing.T) {
	d, _ := Catalog()
	b, _ := d.Build("paladin_hammerdin")
	if _, err := d.Facts(b, "sorceress_normal30"); err == nil || !strings.Contains(err.Error(), "sorceress_normal30") {
		t.Errorf("a table of another build must be refused by name: %v", err)
	}
}
