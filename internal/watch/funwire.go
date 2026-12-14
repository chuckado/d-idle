package watch

import (
	"d2lod-bot/internal/charsel"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/currency"
	"d2lod-bot/internal/decide"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/lootrules"
	"d2lod-bot/internal/unlock"
)

// The wiring of the fun loop (TASK-127 return screen, TASK-129 tally strip, TASK-130 Codex; docs/return-screen.md,
// docs/tally-strip.md, docs/codex.md "Wiring"). Fun is what the bot builds once and feeds with every goals event;
// ServeOptions.Fun mounts its routes on the two listeners.

// Charter is the price of an order above the zone range, as the order sheet shows it.
type Charter struct {
	Area  string `json:"area"`
	Price int64  `json:"price"`
	Text  string `json:"text"`
}

// OrderPlacer takes an order with the charter sink in front of it; TallyStrip is the shipped one.
type OrderPlacer interface {
	PlaceOrder(r OrderRequest, approve bool) (Order, currency.Quote, error)
}

type placerBox struct{ p OrderPlacer }

// SetOrderPlacer routes POST /api/orders through p (nil: straight to Give, the default).
func (h *Hub) SetOrderPlacer(p OrderPlacer) {
	if p == nil {
		h.placer.Store(nil)
		return
	}
	h.placer.Store(&placerBox{p})
}

// place gives an order, through the charter sink when one is set. The Charter is returned for any priced order.
func (h *Hub) place(r OrderRequest, approve bool) (Order, *Charter, error) {
	b := h.placer.Load()
	if b == nil {
		o, err := h.Give(r)
		return o, nil, err
	}
	o, q, err := b.p.PlaceOrder(r, approve)
	if !approve && q.Price > 0 && errors.Is(err, currency.ErrCharterNeeded) {
		// the hero says it once in the journal when a map order asks for a charter (the 402 carries the same numbers)
		h.Say(decide.AboveRangeWarning(q.Min, q.Max, q.Level, q.Price))
	}
	var ch *Charter
	if q.Price > 0 {
		ch = &Charter{Area: q.Area, Price: q.Price, Text: q.Text}
	}
	return o, ch, err
}

// FunConfig builds a Fun. Hub is required; every other part is optional and a missing part leaves its route off
// (the return screen then shows the placeholder of that section).
type FunConfig struct {
	Hub     *Hub
	Visit   *Visit  // nil: in memory
	Speed   float64 // virtual seconds per wall second (Config.Speed)
	Notes   NotesSink
	Rules   []string        // visible rules shown on the return screen ("ladder runewords: on"); nil: none
	Quests  func() []string // quest board park lines (questboard.Desk.ParkLines); nil: no quests section
	Advice  func() []string // runeword and cube advice lines (items.advisor); nil: no advice section
	Strip   *TallyStrip     // nil: /api/tally says tally is off
	Codex   *decide.Codex
	Table   *decide.Firsts
	Clock   decide.Clock
	Tracker func(class string) (*decide.Tracker, error) // builds the Tracker once the hero's class is known
	// Policy turns the chores policy sheet on (TASK-128): the table and, for options that set knobs, the tuner's edit.
	Policy *PolicyConfig
	// Proposals turns the zone proposals on (TASK-131): the proposer, the clock and the bot's facts. Intro is filled from
	// the Codex when it is left nil and a Codex is wired.
	Proposals *ProposalConfig
	// Alerts turns alerts and pings on (TASK-162): rules table, outbound setting (off by default). nil: the alerts are
	// on only if the ladder has the row "alerts", with the shipped rules and no outbound channel.
	Alerts *AlertsConfig
	// Risk turns the hero risk meter on (TASK-159) when the ladder also has the row "risk"; the bot supplies the facts.
	Risk *RiskConfig
	// OrderQueue turns the order queue on (TASK-161) when the ladder has its slot rows.
	OrderQueue *OrderQueueConfig
	// OrderLoop turns the Loop order on (docs/loop-order.md) when the ladder has the row "orderloop".
	OrderLoop *OrderLoopConfig
	// Unlock turns the unlock ladder on (TASK-153): the engine of the profile (unlock.Open). nil: no ladder, no routes.
	Unlock *unlock.Engine
	// Difficulty turns the opt-in difficulty hop section and its POST on (difficultydesk.go); nil: no section, no route.
	Difficulty *DifficultyConfig
	// Hall turns the Hall of Fame and the retire question on (TASK-135). StatePath "" keeps the state next to the ledger.
	Hall *HallConfig
	// Monsters gives the bestiary its type, attack pattern and resists (TASK-158). nil: cards carry the flavour only.
	Monsters MonsterTables
	// BestiaryPath keeps the kill counts of the bestiary across restarts ("" = in memory). With Monsters set, kinds the
	// table lacks are skipped and named in Fun.Errors (not fatal).
	BestiaryPath string
	// OnboardingPath keeps the welcome card and checklist state (state/onboarding.json, keyed by hero); "" = in memory.
	OnboardingPath string
}

// PolicyConfig is what the sheet needs from the process: the table (decide.ShippedPolicy) and the knob path (nil: options
// that set knobs are refused with a clear error, rule-only options work).
type PolicyConfig struct {
	Table *decide.PolicyTable
	Knobs KnobSetter
}

