# earlyrules: clvl 1 to 12 small rules (card 2049)

> status: research, offline. Tags: V = read in code at the cited line on main (not a live log), U = unverified. No live log of an early game was read in this run; the "does it already happen" answer is from code only.

Source rules: Koolo sorceress leveling and `move.go` (prior art `docs/research/priorart/other-bots-and-tools-2026-12-05.md`, section 3.1 and 3.2, V there).

| # | Koolo rule | Ours today | State |
|---|---|---|---|
| 1 | mana under 15% and clvl under 15: primary attack for one round | `internal/resource/attack.go` AttackChoice: below `resource.economyManaPct` (40) it casts the cheapest affordable spell; plain attack only when no spell is affordable, and then (clvl under `resource.idleBasicClvl` 12) only if the belt holds no mana potion (V, attack.go idle-basic block). | PARTIAL: a hero with a mana potion waits or casts instead of swinging. |
| 2 | fire immune target and clvl under 12: primary attack | `internal/combat/resource.go` resSkills drops spells the target is immune to (V, line 46); the basic attack is offered only when the left skill is Attack, the pack is weak or the class is melee. Then the ladder frees a swing only under rule 1's conditions, else Wait or Retreat. | PARTIAL: an early caster can stand and wait next to a fire immune monster. U whether this occurs live (no log read). |
| 3 | no healing or no mana potion in belt and over 1000 gold: potion trip | `internal/bot/goal.go` (~line 581, V): trip when healing potions under the floor and gold at least `resource.potionTripMinGold` (30); `town.tripMinMPPotions` (1) covers mana (`internal/town/chores.go:102`, V). | EXISTS with a lower gold line; Koolo's 1000 is a different trade-off (U which is better). |

## Missing rules as profile fields

`internal/combat/classdata/earlyrules.json` holds four fields per class, default = today's behaviour (all rules off, gold line 30): `lowManaPrimaryPct`, `lowManaPrimaryBelowClvl`, `immunePrimaryBelowClvl`, `potionTripGoldMin`. Koolo's values are in the Sorceress comment only. Rule 3 needs no new field beyond the existing knob.

## Not done (outside this card's owns)

- Go reader and AttackChoice change: `internal/resource` and `internal/combat` are not owned here. The file is not read by anything yet.
- Test with two classes (Sorceress, Paladin): belongs with the reader. Planned from the prior art scenario: clvl 6 mana 10% picks the free attack; fire immune at clvl 10 picks the primary; clvl 20 neither.
- Validating rules 1 and 2 against an early game log: needs a soak log, not read.
