package main

import (
	"context"
	"d2lod-bot/internal/automation"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"d2lod-bot/internal/api"
	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2denv"
	"d2lod-bot/internal/d2dinput"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/event"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/overlay"
	"d2lod-bot/internal/questmem"
	"d2lod-bot/internal/server"
)

// The d2d backend (docs/d2d-bot.md): `d2bot --backend d2d` runs the same goal manager, planner, dashboard/API and
// shutdown sequence against a d2d process instead of Game.exe. --attach means a d2d already listens on the socket,
// --managed means d2bot starts (and on stop saves and quits) one.

type d2dOptions struct {
	backend   string // "" or "game": Game.exe memory backend, "d2d"
	sock      string
	dial      string // --d2d-dial: connect here instead of sock (a tap in front of d2d; --managed still launches d2d on sock)
	bin       string
	data      string
	class     int // d2d UI-order class of a NEW character; -1 loads the saved character --char from the select screen
	seed      int64
	noSave    bool
	toggle    string
	extraArgs string
	nice      int
	linkWait  time.Duration
	linkIdle  time.Duration
	overlay   string // --overlay-dir: d.idle mode table overlay (docs/overlay.md); "" = vanilla
	attach    bool   // --d2d-attach: the confirmation that a d2d this bot did not start may be driven
}

func (d d2dOptions) on() bool { return d.backend == "d2d" }

func d2dFlags(fs *flag.FlagSet, d *d2dOptions) {
	fs.StringVar(&d.backend, "backend", envOr("D2BOT_BACKEND", "game"), "game backend: game (Game.exe memory, default) or d2d (native d2d over its control channel, docs/d2d-bot.md) (env D2BOT_BACKEND)")
	fs.StringVar(&d.sock, "d2d-sock", envOr("D2D_SOCK", ""), "d2d backend: control socket (env D2D_SOCK; default <run dir>/d2d-<instance>.sock)")
	fs.StringVar(&d.dial, "d2d-dial", envOr("D2D_DIAL", ""), "d2d backend: dial this socket instead of --d2d-sock (a tap such as cmd/d2dview listens here and forwards to d2d, which --managed still launches on --d2d-sock) (env D2D_DIAL)")
	fs.StringVar(&d.bin, "d2d-bin", envOr("D2D_BIN", ""), "d2d backend, --managed: path of the private d2d fork binary (env D2D_BIN)")
	fs.StringVar(&d.data, "d2d-data", envOr("D2D_DATA", ""), "d2d backend, --managed: d2d's --data dir (MPQs) (env D2D_DATA)")
	fs.IntVar(&d.class, "d2d-class", -1, "d2d backend, --managed: class index (d2d UI order, 1 = Necromancer) of a NEW character; -1 loads the saved --char")
	fs.Int64Var(&d.seed, "seed", 0, "d2d backend, --managed: map seed passed to d2d (0 = random layout); with --sim-seed-free runs this makes the world deterministic")
	fs.BoolVar(&d.noSave, "no-save", false, "d2d backend, --managed: run d2d with --no-save (a throwaway character that is never written)")
	fs.StringVar(&d.toggle, "toggle", "", "d2d backend, --managed: d2d QoL toggles, e.g. autoloot=off,autoparty=off (passed as --toggle)")
	fs.StringVar(&d.extraArgs, "d2d-args", "", "d2d backend, --managed: extra d2d arguments, space separated (e.g. --lockstep)")
	fs.IntVar(&d.nice, "d2d-nice", 10, "d2d backend, --managed: run d2d under nice -n (0 = off)")
	fs.StringVar(&d.overlay, "overlay-dir", envOr(overlay.Env, ""), "d2d backend: d.idle mode, merge our table fragments from <dir>/excel/*.txt (docs/overlay.md); passed to a --managed d2d and applied to the bot's own data cache; default off = vanilla (env D2_OVERLAY_DIR)")
	fs.BoolVar(&d.attach, "d2d-attach", envBool("D2D_ATTACH"), "d2d backend, --attach: confirm that the d2d on the socket is yours; --attach alone is refused (one control client per d2d, a stranger's d2d would be driven) (env D2D_ATTACH)")
	fs.DurationVar(&d.linkIdle, "d2d-linkidle", 0, "d2d backend: [dark-launch] end the arrival link wait when no neighbour linked for this long (0 = off)")
	fs.DurationVar(&d.linkWait, "d2d-linkwait", 0, "d2d backend: how long arriving in a level waits for d2d to link the neighbour levels (0 = default)")
}

