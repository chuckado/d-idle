# Why the Catacombs stay closed at clvl 14-18: the road guard, the recert logs, a counterfactual (2026-12-11)

> status: current, docs only (card roadguard, task 65205; the brief asked for id 65700, `new_task.py` gave the next free id). No code, no game, no run. Classic 1.14d Normal, Sorceress `sololeveling_sorceress_leveling`. Tags: V = read this session from the named file:line or counted from the named log (one script over the six drain folders, not committed); S = derived by me from V data, method stated; ESTIMATE = my model; U = unverified. Inputs: the six Sorceress recert drain folders of the night of 2026-12-11 (seeds 6110 to 6115, engine pin `e882f88b`, `bot.log` per seed, 74 to 245 MB each; 6111 was killed early at clvl 15, so it is listed but kept out of the totals), `docs/sme/xp-reconcile-2026-12-11.md` (XP table, branch agent/xpreconcile), `docs/probes/recert-time-budget-2026-12-11.md` (branch agent/timebudget). Analysis for the owner: options with trade-offs, no code proposed.

## 0. Answer first

1. **The "guard-closed" Catacombs are mostly a potion-count refusal, and the potion count is mostly a gold problem.** At clvl >= 14 the farm picker's own guard line named `route=N healing potions < M` on 89 percent of the picks where it named a route reason at all (616 of 689) (section 2). The hero held a median of 2 potions and 20 to 30 gold at those moments (section 3).
2. **The floor is not the "4 healing" in the docs.** At clvl 10 to 15 the road floor read `< 3` (profile 4 less 1 for the clamped belt), and from clvl 16 it reads `< 5`: the road guard switches to the Andariel supply profile (8 healing, clamped, less 1) two levels below the Andariel gate (`internal/bot/routeguard.go:568`, `internal/bot/actgate.go:163`). V from the picker lines of all six seeds (section 1.3). So a clvl 16 to 17 hero that holds 4 potions is closed for a road it could walk at clvl 15 with 3.
3. **Relaxing potions alone would not by itself put the hero in the Catacombs.** Even while the guard was open, the hero spent 9 of 1,545 leveling minutes (0.6 percent) in Catacombs 1 to 4 at clvl >= 14, because the picked Catacombs level is then refused by the reachability rule (`N hops and no activated waypoint on the way`, 160 times in six seeds) or the walk chickens at the Cloister or Barracks (383 road chickens, section 4). Three blockers stack: kit, reachability, the road itself.
4. **Deaths on the road are not a kit problem in these logs.** 10 Barracks deaths and 2 on Tamoe at clvl >= 14, almost all with 3 to 4 healing potions in the belt and all while the quest board or the tapper walked the road, not the farm picker (section 5). A looser potion floor does not make that number worse by itself; it is a different risk (section 6).

## 1. What the guard requires (V, code)

### 1.1 The guard chain (Normal only, `task.TryActive()` and the owner's try anyway bypass it)

| # | condition | where | value now | what closes |
|---|---|---|---|---|
| 1 | level floor: clvl, with or without a living merc | `internal/task/route.go:214` (`routeFloor`), knobs `route.monasteryMinLevel` and `...Merc` at `internal/env/tuning_route.go:58` (default 10 / 10, `docs/knobs.md:485-486`) | 10 | Tamoe (7) and 26-37; never closed at clvl >= 14 in the logs (no `clvl N < 10` text at level >= 14) |
| 2 | Barracks floor: class level (`route.barracksMinLevelCaster`, 11) | `internal/task/route.go:33-42` (`BarracksWhy`), `internal/bot/routeguard.go:269` | 11; max-life rule off (0) | areas 28-37 |
| 3 | kit: healing potions in belt plus pack | `internal/task/route.go:269` (`kitWhyAt`), floor from `KitHealingFloor` (`:366`: plan minimum less slack less relax) | 3 at clvl 10-15, 5 at clvl 16-17 (section 1.3) | `route=N healing potions < M` |
| 4 | kit: a town portal (tome) | `kitWhyAt` `!w.HasTP` | tome present | `route=no town portal`; with `TPKnown`, charges below 2 (`routePortals`) |
| 5 | kit: caster mana potions | `kitWhyAt`, `routeMana 2`, fitted down by `fitMana` (`:310`) | 2 or the pool's need | `route=N mana potions < 2 (caster)` |
| 6 | the order of the test | `kitWhyAt`: potions, then portal, then charges, then mana, one message | | the log shows only the first failing line |
| 7 | self-heal | `route.kitRelaxMin` (30 game minutes, `docs/knobs.md:502`; `internal/bot/kitrelax.go`) | forgives one potion after 30 minutes below the floor | logged `kit self-heal`: 9, 0, 9, 8, 5, 3 times in the six seeds |
| 8 | Andariel boss gate (Catacombs 4 only, 37) | `internal/bot/routeguard.go:318` (`bossGate`) | `bossgate=Catacombs Level 4` on every pick | excludes area 37 only |
| 9 | stale pack: the area the hero fled from | `routeguard.go:320` (`stalePackArea`) | | one area at a time (`stalepack=24`, `=17`); 34-37 in 47 picks |

