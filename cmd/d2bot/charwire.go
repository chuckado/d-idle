package main

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/charsel"
	"d2lod-bot/internal/enginesave"
	"d2lod-bot/internal/paths"
	"d2lod-bot/internal/points"
	"d2lod-bot/internal/watch"
)

// The Characters desk (docs/charselect.md): list, create, switch, delete and restore for the Character Select page. The
// d2d backend has no verb for any of them; the list, delete and restore are file operations on the save folder, create
// and switch end the bot with exitSwitch and the SUPERVISOR starts the next one with another --char (supervise.go).

// exitSwitch is the exit code of a deliberate character switch: the supervisor restarts at once with the intent's
// character and does not count it as a crash.
//
// Not 6: that is exitStartup (d2d died before it answered); a shared code made a switch count as a startup failure.
const exitSwitch = 7

// switchDelay lets the HTTP reply leave before the process exits (as hardResetDelay).
const switchDelay = 750 * time.Millisecond

// charactersDesk builds the d2d backend's desk. saveDir is the folder of the hero saves (saveFolder over d2dSaveRoots); a nil
// saveDir finds nothing. leave is the d2d's Save
// and Exit WITHOUT re-entering (Cycler.LeaveGame would restart the old character). A nil leave switches off create and
// switch (the list, delete and restore still work).
func charactersDesk(ip paths.Instance, active func() string, saveDir func() string, r *bot.Runner, leave func(context.Context) error) watch.CharactersDesk {
	if saveDir == nil {
		saveDir = func() string { return "" }
	}
	m := &charsel.Manager{
		Store:      &charsel.Store{ArchiveDir: filepath.Join(ip.Dir(), "characters-archive"), StateRoot: filepath.Join(ip.Dir(), "characters")},
		Inst:       ip.Dir(),
		Active:     active,
		Measured:   os.Getenv("D2BOT_RUN") != "",
		Supervised: os.Getenv(superviseMarker) != "" && !underFleet(),
		Leave:      leave,
		Preflight:  func(from, to string) error { return charsel.CheckSwap(ip.Dir(), from, to) },
		Exit:       os.Exit,
		ExitCode:   exitSwitch,
		ExitDelay:  switchDelay,
		SaveDir:    saveDir,
		// a new hero chosen with a plan starts locked to it: the same state as POST /api/hero/build after the start
		RecordPlan: func(hero, table string) error {
			_, err := points.NewStore(questStoreDir(ip.State()), hero).LockBuild(table, 1, time.Now())
			return err
		},
	}
	if r != nil {
		m.Begin = func() { r.BeginHardReset() } // the runner must not rejoin the old character while we leave
	}
	return m
}

// saveFolder finds the folder that holds the .d2s files of the d2d under roots: the one with the active character's
// file, else the one with the most. It looks at most five levels down (enginesave.Walk) and re-reads at most every
// 10 s. roots come from d2dSaveRoots (every folder d2d keeps saves in, per system and layout); the saved exp reader
// searches the same list.
func saveFolder(roots []string, active func() string) func() string {
	var (
		mu   sync.Mutex
		dir  string
		last time.Time
	)
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		if dir != "" {
			if _, err := os.Stat(dir); err == nil && time.Since(last) < 10*time.Second {
				return dir
			}
		}
		last = time.Now()
		best, bestN, bestActive := "", 0, false
		for _, root := range roots {
			count := map[string]int{}
			hasActive := map[string]bool{}
			a := active()
			enginesave.Walk(root, func(dd, file string) bool {
				count[dd]++
				if n := file[:len(file)-len(".d2s")]; a != "" && strings.EqualFold(n, a) {
					hasActive[dd] = true
				}
				return true
			})
			for dd, n := range count {
				if (hasActive[dd] && !bestActive) || (hasActive[dd] == bestActive && n > bestN) {
					best, bestN, bestActive = dd, n, hasActive[dd]
				}
			}
		}
		dir = best
		return dir
	}
}

// switcher is the supervisor's side of a switch: it owns the argument list the children start with.
type switcher struct {
	o       options
	log     *slog.Logger
	cur     []string
	created string // a character the last switch created: its next start loads the save once it exists
	fresh   bool   // the next child starts a character without parked state: it gets --goals again
}

