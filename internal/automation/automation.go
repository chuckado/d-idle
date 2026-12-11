// Package automation is the earned-automation framework of ADR 0036: which player choices the bot may make for a hero,
// unlocked by a hero feat (a boss killed on a difficulty) or, once enough heroes of the account have the same feat, for every
// hero of the account. The catalog is data (data/unlocks/automations.json); the account ledger is an append-only file;
// each unlocked automation is a per-hero switch, default On. docs/automation-unlocks.md.
package automation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"

	unlockdata "d2lod-bot/data/unlocks"
	"d2lod-bot/internal/quest"
)

// Feat is what a hero has to have done. Kind boss_killed is the only one so far.
type Feat struct {
	Kind       string `json:"kind"`
	Boss       string `json:"boss"`
	Difficulty int    `json:"difficulty"` // 0 normal, 1 nightmare, 2 hell
}

// Key is the ledger key of the feat.
func (f Feat) Key() string { return fmt.Sprintf("%s:%s:%d", f.Kind, f.Boss, f.Difficulty) }

// Automation is one earned automation.
type Automation struct {
	ID         string             `json:"id"`
	Title      string             `json:"title"`
	Text       string             `json:"text"`
	UnlockText string             `json:"unlock_text"`
	Feat       Feat               `json:"feat"`
	Note       string             `json:"note,omitempty"` // for maintainers: the data comment (a rung flagged TBD)
	Knobs      map[string]float64 `json:"knobs"`          // laid into the hero's tuning while the automation is unlocked and switched on
}

// Catalog is automations.json.
type Catalog struct {
	Schema         string       `json:"schema"`
	Doc            string       `json:"doc"`
	AccountHeroes  int          `json:"account_heroes"`  // N: weighted heroes with the same feat that unlock it for the account
	HardcoreWeight int          `json:"hardcore_weight"` // what a hardcore hero counts toward N (softcore counts 1); absent means 2
	Automations    []Automation `json:"automations"`
}

// DefaultHardcoreWeight is used when the catalog omits hardcore_weight (owner decision 2026-12-09: hardcore counts double).
const DefaultHardcoreWeight = 2

// Schema is the catalog schema string.
const Schema = "unlock.automations/1"

// Shipped is the embedded catalog.
func Shipped() (Catalog, error) { return Parse(unlockdata.AutomationsJSON) }

// Parse reads and validates a catalog strictly.
func Parse(b []byte) (Catalog, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var c Catalog
	if err := dec.Decode(&c); err != nil {
		return c, fmt.Errorf("automation: catalog: %w", err)
	}
	if c.Schema != Schema {
		return c, fmt.Errorf("automation: catalog schema %q, want %q", c.Schema, Schema)
	}
	if c.AccountHeroes < 1 {
		return c, fmt.Errorf("automation: account_heroes %d, want at least 1", c.AccountHeroes)
	}
	if c.HardcoreWeight == 0 {
		c.HardcoreWeight = DefaultHardcoreWeight
	}
	if c.HardcoreWeight < 1 {
		return c, fmt.Errorf("automation: hardcore_weight %d, want at least 1", c.HardcoreWeight)
	}
	if len(c.Automations) == 0 {
		return c, fmt.Errorf("automation: catalog lists no automation")
	}
	seen := map[string]bool{}
	for _, a := range c.Automations {
		switch {
		case a.ID == "" || a.Title == "" || a.UnlockText == "":
			return c, fmt.Errorf("automation: an entry lacks id, title or unlock_text: %+v", a)
		case seen[a.ID]:
			return c, fmt.Errorf("automation: duplicate id %q", a.ID)
		case len(a.Knobs) == 0:
			return c, fmt.Errorf("automation: %q turns on no knob", a.ID)
		case a.Feat.Kind != "boss_killed" || quest.BossQuest(a.Feat.Boss) == "" || a.Feat.Difficulty < 0 || a.Feat.Difficulty > 2:
			return c, fmt.Errorf("automation: %q has an unsupported feat %+v", a.ID, a.Feat)
		}
		seen[a.ID] = true
	}
	return c, nil
}

// Find returns the automation with id.
func (c Catalog) Find(id string) (Automation, bool) {
	for _, a := range c.Automations {
		if a.ID == id {
			return a, true
		}
	}
	return Automation{}, false
}

// Feats lists the distinct feats of the catalog, sorted by key.
func (c Catalog) Feats() []Feat {
	m := map[string]Feat{}
	for _, a := range c.Automations {
		m[a.Feat.Key()] = a.Feat
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]Feat, len(keys))
	for i, k := range keys {
		out[i] = m[k]
	}
	return out
}

// AllKnobs is every knob any automation lays, with the value it has when unlocked.
func (c Catalog) AllKnobs() map[string]float64 {
	m := map[string]float64{}
	for _, a := range c.Automations {
		for k, v := range a.Knobs {
			m[k] = v
		}
	}
	return m
}
