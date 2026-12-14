# Andariel retreat loop and town-trip count: diagnosis (2026-12-14)

Card: task-74455 (`andlog`). Evidence: docs/probes/earned-act1-baseline-2026-12-14.md (run numbers) and the code at origin/main 121d567a5. Tags: V = read in code at the cited place, U = not verified (needs the new log lines or a run). Proposals are NOT implemented here.

## 1. New log lines (shipped with this card, ship on)

All logging only; no decision reads them. Collector: `~/.cache/earnedbase/collect.py` is outside the repo and untouched; these are the formats it can count.

- `boss decision boss=<name> kind=<retreat|walk-drink|chicken|escape|abort> reason=<text> bossLife=<pct or -1 unseen> heroLife=<pct> potions=<healing+rejuv> antidotes=<n> trips=<n>` (internal/boss/run.go `decide`, called from `stageRetreat`, `retreat`, the chicken branch, `escape`, and the approach potion abort). `reason` carries the line that fired (stage line, retreat n/max, `potions 1 < need 3`). Wired through `boss.Opts.Log` (cmd/d2bot/boss.go). Count retreats per attempt with `kind=retreat`; the abort is `kind=abort`.
- `town trip reason=<..> emergency=<bool> life=<pct> gold=<n> heal=<belt+pack healing> beltMP=<n> tome=<n> resupplyPotions=<floor> area=<id> inTown=<bool> sinceLastTripSec=<n>` (internal/bot/lifelog.go `tripTriggerKV`; used by the chores trip in goal.go and the quest-guard trip in questboard.go). Trips per virtual hour: count lines per `minute` line span; cause: `reason` text plus the numbers. The in-town heal trip line is `town trip reason="heal below the resume line" life=<pct> resumeLine=<pct>`. The repair trip and corpse-run lines are unchanged (no trigger values).
- Old `retreat n/m at P% life` notes stay in the `boss run notes=` field.

## 2. Why attempts end in "retreat at 59 to 65%, then stage goto: context canceled"

1. The 59 to 65% retreat is the CROWD line, not Andariel's life. The Andariel rows (encounters.json, paladin, sorceress, unscoped) have `retreatPct` 40 to 45 but `crowdN` 5, `crowdRadius` 12, `crowdRetreatPct` 65: with 5 or more living hostile non-minion monsters within 12 of the hero the line rises to 65 (V internal/boss/encounter.go `retreatLine`, `crowdAround`). In Catacombs 4 the door crowd is the normal case, so the hero retreats at the first scratch below 65, which matches the 59 to 65 in the log (V rows; the match with the log values is S, bossLife was never logged).
2. Each retreat uses a trip: `maxTrips` 5 (Paladin, unscoped), 3 (Sorceress) (V rows; `r.trips >= e.MaxTrips` returns false in `stageRetreat`). After the cap the script's own lines apply (chicken 10, escape, drink).
3. `stage goto: context canceled` is the retreat's `GoTo` being cancelled from outside. The guard in loop.go cancels a Clearing/Traveling step with `errTripDue` when `tripDueNow` is true (V loop.go 1295 to 1299). A boss run holds only ROUTINE trips (`r.bossRun.Load() && !emergency` in `tripState`, V goal.go `tripState`); an EMERGENCY trip is not held. A trip is emergency when belt healing is 0 (`emergency = healing == 0` and kit `k.HP == 0`, V goal.go choresDue 566, 581), or the cooldown/4 rule lets it through. So the retreat starts, the potions are 0 or the kit gate wants a restock, the guard cancels the walk to the staging point and the town trip runs instead. Whether hero potions were 0 at each cancel is U until `boss decision ... potions=` is read.
4. The restock then returns the hero to the same crowd, and the loop repeats: Andariel's life never matters (U: bossLife unlogged), the attempt is `cause misfire, detail retreat`.

## 3. Why 420 to 480 town trips per run

Trip starts come from `choresDue` (V goal.go 516) and `choresStep` (goal.go 160). Gap between trips: `bot.resupplyCooldownSec` (240 s, V config.go 91), emergency trips one quarter (60 s), in town 5 s (`townShopGap`). Knob values from docs/knobs.md.

| trigger | knob (value) | where | fires |
|---|---|---|---|
| healing below the floor | `bot.resupplyPotions` (2; doubled in town, capped by belt capacity) and `resource.potionTripMinGold` (30) | goal.go 580 to 592 | `healing < threshold` with gold, every time the belt runs below 2 (1,746 to 2,234 potions drunk per run) |
| resource policy | `resource.tripHPMin` (1), `resource.tripHealPct` (50) | resource/town.go 55 | belt HP <= 1, or life < 50 and no regen |
| kit gate | `resource.kitGateLevel` (8), `resource.kitMinHP` (4), `resource.kitMinMP` (3), `resource.kitTripCap` (2) | kitgate.go 137 | kit incomplete in Normal Act 1, hard (not floorable) |
| heal below the resume line | `resource.engageLifePct` (65) | goal.go 186 | in town after any chicken: 53 to 92 per run |
| free heal / mana | `resource.tripMPMin` (0) | resource/town.go 75 | mana-starved caster |
| pack, sell, loot, merc | `bot.invFullPct` (85) etc. | goal.go 593 to 640 | hard reasons |

