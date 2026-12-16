package main

import (
	"strings"
	"testing"

	"d2lod-bot/internal/data"
	"d2lod-bot/internal/skilltree"
)

func tabDB(classes ...*data.CharClass) *data.DB {
	return &data.DB{
		Classes: classes,
		Skills: []*data.Skill{
			{ID: 36, Key: "Fire Bolt", Name: "Fire Bolt", Class: "sor", Page: 1, Row: 1, Column: 2, MaxLevel: 20},
			{ID: 97, Key: "Sacrifice", Name: "Sacrifice", Class: "pal", Page: 1, Row: 1, Column: 1, MaxLevel: 20},
			{ID: 98, Key: "Smite", Name: "Smite", Class: "pal", Page: 2, Row: 1, Column: 1, MaxLevel: 20},
		},
	}
}

// tabText stands in for the string table, which a test cannot fill (data.DB.strs is private).
func tabText(k string) string {
	return map[string]string{"tabsor": "+%d to Fire Skills", "tabpal": "+%d to Summoning Skills"}[k]
}

func TestSkillsWireTabNames(t *testing.T) {
	db := tabDB(
		&data.CharClass{Name: "Sorceress", Code: "sor", StrSkillTab: [3]string{"tabsor", "", ""}},
		&data.CharClass{Name: "Paladin", Code: "pal", StrSkillTab: [3]string{"tabpal", "tabpal", ""}},
	)
	if a, err := skillsAPIChecked(db, nil); err != nil || a == nil {
		t.Fatalf("construct: %v %v", a, err)
	}
	tb := skillsSource{db: db}.tables()
	tb.Text = tabText
	sor := skilltree.Build(tb, skilltree.Hero{ClassCode: "sor", ClassName: "Sorceress"}, nil)
	if len(sor.Trees) != 1 || sor.Trees[0].Name != "Fire Skills" {
		t.Errorf("sorceress trees: %+v", sor.Trees)
	}
	pal := skilltree.Build(tb, skilltree.Hero{ClassCode: "pal", ClassName: "Paladin"}, nil)
	if len(pal.Trees) != 2 || pal.Trees[0].Name != "" || pal.Trees[1].Name != "Summoning Skills" {
		t.Errorf("paladin page 1 must be withheld: %+v", pal.Trees)
	}
}

func TestSkillsWireUnknownClassFails(t *testing.T) {
	db := tabDB(&data.CharClass{Name: "Sorceress", Code: "sor"})
	a, err := skillsAPIChecked(db, nil)
	if err == nil || a != nil || !strings.Contains(err.Error(), "pal") {
		t.Fatalf("want loud error naming pal, got %v %v", a, err)
	}
}
