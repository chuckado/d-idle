package watch

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"sync"

	"d2lod-bot/internal/questboard"
)

// The quest board routes (docs/questboard.md "API"; slice S4 of docs/design/quest-board-2026-11-16.md):
//
//	GET  /api/quests                  the board: offers with readiness words, the running chunk, hand-in, mode, history
//	POST /api/quests/<id>/start       accept the CURRENT chunk of a quest (body {} or {"chunk":"<id>"})
//	POST /api/quests/<id>/handin      the hand-in tap (202: the dialogue runs on the bot loop; read the result from GET)
//	POST /api/quests/<id>/choose      the player's item pick for an imbue, sockets or personalize reward (202; needs confirm:true and the nonce of View.Choice)
//	POST /api/quests/<id>/choose/cancel  clear a recorded pick that has not started
//	POST /api/quests/<id>/choose/skip    "Decide later": defer the pick, the reward stays unspent (never consumes it)
//	POST /api/quests/<id>/cancel      stop an accepted chunk
//	POST /api/quests/<id>/retry       clear the park of a blocked chunk
//	POST /api/quests/<id>/auto        {"on": true|false} the opt-in to start this quest by itself when it is safe (slice S8)
//	POST /api/quests/away/dismiss     clear the "while you were away" card
//	POST /api/quests/mode             {"mode":"train|idle|farm"} (stored; the modes act from slice S6)
//
// The POSTs sit on the answer listener behind the same gate as every control route (policyGate: origin list, token,
// JSON only, small body). Every reply carries `ok`; a refusal carries `code` and `reason` in words, and a repeated press
// is `ok` with `already`. The page reads state back from the GET, never from a reply.

const (
	QuestsRoute     = "/api/quests"
	QuestsPrefix    = "/api/quests/"
	QuestsModeRoute = "/api/quests/mode"
)

// QuestsDesk is what the routes need from the board (questboard.Desk).
type QuestsDesk interface {
	View() questboard.View
	Start(quest, chunk string) questboard.Reply
	StartAnyway(quest, chunk string) questboard.Reply
	HandIn(quest, chunk string) questboard.Reply
	Choose(quest, chunk string, item uint32, nonce string) questboard.Reply
	ChooseCancel(quest, chunk string) questboard.Reply
	ChooseSkip(quest, chunk string) questboard.Reply
	Cancel(quest, chunk string) questboard.Reply
	Retry(quest, chunk string) questboard.Reply
	SetMode(mode string) questboard.Reply
	SetAuto(quest string, on bool) questboard.Reply
	DismissAway() questboard.Reply
	Record(questboard.AuditEvent)
}

// QuestsAPI holds the desk once it exists (it is late-bound like the other desks).
type QuestsAPI struct {
	mu sync.Mutex
	d  QuestsDesk
}

func NewQuestsAPI() *QuestsAPI { return &QuestsAPI{} }

func (a *QuestsAPI) Bind(d QuestsDesk) { a.mu.Lock(); a.d = d; a.mu.Unlock() }

// version fingerprints what a quest panel shows that is not a clock reading (no history, strip or meter), the probe of the
// "quests" event topic. U: a field of these that changes every tick would make the topic fire on every pass.
func (a *QuestsAPI) version() string {
	d := a.desk()
	if d == nil {
		return ""
	}
	v := d.View()
	b, _ := json.Marshal([]any{v.Enabled, v.Paused, v.Mode, v.AutoStart, v.Offers, v.Quests, v.Running, v.Awaiting, v.Choice, v.Choices, v.Blocked, v.HandIn, v.Needs})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:8])
}

func (a *QuestsAPI) desk() QuestsDesk { a.mu.Lock(); defer a.mu.Unlock(); return a.d }

// Handler serves the viewer GET.
func (a *QuestsAPI) Handler() http.Handler {
	return readOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != QuestsRoute {
			http.NotFound(w, r)
			return
		}
		d := a.desk()
		if d == nil {
			writeJSON(w, http.StatusServiceUnavailable, policyReply{Code: "off", Error: "the quest board is not available yet"})
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		v := d.View()
		writeJSON(w, 200, questsReply{View: v, Words: questWordsOf(v)})
	}))
}

type questBody struct {
	Chunk string `json:"chunk"`
	Mode  string `json:"mode"`
	On    *bool  `json:"on"`
	// Confirm is the second tap of a Stop; only recorded, a missing flag does not refuse.
	Confirm bool `json:"confirm"`
	// Item and Nonce are the pick of choose: the unit id from View.Choice and its nonce (a changed list refuses list_changed).
	Item  uint32 `json:"item"`
	Nonce string `json:"nonce"`
}

