# XP per hour: reconciling the xphour and pitdata documents, Tamoe/Pit 2 band for clvl 14-17 (2026-12-11)

> status: current research (card 65500, agent xpreconcile). Docs only: no game, no Go change. Classic 1.14d Normal, Sorceress-like caster, solo; nothing here is D2R. Tags: V = read this session from the named file:line (the file's own tag is V run unless I say otherwise); S = secondary or derived by me from V data with the method stated; ESTIMATE = my model; U = unverified. Inputs: `docs/sme/xp-per-hour-normal-act1-2-2026-12-11.md` (call it DOC-A, branch agent/xphour cad965838, on main), `docs/sme/pit-tamoe-monsters-normal-2026-12-11.md` (DOC-B, branch agent/pitdata 929b1f236, PR 2957, read from that branch), the held band patch of card 59911.

## 0. Answer first

1. **The two documents do not disagree on a number.** DOC-A's 37k/h (Tamoe) and 32k/h (Pit 2) at clvl 16 are `kills/min x XP/kill(c16) x 60` with XP/kill taken from `internal/levelplan/areaxp.csv` column c16 (Tamoe 42.8, Pit 2 71.3), which already has the level-gap step applied per unit (14.3 x 42.8 x 60 = 36.7k; 7.4 x 71.3 x 60 = 31.7k). DOC-B's "62 percent down to 5 percent" is the gap step for PLAIN units of the area level; the c16 CSV value is higher because pack bosses and minions are 3 or more levels above the area (section 2). The gap penalty was not ignored.
2. **The real error in DOC-A is the baseline of the "3x to 5x" comparison**, not the area numbers. It compared Tamoe at the time model's kill rate (14.3 kills/min) with Black Marsh at the same model rate (11k/h, ratio 3.3x at clvl 16), and then called that "2 to 5x below" the bot's actual picks, which measure 1.9k/h. At equal kill-rate fractions the ratio is 1.7x at clvl 13, 1.8x at 14, 2.2x at 15, 3.3x at 16, 2.7x at 17, 1.7x at 18 (section 5). It reaches 3x at one clvl only.
3. **The two rules are the same**: the bot's `xpLevelPct` equals the d2d fork's `kill_exp` (and game.exe's `FUN_0057e2f0`) for clvl below 25 (section 1). `internal/danger/gap.go` is a different, interpolated curve; it does not touch the pick (section 8).
4. **A defect in the held row that neither document saw**: Tamoe Highland (area 7) is itself on the guarded Monastery road (`internal/task/route.go:24-26`, `routeguard.go:337-341`). Whenever the road guard closes (the usual reason the Catacombs are closed), Tamoe is excluded as well; the recert log shows `excluded 7, 8, 20-37` at clvl 17 (V, DOC-C section 3). The row's Tamoe half only fires when the Catacombs are closed for a reason that is not the road guard (section 6).
5. **Recommendation: shorten and re-aim** the row to clvl 14-16 (not 17), keep Pit 2 and Tamoe, and treat it as a small gain (about 2x best case over Black Marsh at clvl 14-15, 3x at 16), not the fix. Catacombs 1-4 and Jail 2 are 2x to 8x better at clvl 16-18 and are the right target (section 7).

DOC-C = `docs/probes/recert-time-budget-2026-12-11.md` on branch agent/timebudget 862c3cfe6 (not on main when I read it).

## 1. The game's XP rule, and whether the bot's copy is the same (V)

| step | where | content |
|---|---|---|
| game.exe | `FUN_0057e2f0` (tables `0x6e1668`, `0x6e1694`) | `docs/research/xp-gold-trace.md:19` and `:36`: 119,790 of 119,790 oracle lines equal our port; the Q1/Q2 rows state the rule |
| d2d fork | `components/rules/combat/combat.cpp:1635-1647` (`kill_exp`), test `tests/test_combat.cpp:240-246` (private fork, read 2026-12-11) | hero at or above the monster: `{256,256,256,256,256,256,207,159,110,61,13}[min(clvl-mlvl,10)]/256`; monster above, clvl < 25: `{256 x6,225,174,92,38,5}[min(mlvl-clvl,10)]/256`; clvl >= 25 and monster above: `exp*clvl/mlvl` |
| bot | `internal/bot/recoveryxp.go:35-52` (`xpLevelPct`) | hero above by 6/7/8/9/10+: 80.9 / 62.1 / 43.0 / 23.8 / 5.08 percent; monster above by 6..9: 87.9 / 68.0 / 35.9 / 14.8, 10+: 1.95; clvl >= 25 rule |

Same numbers: 207/256 = 80.9 %, 159 = 62.1, 110 = 43.0, 61 = 23.8, 13 = 5.08 (hero above); 225 = 87.9, 174 = 68.0, 92 = 35.9, 38 = 14.8, 5 = 1.95 (monster above). Gap 0 to 5 pays 100 percent in both. The bot's `d >= -9` branch plus the tail `return 5.08` reproduces `min(gap,10)`. So `xpLevelPct` is V-equal to the fork and `xp-gold-trace.md` B1 says the same (`docs/research/xp-gold-trace.md:106`). The per-unit award is an integer: exp x factor / 256, truncated, so a unit worth under 20 base XP pays 0 at gap 10 (the Blood Moor c12 value 0.4 of 22, `areaxp.csv`, is that, not a 1.8 percent rule).

What the bot's pick (`areaXP`, `recoveryxp.go:76-81`) does differently: it applies the step to the plain mean at the area's mean unit level, so it ignores the pack bosses. Its table `areaXPTable` (`:68`) has no row for Tamoe or Pit, so those fall to `areaXPPerKill` (10 x mlvl x pct) and Black Marsh c16 is 52.0 x 5.08 percent = 2.6 per kill against 12.8 in the V run (the CSV). That under-ranks pack-rich fields (`xp-gold-trace.md` B2); it matters for which field the bot picks, not for this document's numbers.

## 2. Where DOC-A's 32-37k/h came from, and whether it ignored the gap

- Formula (V, DOC-A section 2-3): XP/h = units_mean / clear_min x 60 x XP/kill. For Tamoe c16: 193.9 / 13.6 = 14.26 kills/min (`areaxp.csv` row 7, V population, clear time I), XP/kill 42.8 (`areaxp.csv` c16, V run, gap per unit), so 36.6k/h. Pit 2: 49.6 / 6.7 = 7.40 kills/min x 71.3 = 31.7k/h.
- It did NOT ignore the gap. It used the CSV column that has the gap applied unit by unit.
- Why 42.8 is above DOC-B's plain-unit number: plain Tamoe units are level 8 (V, DOC-B section 2, `levels` dump) and at clvl 16 pay 43.0 percent of full; the area's full value is about 83 (c12 column, 83.3 V). 83 x 0.43 = 36 would be the plain-only value. The V run says 42.8, because 2.2 unique packs and 7.6 minions per clear (V, `areamon-table.csv` row 7) sit at level 11 (mean 7.73, max 11, V) where clvl 16 is only 5 above and pays 100 percent. DOC-B section 5 says the same ("the clvl 16 values are above the plain-unit penalty because the pack bosses and minions have higher levels").
- What DOC-A overstated: (a) the kill rate. 14.3 kills/min is units/clear_min with `clear_min` tag I (a time model with no town trips, potion stops, merc or crowd-control). Measured caster kill rate is 0.2 to 0.5 of it (section 3). (b) It put a flat c16 value into c17 (it extends the CSV flat past c16, and its c18 column is a scale of c16: Tamoe 5, Pit 2 8; DOC-A section 2 says ESTIMATE). My c17 and c18 values below come from a fitted two-class model (section 3), not a flat extension. (c) "2 to 5x below the best fields" compared a model rate with a measured rate (section 5).
- Why DOC-B reads as a conflict: it states penalties for plain units (62 to 5 percent for Pit, 81 to 24 percent for Tamoe) and concludes "both are exhausted for plain kills around clvl 16-17"; the CSV, with packs, loses less: Tamoe c12 83.3 to c16 42.8 is 51 percent, Pit 2 119 to 71 is 60 percent. Both are right about different units. The pack share is why the bot still earns something at clvl 16, and also why the income is lumpy: a boss pack is a handful of kills, not a rate.

## 3. Method for the recomputed table (ESTIMATE on V inputs)

- Inputs (V): `internal/levelplan/areaxp.csv` per area: units_mean, clear_min, and XP/kill at clvl 1, 3, 5, 8, 12, 16 (V run: game.exe room population, 12 seeds). Area monster levels (V, DOC-B section 2 from the `levels` dump, `MonLvl1Ex`): Stony Field 4, Dark Wood 5, Black Marsh 6, Pit 1-2 7, Tower Cellar 1-5 7, Tamoe 8, Jail 10, Catacombs 1-2 11, Catacombs 3-4 12, Cave 2 2 (`recoveryxp.go:16` comment, V `monster-stats-trace.md` B2).
- The CSV has no values past clvl 16 and nothing between 12 and 16, so I fitted per area a two-class mix, plain units at the area level L and pack units (uniques, minions) at L+3 or L+4 (S: unique `leveladd` is level + 3, `xp-gold-trace.md` Q4), `XP(c) = T x ((1 - w) x g(c - L) + w x g(c - L - off))`, with `g` the exact step table of section 1 and T, w, off fitted to the six V columns (grid search, relative least squares). Fit quality (RMS relative error over the six columns): Tamoe 0.01, Pit 1 0.01, Pit 2 0.00, Black Marsh 0.03, Stony Field 0.03, Dark Wood 0.01, Tower Cellar 1 0.00, Tower Cellar 5 0.01, Catacombs 3 0.04: these use the model for clvl 13 to 18. Poor fits (Catacombs 1 0.25, 2 0.18, 4 0.32, Cave 2 0.13, Jail 2 0.06): these are V at c12 and c16 with linear interpolation between (what `AreaXP.PerKill` does, `internal/levelplan/xp.go:26-39`) and, for clvl 17 and 18, the c16 value times the fitted model's ratio c/c16. Everything past c16 is therefore ESTIMATE; c12 and c16 are V.
- Kill rate: `units_mean / clear_min` (V population, I time), the same as DOC-A and `AreaXP.KillsPerMin` (`xp.go:44`). Real rates: Black Marsh at clvl 17 measured 31 XP/min (V, DOC-C section 1b), the model gives 9.6 XP/kill x 14.6 = 141 XP/min, so the bot ran at 0.22 of the model; Stony Field 32 measured vs 62 modelled, 0.52. A played Sorceress in Catacombs 3 killed 3.4/min against 6.1 modelled (0.56) and earned 35-36k/h in Catacombs 2-3 against 74-98k modelled (0.36 to 0.49; S, `docs/research/act1-leveling-curve-2026-12-04.md` 3.2 as quoted in DOC-A section 6). I use the factors 0.2 / 0.35 / 0.5 below as the realistic range (ESTIMATE).
- Not modelled: travel to the area (Pit 2 sits behind Tamoe and Pit 1: `internal/nav/route.go:45` has the Tamoe-Pit 1 edge, V; the stairs search in Pit 1 is not in the time model), potion, merc and chicken losses, champions (0.0 per clear in all Act 1 rows, V), per-game respawn: a cleared area gives nothing until a new game.

## 4. The table (Normal, caster)

XP/kill at clvl 13 / 14 / 15 / 16 / 17 / 18 (c16 is V for the CSV areas; c13 to c15 interpolated or modelled; c17, c18 ESTIMATE), then XP/h in thousands at the model kill rate (multiply by 0.2 to 0.5 for the bot).

| area | kills/min | XP per kill | XP/h (k) at model rate |
|---|---|---|---|
| Tamoe Highland | 14.3 | 83 / 70 / 57 / 43 / 27 / 11 | 71.3 / 59.7 / 48.3 / 36.7 / 23.1 / 9.7 |
| Pit 1 | 7.6 | 71 / 61 / 51 / 36 / 20 / 15 | 32.4 / 27.9 / 23.3 / 16.2 / 9.3 / 6.8 |
| Pit 2 | 7.4 | 111 / 103 / 94 / 72 / 49 / 35 | 49.2 / 45.6 / 42.0 / 31.8 / 21.9 / 15.5 |
| Black Marsh | 14.6 | 47 / 38 / 25 / 13 / 10 / 6 | 41.6 / 33.2 / 22.1 / 11.2 / 8.5 / 5.7 |
| Stony Field | 11.2 | 24 / 14 / 11 / 8 / 6 / 3 | 16.3 / 9.4 / 7.5 / 5.6 / 3.7 / 1.9 |
| Dark Wood | 17.0 | 34 / 23 / 11 / 9 / 6 / 3 | 34.9 / 23.1 / 11.5 / 8.7 / 5.9 / 3.1 |
| Cave 2 | 7.2 | 27 / 20 / 12 / 5 / 5 / 5 | 11.8 / 8.6 / 5.4 / 2.2 / 2.2 / 2.2 |
| Tower Cellar 1 | 3.3 | 158 / 150 / 141 / 110 / 78 / 55 | 31.6 / 30.0 / 28.4 / 22.0 / 15.7 / 11.0 |
| Tower Cellar 5 (Countess) | 6.7 | 133 / 124 / 114 / 105 / 78 / 60 | 53.2 / 49.5 / 45.7 / 41.8 / 31.0 / 24.1 |
| Jail 2 | 6.7 | 149 / 145 / 141 / 137 / 122 / 107 | 59.6 / 58.0 / 56.4 / 54.7 / 48.8 / 42.8 |
| Catacombs 1 | 6.4 | 155 / 153 / 151 / 149 / 132 / 115 | 59.4 / 58.6 / 57.9 / 57.1 / 50.6 / 44.1 |
| Catacombs 2 | 6.8 | 184 / 183 / 182 / 180 / 164 / 147 | 75.5 / 75.0 / 74.4 / 73.8 / 67.1 / 60.4 |
| Catacombs 3 | 6.1 | 258 / 258 / 258 / 258 / 258 / 239 | 95.0 / 95.0 / 95.0 / 95.0 / 95.0 / 87.8 |
| Catacombs 4 | 7.3 | 131 / 129 / 127 / 125 / 125 / 101 | 57.5 / 56.7 / 55.8 / 55.0 / 55.0 / 44.5 |

Cross-checks against V and DOC-A: Tamoe c16 36.7k vs DOC-A 37k, Pit 2 31.8k vs 32k, Black Marsh 11.2k vs 11k, Stony 5.6k vs 6k, Catacombs 3 95k vs 98k. Clvl 14 Tamoe 59.7k vs DOC-A's interpolated 54k (the step function is convex, linear interpolation under-reads clvl 13 to 15 by about 10 percent). The disagreement with DOC-A is therefore only c17 (23.1k Tamoe against a flat 37k that DOC-A never printed) and c18.

## 5. Ranking per clvl and the 3x test

Top rankings (model rate, k XP/h; area behind a quest or road guard marked in section 6):

- clvl 13: Catacombs 3 95, Cat 2 76, Tamoe 71, Jail 2 60, Cat 1 59, Cat 4 58, Tower Cellar 5 53, Pit 2 49, Black Marsh 42.
- clvl 14: Cat 3 95, Cat 2 75, Tamoe 60, Cat 1 59, Jail 2 58, Cat 4 57, TC5 49, Pit 2 46, Black Marsh 33.
- clvl 15: Cat 3 95, Cat 2 74, Cat 1 58, Jail 2 56, Cat 4 56, Tamoe 48, TC5 46, Pit 2 42, Black Marsh 22.
- clvl 16: Cat 3 95, Cat 2 74, Cat 1 57, Cat 4 55, Jail 2 55, TC5 42, Tamoe 37, Pit 2 32, Black Marsh 11.
- clvl 17: Cat 3 95, Cat 2 67, Cat 4 55, Cat 1 51, Jail 2 49, TC5 31, Tamoe 23, Pit 2 22, Black Marsh 8.5.
- clvl 18: Cat 3 88, Cat 2 60, Cat 4 44, Cat 1 44, Jail 2 43, TC5 24, Pit 2 15, TC1 11, Tamoe 10, Black Marsh 5.7.

The 3x test. The fallback the picker actually lands on is Black Marsh or Stony Field (V, DOC-C section 3: Black Marsh picked 62 times at clvl 16-17). Ratio of the better row area to the better fallback field at the same kill-rate fraction (ESTIMATE; every value from the table above):

| clvl | Tamoe / best(BM, Stony) | Pit 2 / best | Tamoe, Pit 2 XP/h (k) at 0.2 / 0.35 / 0.5 of model | beats fallback by 3x? |
|---|---|---|---|---|
| 13 | 1.7 | 1.2 | Tamoe 14 / 25 / 36 | no (and Tamoe is already in the tamoe_marsh band to 13) |
| 14 | 1.8 | 1.4 | 12 / 21 / 30; Pit 2 9 / 16 / 23 | no |
| 15 | 2.2 | 1.9 | 10 / 17 / 24; Pit 2 8 / 15 / 21 | no |
| 16 | 3.3 | 2.8 | 7.3 / 13 / 18; Pit 2 6 / 11 / 16 | Tamoe yes, Pit 2 just under |
| 17 | 2.7 | 2.6 | 4.6 / 8 / 11.5; Pit 2 4 / 8 / 11 | no |
| 18 | 1.7 | 2.7 | 1.9 / 3.4 / 4.9; Pit 2 3 / 5 / 8 | no, and ~5k/h at best |

Against the measured 1.9k/h of the bot's actual clvl 17 fallback (DOC-C: Black Marsh 31 XP/min = 1.9k/h; Stony Field 32 = 1.9k/h) the row would be 2.4x to 6x at clvl 17 if the bot reached 0.2 to 0.5 of the model in Tamoe or Pit 2, which is U: no run has measured the bot there. The fallback's measured rate is the worse case (0.22 of model in Black Marsh); if the bot gets the same fraction in Tamoe, the ratio is the model ratio (2.7x at clvl 17). So "3x or more" holds at clvl 16 only; at clvl 14-15 the honest gain is 1.8x to 2.2x, at clvl 17 about 2.7x with the bot's rate unmeasured. DOC-A's "3 to 5x" is the clvl 16 model ratio and Stony Field.

Where Tamoe or Pit stops being worth it: model XP/h drops below 25k at clvl 17 for both and below 15k at clvl 18 (Pit 2) or 10k (Tamoe); at the bot's rate that is under 5k/h. From clvl 17 on there is no case for them; from clvl 16 the gain over Black Marsh is 3x on a small absolute number (13k/h at 0.35 of model, 220 XP/min).

## 6. Gates and route risks, per area (V from the repo unless marked)

- **Tamoe Highland (7)** is on the guarded road: `internal/task/route.go:24-26` (`RouteGuarded`: area 7 and 26 to 37), excluded by `internal/bot/routeguard.go:337-341` when the road guard is closed, and the Orders map tells the player "clvl 14-20, leads on to the Monastery" (V, test data). The guard closes on a level floor (`RouteLevelWhy`, `route.go:242`; "no merc, clvl 8 < 10" in the log) or a kit floor (`RouteKitWhy`, `route.go:250`: 4 healing potions, and 2 mana for a caster, `route.go:202-204`; `broke.go` and the poverty loop, DOC-C section 3). A hero with 3 healing potions is excluded from Tamoe and the Catacombs together (log: `excluded 7, 8, 20-37`, `route=3 healing potions < 5`). So the held row works as a fallback only when the Catacombs are shut for another reason (Barracks floor `barracksGuardWhy`, `routeguard.go:269-278`: Barracks to Catacombs 28-37 only; `bossgate=Catacombs Level 4`; stalepack of an area 28-37).
- **Pit 1-2 (12, 16)** are not in the guarded range, but the Pit hangs off Tamoe (`internal/nav/route.go:45`, V; DOC-B and the Orders map: edge tam -> pit), so a hero in Black Marsh reaches Pit 2 only by walking through Tamoe, 4 to 5 packs of mlvl 8 plus a stairs search in Pit 1. Whether the road guard stops a pick of Pit 2 while the hero must cross guarded area 7 is not tested (U); the held patch's test only excludes areas 20-37 (patch card 59911) and so never excluded area 7.
- **Catacombs 1-4 (34-37)**: route-guarded (26-37); Barracks floor (class level or max life, `route.go` `BarracksWhy`); Catacombs 4 has a boss gate for the Andariel kit (`routeguard.go:318`, `task.BossGate`, 3 antidotes in `contracts.go:126`). The Monastery road is where the recert hero chickened ("exit to Monastery Gate: combat: left the game to survive" in the taps log): about 17 picks at clvl 13-17 yielded 4 minutes inside (V, DOC-C section 1b-3). Risk: Outer Cloister mlvl 8.6 to 13 packs, Black Rogue killed the hero once at clvl 13 (DOC-C 1c, V).
- **Jail 2 (30)**: Barracks floor and the same road guard (28+ means the walk crosses the Barracks arrival, `route.go` `BarracksBeyond`); Pitspawn Fouldog is a superunique in Jail 2 (S, `docs/sme/play-safety.md:76` via DOC-B); wraiths with mana burn and bone mages (fire, lightning) in Jail 1-3 (V, DOC-B section 2-3). Full value to clvl 16 (mlvl 10, 100 percent at gap 5), 80 percent at 17.
- **Tower Cellar 1-5 (21-25)**: `TowerGuarded`, floor and kit (`routeguard.go:164`), 5 healing potions; cellars are small (3.3 to 6.7 kills/min); TC5 has the Countess (level 12 boss) and pays 42k/h at clvl 16 at the model rate (53 to 31k from 13 to 17); the recert hero earned 340 XP/min at TC1 and up to 800 at TC2 at clvl 15-17 (small n, DOC-C 1b).
- **Black Marsh, Stony Field, Dark Wood**: no road guard; they are the bot's fallback for a reason.
- **Act 2 is not a clvl 16-18 option**: Andariel and gate clvl 18 (`docs/research/farm-schedule-2026-12-05.md` section 4, via DOC-A).

## 7. Recommendation (ESTIMATE; no live number exists for the row)

1. **Shorten the row to clvl 14-16.** Reason: at clvl 17 the model gives 23k/h for Tamoe or Pit 2 (2.7x Black Marsh, but about 8k/h at 0.35 of model), and the whole row has a tiny margin there. At clvl 14-15 the gain is 1.8x to 2.2x, not 3x, so the row's justification is weaker than DOC-A claimed; at clvl 16 it is 3.3x. Keep Tamoe first (higher XP/h at every clvl in this table except clvl 18) and Pit 2 as the second pick (small and behind Pit 1, but pays more per kill, and not itself on the guarded list).
2. **Do not count on it as the answer to the closed Catacombs.** The same road guard that closes the Catacombs closes Tamoe (section 6). If the intent is a fallback for a hero too poor to take the road, Tamoe is not available to it; add a test with area 7 excluded to the held patch and decide whether Pit 2 alone, or Hole 1-2 (Black Marsh branch, no road guard, not measured here), is the real fallback. The row is useful for the Barracks-floor and bossgate cases.
3. **Replace the target, not the row**: at clvl 16-18 the models that pay are Catacombs 3, 2, 4, 1 and Jail 2 (95 / 74 / 55 / 57 / 55k at clvl 16; 88 / 60 / 44 / 44 / 43k at 18), 2x to 8x Tamoe or Pit 2. Their blocker is the Monastery road (chicken exits, potions below the floor), not XP: DOC-C measured 4 minutes inside the Catacombs in 500. Fixing the potion-driven lean loop (DOC-C section 5) and the road exit is worth far more than a field fallback.
4. **Before the row ships**: a measured number for the bot in Tamoe at clvl 14-16 (a Proving Ground row with zero setup writes) is the missing input; the row's gain rests on the unmeasured assumption that the bot reaches the same kill-rate fraction there as in Black Marsh (0.22) or better (U).

## 8. The danger gap versus the bot's gap (question 6)

- `internal/danger/gap.go:6-16` (`gapFactor`, gap = clvl - mlvl): 1 for gap 0-5, then 0.80, 0.61, 0.42, 0.27, 0.12, 0.02 for gap 6-11, and 0.01 beyond; its own comment says two points are V (Blood Moor c12 and c16 values) and the rest is an interpolation (U). Negative gap returns 1 ("the real rule also trims big negative gaps").
- The game's rule (section 1) is 0.809, 0.621, 0.430, 0.238, 0.051 at gap 6-10 and 0.051 flat past 10; for monsters above, 1.0 to 5 above, then 0.879, 0.680, 0.359, 0.148, 0.020 (clvl < 25). Differences: at gap 8 0.42 vs 0.430 (nothing); gap 9 0.27 vs 0.238 (-12 percent relative); gap 10 0.12 vs 0.051 (2.4x too high); gap 11 0.02 vs 0.051 (2.5x too low, but the integer truncation of small awards makes the real mean drop toward 0, which is why gap.go matches Blood Moor's 0.4 of 22); negative gaps: it returns 1 where the game pays 0.879 to 0.020 for a monster 6 to 10 above.
- Who uses it: `internal/danger/generate.go:232-234` (`Pay.XPByClvl` of the generated zone model) and `internal/survival/economy.go:32` (survival economy `XPPerMin`), neither the farm picker or the band (`stepXP`/`areaXP`/`xpLevelPct`, `broke.go:185`, `goal.go:1204`). The held row does not read it. It matters only if a decision reads `survival` XP/min at gap 10 or more (Pit and Tamoe at clvl 17 to 18 are exactly there: gap.go says 0.12 for Pit at c17 where the game pays 0.051, 2.4x too high) or for a monster above the hero (all negative gaps are 1.0). Suggested fix, not made here (it is not in this card's owns): make `gapFactor` call the same table as `xpLevelPct`. Both packages then agree with game.exe, as the xp-gold-trace B1 finding already shows for the bot's copy.

## 9. Open points

- No measured bot XP/h in Tamoe, Pit 1 or Pit 2 exists; the recert run's Tamoe/Pit minutes are not summed (DOC-C 1b). The ratios above rest on the assumption of an equal kill-rate fraction.
- The fitted pack level offset (+3 or +4) is a model; Catacombs 1, 2, 4 do not fit it well (RMS 0.18 to 0.32), so their c17 and c18 values are anchored to the V c16 value and are less certain than the field rows.
- The nav/guard behaviour of a Pit 2 pick that has to cross guarded Tamoe is untested (U).
- Whether `Hole 1-2` (no road guard, 15 to 29k/h at clvl 14-16 in DOC-A) is a better road-free fallback was not recomputed here.
