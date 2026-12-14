package watch

import (
	"fmt"
	"strconv"
	"strings"
)

// Additive watch API 1.6 (docs/contracts/watch-api/vq.md section "1.6"): the glance verdict, the topics return, automation
// and unlocks, and the death records of /api/return. Nothing here changes an older field.

const (
	TopicReturn     = "return"
	TopicAutomation = "automation"
	TopicUnlocks    = "unlocks"
)

// Glance verdict words.
const (
	VerdictGoingWell = "going_well"
	VerdictCheck     = "check"
	VerdictNeedsYou  = "needs_you"
	VerdictUnknown   = "unknown"
)

// glanceVerdict folds the needs rows and the five lights into one word and one sentence. Anything waiting for the player
// is needs_you; else a warn or bad light is check; else all-ok lights are going_well; with no known light it is unknown.
func glanceVerdict(needs []GlanceNeed, h GlanceHealth) (word, reason string) {
	if n := len(needs); n > 0 {
		first := needs[0].Text
		if n == 1 {
			return VerdictNeedsYou, safeText("One thing waits for you: "+first, glanceTextMax)
		}
		return VerdictNeedsYou, safeText(fmt.Sprintf("%d things wait for you, first: %s", n, first), glanceTextMax)
	}
	names := []struct {
		name string
		l    GlanceLight
	}{{"Life", h.Life}, {"Gear", h.Gear}, {"Readiness", h.Readiness}, {"Merc", h.Merc}, {"Supplies", h.Supplies}}
	known, ok := 0, 0
	var worst, warn *struct {
		name string
		l    GlanceLight
	}
	for i := range names {
		switch names[i].l.Light {
		case "ok":
			known++
			ok++
		case "warn":
			known++
			if warn == nil {
				warn = &names[i]
			}
		case "bad":
			known++
			if worst == nil {
				worst = &names[i]
			}
		}
	}
	pick := worst
	if pick == nil {
		pick = warn
	}
	switch {
	case pick != nil:
		s := pick.name + ": " + pick.l.Word
		if pick.l.Detail != "" {
			s = pick.name + ": " + pick.l.Detail
		}
		return VerdictCheck, safeText(s, glanceTextMax)
	case known == 0:
		return VerdictUnknown, "No health reading yet."
	}
	return VerdictGoingWell, fmt.Sprintf("%d of 5 health lights are ok and nothing waits for you.", ok)
}

// Len is the number of events kept; the return topic's probe reads it without copying the log.
func (l *AwayLog) Len() int {
	if l == nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.evs)
}

// returnVersion fingerprints what /api/return shows without a look: the event count and the waiting rows.
func (f *Fun) returnVersion() string {
	var b strings.Builder
	b.WriteString(strconv.Itoa(f.Away.Len()))
	for _, w := range f.returnWaiting() {
		b.WriteString("|" + w.Kind + ":" + w.Text)
	}
	return b.String()
}

// unlocksVersion fingerprints the opened entries of the ladder.
func unlocksVersion(u *Unlocks) string {
	var b strings.Builder
	for _, s := range u.Engine.States("") {
		if s.Open {
			b.WriteString(s.ID + ",")
		}
	}
	return b.String()
}

// automationVersion fingerprints the lock state and switches of every automation.
func automationVersion(d AutomationDesk) string {
	return fmt.Sprintf("%v", d.Statuses())
}

// AddAutomationProbe announces the automation topic when a status or switch changes.
func (h *Hub) AddAutomationProbe(d AutomationDesk) {
	if d != nil {
		h.AddProbe(TopicAutomation, func() string { return automationVersion(d) })
	}
}

// DeathRecord is one item of ReturnData.DeathRecords. Every field except T and Cause is absent when no source knows it;
// nothing is guessed. The belt and the active order at the moment of death are not recorded anywhere today (U), so the
// shape leaves them out until an event carries them.
type DeathRecord struct {
	T         float64         `json:"t"`
	Wall      int64           `json:"wall,omitempty"` // unix seconds, when the event carries it
	Cause     string          `json:"cause"`          // the sentence of ReturnData.Deaths
	Monster   string          `json:"monster,omitempty"`
	Area      string          `json:"area,omitempty"`
	AreaID    int             `json:"areaId,omitempty"`
	Level     int             `json:"level,omitempty"`     // the last level-up event before the death
	LastFight *DeathFight     `json:"lastFight,omitempty"` // the fight-feed record that ended within deathLookback before it
	Potions   []string        `json:"potions,omitempty"`   // potions drunk in the lookback window, in order
	Decisions []DeathDecision `json:"decisions,omitempty"` // the journal lines of the window (the decision ring), oldest first
}

// DeathFight is an AwayClose event shortly before a death.
type DeathFight struct {
	LifePct int    `json:"lifePct,omitempty"`
	Potions int    `json:"potions,omitempty"`
	Sec     int    `json:"sec,omitempty"`
	Damage  int    `json:"damage,omitempty"`
	Left    string `json:"left,omitempty"`
}

// DeathDecision is one journal line shortly before a death.
type DeathDecision struct {
	T    float64 `json:"t"`
	Kind string  `json:"kind"`
	Text string  `json:"text"`
}

const (
	deathLookback = 120.0 // seconds before a death that count as "just before"
	deathDecMax   = 5
)

// buildDeathRecords makes the records of the deaths in evs from existing events and journal lines only.
func buildDeathRecords(evs, all []AwayEvent, journal []JournalLine) []DeathRecord {
	out := []DeathRecord{}
	for _, e := range evs {
		if e.Kind != AwayDeath {
			continue
		}
		r := DeathRecord{T: e.T, Wall: e.Wall, Cause: deathCause(e), Monster: e.Monster, Area: e.Area, AreaID: e.AreaID, Level: e.Level}
		for _, p := range all {
			if p.T > e.T {
				continue
			}
			switch {
			case p.Kind == AwayLevel && p.Level > 0 && e.Level == 0:
				r.Level = p.Level
			case p.Kind == AwayClose && e.T-p.T <= deathLookback:
				r.LastFight = &DeathFight{LifePct: p.LifePct, Potions: p.Potions, Sec: p.Sec, Damage: p.Damage, Left: p.Left}
			case p.Kind == AwayPotion && e.T-p.T <= deathLookback && p.Potion != "":
				r.Potions = append(r.Potions, p.Potion)
			}
		}
		for _, l := range journal {
			if l.T <= e.T && e.T-l.T <= deathLookback {
				r.Decisions = append(r.Decisions, DeathDecision{T: l.T, Kind: l.Kind, Text: safeText(l.Text, glanceTextMax)})
			}
		}
		if n := len(r.Decisions); n > deathDecMax {
			r.Decisions = r.Decisions[n-deathDecMax:]
		}
		out = append(out, r)
	}
	return out
}
