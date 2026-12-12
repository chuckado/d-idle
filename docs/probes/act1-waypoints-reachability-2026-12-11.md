# Why the Act 1 waypoints are missing at clvl 14-18, and what the Catacombs reachability check needs (2026-12-11)

> status: current, docs only (card waypoints, task 65210; the brief asked for 66200, `new_task.py` reserved the next free id). No code, no game, no run. Classic 1.14d Normal, Sorceress `sololeveling_sorceress_leveling`. Follow-up to `docs/probes/road-guard-catacombs-2026-12-11.md` (branch agent/roadguard, commit 540416827). Tags: V = read this session from the named file:line or counted from the named log by one throwaway script over the six `bot.log` files of the recert drain of 2026-12-10/11 (seeds 6110 to 6115, engine pin `e882f88b`; script not committed); S = derived from V data, method stated; ESTIMATE = my model; U = unverified. Seed 6111 was killed early (clvl 15) and is left out of the chicken counts.

## 0. Answer first

1. **The check is `Runner.unreachable` (`internal/bot/task.go:1416`).** It refuses a pick when the longest stretch the hero must walk between active waypoints (town counts) is above `walkableHops` = 5 (`task.go:1384`, check `:1442`). It needs no single waypoint known; it needs the walk from the nearest active waypoint to the Catacombs level to be 5 hops or fewer. For Catacombs 1 to 3 that means the Inner Cloister waypoint (area 32) must be active, nothing less works (section 1.2).
2. **Only Inner Cloister (32) matters, and only 3 of 6 heroes ever had it.** Active at clvl 13 (6112), 15 (6115) and 16 (6113); never in 6110, 6111, 6114. Outer Cloister (27) was active in 4 of 6 (clvl 13 to 15). Jail 1 (29) and Catacombs 2 (35) were never activated in any seed (no log line) (section 2).
3. **The refusal text disappears the moment 32 is active.** Catacombs reachability refusals at clvl >= 14: 42, 13, 1, 25, 33, 23 (6110 to 6115); in 6112, 6113 and 6115 every one of them is before the Inner Cloister activation, after it there is 1, 0 and 0 (section 2.3, V).
4. **Nothing in the bot is designed to activate 27, 29, 32 or 35.** The quest board has an "Activate waypoint" step only for Cold Plains, Dark Wood and Black Marsh (`internal/task/act1.go:180,193,250,299,318,332`). 27 and 32 were touched "in passing" while a quest chunk walked the road, which needs the waypoint within 70 subtiles of where the hero stands and no hostile within 30 (`internal/bot/waypoints.go:33,139`). On the road the hero is usually fighting or fleeing (section 3).
5. **Getting 32 active is not enough.** The three seeds that had it chose the Catacombs on 24 picks after the activation and spent 9 leveling minutes there in all: the walk Inner Cloister to Cathedral to Catacombs 1 chickens (71 Cathedral chickens, section 4) and the kit guard still closes most picks (section 5).

## 1. The check, exactly

### 1.1 Code (V)

- `unreachable` (`internal/bot/task.go:1416-1447`): route from the current area (`Mover.Route`, `:1421`), then `routeAllowed` (guarded or banned areas on the way, `:1425`), then: 3 hops or fewer pass (`walkable`, `:1429`), else `longestWalk(cur, hops, wp, jumpOK, minJump)` must be at most `walkableHops` (`:1442`). Message: `"<N> hops and no activated waypoint on the way (<M> to walk)"` (`:1443`), logged as `leveling target not reachable, picking another` and the pick is skipped for the nav-skip time (`:1212-1219`).
- `wp(a)` is `w.WPs[a] || IsTown(a)` (`:1436`). `w.WPs` merges three sources: the quest/waypoint bits of the game memory (`Quests.Read(...).WPs`, `task.go:410-414`; bit order in `internal/d2/questmem.go:108`), what the task layer activated (`l.task.wp`, `:422-426`) and what the runner touched itself (`l.wp.touched`, `:431-435`). It is therefore the game's own state, not a bot guess (S: the memory source is read only when a reader is wired, `World` falls back to the other two).
- `longestWalk` (`task.go:1392`): path = current area plus hops; `first` = first index that is a waypoint (the current area counts), `last` = the last later waypoint a jump may land on (jump skips at least `minJump` = max(2, `nav.wpMinDistance` 2) hops, `internal/env/tuning_nav.go:55`); result = max(walk before `first`, walk after `last`). With no valid jump the whole route is walked.
- The Normal Act 1 waypoint set is `internal/plandata/areas.json:804` ("1": areas 1, 3, 4, 5, 6, 27, 29, 32, 35 = Rogue Encampment, Cold Plains, Stony Field, Dark Wood, Black Marsh, Outer Cloister, Jail 1, Inner Cloister, Catacombs 2). Blood Moor and Tamoe Highland have none (V: absent from the list).

