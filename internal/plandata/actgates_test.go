package plandata

import (
	"strings"
	"testing"
)

func TestActGateRowsAboveBossFloor(t *testing.T) {
	arch := map[string]string{"paladin": "melee", "sorceress": "caster", "necromancer": "summoner"}
	for class, a := range arch {
		g, err := ActGateFor(GateAndariel, "normal", a, class)
		if err != nil {
			t.Fatalf("%s: %v", class, err)
		}
		bl, _ := BossLevels(GateAndariel, class)
		if g.Level <= bl.Floor || g.LevelMerc <= bl.FloorMerc || g.LevelMerc > g.Level {
			t.Errorf("%s: auto gate %+v must sit above the boss floor %+v", class, g, bl)
		}
	}
}

func TestActGateTwoBuilds(t *testing.T) {
	pal, _ := ActGateFor(GateAndariel, "normal", "melee", "paladin")
	sor, _ := ActGateFor(GateAndariel, "normal", "caster", "sorceress")
	full := ActHero{Level: 18, MercAlive: false, Potions: 6, Torso: true, RetreatOn: true}
	if s := pal.Short(full); len(s) != 0 {
		t.Errorf("paladin at 18 with a kit: %v", s)
	}
	short := full
	short.Level = 17
	if s := sor.Short(short); len(s) != 1 || s[0].Code != "gate_level" {
		t.Errorf("sorceress at 17 without a merc must be one level short: %v", s)
	}
	bare := full
	bare.Torso, bare.Potions = false, 2
	if s := pal.Short(bare); len(s) != 2 || s[0].Code != "gate_torso" || s[1].Code != "gate_potions" {
		t.Errorf("bare paladin: %v", s)
	}
	unread := full
	unread.Potions = -1
	if s := pal.Short(unread); len(s) != 1 {
		t.Errorf("unread belt must fail closed: %v", s)
	}
	merc := ActHero{Level: 17, MercAlive: true, Potions: 6, Torso: true, RetreatOn: true}
	if s := pal.Short(merc); len(s) != 1 || s[0].Code != "gate_level" {
		t.Errorf("paladin at 17 with a merc (below the 18 gate): %v", s)
	}
}

func TestActGateUnknownNamesIt(t *testing.T) {
	for _, c := range []struct{ g, d, a, want string }{
		{"mephisto", "normal", "melee", "mephisto"}, {GateAndariel, "hell", "melee", "hell"}, {GateAndariel, "normal", "tank", "tank"},
	} {
		if _, err := ActGateFor(c.g, c.d, c.a, "x"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: %v", c, err)
		}
	}
}

// Paladin 18/18 needs the retreat on; off, the gate falls to the safe number of the arena sweep. The Sorceress row (18 with
// or without a merc since 2026-12-04, owner decision, card sorcfireball) does not read the retreat; the caster archetype
// row (any other caster) carries the same 18.
func TestActGateRetreatAndSorceressLevels(t *testing.T) {
	pal, _ := ActGateFor(GateAndariel, "normal", "melee", "paladin")
	sor, _ := ActGateFor(GateAndariel, "normal", "caster", "sorceress")
	oth, _ := ActGateFor(GateAndariel, "normal", "caster", "necromancer")
	kit := ActHero{Potions: 6, Torso: true}
	for _, c := range []struct {
		name  string
		g     ActGate
		lvl   int
		merc  bool
		retr  bool
		ready bool
	}{
		{"paladin 17 retreat on", pal, 17, false, true, false},
		{"paladin 18 retreat on", pal, 18, false, true, true},
		{"paladin 17 merc retreat on", pal, 17, true, true, false},
		{"paladin 18 merc retreat on", pal, 18, true, true, true},
		{"paladin 18 retreat off", pal, 18, false, false, false},
		{"paladin 20 merc retreat off", pal, 20, true, false, false},
		{"paladin 21 retreat off", pal, 21, false, false, true},
		{"sorceress 17 merc", sor, 17, true, false, false},
		{"sorceress 18 merc", sor, 18, true, false, true},
		{"sorceress 17 no merc", sor, 17, false, true, false},
		{"sorceress 18 no merc retreat off", sor, 18, false, false, true},
		{"other caster 17", oth, 17, false, false, false},
		{"other caster 18 merc", oth, 18, true, false, true},
	} {
		h := kit
		h.Level, h.MercAlive, h.RetreatOn = c.lvl, c.merc, c.retr
		if got := len(c.g.Short(h)) == 0; got != c.ready {
			t.Errorf("%s: ready %v want %v (%v)", c.name, got, c.ready, c.g.Short(h))
		}
	}
	bad := ActGate{Level: 18, LevelMerc: 18, RequiresRetreat: true, NoRetreatLevel: 10, NoRetreatLevelMerc: 10}
	if bad.check("g", "x") == nil {
		t.Error("a retreat row whose no-retreat level is below the retreat level must be rejected")
	}
}

