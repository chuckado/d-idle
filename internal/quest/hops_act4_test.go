package quest

import "testing"

// The A4->A5 hop clicks Tyrael's portal object 566 after his talk (V run decomp73 Q7-Q10).
func TestHopA4A5ClicksObject566(t *testing.T) {
	h, ok := HopFor(4)
	if !ok {
		t.Fatal("no Act 4 hop")
	}
	pick, use, wait := -1, -1, -1
	for i, s := range h.Steps {
		switch s.Kind {
		case KPick:
			pick = i
		case KUseObject:
			if s.Obj == ObjHarrogath {
				use = i
			}
		case KWaitArea:
			wait = i
		}
	}
	if !(pick >= 0 && pick < use && use < wait) {
		t.Fatalf("want KPick < KUseObject(%d) < KWaitArea, got %d %d %d", ObjHarrogath, pick, use, wait)
	}
}