// PostHandler serves the actions under /api/quests/.
func (a *QuestsAPI) PostHandler(o AnswerOptions) http.Handler {
	return http.HandlerFunc(func(w0 http.ResponseWriter, r *http.Request) {
		w := &statusWriter{ResponseWriter: w0, code: http.StatusOK}
		ev := questboard.AuditEvent{Path: safePath(r.URL.Path), Remote: remoteClass(r.RemoteAddr), Agent: agentFamily(r.UserAgent())}
		var rep questboard.Reply
		var d QuestsDesk
		ran := false
		defer func() {
			ev.Status, ev.OK, ev.Already, ev.Code, ev.Reason = w.code, rep.OK, rep.Already, rep.Code, rep.Reason
			if ev.Action == "" {
				return
			}
			logQuestAction(ev)
			if d != nil && ran {
				d.Record(ev)
			}
		}()
		rest := strings.TrimPrefix(r.URL.Path, QuestsPrefix)
		parts := strings.Split(rest, "/")
		isMode := rest == "mode"
		isAway := rest == "away/dismiss"
		switch {
		case isMode:
			ev.Action = "mode"
		case isAway:
			ev.Action = "dismiss"
		case len(parts) == 2:
			ev.Action, ev.Quest = safeID(parts[1]), safeID(parts[0])
		case len(parts) == 3 && parts[1] == "choose" && (parts[2] == "cancel" || parts[2] == "skip"):
			ev.Action, ev.Quest = "choose_"+parts[2], safeID(parts[0])
			parts = []string{parts[0], "choose_" + parts[2]}
		}
		if !isMode && !isAway && (len(parts) != 2 || parts[0] == "" || parts[1] == "") {
			writeJSON(w, http.StatusNotFound, policyReply{Code: "route", Error: "no such quest route"})
			return
		}
		if !isMode && !isAway {
			switch parts[1] {
			case "start", "try", "handin", "cancel", "retry", "auto", "choose", "choose_cancel", "choose_skip":
			default:
				writeJSON(w, http.StatusNotFound, policyReply{Code: "route", Error: "no such quest action"})
				return
			}
		}
		var b questBody
		if !policyGate(o, w, r, &b) {
			return
		}
		ev.Chunk, ev.Confirm = safeID(b.Chunk), b.Confirm
		if isMode {
			ev.Chunk = safeID(b.Mode)
		}
		if dd := a.desk(); dd != nil {
			d = dd
		} else {
			writeJSON(w, http.StatusServiceUnavailable, policyReply{Code: "off", Error: "the quest board is not available yet"})
			return
		}
		switch {
		case isMode:
			if b.Mode == "" {
				writeJSON(w, http.StatusBadRequest, policyReply{Code: "body", Error: `send {"mode": "train"}, "idle" or "farm"`})
				return
			}
			rep = d.SetMode(b.Mode)
		case isAway:
			rep = d.DismissAway()
		case parts[1] == "auto":
			if b.On == nil {
				writeJSON(w, http.StatusBadRequest, policyReply{Code: "body", Error: `send {"on": true} or {"on": false}`})
				return
			}
			rep = d.SetAuto(parts[0], *b.On)
		case parts[1] == "start":
			rep = d.Start(parts[0], b.Chunk)
		case parts[1] == "try":
			// the owner's try-anyway start (ADR 0030, amended 2026-11-24): same auth as Start (policyGate above), never in a
			// measured run, and only with the second tap that stated the risk
			ev.Action = "start"
			switch {
			case os.Getenv("D2BOT_RUN") != "":
				rep = questboard.Reply{Code: "measured_run", Reason: "A measured run never takes an override.", Status: http.StatusConflict}
			case !b.Confirm:
				rep = questboard.Reply{Code: "confirm", Reason: "Try anyway needs the second tap. " + questboard.TryRisk, Status: http.StatusBadRequest}
			default:
				rep = d.StartAnyway(parts[0], b.Chunk)
				ev.Why = "override: try anyway"
				if rep.Override != "" {
					ev.Why += " (refused: " + rep.Override + ")"
				}
			}
		case parts[1] == "handin":
			rep = d.HandIn(parts[0], b.Chunk)
		case parts[1] == "choose":
			// permanent and one-time: the second tap (confirm) and the nonce of the list the player looked at are both required
			switch {
			case !b.Confirm:
				rep = questboard.Reply{Code: questboard.CodeConfirmNeeded, Reason: "Choosing is permanent and happens once; send confirm: true after the player confirmed.", Status: http.StatusBadRequest}
			case b.Item == 0 || b.Nonce == "":
				rep = questboard.Reply{Code: "body", Reason: `send {"chunk": "...", "item": <unit id>, "nonce": "...", "confirm": true}`, Status: http.StatusBadRequest}
			default:
				rep = d.Choose(parts[0], b.Chunk, b.Item, b.Nonce)
			}
		case parts[1] == "choose_cancel":
			rep = d.ChooseCancel(parts[0], b.Chunk)
		case parts[1] == "choose_skip":
			rep = d.ChooseSkip(parts[0], b.Chunk)
		case parts[1] == "cancel":
			rep = d.Cancel(parts[0], b.Chunk)
		default:
			rep = d.Retry(parts[0], b.Chunk)
		}
		ran = true
		code := rep.Status
		if code == 0 {
			code = http.StatusOK
		}
		writeJSON(w, code, rep)
	})
}

// GlanceQuest is the quest strip of the video card: the current chunk, its step and the NPC (additive, absent
// while the board is off or nothing is accepted).
type GlanceQuest struct {
	Quest string `json:"quest"`
	Title string `json:"title"`
	Chunk string `json:"chunk"`
	Part  string `json:"part,omitempty"`
	State string `json:"state"`
	Step  string `json:"step,omitempty"`
	NPC   string `json:"npc,omitempty"`
}