### 1.2 What each Catacombs pick needs (S: counted along the path Rogue Encampment, Blood Moor, Cold Plains, Stony Field, Dark Wood, Black Marsh, Tamoe, Monastery Gate, Outer Cloister, Barracks, Jail 1 to 3, Inner Cloister, Cathedral, Catacombs 1 to 3)

| last active waypoint on the path | walk after the jump to Catacombs 1 / 2 / 3 | passes (limit 5)? |
|---|---|---|
| Black Marsh (6) | 10 / 11 / 12 | no |
| Outer Cloister (27) | 7 / 8 / 9 | no |
| Jail 1 (29) | 5 / 6 / 7 (Jail 1, Jail 2, Jail 3, Inner Cloister, Cathedral, Catacombs 1) | Catacombs 1 only |
| Inner Cloister (32) | 2 / 3 / 4 | yes |

The "walk" numbers in the logged refusal text match exactly: 10/11/12 with only Black Marsh (6110, 6111), 7/8/9 with Outer Cloister (6113, 6114 after clvl 14; the pairs `(15,7) (16,7) (17,8) (18,9)` in the counts) (V: the `hops/walk` pairs per seed, same script). The brief's list "Cold Plains, Stony Field, Dark Wood, Black Marsh, Outer Cloister, Jail 1, Inner Cloister, Catacombs 2" is not required whole: one waypoint on the road, the Inner Cloister, is enough for Catacombs 1 to 3; the Catacombs 2 waypoint (35) is only the way back down to the Andariel level (not asked by this check).

## 2. Which waypoints the heroes had (V, log lines)

### 2.1 Method

Two log lines show a first activation: `wp: activated <id>` with `name` and `how":"in passing"` (the hook, `waypoints.go:152`: first touch this run in Normal) and `wp: activated` with `area` and `clicks` (`internal/nav/waypoint.go:115`: the hero walked to a waypoint and opened its panel for the first time, from the quest step or a waypoint trip). Waypoints already set in the save are not logged (U: the fresh recert heroes start with none; "cheats.jsonl" is a 261 byte file per seed and I did not read it). Times are EST, clvl is the last `minute` line before the event.

### 2.2 Table

| seed | Cold Plains 3 / Stony 4 / Dark Wood 5 / Black Marsh 6 | Outer Cloister 27 | Jail 1 29 | Inner Cloister 32 | Catacombs 2 35 |
|---|---|---|---|---|---|
| 6110 | all four by clvl 13 (4 at clvl 10, 3 at 12, 5 and 6 at 13) | never | never | never | never |
| 6111 | 4 at clvl 7, 6 at clvl 13, 3 and 4 at clvl 15 (5: no line) | never | never | never | never |
| 6112 | 4 at 7, 5 at 10, 6 at 11, 3 at 13 | clvl 13 (02:13) | never | clvl 13 (02:28) | never |
| 6113 | 4 at 7, 6 at 13, 3 and 4 at 14, 5 at 15 | clvl 14 (03:51) | never | clvl 16 (05:33) | never |
| 6114 | 4 at 8, 5 at 10, 3/4/6 at 12 | clvl 14 (03:59) | never | never | never |
| 6115 | 4 at 8, 5 at 9, 6 and 3 at 11, 4 and 5 at 12 | clvl 15 (05:03) | never | clvl 15 (05:58) | never |

