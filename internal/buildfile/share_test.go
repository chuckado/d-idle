package buildfile

import (
	"reflect"
	"testing"

	"d2lod-bot/internal/buildlint"
	"d2lod-bot/internal/leveler"
)

// Property over the shipped tables: export -> JSON -> parse is the identity on the file, and export -> import -> export
// is a fixed point (same goals, same stat goals, same quest points), so a shared file loses nothing on the way through
// a plan table.
// capBanked are the reordered tables that bank a point on purpose (game.exe cap, decomp71 V). ExportPlan derives goals
// from the rows and cannot say "bought later than the goal order", so export -> import -> export differs for them even
// though Expand is cap-aware (their goal files, where one exists, match the table: the druid and necromancer tests).
var capBanked = map[string]bool{
	"paladin_hammerdin_endgame90": true, "sorceress_normal30_atk": true,
	"amazon_javelin_normal30": true, "amazon_multishot_endgame90": true, "assassin_fireblast_normal30": true, "assassin_fireblast_normal30-v2": true,
	"assassin_sentry_endgame90": true, "druid_fire_guide": true, "druid_tornado_endgame90": true,
	"necromancer_poison_nova_sme": true,
}

// capDeferred is capBanked plus every table the lint still finds above the cap (rule B8): Expand defers such a point,
// so they cannot round-trip until their own reorder card lands. The second part shrinks by itself as tables are fixed.
func capDeferred(t *testing.T) map[string]bool {
	t.Helper()
	vs, err := buildlint.Run()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for k := range capBanked {
		out[k] = true
	}
	for _, v := range vs {
		if v.Rule == buildlint.RuleCap {
			out[v.Build] = true
		}
	}
	return out
}

func TestExportImportIdentity(t *testing.T) {
	deferred := capDeferred(t)
	for _, name := range PlanNames() {
		if deferred[name] {
			continue
		}
		rules := looseRulesFor(t, name)
		b1, _, err := ExportPlan(name, rules)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := Marshal(b1)
		if err != nil {
			t.Fatal(err)
		}
		back, probs, err := ReadShared(raw, rules)
		if err != nil || len(probs) > 0 {
			t.Fatalf("%s: shared file: %v %v", name, err, probs)
		}
		if !reflect.DeepEqual(b1, back) {
			t.Errorf("%s: parse(marshal(file)) != file", name)
		}
		tab, err := ImportPlan(b1, rules)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		lb, err := leveler.ParseBuild(tab)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		b2, _ := FromRows(lb.Rows, lb.Class, rules)
		if !reflect.DeepEqual(b1.Skills, b2.Skills) || !reflect.DeepEqual(b1.Stats, b2.Stats) || !reflect.DeepEqual(b1.Quest, b2.Quest) {
			t.Errorf("%s: export(import(export(table))) differs from export(table)", name)
		}
	}
}

func looseRulesFor(t *testing.T, name string) Rules {
	t.Helper()
	b, _, err := ExportPlan(name, looseRules{})
	if err != nil {
		t.Fatal(err)
	}
	return looseRules{b.Class}
}

// Two classes, one list each, through the importer and the validator; wrong-class and bad lists are reported.
func TestImportKolbotBuildTwoClasses(t *testing.T) {
	pal, probs, err := ImportKolbotBuild("hammerdin-list", "pal",
		[]byte(`[["Holy Bolt",1],["Blessed Hammer",20,true],["Concentration",20]]`),
		[]byte(`[["strength",60],["dexterity",70],["vitality","all"]]`), fixtureRules{})
	if err != nil || len(probs) > 0 || pal.Class != "paladin" || pal.Source != "kolbot-list" {
		t.Fatalf("paladin: %v %v %+v", err, probs, pal)
	}
	sor, probs, err := ImportKolbotBuild("fire-list", "sorceress",
		[]byte(`[["Fire Bolt",5],["Fire Ball",20],["Fire Bolt",20,false]]`), nil, fixtureRules{})
	if err != nil || len(probs) > 0 || sor.Class != "sorceress" {
		t.Fatalf("sorceress: %v %v", err, probs)
	}
	for _, b := range []*Build{pal, sor} {
		if _, err := ImportPlan(b, fixtureRules{}); err != nil {
			t.Errorf("%s: %v", b.Name, err)
		}
	}
	// A Sorceress skill in a Paladin list is a problem, not a silent drop.
	_, probs, err = ImportKolbotBuild("x", "paladin", []byte(`[["Fire Ball",20]]`), nil, fixtureRules{})
	if err != nil || !onlyCode(probs, "skill_wrong_class") {
		t.Errorf("wrong class: %v %v", err, probs)
	}
	if _, _, err = ImportKolbotBuild("x", "wizard", nil, nil, fixtureRules{}); err == nil {
		t.Error("unknown class accepted")
	}
	if _, _, err = ImportKolbotBuild("x", "pal", []byte(`[["Might"]]`), nil, fixtureRules{}); err == nil {
		t.Error("malformed entry accepted")
	}
	if _, _, err = ImportKolbotBuild("x", "pal", []byte(`[[36,20]]`), nil, fixtureRules{}); err == nil {
		t.Error("numeric skill id accepted")
	}
}
