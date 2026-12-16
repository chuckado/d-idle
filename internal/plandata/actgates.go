package plandata

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// ActGate is the readiness the quest board needs before it starts an act boss quest by itself. It is data per archetype
// (the board's class family) and difficulty; a class row overrides its archetype. It never blocks a player's tap.
type ActGate struct {
	Level      int  `json:"level"`                // character level without a living merc
	LevelMerc  int  `json:"levelMerc"`            // with a living merc
	Potions    int  `json:"potions"`              // healing potions (belt and pack)
	Torso      bool `json:"torso"`                // the body-armour slot must not be empty
	MinResist  int  `json:"minResist"`            // lowest of the four resists; 0 passes in Normal
	MinLife    int  `json:"minLife,omitempty"`    // max life the hero stands at (0: not checked)
	Antidotes  int  `json:"antidotes,omitempty"`  // antidote potions carried (0: not checked)
	TwoWeapons bool `json:"twoWeapons,omitempty"` // a melee item in both hands (the dual-wield skills, decomp80)
	// RequiresRetreat marks a row whose Level and LevelMerc are only safe with the staged boss retreat on (knob boss.retreat
	// or the class row's onByDefault in internal/boss/encounters.json). With it off the gate wants NoRetreatLevel and
	// NoRetreatLevelMerc instead.
	RequiresRetreat    bool `json:"requiresRetreat,omitempty"`
	NoRetreatLevel     int  `json:"noRetreatLevel,omitempty"`
	NoRetreatLevelMerc int  `json:"noRetreatLevelMerc,omitempty"`
	// Provisional marks a row whose level is a hypothesis (tag U), not a measurement: the arena card that measures it replaces the row.
	Provisional bool `json:"provisional,omitempty"`
	// Wall is the relief after the hero has stood at the level gate, short of kit and out of gold, for a while (filled from the
	// difficulty's default wall when the row has none). Zero Minutes: no relief.
	Wall ActWall `json:"wall,omitempty"`
}

// ActWall changes the gate, not the hero, after Minutes game minutes with the level met and the rest unmet while gold is
// at most GoldBelow: the potion floor drops to Potions and the body-armour item is dropped when Torso is false. U: the values
// are a first guess (docs/probes/earned-andariel-treatment-2026-12-16.md proposal 5).
type ActWall struct {
	Minutes   int  `json:"minutes"`
	GoldBelow int  `json:"goldBelow"`
	Potions   int  `json:"potions"`
	Torso     bool `json:"torso"`
}

// Relieved returns the row with the wall relief applied; a row without a wall is returned unchanged.
func (g ActGate) Relieved() ActGate {
	if g.Wall.Minutes <= 0 {
		return g
	}
	g.Potions = min(g.Potions, g.Wall.Potions)
	g.Torso = g.Torso && g.Wall.Torso
	return g
}

type actGateDiff struct {
	Archetypes map[string]ActGate `json:"archetypes"`
	Classes    map[string]ActGate `json:"classes"`
	Wall       ActWall            `json:"wall"`
}

type actGateFile struct {
	Schema string                            `json:"schema"`
	Note   string                            `json:"note"`
	Gates  map[string]map[string]actGateDiff `json:"gates"`
	Tags   map[string]string                 `json:"tags"`
}

// ActGateFor returns the gate row of boss gate (GateAndariel) in difficulty diff ("normal") for a class and its archetype.
// A missing gate, difficulty or archetype is an error that names it; there is no fallback to another row.
func ActGateFor(gate, diff, archetype, class string) (ActGate, error) {
	b, err := FS.ReadFile("actgates.json")
	if err != nil {
		return ActGate{}, err
	}
	return actGateParse(b, gate, diff, archetype, class)
}

func actGateParse(b []byte, gate, diff, archetype, class string) (ActGate, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var f actGateFile
	if err := dec.Decode(&f); err != nil {
		return ActGate{}, fmt.Errorf("actgates.json: %w", err)
	}
	if f.Schema != "actgates/1" {
		return ActGate{}, fmt.Errorf("actgates.json: schema %q, want actgates/1", f.Schema)
	}
	g, ok := f.Gates[gate]
	if !ok {
		return ActGate{}, fmt.Errorf("plandata: no act gate %q", gate)
	}
	d, ok := g[diff]
	if !ok {
		return ActGate{}, fmt.Errorf("plandata: act gate %q has no row for difficulty %q", gate, diff)
	}
	if r, ok := d.Classes[strings.ToLower(class)]; ok {
		if r.Wall.Minutes == 0 {
			r.Wall = d.Wall
		}
		return r, r.check(gate, class)
	}
	r, ok := d.Archetypes[archetype]
	if !ok {
		names := make([]string, 0, len(d.Archetypes))
		for n := range d.Archetypes {
			names = append(names, n)
		}
		sort.Strings(names)
		return ActGate{}, fmt.Errorf("plandata: act gate %q has no row for archetype %q (class %q; have %v)", gate, archetype, class, names)
	}
	if r.Wall.Minutes == 0 {
		r.Wall = d.Wall
	}
	return r, r.check(gate, archetype)
}