// args is the command line of attempt: childArgs of the current arguments, with the goals of a character that has
// none yet (a created one) and, for a created character that has been saved since, a load instead of a create.
func (w *switcher) args(attempt int, left time.Duration) []string {
	if w.created != "" && w.saved(w.created) {
		w.cur = setArg(w.cur, "--d2d-class", "-1")
		w.created = ""
	}
	a := childArgs(w.cur, attempt > 0, left, w.o.goalSpec != "")
	if w.fresh && attempt > 0 && w.o.goalSpec != "" {
		a = append(a, "--goals", w.o.goalSpec)
	}
	w.fresh = false
	return a
}

func (w *switcher) instDir() (string, bool) {
	l := w.o.layout
	if l.Root == "" {
		l = paths.Layout{Root: w.o.data}
	}
	ip, err := l.Instance(w.o.instance)
	return ip.Dir(), err == nil
}

// roots are the save roots of the d2d the child runs (d2dSaveRoots): the same list as the Characters desk.
func (w *switcher) roots(dir string) []string {
	return d2dSaveRootsHere(dir, dataRootOf(w.o))
}

func (w *switcher) saved(name string) bool {
	dir, ok := w.instDir()
	if !ok {
		return false
	}
	d := saveFolder(w.roots(dir), func() string { return name })()
	if d == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(d, name+".d2s"))
	return err == nil
}

// apply reads the intent the bot left, swaps the per-character state and points the arguments at the new character. It
// reports false (restart with the old arguments, state untouched) when there is no intent or the swap fails.
func (w *switcher) apply() bool {
	dir, ok := w.instDir()
	if !ok {
		return false
	}
	in, ok := charsel.ReadIntent(dir)
	if !ok {
		w.log.Error("supervise: exit code for a switch but no intent; restarting the old character")
		return false
	}
	defer charsel.ClearIntent(dir)
	_, noGoals := os.Stat(filepath.Join(dir, "characters", in.To, "goals.json"))
	// Transactional order: the per-character files move first, the active-char file is written LAST. A failure at any
	// step puts the files back and leaves active-char on the old hero, so a half switch never names a hero whose state
	// is not live (a container restart reads active-char, entrypoint.sh).
	if err := charsel.SwapState(dir, in.From, in.To); err != nil {
		w.log.Error("supervise: character switch failed, staying on the old character", "from", in.From, "to", in.To, "err", err)
		return false
	}
	_ = charsel.WriteOwner(dir, in.To) // before active-char: a crash between the two is healed from the owner (charsel.Heal)
	if err := charsel.WriteActive(dir, in.To); err != nil {
		_ = charsel.SwapState(dir, in.To, in.From)
		_ = charsel.WriteOwner(dir, in.From)
		w.log.Error("supervise: cannot record the active character, staying on the old one", "to", in.To, "err", err)
		return false
	}
	w.cur = setArg(setArg(w.cur, "--char", in.To), "--d2d-class", strconv.Itoa(in.ClassIndex))
	w.created, w.fresh = "", noGoals != nil
	if in.Create {
		w.created = in.To
	}
	w.log.Info("supervise: switching character", "from", in.From, "to", in.To, "create", in.Create)
	return true
}

// setArg sets a flag's value in an argument list, replacing `--name v` and `--name=v` and adding it when absent.
func setArg(args []string, name, val string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == name {
			i++
			continue
		}
		if strings.HasPrefix(a, name+"=") {
			continue
		}
		out = append(out, a)
	}
	return append(out, name, val)
}

// wireGameExeDesks gives the Game.exe backend (--attach, --managed) the Vault and Characters routes the d2d backend has,
// so the app's pages answer 200 instead of 404. The vault root is the d2d recorder's (<data>/vaults): without a recorded
// vault the page says exists:false. The Characters desk has no Leave: it lists, deletes and restores, create and switch
// answer 501 (the Game.exe backend cannot leave a game itself). The save folder is the instance's own (saveDirOf).
func wireGameExeDesks(l *ladderOptions, dataDir string, ip paths.Instance, name func() string, saveDir string, r *bot.Runner) {
	if dataDir != "" {
		l.vaultRoot = filepath.Join(dataDir, "vaults")
	}
	l.characters = charactersDesk(ip, name, func() string { return saveDir }, r, nil)
}