So at clvl 14 the Sorceress had the first field chain (3, 4, 5, 6, usually) and nothing past Black Marsh in 3 of 6 seeds. At clvl 18 only the same seeds that got 32 could ever pass the check.

### 2.3 Effect on the check (V, same script)

Catacombs picks refused as "no activated waypoint" at clvl >= 14, by when 32 became active:

| seed | before 32 active | after 32 active |
|---|---|---|
| 6110 | 42 (no 32 ever) | n/a |
| 6111 | 13 (no 32 ever; killed at clvl 15) | n/a |
| 6112 | 0 | 1 (`6 hops, 6 to walk`) |
| 6113 | 25 | 0 |
| 6114 | 33 (no 32 ever) | n/a |
| 6115 | 23 | 0 |

Catacombs picks refused for the route guard rather than for waypoints: 6112 8, 6113 5 (after 32), 6115 15 (after 32): the guard of the road report takes over once reachability is fixed.

## 3. Why the missing ones are missing

1. **No design activates them (V).** The Act 1 nodes with an activation step: Cold Plains (Den, tools and Andariel nodes), Dark Wood (Cain chain), Black Marsh (the Countess node) (`internal/task/act1.go:180-332`, `StepWaypoint` is `Optional`, `internal/task/steps.go:45-51`). The Andariel node's own step list is: Activate Cold Plains, Go to Catacombs level 4, kill, return (`act1.go:327-337`). Nothing between Black Marsh and the Catacombs has a step, not even a note. The Countess step list carries the note "no waypoint" for her dungeon (`internal/quest/act1.go:88`).
2. **The opportunistic touch is the only path, and it is narrow (V code).** `travelTo` calls `touchWaypointHere` once per hop before leaving the area (`internal/bot/goal.go:1484`), and the leveling loop calls it when no hostile is near (`:1657`). It acts only if the area has a waypoint (`Plan.Waypoints`), the area is not already active, the area has fewer than 3 failed tries and the 20 s look gap has passed, no hostile within `bot.clearRadius` 30 (`waypoints.go:139`, `internal/env/tuning_bot.go:189`), and the waypoint (live unit or preset) is within 70 subtiles of the hero in a straight line (`internal/nav/waypoint.go:382-392`, `waypoints.go:33`). The hero is on the arrival tile of the area at that moment.
3. **In the logs the walk through 26-33 is a fight or a flight (V counts, section 4).** 6110 and 6111 never got a touch on 27 although they logged 90 (6110, road plus Tamoe) and 5 (6111, to clvl 15) road chickens at clvl >= 14; no `waypoint activation failed` line exists in any seed (0 in all five checked), so the touch is skipped, not tried and failed (S: either a hostile within 30 at arrival, or the waypoint farther than 70 subtiles from the arrival tile; I cannot tell which from the logs, and I did not measure the distance: the levelmap lines give the waypoint preset position, 27 at `31,24` and 32 at `11,10` in preset units, not the arrival position).
4. **The waypoint trip skips the walk, so it also skips the touch (V code).** With 27 active the Catacombs hop is `town to Outer Cloister (jump)` and the walk after it is 7 or more hops; 32 active turns the walk into Cathedral and Catacombs only. This is why the first success is also the last difficulty: 6112, 6113 and 6115 got 32 on the one walk where the hero was alive and calm in the Inner Cloister.
5. **The Tristram and Countess-dungeon paths do not add anything on this chain (V, absence).** The "Hole and Countess dungeon path" the brief asks about: the Countess dungeon (areas 20 to 25) has no waypoint; 183 chickens at clvl >= 14 were in Cellar levels 21 to 25 (the Countess chunk), none of them touches the Monastery waypoints. Tristram (38) shows only the `wp: no walk and no waypoint route` rows (10 in 6110 at clvl 11 to 13: from 38 to Dark Wood/Black Marsh with no town portal), i.e. the hero stands in Tristram without a way out, not a waypoint matter.
6. **Not traced (U).** Why the quest chunks of 6110, 6111 and 6114 never got the hero to the Inner Cloister alive. The deaths and chickens suggest the Barracks, but no log line ties a given chicken to a missed activation.