// Fun connects the three pieces to one running bot. Safe for concurrent use.
type Fun struct {
	Hub    *Hub
	Away   *AwayLog
	Return ReturnConfig
	Strip  *TallyStrip
	Policy *PolicySheet // nil: the sheet is off
	// ZoneClear is the zone clear settings API (zoneclear.go); nil: off.
	ZoneClear *ZoneClear
	// Proposals is nil when zone proposals are off.
	Proposals *ProposalDesk
	// Unlocks is nil when the unlock ladder is off.
	Unlocks *Unlocks
	// Difficulty is nil when the difficulty hop is not wired.
	Difficulty *DifficultyConfig
	// Hall is nil when the Hall of Fame is off.
	Hall *HallDesk
	// Chronicle is nil unless the ladder has the Chronicle rows (TASK-154).
	Chronicle *Chronicle
	// Voice is nil unless the ladder has the row "voice" (TASK-155).
	Voice *Voice
	// Quests is nil unless the ladder has the row "questlog" (TASK-156).
	Quests *QuestLog
	// Hints is nil unless the policy sheet is on (TASK-197); its row "questhints" decides whether it speaks.
	Hints *QuestHints
	// Risk is nil unless the ladder has the row "risk" and FunConfig.Risk is set (TASK-159).
	Risk *RiskMeter
	// Readiness serves GET /api/readiness (internal/readiness, TASK-218), read-only; set it before Serve, nil: no route.
	Readiness http.Handler
	// Danger serves GET /api/danger (internal/danger, survival slice S-A), read-only; nil: no route.
	Danger http.Handler
	// Queue is nil unless FunConfig.OrderQueue is set and the ladder has the slot rows (TASK-161).
	Queue *OrderQueue
	// Loop is nil unless FunConfig.OrderLoop is set and the ladder has the row "orderloop"; bind its repair desk with Loop.Bind.
	Loop *OrderLoop
	// Bestiary is nil unless the ladder has the rows "bestiary" and "bestiary_resists" (TASK-158).
	Bestiary *Bestiary
	// Atlas is nil unless the ladder has the row "atlas" (TASK-160).
	Atlas *Atlas
	// Alerts is nil unless the ladder has the row "alerts" or FunConfig.Alerts is set (TASK-162).
	Alerts *Alerts
	// Pacts mounts the Pact routes (pactapi.go); set it before Serve, nil: no routes.
	Pacts *PactAPI
	// Inventory mounts the inventory page routes (invapi.go); set it before Serve, nil: no routes.
	Inventory *InvAPI
	// Skills mounts the read-only skill tree page (skillsapi.go, docs/skilltrees.md); nil: no routes.
	Skills *SkillsAPI
	// Art mounts /api/art and /watch/art/<key>.png (artapi.go); set it before Serve, nil: no routes, the page keeps its drawn cells.
	Art *ArtAPI
	// Repair mounts the gear condition and Repair now routes (repairapi.go); set it before Serve, nil: no routes.
	Repair *RepairAPI
	// Pause mounts GET and POST /api/pause (pauseapi.go); nil: no routes.
	Pause *PauseAPI
	// PlayCap mounts GET /api/playcap and POST /api/playcap/resume (playcapapi.go) and counts every accepted answer-listener
	// POST as a player action for the play-time cap; nil: no routes, nothing counted.
	PlayCap *PlayCapAPI
	// Recall mounts GET and POST /api/recall (recallapi.go); nil: no routes.
	Recall *RecallAPI
	// Labels mounts GET and POST /api/labels (labelsapi.go); nil: no routes.
	Labels *LabelsAPI
	// Reset mounts GET and POST /api/reset (resetapi.go); nil: no routes.
	Reset *ResetAPI
	// Support mounts the support bundle routes (supportapi.go, docs/support-bundle.md); nil: no routes.
	Support *SupportAPI
	// Characters mounts GET /api/characters and the four POST routes (charactersapi.go, docs/charselect.md); nil: no routes.
	Characters *CharactersAPI
	// Setup mounts GET /api/setup/gamecheck and GET /api/plans (setupapi.go); nil: no routes.
	Setup *SetupAPI
	// Merc mounts the mercenary state and Revive mercenary routes (mercapi.go); set it before Serve, nil: no routes.
	Merc *MercAPI
	// Vault mounts the Ethereal Vault page and /api/vault (vaultapi.go, docs/vault.md); nil: no routes.
	Vault *VaultAPI
	// VaultShop mounts GET (viewer) and POST (answer listener) /api/vault/shop (vaultshopapi.go, card shopwire); nil: no routes.
	VaultShop *VaultShopAPI
	// VaultCube mounts GET (viewer) and POST (answer listener) /api/vault/cube (vaultcubeapi.go, card cubewire); nil: no routes.
	VaultCube *VaultCubeAPI
	// VaultRecipes mounts GET /api/vault/recipes, the cube's recipe book (vaultrecipesapi.go, card vaultrecipes); nil: no route.
	VaultRecipes *VaultRecipesAPI
	// Ether mounts GET /api/ether (viewer) and POST /api/vault/upgrade and /downgrade (answer listener); nil: no routes (etherapi.go, docs/ether.md).
	Ether *EtherAPI
	// LootShadow mounts GET /api/lootrules/shadow (lootshadowapi.go); nil: no route.
	LootShadow *LootShadowAPI
	// TownPlan mounts GET /api/townplan (townplanapi.go); nil: no route.
	TownPlan *TownPlanAPI
	// LootRules mounts GET (viewer) and PUT (answer listener) /api/lootrules (lootrulesapi.go); nil: no routes.
	LootRules *LootRulesAPI
	// Loadout is the combat loadout (loadoutapi.go). Its page and routes are always mounted; nil answers 503 "off" and
	// the page says the loadout is not available.
	Loadout *LoadoutAPI
	// LootFilter mounts GET (viewer) and PUT (answer listener) /api/lootfilter (lootfilterapi.go); set by BindLootFilter, nil: no routes.
	LootFilter *LootFilterAPI
	// Appetite mounts GET /api/appetite (appetite.go); set by BindAppetite, nil: no route.
	Appetite *AppetiteAPI
	// GoldFarm mounts the Farm gold order routes (goldfarmapi.go); set it before Serve, nil: no routes.
	GoldFarm   *GoldFarmAPI
	QuestBoard *QuestsAPI // the quest board routes (questsapi.go); nil: none
	// Points mounts GET /api/hero/points (viewer) and the POSTs under /api/hero/points/ (answer listener); nil: no routes (pointsapi.go, docs/points.md).
	Points *PointsAPI
	// Plan mounts GET /api/hero/plan (viewer): the shadow planner's derived rotation and viability line; nil: no route (planapi.go, docs/agency.md).
	Plan *PlanAPI
	// Onboarding is the welcome card, first-30-minutes checklist and reconnect data (onboarding.go); always set by NewFun.
	Onboarding *Onboarding
	// Cmd are the optional facts of GET /api/commands (commands.go): the pause desk and the journey-blocked reason.
	Cmd CommandHooks
	// OnView is called for every request that passed the viewer's gate (the presence signal for away safety); nil: none.
	OnView func()

	codex   *decide.Codex
	table   *decide.Firsts
	clock   decide.Clock
	mkTrack func(string) (*decide.Tracker, error)

	mu      sync.Mutex
	tracker *decide.Tracker
	pending []decide.FirstEvent // first-sight edges seen before the hero's class was known
	errs    []string
}