func (d *d2dOptions) validate(o options) error {
	switch d.backend {
	case "", "game":
		d.backend = ""
		if d.overlay != "" {
			return errors.New("--overlay-dir is d.idle mode and needs --backend d2d (Game.exe cannot load our rows)")
		}
		return nil
	case "d2d":
	default:
		return fmt.Errorf("--backend %q: want game or d2d", d.backend)
	}
	if o.sim {
		return errors.New("--backend d2d does not combine with --sim")
	}
	if o.dry {
		return errors.New("--dry is not available on the d2d backend yet (it reads game memory)")
	}
	if o.attach && !d.attach {
		return errors.New("--backend d2d --attach drives a d2d this bot did not start: add --d2d-attach to confirm the socket is yours (docs/d2d-wire.md)")
	}
	if o.managed && d.bin == "" {
		return errors.New("--backend d2d --managed needs the d2d binary (--d2d-bin or D2D_BIN)")
	}
	if d.overlay != "" {
		if _, err := overlay.Mode(d.overlay); err != nil {
			return err
		}
	}
	// internal/data reads the twin from the environment (one switch for the cache stamp and the merge).
	return os.Setenv(overlay.Env, d.overlay)
}

// d2dSock is the control socket: the flag/env, else one per instance in the run dir.
func d2dSock(o options) string {
	if o.d2d.sock != "" {
		return o.d2d.sock
	}
	run := o.layout.Run()
	if run == "" {
		run = os.TempDir()
	}
	return filepath.Join(run, "d2d-"+instanceID(o)+".sock")
}

// answers pings a few times: one lost ping on a loaded box must not make a stranger's d2d look absent (the managed
// launch would then remove its socket file).
func answers(ctx context.Context, p *d2denv.Proc) bool {
	for i := 0; i < 3; i++ {
		if p.Alive(ctx) {
			return true
		}
		time.Sleep(300 * time.Millisecond)
	}
	return false
}

// socketListens reports whether something accepts on the control socket. It is the widest "a d2d may be running"
// test: a d2d too busy to answer a ping still accepts.
func socketListens(sock string) bool {
	c, err := net.DialTimeout("unix", sock, 2*time.Second)
	if err != nil {
		return false
	}
	c.Close()
	return true
}

// ownerFile marks a socket whose d2d a managed d2bot started: only such a d2d is quit by --clean-start. The d2d control
// socket takes one client and has no authentication, so a bot must never drive or kill a d2d it cannot show it owns
// (a bot once connected to another agent's d2d on the shared fork socket).
func ownerFile(sock string) string { return sock + ".owner" }

func markOwned(sock string, pid int) {
	_ = os.WriteFile(ownerFile(sock), []byte(fmt.Sprintf("d2bot %d d2d %d\n", os.Getpid(), pid)), 0o600)
}

func ownedSocket(sock string) bool {
	_, err := os.Stat(ownerFile(sock))
	return err == nil
}

// openTables is data.Open; tests replace it with a synthetic table set.
var openTables = data.Open

// d2dSeams presets single seams (tests); runD2D fills the nil ones with the real stack (d2dwire.go). Nil fields would run the
// "not yet" stubs.
var d2dSeams d2denv.Seams

// d2dCharName is the hero a managed d2d plays.
func d2dCharName(o options) string {
	if o.char == "" {
		return "D2dbot"
	}
	return o.char
}