// Card necroandy: the Necromancer has its own PROVISIONAL class row (hypothesis 18, U; the arena card measures it); the
// Sorceress and Paladin rows are unchanged and the row is a class row, not the summoner archetype it used to inherit.
func TestActGateNecromancerProvisional(t *testing.T) {
	nec, err := ActGateFor(GateAndariel, "normal", "summoner", "necromancer")
	if err != nil {
		t.Fatal(err)
	}
	arch, _ := ActGateFor(GateAndariel, "normal", "summoner", "x")
	if !nec.Provisional || nec.Level != 18 || nec.LevelMerc != 18 || nec.RequiresRetreat || arch.Provisional {
		t.Fatalf("necromancer %+v archetype %+v", nec, arch)
	}
	pal, _ := ActGateFor(GateAndariel, "normal", "melee", "paladin")
	sor, _ := ActGateFor(GateAndariel, "normal", "caster", "sorceress")
	if pal.Provisional || sor.Provisional || pal.Level != 18 || sor.Level != 18 {
		t.Fatalf("neighbour rows changed: %+v %+v", pal, sor)
	}
}

// Card palgatefix (owner decision 2026-12-05): the Paladin class row is 18/18 and needs the retreat; the Sorceress stays 18;
// the melee archetype every other melee class inherits stays 15/14 (two builds plus an archetype class).
func TestActGatePaladin18AndMeleeArchetypeUnchanged(t *testing.T) {
	pal, _ := ActGateFor(GateAndariel, "normal", "melee", "paladin")
	sor, _ := ActGateFor(GateAndariel, "normal", "caster", "sorceress")
	bar, _ := ActGateFor(GateAndariel, "normal", "melee", "barbarian")
	if pal.Level != 18 || pal.LevelMerc != 18 || !pal.RequiresRetreat || pal.Potions != 6 || !pal.Torso || pal.NoRetreatLevel != 21 {
		t.Errorf("paladin %+v", pal)
	}
	if sor.Level != 18 || sor.LevelMerc != 18 {
		t.Errorf("sorceress %+v", sor)
	}
	if bar.Level != 16 || bar.LevelMerc != 15 || bar.RequiresRetreat {
		t.Errorf("melee archetype (barbarian) %+v", bar)
	}
	// an archetype class without a row of its own still reads the archetype (the Amazon, two classes)
	if ama, _ := ActGateFor(GateAndariel, "normal", "melee", "amazon"); ama.Provisional || ama.Level != 15 || ama.LevelMerc != 14 {
		t.Errorf("amazon %+v", ama)
	}
}

// 0.1.9 Barbarian card: its own PROVISIONAL class row (SME answer d; 16 / 15 with a merc since the SME review 2026-12-10), distinct from the archetype.
func TestActGateBarbarianOwnRow(t *testing.T) {
	bar, err := ActGateFor(GateAndariel, "normal", "melee", "barbarian")
	if err != nil {
		t.Fatal(err)
	}
	arch, _ := ActGateFor(GateAndariel, "normal", "melee", "x")
	if !bar.Provisional || arch.Provisional {
		t.Errorf("barbarian %+v archetype %+v: want a provisional class row over an unflagged archetype", bar, arch)
	}
	if bar.Level != 16 || bar.LevelMerc != 15 || bar.Potions != 6 || !bar.Torso || bar.RequiresRetreat {
		t.Errorf("barbarian %+v", bar)
	}
}