// LootFilterUnlockID is the ladder entry that reveals the loot filter (card revealoverlay adds the row; without it the
// filter stays locked).
const LootFilterUnlockID = "lootfilter"

// BindLootFilter mounts /api/lootfilter over d (the hero's lootrules.Store). The filter is locked until the unlock ladder
// has opened LootFilterUnlockID: no ladder, no row or not yet revealed all answer locked.
func (f *Fun) BindLootFilter(d LootFilterDesk) {
	if d == nil {
		return
	}
	a := NewLootFilterAPI()
	a.Bind(d)
	a.SetRevealed(func() bool {
		return f.Unlocks != nil && f.Unlocks.Engine != nil && f.Unlocks.Engine.Allowed(LootFilterUnlockID)
	})
	f.LootFilter = a
}

// SetLootFilterCatalog gives the filter its base item list (call after BindLootFilter; nil leaves the page without one).
func (f *Fun) SetLootFilterCatalog(c *lootrules.Catalog) {
	if f.LootFilter != nil {
		f.LootFilter.SetCatalog(c)
	}
}

// BindAppetite mounts GET /api/appetite over d (an appetite band); nil leaves the route off.
func (f *Fun) BindAppetite(d AppetiteDesk) {
	if d == nil {
		return
	}
	a := NewAppetiteAPI()
	a.Bind(d)
	f.Appetite = a
}

// maxPendingFirsts bounds the edges kept while the class is unknown.
const maxPendingFirsts = 200

