package questboard

import (
	"strings"
	"testing"
)

// Card bosscap: failed slices on an optional quest end in a gold cap that survives the park, lifts with levels or Try again,
// and never applies to a story quest. Two classes.

func capRig(t *testing.T, class string, fails int) *rig {
	t.Helper()
	r := newRigSM(t, class, 6, true)
	r.x.o.Auto.SpendCap, r.x.o.Auto.SpendRelevel = fails, 2
	r.x.ax.lastIn.Level = 6
	if err := r.x.Accept(den, clr); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestSpendCapAfterFailedSlicesOnAnOptionalQuest(t *testing.T) {
	for _, class := range smClasses {
		t.Run(class, func(t *testing.T) {
			r := capRig(t, class, 3)
			if r.x.SpendCapped() {
				t.Fatal("capped before any failure")
			}
			r.f.Script = []StepResult{{StepFailed, "kit short", ""}, {StepFailed, "kit short 2", ""}}
			r.tick(2)
			if r.x.SpendCapped() {
				t.Fatal("capped under the limit")
			}
			r.f.Script = []StepResult{{StepFailed, "kit short 3", ""}}
			r.tick(1)
			if !r.x.SpendCapped() {
				t.Fatal("not capped at the limit")
			}
			plan, _, _ := r.x.st.Load()
			if why := plan.spendHold(r.x.o.Auto, "normal", den, 6); !strings.Contains(why, "gave up after 3") {
				t.Fatalf("the board would retry it by itself: %q", why)
			}
			// the count survives the player's Cancel
			if err := r.x.Cancel(den, clr); err != nil {
				t.Fatal(err)
			}
			plan, _, _ = r.x.st.Load()
			if plan.spendHold(r.x.o.Auto, "normal", den, 6) == "" {
				t.Fatal("a Cancel reset the count")
			}
			// two levels lift it
			if plan.spendHold(r.x.o.Auto, "normal", den, 8) != "" {
				t.Fatal("two levels did not lift the cap")
			}
			// Try again clears it
			r.x.Unblock(den, clr)
			plan, _, _ = r.x.st.Load()
			if plan.spendOf("normal", den) != nil {
				t.Fatal("Try again kept the count")
			}
		})
	}
}

func TestSpendCapIgnoresStoryQuestsAndZero(t *testing.T) {
	for _, class := range smClasses {
		t.Run(class, func(t *testing.T) {
			r := capRig(t, class, 0) // 0: the cap is off
			r.f.Script = []StepResult{{StepFailed, "a", ""}, {StepFailed, "b", ""}, {StepFailed, "c", ""}}
			r.tick(3)
			if r.x.SpendCapped() {
				t.Fatal("capped with the knob at 0")
			}
			b := r.x.b
			for _, q := range b.Quests() {
				if q.Kind != "story" {
					continue
				}
				r.x.noteSpendFail(q.ID)
				plan, _, _ := r.x.st.Load()
				if plan.spendOf("normal", q.ID) != nil {
					t.Fatalf("story quest %s counted", q.ID)
				}
				return
			}
			t.Skip("no story quest in the data")
		})
	}
}

func gaveUpRow(v View) *NeedRow {
	for i := range v.Needs {
		if v.Needs[i].ID == "quest:gaveup:"+den {
			return &v.Needs[i]
		}
	}
	return nil
}

// A capped optional quest raises one Needs-you row whose Try again is the ordinary retry route; the route lifts the cap.
func TestGaveUpNeedsRowAndTryAgain(t *testing.T) {
	for _, class := range smClasses {
		t.Run(class, func(t *testing.T) {
			r := capRig(t, class, 2)
			d := r.desk(nil)
			if gaveUpRow(d.View()) != nil {
				t.Fatal("row before any failure")
			}
			r.f.Script = []StepResult{{StepFailed, "kit short", ""}, {StepFailed, "kit short 2", ""}}
			r.tick(2)
			if err := r.x.Cancel(den, clr); err != nil { // the cap survives a Stop and the quest is no longer blocked
				t.Fatal(err)
			}
			d.invalidate()
			row := gaveUpRow(d.View())
			if row == nil {
				t.Fatalf("no gave-up row: %+v", d.View().Needs)
			}
			if !strings.Contains(row.Text, "Gave up on") || !strings.Contains(row.Text, "after 2 tries") ||
				len(row.Actions) != 1 || row.Actions[0].Label != "Try again" || row.Actions[0].Post != QuestRoute(den, "retry") {
				t.Fatalf("row: %+v", row)
			}
			if rp := d.Retry(den, ""); !rp.OK {
				t.Fatalf("Try again refused: %+v", rp)
			}
			if gaveUpRow(d.View()) != nil || r.x.SpendCapped() {
				t.Fatal("Try again left the row or the cap")
			}
		})
	}
}
