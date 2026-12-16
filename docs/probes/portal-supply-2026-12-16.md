# Portal supply on earned seed 6101: why the bot ran out, and what the loop did (2026-12-16)

> status: offline probe, card `portalprobe` (task-74598). Docs only: no code run, no game. It answers fix 3 (`portalsupply`) of [earned-andariel-treatment-2026-12-16.md](earned-andariel-treatment-2026-12-16.md) and builds on [andariel-stage-portal-2026-12.md](andariel-stage-portal-2026-12.md).

Tags: VERIFIED = a log line text or `file:line` named here, read for this note; NOT VERIFIED = inferred or not shown. Data: the bot logs of the run dirs `level.fresh-andariel-b-recert-6101` (RED) and `level.fresh-andariel-b-recert-6102` (GREEN, contrast), file `out/level.fresh-andariel-b-recert_Paladin_<seed>.bot.log` (JSON lines; bot commit `6279428cb` per the treatment doc). "Game minute" is the `age` field of the `minute` lines. Counts are one Python pass over each log (my numbers; they differ a little from the treatment doc where it counted a different line, noted below).

## Answer in five lines
1. The 6101 hero ran out because it was broke, not because the shop failed: gold was under 100 in 2271 of 3700 `minute` lines (61 percent) and the shop buys one to two scrolls per visit when poor, one scroll per trip is burned by the trip itself (VERIFIED, numbers below).
2. The tome never helped: the hero owned one Tome of Town Portal from minute 8, but its charge count was 0 for a third of the run (`hastp` false in 1232 of 3700 minutes, 33 percent; 6102: 254 of 1716, 15 percent).
3. The "4484" `no town portal scroll or tome` lines are one event: a 30-game-minute standoff in the Cathedral (area 33), minutes 3477 to 3507, ended by the stall watchdog's Save and Exit. 4088 of its lines are the `from 33` walk storm.
4. Root cause of the standoff, in order: the hero went back into area 33 through the standing town portal with 0 scrolls and 11 gold; area 33 is listed as walkable home but its way out is a shut far-side door, so the only way home was a scroll it could not buy; and nothing backs off the retry loop.
5. The 4743 `portal cast refused` lines are a different thing: 4702 of them (99 percent) happened with a scroll or tome charge in hand. They are the fight-safety gate, not a supply fault.

## Timeline of 6101 (VERIFIED, log lines; gold from `minute` or `shop: visit`)
| game min | event (log text) | gold | scrolls |
|---|---|---|---|
| 1 | first `minute` line, clvl 1, `hastp` true | 5 | 1 |
| 8 | `shop: bought` Scroll of Town Portal 100, Tome of Town Portal 450 (the only tome bought in the run); visit `"tp":5,"tome":true` | 100 left | 5 |
| 200 | `minute`: tp 7 | 800 | 7 |
| 600 to 1400 | gold 143 down to 0 (minute 1200 gold 0, 1600 gold 0); tp 3 to 7 | 0 to 294 | 3 to 7 |
| 1700 to 1800 | 42 `no town portal scroll or tome` lines, 34 walk lines, 770 refused casts; minute 1800 `hastp` false | 11 | 0 |
| 2600 to 3300 | tp swings 0 to 5 per sample, gold under 150 | 0 to 145 | 0 to 5 |
| 3403 | `town trip` reason `[no town portal scroll]`, gold 178; `d2d town portal: no portal source (empty)`; `no town portal: taking the waypoint to town` | 178 | 0 |
| 3404 | shop: scroll 90, potion 27, `shop: potion spend cap`; then `town: portal source still empty after restocking, no scroll trip for a while` (quiet 600 s) | 58 left | 1 |
| 3406 | hero in area 33 at life 22 percent: `portal cast refused: expected damage 2751 over 6.0 s reaches 30 (50% of life 60), 3 adjacent`; `safety decision ... tome 1` | 25 | 1 (tome) |
| 3417 | `shop: visit` bought 3 scrolls and 2 potions, spent 326 | 113 | 3 |
| 3456 to 3460 | gold 535 (sold items), 7 scrolls in tome (`tome ... counted=5`), potions bought; hero dies on the Andariel run, again and again | 126 | 7 |
| 3475 | `shop: visit` tp 1, gold 9; hero walks Inner Cloister (32) to Cathedral (33) with 1 scroll, `guard: reflex drank healing` x3 to 0 potions, uses the scroll to get home | 9 | 1 to 0 |
| 3476 | `back to field: portal lands in a burned zone, walking instead` then `walk failed, taking the portal`: the standing portal goes to area 33; hero arrives with `heal 0` | 5 | 0 |
| 3477 | `shop: visit` 1 potion, gold 11; `town: portal source still empty ...`; `back to field: portal in town`; arrives area 33, `zone entry ... heal 1 ... tome 1` | 11 | 0 |
| 3477 to 3507 | the standoff (next section) | 11 | 0 |
| 3507 | `campaign stalled: no progress for 30 virtual min`, `new game requested` from `stall.go:47`, then `Save and Exit requested (newgame)` | 11 | 0 |
| 3520 | after the restart, shop buys 3 + 4 scrolls (gold 849 from sales) | 267 | 7 |

