package merc

import "testing"

// ctx is a clvl 12 hero (revive reserve 0, the low band) with a 300 gold kit; the reserve bands have their own test.
func ctx() Ctx {
	return Ctx{Gold: 3000, Kit: 300, Level: 12, Act: 2, PlayerClass: "Sorceress", HaveTP: true, HavePotions: true, Knobs: DefaultKnobs(), FirstLutVisit: true}
}

func TestFormulas(t *testing.T) {
	for _, c := range []struct{ clvl, r, want int }{{8, 0, 3}, {8, 4, 7}, {3, 0, 2}, {20, 2, 17}} {
		if got := OfferedLevel(c.clvl, c.r); got != c.want {
			t.Errorf("OfferedLevel(%d,%d)=%d want %d", c.clvl, c.r, got, c.want)
		}
	}
	for _, c := range []struct{ base, off, row, want int }{{350, 9, 9, 350}, {350, 11, 9, 455}, {350, 5, 9, 350}, {100, 10, 0, 250}} {
		if got := HireCost(c.base, c.off, c.row); got != c.want {
			t.Errorf("HireCost(%v)=%d want %d", c, got, c.want)
		}
	}
	for _, c := range []struct{ lvl, want int }{{0, 0}, {9, 600}, {10, 750}, {11, 900}, {60, 27000}, {200, 50000}} {
		if got := ReviveCost(c.lvl); got != c.want {
			t.Errorf("ReviveCost(%d)=%d want %d", c.lvl, got, c.want)
		}
	}
}

func TestShouldClaimFreeRogue(t *testing.T) {
	ok := FreeRogueCtx{AtKashya: true, BloodRavenDone: true}
	for _, c := range []struct {
		name string
		s    MercState
		c    FreeRogueCtx
		do   bool
		why  string
	}{
		{"all good", MercState{Known: true}, ok, true, ReasonOK},
		{"unknown state still claims", MercState{}, ok, true, ReasonOK},
		{"merc alive", MercState{Known: true, Owned: true, Alive: true}, ok, false, ReasonOwned},
		{"merc dead still forfeits", MercState{Known: true, Owned: true}, ok, false, ReasonOwned},
		{"not at kashya", MercState{Known: true}, FreeRogueCtx{BloodRavenDone: true}, false, ReasonNotAtKashya},
		{"quest open", MercState{Known: true}, FreeRogueCtx{AtKashya: true}, false, ReasonQuestOpen},
		{"nightmare", MercState{Known: true}, FreeRogueCtx{AtKashya: true, BloodRavenDone: true, Difficulty: Nightmare}, false, ReasonNotNormal},
	} {
		if d := ShouldClaimFreeRogue(c.s, c.c); d.Do != c.do || d.Reason != c.why {
			t.Errorf("%s: %+v", c.name, d)
		}
	}
}

func TestAuraPrefs(t *testing.T) {
	for _, c := range []struct {
		class string
		d     Difficulty
		bow   bool
		want  string
	}{
		{"Sorceress", Normal, false, "Defiance,Prayer"},
		{"Necromancer", Hell, false, "Defiance,Prayer"},
		{"Paladin", Normal, false, "Defiance,Prayer"},
		{"Amazon", Normal, false, "Defiance,Prayer"},
		{"Amazon", Normal, true, "Defiance,Prayer,Blessed Aim"},
		{"Barbarian", Nightmare, true, "Might,Defiance,Prayer"},
		{"Druid", Nightmare, false, "Holy Freeze,Defiance,Prayer"},
		{"Amazon", Nightmare, true, "Might,Defiance,Prayer,Blessed Aim"},
		{"Assassin", Hell, false, "Defiance,Prayer"},
	} {
		got := ""
		for i, a := range AuraPrefs(c.class, c.d, c.bow) {
			if i > 0 {
				got += ","
			}
			got += a
		}
		if got != c.want {
			t.Errorf("%v: %s want %s", c, got, c.want)
		}
	}
	if AuraRank([]string{"Defiance"}, "defiance") != 0 || AuraRank([]string{"Defiance"}, "") != -1 {
		t.Error("AuraRank")
	}
}

