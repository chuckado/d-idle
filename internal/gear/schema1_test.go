package gear

import (
	"os"
	"path/filepath"
	"testing"
)

// A cache with a given schema holding the skills of a made-up Barbarian (ids as skills.txt, V decomp80).
func writeCache(t *testing.T, schema string, itypeb bool) string {
	t.Helper()
	dir := t.TempDir()
	b := ""
	if itypeb {
		b = `,"itypeb":["mele"]`
	}
	gear := `{"types":{"mele":{},"axe":{"equiv":["mele"]},"shld":{}},"bases":{"hax":{"type":"axe"},"buc":{"type":"shld"}},` +
		`"skills":{"Frenzy":{"class":"bar","id":147,"itypea":["mele"]` + b + `},"Double Swing":{"class":"bar","id":133,"itypea":["mele"]` + b + `},` +
		`"Bash":{"class":"bar","id":126,"itypea":["mele"]}},"classes":{}}`
	for f, c := range map[string]string{"gear.json": gear, "armor.json": `{"armor":{}}`, "stamp.json": `{"schema":` + schema + `}`} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func loadFake(t *testing.T, dir string) {
	t.Helper()
	once.Do(func() {})
	oldTab, oldErr, oldArmor := tab, loadErr, armorTab
	t.Cleanup(func() { tab, loadErr, armorTab = oldTab, oldErr, oldArmor })
	tab = table{}
	if err := loadTables("", dir); err != nil {
		t.Fatal(err)
	}
	loadErr = nil
}

func TestSchema1CacheKeepsTheDualWieldGate(t *testing.T) {
	loadFake(t, writeCache(t, "1", false))
	for _, sk := range []string{"Frenzy", "Double Swing"} {
		if ok, _ := SkillUsable(sk, Equipped{Weapon: "hax", Offhand: "buc"}); ok {
			t.Errorf("%s with a shield passed on a schema-1 cache", sk)
		}
		if ok, _ := SkillUsable(sk, Equipped{Weapon: "hax", Offhand: "hax"}); !ok {
			t.Errorf("%s with two axes refused", sk)
		}
	}
	if ok, _ := SkillUsable("Bash", Equipped{Weapon: "hax", Offhand: "buc"}); !ok {
		t.Error("Bash is not a pair skill")
	}
}

func TestSchema2CacheUsesItypeB(t *testing.T) {
	loadFake(t, writeCache(t, "2", true))
	if ok, _ := SkillUsable("Frenzy", Equipped{Weapon: "hax", Offhand: "buc"}); ok {
		t.Error("schema 2: shield passed")
	}
	// schema 2 without itypeb is the table's truth: no fallback is layered on it
	loadFake(t, writeCache(t, "2", false))
	if ok, _ := SkillUsable("Frenzy", Equipped{Weapon: "hax", Offhand: "buc"}); !ok {
		t.Error("schema 2 must not use the fallback")
	}
}