The picker applies 1 to 6 as one test per pick: `internal/bot/routeguard.go:342-346` adds every area of `task.RouteGuarded` (`internal/task/route.go:24-26`: area 7 and 26-37) to the exclude set when `routeGuardWhy` is non-empty. Tamoe Highland is therefore closed by the same potion count as the Catacombs; the held Tamoe/Pit 2 row of card 59911 never fires when the guard is the reason (xpreconcile section 6, V).

A hero already on the road gets the halved floors (`RouteLeaveWhy`, `internal/task/route.go:331`; `mid` in `kitWhyAt`). The hop check on a walk uses `hopGuardWhy` (`routeguard.go:259`).

### 1.2 Other rows that can refuse the Catacombs after the picker says open (V, `internal/plandata/admission.json`)

These are the admit rows that produce the step refusal `needs_gold_farm` and `not ready: ...` seen thousands of times per seed:

- `kitFloor`: `potionsBelow 4` from clvl 8, one tier (2 potions open 2 fields, from clvl 10 a field far below the hero) (`admission.json:31-33`), evidence "single incident: needs seed set (Questy 2026-11-26 poverty deadlock: 3 potions, gold 14, only Blood Moor open at 1.4 gold per minute, 106 refusals)".
- `lean`: `potionsBelow 4`, `entryLifePct 60` (`admission.json:34`), "single incident: needs seed set" (the Questy 90/176 incident).
- `poverty`: `noPotionGap 3`, `fromLevel 8`, "single incident: needs seed set" (`admission.json:30`).
- `questWalk`: clvl 5 to 15, 2 healing and 1 portal to leave town for a quest walk (`admission.json:29`).

Only the last four are the "single incident: needs seed set" rows of the brief; the Monastery road kit (rows 3 to 5 above) is a different source (section 2). No `fullKit` number lives in `admission.json`: `FullKit` is a flag of the level plan (`internal/bot/plan.go:521`, "full belt and a town portal"), which lets steps with `KitLvl` above the level pass (`plan.go:605`).

### 1.3 The floor value by clvl (V, all picker lines of the six seeds that carry a `route=` text)

`task.KitPlan` replaces the 4-potion constant at stage 2 of `town.plan` and under the quest board (`routeguard.go:522-545`). It asks the supply planner for the profile `monastery_road` (4 healing, 2 portal, 2 mana; `internal/supply/profiles.json:5`) or, when `andarielKitOn` is true (`routeguard.go:568`: clvl >= `andarielKitFrom` - 2 and Andariel not killed, no `andarielHold`), the profile `andariel` (8 healing, 1 portal, 3 mana, 3,000 gold carried; `profiles.json:10`), clamped to what the belt can hold, less 1 when clamped.

Counts of the `route=N healing potions < M` text by the hero's clvl at the pick (all six seeds):

| clvl | floor M | picker lines |
|---|---|---|
| 10 to 15 | 3 (2 at clvl 13, once) | 3+7+35+93+82+232 = 452 |
| 16 | 5 (3 or 4 in 4 lines) | 185 |
| 17 | 5 (4 in 2 lines) | 124 |

So the clvl 16 to 17 hero faces the Andariel kit at the road gate (S: the profile switch is the only code path that raises the floor; the clamp to 6 and the less-1 slack I read at `routeguard.go:540-543`, not verified against a plan dump). The road kit constants themselves are tagged "U: judgment" (`internal/task/route.go:196-204`) and the register row A21 calls them REPLACE/UNKNOWN (`docs/research/gates-A-roads-campaign-2026-12-08.md`, row A21).

## 2. Why it is there: who decided (V where cited)