func d2dConfig(o options, log *slog.Logger, tune *env.Tuning, db *data.DB, home string) d2denv.Config {
	name := d2dCharName(o)
	class := o.d2d.class
	if o.managed {
		class = classForStart(class, home, name, log)
	}
	cfg := d2denv.Config{
		ID: env.InstanceID(o.instance), Log: log, Tune: tune, Data: db, Sock: d2dSock(o), Dial: o.d2d.dial, LinkWait: o.d2d.linkWait, LinkIdle: o.d2d.linkIdle,
		Spec: d2dinput.Spec{Name: name, Class: class, Seed: o.d2d.seed, NoSave: o.d2d.noSave},
	}
	if o.managed {
		cfg.Bin, cfg.DataDir, cfg.Nice, cfg.Home = o.d2d.bin, o.d2d.data, o.d2d.nice, home
		cfg.LogFile = filepath.Join(home, "d2d.out")
		cfg.SaveDir = d2dSaveFolder(home)
		if o.d2d.toggle != "" {
			cfg.ExtraArgs = append(cfg.ExtraArgs, "--toggle", o.d2d.toggle)
		}
		if o.d2d.overlay != "" {
			cfg.ExtraArgs = append(cfg.ExtraArgs, "--overlay-dir", o.d2d.overlay)
		}
		if tune != nil && tune.Items.LadderRunewords != 0 {
			cfg.ExtraArgs = append(cfg.ExtraArgs, "--ladder-runewords") // ADR 0024: the engine side of items.ladderRunewords
		}
		cfg.ExtraArgs = append(cfg.ExtraArgs, strings.Fields(o.d2d.extraArgs)...)
	}
	return cfg
}

// memQuestSource is the in-game quest words source of this env's reader (task.go): questmem for the memory reader,
// the "dump quests" source for d2d, none otherwise. A nil result means the save file is all there is.
func memQuestSource(e *env.Env) memQuests {
	switch r := e.Read.(type) {
	case *d2.Reader:
		if r != nil {
			return questmemFor(r)
		}
	case *d2denv.Reader:
		qs := &d2denv.QuestSource{Src: r.Source}
		if e.Clock != nil {
			qs.Now = e.Clock.Now // virtual under lockstep: a wall 200 ms cache outlives many stepped seconds
		}
		return qs
	}
	return nil
}

// runD2D is runLive for the d2d backend: same runner, goal manager, API and shutdown order, no Game.exe, no
// recycler (a d2d restart is Cycler.NewGame, not memory heap hygiene).
// seeDeps lets a test read the runner's dependencies as runD2D assembled them (the wiring test); nil in production.
var seeDeps func(bot.Deps)

