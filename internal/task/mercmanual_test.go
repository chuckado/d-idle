package task

import "testing"

// Card mercplayer: World.MercManual (merc.auto 0) takes the claim and World.MercNoHire (merc.autoHire 0) every hire step out of the bot's hands; the player's
// claim order (MercClaimAsked) puts the claim back. A caster and a melee hero see the same.
func TestMercManualSilencesClaimAndHireSteps(t *testing.T) {
	for _, caster := range []bool{true, false} {
		base := World{Act: 1, Caster: caster, Difficulty: "normal", Items: map[string]int{},
			Quests: map[string]QuestState{QBurial: {Stage: StageCleared, Ev: EvMemory}}}
		if !ClaimNeeded(base) {
			t.Fatalf("caster %v: the automatic claim must stay needed", caster)
		}
		manual := base
		manual.MercManual = true
		if ClaimNeeded(manual) {
			t.Errorf("caster %v: claim needed with merc.auto 0 and no order", caster)
		}
		manual.MercClaimAsked = true
		if !ClaimNeeded(manual) {
			t.Errorf("caster %v: the player's order did not bring the claim back", caster)
		}
		for act, nodes := range map[int]func() []Node{2: mercNodes, 3: merc3Nodes, 5: merc5Nodes} {
			w := base
			w.Act = act
			need := func(w World) bool {
				ok, _ := nodes()[0].Step.Need(w)
				return ok
			}
			if !need(w) {
				t.Errorf("caster %v act %d: the hire step must stay needed with merc.auto 1", caster, act)
			}
			w.MercManual = true
			if !need(w) {
				t.Errorf("caster %v act %d: merc.auto 0 alone must not silence the hire (merc.autoHire does)", caster, act)
			}
			w.MercNoHire = true
			if need(w) {
				t.Errorf("caster %v act %d: hire needed with merc.autoHire 0", caster, act)
			}
		}
	}
}