- **The road guard itself**: SME decision EXP after the test hero Soaky died three times on the Monastery road (Barracks stretch); written in `docs/sme/play-safety.md:156`, implemented as `route.monasteryMinLevel` 20, areas 7 and 26-37, "open with a living merc or clvl >= 20 plus kit of 4 healing, a portal, mana for casters". V: the incident is quoted in the register row A20 (`docs/research/gates-A-roads-campaign-2026-12-08.md`, "S: Soaky died 3 times on the Barracks stretch").
- **The level floor then moved twice**: 16 / 14 as an ADR 0011 interim (`docs/adr/0011-readiness-power-vs-danger.md`, accepted 2026-10-31 in grill 0003), 10 / 10 by the user's recalibration of 2026-11-24 ("a human kills Andariel at clvl 9 to 10", `docs/probes/andariel-gate-recalibration-2026-11-24.md`). The kit part (4 healing, 2 portals, mana) did not move.
- **The kit constants**: `routeHealing 4`, `routePortals 2`, `routeMana 2` carry the comment "U: judgment" (`internal/task/route.go:196`). The register calls them A21: two measured failures of the guard itself (114 to 122 town/field loops of a clvl 19-20 Paladin with 2,700 gold on `healing potions < 5`, commit 7238f5346 message, patched by `kitRelaxMin` and the leave halving). Same register: A20 "KEEP provisionally", A21 "REPLACE/UNKNOWN".
- **The `admission.json` rows** (`kitFloor`, `lean`, `poverty`, `questWalk`) all say `evidence: 1`, "single incident: needs seed set"; their header says "A floor changes only with the margin model or a seed set, never one death (P10)" (`admission.json:2`). No death record or seed set backs the potion counts; the Questy incident (a clvl 8 to 12 hero, 3 potions, 14 gold, 106 refusals) was a deadlock of the rule, not a death on the road.
- **Prior art**: the register notes that SoloLeveling and Kolbot-SoloPlay have no level or life gate on the Act 2 roads (S, `route.roadFloorsOff` knob text, `docs/knobs.md:504`); I did not check either bot for a potion gate on the Monastery road (U).

## 3. In the logs: how often the guard was closed, and why (V counts, S time-weighting)

Method: per seed, `farm picker` lines at level >= 14 (987 over the six seeds, one per pick; guard text in `guards`), and `minute` lines (one per virtual minute, 9,218 at clvl >= 14, 298 of them 6111). The state of a minute is the last picker line before it (a pick happens at every leveling decision, so the state is stale during a quest walk). "Leveling minute" = step `Fighting in <area>` or `Level up to N` (the board hold). Hero values are from the nearest `minute` line before the pick.

### 3.1 Picker lines at clvl >= 14, by the road verdict

| seed | clvl >= 14 minutes | picks | open | closed on potions | on portal | on mana |
|---|---|---|---|---|---|---|
| 6110 | 1,735 | 223 | 58 | 145 | 15 | 5 |
| 6111 (valid to about 3 h) | 298 | 34 | 19 | 13 | 2 | 0 |
| 6112 | 1,938 | 174 | 26 | 146 | 0 | 2 |
| 6113 | 2,276 | 191 | 52 | 126 | 3 | 10 |
| 6114 | 1,582 | 192 | 78 | 102 | 8 | 4 |
| 6115 | 1,389 | 173 | 50 | 97 | 19 | 7 |
| total (5 seeds, without 6111) | 8,920 | 953 | 264 | 616 | 45 | 28 |

Potions are 65 percent of all picks, 89 percent of the closed ones (616 of 689). The portal condition (no tome or no charges) is 7 percent of the closed picks, the mana condition 4 percent. `level` and `barracks` never appear at clvl >= 14. `bossgate=Catacombs Level 4` is on every line and closes only area 37.

### 3.2 Minutes at clvl >= 14, time-weighted (five seeds, without 6111)

Leveling minutes by the last picker state (S):

| state | minutes | share | XP per minute |
|---|---|---|---|
| closed on potions | 3,033 | 59 percent | 37 |
| open | 1,545 | 30 | 77 |
| closed on mana | 323 | 6 | 56 |
| closed on portal | 199 | 4 | 89 |
| total leveling | 5,100 | | |