// NewFun makes the Fun, registers the return screen sections (tally, codex, quiet) and puts the charter sink in front
// of the order route.
func NewFun(c FunConfig) (*Fun, error) {
	if c.Hub == nil {
		return nil, errors.New("watch: Fun needs a Hub")
	}
	f := &Fun{Hub: c.Hub, Away: c.Hub.AwayLog(), Strip: c.Strip, codex: c.Codex, table: c.Table, clock: c.Clock, mkTrack: c.Tracker}
	if (c.Codex == nil) != (c.Table == nil) || (c.Codex != nil && (c.Clock == nil || c.Tracker == nil)) {
		return nil, errors.New("watch: the Codex needs its file, the table, a clock and a tracker factory together")
	}
	if c.Visit == nil {
		c.Visit = NewVisit("", nil)
	}
	ob, err := NewOnboarding(OnboardingConfig{Path: c.OnboardingPath, Hero: func() string { return c.Hub.heroNow().Name },
		Signals: func() map[string]bool { return onboardingSignals(f.Away) }, Away: c.Visit.awayOK, Art: func() (string, int, int) { return artProgress(f.Art) },
		Chickens: func() int { return chickenCount(f.Away, time.Now()) }})
	if err != nil {
		return nil, err
	}
	f.Onboarding = ob
	sec := DefaultSections()
	sec.Register("tally", TallySection(c.Strip))
	if c.Codex != nil {
		sec.Register(CodexSectionID, CodexReturnSection(f.CodexSource()))
	}
	sec.Register("quiet", QuietSection(c.Hub))
	if c.Difficulty != nil {
		f.Difficulty = c.Difficulty
		sec.Register(DifficultySectionID, DifficultySection(c.Difficulty))
	}
	if c.Quests != nil {
		sec.Register(QuestSectionID, QuestSection(c.Quests))
	}
	if c.Advice != nil {
		adv := c.Advice
		sec.Register(AdviceSectionID, AdviceSection(func() []string {
			if c.Unlock == nil || !c.Unlock.Has(AdviceUnlockID) {
				return nil
			}
			return adv()
		}))
	}
	sec.Register("points", PointsSection(func() PointsDesk {
		if f.Points == nil {
			return nil
		}
		return f.Points.desk()
	}))
	if c.Unlock != nil {
		f.Unlocks = &Unlocks{Engine: c.Unlock, Hub: c.Hub, Spend: c.Strip.UnlockSpender()}
		sec.Register(UnlocksSectionID, f.Unlocks.Section())
		if c.Unlock.Has(ChronicleID) || c.Unlock.Has(ChronicleTapeID) {
			h := c.Hub
			ch, err := NewChronicle(f.Unlocks, nil, func() float64 { return h.rel(h.cfg.Clock.Now()) },
				func() []Trip { return f.Return.Return(7 * 86400).Trips })
			if err != nil {
				return nil, err
			}
			ch.SetWhy(h.why.History)
			f.Chronicle = ch
		}
		if c.Unlock.Has(VoiceID) {
			h := c.Hub
			vo, err := NewVoice(f.Unlocks, c.Hub, nil, func() string { return h.heroNow().Class }, func() float64 { return h.rel(h.cfg.Clock.Now()) })
			if err != nil {
				return nil, err
			}
			f.Voice = vo
		}
		if c.Unlock.Has(QuestLogID) {
			h := c.Hub
			ql, err := NewQuestLog(f.Unlocks, nil, func() float64 { return h.rel(h.cfg.Clock.Now()) })
			if err != nil {
				return nil, err
			}
			f.Quests = ql
		}
		if c.OrderQueue != nil && c.Unlock.Has(OrderQueueID) {
			oq, err := NewOrderQueue(f.Unlocks, c.Hub, *c.OrderQueue)
			if err != nil {
				return nil, err
			}
			f.Queue = oq
		}
		if c.OrderLoop != nil && c.Unlock.Has(OrderLoopID) {
			lc := *c.OrderLoop
			if f.Queue != nil {
				lc.Waiting = f.Queue.waitingCount
			}
			ol, err := NewOrderLoop(f.Unlocks, c.Hub, lc)
			if err != nil {
				return nil, err
			}
			f.Loop = ol
		}
		if c.Risk != nil && c.Unlock.Has(RiskID) {
			rm, err := NewRiskMeter(f.Unlocks, c.Hub, *c.Risk)
			if err != nil {
				return nil, err
			}
			f.Risk = rm
			sec.Register(RiskSectionID, rm.Section())
		}
		if c.Unlock.Has(BestiaryID) || c.Unlock.Has(BestiaryResistsID) {
			h := c.Hub
			notes, skipped, err := FilterBestiaryNotes(c.Monsters)
			if err != nil {
				return nil, err
			}
			for _, n := range skipped {
				f.fail(fmt.Errorf("bestiary: kind %q is not in the monster table, skipped", n))
			}
			be, err := NewBestiary(f.Unlocks, notes, c.Monsters, func() float64 { return h.rel(h.cfg.Clock.Now()) })
			if err != nil {
				return nil, err
			}
			if c.BestiaryPath != "" {
				if err := be.SetStore(c.BestiaryPath); err != nil {
					return nil, err
				}
			}
			f.Bestiary = be
			sec.Register(BestiarySectionID, be.Section())
		}
		if c.Unlock.Has(AtlasID) {
			var lit func(string) bool
			if c.Codex != nil {
				lit = c.Codex.Has
			}
			at, err := NewAtlas(f.Unlocks, nil, lit, func() string {
				if f.Proposals == nil {
					return ""
				}
				if p := f.Proposals.View().Pending; len(p) > 0 {
					return p[0].To
				}
				return ""
			})
			if err != nil {
				return nil, err
			}
			f.Atlas = at
		}
	}
	if c.Proposals != nil {
		pc := *c.Proposals
		if pc.Intro == nil && c.Codex != nil {
			pc.Intro = CodexIntro(c.Codex, c.Table)
		}
		if pc.Visit == nil {
			pc.Visit = c.Visit
		}
		pd, err := NewProposalDesk(c.Hub, pc)
		if err != nil {
			return nil, err
		}
		f.Proposals = pd
		sec.Register(ProposalsSectionID, pd.Section())
	}
	if c.Alerts != nil || (c.Unlock != nil && c.Unlock.Has(AlertsID)) {
		ac := AlertsConfig{}
		if c.Alerts != nil {
			ac = *c.Alerts
		}
		h := c.Hub
		al, err := NewAlerts(f.Unlocks, ac, func() float64 { return h.rel(h.cfg.Clock.Now()) }, func() string { return strings.ToLower(h.heroNow().Class) })
		if err != nil {
			return nil, err
		}
		if f.Proposals != nil {
			al.proposals = func() []decide.Proposal {
				var out []decide.Proposal
				for _, p := range f.Proposals.View().Pending {
					out = append(out, p.Proposal)
				}
				return out
			}
		}
		al.incidents = func() []JournalLine { return h.Journal(0, "incident").Lines }
		f.Alerts = al
	}
	if c.Policy != nil {
		h := c.Hub
		ps, err := NewPolicySheet(h.cfg.Store, h.cfg.Cat, c.Policy.Table, func() string { return strings.ToLower(h.heroNow().Class) },
			func() float64 { return h.rel(h.cfg.Clock.Now()) }, f.Away, c.Policy.Knobs)
		if err != nil {
			return nil, err
		}
		f.Policy = ps
		ps.SetPlanTable(func() string {
			h.mu.Lock()
			f := h.planTable
			h.mu.Unlock()
			if f == nil {
				return ""
			}
			return f()
		})
		h.OnClass(func() {
			if err := ps.EnsureStart(); err != nil {
				slog.Warn("policy sheet: class start", "err", err)
			}
		})
		sec.Register(PolicySectionID, ps.Section())
		qh, err := f.newQuestHints(c)
		if err != nil {
			return nil, err
		}
		f.Hints = qh
		sec.Register(QuestHintsSectionID, qh.Section())
	}
	if c.Hall != nil {
		hc := *c.Hall
		if hc.StatePath == "" && hc.Store != nil && hc.Store.Ledger != nil {
			hc.StatePath = ledgerDirState(hc.Store.Ledger)
		}
		hd, err := NewHallDesk(hc)
		if err != nil {
			return nil, err
		}
		f.Hall = hd
		sec.Register(HallSectionID, hd.Section())
	}
	f.Return = ReturnConfig{Hub: c.Hub, Events: f.Away, Visit: c.Visit, Speed: c.Speed, Sections: sec, Notes: c.Notes, Rules: c.Rules, Waiting: f.returnWaiting}
	if f.Unlocks != nil {
		f.Return.OnRead = func(d ReturnData) { // the first expedition card the viewer is shown
			if len(d.Trips) > 0 {
				f.Unlocks.Seen("expedition_card")
			}
		}
	}
	if c.Strip != nil {
		c.Hub.SetOrderPlacer(c.Strip)
	}
	return f, nil
}