func TestActGateWithLevel(t *testing.T) {
	for _, class := range []string{"paladin", "sorceress"} {
		g, err := ActGateFor(GateAndariel, "normal", "caster", class)
		if err != nil {
			t.Fatal(err)
		}
		if got := g.WithLevel(0); got != g {
			t.Fatalf("%s: WithLevel(0) changed the row: %+v", class, got)
		}
		if got := g.WithLevel(11); got.Level != 11 || got.LevelMerc != 11 || got.Potions != g.Potions || got.Torso != g.Torso {
			t.Fatalf("%s: WithLevel(11) = %+v", class, got)
		}
	}
}

// SME review 2026-12-10 (S): the Barbarian row is 16 / 15 with a merc, life 260, 6 potions, 3 antidotes and two weapons; it stays
// provisional. The Sorceress row and the melee archetype carry none of the new requirements.
func TestActGateBarbarianSMEReviewRow(t *testing.T) {
	bar, err := ActGateFor(GateAndariel, "normal", "melee", "barbarian")
	if err != nil {
		t.Fatal(err)
	}
	if bar.Level != 16 || bar.LevelMerc != 15 || bar.MinLife != 260 || bar.Potions != 6 || bar.Antidotes != 3 || !bar.TwoWeapons || !bar.Provisional {
		t.Errorf("barbarian row %+v", bar)
	}
	for _, c := range [][2]string{{"caster", "sorceress"}, {"melee", "amazon"}} {
		g, _ := ActGateFor(GateAndariel, "normal", c[0], c[1])
		if g.MinLife != 0 || g.Antidotes != 0 || g.TwoWeapons {
			t.Errorf("%s row %+v carries the Barbarian requirements", c[1], g)
		}
	}
	ready := ActHero{Level: 16, Potions: 6, Torso: true, MaxLife: 270, Antidotes: 3, TwoWeapons: true}
	if s := bar.Short(ready); len(s) != 0 {
		t.Errorf("ready hero is short: %+v", s)
	}
	merc := ready
	merc.Level, merc.MercAlive = 15, true
	if s := bar.Short(merc); len(s) != 0 {
		t.Errorf("clvl 15 with a merc is short: %+v", s)
	}
	for code, h := range map[string]ActHero{
		"gate_level":     {Level: 15, Potions: 6, Torso: true, MaxLife: 270, Antidotes: 3, TwoWeapons: true},
		"gate_life":      {Level: 16, Potions: 6, Torso: true, MaxLife: 259, Antidotes: 3, TwoWeapons: true},
		"gate_antidotes": {Level: 16, Potions: 6, Torso: true, MaxLife: 270, Antidotes: 2, TwoWeapons: true},
		"gate_weapons":   {Level: 16, Potions: 6, Torso: true, MaxLife: 270, Antidotes: 3},
		"gate_potions":   {Level: 16, Potions: 5, Torso: true, MaxLife: 270, Antidotes: 3, TwoWeapons: true},
	} {
		found := false
		for _, s := range bar.Short(h) {
			found = found || s.Code == code
		}
		if !found {
			t.Errorf("%s: hero %+v not short of it: %+v", code, h, bar.Short(h))
		}
	}
}

// Card gatekitwait: the wall relief comes from data for both builds, lowers potions and torso only, never the level.
func TestActGateWallRelief(t *testing.T) {
	for _, c := range []struct{ arch, class string }{{"melee", "paladin"}, {"caster", "sorceress"}} {
		g, err := ActGateFor(GateAndariel, "normal", c.arch, c.class)
		if err != nil || g.Wall.Minutes <= 0 {
			t.Fatalf("%s: %v wall %+v", c.class, err, g.Wall)
		}
		h := ActHero{Level: 18, Potions: 3, Torso: false, RetreatOn: true}
		if s := g.Short(h); len(s) != 2 {
			t.Errorf("%s unrelieved: %v", c.class, s)
		}
		if s := g.Relieved().Short(h); len(s) != 0 {
			t.Errorf("%s relieved: %v", c.class, s)
		}
		h.Level = 17
		if s := g.Relieved().Short(h); len(s) != 1 || s[0].Code != "gate_level" {
			t.Errorf("%s relief must not touch the level: %v", c.class, s)
		}
	}
	var none ActGate
	none.Potions = 6
	if none.Relieved() != none {
		t.Error("a row without a wall changes")
	}
}
