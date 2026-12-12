package nav

import "time"

// Progress ladder (card progresswatch). A pure state machine: the caller
// feeds one Sample per tick and acts on the returned Action. Nothing here
// touches the game; thresholds are U (ours) until a lab run reaches a rung.

// WatchConfig holds the ladder thresholds and the exemptions as data.
type WatchConfig struct {
	StuckAfter     time.Duration // no movement on a path: blacklist its last tile
	NoPathStep     time.Duration // no path at all: one random step
	CursorDrop     time.Duration // item on the cursor this long: drop it
	Restart        time.Duration // no progress this long: restart the run
	FightAfter     time.Duration // attacks 0, life falling, hostiles adjacent this long: fight in place
	MinAdjacent    int           // hostiles adjacent that count as wedged
	ExemptActivity []string      // last actions that never count as stalled
}

// DefaultWatchConfig is the ladder as shipped. Exemptions mirror Koolo's
// supervisor (S, prior art section 3.2): waiting on a shop, a trade, the
// stash or a town portal cast is progress even without movement.
func DefaultWatchConfig() WatchConfig {
	return WatchConfig{
		StuckAfter:     4 * time.Second,
		NoPathStep:     3 * time.Second,
		CursorDrop:     90 * time.Second,
		Restart:        3 * time.Minute,
		FightAfter:     5 * time.Second,
		MinAdjacent:    3,
		ExemptActivity: []string{"shop", "stash", "trade", "portal", "chat", "loading"},
	}
}

// Sample is one tick of evidence.
type Sample struct {
	Now         time.Time
	Moved       bool   // position changed since the last sample
	HasPath     bool   // the navigator holds a path
	PathEnd     [2]int // last tile of that path
	Attacks     int    // attacks issued since the last sample
	LifeFalling bool
	Adjacent    int // hostiles adjacent
	CursorItem  bool
	InFight     bool   // already inside a fight routine
	Activity    string // last bot action
}

// Action is what the caller must do.
type Action int

const (
	ActNone Action = iota
	ActBlacklistTile
	ActRandomStep
	ActDropCursor
	ActFightInPlace
	ActRestart
)

var actionNames = [...]string{"none", "blacklist-tile", "random-step", "drop-cursor", "fight-in-place", "restart"}

func (a Action) String() string { return actionNames[a] }

// Watch tracks the ladder. Zero value is not usable; use NewWatch.
type Watch struct {
	cfg       WatchConfig
	lastMove  time.Time
	cursorAt  time.Time
	wedgedAt  time.Time
	stepFired bool
	blacklist map[[2]int]bool
}

func NewWatch(cfg WatchConfig) *Watch {
	return &Watch{cfg: cfg, blacklist: map[[2]int]bool{}}
}

// Blacklisted reports whether a tile was blacklisted by the ladder.
func (w *Watch) Blacklisted(t [2]int) bool { return w.blacklist[t] }

func (w *Watch) exempt(a string) bool {
	for _, e := range w.cfg.ExemptActivity {
		if e == a {
			return true
		}
	}
	return false
}

// Step consumes one sample and returns the highest-priority action due.
// The fight rule never nests: while Sample.InFight is set it returns
// nothing for the fight rung, so a fight is at most one level deep.
func (w *Watch) Step(s Sample) Action {
	if w.lastMove.IsZero() || s.Moved || w.exempt(s.Activity) {
		w.lastMove = s.Now
		w.stepFired = false
	}
	if s.CursorItem {
		if w.cursorAt.IsZero() {
			w.cursorAt = s.Now
		}
	} else {
		w.cursorAt = time.Time{}
	}

	wedged := s.Attacks == 0 && s.LifeFalling && s.Adjacent >= w.cfg.MinAdjacent
	if wedged {
		if w.wedgedAt.IsZero() {
			w.wedgedAt = s.Now
		}
	} else {
		w.wedgedAt = time.Time{}
	}

	idle := s.Now.Sub(w.lastMove)
	switch {
	case idle >= w.cfg.Restart:
		return ActRestart
	case !s.InFight && wedged && s.Now.Sub(w.wedgedAt) >= w.cfg.FightAfter:
		w.wedgedAt = s.Now // re-arm so the order is not repeated every tick
		return ActFightInPlace
	case s.CursorItem && s.Now.Sub(w.cursorAt) >= w.cfg.CursorDrop:
		w.cursorAt = s.Now
		return ActDropCursor
	case s.InFight || w.exempt(s.Activity):
		return ActNone
	case !s.HasPath && idle >= w.cfg.NoPathStep && !w.stepFired:
		w.stepFired = true
		return ActRandomStep
	case s.HasPath && idle >= w.cfg.StuckAfter && !w.blacklist[s.PathEnd]:
		w.blacklist[s.PathEnd] = true
		return ActBlacklistTile
	}
	return ActNone
}
