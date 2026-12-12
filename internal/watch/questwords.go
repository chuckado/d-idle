package watch

import (
	"strconv"
	"strings"

	"d2lod-bot/internal/questboard"
)

// QuestWords is the finished wording of the quest board for a native client: the video caption and the strip tile
// (kind, label, head, sub), as web/panels/quest-board/panel.js captionOf and stripModel say them. S: ported by reading
// the page, and the fixtures of testdata/quests are the cases. It is stateless: what the page adds from its own memory (a
// hand-in the player just pressed, a local error) is not here, so the strip of a hand-in the player has just tapped
// reads "awaiting" until the next GET says "running". The item-choice words (choice.js titleOf, buttonOf, statusLine,
// lineOf) are served for the strip (kind "choosing") and, per choice, in Choices.
type QuestWords struct {
	Caption string        `json:"caption"`
	Strip   StripWords    `json:"strip"`
	Choices []ChoiceWords `json:"choices,omitempty"`
}

// ChoiceWords is the wording of one item choice (imbue, sockets, personalize): the sheet title, the Journey button, the
// "Waiting for you" status (empty once deferred) and the one-line promise. Same strings as web/panels/quest-board/choice.js.
type ChoiceWords struct {
	Quest  string `json:"quest"`
	Chunk  string `json:"chunk"`
	Title  string `json:"title"`
	Button string `json:"button"`
	Status string `json:"status"`
	Line   string `json:"line"`
}

// StripWords is the strip tile; Kind is one of gone, off, handingin, confirming, failed, awaiting, blocked, held,
// running, countdown, choosing, offer, training, idle.
type StripWords struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
	Head  string `json:"head"`
	Sub   string `json:"sub"`
	// Primary and Secondary are the two button labels of kind "choosing" (the page's "Choose an item" and "Decide later").
	Primary   string `json:"primary,omitempty"`
	Secondary string `json:"secondary,omitempty"`
}

// questsReply is GET /api/quests: the board view unchanged, plus the words.
type questsReply struct {
	questboard.View
	Words QuestWords `json:"words"`
}