// newQuestHints builds the quest hint desk over the policy row and the surfaces the hero speaks on.
func (f *Fun) newQuestHints(c FunConfig) (*QuestHints, error) {
	h := c.Hub
	dir, profile := "", "default"
	if c.Unlock != nil {
		dir, profile = c.Unlock.Dir(), c.Unlock.Profile()
	}
	return NewQuestHints(QuestHintsConfig{
		Mode:  func() string { return f.Policy.CurrentOption(QuestHintsRow) },
		Class: func() string { return strings.ToLower(h.heroNow().Class) },
		Level: func() int { return h.heroNow().Level },
		Now:   func() float64 { return h.rel(h.cfg.Clock.Now()) },
		Say: func(text string) {
			if f.Voice == nil || !f.Voice.Muted() {
				h.Say(text)
			}
			if f.Chronicle != nil {
				f.Chronicle.Thought(text)
			}
		},
		Ask: func(point, quest string) error {
			ctx, err := h.cfg.Cat.Build(point, decide.Obs{Class: strings.ToLower(h.heroNow().Class),
				Cat: map[string]string{"act": "1", "diff": "normal", "hc": "normal", "quest": quest}}, 1, nil)
			if err != nil {
				return err
			}
			_, err = h.cfg.Store.Ask(ctx)
			return err
		},
		Fail:    f.fail,
		Dir:     dir,
		Profile: profile,
	})
}

// CodexSource is the Codex view's source, nil without a Codex.
func (f *Fun) CodexSource() CodexSource {
	if f.codex == nil {
		return nil
	}
	return CodexReader{Codex: f.codex, Table: f.table, Clock: f.clock}
}

// OnGoalEvent is the one hook feedHub calls for every goals event: the away log, the tally credits and the firsts.
// Only edges the events carry are derived (kill by name, area change, drop quality, death killer); champion and shrine
// have no reader behind goals.Event (docs/codex.md).
func (f *Fun) OnGoalEvent(ev goals.Event) {
	f.Away.OnGoalEvent(ev)
	if f.Hall != nil {
		f.Hall.OnGoalEvent(ev)
	}
	if f.Strip != nil {
		f.Strip.OnEvent(ev)
	}
	if f.Unlocks != nil {
		f.Unlocks.OnGoalEvent(ev)
	}
	if f.Chronicle != nil {
		f.Chronicle.OnGoalEvent(ev)
	}
	if f.Voice != nil {
		f.Voice.OnGoalEvent(ev)
	}
	if f.Quests != nil {
		f.Quests.OnGoalEvent(ev)
	}
	if f.Hints != nil {
		f.Hints.OnGoalEvent(ev)
	}
	if f.Loop != nil {
		f.Loop.OnGoalEvent(ev)
	}
	if f.Queue != nil {
		f.Queue.OnGoalEvent(ev)
	}
	if f.Bestiary != nil {
		f.Bestiary.OnGoalEvent(ev)
	}
	if f.Alerts != nil {
		f.Alerts.OnGoalEvent(ev)
	}
	if f.codex == nil {
		return
	}
	hero := f.Hub.heroNow()
	fe := decide.FirstEvent{Area: hero.Area, Clvl: hero.Level}
	switch ev.Type {
	case goals.EvKill:
		fe.Kind, fe.Name = "monster", ev.Monster
	case goals.EvAreaChange:
		fe.Kind, fe.Name, fe.Area = "area", ev.Area, ev.Area
	case goals.EvDrop:
		if ev.Item == nil {
			return
		}
		fe.Kind = "drop"
		fe.Name, _ = rankOf(AwayEvent{Item: ev.Item.Name, Quality: ev.Item.Quality, Type: ev.Item.Type})
	case goals.EvDeath:
		fe.Kind, fe.Name = "death", ev.Monster
	default:
		return
	}
	if fe.Name == "" {
		return
	}
	f.observe(fe)
}

// OnWaypoint is called where the bot learns that it lit a waypoint (Runner.SetWaypointHook). id is unique per touch.
func (f *Fun) OnWaypoint(area, id string) {
	if f.Strip != nil {
		f.Strip.Waypoint(area, id)
	}
	if f.codex != nil {
		hero := f.Hub.heroNow()
		f.observe(decide.FirstEvent{Kind: "waypoint", Name: area, Area: area, Clvl: hero.Level})
	}
}

func (f *Fun) fail(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.errs) < 20 {
		f.errs = append(f.errs, err.Error())
	}
}

// Errors lists what the wiring could not do (a Codex row that failed, an unknown class), oldest first.
func (f *Fun) Errors() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.errs...)
}

func (f *Fun) tracking() *decide.Tracker {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.tracker != nil {
		return f.tracker
	}
	class := strings.ToLower(f.Hub.heroNow().Class)
	if class == "" {
		return nil // the status poll has not reported the character yet
	}
	t, err := f.mkTrack(class)
	if err != nil {
		if len(f.errs) < 20 {
			f.errs = append(f.errs, err.Error())
		}
		return nil
	}
	f.tracker = t
	return t
}

func (f *Fun) observe(e decide.FirstEvent) {
	f.mu.Lock()
	if len(f.pending) < maxPendingFirsts {
		f.pending = append(f.pending, e)
	}
	f.mu.Unlock()
	f.flush()
}

// flush gives the queued edges to the tracker once the hero's class is known.
func (f *Fun) flush() {
	t := f.tracking()
	if t == nil {
		return
	}
	f.mu.Lock()
	queue := f.pending
	f.pending = nil
	f.mu.Unlock()
	for _, q := range queue {
		fired, err := t.Observe(q)
		if err != nil {
			f.fail(err)
		}
		if f.Unlocks != nil {
			f.Unlocks.OnFired(fired)
		}
		if f.Chronicle != nil {
			f.Chronicle.OnFired(fired)
		}
		if f.Voice != nil {
			f.Voice.OnFired(fired)
		}
	}
}