func TestShouldHire(t *testing.T) {
	none := MercState{Known: true}
	rogue := HireOffer{Class: ClassRogue, Aura: "Cold Arrow", Level: 5, Price: 400}
	desert := HireOffer{Class: ClassDesert, Aura: "Defiance", Level: 12, Price: 600}
	mut := func(f func(*Ctx)) Ctx { c := ctx(); f(&c); return c }
	for _, c := range []struct {
		name string
		o    HireOffer
		s    MercState
		c    Ctx
		do   bool
		why  string
	}{
		{"rogue before skip", rogue, none, ctx(), false, ReasonFreePending},
		{"rogue fallback", rogue, none, mut(func(c *Ctx) { c.BloodRavenSkipped = true }), true, ReasonOK},
		{"rogue fallback poor", rogue, none, mut(func(c *Ctx) { c.BloodRavenSkipped = true; c.Gold = 699 }), false, ReasonGold},
		{"rogue exact price plus reserve", rogue, none, mut(func(c *Ctx) { c.BloodRavenSkipped = true; c.Gold = 700 }), true, ReasonOK},
		{"rogue fire arrow", HireOffer{Class: ClassRogue, Aura: "Fire Arrow", Price: 100}, none, mut(func(c *Ctx) { c.BloodRavenSkipped = true }), false, ReasonAura},
		{"rogue free only knob", rogue, none, mut(func(c *Ctx) { c.BloodRavenSkipped = true; c.Knobs.FreeRogueOnly = true }), false, ReasonFreeOnly},
		{"owned", desert, MercState{Known: true, Owned: true}, ctx(), false, ReasonOwned},
		{"desert defiance", desert, none, ctx(), true, ReasonOK},
		{"desert might in normal", HireOffer{Class: ClassDesert, Aura: "Might", Price: 100}, none, ctx(), false, ReasonAura},
		{"desert might nightmare barb", HireOffer{Class: ClassDesert, Aura: "Might", Price: 100}, none, mut(func(c *Ctx) { c.PlayerClass = "Barbarian"; c.Difficulty = Nightmare }), true, ReasonOK},
		{"desert might nightmare caster ok? no", HireOffer{Class: ClassDesert, Aura: "Might", Price: 100}, none, mut(func(c *Ctx) { c.Difficulty = Nightmare }), false, ReasonAura},
		{"blessed aim sorc", HireOffer{Class: ClassDesert, Aura: "Blessed Aim", Price: 100}, none, ctx(), false, ReasonAura},
		{"blessed aim bow amazon", HireOffer{Class: ClassDesert, Aura: "Blessed Aim", Price: 100}, none, mut(func(c *Ctx) { c.PlayerClass = "Amazon"; c.BowOrJavelin = true }), true, ReasonOK},
		{"kit eats gold", desert, none, mut(func(c *Ctx) { c.Gold = 899; c.Kit = 300 }), false, ReasonGold},
		{"zero price", HireOffer{Class: ClassDesert, Aura: "Defiance"}, none, ctx(), false, ReasonGold},
		{"iron wolf", HireOffer{Class: ClassIronWolf, Aura: "Defiance", Price: 10}, none, ctx(), false, ReasonClass},
	} {
		if d := ShouldHire(c.o, c.s, c.c); d.Do != c.do || d.Reason != c.why {
			t.Errorf("%s: %+v", c.name, d)
		}
	}
}

