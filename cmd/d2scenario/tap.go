package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/scenario"
)

// tapper plays the part of the person on the quest board of the watch screen: it taps Start on the offered chunk of one
// quest and Hand in when the board waits for it, exactly the two taps of a player (V docs/probes/cainl3/poll.py, the
// harness of the unattended Search for Cain run). It reads and writes only the board's own routes (watch.QuestsRoute);
// it never touches game state.
type tapper struct {
	view, answer, token, quest string
	chunks                     map[string]bool // empty: every chunk
	rogueNext                  float64         // no claim-row tap before this virtual second (tapmerc.go)
	client                     *http.Client
	log                        io.Writer
	Taps                       []string  // "start scroll", "handin read" in order
	TapsAt                     []float64 // the bot's virtual second of each tap (RunVirtual); 0 for a wall-clock run
	vnow                       float64
	chose                      map[string]bool   // "quest/chunk" whose item choice was recorded (one tap)
	handing                    string            // "quest/chunk" of a hand-in tap whose button the board still shows: no Start tap meanwhile
	try                        bool              // also press the board's "try" (anyway) button, confirmed
	lastWhy                    map[string]string // per chunk, the last "not startable" line written: a long wait logs each change once
	retryEvery                 float64           // virtual seconds after a park before the player taps "Try again"; 0: a park ends the tapper
	retries                    int               // "Try again" taps made
	parkedAt                   float64           // virtual second the current park was first seen (0: none)
	// A campaign (a quest list or "*") does not end on a park: the player taps Stop on the parked chunk so the board frees
	// up for the next quest, and leaves that chunk alone for a while (card parkedhead).
	skipUntil map[string]float64 // "quest/chunk" -> tapper second until which its Start is not tapped
	stops     map[string]int     // Stop taps per chunk; at tapRetryMax the chunk is skipped for the rest of the run
	stopBase  map[string]int     // stops already spent when the budget was last re-armed (card tapperrearm)
	spentAt   map[string]float64 // tapper second a chunk's stop budget was first seen spent
	spentLvl  map[string]int     // hero level then (0: unknown)
	board     *questboard.Board  // quest definitions: the kind (story, optional, unlock) says which quests a player may give up
	dropped   map[string]bool    // "quest/chunk" of an optional quest given up after tapOptionalParks parks: never tapped again
	t0        time.Time          // wall start, the clock of a run without a readable virtual clock
	// optionalParks: parks after which an optional quest is given up; 0 never (D2SCEN_TAPSKIP, tapSkipFromEnv).
	optionalParks int
}

// tapRetryMax bounds the "Try again" taps of one run: a chunk the hero cannot do stays parked in the end.
const tapRetryMax = 8

// tapOptionalParks is the number of parks after which the player gives up an optional quest (kind "optional" in
// data/questboard): a human who failed the Smith twice goes on with the story instead of paying for a third kit
// (docs/research/earned-hero-broke-2026-12-10.md: 51 and 35 Smith attempts spent 24k gold and the hero never reached
// Andariel solvent). A required (story) quest keeps the tapRetryMax Stops.
const tapOptionalParks = 2

// tapSkipFromEnv reads D2SCEN_TAPSKIP: unset or empty keeps tapOptionalParks, 0 never gives up an optional quest (the
// behaviour before card w-tapskip), N gives up after N parks. Anything else is an error, never a silent default.
func tapSkipFromEnv() (int, error) {
	v := strings.TrimSpace(os.Getenv("D2SCEN_TAPSKIP"))
	if v == "" {
		return tapOptionalParks, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("D2SCEN_TAPSKIP=%q: want a whole number >= 0 (0 = never skip optional quests, unset = %d)", v, tapOptionalParks)
	}
	return n, nil
}

// tapStopHardMax is the overall cap of Stop taps per chunk and run: re-arming never loops past it.
const tapStopHardMax = 40

// tapRearmEveryS is the virtual wait after which a spent stop budget is re-armed without any other trigger (60 minutes).
const tapRearmEveryS = 3600

