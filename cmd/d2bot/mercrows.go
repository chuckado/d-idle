package main

import (
	"encoding/json"
	"fmt"

	"d2lod-bot/internal/merc"
	"d2lod-bot/internal/watch"
)

// The needs-you row of the player-managed mercenary (merc.auto 0, card mercplayer): Kashya's free Rogue is the player's
// order, not the bot's errand. The dead row posts the existing Revive route. There is no merc:hire row: no hire route exists to act on (the hire window reader is a later card), and a row without an action would only nag.

// mercClaimRowID is the row id; the tapper and the page key their taps by it.
const mercClaimRowID = "merc:claim"

// mercDeadRowID is the dead merc's row.
const mercDeadRowID = "merc:dead"

// mercDeadNeed is the row for a dead merc while the bot leaves him to the player (manual) and no request is open, or
// false. The Revive verb is the desk's own route, so the gold bar, cap and reserve stay the policy's.
func mercDeadNeed(manual func() bool, view func() (merc.PlayerView, *mercWire)) (watch.GlanceNeed, bool) {
	if manual == nil || view == nil || !manual() {
		return watch.GlanceNeed{}, false
	}
	v, w := view()
	if w == nil || v.State != "dead" {
		return watch.GlanceNeed{}, false
	}
	if r := v.Request; r != nil && (r.State == merc.ReqQueued || r.State == merc.ReqDoing) {
		return watch.GlanceNeed{}, false
	}
	n := watch.GlanceNeed{ID: mercDeadRowID, Kind: "merc_revive", Sev: "warn",
		Text: fmt.Sprintf("Your mercenary is dead. Revive costs about %d gold; you hold %d.", v.Price, v.Gold)}
	if v.Button.Enabled {
		n.Actions = []watch.GlanceVerb{{Label: "Revive", Post: "/api/merc/revive", Body: json.RawMessage(`{}`)}}
		return n, true
	}
	if v.Need > v.Gold {
		n.Sub = fmt.Sprintf("Need %d more gold.", v.Need-v.Gold)
	} else if v.Button.Reason != "" {
		n.Sub = v.Button.Reason
	}
	return n, true // no verb yet: the button is off, the row still tells why
}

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
			if n, ok := mercDeadNeed(d.MercManual, d.MercView); ok {
				out = append(out, n)
			} else if n, ok := mercClaimNeed(d.MercClaimOffer); ok {
				out = append(out, n) // one merc row at a time: dead beats claim
			}
			return out
		}
	})
}