func TestShouldReplace(t *testing.T) {
	gear := &Item{Name: "Skull Cap"}
	rogue := MercState{Known: true, Owned: true, Alive: true, Class: ClassRogue}
	rogueGear := rogue
	rogueGear.Gear[SlotHelm] = gear
	desertPrayer := MercState{Known: true, Owned: true, Alive: true, Class: ClassDesert, Aura: "Prayer"}
	desertDef := desertPrayer
	desertDef.Aura = "Defiance"
	desertUnk := desertPrayer
	desertUnk.Aura = ""
	desertThorns := desertPrayer
	desertThorns.Aura = "Thorns"
	deadRogue := rogueGear
	deadRogue.Alive = false
	offer := HireOffer{Class: ClassDesert, Aura: "Defiance", Price: 600}
	mut := func(f func(*Ctx)) Ctx { c := ctx(); f(&c); return c }
	for _, c := range []struct {
		name  string
		cur   MercState
		o     HireOffer
		c     Ctx
		do    bool
		why   string
		strip bool
	}{
		{"rogue no gear", rogue, offer, ctx(), true, ReasonOK, false},
		{"rogue with gear strips", rogueGear, offer, ctx(), true, ReasonOK, true},
		{"dead merc, nothing to strip", deadRogue, offer, ctx(), true, ReasonOK, false},
		{"prayer to defiance", desertPrayer, offer, ctx(), true, ReasonOK, false},
		{"defiance to defiance", desertDef, offer, ctx(), false, ReasonNoBetter, false},
		{"unknown current aura", desertUnk, offer, ctx(), false, ReasonNoBetter, false},
		{"unacceptable current aura", desertThorns, offer, ctx(), true, ReasonOK, false},
		{"not owned", MercState{Known: true}, offer, ctx(), false, ReasonNotOwned, false},
		{"unknown", MercState{}, offer, ctx(), false, ReasonUnknown, false},
		{"knob off", rogue, offer, mut(func(c *Ctx) { c.Knobs.ReplaceAtAct2 = false }), false, ReasonKnobOff, false},
		{"act 1", rogue, offer, mut(func(c *Ctx) { c.Act = 1 }), false, ReasonNotAct2, false},
		{"second visit", rogue, offer, mut(func(c *Ctx) { c.FirstLutVisit = false }), false, ReasonNotFirstVisit, false},
		{"gold below price plus reserve", rogue, offer, mut(func(c *Ctx) { c.Gold = 899 }), false, ReasonGold, false},
		{"gold exactly price plus reserve", rogue, offer, mut(func(c *Ctx) { c.Gold = 900 }), true, ReasonOK, false},
		{"rogue offer", rogue, HireOffer{Class: ClassRogue, Aura: "Cold Arrow", Price: 1}, ctx(), false, ReasonClass, false},
		{"bad aura", rogue, HireOffer{Class: ClassDesert, Aura: "Might", Price: 1}, ctx(), false, ReasonAura, false},
		{"nightmare might upgrades defiance", desertDef, HireOffer{Class: ClassDesert, Aura: "Might", Price: 900},
			mut(func(c *Ctx) { c.PlayerClass = "Paladin"; c.Difficulty = Nightmare }), true, ReasonOK, false},
	} {
		d := ShouldReplace(c.cur, c.o, c.c)
		if d.Do != c.do || d.Reason != c.why || d.StripFirst != c.strip {
			t.Errorf("%s: %+v", c.name, d)
		}
	}
}

func TestShouldRevive(t *testing.T) {
	dead := MercState{Known: true, Owned: true, Level: 10} // price 750
	mut := func(f func(*Ctx)) Ctx { c := ctx(); f(&c); return c }
	for _, c := range []struct {
		name  string
		s     MercState
		c     Ctx
		price int
		do    bool
		why   string
		cost  int
	}{
		{"ok", dead, mut(func(c *Ctx) { c.Gold = 750 }), 0, true, ReasonOK, 750}, // bar: price alone below clvl 13 (SME rule, mercrevive)
		{"gold short", dead, mut(func(c *Ctx) { c.Gold = 749 }), 0, false, ReasonGold, 750},
		{"quote overrides formula", dead, mut(func(c *Ctx) { c.Gold = 799 }), 800, false, ReasonGold, 800},
		{"cap", dead, mut(func(c *Ctx) { c.RevivesLastHour = 2 }), 0, false, ReasonCap, 750},
		{"one more allowed", dead, mut(func(c *Ctx) { c.RevivesLastHour = 1 }), 0, true, ReasonOK, 750},
		{"no tp: still revives", dead, mut(func(c *Ctx) { c.HaveTP = false }), 0, true, ReasonOK, 750},
		{"no potions: still revives", dead, mut(func(c *Ctx) { c.HavePotions = false }), 0, true, ReasonOK, 750},
		{"no kit, gold below price+reserve (clvl 14)", dead, mut(func(c *Ctx) { c.HaveTP, c.HavePotions, c.Level, c.Gold = false, false, 14, 799 }), 0, false, ReasonGold, 750},
		{"no kit, gold at price+reserve (clvl 14)", dead, mut(func(c *Ctx) { c.HaveTP, c.HavePotions, c.Level, c.Gold = false, false, 14, 800 }), 0, true, ReasonOK, 750},
		{"3 deaths still normal", dead, mut(func(c *Ctx) { c.DeathsLastHour = 3; c.Gold = 1200 }), 0, true, ReasonOK, 750},
		{"4 deaths need 5x", dead, mut(func(c *Ctx) { c.DeathsLastHour = 4; c.Gold = 3749 }), 0, false, ReasonStopped, 750},
		{"4 deaths 5x ok", dead, mut(func(c *Ctx) { c.DeathsLastHour = 4; c.Gold = 3750 }), 0, true, ReasonOK, 750},
		{"alive", MercState{Known: true, Owned: true, Alive: true, Level: 10}, ctx(), 0, false, ReasonAlive, 0},
		{"not owned", MercState{Known: true}, ctx(), 0, false, ReasonNotOwned, 0},
		{"unknown", MercState{}, ctx(), 0, false, ReasonUnknown, 0},
		{"level unknown", MercState{Known: true, Owned: true}, ctx(), 0, false, ReasonNoLevel, 0},
		{"level unknown but quoted", MercState{Known: true, Owned: true}, ctx(), 600, true, ReasonOK, 600},
		{"huge price", MercState{Known: true, Owned: true, Level: 200}, mut(func(c *Ctx) { c.Gold = 49999 }), 0, false, ReasonGold, 50000},
	} {
		d, cost := ShouldRevive(c.s, c.c, c.price)
		if d.Do != c.do || d.Reason != c.why || cost != c.cost {
			t.Errorf("%s: %+v cost %d", c.name, d, cost)
		}
	}
}