// tapParkSkipS is how long (tapper seconds) a campaign leaves a chunk it stopped after a park when the scenario sets no
// tap_retry_min: the other quests of the list get the board meanwhile.
const tapParkSkipS = 600

func newTapper(view, answer, token, quest string, chunks []string, log io.Writer) *tapper {
	t := &tapper{view: view, answer: answer, token: token, quest: quest, chunks: map[string]bool{}, client: &http.Client{Timeout: 10 * time.Second}, log: log,
		skipUntil: map[string]float64{}, stops: map[string]int{}, stopBase: map[string]int{}, spentAt: map[string]float64{}, spentLvl: map[string]int{}, t0: time.Now(), optionalParks: tapOptionalParks}
	for _, c := range chunks {
		t.chunks[c] = true
	}
	t.dropped = map[string]bool{}
	t.board, _ = questboard.Load() // a failed load leaves every quest required: the old behaviour
	return t
}

type boardView struct {
	Running *struct {
		Quest, Chunk, State string
	} `json:"running"`
	Awaiting *struct {
		Quest, Chunk, State string
	} `json:"awaiting"`
	Blocked *struct {
		Quest, Chunk, Why string
	} `json:"blocked"`
	// HandIn is the hand-in in flight OR the last one that finished (questboard.HandInView): only running means a
	// dialogue is still on (inFlight); confirming is written after the dialogue ended.
	HandIn *handInView `json:"handIn"`
	Offers []struct {
		Quest, Chunk, Why string
		Startable         bool
	} `json:"offers"`
	History []struct{ Quest, Chunk string } `json:"history"`
	// Choices are the item choices the board waits for (questboard.ChoiceView): the stand-in player picks from Candidates.
	Choices []struct {
		Quest, Chunk, Nonce string
		Candidates          []struct{ Item uint32 }
	} `json:"choices"`
	Quests []struct {
		ID     string
		State  string
		Chunks []struct {
			ID, State, Readiness, Why string
			Action                    *struct {
				Verb     string
				Disabled bool
			} `json:"action"`
		}
	} `json:"quests"`
}

type handInView struct{ Quest, Chunk, State string }

// inFlight says whether the view is a dialogue still going on (scenario.HandInInFlight): the board keeps the last hand-in
// after it ended, so a non-nil view alone is not a hand-in in flight.
func (h *handInView) inFlight() bool { return h != nil && scenario.HandInInFlight(h.State) }

// wants says whether the tapper plays this quest: quest is one id, a comma list in board order, or "*" for every quest of the
// board (a campaign driver: Start on each startable chunk, in the board's own order, until the budget ends).
func (t *tapper) wants(id string) bool {
	if t.quest == "*" {
		return true
	}
	for _, q := range strings.Split(t.quest, ",") {
		if strings.TrimSpace(q) == id {
			return true
		}
	}
	return false
}

func (t *tapper) allowed(chunk string) bool { return len(t.chunks) == 0 || t.chunks[chunk] }

// campaign says whether the tapper plays several quests: a park then does not end it.
func (t *tapper) campaign() bool { return t.quest == "*" || strings.Contains(t.quest, ",") }

// now is the tapper's clock: the bot's virtual second when RunVirtual reads it, else wall seconds since the tapper began.
func (t *tapper) now() float64 {
	if t.vnow > 0 {
		return t.vnow
	}
	return time.Since(t.t0).Seconds()
}

// skipped says whether a campaign leaves this chunk alone after it stopped its park.
func (t *tapper) skipped(quest, chunk string) bool {
	k := quest + "/" + chunk
	return t.dropped[k] || t.spent(k) || t.now() < t.skipUntil[k]
}

// optional says whether the board's definitions mark the quest as optional; title is its name for the log.
func (t *tapper) optional(quest string) (title string, ok bool) {
	if t.board == nil {
		return "", false
	}
	q, err := t.board.Quest(quest)
	if err != nil || q.Kind != "optional" {
		return "", false
	}
	return q.Title, true
}

