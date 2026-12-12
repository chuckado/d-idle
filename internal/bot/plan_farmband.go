package bot

import (
	"fmt"

	"d2lod-bot/internal/plandata"
)

// ApplyFarmBand gives every class that has no active level plan v3 steps in a difficulty the steps of the level banded
// schedule (plandata/farmband.json, knob leveler.farmSchedule) for Act 1 and keeps the shipped rows of Act 2 and later. A class with v3 steps keeps them. A band that needs a flag
// the picker cannot see (summoner_done) is left out, and so is a lowGold band; both stay in the table for its own reader.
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
						steps = append(steps, Step{Area: a, Name: p.Areas[a].Name, EnterLvl: b.MinLevel, LeaveLvl: b.MaxLevel,
							KitLvl: b.KitLevel, Farm: true, Purpose: fmt.Sprintf("farm band %s: %s", b.ID, b.Why)})
					}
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
