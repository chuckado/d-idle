package main

import (
	"context"
	"crypto/rand"
	"d2lod-bot/internal/automation"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/paths"
	"d2lod-bot/internal/points"
	"d2lod-bot/internal/questboard"
	"d2lod-bot/internal/scenario"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/access"
	"d2lod-bot/internal/apppreset"
	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/currency"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/decide"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/ether"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/goldfarm"
	"d2lod-bot/internal/ladder"
	"d2lod-bot/internal/launch"
	"d2lod-bot/internal/loot"
	"d2lod-bot/internal/lootrules"
	"d2lod-bot/internal/overlay"
	"d2lod-bot/internal/repair"
	"d2lod-bot/internal/senses"
	"d2lod-bot/internal/status"
	"d2lod-bot/internal/supply"
	"d2lod-bot/internal/unlock"
	"d2lod-bot/internal/watch"
	"d2lod-bot/internal/watch/h264"
)

// The decision ladder and the player screen on the real bot (docs/t0-slice.md "How to run it"). Both are off by default:
// without -ladder nothing in this file runs, no directory is made and no port is opened.

type ladderOptions struct {
	// automation is the unlock gate of the app preset (automation.go); nil in lab and measured runs: no Automation section.
	automation *automation.Gate

	// idleSafe gates the in-app updater's Apply (bot.Runner.IdleSafe); nil: always safe (tests, no runner).
	idleSafe func() bool

	// The overlay directory (d.idle mode, set by the d2d backend from --overlay-dir, never a flag of its own; empty =
	// vanilla) and the profile directory of the currency ledger (set by every backend; the tally runs without the overlay).
	overlayDir, currencyDir string

	// ladderRunewords: knob items.ladderRunewords (ADR 0024); the Return screen shows the rule.
	ladderRunewords bool

	// play: the play-session command (play.go) is running; a person plays through the watch screen and the session
	// record (internal/watch/sessionrec.go) is written. Set by `d2bot play`, never a flag of its own.
	play bool

	// scriptedTaps: a file of scenario.TapScript; the person's board taps are made inside the bot on the stepping goroutine
	// (lockstep only), not over HTTP (card pgtaps). Output: <file>.taps.json, the taps and their virtual seconds.
	scriptedTaps string

	on      bool
	profile string // "" = a person answers through the watch screen; NAME or holdout:SEED = a scripted player
	watch   bool
	store   string // "" = a store per D2BOT_RUN when a run is named, else the shared one; "shared" = the shared one; else a named store
	// -watch: the read-only viewer and the SEPARATE answer listener (same semantics as d2dview -watch).
	viewAddr, answerAddr, origins string
	// The watch screen's OWN access token (viewer GETs and answer/orders POSTs), never the bot API token.
	watchToken, watchTokenFile string
	// The passcode choice of the setup wizard (access.json, written by d2dsetup). A passcode record replaces the token
	// gate; the token kind and a missing record fall back to the token above, and with no token the screen stays closed.
	watchAccessFile string
	// -watch-video: the game window as MJPEG on the viewer (off by default; capture only while someone watches).
	video        bool
	videoFPS     int
	videoQuality int
	videoCodec   string // mjpeg | h264 | auto (empty: auto)
	ffmpegPath   string // explicit ffmpeg for the H.264 encoder; empty: next to the bot, then PATH
	videoSource  string // "x11" (private display, default) or "tap" (the d2d view tap's /frame; d2d has no display)
	tapURL       string
	instance     string // set by the parser: the instance whose private display is captured
	// knobs is the tuner's edit for the policy sheet's knob options (set by the backend before startLadder; nil: those
	// options are refused, rule-only options work).
	knobs watch.KnobSetter
	// sensesTier is the knob senses.tier (set by the backend from the tuning before startLadder): 0 = no minimap.
	sensesTier int
	// proposals: the zone proposer's inputs (docs/proposezone.md), set by the backend from the runner and the tuning
	// before startLadder. facts nil: no proposals. A scripted player (--ladder-profile) never gets them.
	proposalFacts func() watch.ProposalFacts
	// adviceSnap and adviceSockets feed the Return screen's advice section (advisewire.go, knob items.advisor); nil snap: no advice.
	adviceSnap    func() *d2.Snapshot
	adviceSockets func(id uint32) int
	inv           *watch.InvAPI        // the inventory page routes (invwire.go); nil: none
	skills        *watch.SkillsAPI     // the skill tree page routes (skillswire.go); nil: none
	loadout       *watch.LoadoutAPI    // the combat loadout routes (loadoutwire.go); nil: the page says it is off
	art           watch.ArtSource      // the game art of the install (artwire.go); nil: /api/art says available:false
	pause         watch.PauseDesk      // the player's Pause command (pausewire.go); nil: none
	playcap       watch.PlayCapDesk    // the play-time cap (playcapwire.go); nil: none (a measured run)
	recall        watch.RecallDesk     // the player's Recall now command (recallwire.go); nil: none
	labels        watch.LabelsDesk     // the item labels toggle (labelswire.go); nil: none
	reset         watch.ResetDesk      // the player's Reset command (resetwire.go); nil: none
	gameDir       string               // the folder with the game's .mpq files, for GET /api/setup/gamecheck ("" = none set)
	characters    watch.CharactersDesk // the Character Select backend (charwire.go, docs/charselect.md); nil: no routes (the Game.exe backend is not wired yet)
	repair        *repair.Controller   // the repair policy (repairwire.go); nil: none
	farm          *goldfarm.Controller // the Farm gold order (repairwire.go); nil: none
	quests        *questboard.Desk     // the quest board desk (questwire.go); nil: no routes
	points        *points.Desk         // the points desk (pointswire.go); nil: no routes
	plan          *agencyWire          // the shadow planner (agencywire.go); nil: no route
	townPlan      func() supply.View   // the Town plan card's source (townplanwire.go); nil: the route stays 503
	// riskFacts is the hero risk meter's reader (bot.Runner.RiskFacts); nil: no meter. monsters is the monster table
	// for the bestiary; nil (no game tables): flavour-only cards.
	riskFacts                              func(zone string) watch.RiskFacts
	monsters                               watch.MonsterTables
	readiness                              http.Handler // GET /api/readiness (readywire.go); nil: none
	danger                                 http.Handler // GET /api/danger (dangerwire.go); nil: none
	farmReset                              func() int
	supportKnobs                           func() any                            // the tuner's values for the support bundle (supportwire.go); nil: none
	supportLayout                          paths.Layout                          // data directory layout of the support bundle's logs and saves
	heroSaves                              func() string                         // the d2d backend's hero save folder (saveFolder over d2dSaveRoots); nil: the layout's instance SaveDir
	knobValue                              func(string) (float64, string, error) // the tuner's Value: the zone clear settings read through it
	db                                     *data.DB                              // the game tables, for the Vault page's tooltip facts; nil: none
	vaultRoot                              string                                // <data>/vaults, where the recorder keeps the hero vaults; empty: no Vault page routes (docs/vault.md)
	explored                               watch.ExploredSource                  // the explored share of /api/hero (Runner.Explored); nil: none
	heroStats                              watch.HeroStatsSource                 // the stats block of /api/hero (readywire.go); nil: none
	awayMin, repeatCooldownMin, quietAfter int
}

