# potpack: class and level rows for the pack potion stock (TASK-2022)

> status: current. Rows are `env.PackStockRows` in `internal/env/tuning_loot.go`; read by `Looter.potionBuffer` (`internal/loot/loot.go`) through `LootTuning.PackStock(classCode, level)`.

## Design
- Key: class code from the data tables (`data.CharClass.Code`) and the character level; the highest `MinLevel` at or under the level wins. No class literal in Go logic.
- Default row = the knobs `loot.potionBuffer` (4) and `loot.potionBufferMana` (2): used for a class with no rows and for a level under the class's first row. An unknown class never falls to another class's row (build-flexibility rule).
- A knob set to 0 still switches that kind's pack stock off (kill switch, existing tests rely on it).
- Ships ON: Paladin and Sorceress rows differ from 4/2 from level 1 (Sorceress 4/3) and grow, so play changes (more pack potions picked up and kept).

## Rows (all U: no live evidence, a first cut)
| class | level | healing | mana | basis |
|---|---|---|---|---|
| pal | 1 / 8 / 18 | 4 / 5 / 6 | 2 / 3 / 4 | S: SoloPlay carries 4 to 8 healing, 4 to 10 mana at level 1 to 12; held at the low end, heal-heavy because the Paladin drinks life in melee |
| sor | 1 / 8 / 18 | 4 / 4 / 5 | 3 / 5 / 6 | U: mana-heavy, the Sorceress spends mana on every cast |
Other classes: default row (4/2) until someone adds rows. SoloPlay files were read as a reference only, not copied.

## Pack cell budget (AC2 part)
- V (code read): a potion is one pack cell; `loot.freeCellsKeep` is 2 and a potion that the belt will take needs no pack cell. The largest row is 6 + 6 = 12 cells of 40 (10x4), so 28 minus the keep of 2 remain for charms, scrolls and finds. `TestPackStockRowsFitPack` fails if a row leaves under 20 cells.

## Not covered
- The town planner stage 4 path (`internal/town/planshadow.go` `solveShadow`) still sizes the kit from the scalar knobs (4/2), and the pickup keep at plan stage 4 comes from that plan, so the rows apply only below stage 4. Taking class and level there needs `internal/town/planshadow.go` (not in this card's owns): replace `lt.PotionBuffer`/`lt.PotionBufferMana` with `lt.PackStock(code, level)` and pass the level.
- AC2 staged tier run (mana trips counted before and after, Paladin heal): lab run, not done. Scenario: the same Sorceress and Paladin tier run at level 1 to 12 with rows removed (`PackStockRows = nil`) and with them, comparing the count of town trips triggered by mana and the log line `loot: potion skip code=... buffer=N`.