var questNum = []string{"no", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen", "twenty"}

func questHumanize(id string) string {
	s := strings.TrimSpace(strings.Join(strings.FieldsFunc(id, func(r rune) bool { return r == '_' || r == '-' }), " "))
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func questLevels(n int) string {
	if n <= 0 {
		return ""
	}
	w := "many"
	if n < len(questNum) {
		w = questNum[n]
	}
	if n == 1 {
		return w + " level to go"
	}
	return w + " levels to go"
}

func questSeconds(n int) string {
	if n < 0 {
		n = 0
	}
	if n == 1 {
		return "1 second"
	}
	return strconv.Itoa(n) + " seconds"
}

func questStep(r *questboard.RunView) string {
	var p []string
	if r.PartCount > 1 && r.PartNo > 0 {
		p = append(p, "part "+strconv.Itoa(r.PartNo)+" of "+strconv.Itoa(r.PartCount))
	}
	if r.StepCount > 1 && r.StepNo > 0 {
		p = append(p, "step "+strconv.Itoa(r.StepNo)+" of "+strconv.Itoa(r.StepCount))
	}
	return strings.Join(p, ", ")
}

func questJoin(parts ...string) string {
	var o []string
	for _, p := range parts {
		if p != "" {
			o = append(o, p)
		}
	}
	return strings.Join(o, ", ")
}

func questWord(w questboard.Word) string {
	switch string(w) {
	case "safe":
		return "safe"
	case "risky":
		return "risky"
	case "too_hard":
		return "too hard"
	}
	return ""
}

func questMode(m string) string {
	switch m {
	case "idle":
		return "Idle in town"
	case "farm":
		return "Farming for loot"
	}
	return "Training"
}

func questCaption(v questboard.View) string {
	if !v.Enabled {
		return ""
	}
	if a := v.Awaiting; a != nil {
		who := a.NPC
		if who == "" {
			who = "the quest giver"
		}
		return a.QuestTitle + ": waiting for you at " + who
	}
	if b := v.Blocked; b != nil {
		return b.QuestTitle + ": stuck"
	}
	r := v.Running
	if r == nil {
		return ""
	}
	step := "starting"
	if r.Step != "" {
		step = strings.ToLower(questHumanize(r.Step))
	}
	s := r.QuestTitle + ": " + step
	if r.NPC != "" {
		s += ", next " + r.NPC
	}
	return s
}

func questStrip(v questboard.View) StripWords {
	if !v.Enabled {
		sub := "Turn on the Quest board in settings: set quests.board to 1"
		if v.Reason != "" && !strings.Contains(strings.ToLower(v.Reason), "quests.board") && !strings.Contains(strings.ToLower(v.Reason), "knob") {
			sub = v.Reason
		}
		return StripWords{"off", "Quest board", "The quest board is off", sub, "", ""}
	}
	who := func(r *questboard.RunView) string {
		if r.NPC != "" {
			return r.NPC
		}
		return "the quest giver"
	}
	if a := v.Awaiting; a != nil {
		if h := v.HandIn; h != nil && h.Quest == a.Quest && h.Chunk == a.Chunk {
			switch h.State {
			case "confirming":
				return StripWords{"confirming", "Handed in", "Handed in to " + who(a) + ". Checking that the game agrees", a.QuestTitle, "", ""}
			case "running":
				return StripWords{"handingin", "Handing in", "Handing in " + a.QuestTitle + "...", "Talking to " + who(a) + ". The picture shows it", "", ""}
			case "failed", "blocked":
				why := h.Reason
				if why == "" {
					why = "the hand-in did not go through"
				}
				return StripWords{"failed", "Hand-in failed", "Could not hand in " + a.QuestTitle, why, "", ""}
			}
		}
		return StripWords{"awaiting", "Waiting for you", who(a) + " is waiting: hand in " + a.QuestTitle, "The hero stands there and waits for your tap", "", ""}
	}
	if b := v.Blocked; b != nil {
		sub := "the step failed"
		if b.Reason != nil && b.Reason.Text != "" {
			sub = b.Reason.Text
		} else if b.Why != "" {
			sub = b.Why
		}
		return StripWords{"blocked", "Stuck", b.QuestTitle + " is stuck", sub, "", ""}
	}
	if r := v.Running; r != nil {
		if r.Reason != nil && r.Reason.Text != "" && r.Reason.Remedy != "none" {
			return StripWords{"held", "On hold", r.QuestTitle + ": on hold", r.Reason.Text, "", ""}
		}
		step := "Starting"
		if r.Step != "" {
			step = questHumanize(r.Step)
		}
		auto := ""
		if r.Auto {
			auto = "started by itself"
		}
		next := ""
		if r.NPC != "" {
			next = "next: " + r.NPC
		}
		sub := questJoin(questStep(r), step, next, auto)
		if sub == "" {
			sub = r.Title
		}
		return StripWords{"running", "Running", "Running: " + r.QuestTitle, sub, "", ""}
	}
	if cd := v.AutoStart.Countdown; cd != nil {
		return StripWords{"countdown", "Starting", cd.QuestTitle + " starts by itself in " + questSeconds(cd.SecondsLeft), "It is safe for your hero. Cancel to wait for your own tap", "", ""}
	}
	if ch := v.Choice; ch != nil && !ch.Deferred && ch.Quest != "" {
		return StripWords{Kind: "choosing", Label: "Waiting for you", Head: choiceTitle(ch.Service), Sub: choiceStatus(*ch) + ". " + choiceLine(*ch),
			Primary: "Choose an item", Secondary: "Decide later"}
	}
	var best *questboard.OfferView
	for i := range v.Offers {
		o := &v.Offers[i]
		if o.Startable && (best == nil || (o.Readiness == "safe" && best.Readiness != "safe")) {
			best = o
		}
	}
	if best != nil {
		head := "Offer: " + best.QuestTitle
		if w := questWord(best.Readiness); w != "" {
			head += ", " + w
		}
		sub := best.Sentence
		if sub == "" && len(best.Reasons) > 0 {
			sub = best.Reasons[0].Text
		}
		if sub == "" {
			sub = best.Title
		}
		return StripWords{"offer", "Offer", head, sub, "", ""}
	}
	if len(v.Offers) > 0 && v.Mode != "idle" {
		hard := v.Offers[0]
		why := hard.Why
		if len(hard.Reasons) > 0 && hard.Reasons[0].Text != "" {
			why = hard.Reasons[0].Text
		}
		if why == "" {
			why = hard.Sentence
		}
		n := hard.LevelsToGo
		if v.Meter != nil && v.Meter.Target == hard.Quest && v.Meter.LevelsToGo != 0 {
			n = v.Meter.LevelsToGo
		}
		sub := questLevels(n)
		if sub == "" {
			sub = why
		}
		if sub == "" {
			sub = "Not ready for it yet"
		}
		head := "Training toward "
		if v.Mode == "farm" {
			head = "Farming before "
		}
		return StripWords{"training", questMode(v.Mode), head + hard.QuestTitle, sub, "", ""}
	}
	sub := "Quests wait for you in the board"
	if len(v.Offers) == 0 {
		sub = "No quest available"
		if v.Next != nil && v.Next.Text != "" {
			if v.Next.Kind == "allDone" {
				sub = v.Next.Text
			} else {
				sub += ". " + v.Next.Text
			}
		}
	}
	return StripWords{"idle", questMode(v.Mode), questMode(v.Mode), sub, "", ""}
}

var (
	choiceTitles  = map[string]string{"imbue": "Choose your imbue", "sockets": "Choose your sockets", "personalize": "Choose an item to personalize"}
	choiceButtons = map[string]string{"imbue": "Use your imbue", "sockets": "Use your sockets", "personalize": "Personalize an item"}
	choiceVerbs   = map[string]string{"imbue": "imbue", "sockets": "add sockets to", "personalize": "personalize"}
)

func choiceOr(m map[string]string, k, def string) string {
	if s := m[k]; s != "" {
		return s
	}
	return def
}

func choiceTitle(service string) string { return choiceOr(choiceTitles, service, "Choose an item") }

func choiceStatus(c questboard.ChoiceView) string {
	if c.Deferred {
		return ""
	}
	switch c.Service {
	case "imbue":
		return "Waiting for you: choose the imbue"
	case "sockets":
		return "Waiting for you: choose the sockets"
	}
	return "Waiting for you: choose an item to personalize"
}

func choiceLine(c questboard.ChoiceView) string {
	if c.Deferred {
		return "Reward unused, you can use it any time."
	}
	who := c.NPC
	if who == "" {
		who = "The NPC"
	}
	return who + " will " + choiceOr(choiceVerbs, c.Service, "use the reward on") + " one item. It happens once and cannot be undone. Nothing is picked for you."
}

func questWordsOf(v questboard.View) QuestWords {
	w := QuestWords{Caption: questCaption(v), Strip: questStrip(v)}
	cs := v.Choices
	if len(cs) == 0 && v.Choice != nil {
		cs = []questboard.ChoiceView{*v.Choice}
	}
	for _, c := range cs {
		w.Choices = append(w.Choices, ChoiceWords{Quest: c.Quest, Chunk: c.Chunk, Title: choiceTitle(c.Service),
			Button: choiceOr(choiceButtons, c.Service, "Choose an item"), Status: choiceStatus(c), Line: choiceLine(c)})
	}
	return w
}