// spent says whether the chunk's current stop budget is used up (or the hard cap is reached).
func (t *tapper) spent(k string) bool {
	return t.stops[k]-t.stopBase[k] >= tapRetryMax || t.stops[k] >= tapStopHardMax
}

// heroLevel reads the hero's level from the watch view (0: unknown). It is the board's own wake signal (a level change).
func (t *tapper) heroLevel(ctx context.Context) int {
	req, _ := http.NewRequestWithContext(ctx, "GET", t.view+"/api/hero", nil)
	req.Header.Set("Authorization", "Bearer "+t.token)
	resp, err := t.client.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	var h struct{ Level int }
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&h) != nil {
		return 0
	}
	return h.Level
}

// rearm gives a chunk whose stop budget is spent a new budget when the hero levelled up since it was spent, or tapRearmEveryS
// tapper seconds passed (job 20261207-025828-37a37b-47b8c1: Andariel was skipped for the rest of the run while the hero outlevelled
// her). It never exceeds tapStopHardMax stops per chunk. Each re-arm is logged with its reason.
func (t *tapper) rearm(ctx context.Context) {
	lvl := -1
	for k := range t.stops {
		if !t.spent(k) || t.stops[k] >= tapStopHardMax {
			continue
		}
		if lvl < 0 {
			lvl = t.heroLevel(ctx)
		}
		if _, ok := t.spentAt[k]; !ok {
			t.spentAt[k], t.spentLvl[k] = t.now(), lvl
			continue
		}
		reason := ""
		switch {
		case lvl > t.spentLvl[k] && t.spentLvl[k] > 0:
			reason = fmt.Sprintf("level up %d to %d", t.spentLvl[k], lvl)
		case t.now()-t.spentAt[k] >= tapRearmEveryS:
			reason = fmt.Sprintf("%.0f s waited", t.now()-t.spentAt[k])
		}
		if reason == "" {
			continue
		}
		t.stopBase[k] = t.stops[k]
		delete(t.spentAt, k)
		delete(t.skipUntil, k)
		fmt.Fprintf(t.log, "%s stop budget of %s re-armed (%s; %d of %d stops used overall)\n", time.Now().Format("15:04:05"), k, reason, t.stops[k], tapStopHardMax)
	}
}

// stopParked is the player's answer to a parked chunk of a campaign (job 20261206-200220-173a4b-f1fcec: Tools of the Trade
// gave up at 20:19 and held the board, so Andariel read ready and risky with the act gate met for 1.5 h and no Start was ever
// offered). It taps Stop on the parked chunk, which frees the board, and skips that chunk for a while (tap_retry_min, else
// tapParkSkipS); after tapRetryMax stops the chunk is left for the rest of the run.
func (t *tapper) stopParked(ctx context.Context, quest, chunk, why string) string {
	k := quest + "/" + chunk
	if t.now() < t.skipUntil[k] && t.now()-(t.skipUntil[k]-t.skipFor()) < 60 {
		return "" // just stopped: give the board a minute to show it
	}
	t.stops[k]++
	t.skipUntil[k] = t.now() + t.skipFor()
	tap := "stop " + chunk
	if title, ok := t.optional(quest); ok && t.optionalParks > 0 && t.stops[k] >= t.optionalParks {
		t.dropped[k] = true
		fmt.Fprintf(t.log, "%s tap: skipped optional quest %s after %d parks\n", time.Now().Format("15:04:05"), title, t.stops[k])
	}
	fmt.Fprintf(t.log, "%s board parked %s/%s: the player taps Stop and plays the other quests (stop %d of %d, skipped for %.0f s): %s\n", time.Now().Format("15:04:05"), quest, chunk, t.stops[k]-t.stopBase[k], tapRetryMax, t.skipFor(), why)
	fmt.Fprintf(t.log, "%s tap %s: %s\n", time.Now().Format("15:04:05"), tap, t.post(ctx, "/api/quests/"+quest+"/cancel", chunk))
	return tap
}

func (t *tapper) skipFor() float64 {
	if t.retryEvery > 0 {
		return t.retryEvery
	}
	return tapParkSkipS
}

