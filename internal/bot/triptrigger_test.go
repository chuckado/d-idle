package bot

import (
	"fmt"
	"testing"
	"time"
)

// Card andlog: the `town trip` line carries the trigger values, so trips per virtual hour and their causes count from the log.
func TestTripTriggerKV(t *testing.T) {
	g := newRig(t)
	s := beltSnap(0, 0)
	s.Player.Gold = 123
	kv := g.r.tripTriggerKV(s, 90*time.Second)
	m := map[string]any{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i].(string)] = kv[i+1]
	}
	for _, k := range []string{"life", "gold", "heal", "beltMP", "tome", "resupplyPotions", "area", "inTown", "sinceLastTripSec"} {
		if _, ok := m[k]; !ok {
			t.Errorf("missing %s in %v", k, kv)
		}
	}
	if fmt.Sprint(m["gold"]) != "123" || fmt.Sprint(m["sinceLastTripSec"]) != "90" {
		t.Errorf("values %v", m)
	}
}
