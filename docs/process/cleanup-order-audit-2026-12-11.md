# Cleanup-order audit, 2026-12-11

> status: current. Static read only (grep plus a small scan script, no test runs). Nothing here was reproduced; every row is U (read from source on origin/main fbff8731e), except the Go rule below (V: documented `testing` behaviour).

## The shape

A test or rig helper starts a background writer (goroutine, ticker, server, worker) that writes under a temp dir, and the dir is removed before the writer has stopped. Rules that matter:

- `t.Cleanup` runs last-in first-out. `t.TempDir()` registers its removal when it is CALLED, so a `t.Cleanup(cancel)` registered BEFORE `t.TempDir()` (or before a helper that calls it, such as `goalManager(t)`) runs AFTER the removal.
- `defer cancel()` inside the test function runs before every `t.Cleanup`, so the cancel precedes the removal, but it does not wait: a loop in the middle of a write can still race `RemoveAll` ("directory not empty").
- `defer os.RemoveAll(dir)` is safe only when it is registered before (so it runs after) the stop AND the stop joins.

Reference fix: agent/orderflake (TASK-67601, `newWireRig` in `cmd/d2bot/unlockwire_test.go`): manager first, then `t.Cleanup(func(){ cancel(); w.rig.Wait() })`, with `ladderRig.Wait` joining two loops.

## Ranked findings

Risk: HIGH = the stop runs after the removal on every pass; MED = stop runs first but is not joined, or a failure path skips the join; LOW = the background part writes nothing under the dir (accept loop, socket stub) or only the failure path is exposed.

| # | file:line | background writer | ordering as written | joined? | risk | suggested fix |
|---|---|---|---|---|---|---|
| 1 | cmd/d2bot/funwire_test.go:53 (`TestFeedHubFunLoop`, 4 subtests; cancel at :67, goalManager :68, TempDirs :69/:72/:80) | `startLadder` hub ticker, feed loop, session recorder, pacts, ether (write goals.json, state dir, currency dir) | `t.Cleanup(cancel)` BEFORE `goalManager(t)` and the `t.TempDir()` calls: dirs removed first | no | HIGH | Create `m`, `ov`, state and currency dirs first; then `t.Cleanup(func(){ cancel(); rig.Wait() })` after `startLadder` returns. |
| 2 | cmd/d2bot/hallwire_test.go:18 (:24 cancel, :25 goalManager, :28/:35 TempDirs; 4 subtests) | same ladder rig | same as 1 | no | HIGH | same as 1. |
| 3 | cmd/d2bot/proposewire_test.go:18 (:24 cancel, :25 goalManager, :26 state, :36 currency; 2 subtests) | same rig; proposals write visit.json and state | same as 1 | no | HIGH | same as 1. |
| 4 | cmd/d2bot/ladder_currency_test.go:14 `startCurrencyRig` (cancel :17, goalManager :20), used by every currency test | same rig (currency strip) | `t.Cleanup(cancel)` then `goalManager(t)` in the `startLadder` args: manager dir removed first | no | HIGH | In the helper call `goalManager(t)` before `WithCancel`; register `cancel(); rig.Wait()` after `startLadder`. One fix covers all callers. |
| 5 | cmd/d2bot/ladder.go:467-480 (`startLadder`) | `runSession` (play.go:160), `startPacts` (pactwire.go:66), `startEther` (etherwire.go:177) goroutines are NOT in `rig.loops` | the orderflake fix joins only the hub ticker and `feedHub`; these three can still write after `Wait()` returns | no | HIGH (residual, hits every rig including the fixed `newWireRig`) | Add the three goroutines to `rig.loops` (same `Add`/`Done` wrapper), so `Wait` is complete; no test edits needed. |
| 6 | cmd/d2bot/ladder_test.go:121 `TestLadderWatchOnTheBot` (cancel :128 `defer`, goalManager :129; 4 subtests via `testBuilds`) | same rig | `defer cancel()` first, so cancel precedes TempDir removal | no Wait | MED | After the `startLadder` call add `defer rig.Wait()` registered before `defer cancel()` (so it runs after); or `t.Cleanup(func(){ cancel(); rig.Wait() })` after the manager. |
| 7 | cmd/d2bot/ladder_test.go:279 `TestWatchServeTokenRule` (:281 cancel, goalManager :284/:291/:294) | rig started at :294, never waited | defer cancel only | no | MED | `defer rig.Wait()` after the final `startLadder`. |
| 8 | cmd/d2bot/ladder_test.go:323 `TestWatchServePasscodeAccess` (:326 cancel, :328 TempDir, goalManager :341) | rig at :341 | defer cancel only | no | MED | as 7. |
| 9 | cmd/d2bot/play_test.go:48 `TestPlaySessionWiring` (:52 `defer cancel`, TempDirs :53/:54, goalManager :57; 2 subtests) | rig plus session recorder writing notes under state | defer cancel only | no | MED | `defer rig.Wait()` registered before `defer cancel()`. |
| 10 | cmd/d2bot/unlockwire_test.go:55 `newWireRig` (fixed on main) | rig loops | manager first, then `cancel(); w.rig.Wait()` | partly: see row 5 | MED (residual only) | Fixed by row 5. Also: `wireTempDir` (:283) retries removal for 5 s, which hides, not fixes, a leftover writer. |
| 11 | cmd/d2bot/d2dbackend_test.go:115 `bootOnFake` (RemoveAll :120/:131, `defer cancel` :141, goroutine :150) and :335 `TestRunD2DWiresVaultKeep` (RemoveAll :343, cancel :346, goroutine :348) | `runD2D` (goal manager, runner, dashboard) writes under `dataDir` (a MkdirTemp, chosen because of this race) | RemoveAll registered first, so it runs last; the normal path cancels and joins on `done` | only on the success path; the many `t.Fatal`/`Fatalf` exits between start and the final `select` skip the join | MED | Make the join a defer: `defer func(){ cancel(); <-done }()` registered after the RemoveAll defers (use a wait with timeout). |
| 12 | cmd/d2bot/main_test.go:44 `TestSimServesDashboardHealthAndStopsGracefully` (t.TempDir :48, goroutine :51, cancel :96) | `runSim` writes goals/state under `o.data` | `t.TempDir()` registered first (good); cancel and `<-done` only at the end of the happy path, no defer | success path only | MED | `t.Cleanup(func(){ cancel(); <-done })` right after the goroutine starts (and drop the inline cancel or make it idempotent). |
| 13 | cmd/d2bot/main_test.go:199 `TestSimServesSoakStrip` | `runSim` under `o.data` | `cancel(); <-done` inline, no failure exit between start and join | yes | LOW | none; optionally the same Cleanup form as 12. |
| 14 | cmd/d2dview/pacing_test.go:192 `TestPacingEndToEnd` (TempDir :198, `defer cancel` :213, writer goroutine :218, `go fr.Run(ctx)` :243) | ring-file writer goroutine and `Frames.Run` write the ring and frames under `dir` | `defer cancel()` runs before the TempDir removal | no (neither goroutine joined) | MED | Add a `sync.WaitGroup` for both goroutines; `defer wg.Wait()` registered before `defer cancel()`. Same shape in :76 `TestStreamSendsEachFrameWhenPublished` (`NewFrames(.., t.TempDir(), ..)`, cancel :86) and :118 `TestEventsWithoutFrames` (`go feed.Run(ctx)` :124, no wait). |
| 15 | internal/d2dreplay/replay_test.go:160 `record` and :367 `tapRig` (MkdirTemp :162/:370, `t.Cleanup(cancel)` :173/:382, `go tap.Serve(ctx)` :174/:384) | `Tap.Serve` writes the replay file and trailer under `dir` | RemoveAll registered BEFORE cancel, so cancel runs first (good); `record` joins on `done`; `tapRig` hands `done` to the caller | `record` yes; `tapRig` callers must read `done` (TestTapStopsWithClientAttached... does) | LOW to MED | In `tapRig`, add `t.Cleanup(func(){ cancel(); <-done })` registered after the RemoveAll cleanup, so a test that returns early still joins. |

