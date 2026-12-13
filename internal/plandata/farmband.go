package plandata

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Band is one row of the level banded farm schedule (farmband.json, docs/research/farm-schedule-2026-12-05.md).
type Band struct {
	ID       string   `json:"id"`
	Areas    []int    `json:"areas"`
	MinLevel int      `json:"minLevel"`
	MaxLevel int      `json:"maxLevel"`
	KitLevel int      `json:"kitLevel,omitempty"` // below this clvl only with a full kit
	LowGold  bool     `json:"lowGold,omitempty"`  // a gold errand: only while gold is short
	Needs    []string `json:"needs,omitempty"`    // flags the caller must hold (summoner_done)
	Gates    *Gates   `json:"gates,omitempty"`    // hero stats the band needs; unmet or unknown skips the band
	Fallback bool     `json:"fallback,omitempty"` // gated band that ranks below every step covering its first level: used only when those are excluded
	Tag      string   `json:"tag"`                // V, S or U
	Why      string   `json:"why"`
}

// Gates are the minimum hero stats a band needs (absent means no minimum on that stat). Without Displayed floors a
// zero raw minimum is a real floor; with them it means none. They apply at every clvl of the band's own window. Resists are the raw values the leveler compares.
type Gates struct {
	MinFire      int `json:"minFire,omitempty"`
	MinCold      int `json:"minCold,omitempty"`
	MinLightning int `json:"minLightning,omitempty"`
	MinPoison    int `json:"minPoison,omitempty"`
	MinLife      int `json:"minLife,omitempty"`
	// Displayed floors are in the char panel unit (clamp(raw + difficulty penalty)), so they may be negative
	// (Nightmare -10); HeroStats carries that unit on the d2d backend.
	Displayed *DisplayedFloors `json:"displayed,omitempty"`
}

// DisplayedFloors are minimum displayed resists; all four apply when the object is present.
type DisplayedFloors struct {
	Fire      int `json:"fire"`
	Cold      int `json:"cold"`
	Lightning int `json:"lightning"`
	Poison    int `json:"poison"`
}

func (d *DisplayedFloors) inRange() bool {
	for _, v := range []int{d.Fire, d.Cold, d.Lightning, d.Poison} {
		if v < -100 || v > 95 {
			return false
		}
	}
	return true
}

// HeroStats is what the picker reads for the gates; the caller passes nil when it has no reading.
type HeroStats struct {
	Fire, Cold, Lightning, Poison int
	MaxLife                       int
}

// Met is false when g has a minimum and the stats are missing (fail closed) or below it.
func (g *Gates) Met(h *HeroStats) bool {
	if g == nil {
		return true
	}
	if h == nil {
		return false
	}
	if d := g.Displayed; d != nil && (h.Fire < d.Fire || h.Cold < d.Cold || h.Lightning < d.Lightning || h.Poison < d.Poison) {
		return false
	}
	// Raw floors stay strict (zero is a real floor: a negative resist fails the Normal minLife gates). Only a band
	// with Displayed floors reads a zero raw minimum as unset, because its hero reading may be negative.
	skipZero := g.Displayed != nil
	ok := func(v, min int) bool { return (skipZero && min == 0) || v >= min }
	return ok(h.Fire, g.MinFire) && ok(h.Cold, g.MinCold) && ok(h.Lightning, g.MinLightning) && ok(h.Poison, g.MinPoison) &&
		ok(h.MaxLife, g.MinLife)
}

// QuestReward is a quest worth doing in a level window for what it pays (data only; the journey owns the order).
type QuestReward struct {
	ID       string `json:"id"`
	Area     int    `json:"area"`
	MinLevel int    `json:"minLevel"`
	MaxLevel int    `json:"maxLevel"`
	Reward   string `json:"reward"`
	Tag      string `json:"tag"`
}

type familyBands struct {
	Bands []Band `json:"bands"`
}

