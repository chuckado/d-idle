# Barracks and Act 1 waypoints: design options for levers L4 and L5 (2026-12-11)

> status: current, docs only (card barracksdesign, task 65218; the brief said 67100, new_task.py allocated the next free id). No code, no game, no run, no machine. Classic 1.14d Normal, Sorceress `sololeveling_sorceress_leveling`, second class for tests Paladin. Tags: V = read in the named file:line or doc this session (a count quoted from ROAD or WP is V only as that doc's own tagged count, I did not re-run its script); S = my derivation from V numbers, arithmetic shown; ESTIMATE = my model, no run behind it; U = unverified. Nothing here is measured on the bot.

Short names. LEV = `docs/process/progression-levers-2026-12-11.md`; ROAD = `docs/probes/road-guard-catacombs-2026-12-11.md`; WP = `docs/probes/act1-waypoints-reachability-2026-12-11.md`; XPR = `docs/sme/xp-reconcile-2026-12-11.md`. Seeds 6110 to 6115 of the recert drain, engine pin `e882f88b`, five seeds in the chicken counts (6111 died early).

## 0. Answer first

1. V (WP s4): the Barracks is one choke point, not a road problem. 196 of 294 chickens on areas 26-33 (67 percent) are in the Barracks; Jail 1/2, Inner Cloister and Burial Grounds together have 10. Past the Barracks the road is quiet until the Cathedral (71 chickens). So the Barracks has to be crossed alive about once per hero, not many times.
2. S: that changes what L4 is for. With Jail 1 (29) and Inner Cloister (32) active, a hero jumps from town to 32 and the Catacombs 1-3 walk is 2 to 4 hops (WP s1.2), never touching the Barracks again. With only Outer Cloister (27) active, every Catacombs walk still crosses the Barracks (7 to 9 hops). Activation of 29 and 32 is therefore "one safe crossing buys every later trip", and 27 is cheap (no Barracks crossing) but buys less.
3. V (WP s3.1, s3.4): nothing in the bot is designed to activate 27, 29, 32 or 35. The only path is the opportunistic touch (`touchWaypointHere`), which three of six heroes won for 32. The skip reason is not logged (WP s3.3, U).
4. V (ROAD s5, WP s4): the Barracks is also where the hero dies (10 of 12 road deaths at clvl >= 14) and all 12 happened during a quest-chunk or town-trip walk, not a picker pick. L4 and L5 are the same job: one deliberate, kit-gated crossing.
5. Recommendation (section 4): log first (hash-neutral, no behavior), then a Go-only deliberate crossing step with a kit gate for Sorceress and Paladin, measured by `rowmetrics.py` fields that already exist. Data changes (new chunk, knob rows) last, once the hash is cut.

## 1. The current flow, step by step (Act 1 Normal)

### 1.1 Geometry (V)

Waypoint areas of Act 1 Normal: 1 Rogue Encampment, 3 Cold Plains, 4 Stony Field, 5 Dark Wood, 6 Black Marsh, 27 Outer Cloister, 29 Jail 1, 32 Inner Cloister, 35 Catacombs 2 (`internal/plandata/areas.json:804`, WP s1.1). Blood Moor (2) and Tamoe Highland (7) have none. The walk the code computes for a Catacombs pick (WP s1.2): town, Blood Moor, Cold Plains, Stony Field, Dark Wood, Black Marsh (6), Tamoe (7), Monastery Gate (26), Outer Cloister (27), Barracks (28), Jail 1 (29), Jail 2 (30), Jail 3 (31), Inner Cloister (32), Cathedral (33), Catacombs 1 (34), 2 (35), 3 (36). The Barracks sits between 27 and 29 on the only route the nav graph offers (S, WP s5 option C: "no second path", U against the nav graph; `areas.json` carries names only, no exits, I checked). The "Jail entry from the Outer Cloister waypoint" idea has no shorter road behind it: the Outer Cloister waypoint is the last jump before the Barracks.

Walk length after the best active waypoint, to Catacombs 1 / 2 / 3, limit `walkableHops` 5 (`internal/bot/task.go:1384`, check `:1442`, WP s1.2): Black Marsh 10/11/12, Outer Cloister 7/8/9, Jail 1 5/6/7, Inner Cloister 2/3/4. Only 32 passes all three; 29 passes Catacombs 1 only.

### 1.2 What a hero does on the way, and where the bot decides

1. Picker (leveling): `farm picker` excludes area 7 and 26-37 whenever `routeGuardWhy` is non-empty (`internal/bot/routeguard.go:342-346`, ROAD s1.1); then `Runner.unreachable` (`task.go:1416`) refuses a pick whose longest walk exceeds 5 hops. At clvl >= 14 this closed 59 percent of leveling minutes on potions (ROAD s3.2) and gave 9 Catacombs minutes of 1,545 open ones (ROAD s3.4).
2. Quest board (the chunks that actually walk the road): the Tools of the Trade chunk (`malus`: accept, travel Barracks, kill the Smith, return, imbue; `data/questboard/act1.json:371-430`, nodes `internal/task/act1.go` `toolsNodes`) and Sisters to the Slaughter (`andarielNodes`: Activate Cold Plains, travel Catacombs 4). Step order of `toolsNodes` (V): Charsi talk, Activate Cold Plains, `Travel(Barracks)` gated by `gateReady`, kill the Smith, click the Malus stand, travel home, hand in. No waypoint step beyond Cold Plains, Dark Wood, Black Marsh exists anywhere in Act 1 (WP s3.1, `act1.go:180,193,250,299,318,332`).
3. Travel (`travelTo`, `internal/bot/goal.go`): per hop it may jump by an active waypoint (`preferWaypointRun`, `loop.go`), else exits to the next area; once per hop, before leaving, `touchWaypointHere` (`goal.go:1484`). The touch needs: area has a waypoint, not yet active, fewer than 3 failed tries (`wpTouchTries`), 20 s since the last look (`wpTouchGap`), no hostile within `bot.clearRadius` 30, and the waypoint (unit or preset) within `wpTouchMaxDist` 70 subtiles in a straight line (`internal/bot/waypoints.go:33,139`, `internal/nav/waypoint.go:382-392`). A failure logs `waypoint activation failed`; a skip logs nothing. V: that line appears 0 times in five seeds (WP s6), so every missed touch was a silent skip (distance or hostile; U which).
4. The explicit step is a different code path: `StepWaypoint` (`internal/task/steps.go:46`) is Optional, budget 4 min, estimate 60 s, Ready `fieldReady(a)`, Need `!w.WPs[a] && !done`; `taskActs.ActivateWaypoint` (`task.go:1104`) travels to the area first, then `nav.ActivateWaypoint`, which explores until the waypoint preset shows (`internal/nav/waypoint.go:354-377`). It does not skip on distance, but it does walk and explore among hostiles; a failure is an optional-step skip after the executor's failure budget.
5. The guards on each step into the road: `fieldReady` (`internal/task/gate.go:354-387`) closes a step into any `RouteGuarded` area (7, 26-37) while `w.RouteBlocked` is set, with one exception: a hero already out of town passes when `RouteLeaveWhy` is empty, i.e. with the potion floor halved (`internal/task/route.go:331`; gate.go:366-368). Level floors: road 10 (`route.monasteryMinLevel`), Barracks 11 for casters and melee (`route.barracksMinLevel*`, `docs/knobs.md:485-496`), no max-life floor (`route.barracksMinLife*` 0).

### 1.3 What happens in the fight (V knob rows, V counts)

- Chicken line: `combat.chickenPct` 25 in Normal (`docs/knobs.md:86`). The median chicken was at 16 percent of a 150 max-life hero with 1.5 healing potions and 13 hostiles in range (WP s4): the line fires after a pack tick has already taken the hero past it, not before.
- Earlier lines that exist but need conditions: crowd drink 65, crowd portal 70 only with a scroll and fewer than 3 adjacent monsters (a 2 s cast fails when surrounded), far-crowd portal 55 (`docs/knobs.md:90-111`). The portal return is then blocked by the stale-pack rule (4 or more hostiles when the hero left: no portal return, no picker pick of that area for 10 min, `bot.stalePack*`, `docs/knobs.md:346-349`), so after a Barracks exit the way back is the whole walk from town (S).
- Crowd abandon: 15 hostiles within 8 subtiles abandon a walk, retreat 20 or more subtiles and portal; while a player-started quest chunk runs and the readiness word is not "too hard" the limit is 40 (`combat.crowdAbandonQuestN`, `internal/env/tuning_combat.go:118-123`, `internal/bot/questboard.go:1012`). So the board's Barracks walks fight crowds the picker's walks would leave. Median 13 hostiles at the chicken is below both numbers, so the override is not shown to be the cause of the typical chicken (S), but whether the upper quartile fought 20 to 40 is not in the logs (U).
- `combat.dangerScore` (expected damage over the life above the chicken line, drink at 60 percent, leave at 100) exists and is held at 0 by user decision until an arena row shows a gain (`data/darklaunch/combat.dangerScore.json`, review_by 2026-12-22, V). It is the one existing mechanism built for exactly this; not mine to flip.
- Merc: the road floor has a merc variant but the number is the same, 10 and 10 (`route.monasteryMinLevelMerc`, `docs/knobs.md:486`), so a living merc buys nothing at the gate; actgates `levelMerc` equals `level` for Sorceress and Paladin (`internal/plandata/actgates.json`, Andariel row). Whether the Rogue was alive during the Barracks walks is not in the logs I read (U); no extractor counts it.

### 1.4 The counts that define the problem (V, ROAD and WP)

| fact | value | source |
|---|---|---|
| Barracks chickens, clvl >= 14, 5 seeds | 196 of 294 on areas 26-33 | WP s4 |
| life, potions, hostiles at the Barracks chicken (median) | 16 percent, 1.5, 13 | WP s4 |
| top engaged monsters | Devilkin Shaman 79, Death Clan 30, Black Rogue 23, The Smith 16, Devilkin 14 | WP s4 (the engaged one, not necessarily the damager) |
| step at the Barracks chicken | 83 `Quest: fighting`, 69 `Quest: travelling`, 18 chores, 11 returning | WP s4 |
| Barracks arrivals / deaths | about 554 / 10 | ROAD s5 |
| deaths with potions in belt | 2 to 4 in the 9 autopsies that say, plus 3 `BUG: none drunk` | ROAD s5 |
| waypoints first active | 27 in 4 of 6 seeds, 32 in 3 of 6, 29 and 35 never | WP s2.2 |
| Catacombs minutes after 32 was active | 9 minutes on 24 picks in 3 seeds | WP s5 |
| Cathedral chickens | 71, mostly `Quest: travelling`, Tainted 35 | WP s4 |

S arithmetic from those: 196 chickens over about 554 arrivals is 0.35 Barracks chickens per arrival and 10 deaths over 554 is 1.8 percent per arrival. Arrivals are mostly chicken-and-re-enter loops (ROAD s5), so these are per-arrival rates, not per-walk rates; a deliberate crossing with a full kit has no number behind it (U).

Open conflict in the docs: ROAD s5 says the quest chunks walk the road "on the board's own gates (potions 6 in `actgates.json`)", but the 6 is the Andariel row only, and `fieldReady` (gate.go:366) applies the road kit guard to board steps into area 28 as well. Which path let a hero with 1 to 2 potions into the Barracks is therefore not settled: the halved leave floor for a hero already in the field (gate.go:366-368), a `TryActive`/start bypass (U), or potions drunk on the way in (the autopsies show 2 to 4 at death). The first probe line of section 4 settles it.

## 2. Options for L4 (waypoint activation)

Goal: 27, 29 and 32 active in every hero before clvl 15, so `unreachable` stops refusing (159 refusals, WP s2.3) and the Barracks drops out of later trips.

| # | option | what it is | Catacombs minutes (ESTIMATE) | death risk (ESTIMATE) | lives in | hash |
|---|---|---|---|---|---|---|
| A | Touch in passing (today) | status quo | 9 of 1,545 minutes (V); 24 post-activation picks gave 9 minutes (V) | baseline | n/a | n/a |
| B | Make the passing touch reliable: log the skip reason, then relax the cause (raise `wpTouchMaxDist` 70, or retry on arrival when the hostiles are gone; hostile radius is a knob `bot.clearRadius` 30 shared with other rules, so changing it is a knob row) | `internal/bot/waypoints.go:33,139` | enabling only; 0 by itself (the 24 post-32 picks are the proof, WP s5) | none added: touches happen where the hero already walks | Go constant (`wpTouchMaxDist`, `wpTouchGap` are consts); knob row if `clearRadius` | neutral for consts |
| C | Explicit `StepWaypoint` nodes inside the Malus chunk: 27 before `to-barracks`, then 29 and 32 after the Smith, ending the chunk at 32 and going home by waypoint (32 to town) instead of walking back | `internal/task/act1.go` `toolsNodes` (`StepWaypoint` exists, Optional, 4 min budget) | enabling; 0 to +3 min per seed alone (V: 0.4 min per pick) | the Smith walk already happens; added exposure is Jail 1-3 and Inner Cloister (10 chickens in total, V) and the Barracks crossing past the Smith's room; removed: the walk back (3 hops) | Go, hash-neutral. The `steps` array of the chunk in `data/questboard/act1.json:384-396` names step slugs; whether a test pins them to the Go nodes is U | neutral if the data slug list is untouched, U |
| D | A separate optional "Monastery road waypoints" chunk, own kit and level gate, tried once per hero, then never | new chunk in `data/questboard/act1.json` plus nodes | same as C, but not tied to the Smith (the Malus chunk repeats 18 to 27 times per night, parks after 2 since `w-tapskip`, LEV s0.5) | the cleanest control: the crossing is its own try with its own budget | data and Go | moves the hash if the chunk is data (D) |
| E | Activation as the first hop of the Andariel chunk (clvl 18 gate) | `andarielNodes` | none: arrives after the leveling need | n/a | Go | neutral |
| F | Relax `walkableHops` to 9 so 27 suffices | `task.go:1384` | negative until the Barracks is survivable (WP option E) | worse: more picks cross the Barracks | Go | neutral |

Order inside C or D (S, from the geometry): 27 first (no Barracks crossing, only Tamoe, Monastery Gate and the Cloister, which has 19 chickens), then 29 and 32 in one run, because the Barracks crossing is the cost and the second activation is nearly free after it (Jail 1/2 and Inner Cloister had 7 chickens in all, V). The return trip is then by waypoint, removing the walk-back exposure of today's Malus chunk.

Side effect worth stating (S): once 27 is active, every town re-entry after a chicken (the hero returns to town after Save and Exit) is a jump to 27 instead of a walk through Tamoe (102 chickens, 47 of them Warp Lust) and the Monastery Gate; `preferWaypointRun` (loop.go) already does this when the jump lands past `nav.wpMinDistance`. That is the one effect of L4 that is not only a precondition for L7.

## 3. Options for L5 (Barracks chicken handling)

The levers act on three different layers: whether the hero goes (kit gate), how it fights (retreat rule), and what it has with it (merc).

| # | option | mechanism | expected effect on Barracks chickens and deaths (ESTIMATE) | effect on Catacombs minutes (ESTIMATE) | lives in | hash |
|---|---|---|---|---|---|---|
| K1 | Kit gate before every Barracks entry by the board, equal to the picker's road floor (4 healing profile, portal, 2 mana for casters via `RouteKitWhy`) and no halved "leave" floor on the hop that crosses 27 to 28 | `internal/task/gate.go:366-368`, `route.go:331`, hop check `routeguard.go:259` (`hopGuardWhy`) | removes the walks that start at 1 to 2 potions (median at the chicken is 1.5; if the hero left town with 4 and spent 2 or 3 on the way, the gate does not catch it, U); fewer chickens per crossing, not fewer crossings | indirect: a hero that waits for the kit spends minutes on gold, at 37 XP/min closed (ROAD s3.2) | Go; the floor numbers are U judgment constants (`route.go:196-204`, ROAD A21) | neutral |
| K2 | Kit gate sized for the crossing, not the road: reuse `admission.json` rows, e.g. `kitFloor.potionsBelow` 4 and `questWalk` (2 healing, 1 portal, but only clvl 5 to 14: `belowLevel 15` in `internal/plandata/admission.json`), extended past clvl 15 | the questWalk row already says "the walk needs a kit" and stops applying at clvl 15, exactly when the Barracks deaths start (clvl 14 to 16, ROAD s5) | same as K1 | same | data row (D) | moves the hash; the rows say `evidence 1, single incident: needs seed set` and "a floor changes only with the margin model or a seed set" (`admission.json:2`) |
| R1 | Retreat to the previous waypoint: after activating 27, a hero that falls below a life line in the Barracks walks back to 27 (2 hops, Barracks entrance side) and leaves by the waypoint (free, no scroll, no stale-pack block on the return since a waypoint jump is not a portal) | new behavior in the combat or crowd retreat code; waypoint panel needs a few seconds near the waypoint | U: depends on the distance from the fight to the waypoint (not measured, WP s6) and on a clear lane; the retreat-step rule fails when surrounded (`combat.crowdFailSec`, `crowdStepSec`) | prerequisite for repeatable crossings | Go, needs a d2-sme look first (LEV L5 note) | neutral if no knob row |
| R2 | Dash through instead of clearing: on a crossing step the hero targets the exit and fights only what blocks it (no `Engage` of packs, Frost Nova/ice only to open the lane) | the bot engages whatever hostile is nearest during a quest walk (journal shows engaged monsters at chicken, WP s4); a walk-only mode is not in the code I read (U) | U; could cut Barracks time sharply but also pulls a train into the Jail corridors | the largest if it works | Go in fighter and nav | neutral |
| R3 | Lower `combat.crowdAbandonQuestN` from 40 toward 15 for quest walks that cross the Barracks (abandon and portal, then re-enter by the waypoint) | `docs/knobs.md:112` | fewer packed fights; cannot help when the portal cast fails surrounded; median 13 hostiles is below 15 so only the tail is affected | small | knob row | moves the hash |
| R4 | Flip `combat.dangerScore` to 1 for the board's road walks | `data/darklaunch/combat.dangerScore.json` | built for it (drink at 60, leave at 100 of the life above the chicken line), but held at 0 by user decision until an arena row shows a gain, and that row is not about the Barracks (no row) | small | knob (dark launch) | moves the hash; needs the owner |
| M1 | Merc rule: no crossing without a living merc (class row `levelMerc` is already equal to `level`, so the gates never ask) | `route.monasteryMinLevelMerc`, a hire/revive gate | U: no data that the merc is alive or dead at the chicken | U | data or Go | U |
| X1 | A different road | none: there is no second path (section 1.1); teleport is the Sorceress clvl 18 skill and the Andariel gate is clvl 18 too, so it arrives after the leveling need | n/a | n/a | n/a | n/a |

What I would not do: relax `walkableHops` (F) or the picker floor before a crossing is survivable (LEV s2.6: any lever that adds Barracks time multiplies an exposure with no fix yet).

## 4. Recommendation and order

Constraints: LEV puts L4/L5/L7 in 0.2.0 as a unit; the brief asks which parts can be hash-neutral Go in 0.1.9. The honest answer is: the information step and the kit gate can; the crossing step can; retreat tactics cannot without a d2-sme fight review.

Order (each step gets a runtime-red test and is measured against the same seeds before the next):

0. **Probe lines (Go, hash-neutral, no behavior).** (a) In `touchWaypointHere` log the skip reason once per area per visit: `skipped, hostile within 30`, `skipped, waypoint at N subtiles (> 70)`, `skipped, waypoint not known`. (b) On every `combat fight ... end=chicken` and every `death autopsy` add: who walks (quest chunk id or picker), merc alive, hostiles within 8 and within 14, active waypoint set, which guard branch allowed the entry (full, halved leave, bypass). This answers the three open items above (skip reason, merc, which gate let a 1-potion hero in) before any behavior moves. Test: a log-shaped unit test, red on the unchanged code because the fields do not exist.
1. **K1, kit gate for the board's Barracks entry (Go).** Make the hop 27 to 28 under a board walk use the full road floor, not `RouteLeaveWhy`; refuse as a hold with the existing "route guard" code so it shows as `needs_potions` chores (gate.go:378-381) rather than a strike. Expected: fewer 1-potion arrivals; a tail of closed chunks, which cost minutes at 37 XP/min (ROAD) but not deaths. Test, runtime-red: a clvl 16 hero out of town with 1 potion and a Malus chunk; today the step passes through the halved leave floor, after the change it holds. Two classes: Sorceress (`caster`: also 2 mana) and Paladin (`melee`: no mana row), both through the same table, per the build-flexibility rule.
2. **C, `StepWaypoint` for 27 inside the Malus chunk, 29 and 32 as a second stage after the Smith (Go).** Only when the kit gate of step 1 passes and the merc state is logged; the return trip by waypoint 32 to town. One try per waypoint per hero via the optional-step failure budget. Test: `internal/task/sim` over `toolsNodes`: the plan contains the three steps in order, an active waypoint removes its step (Need false), a failure marks the step skipped and not the chunk. Two classes through the archetype rows (Barracks floor 11 for both).
3. **R1 retreat to 27, then R2 dash, only after a d2-sme review of one Barracks fight** (LEV L5; STALL s5 item 4). Not in 0.1.9.
4. **Data changes last**: K2 (admission row past clvl 15), R3, and option D as a separate chunk, because each moves the hash recorded at the cut (LEV s2.8). They want a seed set (`admission.json:2`).

Why this order: step 0 turns three U facts into numbers at no risk. Step 1 reduces the deaths that step 2 would add; the table in section 1.4 says the walk, not the picker, kills. Step 2 is the only part that produces the thing the picker needs (`unreachable` stops refusing). Steps 3 and 4 change behavior in the fight and need more evidence than the logs hold.

### 4.1 Expected effects, with their basis

| step | Barracks chickens per crossing | deaths | Catacombs minutes per seed | basis |
|---|---|---|---|---|
| 0 | 0 | 0 | 0 | logs only |
| 1 | down, size U | down (ESTIMATE: the 9 autopsies had 2 to 4 potions, so the gate mostly does not remove those; a rise in minutes held at 37 XP/min is the price) | 0 | S from ROAD s5 |
| 2 | one planned crossing per hero instead of 18 to 27 Malus attempts (LEV s4 item 4); each attempt today is 0.35 chickens (S) | unknown: replaces many failed crossings with one; ESTIMATE one extra crossing in a hero's life | +2 to +20 minutes alone (V: 0.4 min per pick x the picks that open; the hero must still win the Cathedral, 71 chickens) | S from WP s5 |
| 3 and 4 | up to halved | up to halved | up to the case B ceiling of 300 minutes per seed times the fraction that survives the Cathedral (ROAD s4, ESTIMATE, no measured Catacombs minute at clvl >= 14) | ESTIMATE |

All of these are ESTIMATE and I would not plan on any of them; the point of the order is that step 0 and the two paired runs after steps 1 and 2 turn them into numbers.

## 5. What `rowmetrics.py` can and cannot measure

`tools/provingground/rowmetrics.py` (branch `agent/rowmetrics`, mergeq 2974; read with `git show agent/rowmetrics:tools/provingground/rowmetrics.py`, not on main yet) reports per hero (V, source lines 24, 70, 91-93, 149-150, 197-201):

- `waypoints_first_active` for areas 27, 29, 32, 35 (first virtual minute and clvl): reads L4 directly.
- `barracks_chickens` and `chickens_by_area`: reads K1 and the crossing.
- Catacombs minutes, closed/open shares of leveling minutes by picker state, the potion shop, death autopsy count, `poverty mode`, boss run lines.

Not measurable with it today (needs the step 0 lines and a small extension, not in this card's scope): skip reason of a touch, merc alive at chicken, chicken by source (board vs picker; WP did it with a throwaway script), hostiles per chicken, which guard branch let the hero in, per-crossing outcome (entered Barracks, reached 29, reached 32, chickened). A per-crossing table is the number the next step needs; propose it as the extractor's next row.

Measurement design (one pass, three slots): paired seeds against tonight's baseline (LEV s4); read `waypoints_first_active` (target: 27 and 32 by clvl 15 in every seed, baseline 4 of 6 and 3 of 6), `barracks_chickens` per crossing (baseline 196 over five seeds), road deaths (baseline 12, ROAD s5), `catacombs_min` (baseline 9). Labelled Unverified diagnostic, never a G1 row (LEV s2.9).

## 6. Open points

- U: arrival tile and straight-line distance to the waypoint in Outer Cloister, Jail 1 and Inner Cloister (WP s6); decides whether option B is a distance fix or a hostile fix.
- U: whether the Rogue merc is alive during the Barracks walks.
- U: which guard branch admits a hero with 1 to 2 potions into the Barracks (section 1.4 conflict between ROAD s5 and gate.go:366).
- U: whether a test pins the questboard `steps` slugs to the Go nodes (matters for option C staying hash-neutral); read `internal/questboard` tests before coding.
- U: the Barracks monster level (WP/XPR give 8.6 to 13 for the Cloister packs, `docs/sme/pace-tables.md:64` says 9): not a fact I used.
- Decisions that are the owner's (not taken here): whether the board's Barracks walk gets a floor above the halved leave floor (K1), and whether `combat.dangerScore` is allowed on the road (R4).
- Leak check: no names, hosts or paths of the owner appear in this file.