func ladderFlags(fs *flag.FlagSet, l *ladderOptions) {
	fs.StringVar(&l.scriptedTaps, "scripted-taps", envOr("D2BOT_SCRIPTED_TAPS", ""), "FILE of a tap script (JSON: quest, chunks, every_s): the quest board taps Start and Hand in by itself on the stepping goroutine, on a grid of virtual time, and writes FILE.taps.json; lockstep d2d only (env D2BOT_SCRIPTED_TAPS; default off, the HTTP tapper of d2scenario stays for sandbox runs)")
	fs.BoolVar(&l.on, "ladder", envBool("D2BOT_LADDER"), "turn the decision ladder on (knob ladder.enabled 1): the T0/T1 points ask a store whose untrained answer is the legacy one; state under <instance state>/ladder (env D2BOT_LADDER; default off)")
	fs.StringVar(&l.profile, "ladder-profile", envOr("D2BOT_LADDER_PROFILE", ""), "with --ladder: a scripted player for drills (cautious, bold, inconsistent, holdout:SEED); default none, a person answers on the watch screen")
	fs.StringVar(&l.store, "ladder-store", envOr("D2BOT_LADDER_STORE", ""), "with --ladder: the store under <instance state>/ladder/runs/NAME; default the run named by D2BOT_RUN (so drills are independent), or the shared store when no run is named; \"shared\" forces the shared store (learning carries on across sessions)")
	fs.BoolVar(&l.watch, "watch", envBool("D2BOT_WATCH"), "with --ladder: serve the player screen (/watch) from this process (env D2BOT_WATCH; default off)")
	fs.StringVar(&l.viewAddr, "watch-addr", envOr("D2BOT_WATCH_ADDR", "127.0.0.1:8891"), "with --watch: listen address of the read-only viewer; non-loopback requires --watch-token or --watch-token-file")
	fs.StringVar(&l.answerAddr, "watch-answer-addr", envOr("D2BOT_WATCH_ANSWER_ADDR", "127.0.0.1:8892"), "with --watch: listen address of the SEPARATE answer route (answer, confirm, revoke, orders); non-loopback requires --watch-token or --watch-token-file")
	fs.StringVar(&l.origins, "watch-origin", envOr("D2BOT_WATCH_ORIGIN", ""), "with --watch: comma list of page origins the answer route accepts (default: the viewer's port on localhost)")
	fs.StringVar(&l.watchToken, "watch-token", envOr("D2BOT_WATCH_TOKEN", ""), "with --watch: access token of the watch screen, separate from the bot API token --token (env D2BOT_WATCH_TOKEN; it shows in ps, prefer --watch-token-file)")
	fs.StringVar(&l.watchTokenFile, "watch-token-file", envOr("D2BOT_WATCH_TOKEN_FILE", ""), "with --watch: file holding the watch token; created with a random token (mode 0600) when missing, and the viewer URL is printed once (env D2BOT_WATCH_TOKEN_FILE)")
	fs.StringVar(&l.watchAccessFile, "watch-access-file", envOr("D2BOT_WATCH_ACCESS_FILE", ""), "with --watch: the access choice file of the setup wizard (access.json): a chosen passcode (login form, cookie, rate limit) replaces the token gate; re-read on every request so `d2dsetup reset-access` needs no restart (env D2BOT_WATCH_ACCESS_FILE)")
	fs.BoolVar(&l.video, "watch-video", envBool("D2BOT_WATCH_VIDEO"), "with --watch: live video of this instance's private game display on the viewer (/stream, /shot.jpg), captured only while someone watches (env D2BOT_WATCH_VIDEO; default off)")
	fs.StringVar(&l.videoSource, "watch-video-source", envOr("D2BOT_WATCH_VIDEO_SOURCE", videoX11), "with --watch-video: where frames come from, x11 (the instance's private display, ffmpeg or import) or tap (the d2d view tap's /frame, for --backend d2d; token from env D2DVIEW_TOKEN) (env D2BOT_WATCH_VIDEO_SOURCE; default x11)")
	fs.StringVar(&l.tapURL, "watch-tap-url", envOr("D2BOT_WATCH_TAP_URL", "http://127.0.0.1:8893"), "with --watch-video-source tap: base URL of the d2dview tap (env D2BOT_WATCH_TAP_URL)")
	fs.IntVar(&l.videoFPS, "watch-video-fps", envInt("D2BOT_WATCH_VIDEO_FPS", 0), "with --watch-video: frames per second of the shared capture (x11: 1 to 30, default 25 = the game's rate; tap: a cap of 1 to 30, default none: the tap's own rate)")
	fs.StringVar(&l.videoCodec, "watch-video-codec", envOr("D2BOT_WATCH_VIDEO_CODEC", codecAuto), "with --watch-video: mjpeg (the /stream only), h264 (also /stream.h264, fails to start without ffmpeg and an H.264 encoder) or auto (h264 when ffmpeg and an encoder are found, else mjpeg) (env D2BOT_WATCH_VIDEO_CODEC; default auto)")
	fs.StringVar(&l.ffmpegPath, "watch-ffmpeg", envOr("D2BOT_FFMPEG", ""), "with --watch-video-codec h264 or auto: the ffmpeg to run (env D2BOT_FFMPEG; default: bin/ffmpeg next to the bot, then PATH)")
	fs.IntVar(&l.videoQuality, "watch-video-quality", envInt("D2BOT_WATCH_VIDEO_QUALITY", 5), "with --watch-video: JPEG quality as ffmpeg -q:v, 2 (best, big) to 31 (small)")
}

