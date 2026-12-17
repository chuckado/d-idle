package env

// ItemsTuning holds the item-rule switches (ADR 0024). Owner: the town and loot planners.
type ItemsTuning struct {
	// LadderRunewords: 1 tells the planner the engine accepts the ladder-only runewords (the Runes.txt "server" rows:
	// Spirit, Insight, ...). Default 1 since 2026-12-16 (owner go); d2dConfig adds --ladder-runewords from it. Gates,
	// soaks and fidelity runs that need vanilla set 0.
	LadderRunewords int
	// Advisor: 1 shows runeword and cube advice lines on the Return screen (roadmap R14). Advice only, no item is moved.
	Advisor int
}

func DefaultItemsTuning() ItemsTuning { return ItemsTuning{LadderRunewords: 1} }

func itemsKnobs() []Knob {
	return []Knob{
		{Key: "items.ladderRunewords", Label: "Ladder-only runewords", Unit: "bool", Default: 1, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1 (default since 2026-12-16, owner go): the planner may socket the ladder-only runewords (Spirit, Insight and the rest of the Runes.txt server rows) and the Return screen shows 'ladder runewords: on'. Set it only together with the fork flag --ladder-runewords (ADR 0024, d.idle mode); read at start. 0 (vanilla): they stay unavailable, as in a gate or fidelity run that sets it."},
		{Key: "items.advisor", Label: "Runeword and cube advice", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "[dark-launch] 1: the Return screen shows up to 3 advice lines from what you own (pack, stash, vault): 'you have the runes for Lore; socket base ...', a cube upgrade path, or the one rune you lack. Lines only: it never moves, sockets or cubes an item. Ladder-only runewords follow items.ladderRunewords. 0 (default): no advice section."},
	}
}