// Settle updates Codex entries whose thought closed and delivers the edges that waited for the class (call it from
// the loop that polls the status).
func (f *Fun) Settle() {
	f.Hub.TickOrders()
	if f.Hall != nil {
		f.Hub.setHeroTitle(f.Hall.Title())
	}
	if f.Proposals != nil {
		f.Proposals.Tick()
	}
	if f.Hints != nil {
		f.Hints.Tick()
	}
	if f.Alerts != nil {
		f.Alerts.Tick()
	}
	if f.Risk != nil {
		f.Risk.Tick()
	}
	if f.Loop != nil {
		f.Loop.Tick()
	}
	if f.Queue != nil && (f.Loop == nil || !f.Loop.Holding()) { // a running loop holds the place; the queue waits
		f.Queue.Tick()
	}
	if f.codex == nil {
		return
	}
	f.flush()
	f.mu.Lock()
	t := f.tracker
	f.mu.Unlock()
	if t != nil {
		if err := t.Settle(); err != nil {
			f.fail(err)
		}
	}
}

// Mount adds the routes to the viewer mux and returns the wrapper for the answer listener. Viewer: the return screen
// and the /watch landing (GET only), /api/tally, /api/codex. Answer listener: the return screen's two POST routes.
func (f *Fun) mountView(m *http.ServeMux, live http.Handler) {
	rh := f.Return.ReturnHandler(live)
	m.Handle("/watch", rh)
	m.Handle("/api/thoughts", rh) // a poll of the live screen counts as a look (Visit)
	for _, p := range ReturnRoutes {
		m.Handle(p, rh)
	}
	m.Handle(DropsRoute, DropsHandler(f.Away, func() float64 { return f.Hub.rel(f.Hub.cfg.Clock.Now()) }))
	if f.Strip != nil {
		m.Handle("/api/tally", f.Strip.Handler())
	} else {
		m.Handle("/api/tally", tallyOff())
	}
	if src := f.CodexSource(); src != nil {
		m.Handle(CodexRoute, CodexHandler(src))
	}
	if f.Proposals != nil {
		m.Handle(ProposalsRoute, f.Proposals.Handler())
	}
	if f.Chronicle != nil {
		m.Handle(ChronicleRoute, f.Chronicle.Handler())
	}
	if f.Voice != nil {
		m.Handle(VoiceRoute, f.Voice.Handler())
	}
	if f.Quests != nil {
		m.Handle(QuestLogRoute, f.Quests.Handler())
	}
	if f.Risk != nil {
		m.Handle(RiskRoute, f.Risk.Handler())
	}
	if f.Readiness != nil {
		m.Handle("/api/readiness", f.Readiness) // readiness.Route
	}
	if f.Danger != nil {
		m.Handle("/api/danger", f.Danger) // danger.Route
	}
	if f.Queue != nil || f.Loop != nil {
		f.Hub.SetMapLadder(f.mapLadder)
	}
	if f.Queue != nil {
		m.Handle(OrderQueueRoute, f.Queue.Handler())
	}
	if f.Loop != nil {
		m.Handle(OrderLoopRoute, f.Loop.Handler())
	}
	if f.Alerts != nil {
		m.Handle(AlertsRoute, f.Alerts.Handler())
	}
	if f.Hall != nil {
		hh := f.Hall.Handler()
		for _, p := range HallRoutes {
			m.Handle(p, hh)
		}
	}
	if f.Pacts != nil {
		for _, p := range PactRoutes {
			m.Handle(p, f.Pacts.Handler())
		}
	}
	if f.Inventory != nil {
		f.Hub.SetGoldSource(goldFromInventory(f.Inventory))
		for _, p := range InvRoutes {
			m.Handle(p, f.Inventory.Handler())
		}
	}
	if f.Skills != nil {
		for _, p := range SkillsRoutes {
			m.Handle(p, f.Skills.Handler())
		}
	}
	if f.Art != nil {
		for _, p := range ArtRoutes {
			m.Handle(p, f.Art.Handler())
		}
	}
	if f.Pause != nil {
		m.Handle(PauseRoute, f.Pause.Handler())
	}
	if f.PlayCap != nil {
		m.Handle(PlayCapRoute, f.PlayCap.Handler())
	}
	if f.Recall != nil {
		m.Handle(RecallRoute, f.Recall.Handler())
	}
	if f.Labels != nil {
		m.Handle(LabelsRoute, f.Labels.Handler())
	}
	if f.Reset != nil {
		m.Handle(ResetRoute, f.Reset.Handler())
	}
	if f.Support != nil {
		f.Support.setLocal(m)
		m.Handle(SupportRoute, f.Support.Handler())
		m.Handle(SupportDownloadRoute, f.Support.Handler())
		m.Handle(SupportFileRoute, f.Support.Handler())
	}
	if f.Vault != nil {
		f.Hub.AddProbe(TopicVault, f.Vault.version)
	}
	if f.Alerts != nil {
		f.Hub.AddProbe(TopicAlerts, func() string { return strconv.FormatUint(f.Alerts.Seq(), 10) })
	}
	if f.QuestBoard != nil {
		f.Hub.AddProbe(TopicQuests, f.QuestBoard.version)
	}
	if f.Away != nil {
		f.Hub.AddProbe(TopicReturn, f.returnVersion)
	}
	if f.Unlocks != nil && f.Unlocks.Engine != nil {
		f.Hub.AddProbe(TopicUnlocks, func() string { return unlocksVersion(f.Unlocks) })
	}
	if f.Vault != nil {
		for _, p := range VaultRoutes {
			m.Handle(p, f.Vault.Handler())
		}
		m.Handle(VaultShopScript, VaultShopAsset())
		m.Handle(VaultCubeScript, VaultCubeAsset())
		m.Handle(VaultRecipesScript, VaultRecipesAsset())
		m.Handle(VaultFilterScript, VaultFilterAsset())
		m.Handle(VaultFilterStyle, VaultFilterAsset())
	}
	if f.VaultShop != nil {
		m.Handle(VaultShopRoute, f.VaultShop.Handler())
	}
	if f.VaultCube != nil {
		m.Handle(VaultCubeRoute, f.VaultCube.Handler())
	}
	if f.VaultRecipes != nil {
		m.Handle(VaultRecipesRoute, f.VaultRecipes.Handler())
	}
	if f.Ether != nil {
		m.Handle(EtherRoute, f.Ether.Get())
	}
	if f.Characters != nil {
		f.Hub.SetEngineSource(func() any {
			if e, ok := f.Characters.desk().(interface{ Engine() *charsel.EngineView }); ok {
				if v := e.Engine(); v != nil {
					return v
				}
			}
			return nil
		})
		m.Handle(CharactersRoute, f.Characters.Handler())
		m.Handle(CharactersRulesRoute, f.Characters.RulesHandler())
	}
	if f.Setup != nil {
		m.Handle(SetupGameCheckRoute, f.Setup.GameCheckHandler())
		m.Handle(PlansRoute, f.Setup.PlansHandler())
	}
	if f.Repair != nil {
		for _, p := range RepairRoutes {
			m.Handle(p, f.Repair.Handler())
		}
	}
	if f.LootShadow != nil {
		for _, p := range LootShadowRoutes {
			m.Handle(p, f.LootShadow.Handler())
		}
	}
	if f.LootRules != nil {
		for _, p := range LootRulesRoutes {
			m.Handle(p, f.LootRules.Handler())
		}
	}
	for _, p := range LoadoutRoutes { // nil-safe: an unbound API still serves the page and answers 503 "off"
		m.Handle(p, f.Loadout.Handler())
	}
	if f.LootFilter != nil {
		for _, p := range LootFilterRoutes {
			m.Handle(p, f.LootFilter.Handler())
		}
	}
	if f.Appetite != nil {
		m.Handle(AppetiteRoute, f.Appetite.Handler())
	}
	if f.Unlocks != nil {
		m.Handle(RevealsRoute, f.Unlocks.RevealsHandler())
		m.Handle(UnlocksNextRoute, f.Unlocks.NextHandler())
	}
	if f.Merc != nil {
		for _, p := range MercRoutes {
			m.Handle(p, f.Merc.Handler())
		}
	}
	if f.GoldFarm != nil {
		m.Handle(GoldFarmRoute, f.GoldFarm.Handler())
	}
	if f.TownPlan != nil {
		m.Handle(TownPlanRoute, f.TownPlan.Handler())
	}
	if f.QuestBoard != nil {
		m.Handle(QuestsRoute, f.QuestBoard.Handler())
	}
	if f.Points != nil {
		for _, p := range PointsRoutes {
			m.Handle(p, f.Points.Handler())
		}
	}
	if f.Plan != nil {
		m.Handle(PlanRoute, f.Plan.Handler())
	}
	if f.ZoneClear != nil {
		m.Handle(ZoneClearRoute, f.ZoneClear.Handler())
	}
	if f.Policy != nil {
		ph := f.Policy.PolicyHandler()
		for _, p := range PolicyRoutes {
			if p == "/watch/policy" {
				m.Handle(p, f.Onboarding.opened("policy", ph)) // opening the sheet ticks its checklist step
				continue
			}
			m.Handle(p, ph)
		}
	}
	m.Handle(OnboardingRoute, f.Onboarding.Handler())
	m.Handle(CommandsRoute, f.CommandsHandler())
}