func (l ladderOptions) validate(sim bool) error {
	if !l.on {
		switch {
		case l.watch:
			return errors.New("--watch needs --ladder: the screen shows the ladder's thoughts")
		case l.profile != "":
			return errors.New("--ladder-profile needs --ladder")
		case l.watchToken != "" || l.watchTokenFile != "" || l.watchAccessFile != "":
			return errors.New("--watch-token, --watch-token-file and --watch-access-file need --ladder and --watch")
		case l.video:
			return errors.New("--watch-video needs --ladder and --watch")
		}
		return nil
	}
	if sim {
		return errors.New("--ladder needs the real bot runner: use --attach or --managed, not --sim")
	}
	if l.watch {
		if l.watchToken != "" && l.watchTokenFile != "" {
			return errors.New("--watch-token and --watch-token-file are alternatives: give one")
		}
		if l.watchToken == "" && l.watchTokenFile == "" && l.watchAccessFile == "" && !(watch.Loopback(l.viewAddr) && watch.Loopback(l.answerAddr)) {
			return errors.New("--watch on a non-loopback address needs --watch-token, --watch-token-file or --watch-access-file (the bot API --token is not used for the screen)")
		}
	} else if l.watchToken != "" || l.watchTokenFile != "" || l.watchAccessFile != "" {
		return errors.New("--watch-token, --watch-token-file and --watch-access-file need --watch")
	}
	if l.profile == "" && !l.watch {
		return errors.New("--ladder needs someone to answer: add --watch (a person) or --ladder-profile (a scripted player)")
	}
	if l.video {
		if !l.watch {
			return errors.New("--watch-video needs --watch")
		}
		maxFPS := watch.MaxVideoFPS
		if l.videoSource == videoTap {
			maxFPS = watch.MaxTapFPS
		}
		if l.videoFPS != 0 && (l.videoFPS < 1 || l.videoFPS > maxFPS) {
			return fmt.Errorf("--watch-video-fps must be 1 to %d with source %s", maxFPS, l.videoSource)
		}
		if l.videoQuality < 2 || l.videoQuality > 31 {
			return errors.New("--watch-video-quality must be 2 to 31")
		}
		if _, err := l.newVideo(); err != nil { // refuse at start, not when the first viewer comes
			return err
		}
		if _, err := l.newH264(); err != nil {
			return err
		}
	}
	if l.profile != "" {
		if _, _, err := l.source(); err != nil {
			return err
		}
	}
	return nil
}

// source parses -ladder-profile into the decide profile name and seed.
func (l ladderOptions) source() (name string, seed int64, err error) {
	name = l.profile
	if rest, ok := strings.CutPrefix(name, "holdout:"); ok {
		if seed, err = strconv.ParseInt(rest, 10, 64); err != nil {
			return "", 0, fmt.Errorf("--ladder-profile holdout:SEED needs a whole number, got %q", rest)
		}
		name = "holdout"
	}
	if _, err := decide.NewProfile(name, seed); err != nil {
		return "", 0, fmt.Errorf("--ladder-profile: %w", err)
	}
	return name, seed, nil
}

// storeProfile is the store's profile (file name) for this run: the scripted player or "human".
func (l ladderOptions) storeProfile() string {
	if l.profile == "" {
		return "human"
	}
	return strings.ReplaceAll(l.profile, ":", "-")
}

