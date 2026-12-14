package bot

import (
	"fmt"
	"log/slog"
	"sync"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/plandata"
)

// ApplyFarmBand gives every class that has no active level plan v3 steps in a difficulty the steps of the level banded
// schedule (plandata/farmband.json, knob leveler.farmSchedule) for Act 1 and keeps the shipped rows of Act 2 and later. A class with v3 steps keeps them. A band that needs a flag
// the picker cannot see (summoner_done) is left out; a gated band is kept in Plan.Gated and joins the steps at pick time (stepsOpt) when PickOptions.Hero meets it, and so is a lowGold band; both stay in the table for its own reader.
func (p *Plan) ApplyFarmBand() error {
	fb, err := plandata.LoadFarmBand()
	if err != nil {
		return err
	}
	p.knownClasses = map[string]bool{}
	for _, c := range fb.Classes() {
		p.knownClasses[c] = true
	}
	for diff, fams := range fb.Difficulties {
		if p.ClassSteps[diff] == nil {
			p.ClassSteps[diff] = map[string][]Step{}
		}
		for fam := range fams {
			for _, class := range fb.Families[fam] {
				if _, active := p.ClassSteps[diff][class]; active {
					continue
				}
				bands, err := fb.Bands(diff, class)
				if err != nil {
					return err
				}
				var steps []Step
				keep := map[int]bool{}
				for _, a := range fb.KeepShipped.Areas {
					keep[a] = true
				}
				for _, b := range bands {
					if b.LowGold || len(b.Needs) > 0 {
						continue
					}
					for _, a := range b.Areas {
						if b.Gates != nil {
							if p.Gated == nil {
								p.Gated = map[string]map[string][]gatedStep{}
							}
							if p.Gated[diff] == nil {
								p.Gated[diff] = map[string][]gatedStep{}
							}
							p.Gated[diff][class] = append(p.Gated[diff][class], gatedStep{ID: b.ID, Gates: *b.Gates, Fallback: b.Fallback,
								Step: Step{Area: a, Name: p.Areas[a].Name, EnterLvl: b.MinLevel, LeaveLvl: b.MaxLevel,
									KitLvl: b.KitLevel, Farm: true, Purpose: fmt.Sprintf("farm band %s: %s", b.ID, b.Why)}})
							continue
						}
						steps = append(steps, Step{Area: a, Name: p.Areas[a].Name, EnterLvl: b.MinLevel, LeaveLvl: b.MaxLevel,
							KitLvl: b.KitLevel, Farm: true, Purpose: fmt.Sprintf("farm band %s: %s", b.ID, b.Why)})
					}
				}
				// A difficulty whose bands are all gated (Nightmare) adds only the gated steps at pick time: the shipped
				// rows stay as they are, so an unmet gate falls back to them instead of dropping their Act 1.
				if len(steps) == 0 {
					continue
				}
				// Act 1 comes from the bands; the shipped rows of Act 2 and later (and the kept areas) follow unchanged.
				for _, s := range p.Steps[diff] {
					if p.Areas[s.Area].Act > 1 || keep[s.Area] {
						steps = append(steps, s)
					}
				}
				p.ClassSteps[diff][class] = steps
			}
		}
	}
	return nil
}

// gatedStep is a farm band step with the hero stats it needs.
type gatedStep struct {
	Step
	ID       string
	Gates    plandata.Gates
	Fallback bool
}

var warnedGate sync.Map // band id -> struct{}: the missing-reading line is logged once per band

// stepsOpt is stepsFor plus the gated bands of the class whose gates o.Hero meets. A plain gated band goes after the
// last step that enters at or below its level (a later row wins in Pick). A fallback band goes before the first step
// whose window holds its first level, so Pick takes it only when every such step is excluded; with no such step it is
// dropped (and logged once), never appended, because a last row would beat every other. Without a reading
// (o.Hero nil) the gated bands stay out, so the pick falls back to the previous band, and one line names each gate.
func (p *Plan) stepsOpt(diff string, o PickOptions) []Step {
	base := p.stepsFor(diff, o.Class)
	for _, s := range base {
		if s.Gate != nil {
			base = p.openSteps(base, o)
			break
		}
	}
	gs := p.Gated[diff][o.Class]
	if len(gs) == 0 {
		return base
	}
	out := append([]Step(nil), base...)
	for _, g := range gs {
		if o.Hero == nil {
			if _, seen := warnedGate.LoadOrStore(g.ID, struct{}{}); !seen {
				slog.Warn("farm band gate: no hero stats, band skipped", "band", g.ID, "gates", fmt.Sprintf("%+v", g.Gates))
			}
			continue
		}
		if !g.Gates.Met(o.Hero) {
			continue
		}
		at := len(out)
		found := false
		for i, s := range out {
			if (g.Fallback && s.EnterLvl <= g.EnterLvl && g.EnterLvl <= s.LeaveLvl) || (!g.Fallback && s.EnterLvl > g.EnterLvl) {
				at, found = i, true
				break
			}
		}
		if g.Fallback && !found {
			if _, seen := warnedGate.LoadOrStore("nocover:"+g.ID, struct{}{}); !seen {
				slog.Warn("farm band fallback: no step covers its first level, band dropped", "band", g.ID, "level", g.EnterLvl)
			}
			continue
		}
		out = append(out[:at], append([]Step{g.Step}, out[at:]...)...)
	}
	return out
}

// farmHero is the stat reading for PickOptions.Hero from the snapshot the bot already reads (Player.Resist, MaxLife);
// nil while the player or the life reading is missing.
func farmHero(s *d2.Snapshot) *plandata.HeroStats {
	if s == nil || s.Player == nil || s.Player.MaxLife <= 0 {
		return nil
	}
	p := s.Player
	return &plandata.HeroStats{Fire: p.Resist.Fire, Cold: p.Resist.Cold, Lightning: p.Resist.Lightning, Poison: p.Resist.Poison, MaxLife: p.MaxLife}
}

// openSteps drops the rows whose Gate the hero does not meet (a copy; the plan's slice is shared).
func (p *Plan) openSteps(steps []Step, o PickOptions) []Step {
	out := make([]Step, 0, len(steps))
	for _, s := range steps {
		ok := s.Gate.met(o.Hero, o.Gate)
		if s.Gate != nil {
			logFarmGate(s.Area, ok, s.Gate.describe(o.Hero, o.Gate))
		}
		if ok {
			out = append(out, s)
		}
	}
	return out
}

var (
	lastFarmGate    sync.Map // area -> last line, so the picker's repeated calls report a change only
	farmGateMu      sync.Mutex
	pendingFarmGate []string // lines the Runner writes to its own log next to "farm picker" (drainFarmGate)
)

// logFarmGate queues "farm gate: area=<n> open=<bool> parts=<...>" when the answer for the area changed. The plan has no
// logger of its own: the Runner drains the queue into the bot log (the Proving Ground rows read that log).
func logFarmGate(area int, open bool, parts string) {
	line := fmt.Sprintf("farm gate: area=%d open=%v parts=%s", area, open, parts)
	if prev, ok := lastFarmGate.Load(area); ok && prev == line {
		return
	}
	lastFarmGate.Store(area, line)
	farmGateMu.Lock()
	if len(pendingFarmGate) < 32 {
		pendingFarmGate = append(pendingFarmGate, line)
	}
	farmGateMu.Unlock()
}

func drainFarmGate() []string {
	farmGateMu.Lock()
	defer farmGateMu.Unlock()
	out := pendingFarmGate
	pendingFarmGate = nil
	return out
}
