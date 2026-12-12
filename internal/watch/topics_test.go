package watch

import (
	"strings"
	"testing"
)

func TestTopicsSinceRing(t *testing.T) {
	h := newRig(t, "sorceress").sim.Hub
	start := h.Seq()
	h.Say("one")
	h.mu.Lock()
	h.notifyLocked(TopicHero)
	h.notifyLocked(TopicOrders)
	h.mu.Unlock()
	got := strings.Join(h.topicsSince(start), ",")
	if !strings.Contains(got, "hero") || !strings.Contains(got, "orders") {
		t.Errorf("topics %q", got)
	}
	for i := 0; i < topicRing+2; i++ {
		h.mu.Lock()
		h.notifyLocked(TopicHero)
		h.mu.Unlock()
	}
	if got := strings.Join(h.topicsSince(start), ","); got != "glance,hero,orders" {
		t.Errorf("a gap past the ring names every topic, got %q", got)
	}
}
