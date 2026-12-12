# Farm bands for clvl 31 to 45: why no rows were added (2026-12-10)

> status: HELD 0.1.9 draft, docs only, no data changed (effcfg hash unchanged). Input: the SME answers (branch agent/sme3145, docs/research/clvl31-45-sme-answers-2026-12-10.md, tags S/U as there). Tags below: V = read in code or data this run, S/U carried from the SME doc.

## What the picker does today past clvl 30 (V)

- `farmband.json` is Act 1 only; `ApplyFarmBand` (`internal/bot/plan_farmband.go`) takes Act 1 from the bands and appends the SHIPPED rows of Act 2 and later in file order, and the Normal bands end at clvl 28 (martial) / 21 (caster). Only difficulty `normal` exists in the file.
- Past that, every class without an active v3 plan walks the shared `progression-normal.json` (Normal: Plains of Despair 30-32, River of Flame 31-34, Chaos 31-34, Harrogath 32-34, Highlands 32-35, Glacial Trail 33-36, Crystalline 33-37, Ancients' Way 35-38, Arreat Summit 36-40, WSK 2 38-40, Throne 38-41) and `progression-nightmare.json` (Blood Moor 36, Cold Plains 35-38, Catacombs 2 36-40, Tower Cellar 38-42, Lut Gholein 40-44, Arcane 45-50, ...). `Plan.Pick` takes the last eligible row whose leave+slack holds the level, and past every window the last eligible row.
- The "Training toward X" line is the quest board (`internal/questboard/mode.go`); it reads the readiness margin, not the farm bands.

## Why the SME rows are not data yet

1. Normal 31-35 (Act 4) and 36-40 (Act 5) rows equal the shipped shared rows above within a level or two. A new Act 4/5 band would sit BEFORE the shipped Act>1 rows in `ApplyFarmBand` and be shadowed by them (later row wins), so adding it changes nothing or fights the shipped row. No rows added.
2. The only new content is Nightmare Act 1/2 at clvl 41-45 with resist floors (SME section 3: Act 1 at least -10 each displayed, poison -40; Act 2 at least 0, poison -20; Act 3 at least +20 from clvl 45). All numbers U. The band schema cannot carry them: `Band.Needs` is a list of boolean flags the caller holds, `ApplyFarmBand` drops every band with `needs`, and `Pick` has no hero stats. The shipped Nightmare rows already exist and run with no resist gate, so a gate is what is missing, not rows.
3. Family-level rows only (`caster`/`martial`): Sorceress and Paladin cannot differ without a new family (a one-class family is allowed by the validator, V `farmband.go` family check).

## Schema change needed (proposal, not done)

- A `gates` object on `Band`, e.g. `"gates": {"minResist": -10, "minPoison": -40, "lifePerClvl": {"caster": 10, "melee": 13}}`, evaluated by the caller from the displayed resists (the stats `actgate.go` already reads, `internal/bot/actgate.go:136`), fail closed: the picker steps back to the previous band when the floor is not met (SME: "the hero stays in the previous band").
- `ApplyFarmBand` must carry difficulty `nightmare` without replacing the shared Nightmare Act 2+ rows, and Act 4+ band areas must replace, not append to, the shipped rows of the same area.
- Resist numbers go in as U until the SME item 4 soak (life and resists of a clvl 35 and 40 hero per class) is measured; no gate may need a drop (fixed kits, d2-gates-never-depend-on-drops).

## SME rows kept as a table (all disabled; nothing reads this)

| Band | Place | Entry gate | Tag |
|---|---|---|---|
| 31-35 | Normal Act 4 (Plains, CotD, then River/Diablo), Act 5 start | life 9 x clvl caster / 12 x clvl melee, potions, merc alive | S areas, U life |
| 36-40 | Normal Act 5 to Baal | the 31-35 gates plus the Anya resist scroll | S |
| 41-45 | Nightmare Act 1, Act 2 from 43 | resist floors above, merc rehired, belt full | S areas, U floors |

## Schema change card (ready for a worker)

- Title: `farmgates: gates object on farmband Band (min resist, min poison, life per clvl, fail closed)`.
- Owns: `internal/plandata/farmband*.go`, `internal/plandata/farmband.json` (schema bump to `farmband/2`), the picker `internal/bot/plan_farmband.go` and its tests.
- Acceptance: (1) `Band.Gates` parses and validates (unknown field rejected, numbers sane); (2) the picker takes displayed resists, poison and max life and steps back to the previous band when a floor is unmet, never forward; (3) `ApplyFarmBand` carries a `nightmare` difficulty without replacing shared Act 2+ rows, and Act 4+ band areas replace shipped rows of the same area; (4) tests for Sorceress and Paladin at clvl 31, 36, 41, red on old data; (5) no band requires a drop; (6) effcfg hash change recorded.
- Size: medium (about 300 lines Go plus tests). Order: first; the Nightmare 41-45 rows (table above) follow as a data-only card once the SME item 4 soak measures the floors. Hash-changing, so a held 0.1.9 item.
