# Timing audit: wall-clock assertions in unit tests (2026-12-11)

> status: current (card timingaudit, docs only, no test edited). Trigger: three load flakes fixed on 2026-12-11 (TestPacingEndToEnd, sni TestRegistersAndReregisters, TestCampaignDoesNotRedoDenAfterRestart), each slept or waited a fixed time and then asserted. Rule: AGENTS.md "no wall-clock ceiling in a default unit test", [timing-tests.md](timing-tests.md). Box load of 10 to 60 is real.

## Method and tags

- V = read in the tree at origin/main (2439f2dd2) with grep and sed: file:line, the sleep or ceiling and the assertion after it. Nothing was run. U = risk judgement under load, not reproduced.
- Counts (V, `grep` over 2000 `*_test.go`): 202 `time.Sleep(` lines, 146 `time.After(` or `context.WithTimeout(` lines, 59 `time.Since` / ticker-pattern lines (most `.Sub` hits are the fake `g.clock`, which is fine), 0 files with `t.Parallel`, 8 `testing.Short()` uses.
- Guards: `raceEnabled` / `raceOn` exists only in cmd/d2dview, internal/bot, internal/loot, internal/nav, internal/watch (race_on/off_test.go). None of the rows below is guarded, except where stated. No row is behind a custom build tag (the only tags are `rigs`, `unix` and OS tags). `raceEnabled` skips the ceiling only under `-race`; it does nothing for a loaded plain run, so a guard is not a fix here.
- Shape that matters: a POSITIVE assertion after a fixed wait ("the thing happened by now") fails on a slow box. A NEGATIVE window ("nothing happened for 300 ms") after a proper `waitFor` can only pass late, so it is LOW (listed as a group below).

## Top 20 (ranked)

| # | file:line | pattern | ceiling | asserts | risk | fix |
|---|---|---|---|---|---|---|
| 1 | internal/d2dmesh/mesh_test.go:85 (also 174, 198, 208, 257, 263, 293, 306) | `Sleep(3..5 * Interval)`, Interval 40 ms (line 23), LeaseTTL 300 ms real | 120 to 200 ms | a change is on every node after "3 rounds" (`Paused` true on b and c) | HIGH | replace the sleep by the existing `eventually` (3 s deadline) for the positive checks; keep the round bound as a count of exchanges (a round counter in the fake transport) instead of time; fake clock for LeaseTTL |
| 2 | internal/watch/video_test.go:139 (Linger 300 ms at :131) | `waitFor` then `Sleep(450ms)` | 300 ms linger vs 450 ms sleep | rejoin inside the linger keeps one capture: `Starts()==1` | HIGH | a stall of 300 ms between the viewer leaving and rejoining makes it fail; give the video an injectable linger timer (fake clock) or set Linger to 30 s and fire the expiry by hand |
| 3 | internal/viewport/viewport_test.go:250-262 | 8 viewers, 10 fps cap, count captures in about 1 s | `7 <= n <= 13` | capture count within the cap | HIGH | lower bound 7 breaks when the box is slow; assert only the upper bound (cap holds) or count by fake ticks |
| 4 | internal/watch/videofps_test.go:22 | `Sleep(800ms)` with a stalled viewer | 800 ms | `in >= 100` frames and `Missed > 0` | HIGH | no `raceEnabled`, no load margin: wait until `in >= 100` with a 30 s deadline, then assert `Missed > 0` |
| 5 | cmd/d2bot/d2dwire_test.go:150-164 | health grace 100 ms (line 153), then `Sleep(150ms)` | 100 ms | one missed ping is not an exit, then silence past grace is | HIGH | two real calls more than 100 ms apart on a loaded box trip the "must not be an exit" line; drive `d2dHealthWith` with a fake clock |
| 6 | internal/viewport/viewport_test.go:133 | 2 streams, FPS 100, `Sleep(500ms)` | 500 ms | `peak == 2` concurrent captures and each stream has a frame (`Latest`) | HIGH | event wait on `peak==2` and both `Latest` ok with a long deadline |
| 7 | internal/watch/apiadd2_test.go:77, 97, 114 | `Sleep(900ms)` "first probe pass records the starting versions" | 900 ms | after feeding a death, the SSE names the `alerts` topic (5 s window) | HIGH | the pass may not have run yet, so the death is the baseline and no change fires; wait for a probe-pass counter or the first SSE keepalive instead of the sleep |
| 8 | cmd/d2bot/d2dbackend_test.go:185 | `Sleep(2s)` "a few goal-manager and runner ticks" | 2 s | log contains `to=traveling` and `travel to Blood Moor` | MED to HIGH | poll the log with a 30 s deadline |
| 9 | internal/viewport/viewport_test.go:68 (Idle 100 ms at :59) | `Sleep(400ms)` then 300 ms window | 400 ms | capture stopped and `Status().Running` false after idle | MED | wait for `!Running` with a deadline, then the negative window |
| 10 | cmd/d2bot/play_test.go:73 | `Sleep(2500ms)` "a few polls and the death event" then `StopRec` | 2.5 s | the session dir holds exactly 4 entries (line 80) | MED | wait for the 4 entries with a deadline before stopping |
| 11 | internal/bot/questauto_test.go:90 (also :64) | `Sleep(300ms)` after `Start` | 300 ms | knob 0: log contains `talk Akara` (positive); knob 1: absent | MED | `waitFor` the call log for the positive case; the negative case is fine |
| 12 | internal/watch/video_test.go:60 (`waitFor`) | 400 iterations x 5 ms | about 2 s plus sleep drift | every video test's "left", "rejoin", viewer counts | MED | the helper is shared by the whole file; raise to 30 s (a pass returns at once) |
| 13 | internal/d2dmesh/mesh_test.go:50 (`eventually`) | deadline 3 s | 3 s | convergence with real 40 ms gossip | MED | 30 s |
| 14 | cmd/didlebundle/run_test.go:213 (`waitFor`) | 2000 x 1 ms sleeps (sleep stretches under load) | about 2 s nominal | fake runner state | MED | deadline 30 s |
| 15 | internal/d2dreplay/replay_test.go:120, 184 | `Sleep(50ms)`, `Sleep(150ms)` "give the tap's idle stop a moment" | 50 to 150 ms | the run ends cleanly after the fake quits | MED | wait on the tap-closed signal |
| 16 | deploy/container/entrypoint/main_test.go:34, deploy/container/image_test.go:109, internal/launch/zombies_test.go:41 | `Sleep(200..500ms)` "child is now a zombie" | 200 to 500 ms | the child exited and is reaped or reported as a zombie | MED | poll `/proc/<pid>/stat` for state Z with a deadline |
| 17 | internal/memfd/memfd_test.go:203 (`waitSock`), internal/questboard/desk_test.go:23, cmd/d2soak/sidecar_test.go:144 | `waitFor` loops of 100 x 20 ms, 200 x 10 ms, 300 x 20 ms | 2 s, 2 s, 6 s | socket appears, hand-in finishes, sidecar state | MED | 30 s deadlines |
| 18 | internal/bot/playeraction_test.go:307 | `time.Now` delta of real time | `playerActionGap/2` = 5 s | second command ran in under 5 s | MED to LOW | 5 s is wide; use the fake clock or a run counter |
| 19 | cmd/d2scenario/tap_test.go:94, 222 | `WithTimeout` 150 ms and 400 ms around a tapper | 150 to 400 ms | "falling back" is logged (line 222) before the context ends | MED (U: line 94 not read) | wait on the log, cancel after |
| 20 | cmd/d2dview/view_test.go:268, 285 | `Sleep(250..300ms)` | 250 to 300 ms | not read in detail | MED (U) | read the 2 s pacing sleep note in timing-tests.md; same event-wait fix |

