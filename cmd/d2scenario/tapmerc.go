package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// mercClaimNeedID is the needs row of Kashya's free Rogue (cmd/d2bot/mercrows.go). With merc.auto 0 the claim is the
// player's verb, so a run with no player (scenario, soak) must tap it like one: it is the "Take her" button of the page.
const mercClaimNeedID = "merc:claim"

// claimRogue taps the "Take her" verb when the glance lists the claim row: the stand-in player of a measured run takes
// the free Rogue after Blood Raven, as a real player does (card earnedrogue). It returns the tap or "". One try per
// virtual 5 minutes, so a refused order (a merc appeared meanwhile) is not hammered.
func (t *tapper) claimRogue(ctx context.Context) string {
	if t.vnow > 0 && t.vnow < t.rogueNext {
		return ""
	}
	var g struct {
		Needs []struct {
			ID      string `json:"id"`
			Actions []struct {
				Post string          `json:"post"`
				Body json.RawMessage `json:"body"`
			} `json:"actions"`
		} `json:"needs"`
	}
	if err := t.getJSON(ctx, "/api/glance", &g); err != nil {
		return ""
	}
	for _, n := range g.Needs {
		if n.ID != mercClaimNeedID || len(n.Actions) == 0 || !strings.HasPrefix(n.Actions[0].Post, "/api/merc/") {
			continue
		}
		t.rogueNext = t.vnow + 300
		fmt.Fprintf(t.log, "%s tap claim rogue: %s\n", time.Now().Format("15:04:05"), t.postRaw(ctx, n.Actions[0].Post))
		return "claim rogue"
	}
	return ""
}
