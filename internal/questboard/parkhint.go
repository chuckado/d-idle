package questboard

import "strings"

// ParkHintGeneric is the text when the board has nothing to name.
const ParkHintGeneric = "tap Start on a quest, or any order, to send the hero on"

const parkHintTail = "Tap Start on it, or give any order, to send the hero on."

// ParkHint is the line under the "Parked" row: the quest the board would send the hero on next, in the quest data's own
// words (blurb), or when nothing is on offer what the nearest quest waits for. It falls back to ParkHintGeneric. Display only.
func (d *Desk) ParkHint() string {
	v := d.View()
	if !v.Enabled {
		return ParkHintGeneric
	}
	return parkHint(v, func(id string) string {
		q, err := d.b.Quest(id)
		if err != nil {
			return ""
		}
		return q.Blurb
	})
}

func parkHint(v View, blurb func(id string) string) string {
	for _, o := range v.Offers {
		if !o.Startable {
			continue
		}
		what := strings.TrimSpace(blurb(o.Quest))
		if what == "" {
			what = o.Title + "."
		}
		return "Next: " + o.QuestTitle + ". " + what + " " + parkHintTail
	}
	if v.Next != nil && v.Next.Kind != NextUnknown && v.Next.Text != "" {
		return v.Next.Text + ". Give any order to send the hero on."
	}
	return ParkHintGeneric
}

// noReadySuffix frames the hold text of a quest whose chunks are not ready (autoCandidate).
const noReadySuffix = " has no ready chunk ("

// NoReadyHold is the title of the quest the auto-start holds back because it has no ready chunk, and the board's own
// reason; ok is false while no such hold is set. Display only.
func (d *Desk) NoReadyHold() (title, why string, ok bool) {
	x, _ := d.cfg.Exec()
	if x == nil {
		return "", "", false
	}
	return noReadyHold(x.AutoState().Why)
}

func noReadyHold(held string) (title, why string, ok bool) {
	title, rest, ok := strings.Cut(held, noReadySuffix)
	if !ok || !strings.HasSuffix(rest, ")") {
		return "", "", false
	}
	return title, strings.TrimSuffix(rest, ")"), true
}