// FarmBand is the parsed schedule.
type FarmBand struct {
	Schema       string                            `json:"schema"`
	Doc          string                            `json:"doc"`
	Note         string                            `json:"note"`
	Families     map[string][]string               `json:"families"`
	Difficulties map[string]map[string]familyBands `json:"difficulties"`
	QuestRewards map[string][]QuestReward          `json:"quest_rewards"`
	KeepShipped  struct {
		Note  string `json:"note"`
		Areas []int  `json:"areas"`
	} `json:"keepShipped"`
}

// FarmBandOverride replaces the embedded farmband.json in LoadFarmBand; tests in other packages set it (never set in production).
var FarmBandOverride []byte

// LoadFarmBand reads the embedded farmband.json and validates it.
func LoadFarmBand() (*FarmBand, error) {
	b, err := FS.ReadFile("farmband.json")
	if err != nil {
		return nil, err
	}
	if FarmBandOverride != nil {
		b = FarmBandOverride
	}
	return ParseFarmBand(b, func(id int) bool { _, ok := areaIDs()[id]; return ok })
}

// ParseFarmBand parses and validates b; knownArea says whether an area id exists (nil skips that check).
func ParseFarmBand(b []byte, knownArea func(int) bool) (*FarmBand, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var f FarmBand
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("farmband.json: %w", err)
	}
	if f.Schema != "farmband/1" {
		return nil, fmt.Errorf("farmband.json: schema %q, want farmband/1", f.Schema)
	}
	owner := map[string]string{}
	for fam, classes := range f.Families {
		for _, c := range classes {
			if c != strings.ToLower(c) || c == "" {
				return nil, fmt.Errorf("farmband.json: family %s: class %q must be lowercase", fam, c)
			}
			if o, dup := owner[c]; dup {
				return nil, fmt.Errorf("farmband.json: class %s is in families %s and %s", c, o, fam)
			}
			owner[c] = fam
		}
	}
	for diff, fams := range f.Difficulties {
		for fam, fb := range fams {
			if _, ok := f.Families[fam]; !ok {
				return nil, fmt.Errorf("farmband.json: %s: unknown family %q", diff, fam)
			}
			ids := map[string]bool{}
			for _, bd := range fb.Bands {
				if err := bd.validate(knownArea); err != nil {
					return nil, fmt.Errorf("farmband.json: %s/%s: %w", diff, fam, err)
				}
				if ids[bd.ID] {
					return nil, fmt.Errorf("farmband.json: %s/%s: band %q twice", diff, fam, bd.ID)
				}
				ids[bd.ID] = true
			}
		}
	}
	for diff, qs := range f.QuestRewards {
		for _, q := range qs {
			if q.ID == "" || q.Reward == "" || q.Tag == "" || q.MinLevel < 1 || q.MaxLevel < q.MinLevel {
				return nil, fmt.Errorf("farmband.json: quest_rewards %s: bad row %q", diff, q.ID)
			}
			if knownArea != nil && !knownArea(q.Area) {
				return nil, fmt.Errorf("farmband.json: quest_rewards %s %s: unknown area %d", diff, q.ID, q.Area)
			}
		}
	}
	return &f, nil
}

func (b Band) validate(knownArea func(int) bool) error {
	switch {
	case b.ID == "":
		return fmt.Errorf("band without an id")
	case len(b.Areas) == 0:
		return fmt.Errorf("band %s: no areas", b.ID)
	case b.MinLevel < 1 || b.MaxLevel < b.MinLevel || b.MaxLevel > 99:
		return fmt.Errorf("band %s: levels %d..%d", b.ID, b.MinLevel, b.MaxLevel)
	case b.KitLevel < 0 || b.KitLevel > b.MaxLevel:
		return fmt.Errorf("band %s: kitLevel %d", b.ID, b.KitLevel)
	case b.Tag != "V" && b.Tag != "S" && b.Tag != "U":
		return fmt.Errorf("band %s: tag %q is not V, S or U", b.ID, b.Tag)
	case b.Why == "":
		return fmt.Errorf("band %s: no why", b.ID)
	case b.Gates != nil && (*b.Gates == Gates{} || b.Gates.MinFire < 0 || b.Gates.MinCold < 0 || b.Gates.MinLightning < 0 ||
		b.Gates.MinPoison < 0 || b.Gates.MinLife < 0):
		return fmt.Errorf("band %s: gates must be non-empty and non-negative", b.ID)
	case b.Gates != nil && b.Gates.Displayed != nil && !b.Gates.Displayed.inRange():
		return fmt.Errorf("band %s: displayed floors must lie in -100..95", b.ID)
	}
	for _, a := range b.Areas {
		if knownArea != nil && !knownArea(a) {
			return fmt.Errorf("band %s: unknown area %d", b.ID, a)
		}
	}
	return nil
}

