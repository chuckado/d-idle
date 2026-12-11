package main

import (
	"encoding/json"

	"d2lod-bot/internal/watch"
)

// The needs-you row of the player-managed mercenary (merc.auto 0, card mercplayer): Kashya's free Rogue is the player's
// order, not the bot's errand. Other rows (dead, hire) are later cards of the spec.

// mercClaimRowID is the row id; the tapper and the page key their taps by it.
const mercClaimRowID = "merc:claim"

// mercClaimNeed is the row, or false when the free Rogue is not on offer.
func mercClaimNeed(offer func() bool) (watch.GlanceNeed, bool) {
	if offer == nil || !offer() {
		return watch.GlanceNeed{}, false
	}
	return watch.GlanceNeed{ID: mercClaimRowID, Kind: "merc_hire", Sev: "info",
		Text: "Kashya offers a free Rogue for killing Blood Raven. Take her now?",
		Sub:  "Hiring any mercenary first forfeits her. Once you tap, the hero walks to Kashya at the next safe moment.",
		Actions: []watch.GlanceVerb{
			{Label: "Take her", Post: "/api/merc/claim", Body: json.RawMessage(`{}`)},
		}}, true
}

func init() {
	glanceExtra = append(glanceExtra, func(src *watch.GlanceSources, d glanceDeps) {
		prev := src.Needs
		src.Needs = func() []watch.GlanceNeed {
			var out []watch.GlanceNeed
			if prev != nil {
				out = prev()
			}
			if n, ok := mercClaimNeed(d.MercClaimOffer); ok {
				out = append(out, n)
			}
			return out
		}
	})
}