## The rest (counted, not ranked)

- About 25 NEGATIVE windows after a proper `waitFor`: internal/bot earlyfix:35, leveling:155 and 192, boardmode:57 and 123 and 185, playcapsynth:29, noprofile:46, cmd/d2bot hallwire:89 (200 ms) and proposewire:79 (2.5 s), watch tapcapture 140, 217, 239, 276, bus_test (bot 36, d2bot 40), viewport:259 (3.5 s idle), d2watch stream_test:74-76. LOW: they can only pass late. Cost is wall time (the 3.5 s and 2.5 s ones) more than flakiness.
- About 12 expected-timeout tests where load cannot break the outcome (input client_test:97 50 ms vs 300 ms server, d2dctl TestTimeoutAndContext, cmd/d2dnode main_test:66, task harden_test:91, replay_test:109, bot zz_cover_task:61). LOW.
- Windows-only or env-gated: cmd/didlebundle/e2e_windows_test.go (3 s and 20 s sleeps), internal/viewport/live_test.go (skips without `D2VP_DISPLAY`), cmd/d2bot/respeclive_test.go (live, 500 ms loops). Not on the default Linux gate.
- Real-time ceilings already generous or guarded: runner_test:933 (3 s, comment says tight bounds flake), tester_report_sec_test:205 (10 s), loot lootshadow:283 and the timing-tests.md table (raceEnabled).
- Fake-clock Sub/Since checks (internal/bot, internal/combat, gclock): not wall time, ignored.
- goals/clock_test:24 and cmd/d2bot/goalsclock_test:132 run the same scenario at two wall pauses and compare: a ratio shape, LOW.
- Remaining small `Sleep` calls of 1 to 20 ms inside poll loops (about 100 lines): LOW.

## Suggested order of work

1. Rows 1 to 7 are the same shape as today's three fixes (fixed sleep, then a positive assertion on a real timer of 40 to 900 ms). One card each per package (d2dmesh, watch, viewport, d2bot) keeps ownership clean.
2. Rows 12 to 14 and 17 (shared `waitFor` helpers): one-line deadline raises, safe because a pass returns at once.
3. Add a `tools/ci` grep that flags a new `time.Sleep(` followed within 3 lines by `t.Fatal` unless the line carries `// timing-ok: <reason>` (U: not built; would need a card).

## Open

- Rows 19 and 20 were not read to the assertion (U). Row 3 line numbers are approximate (the cap check is the `fc.nexts.Load()` bound at about line 261).
- Whether `-p 4` on the merge worker, not load on the small box, is what the gate sees: not measured here.