func runD2D(ctx context.Context, o options, log *slog.Logger) error {
	cfg, err := bot.LoadConfig(o.config)
	if err != nil {
		return err
	}
	ip, err := instancePaths(o, log)
	if err != nil {
		return err
	}
	o.ladder.currencyDir = currencyDirFor(ip.State()) // early: the vault keeper wires its Ether payer from it
	o.ladder.overlayDir = o.d2d.overlay               // early: the player preset turns the ladder runewords on only in d.idle mode
	if cfg.DeathLogPath == "" {
		cfg.DeathLogPath = ip.Deaths()
	}
	if len(cfg.DisableObserve) == 0 {
		cfg.DisableObserve = []string{"kill", "drop", "potion"}
	}
	cfg = withGearPolicy(withPlayerTuning(cfg, o.ladder))
	mi, overlay, err := bot.StartOverlay(cfg)
	if err != nil {
		return err
	}
	tune, warns, err := cfg.BuildTuningWith(mi.Mode, overlay, "")
	if err != nil {
		return err
	}
	log.Info(bot.ModeLine(mi, overlay, ""))
	for _, w := range warns {
		log.Warn("tuning knob skipped", "detail", w)
	}
	var gate *automation.Gate
	if automationWanted(o) {
		if gate, err = newAutomationGate(o, ip.State()); err != nil {
			return err
		}
		o.ladder.automation = gate
	}
	tuner, err := bot.NewTunerAuto(&tune, cfg, filepath.Join(ip.State(), "tuning.json"), automationPost(gate, cfg), ladderPost(o.ladder))
	if err != nil {
		return err
	}
	if err := tuner.SetMode(mi.Mode, overlay.Values("")); err != nil {
		return err
	}
	var db *data.DB
	if o.gameDir != "" {
		if db, err = openTables(o.gameDir, filepath.Join(o.data, "cache", "tables")); err != nil {
			log.Warn("game tables unavailable; running without a catalog", "gamedir", o.gameDir, "err", err)
			db = nil
		}
	}
	if db != nil {
		db.LadderRunewords = tune.Items.LadderRunewords != 0
	}
	if o.managed {
		if err := os.MkdirAll(filepath.Dir(d2dSock(o)), 0o700); err != nil {
			return err
		}
	}
	// Before d2dConfig: classForStart reads an empty save as "create a new hero". Never while a d2d listens on the
	// socket: it may be writing the file in place, and a restore under it would lose the hero's last minutes.
	d2dLive := o.managed && socketListens(d2dSock(o))
	if o.managed {
		repairSaveUnlessLive(d2dLive, d2dSock(o), filepath.Join(ip.Dir(), "d2d"), ip.State(), d2dCharName(o), log)
	}
	be, err := d2denv.Build(ctx, d2dConfig(o, log, &tune, db, filepath.Join(ip.Dir(), "d2d")))
	if err != nil {
		return err
	}
	defer be.Close()
	if o.managed && answers(ctx, be.Proc) {
		if !o.cleanStart {
			return fmt.Errorf("a d2d already answers on %s: use --attach --d2d-attach, or --clean-start to replace one this bot started", d2dSock(o))
		}
		if !ownedSocket(d2dSock(o)) {
			return fmt.Errorf("a d2d answers on %s but this bot did not start it (no %s): refusing to quit it", d2dSock(o), ownerFile(d2dSock(o)))
		}
		log.Warn("clean start: quitting the d2d left over from the previous d2bot")
		qctx, qc := context.WithTimeout(ctx, 10*time.Second)
		_ = be.Client.Quit(qctx)
		qc()
		for i := 0; i < 40 && be.Proc.Alive(ctx); i++ {
			time.Sleep(250 * time.Millisecond)
		}
	}
	if d2dLive {
		// The repair was skipped above and the start config was read from the unchecked file: check it now that the
		// old d2d is gone, and start over when it had to be restored.
		if socketListens(d2dSock(o)) {
			return fmt.Errorf("the d2d on %s did not quit: its save is not checked while it runs", d2dSock(o))
		}
		if repairSaveAtStart(filepath.Join(ip.Dir(), "d2d"), ip.State(), d2dCharName(o), log) {
			return fmt.Errorf("save repaired after the old d2d quit: restart to load the restored hero")
		}
	}
	e := be.Env
	if err := be.Start(ctx, 0); err != nil {
		if errors.Is(err, d2denv.ErrStartupExit) {
			return &exitError{exitStartup, fmt.Errorf("d2d: %w%s", err, startupHint(err.Error()))}
		}
		return fmt.Errorf("d2d: %w", err)
	}
	if o.managed {
		markOwned(d2dSock(o), be.Proc.PID())
		defer os.Remove(ownerFile(d2dSock(o)))
	}
	log.Info("d2d backend up", "sock", d2dSock(o), "managed", o.managed, "lockstep", be.Clock.Lockstep())
	if gate != nil {
		qr := newSaveQuestReader(func() string { return saveDirOf(ctx, o) }, func() string { return d2dCharName(o) })
		qr.mem = memQuestSource(e)
		go watchFeats(ctx, gate, qr, saveDirOf(ctx, o), tuner, mi.Mode, overlay.Values(""), log, 30*time.Second)
	}

	var cat bot.Catalog
	if db != nil {
		cat = bot.NewDataCatalog(db)
	}
	disp := newDisplay(cat)
	disp.tips.set(db, func(id uint32) ([]string, int, bool) {
		ex, ok := be.Reader.ItemExtra(id)
		return ex.Tooltip, ex.Sockets, ok
	})
	bus := event.NewBus(instanceID(o), nil)
	nv := be.Navigator()
	ref := &runnerRef{}
	if err := newInvDesk(ip.State(), disp, ref); err != nil {
		return err
	}
	seams := d2dSeams // tests may preset single seams; the real stack fills the rest
	charName := o.char
	if charName == "" {
		charName = "D2dbot"
	}
	// Every folder d2d may keep saves in on this system and layout (d2dsaveroots.go): the Characters page, the saved exp
	// and the support bundle search the same list.
	saveRoots := d2dSaveRootsHere(ip.Dir(), dataRootOf(o))
	var savedExp func() (uint32, bool)
	if o.managed {
		savedExp = d2dSavedExp(d2dHeroRoots(filepath.Join(ip.Dir(), "d2d"), saveRoots), func() string { return charName })
	}
	ref.aw = wireAgency(db, e, func() string { return charName }, be.Clock.Now, log)
	deps := bot.Deps{SavedExp: savedExp, Mover: moverAdapter{nv}, Cycler: be.Cycler, CorpseTake: d2dCorpse{be.Client}, Catalog: cat, Health: d2dHealth(be.Proc, be.Beat, func() bool { return be.Clock.Lockstep() || ref.frozen() }, be.Clock.LastStep, log),
		OnSnapshot: chainSnap(disp.OnSnapshot, ref.aw.OnSnapshot, cubeSnap(db, activeCube.Load)), Bus: bus, Restart: func(ctx context.Context) error { return be.Cycler.NewGame(ctx, "") }}
	if !o.d2d.noSave { // --no-save answers err no character store; game.exe has no control channel at all
		deps.Saver = be.Client
	}
	if o.managed {
		deps.DiskLow = saveDiskGuard(filepath.Join(ip.Dir(), "d2d"), ip.State(), log)
	}
	if os.Getenv("D2BOT_RUN") == "" { // a measured run is never paused (docs/pause.md)
		deps.Freezer = d2denv.NewFreezer(be.Client, be.Clock)
	}
	deps.ZoneShadow = wirePower(db)                                                 // shadow margin line next to the planner line, log only (survival slice S-B)
	deps.ZoneChoice, deps.ZoneObserve = wireSurvival(db, ip.Ledger(), be.Clock.Now) // shadow choice and ledger (S-C)
	// Rig and town copy the Env by value, before bot.New installs Env.Emit: they would emit into nothing (kills, potions,
	// drops never reached the goal manager, summary 0 kills). Give them a forwarder bound to the runner later.
	var feedFighter *combat.Fighter
	var labels *labelsDesk
	var pverbs *pointVerbs
	emit := &lateEmit{}
	e.Emit = emit.send
	if db != nil { // combat and town need the game tables; without them the "not yet" stubs stay
		st := buildD2DStack(ctx, o, be, nv, db, cfg, ref, log)
		feedFighter = st.cb.f
		pverbs = st.pointVerbs
		if seams.Fighter == nil {
			seams.Fighter = st.seams().Fighter
		}
		if seams.Town == nil {
			seams.Town = st.seams().Town
		}
		if seams.Loot == nil { // D2DLOOP: the seam existed but was never copied here, so no pickup ever ran (gold stayed 0)
			seams.Loot = st.seams().Loot
		}
		deps.Leveler, deps.Gear, deps.Quester, deps.Task, deps.Prepare = st.leveler, st.gear, st.quester, st.task, st.prepare
		labels = newLabelsDesk(be.Client, ip.State(), func() string { return charName })
		prepare := deps.Prepare
		deps.Prepare = func(ctx context.Context) error {
			_ = labels.Apply(ctx)
			if prepare == nil {
				return nil
			}
			return prepare(ctx)
		}
	} else {
		log.Warn("no game tables (--gamedir): combat, town and campaign goals stay off on d2d")
	}
	mercStatePath = filepath.Join(ip.State(), "merc.json")
	installMercSeam(&seams)
	fighter, town, loot := be.Behaviors(seams, nv)
	deps.Fighter, deps.Town = fighter, town
	deps.PlayerGear = playerGear(ref)
	deps.VaultKeep = vaultKeepDep(ref) // F1: without it every Keep/Equip/Reveal order stays queued on d2d
	if loot != nil {
		deps.Loot = loot
	}
	cy := be.Cycler
	e.Emit = nil // bot.New installs the runner's own and lateEmit forwards to it
	if seeDeps != nil {
		seeDeps(deps)
	}
	runner, err := bot.New(e, deps, cfg)
	if err == nil {
		ref.p.Store(runner)
		runner.SetModeApply(bot.NewModeApply(tuner, log))
		be.Proc.LeaveWhy = runner.LeaveReason
		wireGoldFarm(ref, runner)
		wireQuestBoard(ip.State(), ref, runner, log.Info)
		desk := wirePoints(ip.State(), charName, ref, runner, e, be.Client, db, pverbs)
		wireRespecD2D(runner, desk, e, be.Client, db, deps.Prepare, func() string { return charName })
		emit.bind(e.Emit)
		e.Emit = emit.send
	}
	if err != nil {
		return err
	}
	disp.run = runner
	m, err := goals.New(d2dGoalsOptions(runner, ip.Goals(), taskChain(runner.DifficultyGate), be.Clock,
		func(f string, a ...any) { log.Info("goals", "msg", sprintf(f, a...)) }))
	if err != nil {
		return err
	}
	ldir, err := ladderDir(ip.State(), o.ladder)
	if err != nil {
		return err
	}
	o.ladder.overlayDir = o.d2d.overlay
	o.ladder.ladderRunewords = tune.Items.LadderRunewords != 0
	o.ladder.currencyDir = currencyDirFor(ip.State())
	if err := useFirsts(o.ladder, runner); err != nil {
		return err
	}
	o.ladder.knobs = knobSetter(tuner)
	o.ladder.knobValue = tuner.Value
	setOpsKnobs(tuner)
	o.ladder.supportKnobs, o.ladder.supportLayout = func() any { return tuner.Snapshot().Values }, o.layout
	o.ladder.inv = invAPI(ref.inv)
	o.ladder.skills = skillsAPI(db, ref, log)
	o.ladder.loadout = wireLoadout(ip.State(), func() string { return charName }, feedFighter, ref, db, log).api()
	o.ladder.art = artSource(o.gameDir, o.data, db)
	o.ladder.db = db
	if o.data != "" {
		o.ladder.vaultRoot = filepath.Join(o.data, "vaults") // the recorder's root (wireVault): the Vault page reads the same stores
		// The account's ETHER wallet gives these stores their capacity (owned tiers); the ladder wiring adds the hero and the routes.
		etherFor(o.ladder.currencyDir, o.ladder.vaultRoot, vaultOn, nil)
	}
	o.ladder.repair, o.ladder.farm = ref.rep, ref.gf
	o.ladder.quests = ref.qd
	o.ladder.points = ref.pd
	o.ladder.plan = ref.aw
	o.ladder.townPlan = townPlanSource(ref)
	o.ladder.pause = pauseDesk(runner, ip.State())
	ref.pc = newPlayCap(runner, ip.State(), be.Clock.Now, log)
	o.ladder.playcap = capDesk(ref.pc)
	o.ladder.recall = recallDesk(runner)
	if labels != nil {
		o.ladder.labels = labels
	}
	o.ladder.reset = resetDesk(runner, ip.State())
	var leave func(context.Context) error
	if o.managed { // the bot owns this d2d: Save and Exit it (not Cycler.LeaveGame, which would re-enter the old character)
		leave = be.Proc.SaveExit
	}
	o.ladder.gameDir = o.gameDir
	if o.ladder.gameDir == "" {
		o.ladder.gameDir = o.d2d.data
	}
	heroSaves := saveFolder(saveRoots, func() string { return charName })
	o.ladder.characters = charactersDesk(ip, func() string { return charName }, heroSaves, runner, leave)
	o.ladder.heroSaves = heroSaves
	o.ladder.sensesTier = tune.Senses.Tier
	o.ladder.proposalFacts = runner.ProposalFacts
	o.ladder.adviceSnap = runner.LastSnapshot
	o.ladder.adviceSockets = func(id uint32) int { ex, _ := be.Reader.ItemExtra(id); return ex.Sockets }
	o.ladder.riskFacts = runner.RiskFacts
	o.ladder.readiness = wireReadiness(runner, db)
	o.ladder.danger = wireDanger(db)
	o.ladder.heroStats = heroStats(runner)
	o.ladder.explored = runner.Explored
	o.ladder.farmReset = runner.FarmResetShare
	if db != nil {
		o.ladder.monsters = db
	}
	o.ladder.awayMin, o.ladder.repeatCooldownMin, o.ladder.quietAfter = tune.Ladder.AwayMin, tune.Ladder.RepeatCooldownMin, tune.Ladder.QuietAfter
	o.ladder.idleSafe = runner.IdleSafe
	lrig, err := startLadder(ctx, o.ladder, o.token, ldir, runner.EnableLadderWith, m, runner.Status, hereFunc(runner), runner.OrderGuardWhy)
	if err != nil {
		return err
	}
	defer lrig.StopRec()
	if o.ladder.scriptedTaps != "" {
		var desk tapDesk
		if o.ladder.quests != nil {
			desk = o.ladder.quests
		}
		if err := installScriptedTaps(be.Clock, desk, o.ladder.scriptedTaps, log); err != nil {
			return err
		}
	}
	useFun(lrig, runner, runID())
	useGlance(lrig, runner, db, cfg.LevelerBuild, ref)
	useFightFeed(lrig, feedFighter, ldir, log)
	useSenses(lrig, be.Env, feedFighter, log)
	useSensesCoverage(lrig, be.Env, nv)
	chainSurvFight(feedFighter)
	useSensesHistory(ctx, lrig, be.Env, feedFighter, m, runner.Status, runner.LootWalking, nv)
	logLadder(log, o.ladder, lrig, ldir)
	if err := enqueueGoals(m, o.goalSpec); err != nil {
		return err
	}
	if o.goalSpec != "" {
		log.Info("goals enqueued")
	}
	if o.goalSpec != "" || o.autostart || cfg.Autostart {
		m.Start()
	}
	if o.runFor > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, o.runFor)
		defer cancel()
	}

	if be.Clock.Lockstep() {
		go logPace(ctx, be.Clock, log)
	}
	if h := soakHours(); h > 0 && be.Clock.Lockstep() {
		var cancel context.CancelFunc
		ctx, cancel = context.WithCancel(ctx)
		defer cancel()
		// Tick based: the stop fires on the stepping goroutine, not on a wall-second ticker (card pgclock, B3).
		be.Clock.StopAfter(h, func() {
			log.Info("virtual run length reached", "virtual", h)
			cancel()
		})
	}

	var ready atomic.Bool
	ready.Store(true)
	inst := &server.Instance{
		ID: instanceID(o), Manager: m, Bus: bus, Hub: disp.hub,
		Health: func() (any, bool) {
			rep := runner.Health()
			return rep, be.Proc.Alive(context.Background()) && rep.Fatal == "" && rep.Status != string(goals.RunnerError)
		},
		Ready:  ready.Load,
		Deaths: func() any { return runner.DeathReport() },
		State: func() any {
			return map[string]any{"state": runner.State(), "status": runner.Status(), "backend": "d2d",
				"panics": runner.Health().Panics, "goPanics": goPanics.Load(), "lockstep": be.Clock.Lockstep()}
		},
		Mounts: map[string]http.Handler{"knobs": api.KnobsHandler(tuner), "upgrades": api.UpgradesHandler(tuner), "merc": mercMount()},
	}
	reg := newRegistry()
	reg.RegisterProcs(map[string]func() int{"game": be.Proc.PID, "bot": os.Getpid})

	runCtx, stopRunner := context.WithCancel(context.Background())
	defer stopRunner()
	runnerDone := make(chan error, 1)
	if lim := watchdogLimit(); lim > 0 {
		go goSafe(runCtx, log, "watchdog", func() { newWatchdog(log, runner.LastStep, lim).run(runCtx) })
	}
	if o.managed {
		startSaveGuard(runCtx, filepath.Join(ip.Dir(), "d2d"), ip.State(), charName, runner.LastSnapshot, log)
	}
	runnerFinished := make(chan struct{})
	go func() {
		var err error
		if !goSafe(runCtx, log, "runner", func() { err = runner.Run(runCtx) }) {
			err = &exitError{exitStorm, errors.New("runner goroutine panicked too often")}
		}
		runnerDone <- err
		close(runnerFinished)
	}()
	mgrCtx, stopMgr := context.WithCancel(context.Background())
	defer stopMgr()
	gaveUp := make(chan string, 4)
	go func() {
		if !goSafe(mgrCtx, log, "manager", func() { m.Run(mgrCtx) }) {
			gaveUp <- "manager"
		}
	}()
	go goSafe(mgrCtx, log, "log-events", func() { logEvents(mgrCtx, log, m) })
	go goSafe(mgrCtx, log, "bus-bridge", func() { busBridge(mgrCtx, m, bus) })
	go goSafe(mgrCtx, log, "display", func() { disp.feed(mgrCtx, m, bus) })

	apiCtx, stopAPI := context.WithCancel(context.Background())
	apiDone := make(chan error, 1)
	go func() {
		var err error
		if v, st := runRecovered(func() { err = serve(apiCtx, log, o, inst, reg, "d2bot "+version) }); v != nil {
			log.Error("api server panic", "panic", fmt.Sprint(v), "stack", string(st))
			err = fmt.Errorf("panic: %v", v)
		}
		apiDone <- err
	}()

	var result error
	select {
	case <-ctx.Done():
		log.Info("shutting down: finishing in town")
	case err := <-runnerDone:
		result = haltError(err)
	case name := <-gaveUp:
		result = &exitError{exitStorm, fmt.Errorf("goroutine %s gave up after repeated panics", name)}
	case err := <-apiDone:
		result = fmt.Errorf("api server: %w", err)
	}
	sd := shutdownSeq{
		stopBot:    func() { m.Stop() },
		settled:    runner.Settled,
		settleWait: settleWait(bot.SignalSettleWait),
		summary:    func() { logSummary(log, m, runner) },
		stopRunner: stopRunner,
		runnerDone: func() { waitClosed(runnerFinished, bot.RunnerDoneWait) },
		quiesce:    func() { waitClosed(runnerFinished, bot.RunnerQuiesce) },
		closeBot:   func() { stopMgr(); runner.Close(); m.Close(); stopAPI() },
		apiDone:    func() { waitDone(apiDone, bot.APIDoneWait) },
	}
	if o.managed { // we own this d2d: Save and Exit (the process ends with it)
		sd.leave = func() {
			lctx, lcancel := context.WithTimeout(context.Background(), bot.LeaveTimeout)
			defer lcancel()
			log.Info("stopping d2d (save and quit)")
			if err := cy.LeaveGame(lctx); err != nil {
				log.Warn("save and quit failed", "err", err)
				_ = be.Proc.Stop()
			}
		}
	}
	sd.run()
	return result
}