// ladderRig is what startLadder built; nil fields when -watch is off.
type ladderRig struct {
	Ladder *ladder.Ladder
	Hub    *watch.Hub
	Served watch.Served
	Fun    *watch.Fun       // return screen, tally strip and Codex (funwire.go); nil without -watch
	Wallet *currency.Wallet // d.idle mode only: the bot reports the carried marks here (SetCarried) and banks through Wallet.Ledger
	Rec    *watch.Session   // the play session's record (play.go); nil outside `d2bot play`
	Video  *watch.Video
	Pacts  *pactHolder       // the Pacts return section (pactwire.go); nil when Pacts are off
	Senses *senses.Publisher // side-panel minimap source (sensesfeed.go); nil when senses.tier is 0
	Ether  *etherHome        // the account's ETHER wallet (etherwire.go); nil without a vault root or an account ledger

	loops sync.WaitGroup // the hub ticker, the goal-event feed, the session recorder, Pacts and ETHER: all can still write until ctx ends
}

// Wait returns when the rig's background loops have stopped; call it after cancelling the context given to startLadder.
func (r *ladderRig) Wait() {
	if r != nil {
		r.loops.Wait()
	}
}

// StopRec ends the session record (summary written); safe on a nil rig and to call twice.
func (r *ladderRig) StopRec() {
	if r != nil && r.Rec != nil {
		_ = r.Rec.Stop()
	}
}

// enableFunc is bot.(*Runner).EnableLadderWith (a seam for tests).
type enableFunc func(stateDir, profile string, wire bot.LadderWire) (*ladder.Ladder, error)

