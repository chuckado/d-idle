# Level wall: XP per game minute by zone at clvl 17 and 18 (earned Paladin, seeds 6100 to 6104)

Card: TASK-74612 (`levelwall`). Offline analysis of five finished run dirs (`night-2026-12-16.run1` cache folder on the worker host, row `level.fresh-andariel-b-recert`, seeds 6100 to 6104, same bot commit as [earned-andariel-treatment-2026-12-16.md](earned-andariel-treatment-2026-12-16.md)); read-only, nothing run, no code. Consumer: a zone-choice data card.

Tags: V = computed by me from the bot logs or read in the repo file named; S = secondary (repo comment or table whose source I did not re-derive); U = unverified or inferred.

## Question and short answer
clvl 17 to 18 took 984, 685, 492, 1492 and 855 game minutes (V: first-reached `age` of clvl 17 and 18 in the `minute` lines; same as the treatment doc). The XP needed is the same on every seed: the lines show total XP 275,253 to 276,022 at first reach of 17 and 344,023 to 345,080 at first reach of 18, so about 68,900 XP (V, `xp` field of `minute` lines).

Short answer: the wall is not the zone the picker prefers. When the kit is fine the picker chooses a Catacombs or Cathedral level (V, below) and those pay 225 to 860 XP per game minute. The hero loses the time elsewhere: in town (32 percent of the clvl 17 minutes, V) and in recovery farming of Stony Field, Black Marsh, Cold Plains, Blood Moor and the caves (53 percent of the minutes, 22 percent of the XP, V), which pay 5 to 64 XP per minute at clvl 17.

## Method (V, what I did)
- Time per zone: the `minute` line (one per game minute, field `age`, `area`, `clvl`) is a sample of where the hero stands each game minute. For each pair of consecutive lines at the same clvl I credit the interval to the area of the later line. That is unbiased if the tick is independent of the area (U); it avoids the rounded `minutes` of the `area summary` line (integer, 0 for short visits, so the summed minutes understate time spent in the many short visits to a cave).
- XP and kills per zone: the `area summary` lines (one per visit: `area`, `xp`, `kills`, `goldPickup`), assigned to the clvl of the last `minute` line before the summary. A level-up inside a visit is not split (small error, U).
- XP per minute = summed visit XP / sampled minutes. Town (area 1) time is shown as overhead; its XP is 0.
- Cross-check (V): summed visit XP at clvl 17 per seed is 67,423, 68,597, 69,199, 70,348 and 69,058, against about 68,900 needed. The attribution closes to within 2 percent on every seed.
- Pooled over five seeds. Sample sizes differ a lot (minutes shown). Per-seed rates for Catacombs are in the run logs; I pooled because each seed visits each Catacombs level only 2 to 100 minutes.

## Where the 4,503 clvl 17 minutes went (pooled, V)
| bucket | minutes | share | XP | XP share |
|---|---|---|---|---|
| town (area 1) | 1,424 | 32% | 0 | 0% |
| Act 1 fields and caves (2, 3, 4, 5, 6, 9) | 2,397 | 53% | 73,571 | 22% |
| Cathedral and Catacombs 1 to 3 (33 to 36) | 505 | 11% | 215,713 | 64% |
| Tower Cellars, Barracks, Tamoe, Inner Cloister, other | 177 | 4% | 48,000 | 14% |

Per seed, share of clvl 17 minutes in 33 to 37 against the seed's total: 6100 2 percent of 983 min; 6101 20 percent of 684; 6102 21 percent of 491; 6103 8 percent of 1,491; 6104 15 percent of 854 (V). The two fastest seeds spent 20 percent of the time in the Catacombs; the slowest two spent 8 percent (6103) and 2 percent (6100). 6103 alone spent 615 of its 1,491 minutes in Stony Field at 9 XP per minute (V, `area summary` sum / `minute` samples).

## XP per game minute by zone, clvl 17 (pooled, V)
| area | sampled min | XP/min | XP/kill | kills/min | gold/min (V, `goldPickup`) | table c16 XP/min (S) |
|---|---|---|---|---|---|---|
| 36 Catacombs 3 | 27 | 862 | 238 | 3.6 | 12 | 1,627 |
| 34 Catacombs 1 | 108 | 506 | 94 | 5.4 | 21 | 952 |
| 33 Cathedral | 268 | 377 | 77 | 4.9 | 14 | 864 |
| 35 Catacombs 2 | 102 | 360 | 85 | 4.2 | 0 | 1,230 |
| 22 Tower Cellar 2 | 15 | 693 | 81 | 8.5 | 0 | n/a |
| 23 Tower Cellar 3 | 18 | 363 | 44 | 8.2 | 15 | n/a |
| 21 Tower Cellar 1 | 33 | 360 | 43 | 8.3 | 3 | n/a |
| 7 Tamoe Highland | 30 | 233 | 29 | 8.1 | 0 | n/a |
| 5 Dark Wood | 183 | 64 | 6.3 | 10.2 | 21 | n/a |
| 6 Black Marsh | 500 | 54 | 5.9 | 9.1 | 25 | n/a |
| 9 Cave 1 | 133 | 26 | 2.5 | 10.4 | 16 | n/a |
| 4 Stony Field | 1,070 | 25 | 4.7 | 5.4 | 9 | n/a |
| 3 Cold Plains | 256 | 13 | 1.2 | 11.1 | 5 | n/a |
| 2 Blood Moor | 255 | 5 | 0.5 | 9.4 | 2 | n/a |