// questmemFor is the memory backend's quest source (unchanged behaviour of newTaskDeps).
func questmemFor(r *d2.Reader) memQuests { return questmem.New(r) }

// soakHours is the virtual run length cmd/d2dsoak asks for in -clock bot mode ($D2DSOAK_HOURS), 0 when unset.
func soakHours() time.Duration {
	f, err := strconv.ParseFloat(os.Getenv("D2DSOAK_HOURS"), 64)
	if err != nil || f <= 0 {
		return 0
	}
	return time.Duration(f * float64(time.Hour))
}

// d2dGoalsOptions is the goal manager's options on the d2d path. The manager runs on the env clock (virtual under lockstep,
// the wall clock on a free-running d2d), like every other timer of the bot: a wall-clocked manager credited time and ended
// time-boxed goals by machine load, so two same-seed runs diverged (card pgclock, docs/d2d-determinism.md section 2 row 3).
func d2dGoalsOptions(r goals.Runner, path string, chain *goals.Chain, clk env.Clock, logf func(string, ...any)) goals.Options {
	return goals.Options{Runner: r, Path: path, Clock: clk.Now, Chain: chain, Logf: logf}
}

// stopAtVirtual cancels the run once (a free-running clock; lockstep uses LateClock.StopAfter) the env clock (virtual under lockstep) has advanced by d. --run-for stays wall
// clock; this is the soak runner's hour count, which only means something in game time.
func stopAtVirtual(ctx context.Context, cancel context.CancelFunc, clk env.Clock, d time.Duration, log *slog.Logger) {
	t0 := clk.Now()
	tk := time.NewTicker(time.Second)
	defer tk.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tk.C:
			if clk.Now().Sub(t0) >= d {
				log.Info("virtual run length reached", "virtual", d)
				cancel()
				return
			}
		}
	}
}

// logPace writes the virtual-to-wall ratio once a wall minute: the loaded box runs lockstep far slower than real time
// and every virtual-time knob (minute line, 240 s no-progress, soak hours) is in the slow unit.
func logPace(ctx context.Context, c *d2denv.LateClock, log *slog.Logger) {
	w0 := time.Now()
	tk := time.NewTicker(time.Minute)
	defer tk.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tk.C:
			steps, ticks, v, ok := c.Pace()
			if !ok {
				return
			}
			wall := time.Since(w0)
			log.Info("pace", "wall", wall.Round(time.Second), "virtual", v.Round(time.Second), "ratio", float64(v)/float64(wall), "steps", steps, "ticks", ticks)
		}
	}
}