// owns says whether a ViewRoutes entry is served by mountView instead (the landing redirect and the look tracking).
func (f *Fun) owns(route string) bool { return route == "/watch" || route == "/api/thoughts" }

func (f *Fun) wrapAnswer(base http.Handler, o AnswerOptions) http.Handler {
	m := http.NewServeMux()
	m.Handle("/", base)
	m.Handle(OnboardingRoute, f.Onboarding.PostHandler(o))
	ra := f.Return.ReturnAnswerHandler(o)
	for _, p := range ReturnPostRoutes {
		m.Handle(p, ra)
	}
	if f.Proposals != nil {
		m.Handle(ProposalsPostRoute, f.Proposals.PostHandler(o))
	}
	if f.Unlocks != nil {
		m.Handle(UnlocksBuyRoute, f.Unlocks.BuyHandler(o))
		m.Handle(RevealsAckRoute, f.Unlocks.RevealsAckHandler(o))
	}
	cp := CommandsPostHandler(o, m, f.CommandSources)
	m.Handle(CommandsRoute, cp)
	m.Handle(CommandsCancelRoute, cp)
	if f.Queue != nil {
		m.Handle(OrderQueueRoute, f.Queue.PostHandler(o))
	}
	if f.Loop != nil {
		m.Handle(OrderLoopRoute, f.Loop.PostHandler(o))
	}
	if f.Voice != nil {
		m.Handle(VoiceMuteRoute, f.Voice.MuteHandler(o))
	}
	if f.Hall != nil {
		m.Handle(HallPostRoute, f.Hall.PostHandler(o))
	}
	if f.Difficulty != nil {
		m.Handle(DifficultyPostRoute, DifficultyPostHandler(f.Difficulty, o))
	}
	if f.Pacts != nil {
		for _, p := range PactPostRoutes {
			m.Handle(p, f.Pacts.PostHandler(o))
		}
	}
	if f.Inventory != nil {
		for _, p := range InvPostRoutes {
			m.Handle(p, f.Inventory.PostHandler(o))
		}
	}
	if f.Skills != nil {
		for _, p := range SkillsPostRoutes {
			m.Handle(p, f.Skills.PostHandler(o))
		}
	}
	if f.Pause != nil {
		m.Handle(PauseRoute, f.Pause.PostHandler(o))
	}
	if f.PlayCap != nil {
		m.Handle(PlayCapResumeRoute, f.PlayCap.ResumeHandler(o))
	}
	if f.Recall != nil {
		m.Handle(RecallRoute, f.Recall.PostHandler(o))
	}
	if f.Labels != nil {
		m.Handle(LabelsRoute, f.Labels.PostHandler(o))
	}
	if f.Reset != nil {
		m.Handle(ResetRoute, f.Reset.PostHandler(o))
	}
	if f.Support != nil {
		m.Handle(SupportBundleRoute, f.Support.BundleHandler(o))
		m.Handle(SupportSendRoute, f.Support.SendHandler(o))
	}
	if f.Vault != nil {
		for _, p := range VaultPostRoutes {
			m.Handle(p, f.Vault.PostHandler(o, p))
		}
	}
	if f.VaultShop != nil {
		m.Handle(VaultShopRoute, f.VaultShop.PostHandler(o))
	}
	if f.VaultCube != nil {
		m.Handle(VaultCubeRoute, f.VaultCube.PostHandler(o))
	}
	if f.Ether != nil {
		m.Handle(UpgradeRoute, f.Ether.Upgrade(o))
		m.Handle(DowngradeRoute, f.Ether.Downgrade(o))
	}
	if f.Characters != nil {
		for _, p := range CharactersPostRoutes {
			m.Handle(p, f.Characters.PostHandler(o, p))
		}
	}
	if f.Repair != nil {
		for _, p := range RepairPostRoutes {
			m.Handle(p, f.Repair.PostHandler(o))
		}
	}
	if f.Merc != nil {
		for _, p := range MercPostRoutes {
			m.Handle(p, f.Merc.PostHandler(o))
		}
	}
	if f.LootRules != nil {
		for _, p := range LootRulesPutRoutes {
			m.Handle(p, f.LootRules.PutHandler(o))
		}
		for _, p := range LootRulesPostRoutes {
			m.Handle(p, f.LootRules.PostHandler(o))
		}
	}
	for _, p := range LoadoutPutRoutes {
		m.Handle(p, f.Loadout.PutHandler(o))
	}
	for _, p := range LoadoutPostRoutes {
		m.Handle(p, f.Loadout.PostHandler(o))
	}
	if f.LootFilter != nil {
		for _, p := range LootFilterPutRoutes {
			m.Handle(p, f.LootFilter.PutHandler(o))
		}
	}
	if f.GoldFarm != nil {
		m.Handle(GoldFarmRoute, f.GoldFarm.PostHandler(o))
	}
	if f.QuestBoard != nil {
		m.Handle(QuestsPrefix, f.QuestBoard.PostHandler(o))
	}
	if f.Points != nil {
		m.Handle(PointsPrefix, f.Points.PostHandler(o))
		m.Handle(BuildRoute, f.Points.BuildPostHandler(o))
		m.Handle(AutoSpendRoute, f.Points.AutoSpendPostHandler(o))
		m.Handle(RespecRoute, f.Points.RespecPostHandler(o))
	}
	if f.ZoneClear != nil {
		m.Handle(ZoneClearRoute, f.ZoneClear.PostHandler(o))
	}
	if f.Policy != nil {
		m.Handle(PolicyPostRoute, f.Policy.PolicyAnswerHandler(o))
		m.Handle(PolicyPreviewRoute, f.Policy.PolicyPreviewHandler(o))
	}
	return f.PlayCap.Observe(f.Onboarding.Observe(m))
}

