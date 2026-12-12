# Long Paladin rows: the switch and the three owner options

> status: proposal, switch built but OFF (card TASK-67500). Context: [paladin-recert-plan-2026-12-11.md](paladin-recert-plan-2026-12-11.md) section on the 510 versus 600 to 900 minute blocker.

## Where the limits live (V: read in the tree)
- 08:30 end: `tools/provingground/andyrecert.sh` `window_epochs` (`ANDY_WIN_END`, default 08:30; `ANDY_END_EPOCH` is the test override) and `run_one` kills a run at that epoch (`pt_timeout`, RUN.txt `ttl window end, not a try`). `tools/night.sh drain` sets the agentrun ttl to 08:35. `tools/linuxsoak-launch.sh` (soaks, not recert) refuses a soak ending after `SOAK_WIN_END` (08:30).
- 600 minute row cap: `tools/provingground/scenarios/levelfresh.json` row `level.fresh-andariel-b-recert`, `budget.wall_min` 600 (with `virtual_min` 4000); the runner stops at `wall_min + 15` (`cmd/d2scenario/run.go`). Data only.
- Config hash: `internal/effcfg` does not read `Budget` or `WallMin` (V: grep), so a `wall_min` change does not change the effcfg hash; it does change the row's golden/data files (setup-banked.tsv has no recert line, U) and the nightly plan totals (`plan.go` sums `WallMin`).

## The switch (default OFF)
`andyrecert.sh` refuses any `ANDY_WIN_END` after 08:30. It starts only with BOTH `ANDY_LONG_RUN=yes` and `ANDY_I_HAVE_OWNER_GO=yes`; then it prints a banner and writes `LONG-RUN (owner go required)` into each RUN.txt. Default behaviour is unchanged. Tests: `tools/provingground/andyrecert_drain_test.sh`.

## Options (exact settings; the owner picks)
1. Longer window on a non-gaming day: `ANDY_CLASS=paladin ANDY_LONG_RUN=yes ANDY_I_HAVE_OWNER_GO=yes ANDY_WIN_START=00:00 ANDY_WIN_END=14:00 ANDY_HERO_PAL_MIN=<measured> tools/night.sh drain --go`. Window 840 min, but the row still stops at 600 wall min: heroes needing more than 600 stay impossible. Fits a hero of up to about 590 min.
2. Bigger row cap: a data card raising `budget.wall_min` (and `virtual_min` if needed) on the Paladin recert row, plus option 1 for the window. The card also decides whether the spare seeds (6120 to 6123) and the one-attempt-per-version rule treat the change as a new attempt (owner call).
3. Fewer heroes per night: no window change. `ANDY_SLOTS=2` (or 1) with `ANDY_CLASS=paladin`; helps load and stalls, not the 510 minute ceiling.

## Caveats and labels
- Load: slots run at nice 19 on the worker host, but a run past 08:30 competes with the owner's gaming; start-by `ANDY_NEED_PAL` still applies.
- Labels (run-labels.md): a LONG-RUN row is Earned/Verified on the usual terms (registered seed, clean tree on main, zero writes after start); the longer window does not change the label. Changing the row budget changes the row, so the pass/attempt counting needs the owner's statement. A run cut by the window or cap stays VOID, not a miss.