The "table c16" column is `areaxp.csv` units_mean x xp_kill_c16 / clear_min (V, repo file `internal/levelplan/areaxp.csv`, arithmetic mine). The table has no clvl 17 or 18 column: `PerKill` is flat past c16 (V, `internal/levelplan/xp.go` `xpCols` ends at 16), so it is the c16 value at 17 and 18 (U as a statement about the game). The bot gets 40 to 75 percent of the table XP per minute in the Catacombs (V, ratio of the two columns): XP per kill is 238 against 265 on Catacombs 3 (90 percent) but only 85 against 180 on Catacombs 2 and 77 against 125 on the Cathedral. Likely causes: the level-gap penalty (below) and kills per minute (4 to 5.4 observed against 5.5 to 7 the table time model assumes, `units_mean / clear_min`, V arithmetic), plus "stalepack" exclusions (U).

## clvl 18 (pooled, V; includes the Andariel phase)
| area | sampled min | XP/min | XP/kill |
|---|---|---|---|
| 37 Catacombs 4 | 69 | 539 | 59 |
| 36 Catacombs 3 | 120 | 433 | 160 |
| 35 Catacombs 2 | 134 | 253 | 72 |
| 33 Cathedral | 218 | 225 | 56 |
| 4 Stony Field | 1,222 | 16 | 2.2 |
| 6 Black Marsh | 129 | 34 | 4.1 |
| 9 Cave 1 | 218 | 26 | 3.0 |
| 3 Cold Plains | 383 | 12 | 1.1 |