// startLadder installs the ladder on the runner (call after the goal manager exists and before the runner starts),
// attaches the watch Hub as the thought sink and answer source when -watch is on, and feeds the Hub from the goal
// manager's events and the runner's status. here names the area the hero stands in, for "fight here"; guard says why the
// hero's own guards close a game area now (the "too hard" mark of the orders map; nil: none).
func startLadder(ctx context.Context, l ladderOptions, apiToken, stateDir string, enable enableFunc, m *goals.Manager, status func() goals.Status, here func() string, guard func(areaID int) string) (*ladderRig, error) {
	if !l.on {
		return nil, nil
	}
	watchTok := ""
	if l.watch {
		var err error
		if watchTok, err = l.resolveWatchToken(apiToken); err != nil {
			return nil, err
		}
	}
	rig := &ladderRig{}
	var notes watch.NotesSink
	var orders *watch.GoalsOrders
	wire := func(st *decide.Store, cat *decide.Catalogue, clk decide.Clock) (ladder.Sink, ladder.AnswerSource, error) {
		var src ladder.AnswerSource
		if l.profile != "" {
			name, seed, err := l.source()
			if err != nil {
				return nil, nil, err
			}
			if src, err = ladder.NewProfileSource(name, seed); err != nil {
				return nil, nil, err
			}
		}
		if !l.watch {
			return nil, src, nil
		}
		orders = &watch.GoalsOrders{Q: m, Here: here, Rules: func() []string { return liveRuleKeys(st) }}
		hub, err := watch.New(watch.Config{Store: st, Cat: cat, Clock: clk, Areas: watch.OrderableAreas(), Orders: orders, AreaGuard: guard, WaitForSink: true})
		if err != nil {
			return nil, nil, err
		}
		orders.Hub = hub
		rig.Hub = hub
		if rig.Wallet, err = newWallet(l); err != nil {
			return nil, nil, err
		}
		hub.SetCurrency(rig.Wallet)
		if l.play && stateDir != "" {
			sc := playSessionConfig(l, stateDir, st, cat, clk, watchTok, status, hub, rig)
			if rig.Rec, err = watch.NewSession(sc); err != nil {
				return nil, nil, err
			}
			notes = rig.Rec
		}
		if rig.Fun, err = newFun(l, stateDir, hub, rig.Wallet, st, cat, clk, notes, status, func() string { return pactHalt(rig) }); err != nil {
			return nil, nil, err
		}
		rig.Pacts = registerPactSection(rig.Fun, os.Getenv)
		rig.Fun.Inventory = l.inv
		bindSetsGate(l.inv, rig.Fun)
		rig.Fun.Skills = l.skills
		rig.Fun.Loadout = l.loadout
		bindLoadoutWords(rig.Fun, stateDir, l.storeProfile(), heroName(status), slog.Default())
		bindLoadoutPanels(rig.Fun, hub, stateDir, l.storeProfile(), heroName(status), heroClass(status), l.knobs, slog.Default())
		rig.Fun.Art = artAPI(l.art)
		rig.Fun.Readiness = l.readiness
		rig.Fun.Danger = l.danger
		hub.SetHeroStatsSource(l.heroStats)
		hub.SetSurvivalSource(survivalGlance)
		opsHub.Store(hub)
		hub.SetExplainSource(explainNow)
		hub.SetExploredSource(l.explored)
		hub.SetFarmResetSource(l.farmReset)
		hub.SetPlanSource(func() string {
			if l.points == nil {
				return ""
			}
			return l.points.ActiveTable()
		})
		if l.knobs != nil && l.knobValue != nil {
			rig.Fun.ZoneClear = &watch.ZoneClear{Value: l.knobValue, Set: l.knobs}
		}
		bindRepair(rig.Fun, l.repair, l.farm)
		if l.pause != nil {
			rig.Fun.Pause = watch.NewPauseAPI()
			rig.Fun.Pause.Bind(l.pause)
		}
		if l.playcap != nil {
			rig.Fun.PlayCap = watch.NewPlayCapAPI()
			rig.Fun.PlayCap.Bind(l.playcap)
		}
		if l.recall != nil {
			rig.Fun.Recall = watch.NewRecallAPI()
			rig.Fun.Recall.Bind(l.recall)
		}
		if l.labels != nil {
			rig.Fun.Labels = watch.NewLabelsAPI()
			rig.Fun.Labels.Bind(l.labels)
		}
		if l.reset != nil {
			rig.Fun.Reset = watch.NewResetAPI()
			rig.Fun.Reset.Bind(l.reset)
		}
		rig.Fun.Support = newSupportAPI(l, stateDir, watchTok, apiToken)
		rig.Fun.Setup = watch.NewSetupAPI()
		rig.Fun.Setup.BindGameDir(func() string { return l.gameDir })
		if l.characters != nil {
			rig.Fun.Characters = watch.NewCharactersAPI()
			rig.Fun.Characters.Bind(l.characters)
		}
		rig.Fun.Merc = mercAPI()
		rig.Fun.LootShadow = lootShadowAPI(l.knobValue)
		if stateDir != "" {
			var lst *lootrules.Store
			rig.Fun.LootRules, lst = lootRulesWith(stateDir, l.storeProfile(), l.knobValue)
			rig.Fun.BindLootFilter(lst)
			if l.db != nil { // the filter's base item list comes from the bot's own item tables
				c := loot.BaseCatalog(l.db)
				rig.Fun.SetLootFilterCatalog(&c)
			}
		}
		if l.vaultRoot != "" {
			eh := etherFor(l.currencyDir, l.vaultRoot, vaultOn, func() string { return hub.Hero().Name })
			if rig.Fun.Vault, err = vaultAPIWith(l.vaultRoot, vaultOn, func() string { return hub.Hero().Name }, eh, l.db); err != nil {
				return nil, nil, err
			}
			if eh != nil {
				rig.Fun.Ether = &watch.EtherAPI{Src: eh.Wallet}
				rig.Ether = eh
				hub.SetEtherSource(eh.chip)
			}
		}
		bindQuests(rig.Fun, l.quests)
		bindPoints(rig.Fun, l.points)
		bindPlan(rig.Fun, l.plan)
		bindTownPlan(rig.Fun, l.townPlan)
		bindVaultTabs(rig.Fun)
		if src == nil {
			src = hub // a person answers: the Hub never answers by itself
		}
		return hub, src, nil
	}
	lad, err := enable(stateDir, l.storeProfile(), wire)
	if err != nil {
		return nil, err
	}
	if lad == nil {
		return nil, errors.New("--ladder: the ladder.enabled knob is off")
	}
	rig.Ladder = lad
	if rig.Hub == nil {
		return rig, nil
	}
	vid, err := l.newVideo()
	if err != nil {
		ladder.Install(nil)
		return nil, err
	}
	rig.Video = vid
	so := watch.ServeOptions{ViewAddr: l.viewAddr, AnswerAddr: l.answerAddr, Token: watchTok, Origins: l.origins, Video: vid, Fun: rig.Fun, Notices: saveNotices}
	if vid != nil {
		h, err := l.newH264()
		if err != nil {
			ladder.Install(nil)
			return nil, err
		}
		if h != nil { // a typed nil must not reach the interface
			so.H264 = h
		}
	}
	if os.Getenv("D2BOT_PPROF_HTTP") == "1" {
		dir := stateDir
		if dir == "" {
			dir = os.TempDir()
		}
		so.Profiler = &watch.Profiler{Dir: filepath.Join(dir, "pprof")}
	}
	if pal, err := l.palFeed(vid != nil); err != nil {
		ladder.Install(nil)
		return nil, err
	} else {
		so.PalFeed = pal
	}
	if l.sensesTier >= 1 {
		rig.Senses = &senses.Publisher{}
		adj, err := senses.ShippedAdjacency()
		if err != nil {
			ladder.Install(nil)
			return nil, err
		}
		rig.Senses.SetAdjacency(adj)
		var eng *unlock.Engine
		if rig.Fun != nil && rig.Fun.Unlocks != nil {
			eng = rig.Fun.Unlocks.Engine
		}
		so.Senses = &watch.Senses{Src: rig.Senses, Lock: watch.NewSensesLock(eng, l.sensesTier)}
	}
	so.Update = startUpdater(ctx, l.idleSafe)
	if l.automation != nil {
		so.Automation = l.automation
	}
	if l.watchAccessFile != "" {
		so.Access = &watch.Access{Store: access.NewStore(l.watchAccessFile), Limiter: access.NewLimiter()}
	}
	served, err := rig.Hub.Serve(ctx, so)
	if err != nil {
		ladder.Install(nil)
		return nil, err
	}
	rig.Served = served
	rig.loops.Add(1)
	go func() { defer rig.loops.Done(); rig.Hub.RunTicker(ctx, time.Second) }()
	if rig.Rec != nil {
		rig.loops.Add(1)
		go func() { defer rig.loops.Done(); runSession(ctx, rig.Rec) }()
	}
	ch, unsub := m.Subscribe() // subscribed before startLadder returns: the first events of the run are not lost
	rig.loops.Add(1)
	go func() { defer rig.loops.Done(); feedHub(ctx, rig.Hub, orders, rig.Fun, rig.Rec, ch, unsub, status) }()
	startPacts(ctx, l, rig, m, status, stateDir, os.Getenv)
	startEther(ctx, &rig.loops, rig.Ether, m, func() ether.Hero {
		h := rig.Hub.Hero()
		return ether.Hero{Name: h.Name, Difficulty: etherDifficulty(h.Difficulty)}
	}, func(s string) { slog.Warn(s) })
	return rig, nil
}

// pactHalt is the order queue's stop signal: the reason a Pact paused the hero ("" = none or no Pact yet).
func pactHalt(rig *ladderRig) string {
	if rig.Pacts == nil {
		return ""
	}
	if c := rig.Pacts.ctl.Load(); c != nil {
		return c.Paused()
	}
	return ""
}