Per seed, closed-on-potions leveling minutes: 6110 685, 6112 821, 6113 808, 6114 438, 6115 281. In wall terms (4.4 to 6.0 virtual minutes per wall minute, `recert-time-budget` section 4) that is about 2.5 to 3 wall hours per seed of an eight and a half hour window. Another 849 + 523 town minutes and 1,552 + 731 quest-walk minutes are not leveling picks and are left out (the quest chunks run on the board's own gates, section 5).

### 3.3 What the hero held when the road was closed (V, median at the pick)

| picker state | picks | healing potions | gold | has a tome | max life |
|---|---|---|---|---|---|
| closed on potions | 616 | 1 to 2 (mean 1.5 to 1.8) | 20 to 28 | 39 to 74 percent | 150 to 157 |
| closed on portal | 45 | 3 to 4 | 7 to 32 | 0 percent | 143 to 155 |
| closed on mana | 28 | 3 to 5 | 5 to 57 | 50 to 100 percent | 145 to 157 |
| open | 264 | 3 to 4 | 49 to 388 | 85 to 100 percent | 143 to 150 |

The hero is poor and out of potions, not marginally short: the median potion count is one or two against a floor of three or five, with 20 to 30 gold. Gold is the blocker behind the potion count. Step refusals in seed 6112 (V, `need` and `why` text, whole run): `kit trip held back: healing potions N/N missing, gold below the price` 308 times, with mana missing 134, with a town portal missing 54, `town portal missing, gold below the price` 30, and `not ready: route/tower guard (N healing potions < N); needs N more gold for healing` 297 times. `needs_gold_farm` refusals: 2,185 / 180 / 2,041 / 2,360 / 1,685 / 2,088 (6110 to 6115); `not ready: route guard` lines: 861 / 93 / 549 / 842 / 606 / 640. Poverty mode switched on 59 / 5 / 45 / 49 / 38 / 51 times. About 90 percent of the hero's income goes to potions and portals (recert-time-budget section 3, S); the potion price falls behind the potion drink rate at clvl 14+ (potionsUsed above 1,000 in 6112 at clvl 15, V `minute` line).

### 3.4 Open does not mean Catacombs (V)

At clvl >= 14 in the five seeds, 173 picks with the road open chose Catacombs 1 to 3 (areas 34 to 36). What happened until the next pick: 112 left the hero nowhere near the road, 17 only on Tamoe, 42 on the Monastery road (26-33) and 2 in the Catacombs. Spent in the Catacombs 34-37 at clvl >= 14: 9 minutes in all (6112 3, 6113 1, 6115 5; 6110 and 6114 zero), 7 + 1 + 6 zone entries. The picker's own follow-up line explains most of the 112: `leveling target not reachable, picking another ... "<N> hops and no activated waypoint on the way (<M> to walk)"` for Catacombs 1, 2 or 3 (`internal/bot/task.go:1384` `walkableHops = 5`, check at `:1443`). Counts for any Catacombs target: 67 / 13 / 12 / 42 / 54 / 47 (6110 to 6115); of those the waypoint text is 45 / 13 / 1 / 31 / 40 / 29 (159 in all), the rest are route-guard refusals during the same call. Typical text: `17 hops ... (8 to walk)`, `18 hops ... (12 to walk)`: the hero has no activated waypoint within 5 hops of the Catacombs (U why: it has entered the Outer Cloister 75 to 229 times per seed but each visit ends in a chicken or a walk-out, so the Cloister and Inner Cloister waypoints may not be active; I did not trace waypoint activation).

## 4. Counterfactual: what relaxing one condition gives (ESTIMATE on V counts)

Inputs (V unless marked): 3,033 leveling minutes closed on potions in five seeds, 607 per seed; the hero's measured XP/min in those minutes 37; in open minutes 77 (fields, almost never the Catacombs, section 3.4). XP/min in the Catacombs from the XP table of xpreconcile (model rates at clvl 14 to 17: Catacombs 1 57 to 51k/h, 2 75 to 67k/h, 3 95k/h) times the realistic fraction of the model (0.2 / 0.35 / 0.5, xpreconcile section 3, ESTIMATE, no measured bot number in the Catacombs): about 190 / 330 / 475 XP per minute for Catacombs 1 to 3 combined. Measured anchors: Tower Cellar 1 to 2 at clvl 15 to 17 earned 340 to 800 XP/min (V, recert-time-budget 1b, small n); a played Sorceress earned 35 to 36k/h in Catacombs 2 to 3 (S, xpreconcile section 3; 590 XP/min).

| case | what changes | extra XP per seed (607 minutes) | vs the shortfall to clvl 18 (344,008 XP, V `internal/telemetry/exp.go:8`) |
|---|---|---|---|
| A. potion floor off (or gold solved), nothing else | the 607 minutes behave like the open minutes: 77 instead of 37 XP/min, about 0.6 percent in the Catacombs | +24k XP (+40 XP/min) | 6112 was 14.6k short, 6113 12.8k: both reach clvl 18 earlier; 6110 (52k), 6114 (114k), 6115 (122k) do not |
| B. A plus the Catacombs become reachable and walkable (waypoints, road) so half the freed minutes are inside | 300 minutes at 190 / 330 / 475 XP/min instead of 37 | +46k / +88k / +131k XP | closes 6110; at 0.35 to 0.5 also 6114 (114k) and about 6115 |
| C. B with all 607 minutes inside | | +93k / +178k / +266k XP | upper bound, not planning |

The XP per minute of the closed state is a measured number (37, from 3,033 minutes, wall-clock behaviour of a poor hero in Blood Moor, Black Marsh and Stony Field). The Catacombs numbers are not: no bot minute in the Catacombs at clvl >= 14 exists (9 minutes, all arrivals and exits). Caveats on B and C: Catacombs 1 to 3 monsters are level 11 to 12; the XP per kill falls with the hero's level (Catacombs 1: 149 at clvl 16, 132 at 17, 115 at 18), and the bot's measured kill rate can be worse than 0.2 of the model (Black Marsh at clvl 17: 0.22). The table counts only the leveling minutes; road time itself (walk, chickens) comes out of the freed minutes. One more real effect: gold. The Catacombs drop more than the fields; I do not have a gold per minute number for the bot there (U).

Gold route (ESTIMATE): the same 607 minutes need about 300 to 500 more gold per seed-hour to afford the kit at the potion price the log shows; I did not measure the potion price (U). The seed-level fact is the median 20 to 30 gold at the closed picks and 49 to 388 when open (3.3).

## 5. Deaths and chickens on the road (V)

| seed | road deaths at clvl >= 14 (area, clvl) | road chickens at clvl >= 14 (areas 26-33 / Tamoe) | Barracks arrivals | doing |
|---|---|---|---|---|
| 6110 | Tamoe (14), Barracks (15) | 6 / 54 | 9 | "Going to town (portal cast retry)" both, belt 1 and 2 potions |
| 6111 | 0 | 1 / 5 | 0 | |
| 6112 | 0 (one at clvl 13 in the Outer Cloister, Black Rogue) | 93 / 0 | 114 | |
| 6113 | Barracks x4 (14, 14, 15, 15) | 108 / 4 | 137 | "Quest: travelling (Go to Catacombs level 4)", belt 2 to 4 |
| 6114 | Barracks x3 (14, 15, 16; one while retrieving the corpse) | 120 / 6 | 230 | same |
| 6115 | Tamoe (14), Barracks x2 (15) | 55 / 4 | 64 | `Quest: travelling (Go to the Barracks / Catacombs level 4)` |

- Total at clvl >= 14: 10 Barracks and 2 Tamoe deaths, about 554 Barracks arrivals (but those are mostly chicken-and-re-enter loops, so about 1.8 deaths per 100 arrivals is an upper bound on a per-arrival rate and not a per-walk one), 383 chickens on areas 26-33 and 73 on Tamoe. Two further deaths of seed 6114 and 6115 were in Tower Cellar 2 and Black Marsh (not the road).
- All 12 road deaths happened while a quest chunk was walking (`Quest: travelling (...)`) or a town trip was in progress, not on a farm-picker pick. In the 9 autopsies that state it, the belt held 2 to 4 healing potions (the guard's own floor: the kit was met or nearly). At least three autopsies say `BUG: N healing potions in the belt and none drunk in the last minute (18 to 38 s in the field, 0 s under the drink line)` (6113 once, 6114 once, 6115 once): the hero died with potions undrunk, which is a combat-potion matter (register C), not a road-guard matter.
- Killers: Devilkin, Black Rogue, Shadow Bender, Death Clan, Champion Black Rogue, Bone Mage (all Barracks / Outer Cloister, monster levels about 9 to 13), Mind Dancer on Tamoe. With 10 to 36 hostiles within range at death.
- Who gets in: the quest chunks (Malus, Andariel) walk the road on the board's own gates (potions 6 in `actgates.json`, a different floor; `recert-time-budget` section 2: all three chunks tapped as `start`, never `try`), so the road is walked by the tapper in spite of the picker's closed guard: 1,552 plus 731 quest-walk minutes at clvl >= 14. Hence the same hero is "guard-closed" for the picker and "road walker" for the board in the same hour.

## 6. Options with trade-offs (no code, owner's choice)

Ordered from smallest. "Needs seed set" per `admission.json:2` for any of the numbers.

1. **Hold the road floor at the road profile after clvl 16 (do not switch to the Andariel kit for the road).** Effect: the clvl 16 to 17 floor falls from 5 to 3 (309 of the 629 picker lines that name a potion floor, 49 percent, are at clvl 16 to 17). Risk: the Andariel kit is meant to be bought before the Andariel attempt; the shop would still buy it (profile unchanged), only the road gate would stop asking for it. Cost: low; does not touch clvl 14 to 15, where the floor is already 3 and the hero holds 1 to 2.
2. **Lower the road potion floor to the Den profile (2) or keep 3 but count the belt plus the potions bought in the same town visit.** Effect: converts closed picks where the hero holds 1 to 2 potions only if gold allows buying them; I could not tell from the logs how many of the 616 would then pass (median holdings 1 to 2 against 20 to 30 gold, so a floor of 2 still blocks a share, U). Risk: the Questy-type deadlock rows exist for exactly that hero; no death record backs the number 4, no death record argues against 2.
3. **Shorten `route.kitRelaxMin` (30 game minutes).** The self-heal ran 9 / 0 / 9 / 8 / 5 / 3 times but at clvl 15 only forgave one potion (`2 healing potions < 3 ... the road floor is now 2`); the hero stays closed when it holds 0 to 1. Little effect for a hero at 20 gold.
4. **Fix the gold side instead of the floor**: the purse is the blocker (section 3.3). Options with their own owner questions: sell more loot before the kit trip, spend on potions before mana and the Andariel carry (`gold_carry 3000` is in the `andariel` profile), buy the portal scroll first (portal is 7 percent of the closed picks). This keeps every floor and shortens the closed spells; it is the register's REPLACE/UNKNOWN row A21 (loops "patched twice") from the other side.
5. **Open the guard for the farm picker only when the hero is already inside (use the halved floors of `RouteLeaveWhy` for a pick whose target is on the road)**: the halved floor (2 at floor 4 to 5, 1 to 2 at floor 3) is already the rule for a hero standing on the road; the picker uses the full floor. Effect: more picks, same exposure as the quest walk. Risk: the leave rule was added because of a walk-home loop; applying it to entry brings the loop back at clvl 14 to 15 when the kit is thin.
6. **Fix reachability (waypoints) independently of the kit.** 159 refusals say the Catacombs are 8 to 12 hops from the nearest active waypoint; as long as that stands, a looser kit adds nothing (section 3.4, case A). It needs the Outer Cloister, Inner Cloister and Catacombs 2 waypoints activated on a successful earlier walk (a quest-side or picker-side step: U, not examined) or a higher `walkableHops`. Risk of `walkableHops` 5 to 12: a long walk through the Cloister under chicken pressure (383 road chickens).
7. **Leave it and raise the economy instead**: sections 3 and 5 say the cause is the purse and the road is not safe for a clvl 14 to 16 Sorceress with a thin belt either (10 Barracks deaths). The gain of options 1 to 6 would partly come back as deaths; the 10 deaths were with the quest chunks and a kit of 2 to 4, so the same walk with a kit of 3 would not be worse than that, but a Barracks death costs the corpse run and an XP penalty (no number here).

What each option risks, in one line each: 1 and 2 more road time with a thin belt; 3 negligible; 4 slower to clear the closed spell if gold is the root, no road risk added; 5 the walk-home loop; 6 more Cloister time; 7 nothing but stays at 42 XP/min.

## 7. Open points and dead ends

- No measured bot XP/min in Catacombs 1 to 3 at clvl >= 14 exists; section 4 B and C are model, not run. A Proving Ground row with zero setup writes at clvl 14 to 16 and a fixed kit is the missing input.
- The guard text at the pick is the farm picker's; the step layer (admit) may refuse for other reasons at the same moment (`needs_gold_farm` 2,000 per seed). I did not attribute each minute to one of them; section 3.2 uses the picker's state only (S).
- Why the waypoint is missing (3.4) was not traced; seeds 6112 and 6113 had 114 to 138 Outer Cloister entries each and may still lack the Inner Cloister waypoint.
- The wall-clock conversion (4.4 to 6.0 virtual minutes per wall minute) is from recert-time-budget, not re-measured; 6111 is excluded from the totals but included in the per-seed rows.
- Dead end: the `fullKit` and "fullKit/kitFloor numbers in admission.json" of the brief: `admission.json` has `kitFloor` and `lean` only; `FullKit` is a runtime flag (`internal/bot/plan.go:521`).
- Leak check: no names, hosts or paths of the owner appear here; the run folders are named by their scenario id and seed only.