## The rest (count)

Roughly two dozen further test functions match the shape loosely and are LOW (grouped, counts approximate):

- 11 httptest or unix-socket stub servers whose `defer srv.Close()` is registered after the TempDir (so it runs first), or whose only file is the socket path: cmd/didlebundle/patchdl_test.go and patchwire_test.go (7 tests), internal/launch/download_test.go (2), internal/didleupdate/fetch_test.go:422, cmd/didleboot/dev_test.go:145 (TempDir `root` is created after `defer srv.Close()`: server stops last, but the server writes nothing), internal/d2dmerc/d2dmerc_test.go:42, internal/d2dctl/town_verbs_test.go:24, internal/d2dsrc/srv_test.go:47, internal/d2dtown/adapter_test.go:18.
- 5 with a `defer os.RemoveAll(dir)` registered before the stop `defer` (LIFO: stop first, then removal, correct): cmd/didlebundle/tray_linux_test.go:51, internal/d2dinput/lifecycle_test.go:74 (`defer p.Stop()` joins the child), internal/faultproxy/faultproxy_test.go (`t.Cleanup(p.Stop)` after `t.TempDir`, correct), internal/memfd/memfd_test.go:142, cmd/d2dview/batch_test.go:14.
- 8 with a goroutine joined by `<-done`, `Wait()` or a WaitGroup in the same function and the TempDir registered first: cmd/d2soak/sidecar_test.go:82, cmd/d2scenario/tap_test.go:89/:192, cmd/didlebundle/run_test.go:223-281, internal/bot/questboard_goal_test.go:345/:461 and similar.

Not scanned in depth: tools/ Go code (no test with both a goroutine and a temp dir turned up in the scan), apps/desktop, and non-test rig helpers in `internal/d2dctl/fake` (it owns its own socket only).

## Method and limits

1. `git ls-files '*.go'`; per function: any background marker (`go `, `startLadder`, `NewTicker`, `httptest.New`, `.Start(`, `Serve(`, `context.With*`), any stop (`t.Cleanup`, `defer cancel/Close/Stop`), any dir source (`t.TempDir`, `os.MkdirTemp`, `goalManager(t)`, `wireTempDir`), and flag a stop registered before a dir source. Second pass: functions with a bare `go` statement and a dir but no join token.
2. Rows 1-4 and 11-12 read in full; 5 read from the orderflake diff plus `rg` of the three goroutines; the rest from source excerpts. Whether each loop actually writes at the moment of removal (rows 1-5 assume the feed loop and tickers write goals.json and state, as the orderflake card states) was not checked by a run.
3. Suggested fix order: row 5 (one non-test change closes the residual for all rigs), then row 4 (one helper), then rows 1-3 (add `Wait`), then the MED rows.

## Not done

No test was edited or run. A cheap guard for later: a `ladderRig` constructor helper in `cmd/d2bot` tests (`newTestRig(t, lo)`) that creates the manager and dirs first and registers `cancel; Wait`, then migrate rows 1-4 and 6-9 to it.
