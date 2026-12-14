package resource

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// farHour is the stock scenario moved out of the walkable fields for an hour: the trip policy's scroll bill.
func farHour(sc Scenario) Scenario {
	sc.Far, sc.Seconds = true, 3600
	return sc
}

// Earned act 1 trips card. Measured before the change on this simulator (one hour, far from town, defaults):
// clvl 8 Sorceress 24 trips / 24 scrolls / 30 trip minutes / 358 kills; clvl 12 Paladin 14 / 14 / 18 / 507.
// The simulator is U (calibrated shape, not live yields); the test pins the direction and deaths 0.
func TestTripPolicyHour(t *testing.T) {
	for _, tc := range []struct {
		sc       Scenario
		maxTrips int
		minKills int
	}{
		{BloodMoorSorc(), 12, 500},
		{BloodMoorPaladin(), 12, 510},
	} {
		sc := farHour(tc.sc)
		r := Replay(sc, ResourcePolicy(), DefaultTuning())
		t.Logf("%s: trips %d scrolls %d tripMin %.0f kills %d deaths %d endGold %d", sc.Name, r.Trips, r.Scrolls, r.TripSecs/60, r.Kills, r.Deaths, r.EndGold)
		if r.Trips > tc.maxTrips || r.Kills < tc.minKills || r.Deaths > 0 || r.Scrolls != r.Trips {
			t.Errorf("%s: %+v", sc.Name, r)
		}
		// the old mana rule (trip as soon as the rest passes restMaxSec) is the worse one for a caster with a swing
		old := DefaultTuning()
		old.TripTownSec = 0
		if o := Replay(sc, ResourcePolicy(), old); o.Trips < r.Trips {
			t.Errorf("%s: old rule %d trips, new %d", sc.Name, o.Trips, r.Trips)
		}
	}
}

// FieldHealHold, two builds: a poor hero between the never-engage line and TripHealPct carries on; one with gold for
// potions, a dangerous pack, or life under the line goes home; TripHealPct 0 is the old rule.
func TestFieldHealHold(t *testing.T) {
	for _, tc := range []struct {
		name  string
		build Input
	}{
		{"sorceress", Input{Class: d2.Sorceress, MaxLife: 100, MaxMana: 60, Mana: 60, Level: 14, Area: 6, HasTP: true, Gold: 20}},
		{"paladin", Input{Class: d2.Paladin, MeleeClass: true, MaxLife: 250, MaxMana: 50, Mana: 50, Level: 14, Area: 6, HasTP: true, Gold: 20}},
	} {
		tu := DefaultTuning()
		at := func(in Input, pct int) Input { in.Life = in.MaxLife * pct / 100; return in }
		in := tc.build
		in.Belt = Belt{HP: 1, HPTier: 1} // kit fine: nothing but the heal wants a trip
		if !FieldHealHold(at(in, 55), tu) {
			t.Errorf("%s: 55%% with a spare potion should carry on", tc.name)
		}
		if FieldHealHold(at(in, 45), tu) {
			t.Errorf("%s: 45%% is under TripHealPct, go home", tc.name)
		}
		if FieldHealHold(at(in, 35), tu) {
			t.Errorf("%s: 35%% is under the never-engage line, go home", tc.name)
		}
		d := at(in, 55)
		d.PackDanger = 1
		if FieldHealHold(d, tu) {
			t.Errorf("%s: dangerous pack, go home", tc.name)
		}
		empty := at(in, 55)
		empty.Belt.HP, empty.Gold = 0, 500
		if FieldHealHold(empty, tu) {
			t.Errorf("%s: gold for potions and none left: the potion trip stands", tc.name)
		}
		tu.TripHealPct = 0
		if FieldHealHold(at(in, 55), tu) {
			t.Errorf("%s: TripHealPct 0 is the old rule", tc.name)
		}
	}
}
