package d2dinput

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/saves"
)

// The difficulty box at character select (decomp76 Q8/Q9, docs/research/decomp76-baal-unlock-2026-12-10.md).
// V run (game.exe, 64 cases) for the Hell rule, V read (game.exe and d2d) for the ask: the box is shown when the
// save header's progression byte (low 5 bits) is >= BoxFrom, Hell is enabled only from HellFrom. Classic uses
// factor 4 instead of 5. Below BoxFrom Return enters Normal directly and no key may be sent.
var (
	BoxFrom      = map[bool]int{true: 5, false: 4}  // keyed by expansion
	HellFrom     = map[bool]int{true: 10, false: 8} // keyed by expansion
	Difficulties = []string{"normal", "nightmare", "hell"}
	// DifficultyKeys are d2d's box keys (S: d2d main.cpp, read; game.exe's hotkeys are U).
	DifficultyKeys = map[string]string{"normal": "r", "nightmare": "n", "hell": "h"}
	// BoxWait is how long the box gets to come up after Return before the pick key is sent.
	BoxWait = 2 * time.Second
)

// ValidDifficulty reports whether name is a difficulty the box can pick.
func ValidDifficulty(name string) bool { _, ok := DifficultyKeys[name]; return ok }

// BoxPlan is what the character select start has to do for one saved hero.
type BoxPlan struct {
	Shown bool   // the box comes up after Return
	Pick  string // difficulty to pick when Shown
}

// PlanBox decides from the save whether the box appears and what to pick. pick "" means the difficulty the hero
// last played (header bit 7 of 0xA8..0xAA), Normal when none is marked. An unreachable pick is an error, decided
// before any key is sent.
func PlanBox(p saves.Progress, pick string) (BoxPlan, error) {
	if pick != "" && !ValidDifficulty(pick) {
		return BoxPlan{}, fmt.Errorf("%w: difficulty %q", input.ErrUnsupported, pick)
	}
	prog := int(p.Progression & 0x1f)
	shown := prog >= BoxFrom[p.Expansion]
	if pick == "" {
		pick = "normal"
		for d, name := range Difficulties {
			if p.Difficulty[d].LastPlayed {
				pick = name
			}
		}
	}
	if !shown {
		if pick != "normal" {
			return BoxPlan{}, fmt.Errorf("%w: %s needs progression %d (have %d)", input.ErrUnsupported, pick, BoxFrom[p.Expansion], prog)
		}
		return BoxPlan{}, nil
	}
	if pick == "hell" && prog < HellFrom[p.Expansion] {
		return BoxPlan{}, fmt.Errorf("%w: hell needs progression %d (have %d)", input.ErrUnsupported, HellFrom[p.Expansion], prog)
	}
	return BoxPlan{Shown: true, Pick: pick}, nil
}

// BoxClient is the part of d2dctl.Client LoadSaved uses.
type BoxClient interface {
	Key(ctx context.Context, name string) error
	State(ctx context.Context) (d2dctl.State, *d2dctl.Reply, error)
}

// LoadSaved loads the saved hero at the character select screen: Return, then, only when the save's progression
// makes the game ask for a difficulty, the pick key. saveDir "" (or an unreadable save) keeps the old behaviour:
// Return alone. sleep nil waits on the real clock.
func LoadSaved(ctx context.Context, c BoxClient, saveDir, name, pick string, sleep func(context.Context, time.Duration)) error {
	var plan BoxPlan
	if saveDir != "" {
		if p, err := saves.ProgressFile(filepath.Join(saveDir, name+".d2s")); err == nil {
			if plan, err = PlanBox(p, pick); err != nil {
				return err
			}
		}
	}
	if err := c.Key(ctx, "Return"); err != nil {
		return err
	}
	if !plan.Shown {
		return nil
	}
	if sleep == nil {
		sleep = func(ctx context.Context, d time.Duration) {
			select {
			case <-ctx.Done():
			case <-time.After(d):
			}
		}
	}
	for waited := time.Duration(0); waited < BoxWait; waited += 250 * time.Millisecond {
		if st, _, err := c.State(ctx); err == nil && st.Screen == "ingame" {
			return nil // loaded without a box after all: send nothing
		}
		sleep(ctx, 250*time.Millisecond)
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	key, err := KeyName(DifficultyKeys[plan.Pick])
	if err != nil {
		return err
	}
	return c.Key(ctx, key)
}