func (t *tapper) get(ctx context.Context) (boardView, error) {
	var v boardView
	req, _ := http.NewRequestWithContext(ctx, "GET", t.view+"/api/quests", nil)
	req.Header.Set("Authorization", "Bearer "+t.token)
	resp, err := t.client.Do(req)
	if err != nil {
		return v, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return v, fmt.Errorf("board: HTTP %d", resp.StatusCode)
	}
	return v, json.NewDecoder(resp.Body).Decode(&v)
}

// getJSON reads one viewer route into out.
func (t *tapper) getJSON(ctx context.Context, path string, out any) error {
	req, _ := http.NewRequestWithContext(ctx, "GET", t.view+path, nil)
	req.Header.Set("Authorization", "Bearer "+t.token)
	resp, err := t.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("%s: HTTP %d", path, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// postRaw posts an empty JSON body to an answer-port route (a needs-row verb) and returns the status line.
func (t *tapper) postRaw(ctx context.Context, path string) string {
	req, _ := http.NewRequestWithContext(ctx, "POST", t.answer+path, strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer "+t.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := t.client.Do(req)
	if err != nil {
		return "error " + err.Error()
	}
	defer resp.Body.Close()
	rb, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
	return fmt.Sprintf("HTTP %d %s", resp.StatusCode, strings.TrimSpace(string(rb)))
}

func (t *tapper) post(ctx context.Context, path, chunk string) string {
	b := map[string]any{"chunk": chunk}
	if strings.HasSuffix(path, "/try") {
		b["confirm"] = true
	}
	body, _ := json.Marshal(b)
	req, _ := http.NewRequestWithContext(ctx, "POST", t.answer+path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+t.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := t.client.Do(req)
	if err != nil {
		return "error " + err.Error()
	}
	defer resp.Body.Close()
	rb, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
	return fmt.Sprintf("HTTP %d %s", resp.StatusCode, strings.TrimSpace(string(rb)))
}

// Step does one poll: it returns the tap it made ("" for none) and whether the board is blocked on the quest (a parked chunk
// is the bot's verdict, the tapper does not retry it).
func (t *tapper) Step(ctx context.Context) (tap string, blocked bool, err error) {
	v, err := t.get(ctx)
	if err != nil {
		return "", false, err
	}
	if t.campaign() {
		t.rearm(ctx)
	}
	if ct := t.claimRogue(ctx); ct != "" {
		t.Taps = append(t.Taps, ct)
		t.TapsAt = append(t.TapsAt, t.vnow)
	}
	if v.Blocked != nil && t.campaign() && t.wants(v.Blocked.Quest) && t.allowed(v.Blocked.Chunk) {
		if tap = t.stopParked(ctx, v.Blocked.Quest, v.Blocked.Chunk, v.Blocked.Why); tap != "" {
			t.Taps = append(t.Taps, tap)
			t.TapsAt = append(t.TapsAt, t.vnow)
		}
		return tap, false, nil
	}
	if v.Blocked != nil && !t.campaign() && v.Blocked.Quest == t.quest {
		if t.retryEvery <= 0 || t.retries >= tapRetryMax || t.vnow <= 0 || !t.allowed(v.Blocked.Chunk) {
			return "", true, nil
		}
		if t.parkedAt == 0 {
			t.parkedAt = t.vnow
			fmt.Fprintf(t.log, "%s board parked %s/%s (virtual %.0f s): the player taps Try again after %.0f s: %s\n", time.Now().Format("15:04:05"), v.Blocked.Quest, v.Blocked.Chunk, t.vnow, t.retryEvery, v.Blocked.Why)
		}
		if t.vnow-t.parkedAt < t.retryEvery {
			return "", false, nil
		}
		t.parkedAt = 0
		t.retries++
		tap = "retry " + v.Blocked.Chunk
		fmt.Fprintf(t.log, "%s tap %s: %s\n", time.Now().Format("15:04:05"), tap, t.post(ctx, "/api/quests/"+v.Blocked.Quest+"/retry", v.Blocked.Chunk))
		t.Taps = append(t.Taps, tap)
		t.TapsAt = append(t.TapsAt, t.vnow)
		return tap, false, nil
	}
	// The tap is the button the row renders: the server's `action` of the part (internal/questboard/desk_action.go), the same
	// one the web panel draws, so a part that shows no button is never tapped and a missing button fails the scenario.
	if t.handing != "" && t.handInPending(v) {
		return "", false, nil // a Start tap now would cancel the hand-in dialogue (necro.act1-stage1, 2026-11-23: 'waiting: context canceled')
	}
	handInBusy := v.HandIn.inFlight()
	if !handInBusy || v.Running == nil && v.Awaiting == nil {
		for _, q := range v.Quests {
			if !t.wants(q.ID) {
				continue
			}
			for _, c := range q.Chunks {
				a := c.Action
				if a != nil && a.Verb == "choose" && !a.Disabled && t.allowed(c.ID) {
					if tap = t.choose(ctx, v, q.ID, c.ID); tap != "" {
						break
					}
					continue
				}
				if a == nil || a.Disabled || !t.allowed(c.ID) || a.Verb != "start" && a.Verb != "handin" && !(t.try && a.Verb == "try") {
					continue
				}
				if a.Verb != "handin" && t.campaign() && t.skipped(q.ID, c.ID) {
					continue
				}
				if a.Verb == "handin" && handInBusy || (a.Verb == "start" || a.Verb == "try") && v.Running != nil {
					continue
				}
				tap = a.Verb + " " + c.ID
				if a.Verb == "handin" {
					t.handing = q.ID + "/" + c.ID
				}
				fmt.Fprintf(t.log, "%s tap %s: %s\n", time.Now().Format("15:04:05"), tap, t.post(ctx, "/api/quests/"+q.ID+"/"+a.Verb, c.ID))
				break
			}
			if tap != "" {
				break
			}
		}
	}
	if tap != "" {
		t.Taps = append(t.Taps, tap)
		t.TapsAt = append(t.TapsAt, t.vnow)
	} else if v.Running == nil && v.Awaiting == nil {
		t.logWhyNot(v)
	}
	return tap, false, nil
}

// choose plays the confirmed pick of the item choice (imbue, sockets, personalize) the board waits for: the first
// candidate of the list the player looked at, with that list's nonce, as the panel's "Choose an item" sheet sends it.
// Without a candidate there is nothing to pick and no tap (the board shows its own "nothing can take it" words).
func (t *tapper) choose(ctx context.Context, v boardView, quest, chunk string) string {
	if t.chose[quest+"/"+chunk] {
		return ""
	}
	for _, ch := range v.Choices {
		if ch.Quest != quest || ch.Chunk != chunk || len(ch.Candidates) == 0 {
			continue
		}
		body, _ := json.Marshal(map[string]any{"chunk": chunk, "item": ch.Candidates[0].Item, "nonce": ch.Nonce, "confirm": true})
		req, _ := http.NewRequestWithContext(ctx, "POST", t.answer+"/api/quests/"+quest+"/choose", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+t.token)
		req.Header.Set("Content-Type", "application/json")
		res := "error"
		if resp, err := t.client.Do(req); err != nil {
			res += " " + err.Error()
		} else {
			rb, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
			resp.Body.Close()
			res = fmt.Sprintf("HTTP %d %s", resp.StatusCode, strings.TrimSpace(string(rb)))
			if resp.StatusCode/100 == 2 { // recorded: the spend runs on its own, tap once (a refusal is retried next poll)
				if t.chose == nil {
					t.chose = map[string]bool{}
				}
				t.chose[quest+"/"+chunk] = true
			}
		}
		tap := "choose " + chunk
		fmt.Fprintf(t.log, "%s tap %s: %s\n", time.Now().Format("15:04:05"), tap, res)
		return tap
	}
	return ""
}

// handInPending reports whether the chunk of the last hand-in tap still reads as waiting for it: its button is still the
// hand-in, or its state says awaiting_handin. Clears the hold once the board has moved on.
func (t *tapper) handInPending(v boardView) bool {
	for _, q := range v.Quests {
		for _, c := range q.Chunks {
			if q.ID+"/"+c.ID != t.handing {
				continue
			}
			if c.State == "awaiting_handin" || c.Action != nil && c.Action.Verb == "handin" && !c.Action.Disabled {
				return true
			}
		}
	}
	t.handing = ""
	return false
}

// logWhyNot writes the board's own reason when the wanted chunk is not startable (state, readiness word, why), once per
// change: a quest that is never offered must say why in the taps log (card andariel1; before it the log stayed silent).
func (t *tapper) logWhyNot(v boardView) {
	for _, q := range v.Quests {
		if !t.wants(q.ID) {
			continue
		}
		for _, c := range q.Chunks {
			if !t.allowed(c.ID) {
				continue
			}
			line := fmt.Sprintf("not startable %s/%s: state %s readiness %q why %q", q.ID, c.ID, c.State, c.Readiness, c.Why)
			for _, o := range v.Offers { // a ready chunk with no button: the offer says what holds it (a parked head, a pause)
				if o.Quest == q.ID && o.Chunk == c.ID && !o.Startable && o.Why != "" {
					line += fmt.Sprintf(" offer %q", o.Why)
				}
			}
			if t.campaign() && t.skipped(q.ID, c.ID) {
				line += " (stopped after a park: skipped for now)"
			}
			if key := q.ID + "/" + c.ID; line != t.lastWhy[key] {
				if t.lastWhy == nil {
					t.lastWhy = map[string]string{}
				}
				t.lastWhy[key] = line
				fmt.Fprintf(t.log, "%s %s\n", time.Now().Format("15:04:05"), line)
			}
		}
	}
}

// Run polls every interval until ctx ends or the board parks the quest.
func (t *tapper) Run(ctx context.Context, interval time.Duration) {
	for ctx.Err() == nil {
		if _, blocked, err := t.Step(ctx); blocked {
			fmt.Fprintf(t.log, "%s board parked the quest\n", time.Now().Format("15:04:05"))
			return
		} else if err != nil && ctx.Err() == nil {
			fmt.Fprintf(t.log, "%s board read failed: %v\n", time.Now().Format("15:04:05"), err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(interval):
		}
	}
}

// VirtualNow reads the bot's virtual clock: GET /api/thoughts "now", in virtual seconds since the bot started (the
// thoughts ladder runs on the env clock, internal/bot/thoughts.go; under lockstep that is game time). U live: that the
// same field advances under the lab d2d the scenarios run on; RunVirtual falls back to the wall clock when it does not.
func (t *tapper) VirtualNow(ctx context.Context) (float64, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", t.view+"/api/thoughts", nil)
	req.Header.Set("Authorization", "Bearer "+t.token)
	resp, err := t.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("thoughts: HTTP %d", resp.StatusCode)
	}
	var v struct {
		Now *float64 `json:"now"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil || v.Now == nil {
		return 0, fmt.Errorf("thoughts: no virtual clock in the reply (%v)", err)
	}
	return *v.Now, nil
}

// RunVirtual evaluates the board on a grid of VIRTUAL time: at the first read of the bot's clock at or after each multiple
// of every (virtual seconds) it does one Step. The wall poll (pollWall) only decides how soon the crossing is noticed, so
// the tap lands at the first grid point after the board offers it, not at a wall-clock instant that is 25 virtual seconds
// to 5 virtual minutes wide (design 2026-11-21 H1). When the clock cannot be read for fallbackWall the tapper falls back
// to the old wall-clock polling and says so in the log (such a run is not a determinism witness).
func (t *tapper) RunVirtual(ctx context.Context, every float64, pollWall, fallbackWall time.Duration) {
	last := time.Now()
	next := every
	for ctx.Err() == nil {
		v, err := t.VirtualNow(ctx)
		switch {
		case err != nil:
			if time.Since(last) > fallbackWall {
				fmt.Fprintf(t.log, "%s virtual clock unreadable for %s (%v): falling back to wall-clock polling\n", time.Now().Format("15:04:05"), fallbackWall, err)
				t.Run(ctx, 5*time.Second)
				return
			}
		default:
			last = time.Now()
			if v >= next {
				t.vnow = v
				if _, blocked, err := t.Step(ctx); blocked {
					fmt.Fprintf(t.log, "%s board parked the quest (virtual %.0f s)\n", time.Now().Format("15:04:05"), v)
					return
				} else if err != nil && ctx.Err() == nil {
					fmt.Fprintf(t.log, "%s board read failed: %v\n", time.Now().Format("15:04:05"), err)
				}
				next = (math.Floor(v/every) + 1) * every
			}
		}
		select {
		case <-ctx.Done():
		case <-time.After(pollWall):
		}
	}
}

// newWatchToken writes a random token file (mode 0600) the bot's --watch-token-file reads, and returns the token.
func newWatchToken(path string) (string, error) {
	f, err := os.Open("/dev/urandom")
	if err != nil {
		return "", err
	}
	defer f.Close()
	b := make([]byte, 24)
	if _, err := io.ReadFull(f, b); err != nil {
		return "", err
	}
	tok := fmt.Sprintf("%x", b)
	return tok, os.WriteFile(path, []byte(tok), 0o600)
}

// apiPollEvery is the pause between the repeats of a call with `until`.
var apiPollEvery = time.Second

// runAPICalls sends the scenario's trigger.api calls to the bot's answer listener, once each in order, writes the
// reply to the taps log and returns the parsed replies for the api_reply assertion. The token is the scenario-local one
// of newWatchToken. A {{...}} in a path or body is resolved just before the call (scenario.Resolver): a seeded vault
// record from vaultIDs, a backpack or worn item from GET /api/inventory of the viewer listener view. A placeholder that
// cannot be resolved sends nothing and records a reply with code "template", so the assertion on it fails with the reason.
func runAPICalls(ctx context.Context, base, view, token string, calls []scenario.APICall, vaultIDs []string, log io.Writer) []scenario.APIReply {
	client := &http.Client{Timeout: 10 * time.Second}
	start := time.Now()
	var out []scenario.APIReply
	for i, c := range calls {
		select {
		case <-ctx.Done():
			return out
		case <-time.After(time.Until(start.Add(time.Duration(c.After) * time.Second))):
		}
		method := c.Method
		if method == "" {
			method = "POST"
		}
		path, body, err := resolveCall(ctx, client, view, token, c, vaultIDs)
		if err != nil {
			fmt.Fprintf(log, "%s api %s %s: not sent: %v\n", time.Now().Format("15:04:05"), method, c.Path, err)
			out = append(out, scenario.APIReply{Index: i, Path: c.Path, Code: "template", Reason: err.Error()})
			continue
		}
		b, _ := json.Marshal(body)
		root := base
		if c.Listener == "view" {
			root = view
		}
		status := 0
		var rb []byte
		until := time.Now().Add(time.Duration(c.WithinS) * time.Second)
		for {
			req, _ := http.NewRequestWithContext(ctx, method, root+path, bytes.NewReader(b))
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", "application/json")
			resp, derr := client.Do(req)
			if derr != nil {
				err = derr
				break
			}
			err = nil
			status = resp.StatusCode
			rb, _ = io.ReadAll(io.LimitReader(resp.Body, 64<<10))
			resp.Body.Close()
			if c.Satisfied(rb) || !time.Now().Before(until) || ctx.Err() != nil {
				break
			}
			select {
			case <-ctx.Done():
			case <-time.After(apiPollEvery):
			}
		}
		if err != nil {
			fmt.Fprintf(log, "%s api %s %s: error %v\n", time.Now().Format("15:04:05"), method, path, err)
			if status == 0 { // nothing answered at all; with `until`, the last answer the bot gave before it ended stands
				continue
			}
		}
		short := strings.TrimSpace(string(rb))
		if len(short) > 300 {
			short = short[:300]
		}
		fmt.Fprintf(log, "%s api %s %s: HTTP %d %s\n", time.Now().Format("15:04:05"), method, path, status, short)
		rep := parseReply(i, path, status, rb)
		if json.Valid(rb) {
			rep.Body = rb
		}
		out = append(out, rep)
	}
	return out
}

// resolveCall substitutes the placeholders of one call; the inventory is read only when a placeholder needs it, and read
// again for up to 20 s while the item is not there yet (the desk is bound a little after the bot starts).
func resolveCall(ctx context.Context, client *http.Client, view, token string, c scenario.APICall, vaultIDs []string) (string, map[string]any, error) {
	r := scenario.Resolver{VaultIDs: vaultIDs}
	need := scenario.NeedsInventory(c.Body)
	needVer := scenario.NeedsVaultVer(c.Body)
	deadline := time.Now().Add(20 * time.Second)
	for {
		status := 0
		if need {
			req, _ := http.NewRequestWithContext(ctx, "GET", view+"/api/inventory", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			if resp, err := client.Do(req); err == nil {
				r.Inventory, _ = io.ReadAll(io.LimitReader(resp.Body, 4<<20))
				status = resp.StatusCode
				resp.Body.Close()
			}
		}
		if needVer { // the version of the vault now, for a tab move planned against it
			req, _ := http.NewRequestWithContext(ctx, "GET", view+"/api/vault?limit=1", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			if resp, err := client.Do(req); err == nil {
				b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
				resp.Body.Close()
				if v, ok := scenario.JSONPath(b, "tabs.version"); ok {
					if f, isNum := v.(float64); isNum {
						ver := uint64(f)
						r.VaultVer = &ver
					}
				}
			}
		}
		path, err := r.ResolveString(c.Path)
		if err == nil {
			var body map[string]any
			if body, err = r.ResolveBody(c.Body); err == nil {
				return path, body, nil
			}
		}
		if !(need || needVer) || time.Now().After(deadline) || ctx.Err() != nil {
			return "", nil, fmt.Errorf("%w (GET /api/inventory: HTTP %d, %d bytes)", err, status, len(r.Inventory))
		}
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
}

// playCapResumeEvery is the stand-in player's Resume cadence in virtual seconds: env D2SCEN_PLAYCAP_RESUME_S, default 600
// (10 game minutes against the shipped 60 minute play-time cap, which counts the lockstep clock; the cap value lives in
// data/playcap/playcap.json). 0 turns the stand-in off. Card m4relaunch, ADR 0036 item 7.
func playCapResumeEvery() float64 {
	if v := os.Getenv("D2SCEN_PLAYCAP_RESUME_S"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 {
			return f
		}
	}
	return 600
}

// Resume taps the dashboard's Resume button (POST /api/playcap/resume), a player action that restarts the play-time cap
// clock. A scenario run has no player, so the board tapper stands in (the same stand-in as macsoak.sh SOAK_TAP_S). It is a
// legal player input, not a write to game state.
func (t *tapper) Resume(ctx context.Context) string {
	body := strings.NewReader("{}")
	req, _ := http.NewRequestWithContext(ctx, "POST", t.answer+"/api/playcap/resume", body)
	req.Header.Set("Authorization", "Bearer "+t.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := t.client.Do(req)
	if err != nil {
		return "error " + err.Error()
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 300))
	return fmt.Sprintf("HTTP %d", resp.StatusCode)
}

// RunResume taps Resume each time the bot's virtual clock has advanced by every seconds since the last tap (every <= 0: never).
func (t *tapper) RunResume(ctx context.Context, every float64, pollWall time.Duration) {
	if every <= 0 {
		return
	}
	next := every
	for ctx.Err() == nil {
		if v, err := t.VirtualNow(ctx); err == nil && v >= next {
			fmt.Fprintf(t.log, "%s playcap resume (virtual %.0f s): %s\n", time.Now().Format("15:04:05"), v, t.Resume(ctx))
			next = v + every
		}
		select {
		case <-ctx.Done():
		case <-time.After(pollWall):
		}
	}
}