func TestMercDied(t *testing.T) {
	for _, c := range []struct{ was, now, town, leave bool }{
		{true, false, false, true}, {true, false, true, false}, {false, false, false, false}, {true, true, false, false}, {false, true, false, false},
	} {
		if d := MercDied(c.was, c.now, c.town); d.LeaveArea != c.leave || d.Do != c.leave {
			t.Errorf("%+v: %+v", c, d)
		}
	}
}

func TestMercAliveGate(t *testing.T) {
	dead := MercState{Known: true, Owned: true}
	alive := MercState{Known: true, Owned: true, Alive: true}
	for _, c := range []struct {
		name  string
		s     MercState
		gold  int
		floor int
		want  int
	}{
		{"dead poor", dead, 999, 15, 17}, {"dead exactly 1000", dead, 1000, 15, 15}, {"dead rich", dead, 5000, 15, 15},
		{"alive poor", alive, 0, 15, 15}, {"unknown", MercState{}, 0, 15, 15}, {"none owned", MercState{Known: true}, 0, 15, 15},
	} {
		if got := MercAliveGate(c.floor, c.s, c.gold); got != c.want {
			t.Errorf("%s: %d want %d", c.name, got, c.want)
		}
	}
}

// The early Act 1 Rogue is a class trait: a Necromancer may pay for it before Blood Raven, a Paladin waits for the free one.
func TestEarlyRogueIsAClassTrait(t *testing.T) {
	rogue := HireOffer{Class: ClassRogue, Aura: "Cold Arrow", Level: 5, Price: 400}
	none := MercState{Known: true}
	for _, c := range []struct {
		class string
		do    bool
		why   string
	}{{"Necromancer", true, ReasonOK}, {"Paladin", false, ReasonFreePending}, {"Sorceress", false, ReasonFreePending}} {
		cx := ctx()
		cx.PlayerClass, cx.Act = c.class, 1
		cx.EarlyRogue = EarlyRogueFor(c.class)
		if d := ShouldHire(rogue, none, cx); d.Do != c.do || d.Reason != c.why {
			t.Errorf("%s: %+v", c.class, d)
		}
		cx.Knobs.FreeRogueOnly = true // the owner's knob still wins
		if d := ShouldHire(rogue, none, cx); d.Do {
			t.Errorf("%s: free-only knob ignored: %+v", c.class, d)
		}
	}
	if EarlyRogueFor("Warlock") {
		t.Error("an unknown class must not read as early")
	}
}

// TestShouldHireRehire covers merc.rehireRatio on two classes: a bare dead merc whose revive costs 3x a hire is
// replaced; gear, ratio 0, an unknown offer price or an alive merc keep the old behaviour.
func TestShouldHireRehire(t *testing.T) {
	desert := HireOffer{Class: ClassDesert, Aura: "Defiance", Level: 12, Price: 350}
	rogue := HireOffer{Class: ClassRogue, Aura: "Cold Arrow", Level: 12, Price: 352}
	dead := MercState{Known: true, Owned: true, Level: 12, GearKnown: true} // revive 1080
	for _, class := range []string{"Sorceress", "Paladin"} {
		c := ctx()
		c.PlayerClass = class
		c.Knobs.RehireRatio = 3
		geared := dead
		geared.Gear[SlotHelm] = &Item{Name: "Cap"}
		unread := dead
		unread.GearKnown = false
		alive := dead
		alive.Alive = true
		off := c
		off.Knobs.RehireRatio = 0
		quote := c
		quote.ReviveQuote = 900 // dialog quote under 3 x 350
		for _, tc := range []struct {
			name string
			s    MercState
			o    HireOffer
			c    Ctx
			do   bool
			why  string
		}{
			{"bare dead, cheap hire", dead, desert, c, true, ReasonOK},
			{"bare dead rogue, no free-rogue wait", dead, rogue, c, true, ReasonOK},
			{"wears gear: revive", geared, desert, c, false, ReasonOwned},
			{"gear unread: revive", unread, desert, c, false, ReasonOwned},
			{"ratio 0: old behaviour", dead, desert, off, false, ReasonOwned},
			{"hire price unknown: revive", dead, HireOffer{Class: ClassDesert, Aura: "Defiance", Level: 12}, c, false, ReasonOwned},
			{"offer level unknown: revive", dead, HireOffer{Class: ClassDesert, Aura: "Defiance", Price: 350}, c, false, ReasonOwned},
			{"offer weaker by 2: revive", dead, HireOffer{Class: ClassDesert, Aura: "Defiance", Level: 10, Price: 350}, c, false, ReasonOwned},
			{"quote below ratio: revive", dead, desert, quote, false, ReasonOwned},
			{"alive: never", alive, desert, c, false, ReasonOwned},
			{"merc level unknown, no quote", MercState{Known: true, Owned: true, GearKnown: true}, desert, c, false, ReasonOwned},
			{"aura still checked", dead, HireOffer{Class: ClassDesert, Aura: "Might", Level: 12, Price: 350}, c, false, ReasonAura},
		} {
			if d := ShouldHire(tc.o, tc.s, tc.c); d.Do != tc.do || d.Reason != tc.why {
				t.Errorf("%s/%s: %+v", class, tc.name, d)
			}
		}
	}
}

