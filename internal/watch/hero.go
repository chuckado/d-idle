package watch

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/telemetry"
)

// GET /api/hero: the command centre of the watch screen (docs/ui-design-system.md section 15.2) in one read-only
// reply: who the hero is and how it is (vitals, gold), what it does now with the current order and the next ones,
// and the Why card's three lines. Everything comes from what the bot already reports (GoalsOrders.OnStatus, the order
// list, the whyline, the inventory desk for gold); nothing here reaches the bot.

const (
	HeroRoute  = "/api/hero"
	heroSchema = "watch.hero/1"
)

// HeroView is the /api/hero reply. Pointers are null when the bot has not reported the value.
type HeroView struct {
	Schema     string    `json:"schema"`
	Known      bool      `json:"known"`
	Name       string    `json:"name,omitempty"`
	Class      string    `json:"class,omitempty"`
	Level      int       `json:"level,omitempty"`
	Difficulty string    `json:"difficulty,omitempty"`
	Area       string    `json:"area,omitempty"`
	Life       int       `json:"life"`
	MaxLife    int       `json:"maxLife"`
	Mana       int       `json:"mana"`
	MaxMana    int       `json:"maxMana"`
	XP         int64     `json:"xp"`
	XPLevel    int64     `json:"xpLevel"`   // experience at the start of this level (0 when unknown)
	XPNext     int64     `json:"xpNext"`    // experience at the next level (0 when unknown)
	XPPct      *float64  `json:"xpPct"`     // progress through this level
	XPPerHour  *float64  `json:"xpPerHour"` // experience per hour since the first sample; null while it builds up
	Gold       *int      `json:"gold"`
	StashGold  *int      `json:"stashGold"`
	State      string    `json:"state"`
	StateLabel string    `json:"stateLabel"`
	Activity   string    `json:"activity"`
	Goal       *HeroGoal `json:"goal"`
	Queue      []string  `json:"queue"`
	Why        HeroWhy   `json:"why"`
	// Stats is null until the bot reports it (SetHeroStatsSource); added for the hero stats tile (TASK-284).
	Stats *HeroStats `json:"stats"`
	// Explored is the roam coverage of the current zone (additive, absent in town or without a roaming backend).
	Explored *HeroExplored `json:"explored,omitempty"`
	// Ether is the wallet chip ("Ether 35"), present only while loot.vault is on and the account has a wallet (SetEtherSource).
	Ether string `json:"ether,omitempty"`
	// Plan is the build the hero follows (additive; absent while no plan table is known).
	Plan *HeroPlan `json:"plan,omitempty"`
}

// HeroExplored is how much of the zone the roam visited: Pct is whole percent, Threshold the share (bot.exploredPct)
// at which a clear run moves on.
type HeroExplored struct {
	Visited   int `json:"visited"`
	Total     int `json:"total"`
	Pct       int `json:"pct"`
	Threshold int `json:"threshold"`
	// Reset is the share at which the farm loop takes a fresh game (bot.farmResetPct); absent while the loop is off.
	Reset int `json:"reset,omitempty"`
}

// ExploredSource reads the zone coverage for /api/hero (ok false: none).
type ExploredSource func() (visited, total, pct, threshold int, ok bool)

// SetFarmResetSource sets where /api/hero reads the farm loop's reset share from (0 or nil: off, the key is left out).
func (h *Hub) SetFarmResetSource(f func() int) { h.mu.Lock(); h.farmReset = f; h.mu.Unlock() }

// SetExploredSource sets where /api/hero reads the explored share from (nil: the key is left out).
func (h *Hub) SetExploredSource(f ExploredSource) { h.mu.Lock(); h.explored = f; h.mu.Unlock() }

// HeroStats are the hero's defences: the resistances as the game shows them and, when the readiness model is on, its
// light for the area the hero is in. Defense and damage are optional (uic3).
type HeroStats struct {
	Resists   HeroResists    `json:"resists"`
	Readiness *HeroReadiness `json:"readiness"`
	// The four fields below are additive (uic3) and each is absent when the backend does not read it; a value is never
	// made up. Defense is stat 31 (U live: docs/survival/power.md), Damage the stat 21/22 sum of the items and skills
	// (the weapon's own base damage is not in it).
	Attrs   *HeroAttrs  `json:"attrs,omitempty"`
	Defense *int        `json:"defense,omitempty"`
	Damage  *HeroDamage `json:"damage,omitempty"`
	// Stamina, MaxStamina and AttackRating (herostatapi) follow the same rule: absent, never zero, when not read.
	// AttackRating is the raw stat 19 without the dexterity share (U: it can differ from the character screen).
	Stamina      *int `json:"stamina,omitempty"`
	MaxStamina   *int `json:"maxStamina,omitempty"`
	AttackRating *int `json:"attackRating,omitempty"`
}