func (r ActGate) check(gate, who string) error {
	if r.Level <= 0 || r.LevelMerc <= 0 || r.LevelMerc > r.Level || r.Potions < 0 {
		return fmt.Errorf("plandata: act gate %q row %q is inconsistent: %+v", gate, who, r)
	}
	if r.RequiresRetreat && (r.NoRetreatLevelMerc < r.LevelMerc || r.NoRetreatLevel < r.Level || r.NoRetreatLevelMerc > r.NoRetreatLevel) {
		return fmt.Errorf("plandata: act gate %q row %q needs the retreat but has no consistent no-retreat levels: %+v", gate, who, r)
	}
	if w := r.Wall; w.Minutes < 0 || w.GoldBelow < 0 || w.Potions < 0 || w.Potions > r.Potions {
		return fmt.Errorf("plandata: act gate %q row %q has an inconsistent wall: %+v", gate, who, w)
	}
	return nil
}

// ActHero is what a gate reads of the hero. Potions < 0 means the belt was not read: the gate then fails closed.
type ActHero struct {
	Level        int
	MercAlive    bool
	Potions      int
	Torso        bool
	LowestResist int
	ResistKnown  bool
	MaxLife      int
	Antidotes    int
	TwoWeapons   bool
	RetreatOn    bool // the staged boss retreat runs for this hero (a row with RequiresRetreat reads it)
}

// ActShort is one reason the hero is not ready: a closed code and words.
type ActShort struct{ Code, Text string }

// Short lists what keeps h from the gate, fixable things first; empty means ready.
func (g ActGate) Short(h ActHero) []ActShort {
	var out []ActShort
	if g.Torso && !h.Torso {
		out = append(out, ActShort{"gate_torso", "have no body armour on"})
	}
	switch {
	case h.Potions < 0:
		out = append(out, ActShort{"gate_potions", "have not counted the potions yet"})
	case h.Potions < g.Potions:
		out = append(out, ActShort{"gate_potions", fmt.Sprintf("carry %d healing potions of the %d the boss wants", h.Potions, g.Potions)})
	}
	if g.MinLife > 0 && h.MaxLife < g.MinLife {
		out = append(out, ActShort{"gate_life", fmt.Sprintf("stand at %d life of the %d the boss wants", h.MaxLife, g.MinLife)})
	}
	if g.Antidotes > 0 && h.Antidotes < g.Antidotes {
		out = append(out, ActShort{"gate_antidotes", fmt.Sprintf("carry %d antidotes of the %d the boss wants", h.Antidotes, g.Antidotes)})
	}
	if g.TwoWeapons && !h.TwoWeapons {
		out = append(out, ActShort{"gate_weapons", "do not hold a melee weapon in each hand"})
	}
	if h.ResistKnown && h.LowestResist < g.MinResist {
		out = append(out, ActShort{"gate_resist", "have a resist under the boss line"})
	}
	if want := g.levelFor(h.MercAlive, h.RetreatOn); h.Level < want {
		out = append(out, ActShort{"gate_level", fmt.Sprintf("are %d under the level %d the bot wants to attempt the boss alone", want-h.Level, want)})
	}
	return out
}

// WithLevel returns the row with both character levels set to n (n <= 0 keeps the row), for the knob quests.andarielGateLevel.
func (g ActGate) WithLevel(n int) ActGate {
	if n > 0 {
		g.Level, g.LevelMerc = n, n
	}
	return g
}

// Levels returns the levels the gate wants without and with a living merc, with the staged retreat on or off.
func (g ActGate) Levels(retreat bool) (noMerc, merc int) {
	return g.levelFor(false, retreat), g.levelFor(true, retreat)
}

// LevelFor is the level the gate wants with or without a living merc, with the retreat on.
func (g ActGate) LevelFor(mercAlive bool) int { return g.levelFor(mercAlive, true) }

func (g ActGate) levelFor(mercAlive, retreat bool) int {
	if g.RequiresRetreat && !retreat {
		if mercAlive {
			return g.NoRetreatLevelMerc
		}
		return g.NoRetreatLevel
	}
	if mercAlive {
		return g.LevelMerc
	}
	return g.Level
}
