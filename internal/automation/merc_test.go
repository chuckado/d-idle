package automation

import (
	"strings"
	"testing"
	"time"

	unlockdata "d2lod-bot/data/unlocks"
	"d2lod-bot/internal/quest"
)

func andarielWord(norm, nm uint16) quest.Reader {
	ms := &quest.MapSource{Ev: quest.EvSave}
	ms.Set(0, quest.AndarielQuest, norm)
	ms.Set(1, quest.AndarielQuest, nm)
	return quest.NewReader(ms)
}

// Card mercplayer: Mercenary care is earned at the Andariel kill on Normal, lays merc.auto and the purse share, and nothing
// else; a fresh hero, and a hero with only Baal's word, do not have it.
func TestAutoMercUnlocksAtAndarielOnNormal(t *testing.T) {
	g, _ := gateFor(t, "Anna", false)
	if active(g)["auto_merc"] {
		t.Fatal("a fresh hero has mercenary care")
	}
	if _, err := g.Observe(baalWords(false, false), false, time.Unix(1e9, 0)); err != nil || active(g)["auto_merc"] {
		t.Fatalf("an empty Baal word unlocked it: %v", err)
	}
	// Nightmare's word alone does not unlock the Normal feat
	if _, err := g.Observe(andarielWord(0, 0x0001), false, time.Unix(1e9, 0)); err != nil || active(g)["auto_merc"] {
		t.Fatalf("Nightmare Andariel unlocked the Normal feat: %v", err)
	}
	// the kill sets the reward-pending bit (0x0002), the Warriv talk bit 0
	added, err := g.Observe(andarielWord(0x0002, 0), false, time.Unix(1e9, 0))
	if err != nil || len(added) != 1 || added[0].Boss != "andariel" {
		t.Fatalf("observe: %v %v", added, err)
	}
	a := active(g)
	if !a["auto_merc"] || a["auto_quests"] || a["auto_equip"] {
		t.Fatalf("active %v", a)
	}
	k := g.Knobs()
	if k["merc.auto"] != 1 || k["merc.revivePursePct"] <= 0 || len(k) != 2 {
		t.Errorf("knobs %v", k)
	}
	if ok, _ := g.SetSwitch("auto_merc", false); !ok || g.Knobs()["merc.auto"] != 0 {
		t.Errorf("the hero's switch does not turn it off: %v", g.Knobs())
	}
}

func TestAutoMercAccountScope(t *testing.T) {
	g, led := gateFor(t, "Newbie", false)
	for _, h := range []string{"A", "B", "C"} {
		if _, err := g.ObserveAs(h, andarielWord(0x8001, 0), false, time.Unix(1e9, 0)); err != nil {
			t.Fatal(err)
		}
	}
	_ = led
	if !active(g)["auto_merc"] {
		t.Fatal("three heroes with the feat did not unlock it for the account")
	}
}

func TestCatalogAcceptsAndarielAndRejectsUnknownBosses(t *testing.T) {
	cat, err := Shipped()
	if err != nil {
		t.Fatal(err)
	}
	if a, ok := cat.Find("auto_merc"); !ok || a.Feat.Boss != "andariel" || a.Feat.Difficulty != 0 {
		t.Fatalf("catalog row: %+v %v", a, ok)
	}
	bad := strings.Replace(string(unlockdata.AutomationsJSON), `"boss": "andariel"`, `"boss": "diablo"`, 1)
	if _, err := Parse([]byte(bad)); err == nil || !strings.Contains(err.Error(), "unsupported feat") {
		t.Errorf("unknown boss accepted: %v", err)
	}
}
