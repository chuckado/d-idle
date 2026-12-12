package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"d2lod-bot/internal/scenario"
	"d2lod-bot/internal/splits"
	"d2lod-bot/internal/splits/snap"
)

// Automatic split capture (docs/splits.md, card splitrestore). The bot cannot know the cold dir, so the runner tails the
// bot log: when a `split` line says saved=true (d2d wrote the character file at the quest flip, lag 0) it copies the
// instance's save folder into the snapshot root. Env knobs of the runner (lab only):
//
//	D2SCEN_SPLIT_CAPTURE=0        off (default on)
//	D2SCEN_SNAP_ROOT=DIR          snapshot root; default $D2_COLD_DIR/splits when that dir exists, else $PG_SNAP_FALLBACK
//	                              or ~/d2d-lab/splits-cold (the cold dir is not always mounted on the worker host)
//	D2SCEN_STOP_AFTER_SPLIT=ID    stop the bot (its own SIGTERM save and quit) after this split is captured; the run then
//	                              writes a BLOCKED "stopped by request" result with the virtual minutes it played
const (
	envSplitCapture = "D2SCEN_SPLIT_CAPTURE"
	envSnapRoot     = "D2SCEN_SNAP_ROOT"
	envStopSplit    = "D2SCEN_STOP_AFTER_SPLIT"
)

// snapRoot picks the snapshot root and says why.
func snapRoot() (root, why string) {
	if d := os.Getenv(envSnapRoot); d != "" {
		return d, envSnapRoot
	}
	if c := os.Getenv("D2_COLD_DIR"); c != "" {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			return filepath.Join(c, "splits"), "cold dir"
		}
	}
	if f := os.Getenv("PG_SNAP_FALLBACK"); f != "" {
		return f, "fallback (cold dir not mounted)"
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "d2d-lab", "splits-cold"), "fallback (cold dir not mounted)"
}

// splitWatch tails one bot log.
type splitWatch struct {
	trace, saveDir, root string
	meta                 snap.Meta // run, class, hero, label, seed, commit, fork, resumed
	stopAfter            string
	stop                 func()
	log                  io.Writer

	mu       sync.Mutex
	off      int64
	partial  []byte
	Captured []string // keys
	Stopped  string   // split id that stopped the bot
	done     chan struct{}
	quit     chan struct{}
}

func newSplitWatch(trace, saveDir, root string, m snap.Meta, stopAfter string, stop func(), log io.Writer) *splitWatch {
	return &splitWatch{trace: trace, saveDir: saveDir, root: root, meta: m, stopAfter: stopAfter, stop: stop, log: log,
		done: make(chan struct{}), quit: make(chan struct{})}
}

// Start runs the tail loop until Finish.
func (w *splitWatch) Start() {
	go func() {
		defer close(w.done)
		t := time.NewTicker(300 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-w.quit:
				return
			case <-t.C:
				w.Poll()
			}
		}
	}()
}

// Finish stops the loop and reads what the log gained since the last poll.
func (w *splitWatch) Finish() {
	close(w.quit)
	<-w.done
	w.Poll()
}

// Poll reads new complete lines and handles the split lines.
func (w *splitWatch) Poll() {
	w.mu.Lock()
	defer w.mu.Unlock()
	f, err := os.Open(w.trace)
	if err != nil {
		return
	}
	defer f.Close()
	if _, err := f.Seek(w.off, io.SeekStart); err != nil {
		return
	}
	b, _ := io.ReadAll(f)
	w.off += int64(len(b))
	b = append(w.partial, b...)
	w.partial = nil
	for len(b) > 0 {
		i := bytes.IndexByte(b, '\n')
		if i < 0 {
			w.partial = append([]byte(nil), b...)
			return
		}
		w.line(b[:i])
		b = b[i+1:]
	}
}

type splitLine struct {
	ID    string `json:"id"`
	Diff  int    `json:"diff"`
	Pre   bool   `json:"pre"`
	Saved bool   `json:"saved"`
	Min   int    `json:"min"`
	Clvl  int    `json:"clvl"`
}

func (w *splitWatch) line(l []byte) {
	if !bytes.Contains(l, []byte(`"msg":"split"`)) {
		return
	}
	var s splitLine
	if json.Unmarshal(l, &s) != nil || s.ID == "" || s.Pre {
		return
	}
	if s.Saved {
		m := w.meta
		m.Split = s.ID
		if s.Diff > 0 {
			m.Split = fmt.Sprintf("%s-d%d", s.ID, s.Diff)
		}
		m.Clvl, m.GameMin, m.LagMin = s.Clvl, s.Min, 0
		man, err := snap.Capture(w.saveDir, w.root, m, time.Now())
		if err != nil {
			fmt.Fprintf(w.log, "d2scenario: split capture %s: %v\n", m.Split, err)
		} else {
			fmt.Fprintf(w.log, "d2scenario: split capture %s: %d file(s) -> %s (clvl %d, game minute %d, label %s)\n", man.Key, len(man.Files), w.root, man.Clvl, man.GameMin, man.Label)
			w.Captured = append(w.Captured, man.Key)
		}
	} else {
		fmt.Fprintf(w.log, "d2scenario: split %s fired with saved=false: no snapshot (the files are the previous save)\n", s.ID)
	}
	if w.stopAfter != "" && s.ID == w.stopAfter && s.Diff == 0 && w.Stopped == "" {
		w.Stopped = s.ID
		w.stop()
	}
}

// runLabel is the label of the run for a snapshot: the setup tag after the staged hero's provenance is applied.
func runLabel(tags []string, staged scenario.StagedSave) string {
	tmp := scenario.Result{Tags: append([]string(nil), tags...)}
	if staged.Key != "" {
		scenario.ApplyStaged(&tmp, staged)
	}
	return splits.LabelOf(tmp.Tags)
}

// resumedFrom reads run/split of the corpus entry a staged run started from ("" for a hand-made corpus entry).
func resumedFrom(corpus, key string) string {
	m, err := snap.ReadManifest(corpus, key)
	if err != nil {
		return ""
	}
	return m.Run + "/" + m.Split
}

// splitStopResult is the BLOCKED result of a run that ended on purpose after a captured split (D2SCEN_STOP_AFTER_SPLIT).
// It carries the run's real `writes after start` (refused < 0: unknown, never 0) in state.writes_after_start, the same
// count a normal finish reads from the cheats ledger, so `d2splits promote` can judge the snapshot. The run is not
// judged; the reason and cause mark it as stopped after a split.
func splitStopResult(trace, split string, refused int, res scenario.Result) scenario.Result {
	lb, _ := os.ReadFile(trace)
	res.VirtualMin = lastVirtualMin(lb)
	res.Cause = scenario.CauseHarness
	res.State = &scenario.State{Version: scenario.StateVersion, Source: "none", WritesAfterStart: refused}
	return withVerdict(res, blocked("stopped by request after split %s (%s): not judged; writes after start: %s", split, envStopSplit, writesText(refused)))
}