// newWallet opens the account ledger of the profile. With the d.idle overlay the mode is its stamp (marks, bank and
// tally); without it the ledger runs in events mode and keeps only the tally, credited from observed events, so vanilla
// d2d and game.exe get the strip too. nil (and no error) only when there is no ledger directory.
func newWallet(l ladderOptions) (*currency.Wallet, error) {
	if l.currencyDir == "" {
		return nil, nil
	}
	mode := currency.EventsMode
	if l.overlayDir != "" {
		var err error
		if mode, err = overlay.Mode(l.overlayDir); err != nil {
			return nil, err
		}
	}
	led, err := currency.Open(l.currencyDir, currency.Options{Mode: mode, Instance: os.Getenv("D2BOT_INSTANCE")})
	if err != nil {
		return nil, err
	}
	if err := led.Verify(); err != nil {
		return nil, fmt.Errorf("currency ledger %s: %w", l.currencyDir, err)
	}
	return currency.NewWallet(mode, led), nil
}

// watchTokenOut receives the one-time viewer URL when a token file is created (the only place a token is ever printed).
var watchTokenOut io.Writer = os.Stderr

// hideTokenLink reports whether the login link must not be written to w: w is a real file that is not a terminal
// (a log file or a pipe into one), where the token would be kept. Other writers (tests, buffers) get the link.
func hideTokenLink(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	return err != nil || st.Mode()&os.ModeCharDevice == 0
}

// minWatchToken is the shortest token accepted from a flag, env or file; generated ones are 32 characters.
const minWatchToken = 16

// resolveWatchToken returns the access token of the watch screen: the flag/env value, the content of the token file
// (created 0600 with a random token on first start), or "" (loopback only, as before). It never equals the bot API token.
func (l ladderOptions) resolveWatchToken(apiToken string) (string, error) {
	tok := l.watchToken
	fresh := false
	if l.watchTokenFile != "" {
		var err error
		if tok, fresh, err = loadOrCreateToken(l.watchTokenFile); err != nil {
			return "", err
		}
		if tok == "" {
			return "", fmt.Errorf("watch token file %s is empty: delete it to have a new token made", l.watchTokenFile)
		}
	}
	if tok == "" {
		return "", nil
	}
	if len(tok) < minWatchToken {
		return "", fmt.Errorf("the watch token must be at least %d characters", minWatchToken)
	}
	if apiToken != "" && tok == apiToken {
		return "", errors.New("the watch token must differ from the bot API token: the screen is shared with testers, the API is not")
	}
	if fresh {
		base := "http://" + l.viewAddr
		if o, _, _ := strings.Cut(l.origins, ","); o != "" {
			base = strings.TrimRight(o, "/") // the page origin is the viewer's public URL
		}
		if hideTokenLink(watchTokenOut) {
			fmt.Fprintf(watchTokenOut, "watch: token created in %s; open %s/watch (the login link is not printed to a file or pipe: run didle open, or read the token file)\n", l.watchTokenFile, base)
		} else {
			fmt.Fprintf(watchTokenOut, "watch: token created in %s; open %s/watch?t=%s\n", l.watchTokenFile, base, tok)
		}
	}
	return tok, nil
}

// loadOrCreateToken reads path, or creates it with 24 random bytes (base64url, 32 characters) and mode 0600.
func loadOrCreateToken(path string) (tok string, created bool, err error) {
	b, err := os.ReadFile(path)
	if err == nil {
		if st, e := os.Stat(path); e == nil && st.Mode().Perm()&0o077 != 0 {
			if e := os.Chmod(path, 0o600); e != nil {
				return "", false, fmt.Errorf("watch token file %s is readable by others and cannot be fixed: %w", path, e)
			}
		}
		return strings.TrimSpace(string(b)), false, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", false, err
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", false, err
	}
	tok = base64.RawURLEncoding.EncodeToString(raw)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", false, err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", false, err
	}
	if _, err := f.WriteString(tok + "\n"); err != nil {
		f.Close()
		return "", false, err
	}
	return tok, true, f.Close()
}

func liveRuleKeys(st *decide.Store) []string {
	var keys []string
	for _, r := range st.Rules() {
		keys = append(keys, r.Key)
	}
	return keys
}

// feedHub forwards the goal manager's events (orders, deaths, kills, area changes) and a status poll to the Hub and,
// when fun is set, to the return screen, tally strip and Codex: the
// uptime source (docs/research/watch-screen-design.md, 3.5).
// feedStep, when set by a test, runs at the start of each feed-loop status tick.
var feedStep func()

func feedHub(ctx context.Context, hub *watch.Hub, o *watch.GoalsOrders, fun *watch.Fun, rec *watch.Session, ch <-chan goals.Event, unsub func(), status func() goals.Status) {
	defer unsub()
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-ch:
			if !ok {
				return
			}
			o.OnGoalEvent(ev)
			if rec != nil && ev.Type == goals.EvDeath {
				rec.OnDeath()
			}
			if fun != nil {
				fun.OnGoalEvent(ev)
			}
		case <-tick.C:
			if feedStep != nil {
				feedStep()
			}
			if status != nil {
				o.OnStatus(status())
			}
			if fun != nil {
				fun.Settle()
			}
		}
	}
}

