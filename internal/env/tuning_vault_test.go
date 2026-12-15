package env

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

// lootKeys returns the first argument of every lootK call in one source file.
func lootKeys(t *testing.T, file string) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	ast.Inspect(f, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok || len(c.Args) == 0 {
			return true
		}
		if id, ok := c.Fun.(*ast.Ident); !ok || id.Name != "lootK" {
			return true
		}
		if lit, ok := c.Args[0].(*ast.BasicLit); ok {
			if s, err := strconv.Unquote(lit.Value); err == nil {
				keys = append(keys, s)
			}
		}
		return true
	})
	return keys
}

// The vault knobs are registered in tuning_vault.go and nowhere else (area
// bot/vault): a vault card does not edit the loot knob file. Their place in
// Knobs() is unchanged: first in the loot group, in the same order.
func TestVaultKnobsLiveInTheirOwnFile(t *testing.T) {
	for _, k := range lootKeys(t, "tuning_loot.go") {
		if strings.HasPrefix(k, "vault") {
			t.Errorf("tuning_loot.go registers loot.%s: vault knobs belong in tuning_vault.go", k)
		}
	}
	own := lootKeys(t, "tuning_vault.go")
	if len(own) == 0 {
		t.Fatal("tuning_vault.go registers no knob")
	}
	for _, k := range own {
		if !strings.HasPrefix(k, "vault") {
			t.Errorf("tuning_vault.go registers loot.%s: only vault knobs belong there", k)
		}
	}
	var loot []string
	for _, k := range Knobs() {
		if strings.HasPrefix(k.Key, "loot.") {
			loot = append(loot, strings.TrimPrefix(k.Key, "loot."))
		}
	}
	if len(loot) < len(own) {
		t.Fatalf("Knobs() has %d loot knobs, tuning_vault.go registers %d", len(loot), len(own))
	}
	for i, k := range own {
		if loot[i] != k {
			t.Errorf("loot knob %d is loot.%s, want loot.%s (the vault knobs come first, in file order)", i, loot[i], k)
		}
	}
	for _, k := range loot[len(own):] {
		if strings.HasPrefix(k, "vault") {
			t.Errorf("loot.%s is registered outside tuning_vault.go", k)
		}
	}
}