Mechanism (V code, rate is U): a hero that fights at the 25 percent chicken line (`combat.chickenPct` (25)) with a 4-potion kit drinks 4 at `combat.drinkLifePct` (55), reaches 0, takes an emergency trip at the 60 s gap, buys 4 again with whatever gold exists, and walks back. Gold is 0 to 19 at the end of two runs, so the trip often buys nothing: the healing-floor trigger needs gold >= `resource.potionTripMinGold` (30) (V goal.go 588), but the kit trigger (kitgate) and the free-heal reasons have their own gold tests and the log shows 2,300 shop buys, so some trips are not gold-gated (U which). The `town trip` line now carries `heal`, `gold` and `sinceLastTripSec` so the split between emergency (0 potions, gap 60 s) and routine (gap 240 s) trips can be counted.

## 4. Proposals (data-driven, minimal, not implemented)

Config hash check: `go run ./cmd/effcfg --app --check` prints `8d39e0c57491` on origin/main and on this branch (V, run on both): the logging change moves nothing. A knob default change moves the hash; a plan-table row (internal/plandata) moves it only if effcfg resolves that table (U: not checked, test with the same command). Nothing below is dark-launch unless stated; by AGENTS.md new work ships on, except the risky class in docs/process/fast-lane.md.

P1. Drink at 60, retreat at 35 or potions 0. Today: boss drink line is the script/row value (Andariel 50, V knobs.md `boss.drinkPct` 0 = row or script) and the crowd retreat is 65. Propose: row `crowdRetreatPct` 65 down to 45 for melee and keep `retreatPct` 40, `drinkPct` 60 in the row (data, internal/boss/encounters.json, per class row, so each build has its own). Rationale U: retreating at the first hit wastes the restock; drinking earlier turns potions into life. Changes the effective config hash: no if only the encounters.json rows (not a knob; U, check with effcfg). Dark-launch: no (rows; row-level `onByDefault` already exists for the risky classes). Needs an arena run before any default change (U).

P2. Town trip by low healing count or gold with a per-minute cap. Propose a knob `town.tripMaxPerHour` (U name) refusing routine trips (not emergency, not free heal) when more than N started in the last 60 virtual minutes, plus a gold floor below which a potion trip is not raised unless `healing == 0` (extend `resource.potionTripMinGold` use at goal.go 588 to the kit and resource paths). Changes the hash: yes (new knob with default). Dark-launch: yes if the default is not 0 = off; a cap that cuts trips can starve a hero, so ship default 0 with `[dark-launch]` and `data/darklaunch/town.tripMaxPerHour.json` until the new `town trip` lines show the baseline rate. Test against Paladin and Sorceress.

P3. Andariel gate per class from the plan table. Today the bot's WALL is `task.BossGate` (V task/gate.go 200): `MinLevel` = `boss.andarielMinLevel` default 11 (V env/tuning_boss.go 7), `Potions` 4 (steps.go 161), `Antidotes` 2 only while gold >= 150. The class rows (V plandata/actgates.json: paladin 18, sorceress 18, caster/melee archetype, `potions` 6, barbarian `antidotes` 3) are ADVICE ("never a wall", file note). So a hero of clvl 12 with 4 potions passes the wall at 11 although the table asks 18 and 6 potions. Propose: make the wall read `max(boss.andarielMinLevel, actgates row level)`, `potions` and `antidotes` from the class row (keyed by class, fallback archetype; unknown class returns an error naming it, AGENTS.md build rule). Changes the hash: yes if a knob moves, no if only the table is read (U, check). Dark-launch: yes recommended (`boss.andarielGateFromPlan` default 0): it raises the wall and could hold every hero out of Andariel (the baseline heroes reached her at clvl 16 to 18 and never killed her, so a held hero is the cost to weigh, U).

P4. Skip Catacombs 33 to 37 when healing < 3 or below the area gate. Today deaths cluster there (44 of 60 in area 33, baseline) and the guard is the Monastery road guard (V task/route.go `RouteGuarded`, `BarracksBeyond` 28 to 37, `RouteKitWhy`) with a kit relax after a time (`kitrelax.go` 49: "the road floor is now ...") and `kitgate-skip` after `resource.kitTripCap` (2) trips (V kitgate.go 162). Propose: do not relax or skip the kit floor for areas 33 to 37 (`routeguard.go areaLeaveWhy`), with floor `healing >= 3` as a plan row (`routeKitHealing` style data, U name) and the class gate level of P3. Hash: yes if a knob, no if table. Dark-launch: yes (it blocks the only route to the boss; `[dark-launch]` default 0).

## 5. Not verified

- bossLife at each retreat (new line supplies it).
- Potion count at each `stage goto` cancel (new line: `kind=retreat potions=`).
- That every `errTripDue` cancel in a boss run is an emergency trip (code says it must be; the log must show `town trip ... emergency=true` right after).
- Effect of any proposal on kills: needs an arena or earned run; none was done here (offline only).
