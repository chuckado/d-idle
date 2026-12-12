# Farm bands clvl 31-45 for Paladin and Sorceress (card past30b, held 0.1.9)

> status: HELD 0.1.9, hash-changing, stacked on agent/w-farmgates2. Data in `internal/plandata/farmband.json`; builds on `docs/research/farmband-past30-gap-2026-12-10.md` and `docs/research/clvl31-45-sme-answers-2026-12-10.md`. Tags: V read in code, S/U from the SME doc. Not verified live.

## Active rows (V: tests in internal/bot/plan_farmband_nm_test.go)

Sorceress and Paladin became one-class families (`sorceress`, `paladin`; Normal rows copied unchanged from `caster` and `martial`, which keep the other classes). Only they have a Nightmare section. Every row is gated and fail closed: an unmet or unread gate leaves the shipped Nightmare rows in force (a gated row joins the steps only while `PickOptions.Hero` meets it). The floors are the SME DISPLAYED numbers (Nightmare Act 1: fire/cold/lightning -10, poison -40; `gates.displayed`, negative allowed), life 10 x clvl (Sorceress) or 13 x clvl (Paladin) at the row's first level.

| id | areas | clvl | resist floor (fire/cold/lightning) | life |
|---|---|---|---|---|
| nm_marsh_wood | Black Marsh, Dark Wood | 38-41 | 30 | 380 / 494 |
| nm_tamoe_cave | Tamoe Highland, Cave 2 | 40-44 | 30 | 400 / 520 |

Effective window is clvl 38-43: the shipped ungated Ancient Tunnels row enters at 44 and is later in order. Poison is gated at the displayed -40 (no poison gear). Basis: on d2d `Player.Resist` is the DISPLAYED value (V-d2d, player-resist-raw-vs-displayed-2026-12-11.md), so the floors compare in the right unit there; on the memory backend the reader gives raw and a displayed floor is too lenient by the penalty (open, that doc's recommendation 2).

## Disabled (docs only)

| Row | Why not data |
|---|---|
| Normal Act 4/5 31-40 | equals the shipped Normal progression rows within a level; a band would be shadowed (gap doc, point 1). Nothing to gate: SME Normal gate is life only. |
| Nightmare Act 2 from 43 (Far Oasis, Lost City; displayed 0, poison -20) | built and tested, then removed: the shipped ungated rows Ancient Tunnels (44) and Arcane (45) come later in order and win at every level the row would hold, so it would only displace them at clvl 43 or prefer a weaker area. Needs the shipped Nightmare rows gated first. |
| Nightmare Act 3 from 45 (displayed +20, poison 0) | beyond the 31-45 band and the SME wants a belt gate too (U). |
| Skill-point and merc rows | not farm bands. |

## Known gap

`ApplyFarmBand` cannot remove shipped rows, so a gate only chooses an extra row, it cannot hold a hero back from the shipped ungated Nightmare rows (Catacombs 2, Tower Cellar, Ancient Tunnels, Arcane). Gating those needs a gate field on progression rows (new card).