// ladderEnv switches the knob when the flag asks for it; the knob stays what the config file says otherwise.
func ladderEnv(l ladderOptions, t *env.Tuning) {
	if l.on {
		t.Ladder.Enabled = 1
		if l.profile != "" {
			t.Ladder.Cards = 1 // a scripted player exists to answer cards: the drills that use one need them open
		}
	}
}

// playerTuning is the early-game pace preset of the player and tester profile (TASK-183, docs/soaks/recoverypace.md): the
// knobs that end the gold loop sooner. It applies only with the ladder on (`d2bot play`, the tester container); gate and
// soak runs do not set the ladder and keep the code defaults. A key the config file already sets wins, and a saved
// tuning.json layers its edited keys over the preset (a saved 0 still wins), so an arm can switch a preset knob off by
// writing the old value. Full order: docs/knobs.md section 1.
var playerTuning = apppreset.PlayerTuning

// dIdleTuning is laid under the player preset when the d.idle overlay is on (user decision 2026-12-08, ADR 0024): the
// ladder-only runewords are part of d.idle mode. The knob is the one switch: d2dConfig adds the engine's
// --ladder-runewords from it, so the flag and the planner cannot disagree. Vanilla runs (no overlay) keep the knob at 0.
// The same preset turns on the finished player-facing Vault and Return features (user rule 2026-12-08: no advertised
// feature ships off in the app): the gold reveal (the bundle passes the engine's --vault-pay), the Equip order flow that
// backs the instant equip, the sell prompt, and the advice lines (lines only, never moves an item). Measured runs stay
// forced off by their own guards (D2BOT_RUN) and lab defaults are untouched.
var dIdleTuning = apppreset.DIdleTuning

// withPlayerTuning returns cfg with the player preset laid under its own tuning keys. A copy: cfg.Tuning is not changed.
func withPlayerTuning(cfg bot.Config, l ladderOptions) bot.Config {
	if !l.on {
		return cfg
	}
	m := make(map[string]float64, len(playerTuning)+len(dIdleTuning)+len(cfg.Tuning))
	for k, v := range playerTuning {
		m[k] = v
	}
	if l.overlayDir != "" {
		for k, v := range dIdleTuning {
			m[k] = v
		}
	}
	for k, v := range cfg.Tuning {
		m[k] = v
	}
	cfg.Tuning = m
	return cfg
}

// ladderPost is ladderEnv as a Tuner hook: a saved tuning file or a viewer edit rebuilds the whole tuning and must not
// turn the flag off. Nil without the flag, so the config file and tuning.json stay authoritative.
func ladderPost(l ladderOptions) func(*env.Tuning) {
	if !l.on {
		return nil
	}
	return func(t *env.Tuning) { ladderEnv(l, t) }
}

// hereFunc names the area of the runner's last snapshot ("" when unknown).
func hereFunc(r *bot.Runner) func() string {
	return func() string {
		s := r.LastSnapshot()
		if s == nil || s.Player == nil {
			return ""
		}
		if c := r.Catalog(); c != nil {
			if n := c.AreaName(s.Player.Area); n != "" {
				return n
			}
		}
		return status.AreaName(s.Player.Area)
	}
}

// ladderDir is the decision store's directory, made only when -ladder is on. The shared store is <state>/ladder and
// carries learning across sessions; a named run (--ladder-store, else D2BOT_RUN) gets <state>/ladder/runs/NAME, so
// two drills on one instance do not see each other's thoughts and rules (t0drill Result 2, defect 7).
func ladderDir(stateDir string, l ladderOptions) (string, error) {
	shared := filepath.Join(stateDir, "ladder")
	name := l.store
	if !l.on {
		return shared, nil
	}
	if name == "" {
		name = os.Getenv("D2BOT_RUN")
	}
	if name == "" || name == "shared" {
		return shared, nil
	}
	if strings.ContainsAny(name, `/\:`) || strings.Contains(name, "..") || name[0] == '.' {
		return "", fmt.Errorf("--ladder-store / D2BOT_RUN %q is not a plain name", name)
	}
	return filepath.Join(shared, "runs", name), nil
}

// logLadder prints the one startup line.
func logLadder(log *slog.Logger, l ladderOptions, rig *ladderRig, dir string) {
	if rig == nil {
		return
	}
	args := []any{"profile", l.storeProfile(), "dir", dir}
	if rig.Hub != nil {
		args = append(args, "view", rig.Served.View.String(), "answer", rig.Served.Answer.String())
	}
	log.Info("ladder on", args...)
}

// newCapture builds the JPEG frame source of -watch-video: the d2dview tap, or the capture of the instance's own private
// display (100+N, the rule of launch.XvfbDisplay), never the desktop.
func (l ladderOptions) newCapture() (watch.CaptureFunc, error) {
	switch l.videoSource {
	case videoTap:
		return watch.TapCapture(watch.TapOptions{URL: l.tapURL, Token: os.Getenv("D2DVIEW_TOKEN"), FPS: l.videoFPS, Quality: l.videoQuality})
	case videoX11, "":
	default:
		return nil, fmt.Errorf("--watch-video-source must be %s or %s, not %q", videoX11, videoTap, l.videoSource)
	}
	fps := l.videoFPS
	if fps == 0 {
		fps = watch.DefaultVideoFPS
	}
	in := launch.Instance{ID: l.instance}
	if !launch.ValidID(l.instance) || in.Num() <= 0 {
		return nil, fmt.Errorf("--watch-video: instance %q has no private display (only i1..i9; i0 runs on the desktop)", l.instance)
	}
	return watch.ExecCapture(watch.CaptureOptions{Display: launch.XvfbDisplay{Num: 100 + in.Num()}.Name(), FPS: fps, Quality: l.videoQuality, AllowPoll: os.Getenv("D2BOT_WATCH_VIDEO_ALLOW_POLL") == "1"})
}