// Family names the family of class; an unknown class is an error that names it (no fallback to another class).
func (f *FarmBand) Family(class string) (string, error) {
	c := strings.ToLower(class)
	for fam, cs := range f.Families {
		for _, x := range cs {
			if x == c {
				return fam, nil
			}
		}
	}
	return "", fmt.Errorf("farmband: unknown class %q", class)
}

// Bands are the bands of class in difficulty diff, in file order. Unknown class or difficulty is an error.
func (f *FarmBand) Bands(diff, class string) ([]Band, error) {
	fam, err := f.Family(class)
	if err != nil {
		return nil, err
	}
	d, ok := f.Difficulties[diff]
	if !ok {
		return nil, fmt.Errorf("farmband: no schedule for difficulty %q", diff)
	}
	fb, ok := d[fam]
	if !ok {
		return nil, fmt.Errorf("farmband: difficulty %s has no bands for family %s (class %s)", diff, fam, class)
	}
	return fb.Bands, nil
}

// Pick is the one function the leveler reads: the band that holds clvl, with have the flags the hero holds and
// lowGold true while gold is short. A lowGold band is chosen only when lowGold is set and then wins over the plain
// band; a band whose needs are not all held is skipped. When two plain bands hold the level the later row wins (the
// later row is the one that pays more at that level, as in levelplan Pick). ok is false when no band holds clvl.
func (f *FarmBand) Pick(diff, class string, clvl int, have map[string]bool, lowGold bool) (Band, bool, error) {
	return f.PickWith(diff, class, clvl, have, lowGold, nil)
}

// PickWith is Pick plus the hero stats for band gates. A gated band whose gates are unmet, or whose stats are nil, is
// skipped, so the pick falls back to the other band that holds clvl (the earlier row); never to another class.
func (f *FarmBand) PickWith(diff, class string, clvl int, have map[string]bool, lowGold bool, hero *HeroStats) (Band, bool, error) {
	bs, err := f.Bands(diff, class)
	if err != nil {
		return Band{}, false, err
	}
	var best Band
	found := false
	for _, b := range bs {
		if clvl < b.MinLevel || clvl > b.MaxLevel || (b.LowGold && !lowGold) || !holds(b.Needs, have) || !b.Gates.Met(hero) {
			continue
		}
		if !found || b.LowGold || !best.LowGold {
			best, found = b, true
		}
	}
	return best, found, nil
}

func holds(need []string, have map[string]bool) bool {
	for _, n := range need {
		if !have[n] {
			return false
		}
	}
	return true
}

// Classes lists the classes the schedule knows, sorted.
func (f *FarmBand) Classes() []string {
	var out []string
	for _, cs := range f.Families {
		out = append(out, cs...)
	}
	sort.Strings(out)
	return out
}

func areaIDs() map[int]bool {
	var f struct {
		Areas []struct {
			ID int `json:"id"`
		} `json:"areas"`
	}
	ids := map[int]bool{}
	if b, err := FS.ReadFile("areas.json"); err == nil && json.Unmarshal(b, &f) == nil {
		for _, a := range f.Areas {
			ids[a.ID] = true
		}
	}
	return ids
}