Area 34 (760 minutes on seed 6100 at 0.6 XP/min, 1 kill) is a stuck hero, not a rate: I left it out of the table (V, the seed's `minute` lines). The clvl 18 minutes run past the Andariel gate and are not the target of this card. Observed XP per kill falls from c17 to c18: Catacombs 3 238 to 160, Cathedral 77 to 56, Catacombs 1 94 to 55 (V).

Why it falls (S): `xpLevelPct` in `internal/bot/recoveryxp.go` (the repo's copy of the level-gap award, tagged V against docs/sme/mechanics-progression.md there) gives 100 percent when the monster is at most 5 levels below the hero, 80.9 percent at 6 below, 62.1 percent at 7 below. Mean monster levels are Cathedral 10.9, Catacombs 1 11.0, Catacombs 2 11.25, Catacombs 3 12.8, Catacombs 4 10.9 (V, `docs/research/areamon-table.csv` mlvl_mean). So Catacombs 3 stays at about 100 percent at clvl 17 and 18, while Cathedral, Catacombs 1 and 2 lose 19 percent at 17 and about 38 percent at 18 against the c16 table (U: means of a population with mlvl 10 to 17, a step function averaged; I did not integrate it). Catacombs 3 is the one to prefer as the hero grows.

## Why the hero is in the fields (V, bot logs)
- The picker already prefers the deep zones at clvl 17: of 401 `farm picker` lines at level 17 across the five seeds, 36 (Catacombs 3), 33, 34 and 35 are chosen in 280 (70 percent); Black Marsh in 61, Stony Field in 18, caves and cellars the rest (V, count of `chose`). All five picker lines carry the guard `bossgate=Catacombs Level 4` (area 37 excluded, as designed).
- The fields come from recovery mode: `recovery: start (gold N < kit 500)` fires 20 to 26 times per seed at clvl 17 and 12 to 33 times at clvl 18 (V). Its farm choices at clvl 17 are logged as `recovery: farm area Stony Field (xp/kill est 2 at clvl 17)`, `Cold Plains (est 1)`, `Cave Level 1 (est 2)`. `recovery: kit gate on (no potion or no portal): Blood Moor and Cold Plains only` fires 10 to 21 times per seed. The candidate set is `recoveryXPTier` = {2, 3, 4, 5, 6, 9, 13} in `internal/bot/recoveryxp.go` (V, file), so recovery cannot pick a Catacombs level at any clvl.
- The picker falls to Black Marsh or Stony Field when the potion count is low: guards `route=N healing potions < 3`, `forgotten=...`, `early10/early5=... healing potions < 2` and, on `6100`, `no town portal for the underground_passage road` (V, `guards` field). `stalepack=33` or `=6` appears in 10 to 29 of the lines per seed (V).
- Deaths at clvl 17: 13, 6, 7, 11, 6 (V, `deaths` counter across the clvl): every death costs a town trip and the kit.
- Gold in recovery is not better in the fields. Gold picked up per minute at clvl 17 (V): Black Marsh 25, Dark Wood 21, Catacombs 1 21, Cave 1 16, Tower Cellar 3 15, Cathedral 14, Catacombs 3 12, Stony Field 9, Cold Plains 5, Blood Moor 2. Catacombs 1 and the Cathedral earn about as much gold per minute as the Black Marsh and Cave 1, and more than Stony Field, with 7 to 20 times the XP (`goldPickup` is gold from piles only, U whether it includes sales; Catacombs 2 reads 0 gold on 102 minutes, an outlier or a path with no piles, U).

## Recommendation
1. Keep the picker's order for a hero with a full kit: Catacombs 3 (36) first at clvl 17 and 18, then Catacombs 1 (34), Cathedral (33), Catacombs 2 (35). Observed ranking at clvl 17 is 36 > 34 > 33 = 35 (V, rate n = 27 min for 36, so low confidence; XP per kill ranking 36 > 34 > 35 > 33 agrees, V). Catacombs 2 has the lowest XP/kill relative to its table value and 0 gold; put it last (U).
2. The big lever is recovery, not the picker. At clvl 15 and up the XP of Stony Field, Cold Plains, Blood Moor and Cave 1 is 5 to 26 XP per minute (V), while the gold per minute is no better than Catacombs 1 and the Cathedral. A recovery that farms Catacombs 1 or the Cathedral instead of Stony Field would have turned 2,397 pooled field minutes into about 400 XP per minute: the 53 percent of the time spent in fields would have given 940k XP instead of 74k at the Catacombs' pooled rate (V arithmetic, assuming the gold and the death rate stay as observed, which is U). The same 68,900 XP for one level would need about 150 to 180 minutes at 380 to 500 XP per minute, against a median of 855 observed.
3. Town is 32 percent of the minutes (1,424 of 4,503, V): 23 to 26 recovery starts and the trip cadence, not the zone, set it. A town-trip card is separate from this one.

## Data row the zone-choice card implies (proposal, U until built)
For the paladin family of `internal/plandata/levelplan-normal.json` and the recovery tier of `internal/bot/recoveryxp.go`:
- `catacombs_late` areas order `[36, 34, 33, 35]` for clvl 17 to 18 (today `[36, 35, 34, 33]` in the level plan; the picker candidate list is built from it, V file). Reason per row: XP per minute at clvl 17 862, 506, 377, 360.
- Recovery farm set at `clvl >= 15` (a field value, with today's behaviour as the default for the other builds): `{34, 33}` ahead of `{4, 3, 2, 9}`, and keep `{2, 3}` only for the kit-gate-on case (no potion or no portal). Build-specific: paladin and its mlvl-gap; the gate is a hero level, not a skill. Per the build-flexibility rule this goes in the plan table, not in Go.
- A measurement the card should add: log `recovery: farm area ... (xp/kill est N)` with the observed XP per minute of the previous recovery visit, and a counter of recovery minutes per clvl, so the next run can check the claim directly (the est of 1 to 2 XP per kill is the repo's `areaXPPerKill` fit, not data, V file comment).

## Limits and open questions
- Pooled rates, one class (Paladin), one build, five seeds with a heavy kit-and-death loop; the Catacombs rates are for a hero that clears with a merc-less or merc-poor setup (4 of 5 seeds ended with no merc, treatment doc). A hero with a different kit will pay differently.
- I did not test the recommendation: no run, no simulation. The "940k" figure is arithmetic on observed rates, not a prediction. Whether Catacombs 1 and the Cathedral can be farmed safely while in recovery (the kit gate exists because the hero dies without potions) is open and is the card's real risk: deaths cost XP too (`xpLost`).
- `areaxp.csv` has no clvl 17 or 18 column. The table's c16 values overstate Cathedral, Catacombs 1 and 2 at 17 and 18 (S, mlvl vs level-gap). Regenerating the table for c17 and c18 (`tools/emu/am_model.py`, per the CSV header) is a smaller data card of its own.
- Whether `area summary` double counts XP when the hero changes area between portal casts is not checked; the per-seed closure to 68,900 XP (within 2 percent, V) says it does not matter in aggregate.
