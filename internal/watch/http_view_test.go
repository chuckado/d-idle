package watch

import (
	"strings"
	"testing"
)

// A change of the pluggable needs rows names the glance topic, with no clock and no sleep: ProbeEvery is zero and the
// probe pass is called by hand. On code without the probe the second pass names nothing and the test fails at run time.
func TestNeedsChangeBumpsGlanceTopic(t *testing.T) {
	for _, build := range []string{"sorceress", "paladin"} {
		t.Run(build, func(t *testing.T) {
			old := ProbeEvery
			ProbeEvery = 0
			t.Cleanup(func() { ProbeEvery = old })
			h := newRig(t, build).sim.Hub
			rows := []GlanceNeed{{ID: "a", Kind: "x", Sev: "info", Text: "one"}}
			h.SetGlanceSources(GlanceSources{Needs: func() []GlanceNeed { return rows }})
			h.ViewHandler() // mounts the probe; calling again must not add a second one
			h.ViewHandler()
			h.PollProbes() // records the starting version
			at := h.Seq()
			h.PollProbes()
			if got := h.topicsSince(at); len(got) != 0 {
				t.Fatalf("unchanged needs announced %v", got)
			}
			rows = append(rows, GlanceNeed{ID: "b", Kind: "x", Sev: "warn", Text: "two"})
			h.PollProbes()
			if got := strings.Join(h.topicsSince(at), ","); got != TopicGlance {
				t.Errorf("topics after a needs change: %q, want glance", got)
			}
			if h.Seq() != at+1 {
				t.Errorf("seq moved by %d, want 1", h.Seq()-at)
			}
		})
	}
}
