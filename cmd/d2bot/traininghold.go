package main

import (
	"fmt"
	"strings"

	"d2lod-bot/internal/task"
	"d2lod-bot/internal/watch"
)

// Training row: while the quest board holds a quest back because the road guard is closed on level grounds, the hero keeps
// farming and the dashboard says why, with the guard's own numbers (task.RouteLevelClosed). An info row without actions; it
// clears with the hold or when the guard opens.

func init() {
	glanceExtra = append(glanceExtra, func(src *watch.GlanceSources, d glanceDeps) {
		if d.Quests == nil || d.RouteLevel == nil {
			return
		}
		prev := src.Needs
		src.Needs = func() []watch.GlanceNeed {
			var out []watch.GlanceNeed
			if prev != nil {
				out = prev()
			}
			if qd := d.Quests(); qd != nil {
				if title, why, ok := qd.NoReadyHold(); ok {
					if lv, closed := d.RouteLevel(); closed {
						if n, ok := trainingNeed(title, why, lv); ok {
							out = append(out, n)
						}
					}
				}
			}
			return out
		}
	})
}

// trainingNeed words the hold; ok is false when the board's reason is not the road guard.
func trainingNeed(title, boardWhy string, lv task.RouteLevel) (watch.GlanceNeed, bool) {
	if !strings.Contains(boardWhy, "route guard") {
		return watch.GlanceNeed{}, false
	}
	text := fmt.Sprintf("Training: %s opens at clvl %d (you are clvl %d)", title, lv.Floor, lv.Level)
	return watch.GlanceNeed{ID: "training:" + title, Kind: "info", Sev: "info", Text: text, Actions: []watch.GlanceVerb{}}, true
}