Totals (VERIFIED, `shop: bought` and `shop: visit`): 563 scrolls bought for 51100 gold at 90 or 100 each, 1527 Minor Healing Potions for 41478 gold, 1040 shop visits, 549 `town trip` lines (treatment doc). So about one scroll per trip. 6102: 252 scrolls (25200 gold), 550 potions, 328 visits, 192 trips. Scrolls are about half of shop spend on 6101 (51.1k of 104.3k per the treatment doc), as it says.

## When the bot buys a scroll or tome (code, VERIFIED)
- Tome: bought once, when none is owned and gold is at least `town.tpTomeMinGold` (450) and above the reserve (`internal/town/shop.go:560`; default `internal/env/tuning_town.go:86`, `TPTomeMinGold: 450`). The log shows it at minute 8.
- Refill: the shop tops the tome up to `town.tpTomeTarget` (7) but cut by the poverty rules at `internal/town/shop.go` (the `TripGoldFloor` block, `shop.go:579-587`): below `resource.tripGoldFloor` (300, `internal/env/tuning_resource.go:110`) the target is `max(1, min(TPReserve (2), 1 + carriedPotionsBonus))`, i.e. one or two scrolls; under twice the floor at most 2. The 3404 visit with gold 178 bought exactly 1 scroll. The 3417 visit with 439 gold bought 3.
- Potions first: `town.potionsFirst` 1 and `tpScrollPotions` 2 (`internal/env/tuning_town.go:90`): a character with no tome buys its first scroll only when gold covers the scroll plus 2 healing potions (`internal/town/basicsfix.go:150-157`, `shop.go:429-464`). With an empty tome the scroll goes first if gold covers scroll plus 2 potions (`shop.go` `buyFirstTP`). At 5 to 30 gold neither can fire.
- Trip trigger: the reason `no town portal scroll` is added only when the count is 0 and `!tpTooPoor` and `tpAllowed` (`internal/town/chores.go:123-125`). After two visits that began from "the game found no portal source" the scroll trip goes quiet for `town.futileMinutes` (10) of virtual time: `afterEmptyVisit`, `internal/town/chores.go:972-986`, 114 `no scroll trip for a while` lines on 6101 (17 on 6102).
- Price: 90 gold after the early game (`shop: bought ... "price":90`), 100 before; the same purse also pays for Minor Healing Potions (27 to 30) because the shop still stocks only that tier (`shop: potion stock ... ["Minor Healing Potion/30"]`, 3404).

## Why it runs out (VERIFIED unless tagged)
1. Demand is one scroll per portal trip, and trips are cheap to trigger and expensive to pay. 549 trips, 563 scrolls. The treatment doc's pattern 1 (deaths while drinking, 38 deaths, potions 2273 used) keeps the belt empty, so each death or low-potion trip burns a scroll. Whether every trip burned a scroll is NOT VERIFIED (some used the waypoint or the standing portal).
2. Supply is gold-limited and gold is near zero. `gold` under 100 in 61 percent of minutes; the hero sells items (sold 636 gold of items at minute 1 (`town budget`), later visits show sales of similar size (3456 gold 100 to 535)) but spends it immediately on 90-gold scrolls and 30-gold potions in the same visit, so the purse never builds.
3. The tome gives no safety margin when poor: the poverty rule buys 1 to 2 scrolls even though a tome holds 20 (`tomeCap`, `internal/town/chores.go:997`, tagged S in the code), so a trip that uses the only charge leaves 0. In the 3404 visit the tome was bought empty (`inv-tp-dump ... tome class=518 ... counted=0`) and refilled with one scroll (`counted=1`).
4. The stage-portal fix (`internal/boss/encounter.go:508-513`) does not touch any of this: the treatment doc counts 5 skipped stagings on 6101.

