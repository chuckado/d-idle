package bot

import (
	"testing"

	"d2lod-bot/internal/env"
	"d2lod-bot/internal/task"
)

// Matrix row 4: the quest board's Act 2 hire step (Greiz) follows merc.autoHire through Runner.mercNoHire, which fills
// World.MercNoHire. merc.auto 0 alone (the packaged app before the Andariel unlock) leaves autoHire at its default 0, so the step
// is not needed; only an explicit merc.autoHire 1 brings it back. The step itself is the real handler, not a copy.
func TestAct2HireStepFollowsRunnerNoHire(t *testing.T) {
	steps := task.Handler(task.QMercAct2)
	if len(steps) == 0 {
		t.Fatal("no Act 2 mercenary handler")
	}
	for _, caster := range []bool{false, true} {
		for _, auto := range []int{0, 1} {
			tn := env.DefaultTuning()
			tn.Merc.Auto = auto
			r := &Runner{e: &env.Env{Tune: &tn}}
			w := task.World{Act: 2, Caster: caster, Difficulty: "normal", Items: map[string]int{}}
			w.MercManual, w.MercNoHire = r.mercManual(), r.mercNoHire()
			if need, _ := steps[0].Step.Need(w); need {
				t.Errorf("caster %v merc.auto %d: the Act 2 hire is needed with the default merc.autoHire", caster, auto)
			}
			tn.Merc.AutoHire = 1
			w.MercNoHire = r.mercNoHire()
			if need, _ := steps[0].Step.Need(w); !need {
				t.Errorf("caster %v merc.auto %d: merc.autoHire 1 did not bring the hire back (the test would pass for any tuning)", caster, auto)
			}
		}
	}
}