func tallyOff() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "GET only", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, 200, &TallyView{Schema: tallySchema, Mode: currency.VanillaMode, Strip: TallyOffText, Recent: []TallyLine{}, Next: []NextBuy{}})
	})
}

func (h *Hub) heroNow() HeroInfo {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.hero
}

// TallySection is the return screen's tally section (replaces the placeholder). nil strip: it keeps the placeholder text.
func TallySection(s *TallyStrip) ReturnSection {
	return SectionFunc(func(*ReturnData) *SectionView {
		v := &SectionView{ID: "tally", Title: "Marks", After: true, Off: true}
		if s == nil {
			return v
		}
		tv := s.View()
		v.Lines = append(v.Lines, tv.Strip)
		if tv.Error != "" {
			v.Lines = append(v.Lines, tv.Error)
		}
		if tv.Last != nil {
			v.Lines = append(v.Lines, fmt.Sprintf("Last trip: %+d (%d earned, %d spent)", tv.Last.Net, tv.Last.Credited, tv.Last.Spent))
			for i, l := range tv.Last.Lines {
				if i == 5 {
					break
				}
				v.Lines = append(v.Lines, fmt.Sprintf("%+d %s", l.Amount, l.Why))
			}
		}
		return v
	})
}

// QuietSection says which questions the hero stopped asking while the player was away (TASK-137). Hidden when none.
func QuietSection(h *Hub) ReturnSection {
	return SectionFunc(func(d *ReturnData) *SectionView {
		var lines []string
		for _, l := range h.Journal(0, "quiet").Lines {
			if l.Kind == "quiet" && l.T >= d.Since {
				lines = append(lines, l.Text)
			}
		}
		if len(lines) == 0 {
			return nil
		}
		return &SectionView{ID: "quiet", Title: "Stopped asking", Lines: lines}
	})
}

// mapLadder is the Loop and queue state of the zone menu, read from the two desks on every map request.
func (f *Fun) mapLadder() *MapLadder {
	l := &MapLadder{}
	if f.Loop != nil {
		v := f.Loop.View()
		l.LoopOpen, l.LoopTeaser = v.Open, v.Teaser
		l.LoopActive = v.State == LoopActive
	}
	if f.Queue != nil {
		v := f.Queue.View()
		l.QueueOpen, l.QueueTeaser, l.QueueSlots = v.Open, v.Teaser, v.Capacity
		for _, e := range v.Entries {
			if e.State == QueueWaiting {
				l.QueueWaiting++
			}
		}
	}
	return l
}

func short(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// returnWaiting is ReturnConfig.Waiting: what the quest board holds for the player (a pending item choice, a failed
// hand-in). QuestBoard is bound after NewFun, so it is read at request time; no board or no desk: nothing waits.
func (f *Fun) returnWaiting() []WaitingItem {
	if f.QuestBoard == nil {
		return nil
	}
	d := f.QuestBoard.desk()
	if d == nil {
		return nil
	}
	return WaitingFromBoard(d.View())
}
