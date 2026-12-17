package combat

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
)

//go:embed bandhealth.json
var bandHealthJSON []byte

// BandRow is one life-line row. A zero line keeps the combat.* knob it names, so a row only states what differs.
type BandRow struct {
	Name           string `json:"name"`
	MinLevel       int    `json:"minLevel"`
	MaxLevel       int    `json:"maxLevel"`
	Difficulty     string `json:"difficulty"` // normal, nightmare, hell or any
	DrinkLifePct   int    `json:"drinkLifePct"`
	DrinkRejuvPct  int    `json:"drinkRejuvPct"`
	ChickenPct     int    `json:"chickenPct"`
	ChickenHellPct int    `json:"chickenHellPct"`
	PortalEarlyPct int    `json:"portalEarlyPct"`
}

// BandTable is a validated set of rows.
type BandTable struct{ rows []BandRow }

var bandDiffs = map[string]d2.Difficulty{"normal": d2.Normal, "nightmare": d2.Nightmare, "hell": d2.Hell}

// ParseBandTable validates the JSON: a known difficulty, a sane level range, percents 0..100, no two rows of the same
// difficulty with overlapping levels, and a default row ("any", levels 1..99) so every lookup is covered.
func ParseBandTable(b []byte) (*BandTable, error) {
	var f struct {
		Rows []BandRow `json:"rows"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("bandhealth: %w", err)
	}
	hasDefault := false
	for i, r := range f.Rows {
		if _, ok := bandDiffs[r.Difficulty]; !ok && r.Difficulty != "any" {
			return nil, fmt.Errorf("bandhealth: row %q: unknown difficulty %q", r.Name, r.Difficulty)
		}
		if r.MinLevel < 1 || r.MaxLevel > 99 || r.MinLevel > r.MaxLevel {
			return nil, fmt.Errorf("bandhealth: row %q: bad level range %d..%d", r.Name, r.MinLevel, r.MaxLevel)
		}
		for _, p := range []int{r.DrinkLifePct, r.DrinkRejuvPct, r.ChickenPct, r.ChickenHellPct, r.PortalEarlyPct} {
			if p < 0 || p > 100 {
				return nil, fmt.Errorf("bandhealth: row %q: percent %d out of 0..100", r.Name, p)
			}
		}
		for _, o := range f.Rows[:i] {
			if o.Difficulty == r.Difficulty && o.MinLevel <= r.MaxLevel && r.MinLevel <= o.MaxLevel {
				return nil, fmt.Errorf("bandhealth: rows %q and %q overlap", o.Name, r.Name)
			}
		}
		if r.Difficulty == "any" && r.MinLevel == 1 && r.MaxLevel == 99 {
			hasDefault = true
		}
	}
	if !hasDefault {
		return nil, fmt.Errorf("bandhealth: no default row (difficulty any, levels 1..99)")
	}
	return &BandTable{rows: f.Rows}, nil
}

// Lookup returns the row for a character level and difficulty: the row naming the difficulty, else the "any" row.
// A level outside 1..99 or a difficulty that is not Normal, Nightmare or Hell is an error naming it.
func (t *BandTable) Lookup(clvl int, diff d2.Difficulty) (BandRow, error) {
	if clvl < 1 || clvl > 99 {
		return BandRow{}, fmt.Errorf("bandhealth: unknown clvl %d", clvl)
	}
	name := ""
	for k, v := range bandDiffs {
		if v == diff {
			name = k
		}
	}
	if name == "" {
		return BandRow{}, fmt.Errorf("bandhealth: unknown difficulty %d", int(diff))
	}
	var any *BandRow
	for i, r := range t.rows {
		if clvl < r.MinLevel || clvl > r.MaxLevel {
			continue
		}
		switch r.Difficulty {
		case name:
			return r, nil
		case "any":
			any = &t.rows[i]
		}
	}
	if any == nil {
		return BandRow{}, fmt.Errorf("bandhealth: no row for clvl %d", clvl)
	}
	return *any, nil
}

// Apply returns tune with the row's non-zero lines in place of the knobs.
func (r BandRow) Apply(t env.CombatTuning) env.CombatTuning {
	set := func(dst *int, v int) {
		if v > 0 {
			*dst = v
		}
	}
	set(&t.DrinkLifePct, r.DrinkLifePct)
	set(&t.DrinkRejuvPct, r.DrinkRejuvPct)
	set(&t.ChickenPct, r.ChickenPct)
	set(&t.ChickenHellPct, r.ChickenHellPct)
	set(&t.PortalEarlyPct, r.PortalEarlyPct)
	return t
}

// BandedTuning is the one call the fighter makes (not wired yet, see the card): the tuning for this level and difficulty.
func BandedTuning(t env.CombatTuning, clvl int, diff d2.Difficulty) (env.CombatTuning, error) {
	r, err := bandHealth.Lookup(clvl, diff)
	if err != nil {
		return t, err
	}
	return r.Apply(t), nil
}

var bandHealth = func() *BandTable {
	t, err := ParseBandTable(bandHealthJSON)
	if err != nil {
		panic("combat: " + err.Error())
	}
	return t
}()
