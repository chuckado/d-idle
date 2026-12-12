package merc

import "testing"

func TestLogLines(t *testing.T) {
	m := MercState{Class: 271, Alive: true, LifePct: 87, Level: 9}
	for _, c := range []struct{ got, want, kind string }{
		{LogHired(338, "Holy Freeze", 360, 1500, 1140), "merc: hired class=338 aura=Holy_Freeze price=360 gold_before=1500 gold_after=1140", LineHired},
		{LogSeen(m), "merc: seen class=271 alive=true life=87 level=9 aura=-", LineSeen},
		{LogRevived(600, 9, 675), "merc: revived price=600 level=9 estimate=675", LineRevived},
		{LogHireWindow(HireOffer{Row: 2, Name: "Greiz Aide", Class: 338, Level: 9, Aura: "Defiance", Price: 360}, 1500, 12), "merc: hire window row=2 name=Greiz_Aide class=338 level=9 aura=Defiance price=360 gold=1500 clvl=12", LineHireWindow},
		{LogGoldFarm(true, 1200, 300, 11), "merc: gold farm on need=1200 gold=300 clvl=11", LineGoldFarm},
		{LogGoldFarmReason(false, 1200, 1300, 11, "gold-reached"), "merc: gold farm off need=1200 gold=1300 clvl=11 reason=gold-reached", LineGoldFarm},
		{LogGoldFarmReason(true, 1200, 300, 11, "x"), "merc: gold farm on need=1200 gold=300 clvl=11", LineGoldFarm},
		{LogReviveSkipped(ReasonGold, 600, 900, 1000), "merc: revive skipped (gold) price=600 gold=900 need=1000", LineReviveSkipped},
		{LogReviveSkipped(ReasonStopped, 600, 900, 3300), "merc: revive skipped (stopped by deaths) price=600 gold=900 need=3300", LineReviveSkipped},
		{LogEquip(SlotHelm, "Skull Cap", "empty slot"), "merc: equip slot=helm item=Skull_Cap reason=empty_slot", LineEquip},
		{LogStrip(SlotWeapon, "Partizan", 8), "merc: strip slot=weapon item=Partizan cells=8", LineStrip},
		{LogReqcheck("Skull Cap", ReqResult{true, "ok"}, false, m), "merc: reqcheck item=Skull_Cap ok=true reason=ok rule=level_only str=0 dex=0 level=9", LineReqcheck},
		{LogReqcheck("", ReqResult{false, "stats unknown"}, true, m), "merc: reqcheck item=- ok=false reason=stats_unknown rule=str_dex str=0 dex=0 level=9", LineReqcheck},
	} {
		if c.got != c.want {
			t.Errorf("got  %q\nwant %q", c.got, c.want)
		}
		if KindOf(c.got) != c.kind {
			t.Errorf("KindOf(%q)=%q want %q", c.got, KindOf(c.got), c.kind)
		}
	}
	for _, l := range []string{"", "merc:", "merc: unknown x=1", "boss: held", "merc: hiredx"} {
		if KindOf(l) != "" {
			t.Errorf("KindOf(%q)", l)
		}
	}
}

func TestKnobsFromDefaults(t *testing.T) {
	k := DefaultKnobs()
	want := Knobs{2, 1, 3, 5, 1, false, true, 10, true, 75, 100, 17, 50, 40, 60, 0, 50, 13, 0, true, 0} // merc.auto 1, revivePursePct 0 (card mercplayer); farm cap 18 -> 17 (no-merc Andariel floor), full-kit reserve 50, budget 40, cooldown 60: job mercrevive2
	if k != want {
		t.Errorf("%+v", k)
	}
}
