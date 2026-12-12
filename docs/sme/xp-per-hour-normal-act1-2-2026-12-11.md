# XP per hour by area, Normal Act 1 and early Act 2, caster clvl 10-20 (2026-12-11)

> status: research, docs only (card 60900, agent xphour). No game, no code, no live run. Classic 1.14d, nothing here is D2R. Tags: V = read this session from a repo file (path named) whose own tag is V run/V read; S = secondary (a community guide I fetched, or a number derived by me from V data with the method stated); ESTIMATE = my model, no source; U = unverified. Sorceress-like caster, solo, single player, Normal.

## 0. Answer first

1. The repo already holds the game's own per-area numbers: `internal/levelplan/areaxp.csv` (V run: game.exe room population, 12 seeds, level-gap award applied; 70 rows, Act 1 and Act 2) and `docs/research/areamon-table.csv` (the same run with monster-level means). This file turns them into XP/hour at a clvl grid and compares with the bot's measured rates. The kill RATE is the only input that is not from game data: it is the repo's time model (`clear_min`, tag I), scaled to a realistic range.
2. Act 1 (Normal) best XP/hour, clvl 10 to 18, by the model: Catacombs 3 first at every level (about 90k/h at the model's rate, 45k/h at half of it), then Catacombs 2, Tamoe Highland (to clvl 14), Barracks, Jail 1-3, Catacombs 1/4. Tamoe and Pit 2 are the best Act 1 places that need no Monastery road.
3. Act 2 (after Andariel) beats every Act 1 area from clvl 12: Far Oasis, Maggot Lair 1-2, Rocky Waste, Dry Hills at about 100k to 157k/h at the model rate (ESTIMATE for the monster-level values of the lairs, section 3). Sewers are a floor (about 75k/h), Halls of the Dead fall off after clvl 14.
4. The bot's measured rates are 10 to 40 percent of the model rate in the same areas (section 5), so "humans earn far more" is mostly kill rate, not area choice; the largest single loss is the Blood Moor loop at clvl 13+ (section 6).

## 1. The XP formula (V, repo)

- Award per kill: monster base XP (monstats Exp times MonLvl L-XP at the monster's level) times the level-gap step times the Experience.txt ExpRatio (1024/1024 below clvl 70, so no effect here). Sources: `docs/research/xp-award-trace.md` (game.exe `FUN_0057e2f0`, V oracle) and `docs/research/act1-leveling-curve-2026-12-04.md` section 1 (V).
- Gap step, hero above monster: 100 percent for 0 to 5 levels, then 80.9 / 62.1 / 43.0 / 23.8 / 5.1 percent for 6 / 7 / 8 / 9 / 10+ levels. Monster above hero (clvl below 25): 100 percent to 5 levels, then 87.9 / 68.0 / 35.9 / 14.8 / 2.0 percent (V, same two docs; constants 207,159,110,61,13 and 225,174,92,38,5 over 256).
- The implementation is the bot's table code: `internal/levelplan/xp.go` (`AreaXP.PerKill`, linear between the clvl columns 1,3,5,8,12,16, flat past 16: the table is a model after clvl 16, `farm-schedule-2026-12-05.md` section 3). The runtime XP table itself is `internal/telemetry/exp.go:8` (`expTable[l]` = total XP to reach l; clvl 13 = 112,725, 14 = 140,906, 15 = 176,132, 16 = 220,165, 17 = 275,207, 18 = 344,008, 19 = 430,010, 20 = 537,513; V, dumped from Experience.txt).
- XP per kill in the CSV is the mean per unit as the room population spawned it: it includes champions, uniques and minions (which pay 130 to 310 XP each, `xp-gold-trace.md` section 3). Plain-only means are lower; the played Sorceress logged 173 per kill in Catacombs 3 where the CSV says 265 (V, `act1-leveling-curve` 3.2). Treat CSV per-kill as an upper bound by about 1.3 to 1.5x in the Catacombs (S, my ratio).

## 2. Method for the table below

- XP/kill at clvl 10/12/14: interpolation of the CSV columns (V data, my interpolation). At clvl 16 the CSV column. At clvl 18 and for any Act 1 area at clvl 16+: the c16 value scaled by the gap step at the area's mean monster level (ESTIMATE: the mean level hides a mix of levels, so the cliff is sharper than real; Catacombs 3 at clvl 18 is about 81 percent of the shown 265 by the per-type calculation in `act1-leveling-curve` section 2: 113 vs 140).
- Model kills/min = `units_mean / clear_min` of the CSV (V population, I time: a full clear without town trips, merc help or potion stops). Realistic range: 0.5x to 1.0x of it (ESTIMATE; anchors: the bot's own hour-1 log hit 14.6 kills/min in Cold Plains, 7.4 to 9.5 elsewhere, `xp-gold-trace.md` section 4; the played Sorceress killed 3.4 to 5 per minute in Catacombs 3 where the model says 6.1, `act1-leveling-curve` 3.2). XP/h in the table is at the model rate: halve it for the low end.
- Gold per kill = 0.1125 piles (caster) times mean pile size 3.5 x monster level minus 0.5 (V, `xp-gold-trace.md` Q7 and the treasure trace; unique and superunique kills drop no gold, champions 0.6 piles x5, ignored here, so plain-drop gold is a floor). Item sales are the real gold income in the first hours (V claim in `xp-gold-trace.md` summary item 5: 528 kills were about 300 gold, the hour's gold came from selling gems). Gold/h in the table = kills/h x per-kill, low (0.5x rate) to high (1.0x).
- Act 2 monster-level means are V only for Rocky Waste 14.0, Lost City 16.8, Sewers 1 13.0 (`monster-stats-trace.md` section 4); the rest are my reading of ranges in `act1-leveling-curve` section 4 (Desert 14-17, Tombs and Lair 14-18; U). Their c18 numbers inherit that.

## 3. The table (Normal; k = thousand XP per hour at the model kill rate)

Gold column: plain-drop gold per hour at 0.5x to 1.0x of the model rate. Area ids are Levels.txt ids.

| lid | area | mlvl | model kills/min | XP/kill at clvl 10 / 12 / 14 / 16 / 18 | XP/h (k) at model rate, clvl 10 / 12 / 14 / 16 / 18 | gold/h plain drops, low-high |
|---|---|---|---|---|---|---|
| 2 | Blood Moor | 1.0 | 7.1 | 7 / 0 / 0 / 0 / 0 | 3 / 0 / 0 / 0 / 0 | 72-144 |
| 3 | Cold Plains | 1.6 | 14.6 | 13 / 4 / 2 / 1 / 1 | 12 / 3 / 2 / 1 / 1 | 249-498 |
| 4 | Stony Field | 3.6 | 11.2 | 42 / 31 / 20 / 8 / 8 | 28 / 21 / 13 / 6 / 6 | 454-908 |
| 5 | Dark Wood | 5.2 | 17.0 | 52 / 43 / 26 / 9 / 9 | 53 / 44 / 26 / 9 / 9 | 1014-2029 |
| 6 | Black Marsh | 5.7 | 14.6 | 60 / 53 / 33 / 13 / 13 | 53 / 47 / 29 / 11 / 11 | 953-1906 |
| 7 | Tamoe Highland | 7.7 | 14.3 | 84 / 83 / 63 / 43 / 5 | 72 / 71 / 54 / 37 / 4 | 1278-2556 |
| 8 | Den of Evil | 1.4 | 6.3 | 18 / 6 / 4 / 1 / 1 | 7 / 2 / 1 / 0 / 0 | 97-195 |
| 9 | Cave 1 | 2.3 | 7.3 | 34 / 21 / 13 / 4 / 4 | 15 / 9 / 6 / 2 / 2 | 188-376 |
| 10 | Underground Pass. 1 | 4.6 | 8.0 | 45 / 36 / 21 / 7 / 7 | 21 / 17 / 10 / 3 / 3 | 415-830 |
| 11 | Hole 1 | 5.2 | 7.3 | 54 / 45 / 27 / 9 / 9 | 24 / 20 / 12 / 4 / 4 | 436-872 |
| 12 | Pit 1 | 7.4 | 7.6 | 82 / 82 / 59 / 36 / 8 | 37 / 37 / 27 / 16 / 3 | 652-1303 |
| 13 | Cave 2 | 2.4 | 7.2 | 48 / 34 / 20 / 5 / 5 | 21 / 15 / 9 / 2 / 2 | 194-388 |
| 14 | Underground Pass. 2 | 3.8 | 7.3 | 74 / 68 / 47 / 26 / 26 | 33 / 30 / 21 / 11 / 11 | 314-628 |
| 15 | Hole 2 | 6.0 | 6.8 | 111 / 105 / 71 / 37 / 37 | 46 / 43 / 29 / 15 / 15 | 471-941 |
| 16 | Pit 2 | 7.9 | 7.4 | 119 / 119 / 95 / 71 / 8 | 53 / 53 / 42 / 32 / 4 | 677-1355 |
| 17 | Burial Grounds | 2.2 | 6.9 | 21 / 6 / 6 / 5 / 5 | 9 / 3 / 2 / 2 / 2 | 170-339 |
| 18 | Crypt | 3.0 | 4.1 | 60 / 38 / 21 / 4 / 4 | 15 / 9 / 5 / 1 / 1 | 139-279 |
| 19 | Mausoleum | 2.8 | 3.9 | 53 / 32 / 18 / 4 / 4 | 12 / 7 / 4 / 1 / 1 | 119-237 |
| 21 | Tower Cellar 1 | 8.0 | 3.3 | 166 / 166 / 138 / 109 / 13 | 33 / 33 / 28 / 22 / 3 | 312-623 |
| 22 | Tower Cellar 2 | 7.9 | 2.8 | 156 / 156 / 128 / 99 / 12 | 27 / 27 / 22 / 17 / 2 | 261-522 |
| 23 | Tower Cellar 3 | 7.7 | 3.4 | 133 / 133 / 106 / 78 / 9 | 27 / 27 / 21 / 16 / 2 | 300-601 |
| 24 | Tower Cellar 4 | 8.2 | 2.8 | 190 / 190 / 161 / 131 / 16 | 32 / 32 / 27 / 22 / 3 | 266-532 |
| 25 | Tower Cellar 5 | 7.9 | 6.7 | 143 / 143 / 123 / 103 / 12 | 57 / 57 / 49 / 41 / 5 | 613-1226 |
| 26 | Monastery Gate | 8.4 | 4.6 | 111 / 111 / 91 / 72 / 8 | 31 / 31 / 25 / 20 / 2 | 449-897 |
| 27 | Outer Cloister | 8.6 | 7.4 | 99 / 99 / 83 / 66 / 25 | 44 / 44 / 37 / 29 / 11 | 739-1479 |
| 28 | Barracks | 9.2 | 6.9 | 148 / 148 / 133 / 118 / 45 | 61 / 61 / 55 / 49 / 19 | 739-1478 |
| 29 | Jail 1 | 10.5 | 5.9 | 155 / 156 / 148 / 139 / 74 | 55 / 55 / 52 / 49 / 26 | 721-1442 |
| 30 | Jail 2 | 10.5 | 6.7 | 151 / 153 / 145 / 137 / 73 | 60 / 61 / 58 / 55 / 29 | 815-1630 |
| 31 | Jail 3 | 10.3 | 6.7 | 128 / 129 / 120 / 112 / 59 | 51 / 52 / 48 / 45 / 24 | 801-1602 |
| 32 | Inner Cloister | 10.6 | 3.3 | 129 / 129 / 123 / 117 / 73 | 26 / 26 / 25 / 23 / 15 | 412-825 |
| 33 | Cathedral | 10.9 | 6.9 | 126 / 134 / 130 / 126 / 78 | 52 / 55 / 54 / 52 / 32 | 874-1749 |
| 34 | Catacombs 1 | 11.0 | 6.4 | 155 / 157 / 153 / 149 / 93 | 59 / 60 / 59 / 57 / 35 | 818-1636 |
| 35 | Catacombs 2 | 11.2 | 6.8 | 180 / 186 / 183 / 180 / 112 | 74 / 76 / 75 / 74 / 46 | 896-1792 |
| 36 | Catacombs 3 | 12.8 | 6.1 | 241 / 266 / 265 / 265 / 265 | 89 / 98 / 98 / 98 / 98 | 915-1829 |
| 37 | Catacombs 4 | 10.9 | 7.3 | 130 / 132 / 129 / 125 / 78 | 57 / 58 / 57 / 55 / 34 | 929-1858 |
| 41 | Rocky Waste | 14.0 | 9.8 | 168 / 198 / 198 / 198 / 198 | 98 / 116 / 116 / 116 / 116 | 1598-3197 |
| 42 | Dry Hills | 15.0 | 9.7 | 136 / 176 / 179 / 181 / 181 | 80 / 103 / 104 / 105 / 105 | 1704-3407 |
| 43 | Far Oasis | 15.5 | 13.9 | 115 / 174 / 181 / 189 / 189 | 96 / 145 / 151 / 157 / 157 | 2519-5038 |
| 47 | Sewers 1 | 13.0 | 8.2 | 151 / 158 / 158 / 158 / 158 | 74 / 78 / 78 / 78 / 78 | 1241-2482 |
| 48 | Sewers 2 | 13.5 | 8.1 | 151 / 159 / 159 / 159 / 159 | 74 / 78 / 78 / 78 / 78 | 1281-2562 |
| 49 | Sewers 3 | 14.0 | 8.4 | 135 / 150 / 154 / 157 / 157 | 68 / 76 / 77 / 79 / 79 | 1376-2752 |
| 56 | Halls of the Dead 1 | 10.0 | 8.5 | 112 / 128 / 116 / 103 / 55 | 57 / 65 / 59 / 52 / 28 | 985-1969 |
| 57 | Halls of the Dead 2 | 10.0 | 8.6 | 109 / 123 / 108 / 94 / 50 | 56 / 63 / 56 / 48 / 26 | 999-1998 |
| 62 | Maggot Lair 1 | 16.0 | 8.5 | 134 / 227 / 246 / 266 / 266 | 68 / 115 / 125 / 135 / 135 | 1587-3175 |
| 63 | Maggot Lair 2 | 16.5 | 8.3 | 144 / 240 / 262 / 283 / 283 | 72 / 120 / 131 / 141 / 141 | 1608-3216 |

Not in the table: Tristram (lid 38, 50k/h at c8 but 18k at c16, quest stop for Cain, `farm-schedule` section 3), Stony Tomb 1-2, Claw Viper Temple, Canyon of the Magi, Tal Rasha's tombs and the Arcane Sanctuary (all in `areaxp.csv`; at clvl 16 they pay 160 to 340 per kill but sit behind Act 2 quest gates and the Summoner; Tal Rasha tombs are gated and dangerous for a clvl 12-18 caster, U); Halls of the Dead 3; Andariel (boss: 1,282 XP at clvl 14 to 16, 1,037 at clvl 18, 551 at 20; V `act1-leveling-curve` section 2 and the played log). Countess (Tower Cellar 5, level 12 boss): a one-off about 600 to 900 XP plus the Tower Cellar 5 field itself (row above); no per-hour value, U. Crypt, Mausoleum and Burial Grounds are the Act 1 sinks (1k to 15k/h): they pay at clvl 10 only and are exhausted from clvl 12 (V, same table; the played Sorceress earned 10 to 28 XP/min there, `act1-leveling-curve` 3.2).

## 4. Top 5 per clvl band (XP/h at the model rate, k; half of it for a low estimate)

Ranking is by the table above (ESTIMATE for the rates, V for the per-kill data). Reachability caveats below the lists.

Act 1 only:
- clvl 10-12: Catacombs 3 (89 to 98), Catacombs 2 (74 to 76), Tamoe Highland (72), Barracks (61), Jail 2 (60 to 61). Pit 2 (53) and Tower Cellar 5 (57) follow.
- clvl 13-15 (c14): Catacombs 3 (98), Catacombs 2 (75), Catacombs 1 (59), Jail 2 (58), Catacombs 4 (57). Tamoe (54), Barracks (55), Tower Cellar 5 (49), Pit 2 (42) just behind.
- clvl 16-18: Catacombs 3 (98; about 80 at clvl 18), Catacombs 2 (74 at 16, 46 at 18), Catacombs 1 (57 / 35), Catacombs 4 (55 / 34), Jail 2 (55 / 29). Nothing outside the Catacombs and Jail reaches 50k at clvl 16.
- clvl 19-20: only Catacombs 3 and 4 still pay (V `act1-leveling-curve` section 2: Catacombs 3 pays 33 per kill at clvl 21, nothing at 22); Act 1 is a trap from there.

Including Act 2 (after Andariel, gate clvl 18 for the caster in the repo; `docs/research/farm-schedule-2026-12-05.md` section 4):
- clvl 12-14: Far Oasis (145 to 151), Maggot Lair 2 (120 to 131), Rocky Waste (116), Maggot Lair 1 (115 to 125), Dry Hills (103 to 104).
- clvl 16-18: Far Oasis (157), Maggot Lair 2 (141), Maggot Lair 1 (135), Rocky Waste (116), Dry Hills (105). Lost City per kill is higher still (231 at c12, 290 at c16) but I left it out of the grid because only four areas need Act 2 mlvl guesses; `areamon-act2.md` gives 3,147 XP/min at the model clear time, V population.
- Sewers 1-3 (about 75 to 79k/h) and Halls of the Dead 1-2 (50 to 65k/h, down to 26k at 18) are the safe-start options; Rocky Waste has full XP for a clvl 12-14 caster (mlvl 14, gap 0 to 2).

Reachability, which is not in the ranking (V from the repo): Act 2 opens only after Andariel; the Catacombs, Jail, Barracks and Cathedral are behind the Monastery road (Outer Cloister, mlvl up to 13) and the Tower Cellar behind the Black Marsh (`bot` route guards, `recert-time-budget` section 3). Tamoe, Pit 1-2, Hole 1-2 and the Underground Passages need no dungeon route past a field.

## 5. Community sources and how they compare (S)

- Maxroll general leveling (https://maxroll.gg/d2/resources/general-leveling, fetched 2026-12-11, V that it says this): for levels about 5 to 13-15 Tristram or Countess runs, from 13 to about 20 Tal Rasha's tomb runs in Act 2; it gives no XP/hour figures, only level brackets. The Countess run matches Tower Cellar 5 at 49 to 57k/h in my table; the Tristram run is the weakest of the three above clvl 12 here (18k at c16), which is a game-data fact about Tristram's level 5 to 9 monsters, not an opinion.
- A search-result snippet (not fetched in full, S): one guide names the Forgotten Tower under the Black Marsh as the best Act 1 solo XP place to clvl 18 (a hit from a web search; I could not open its page). The table disagrees above clvl 12: Tower Cellar 1-4 are 17 to 33k/h at the model rate (the lowest kill rate, 2.8 to 3.4 per minute) and 5 is 41 to 57k/h; the guide plausibly counts the Countess and the rune drops.
- Arreat Summit and the Diablo wiki XP charts give only the XP table and the gap penalty (matches section 1, not re-fetched; the gap table is V from game.exe here). No source I found gives a per-area XP/hour; the figures in section 3 are therefore ours and unvalidated against human play. Human runs often use bosses, party play (`/players` raises monster XP, S `xp-gold-trace.md` section 6) and Nightmare, none of which are modelled here.

## 6. The bot's rates (V, `docs/probes/recert-time-budget-2026-12-11.md` on branch agent/timebudget 862c3cfe6, seed 6112, 2,496 virtual minutes)

| area | bot XP/min (clvl) | bot XP/h | table XP/h at model rate (clvl) | bot / model |
|---|---|---|---|---|
| Blood Moor | 5.3 to 9.6 (clvl 13+) | 0.3 to 0.6k | 0k (c14) | pack bosses only |
| Black Marsh | 31 (17) | 1.9k | 11k (c16-18) | 0.17 |
| Stony Field | 32 (17) | 1.9k | 6k (c16-18) | 0.32 |
| Tower Cellar 1 | 340 (15-16, small n) | 20k | 22-28k (c14-16) | 0.7 to 0.9 |
| Tower Cellar 2 | up to 800 (small n) | 48k | 17-22k | above the model (small n, packs) |
| Barracks / Outer Cloister | 85 to 170 | 5 to 10k | 29 to 49k (c14-16) | 0.1 to 0.3 |
| Catacombs 1-3 | not measured (4 min inside) | | 57 to 98k | |
| whole run | 132 (mean, 329,416 XP) | 7.9k | | |

Other V rates, `act1-leveling-curve` 3.2 (earlier lab runs): Sorceress clvl 15-20 Catacombs 3 584 XP/min (35k/h) and Catacombs 2 602 (36k/h) against 98k and 74k modelled (ratio 0.36 to 0.49, kills 3.4/min vs 6.1); Burial Grounds 28/min (1.7k/h) vs 2k at c16; Black Marsh 70/min (4.2k/h) vs 11k; Paladin Catacombs 2 866/min (52k/h) = 0.7 of the model, so the model rate is about what a strong melee class gets and the caster gets 0.35 to 0.5 of it (S, from those two numbers). That ratio is why the table gives a range from 0.5x to 1.0x.

Conclusion: the bot's rate in the good areas is 35 to 70 percent of the model, in the poor fields it is the same order as the model (30 to 40 percent); a human's 5 to 10x (the brief's guess) fits only Act 2 (Far Oasis 157k/h at best versus the bot's whole-run 7.9k/h, 20x, of which about 3x is area and 6x kill rate, ESTIMATE).

## 7. Which areas does FarmBand pick at clvl 13-18, and is it consistent?

Data (V): `internal/plandata/farmband.json`, caster family, Normal: Blood Moor 1-4, Cold Plains 5-8, Caves 6-9, Stony Field 8-12, Tamoe/Black Marsh/Dark Wood 9-13, a Cold Plains gold errand 5-13 (lowGold), Catacombs 3/2/1 (areas 36,35,34) 13-21. Act 2 not banded (shipped rows from clvl 18, `farm-schedule` section 4).

- At clvl 13 the band is Tamoe (63 XP/kill; 54 to 72k/h at the model rate) or Catacombs 3; at clvl 14-18 it is the Catacombs only. Against the table that is correct for Act 1: Catacombs 3, 2, 1 are ranks 1, 2, 3 at clvl 14 and 16 (98, 75, 59k/h); Tamoe is rank 3 to 6 at clvl 10-14, which is why the band ends at 13.
- Consistent: Catacombs for 13-21 is the best Act 1 choice at clvl 14-17, and the 13-21 upper bound is right only to about clvl 19 (Catacombs 1-2 fall to 35-46k/h at clvl 18, 15-20k at clvl 19+; Catacombs 3 holds longer). Act 2 beats it by 1.5x from clvl 12 and 3x at clvl 18-20 (Catacombs 1/2) once Andariel is dead.
- Mismatches:
  1. **Blood Moor at clvl 13+ (biggest)**: the recert run spent 575 minutes there at 5.8 XP/min. The table gives 0 XP/kill (mlvl 1, 12+ levels below the hero). It is not a FarmBand pick: it is the lean-hero poverty fallback (`recert-time-budget` section 3, `internal/bot/povertyfarm.go` and `leveling.go:232-251`). The band system never runs for those minutes.
  2. **Fallback to Black Marsh/Stony Field at clvl 14-17** when the Catacombs are guard-closed: the picker "chose 6" (Black Marsh) 62 times at clvl 16-17 (V `recert-time-budget` section 3) at 31 XP/min, 1.9k/h. The table says Black Marsh pays 11k/h at best at c16 and Stony Field 6k/h, so those picks are 2 to 5x below the best fields that need no Monastery road: Tamoe (37k/h at c16, 54k at c14) and Pit 2 (32k at c16, 42k at c14), Hole 2 (15k at c16, 29k at c14). Tamoe's band ends at 13, and Pit and Hole are in no band (areas 12, 16, 11, 15 are absent from `farmband.json`), so no in-band area exists for clvl 14-18 except the Catacombs. A fallback band "Tamoe, Pit 2" for clvl 14-17 when the Catacombs are closed would be a data-only change (build-neutral, caster family).
  3. **Black Marsh / Dark Wood / Stony Field kept for clvl 9-13**: in-band but weak from clvl 12 (Dark Wood 44k at c12 but 26k at c14, 9k at c16). Tamoe first (72k at c12) is right in the data's order (Tamoe, Black Marsh, Dark Wood); the order of `areas` in the band is "7,6,5", consistent with the table.
  4. **Gold errand at Cold Plains 5-13**: Cold Plains pays 249 to 498 gold/h in plain drops (the lowest of any field except Blood Moor); Dark Wood (1,014 to 2,029), Tamoe (1,278 to 2,556) or Pit 2 (677 to 1,355) are 3 to 8x better for plain-drop gold. The band tag is U in the data (`gold_cairn`, "no measured gold rate"); the Stony Field cairn (Rakanishu) is a quest-and-item gold source I did not quantify.
  5. **Catacombs top-3 is Catacombs 3, then 2, 1 (area ids 36,35,34 in that order)**: right (Cat 3 first, 98 vs 75 vs 59k/h), but the repo's measured ranks differ by kill rate: Cat 3 yields 3.4 kills/min for a caster against a 6.1 model, so Cat 2 (about 7 kills/min at 0.5x to 1.0x) is practically equal (36k vs 35k/h measured). No change needed.
- Biggest overall: the band stops at clvl 13 for every in-reach field and the Catacombs are the only band after that, so when the Monastery road is closed the bot has no band, falls back to the field picker or Blood Moor lean mode, and loses 2 to 5x (Black Marsh) or 20x (Blood Moor) against the Tamoe/Pit alternative.

## 8. Limits and open points

- The kill rates are not measured per area by us except as in section 6; the 0.5x to 1.0x range is an estimate anchored on three numbers. XP/h in the table could be off by 2x either way.
- Monster-level means above clvl 16 hide the mix of levels; read the c18 column as a trend, not a value.
- Act 2 numbers assume a clvl 12+ caster can survive those areas; no run exists (`act1-leveling-curve` section 4, U). Danger (resist penalty, phys immunes, Act 2 Normal has none of the Nightmare penalty) is not in the ranking.
- Gold: plain drops only. Item sale value, magic/rare drops, champion packs and gold-find gear are not modelled; `docs/sme/economy-data.md` may hold item-price data (not read for this file).
- Not done: Tristram, Tal Rasha tombs and Arcane Sanctuary per-hour rows; per-area kill-rate measurement from a played Sorceress (a Proving Ground row with the seed set and zero writes would give it).