// Card mercwhen: knob merc.earlyHireLevel was retired 2026-12-07 (kept off): without the mercEarlyRogue trait a paid Rogue waits
// for Blood Raven at every clvl, for two classes (Paladin, Sorceress).
func TestNoEarlyHireWithoutTrait(t *testing.T) {
	for _, class := range []string{"Paladin", "Sorceress"} {
		o := HireOffer{Class: ClassRogue, Aura: "Cold Arrow", Price: 100, Level: 5}
		for _, lvl := range []int{0, 8, 9, 15} {
			c := Ctx{Gold: 5000, Kit: 100, Difficulty: Normal, Act: 1, PlayerClass: class, Knobs: DefaultKnobs(), Level: lvl}
			if got := ShouldHire(o, MercState{Known: true}, c).Do; got {
				t.Errorf("%s clvl %d: hired before Blood Raven", class, lvl)
			}
		}
	}
}

// Card bosscap: the bot's own revive stops while a failing optional quest holds the gold cap; the player's button does not.
func TestReviveStopsAtTheSpendCap(t *testing.T) {
	for _, class := range []string{"Paladin", "Sorceress"} {
		c := Ctx{PlayerClass: class, Level: 20, Gold: 100000, Knobs: DefaultKnobs()}
		s := MercState{Known: true, Owned: true, Alive: false, Level: 10}
		if d, _ := ShouldRevive(s, c, 900); !d.Do {
			t.Fatalf("%s: no revive without the cap: %+v", class, d)
		}
		c.SpendCapped = true
		if d, _ := ShouldRevive(s, c, 900); d.Do || d.Reason != ReasonSpendCap {
			t.Fatalf("%s: revived under the cap: %+v", class, d)
		}
		if ok, _, _, why := verdict(Inputs{State: s, Ctx: c, Quote: 900}); !ok {
			t.Fatalf("%s: the player's revive was blocked: %q", class, why)
		}
	}
}

// Card mercplayer: an automatic revive may not take more than merc.revivePursePct of the gold held; 0 is no limit.
func TestShouldRevivePurseShare(t *testing.T) {
	st := MercState{Known: true, Owned: true, Level: 10} // price 750
	for _, cls := range []string{"Sorceress", "Paladin"} {
		c := Ctx{Gold: 1000, PlayerClass: cls, Knobs: DefaultKnobs()}
		if d, _ := ShouldRevive(st, c, 0); !d.Do {
			t.Fatalf("%s: no limit by default: %+v", cls, d)
		}
		c.Knobs.RevivePursePct = 50
		if d, _ := ShouldRevive(st, c, 0); d.Do || d.Reason != ReasonPurse {
			t.Fatalf("%s: 750 of 1000 over half: %+v", cls, d)
		}
		c.Gold = 1500
		if d, _ := ShouldRevive(st, c, 0); !d.Do {
			t.Fatalf("%s: 750 of 1500 is half: %+v", cls, d)
		}
		c.Gold = 1000
		if ok, _, _, why := verdict(Inputs{State: st, Ctx: c}); !ok {
			t.Fatalf("%s: the player's button obeys the purse share: %s", cls, why)
		}
	}
}