// newVideo builds the MJPEG game video for -watch-video. nil when the flag is off.
func (l ladderOptions) newVideo() (*watch.Video, error) {
	if !l.video {
		return nil, nil
	}
	capture, err := l.newCapture()
	if err != nil {
		return nil, err
	}
	return watch.NewVideo(watch.VideoOptions{Capture: capture})
}

// Codec names of --watch-video-codec.
const (
	codecAuto  = "auto"
	codecMJPEG = "mjpeg"
	codecH264  = "h264"
)

// newH264 builds the H.264 relay of contract 1.7 beside the MJPEG video. nil, nil when the video is off, the codec is mjpeg,
// or (auto only) ffmpeg or an H.264 encoder is missing: the viewer then has MJPEG alone and /api/config says so. With h264
// forced the same shortfall is an error at start. Nothing runs until the first viewer (the relay starts ffmpeg lazily).
func (l ladderOptions) newH264() (*h264.Relay, error) {
	switch l.videoCodec {
	case "", codecAuto, codecH264, codecMJPEG:
	default:
		return nil, fmt.Errorf("--watch-video-codec must be %s, %s or %s, not %q", codecMJPEG, codecH264, codecAuto, l.videoCodec)
	}
	if !l.video || l.videoCodec == codecMJPEG {
		return nil, nil
	}
	forced := l.videoCodec == codecH264
	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	bin, err := h264.FindFFmpeg(l.ffmpegPath, exeDir)
	if err == nil {
		var enc h264.Encoder
		if enc, err = h264.ChooseEncoder(bin, runtime.GOOS, "", nil, nil); err == nil {
			var capture watch.CaptureFunc
			if capture, err = l.newCapture(); err != nil {
				return nil, err
			}
			fps := l.videoFPS
			if fps == 0 {
				fps = watch.DefaultVideoFPS
			}
			return h264.New(h264.Config{Options: h264.Options{FromFrames: true, FPS: fps, Encoder: enc}, Frames: h264.FrameSource(capture), Binary: bin, WaitKey: true})
		}
	}
	if forced {
		return nil, fmt.Errorf("--watch-video-codec h264: %v", err)
	}
	slog.Info("watch video: H.264 off, serving MJPEG only", "why", err.Error())
	return nil, nil
}

// palFeed relays the tap's lossless picture feed (docs/video-feed.md) unless D2_PALETTE_FEED=0
// and the video comes from the tap; nil otherwise (MJPEG only).
func (l ladderOptions) palFeed(hasVideo bool) (*watch.PalFeed, error) {
	if !hasVideo || l.videoSource != videoTap {
		return nil, nil
	}
	if !env.PaletteFeedOn() {
		return nil, nil
	}
	return watch.PalFeedRelay(l.tapURL, os.Getenv("D2DVIEW_TOKEN"))
}

const (
	videoX11 = "x11"
	videoTap = "tap"
)

func envInt(key string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return n
	}
	return def
}

// tapDesk is the part of the quest board desk the scripted taps press.
type tapDesk interface {
	View() questboard.View
	Start(quest, chunk string) questboard.Reply
	HandIn(quest, chunk string) questboard.Reply
}

// tapClock is the lockstep clock the scripted taps ride on (d2denv.LateClock).
type tapClock interface {
	Now() time.Time
	OnSleep(fn func()) bool
}

// installScriptedTaps loads the tap script and runs the engine after every lockstep sleep, i.e. on the goroutine that steps the
// game, so a tap is a function of the stepped ticks and not of a wall-clock poll (design 2.8 step 3). The board is read only when
// the virtual grid point is due. U: that Desk.Start and Desk.HandIn are safe to call from inside a Sleep of the bot loop (they
// take the desk's own lock; a Sleep made while the desk lock is held would deadlock): the hook is not re-entered, and the first
// live pair (docs/probes) is the proof.
func installScriptedTaps(clk tapClock, desk tapDesk, file string, log *slog.Logger) error {
	b, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("--scripted-taps: %w", err)
	}
	script, err := scenario.ParseTapScript(b)
	if err != nil {
		return fmt.Errorf("--scripted-taps %s: %w", file, err)
	}
	if desk == nil {
		return errors.New("--scripted-taps: the quest board is not wired (no hero board)")
	}
	eng := scenario.NewTapEngine(script)
	t0 := clk.Now()
	out := file + ".taps.json"
	if !clk.OnSleep(func() {
		v := clk.Now().Sub(t0).Seconds()
		if !eng.Due(v) {
			return
		}
		tap := eng.Poll(desk.View(), v, func(verb, quest, chunk string) {
			var rep questboard.Reply
			if verb == "handin" {
				rep = desk.HandIn(quest, chunk)
			} else {
				rep = desk.Start(quest, chunk)
			}
			log.Info("scripted tap", "tap", verb+" "+chunk, "quest", quest, "virtual_s", v, "ok", rep.OK, "code", rep.Code, "reason", rep.Reason)
		})
		if tap != "" {
			if j, err := json.Marshal(eng.Taps); err == nil {
				_ = os.WriteFile(out, j, 0o644)
			}
		}
	}) {
		return errors.New("--scripted-taps needs a lockstep d2d (the taps ride on its stepping goroutine)")
	}
	log.Info("scripted taps on", "file", file, "quest", script.Quest, "every_s", script.EveryS)
	return nil
}