## What the loop does while out (VERIFIED, log excerpt at minutes 3476 to 3507)
Each tick of the runner repeats this chain with no pause (the `from 33` walk line appears 4247 times in the log, almost all between minutes 3477 and 3507):
1. `guard: leaving guarded area 33 first (0 healing potions < 1)` (`internal/bot/routeguard.go:413`, the guard exit).
2. `Town.ToTown` finds no portal source: `d2d town portal: no portal source (empty)` (`cmd/d2bot/d2dwire.go:386`), `d2d town: no portal opened, falling back` with err `combat: no town portal scroll or tome` (`internal/combat/types.go:56`).
3. `no town portal and no waypoint: walking the level chain to town` (`internal/town/trip.go:204`, `walkChainToTown`).
4. `nav: the way is a shut door of the target level (table row), not operable from here` and `nav: no exit to that level: cause=door_far_side: level 32 from 33` (`internal/nav/exit.go:83`). The Cathedral (33) to Inner Cloister (32) door is an object of area 32, shut from this side. The treatment doc quotes the same error for 6102.
5. `guard: no way home by portal, walking` (`internal/bot/routeguard.go:428`), `travel: the way out is a shut door of the neighbour, leaving by town portal` (which fails the same way), `action failed ... guard exit`, `task step ... outcome blocked`, `invariant refusal-storm` (repeats every 1 to 3 game minutes).
6. Between rounds the hero fights Cathedral monsters; `guard: reflex drank healing` until the belt is empty, then `potion: not drinking because chose town-portal first life=29% belt=hp=0` (the survival rule asks for a portal that cannot be cast).
7. The only exit is the stall ladder: no kill, XP or area change for 30 virtual minutes, `campaign stalled` then `new game requested` (`internal/bot/stall.go:47`, knob `bot.stallWarnMin`). That costs a Save and Exit and a restarted game, and it is why the 6101 row reads "unlucky" on the stall count.

Why `chainHome` allowed this: `internal/resource/town.go:30-36` lists area 33 in `chainHome`, with the comment "U: the walk from each of them was never run live" (`internal/resource/town.go:29`, `U: the walk from each of them was never run live`). The kit gate (`internal/bot/kitgate.go:185`) and the recovery trip (`internal/bot/goal.go:548`, `WayHome`) treat 33 as walkable home, so with 0 scrolls the hero is let into, and held in, an area it cannot leave. The walk that `walkChainToTown` tries is a level-chain `ToArea` (`internal/town/trip.go:196-212`) that stops at the first shut door.

How the hero got in with 0 scrolls (VERIFIED, minute 3476 to 3477): `BackToField` took the standing town portal (`internal/town/trip.go:395`, `back to field: portal in town`) which needs no scroll, and nothing there checks that a scroll or tome charge remains for the way home. The kit gate held the quest step (`step refused ... gold below the price`) but not the field return.