## 4. The Cloister and Barracks chickens (V counts, S attribution)

Method: `combat fight area=A ... end=chicken ... minlife=L potions=P ... remaining=R life=...` lines at clvl >= 14, five seeds (6110, 6112 to 6115), the hero's max life and clvl from the last `minute` line, the monster of the nearest `engage ... "act":"chicken"` journal line (the monster the fighter was engaging when the chicken rule fired, not necessarily the one that dealt the damage; S). The brief and the earlier report count 383 road chickens (areas 26-33) and 73 on Tamoe; my method gives 294 on 26-33 and 102 on Tamoe, so the two counts differ by the line they count (U: the earlier one probably counted the journal line); the picture is the same.

| area | chickens | life at the chicken | healing potions left (median) | hostiles within range (median) | engaged monster (top, n) |
|---|---|---|---|---|---|
| Barracks (28) | 196 | 16 percent of max life (median; max life 150) | 1.5 | 13 | Devilkin Shaman 79, Death Clan 30, Black Rogue 23, The Smith 16, Devilkin 14 |
| Cathedral (33) | 71 | 15 percent | 1 | 5 | Tainted 35, Ash Feast 12, Wraith 4 |
| Outer Cloister (27) | 19 | 17 percent | 1 | 9 | Black Rogue 12, Devilkin Shaman 5 |
| Tamoe Highland (7) | 102 | 16 percent | 1 | 5 | Warp Lust 47, Dark Stalker 18, Dark Lancer 16 |
| Black Marsh (6) | 128 | 18 percent | 1 | 6.5 | Brute 44, Vile Archer 11 |
| Cellar levels (21-25) | 183 | 15 percent | 1 | 4 to 15 | Dark Archer 70, Blood Clan 39, The Countess 10 |
| Jail 1/2 (29, 30), Inner Cloister (32), Burial Grounds (17) | 4 + 2 + 1 + 3 | | | | Bone Mage 4, Blood Raven 3 |

- **The Barracks is the problem, not the Cloister.** Barracks alone is 196 of the 294 chickens on areas 26-33 (67 percent). By the step text of the last `minute` line (V): Barracks 83 `Quest: fighting`, 69 `Quest: travelling`, 18 `Chores in town`, 11 `Returning to the field`; Cathedral 33 `Quest: travelling` and 10 `Fighting in Cathedral`. The farm picker did not send the hero there; the board's chunks (Malus kill in the Barracks, Andariel travel) did.
- **It is the "Monastery road", not Blood Raven.** Blood Raven (Burial Grounds 17) chickens: 3. The Cloister packs (Devilkin Shaman, Black Rogue, Death Clan) are the Barracks' own population plus the Smith's room (16 engaged-Smith chickens).
- **The hero chickens at about 15 to 18 percent life with 1 to 1.5 healing potions left and 5 to 13 hostiles around.** So the potion floor of the road guard was met on entry (3 to 4 at the door, 2 to 4 at death in the earlier report) and spent by the time of the chicken: the kit does not cover a Barracks walk at 150 max life (V medians). I did not trace the exact tile (the logs give no position on the fight line; U).
- Each chicken is a Save and Exit plus a relaunch (`dNd: Save and Exit requested (chicken / leave game)` 290 and `relaunch ... reason leave` 193 in 6113 alone, V counts), i.e. wall-clock time on top of the XP loss; I did not measure the minutes per relaunch (U; see `docs/probes/recert-time-budget-2026-12-11.md`).

## 5. Options, trade-offs and effect on Catacombs minutes (no code; owner's choice)

Baseline (V, earlier report section 3.4): 9 Catacombs minutes of 1,545 open leveling minutes at clvl >= 14, five seeds. After the Inner Cloister was active, the picker chose Catacombs 1 to 3 on 24 picks in the three seeds that had it (V, same script) and those picks yielded 9 minutes in all, about 0.4 minute a pick: reachability alone does not produce time in the dungeon.

