# Andariel stage: why "town: no town portal available" ends the attempt (diagnosis, 2026-12-15)

> status: offline diagnosis, card `stageportal` (task-74551). Read-only on code and on the bot logs of the recert runs (seeds 6101 and 6102, bot commit `91bba9d58`). No fix here; the last section lists what a fix card owns. Evidence base: [earned-andariel-recert-2026-12-15.md](earned-andariel-recert-2026-12-15.md). Tags: V = read in code or logs for this doc; U = inferred, not shown by a log line.

## Question
12 of 43 Andariel boss runs on 6101 and 7 of 47 on 6102 carry the note `boss stage trip: to town: town: no town portal available` and end as `misfire` or `stall`.

## Where the line comes from (V)
- The note is `PortalTrip` in `cmd/d2bot/bossstage.go:105-106`: `a.k.town.ToTown(ctx)` failed, wrapped as `boss stage trip: to town: %w`. The boss runner prints it as `top-up trip: ...` (`internal/boss/run.go:383`, `:418`), `restock trip:` or `portal trip:` (`internal/boss/encounter.go`, restockVisit and stageRetreat), then `passFatal(err)` ends the attempt.
- `ToTown` here is `d2dTown.ToTown` (`cmd/d2bot/d2dwire.go:166-186`). It looks for a portal object within 25 subtiles of the hero (`:169-172`). Only when none is near it calls `t.portal` (the fighter's own cast, `d2dwire.go:368-376`), and it swallows `combat.ErrNoPortal` (`:175`: only other errors are logged). Then `townAdapter.ToTown` runs `town.ToTown` (`internal/town/trip.go:68-130`): `openNear` (portal within `PortalReuseDist` 40, `internal/env/tuning_town.go:89`), else `openPortal`, which returns `ErrNoPortal` when `tpTool` finds no scroll and no tome with a charge (`trip.go:231-236`), then `walkToTown` (waypoint, then walk chain; Catacombs 4 has no waypoint and `townNeighbour`/`hopToNeighbour` only know the first field areas, `trip.go:152-157`, `:162-178`), which hands back the bare `ErrNoPortal` (`trip.go:47` in `internal/town/town.go`).
- So the error needs both: no standing portal within reach AND an empty portal source. The log marker of the second half is `d2d town portal: no portal source (empty)` (`d2dwire.go:374`): 1928 lines on 6101, 456 on 6102 (V, grep count; most are not stage trips).

## Why the source is empty (V for the counts, U for the single-run reading)
1. The stage consumes the kit's scroll. `stageUp` (`internal/boss/encounter.go:495-523`) casts the staging portal first; `v.HasTP` is a boolean (`cmd/d2bot/boss.go:153`, `internal/boss/types.go:88`), so one scroll or a tome with one charge passes the gate. A hero with exactly one cast spends it on the staging portal and has none for a second cast.
2. The hero cannot buy another one. Town shop logs of the failing runs: `shop: visit ... "broke":true ... "tp":0,"tome":true` with gold 9 to 73 (see the table), against a scroll price of 90 (`shop: bought ... Scroll of Town Portal ... "price":90`, 375 buys on 6101, 511 on 6102, plus some at 100). The potion plan buys first (`Minor Healing Potion` at 27 each, same visit), so the last gold goes to potions. `tome: true` means a tome exists but with no charges.
3. Correlation, all Andariel boss runs of both seeds, key = `tp` of the last `shop: visit` before the run's `boss run` line (V, script over the two bot logs):

| seed | runs with last visit tp=0 and the no-portal note | tp=0, no note | tp >= 1, with note |
|---|---|---|---|
| 6101 | 12 | 6 | 0 |
| 6102 | 7 | 9 | 0 |

   Every failing run (19 of 19) had tp=0 and gold 9 to 73 at that visit; none with tp >= 1 failed. The last visit of a staged run is the restock visit after the staging cast, so tp=0 there means the cast used the only scroll and the visit could not buy one.
4. Worked example, 6101 `boss run` at 02:48:35 (V, log): `zone entry` shows `tome:1`; `shop: bought Scroll of Town Portal price 90 gold left 149` and `shop: visit ... "tp":1` at 02:48:23; the next shop visits (02:48:30, `gold` 95 down to 68) report tp=0 after the staging cast; the boss notes read `restock visit: 3 antidotes of 4 ...; top-up trip: ... no town portal available` twice and `portal trip: ... no town portal available`, with three `d2d town portal: no portal source (empty)` lines at 02:48:33.4, :34.5, :34.5. The same run's retreat then had no way home (`guard: no way home by portal, walking`, 8 lines with area 37).

## Not shown by the logs (U)
- Why no standing portal is near when the second trip starts. The first trip (restock visit) succeeded through the staging portal in 10 of the 12 failing 6101 runs; the later `top-up` or `retreat` trip fails. Candidates: the hero stands more than 25 subtiles from the portal after a ring clear (the notes say `back to the stage point`, but a `stage goto: context canceled` also occurs); or the portal object is not in the unit table after the town round trip. No log prints the portal distance. The 25 (`d2dwire.go:171`) versus 40 (`PortalReuseDist`) mismatch means a portal at 26..40 subtiles is ignored by the first and accepted by the second only if the cast is skipped, which `d2dTown` does not do.
- Whether the cast itself ever fails at the stage: no `portal: attempt N failed` or `click without a portal` line sits near the stage casts in the runs read (V for the absence in the window read; not a full-log claim).
- Tome charge count at stage time (`tome:1` in `zone entry` is the owned tome, not its charges; U).

## What a fix card owns (proposal, nothing built)
Minimal fix (two parts, both small):
1. Do not stage with a single cast. Add the cast count next to `HasTP` (`internal/boss/types.go` View, filled at `cmd/d2bot/boss.go:153` from `combat.PortalQty`/`portalScrolls`), and in `stageUp` skip the staging portal (note `staging portal skipped (one cast left)`) or hold the attempt when fewer than 2 casts are held, so the spare is the way home. The retreat path then falls back to `escape` (`internal/boss/run.go:812`).
2. Buy the portal scroll before the second potion batch when gold is under the sum: reorder the shop plan in `internal/town` so the scroll target (`TPScrollTarget` 2, `internal/env/tuning_town.go:86`) is met before potions beyond the first column; or let `TPMinGold`/`tpTooPoor` hold the stage (`internal/town/chores.go:946`).
3. Diagnostic (cheap, U-resolving): log the nearest portal distance and `portalScrolls()` in `d2dTown.ToTown` when it falls through (`d2dwire.go:175`), and where `PortalTrip` fails.

Files and tests the fix card should own (exclusive set):
- `cmd/d2bot/bossstage.go`, `cmd/d2bot/d2dwire.go` (log only), `cmd/d2bot/boss.go` (View fill), tests `cmd/d2bot/bossstage_test.go`.
- `internal/boss/types.go`, `internal/boss/encounter.go` (stageUp gate), tests `internal/boss/*_test.go` for stageUp with 0, 1 and 2 casts, two builds (default Sorceress and Paladin) per the build-flexibility rule.
- `internal/town/chores.go`, `internal/town/shop.go` (scroll-before-potion ordering), tests in `internal/town` next to the shop plan tests.

Hot file `internal/bot/goal.go`: NOT needed. Its only contact is a consumer of the error (`goal.go:2191`, `noPortalSince`), unchanged by this fix. If the fix card chooses the "hold the attempt" variant at the act gate instead of the stage, the gate lives in `internal/bot/actgate.go`, also not a hot file.