Walk storm elsewhere: 4247 `from 33` lines in the whole log (4088 in this event by the treatment doc's count; my bucket count is about 4090 for minutes 3400 to 3507); other `from` areas appear only a handful of times (34 and 28 in the first lines read). 6102 had 59 `walking the level chain` lines in the whole run (VERIFIED).

## The refused casts are a different problem (VERIFIED, with one gap)
- `portal cast refused: expected damage 1731 over 6.0 s reaches 17 (50% of life 34), 2 adjacent life=47% mode=1` is `noteCastRefused` (`internal/combat/fighter.go:1239`), logged at most every 2 s per reason. The guard is `castGuard` (`internal/combat/castguard.go:58-75`): expected damage of hostiles within `CrowdAdjacent` over `bot.portalCastMs + bot.portalWalkMs` (3000 + 3000 ms, `internal/env/tuning_bot.go:195`, both marked "U until drill R3") against `bot.portalLifePct` (50) of current life.
- Of the 4743 lines, 4702 sit under a `minute` line with `tp` greater than 0; 41 with `tp` 0 (VERIFIED, one pass). Top areas: 4 (970), 9 (889), 33 (713), 3 (514), 34 (483), 35 (366). So most are a hero in melee with a scroll that the gate refuses; the safety rule then asks for a potion or the chicken exit (`d2d town portal attempt failed ... cancelled, nothing clicked (bot: safety town-portal)` at 3406).
- The treatment doc's 5316 was not reproduced: `portal cast refused` appears on 4743 lines, `cast refused` on 4743, any `portal.*refused` on 4775 (NOT VERIFIED which pattern it counted).
- The 6.0 s exposure is a default marked unverified in code; if the real cast is shorter, the gate refuses more than it should (NOT VERIFIED).

## Smallest fix: card proposal
Two parts; part A alone removes the standoff, part B reduces the supply risk. Both are `lane-bot`.

Title: `portalsupply2: never enter or return to an area with no walk home unless a scroll is in the pack; keep one spare charge`

Part A (S): make the "way home" rule honest and apply it to the field return.
- `internal/resource/town.go`: remove 33 (and verify or remove 34, 35, 36 the same way; they are also marked U) from `chainHome`; add a table row for areas whose walk out is a far-side door so `ChainHomeArea(33)` is false. Fail loud, not silent (`AGENTS.md` build rule: data, not a class check).
- `internal/town/trip.go` (`BackToField`, around line 395): refuse the return (new typed error, e.g. `ErrNoWayHome`) when the target is not `NearTownArea`/walkable home, no waypoint is active there, and the pack holds no scroll and the tome holds 0 charges. The caller (runner) already handles a held step via `needs_gold_farm`.
- `internal/bot/kitgate.go:185` and the `goal.go:548` input use `ChainHomeArea`, so the data change alone fixes their answer (no source edit in goal.go).

Part B (S): a floor for the poor rule: `internal/town/shop.go` poverty block: when the tome count is 0 and gold covers one scroll, buy it before any potion beyond the first column (the stage-portal doc proposed the same ordering, `andariel-stage-portal-2026-12.md` fix 2); and hold the stall exit: add a backoff to the guard-exit retry (`internal/bot/routeguard.go` guardedExit: after two `door_far_side` failures hold for N game minutes or farm gold in a walkable field) so the stall ladder is not the only exit.

Owns (proposed): `internal/resource/town.go`, `internal/town/trip.go`, `internal/town/shop.go`, `internal/bot/routeguard.go`, `internal/bot/kitgate.go`, tests `internal/resource/town_test.go` (new rows), `internal/town/backtofield_test.go` (new), `internal/bot/routeguard_test.go`. Contracts: none known; check `docs/contracts/` for a town or kit contract before queuing (NOT VERIFIED).

Acceptance test with two kits (build-flexibility rule): a `mem.Fake` town test with the same state run for a Sorceress kit (default) and a Paladin kit (6101's), each in two arms:
1. Hero in town, `gold` 11, 0 scrolls, tome with 0 charges, standing portal to area 33: `BackToField(33)` returns `ErrNoWayHome` (no area change), the chore report shows the step held.
2. Same hero, tome with 1 charge or 1 scroll: `BackToField(33)` succeeds.
Plus a unit test on `ChainHomeArea(33)` false and on a field with a real walk home (area 4 Stony Field) true for both kits. No live run is needed to merge; live proof is a drill of 6101's storm (minutes 3477 to 3507) under the earned runner: zero `from 33` lines above a small N and no `campaign stalled` line (a verified-live claim needs an earned run, `AGENTS.md`).

Size: S for part A (a map row, one guard, three tests); S to M with part B. Lane: bot. Hot file `internal/bot/goal.go`: NOT touched (it only reads `ChainHomeArea`; the data change corrects its answer). `internal/bot/routeguard.go` and `kitgate.go` are not on the hot list in `AGENTS.md`.

Expected effect, not promised: this removes the 4000-line storm and the stall restart, not the poverty. The scroll count stays a function of trips (549) and gold; fix 1 of the treatment doc (`potiontier`, deaths while drinking Minor potions) attacks the demand side and is the larger lever (NOT VERIFIED).

## What I could not determine
- Whether the Cathedral door was ever walkable on any seed: `door_far_side` appears 6449 times in the 6101 log and 79 on 6102; I did not check the other seeds' logs or any live nav drill.
- How many of the 549 trips used a scroll (some `town trip` lines used the waypoint, the standing portal, or `Town.ToTown` with a portal already open).
- Why the tome read `counted=0` after several visits that bought scrolls (the stat-70 read; `tome_stat70` drill and the "field read drops stat 70" note in `internal/town/chores.go`): at minute 3404 a visit logged `"tp":0,"tome":true` and the very next `inv-tp-dump` read `counted=1`. The two reads differ; which one the shop's plan used at each visit is not shown.
- Whether the hero at 3477 could have walked home through another route (Cathedral to Catacombs 1 and up, or a waypoint); the route-guard lines say the underground passage road was blocked by the potion guard, not whether other exits exist.
- Wall-clock cost of the standoff: the storm start is the 3476 line and the end is the 3507 stall exit (wall times 14:56 to 15:08 for 3406 to 3507); I did not isolate 3477 to 3507.
- The 5316 `portal cast refused` count in the treatment doc.
- Whether the 3000 ms cast and 3000 ms walk in the cast guard match the engine.
- Whether other seeds (6103, 6104) show the same standoff: only 6101 and a line count for 6102 were read.