| # | option | what it changes | catch | effect on Catacombs minutes (ESTIMATE) |
|---|---|---|---|---|
| A | Activate waypoints first: a board chain step "Activate waypoint" at Outer Cloister, Jail 1 and Inner Cloister, run once at clvl 10 to 12 with a full kit and the merc alive | removes the 159 reachability refusals for good (section 2.3) | has to cross the Barracks (196 chickens at clvl >= 14, 83 of them in a quest fight): at clvl 10 to 12 the monsters are the same (area levels, not hero levels) with less life; Inner Cloister is 7 hops past the Barracks | enabling only: 0 minutes by itself. With the guard open the 24 picks give about 9 minutes per three seeds; better as a precondition for B and C |
| B | A plus a `StepWaypoint` for Jail 1 first and then the Inner Cloister, with the board's Malus chunk (which already clears the Barracks) | the Malus chunk already enters the Barracks and kills the Smith; Jail 1 is the next door; one hero in the logs (6112) reached 32 in the same chunk | the Malus chunk at clvl >= 14 chickened 83 times in the Barracks; the Smith's room is the worst spot | the earlier report's case B (300 of 607 freed minutes at 190 to 475 XP/min) only becomes possible once the walk is safe: ESTIMATE 0 to 50 percent of that |
| C | Safer route: none on the map. The Cathedral and Jail levels have one road; the only way around the Barracks is a teleport or a Town Portal from Inner Cloister waypoint to the Inner Cloister (needs 32 active) | none | there is no second path to the Inner Cloister in Act 1 (S: from my knowledge of the map, U against the nav graph) | none |
| D | Gate the walk by potions and life: refuse the Barracks walk below N healing potions and 100 percent life, and buy N before it | fewer chickens per walk; the chicken medians show 1 to 1.5 potions at the chicken, so N at least 5 and the guard floor already at 3 to 5 | extends the poor-hero closed spell (the earlier report: 3,033 minutes closed on potions at 37 XP/min); the Barracks hordes are 13 hostiles at the chicken, not a potion shortage alone | one effect only if D is combined with A: each successful walk activates 27, 29, 32 once. ESTIMATE 1 successful walk per seed once the kit rises, no gain after that for the check |
| E | Relax the check: `walkableHops` from 5 to 9 (`task.go:1384`) | Outer Cloister alone is enough for Catacombs 1 to 3 (walk 7 to 9) | the walk is the Barracks, the thing that chickens 196 times; the pick would be taken and the hero would then chicken or die on the way, with more time wasted per pick than the refusal (the refusal is the guard that keeps the Barracks closed for the picker) | negative until the Barracks walk is survivable; not recommended alone |

**What I would try first (S, owner's call):** A with the kit gate of D, run as a one-shot at the first moment the hero meets the Malus chunk with a full belt and a living merc, i.e. use the walk the board already makes. It does not add exposure: the board walks the Barracks anyway (the 83 and 69 `Quest:` chickens) and only needs two more waypoint touches (27 near the arrival tile, 32 after the Jail), a `StepWaypoint` of two lines each. The expected effect on the Catacombs minutes is small until the Barracks is cheap: from 9 minutes towards at most the earlier report's 300 minutes per seed (case B), and I would not promise more than the order of the 24 picks per three seeds that the Inner Cloister alone gave (9 minutes) until the Cathedral chickens (71, Tainted and Ash Feast, mostly `Quest: travelling`) are examined.

## 6. Open points

- U: the arrival tile and the distance to the waypoint in the Outer Cloister, Jail 1 and the Inner Cloister. A probe line per arrival (position, waypoint distance, hostile count) would say whether the touch is skipped for distance or for hostiles.
- U: why the Cathedral chickens; the Catacombs 1 fight itself has no data at clvl >= 14 (9 minutes).
- U: the count mismatch with the earlier report's 383.
- Dead end: `waypoint activation failed` never appears (0 in five seeds), so there is no failed-tries path to examine.
- Leak check: no names, hosts or paths of the owner appear here; run folders are named by scenario id and seed only.