// HeroAttrs are the four attributes as the character panel shows them (base plus gear).
type HeroAttrs struct {
	Str    int `json:"str"`
	Dex    int `json:"dex"`
	Vit    int `json:"vit"`
	Energy int `json:"energy"`
}

// HeroDamage is the damage range the stat list carries (min and max, both from stats 21 and 22).
type HeroDamage struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

// HeroResists are the four resistances in percent.
type HeroResists struct {
	Fire   int `json:"fire"`
	Cold   int `json:"cold"`
	Light  int `json:"light"`
	Poison int `json:"poison"`
}

// HeroReadiness is the readiness light (docs/readiness.md) for the hero's own area: green, amber or red, and the
// first reason when it is not green.
type HeroReadiness struct {
	Light  string `json:"light"`
	Area   string `json:"area,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// HeroStatsSource reports the hero's defences; ok is false while they are not read.
type HeroStatsSource func() (HeroStats, bool)

// SetHeroStatsSource sets where /api/hero reads the stats block from (nil: the block stays null).
func (h *Hub) SetHeroStatsSource(f HeroStatsSource) { h.mu.Lock(); h.stats = f; h.mu.Unlock() }

// SetEtherSource gives the Hero tile its wallet chip; f returns "" while there is no wallet.
func (h *Hub) SetEtherSource(f func() string) { h.mu.Lock(); h.etherChip = f; h.mu.Unlock() }

// HeroGoal is the order under way.
type HeroGoal struct {
	Text    string   `json:"text"`
	Pct     *float64 `json:"pct"`     // share of the order's minutes gone; null for an order without a limit
	LeftMin *int     `json:"leftMin"` // minutes left
	Kills   int      `json:"kills"`
	XP      int64    `json:"xp"`
}

// HeroWhy is the Why card: the reason now, what would change it, what comes next.
type HeroWhy struct {
	Code   string `json:"code,omitempty"`
	Now    string `json:"now"`
	Change string `json:"change"`
	Next   string `json:"next"`
}

// xpRateWarm is how long XP/h waits for its first reading; a rate over seconds is noise.
const xpRateWarm = 2 * time.Minute

//go:embed whychange.json
var whyChangeJSON []byte

var whyChange = sync.OnceValue(func() map[string]string {
	var t struct {
		Codes map[string]string `json:"codes"`
	}
	if err := json.Unmarshal(whyChangeJSON, &t); err != nil {
		panic("watch: whychange.json: " + err.Error())
	}
	return t.Codes
})

// GoldSource reports the gold on the hero and in the stash; ok is false while it is not known.
type GoldSource func() (gold, stash int, ok bool)

// SetGoldSource sets where /api/hero reads gold from (the inventory desk in the bot; nil: unknown).
func (h *Hub) SetGoldSource(f GoldSource) { h.mu.Lock(); h.gold = f; h.mu.Unlock() }

// Hero builds the /api/hero reply.
func (h *Hub) Hero() HeroView {
	up := h.Uptime()
	ov := h.OrdersView()
	h.mu.Lock()
	hi, gold, stats, expl, fr, chip, planTable := h.hero, h.gold, h.stats, h.explored, h.farmReset, h.etherChip, h.planTable
	from, fromT, seen, now := h.xpFrom, h.xpFromT, h.xpSeen, h.cfg.Clock.Now()
	h.mu.Unlock()
	v := HeroView{Schema: heroSchema, Known: hi.Known || hi.Class != "", Name: safeText(hi.Name, 40), Class: hi.Class, Level: hi.Level,
		Difficulty: hi.Difficulty, Area: hi.Area, Life: hi.Life, MaxLife: hi.MaxLife, Mana: hi.Mana, MaxMana: hi.MaxMana,
		XP: hi.XP, XPNext: hi.XPNext, State: up.State, StateLabel: up.Label, Activity: hi.Activity, Queue: []string{}}
	if chip != nil {
		v.Ether = chip()
	}
	if planTable != nil {
		v.Plan = PlanForTable(planTable(), hi.Class)
	}
	if lo, ok := telemetry.DefaultExpForLevel(hi.Level); ok {
		v.XPLevel = int64(lo)
		if v.XPNext == 0 {
			if hi, ok := telemetry.DefaultExpForLevel(hi.Level + 1); ok {
				v.XPNext = int64(hi)
			}
		}
	}
	if v.XPNext > v.XPLevel && v.XP >= v.XPLevel {
		p := float64(int(1000*float64(v.XP-v.XPLevel)/float64(v.XPNext-v.XPLevel))) / 10
		v.XPPct = &p
	}
	if el := (now - fromT).Hours(); seen && el >= xpRateWarm.Hours() && hi.XP > from {
		r := float64(int(float64(hi.XP-from) / el))
		v.XPPerHour = &r
	}
	if gold != nil {
		if g, s, ok := gold(); ok {
			v.Gold, v.StashGold = &g, &s
		}
	}
	if stats != nil {
		if s, ok := stats(); ok {
			if s.Readiness != nil {
				r := *s.Readiness
				r.Area, r.Reason = safeText(r.Area, 60), safeText(r.Reason, 160)
				s.Readiness = &r
			}
			v.Stats = &s
		}
	}
	if expl != nil {
		if vis, tot, pct, th, ok := expl(); ok && tot > 0 {
			v.Explored = &HeroExplored{Visited: vis, Total: tot, Pct: pct, Threshold: th}
			if fr != nil {
				v.Explored.Reset = fr()
			}
		}
	}
	for _, o := range ov.Orders {
		switch o.State {
		case OrderActive:
			g := &HeroGoal{Text: o.Text, Kills: o.Kills, XP: o.XPGained}
			if o.Minutes > 0 && o.StartedAt > 0 {
				gone := (ov.Now - o.StartedAt) / 60
				p := min(100, max(0, float64(int(1000*gone/float64(o.Minutes)))/10))
				left := max(0, int(float64(o.Minutes)-gone+0.5))
				g.Pct, g.LeftMin = &p, &left
			}
			v.Goal = g
		case OrderQueued:
			if len(v.Queue) < 3 {
				v.Queue = append(v.Queue, o.Text)
			}
		}
	}
	v.Why = h.heroWhy(v)
	return v
}

func (h *Hub) heroWhy(v HeroView) HeroWhy {
	cur, params := h.why.Detail()
	w := HeroWhy{Code: cur.Code, Now: cur.Text}
	if w.Now == "" && v.Activity != "" {
		w.Now = v.Activity + "."
	}
	if t := whyChange()[cur.Code]; t != "" {
		ok := true
		for k := range strings.SplitSeq(t, "{") {
			name, _, closed := strings.Cut(k, "}")
			if closed && params[name] == "" {
				ok = false
			}
		}
		if ok {
			for k, p := range params {
				t = strings.ReplaceAll(t, "{"+k+"}", safeText(p, whyParamMax))
			}
			w.Change = t
		}
	}
	switch {
	case len(v.Queue) > 0:
		w.Next = "Next: " + v.Queue[0] + "."
	case v.Goal != nil && v.Goal.LeftMin != nil:
		w.Next = fmt.Sprintf("Then the plan again (about %d min left).", *v.Goal.LeftMin)
	case v.Goal == nil:
		w.Next = "No order: following its plan."
	}
	return w
}

func (h *Hub) heroHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, h.Hero()) }
}

// goldFromInventory reads gold from the inventory desk's view (cmd/d2bot binds an internal/invdesk.Desk, whose view
// carries gold and stashGold). The gold is at most one inventory TTL plus one build old.
func goldFromInventory(a *InvAPI) GoldSource {
	return func() (int, int, bool) {
		// never build the inventory view here: /api/hero must answer at once (invapi.go viewNoWait)
		b := a.viewNoWait()
		if b == nil {
			return 0, 0, false
		}
		var g struct {
			Gold      *int `json:"gold"`
			StashGold int  `json:"stashGold"`
		}
		if json.Unmarshal(b, &g) != nil || g.Gold == nil {
			return 0, 0, false
		}
		return *g.Gold, g.StashGold, true
	}
}
