package watch

import (
	"strconv"
	"strings"
)

// The plain summary of the Fighting page (card uifighting, build pages redesign 2026-12-07, problem 9): a few sentences on how the hero
// fights, built from the list it plays now. Only what the view knows is said: the casts, the support skills, the way it gets around, the
// skills still to learn and where the list comes from. No lane names, no ids, no numbers a player cannot act on.

// withSummary fills v.Summary (the desk does not).
func withSummary(v LoadoutView) LoadoutView {
	v.Summary = loadoutSummary(v)
	return v
}

func loadoutSummary(v LoadoutView) []string {
	var cast, support, move, later []string
	add := func(l []string, n string) []string {
		for _, x := range l {
			if x == n {
				return l
			}
		}
		return append(l, n)
	}
	for _, r := range v.Slots {
		switch {
		case r.State == "not-learned":
			later = add(later, r.Skill)
		case r.State != "usable" && r.State != "":
		case r.Lane == "cast" && r.Skill != "Attack":
			cast = add(cast, r.Skill)
		case r.Lane == "aura":
			support = add(support, r.Skill)
		case r.Lane == "move":
			move = add(move, r.Skill)
		}
	}
	var out []string
	if len(cast) == 0 {
		out = append(out, "Fights with its plain attack.")
	} else {
		out = append(out, "Fights with "+joinWords(cast)+".")
	}
	if len(support) > 0 {
		out = append(out, "Auras: "+joinWords(support)+".")
	}
	if len(move) > 0 {
		out = append(out, "Moves with "+joinWords(move)+".")
	}
	if len(later) > 0 {
		out = append(out, "Not learned yet: "+joinWords(later)+".")
	}
	switch {
	case v.Ceiling != "":
		out = append(out, v.Ceiling)
	case v.Follow == "" || v.Origin == "own":
		out = append(out, "Your own list.")
	case v.Origin == "auto":
		out = append(out, "The list follows new skills.")
	default:
		out = append(out, "Ready-made list; Advanced makes it yours.")
	}
	if v.Survival != "" {
		out = append(out, v.Survival)
	}
	return append(out, mercLine(v.Merc), gearLine(v.Gear))
}

// joinWords is "A", "A and B", "A, B and C".
func joinWords(l []string) string {
	switch len(l) {
	case 0:
		return ""
	case 1:
		return l[0]
	}
	return strings.Join(l[:len(l)-1], ", ") + " and " + l[len(l)-1]
}

// mercLine and gearLine say what the desk read; a part it did not read is "not read yet", never filled in.
func mercLine(m *LoadoutMerc) string {
	if m == nil {
		return "Mercenary: not read yet."
	}
	if m.None {
		return "Mercenary: none hired."
	}
	var p []string
	if m.Name != "" {
		p = append(p, m.Name)
	}
	if m.Type != "" {
		p = append(p, m.Type)
	}
	if m.Level > 0 {
		p = append(p, "level "+strconv.Itoa(m.Level))
	}
	if m.Alive != nil {
		p = append(p, map[bool]string{true: "alive", false: "dead"}[*m.Alive])
	}
	if len(p) == 0 {
		return "Mercenary: not read yet."
	}
	return "Mercenary: " + strings.Join(p, ", ") + "."
}

func gearLine(g *LoadoutGear) string {
	var p []string
	if g != nil {
		if g.Weapon != "" {
			p = append(p, g.Weapon+" (weapon)")
		}
		if g.Armor != "" {
			p = append(p, g.Armor+" (armor)")
		}
		if g.Tier != "" {
			p = append(p, "gear tier "+g.Tier)
		}
	}
	if len(p) == 0 {
		return "Gear: not read yet."
	}
	return "Gear: " + strings.Join(p, ", ") + "."
}
