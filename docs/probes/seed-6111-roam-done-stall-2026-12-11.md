# Seed 6111 "roam: done" stall: frozen game clock for 5.4 hours (card stall6111, 2026-12-11)

> status: diagnosis, read-only. Nothing was started, stopped or changed. Tags: VERIFIED = a quoted log line, count or `file:line` read this session; UNVERIFIED = inferred. Times EST. Target: classic 1.14d lab build. Sources: the recert run folder of seed 6111 (`bot.log`, `taps.log`, `board.jsonl`, `RUN.txt`, `run.log`, `slots.log` under the andyrecert summary directory; seeds 6110 to 6115 compared) and the bot source at the tip named in `RUN.txt` (`f2da05a42`). Related: `docs/probes/potion-open-questions-2026-12-11.md` (branch `agent/potionq`, section 1), `docs/probes/standin-soaks-h6-stall-2026-12-11.md`.

## Answer in five lines

- It is a BOT bug, not a harness or d2d bug. The hero fell into a loop that never sleeps, so the lockstep game clock (which only advances when the bot waits) stood still. VERIFIED that the clock froze and the loop never waits; the exact stuck flag is UNVERIFIED but one candidate fits every fact (section 4).
- Not hung: d2d answered `state` reads to the last second; only the `step` verb stopped being called (section 1).
- Same defect class as TASK-1103 "cainspin" (a path that sweeps a cleared area and never sleeps). That fix covered the cleared-area path and left this sibling path open (section 3).
- Only seed 6111 froze; the other five never had a single frozen `pace` sample (section 2).
- Smallest repro is an offline rig test on `sweepPass` with `farm.pending` set and no leveling slice (section 5). Fix: one pause plus one pending drop; plus a no-time watchdog so any future instance fails loudly in minutes, not after 5 hours.

## 1. What happened (VERIFIED, bot.log of 6111)

| Fact | Evidence |
|---|---|
| Last normal play at 03:06:5x, clvl 15, Blood Moor | `"msg":"state","from":"traveling","to":"clearing","activity":"Quest: fighting (Level up to 16)"` at 03:06:54.16; `status ... "level":15 "area":2` at 03:07:00 |
| Farm reset decided 40 ms earlier | 03:06:54.18 `farm reset: zone Blood Moor cov 96 rate 2 vs fresh 2 overhead 3` |
| Recovery started at once (gold 17) | 03:06:54.22 `recovery: start (gold 17 < kit 500)` `"cycle":8`; 03:06:54.18 `arbiter shadow ... chain chose quest, arbiter would choose recovery/farm_gold` |
| Last real action | roam leg of 18.96 s ending 03:07:04.43, callers `nav.(*Navigator).roam < explore < Explore < main.moverAdapter.Explore < bot.(*Runner).sweepPass` |
| Then only this | 03:07:04.43 `roam: done {"visited":359,"points":359,"legs":284}`, followed by the same line forever. Every line after 03:07:04 (histogram of msg): 970 `roam: done`, 970 `last line repeated`, 646 `d2dtrace`, 646 `nav.trace snapcallers`, 323 `pace`, 1 `tick`, then shutdown lines. No `area cleared`, no `area abandoned`, no `quest area explored ... giving it up`, no state change. |
| Lines per hour | 03h 10106, 04h to 07h 660 each, 08h 354 (potionq doc, same count reproduced here) |
| Active chain at the stall | the one `tick` line: `"chain":"recovery" ... "recovery":0 ... "pack_gold":17 ... "vtMs":42524200` |
| Game clock frozen | every `pace` line from 03:08:21 to the end carries `"virtual":42524000000000` and `d2dtrace` carries `"steps":374128,"ticks":1063110`, identical at 03:07:18 and in the last sample 5.4 h later. A scan of all `pace` lines: 322 consecutive samples with unchanged `virtual` starting 03:08:21 |
| d2d alive and answering | `d2dtrace` `state n=517644` at 03:07:18, `n=526573` at 03:09:18: reads kept growing (about 1.5 ms each) while `step n=374128` never moved. At shutdown: `d2d: Save and Exit requested`, then `d2d channel not answering: d2d process pid ... still running; socket file is gone` (that is the expected exit sequence, not a hang) |
| Loop rate | `last line repeated ... "times":405,"in":26000000000` = about 15 `roam: done` per wall second, each with a `state` read (`snapcallers`: `env.(*Env).Snapshot < bot.(*execBackend).Holds < bot.taskActs.bossDead`, and `observeWait < roam`) |
| Not restarted | one `d2bot start`, `RUN.txt` "ttl window end, not a try", exit 143 (potionq doc, VERIFIED there) |
| Harness side effect | `taps.log` last line `03:05:57 playcap resume (virtual 42063 s): HTTP 200`; no tap after the clock froze (consistent with taps keyed to virtual time; the tap rule itself UNVERIFIED) |

What "roam: done" means: `internal/nav/roam.go:337` logs it when the coverage walk has no unvisited point left (`pick < 0`) or its leg budget is spent, then returns `ErrExplored`. The mover adapter turns `ErrExplored` into success (`cmd/d2bot/adapters.go:31-36`). Here `visited=points=359`, so every call returns at once.

Why the clock stops: under lockstep the game advances only when the bot calls `Clock.Sleep` (the d2d clock steps frames in it, `internal/d2denv/env.go:271`); state reads do not step (`d2dtrace` above). A loop of "observe, decide, act with no sleep" therefore runs forever at zero virtual time. The code already says so: `internal/bot/goal.go:1625-1627` ("under lockstep only moves when the bot waits (TASK-1103)").

## 2. Other seeds (VERIFIED, same scan on all six bot logs)

| Seed | `roam: done` total | longest run of unchanged `virtual` in `pace` samples |
|---|---|---|
| 6110 | 260 | 0 |
| 6111 | 2020 (1.8k of them after the stall) | 322 (from 03:08:21) |
| 6112 | 472 | 0 |
| 6113 | 165 | 0 |
| 6114 | 459 | 0 |
| 6115 | 114 | 0 |

Before the stall 6111 had 79 `roam: done` in three hours, like the others (31, 35, 13 per hour). So "roam: done" itself is normal; only the repetition at frozen time is the bug. No other seed showed a frozen clock at any time.

## 3. Relation to the other stalls

- TASK-1103 "cainspin" (comment at `internal/bot/flail_test.go:95-101`, VERIFIED text): Proving Ground 20261127-232846, a flail hold swept a cleared Tower Cellar 3 every ~4 ms with `roam: done`, "none of it slept, so the lockstep clock stood at 1719 s for 33 wall minutes". Same signature as 6111. The fix covered the path where `l.cleared[area]` is true: `sweepPass` pauses one tick when it kills nothing (`internal/bot/goal.go:1624-1634`). 6111 is a sibling: `cleared[area]` was false, so that guard did not apply (UNVERIFIED which sibling, section 4).
- Stand-in soak h6 stall (`standin-soaks-h6-stall-2026-12-11.md`): NOT the same root cause. There the hero kept fighting, killing and advancing virtual time (2542 and 2666 kills, `2-no-stall` passed); the loop was a decision loop (own safety exits classified as cancelled). Different mechanism, no frozen clock.
- "Park" logic (playcap park, quest-board park): not involved. 6111's `playcap` taps stopped only because the clock stopped, and the board shows `blood_raven` done and Cain chain done at 08:29, so nothing was waiting on a park (`board.jsonl` last rows, VERIFIED).

## 4. Hypotheses, ranked

1. **Stale `farm.pending` plus a recovery chain (best fit, UNVERIFIED in detail).**
   - `farmResetDue` set `f.pending = area` at 03:06:54 (`internal/bot/farmreset.go:170`, log line at 03:06:54.18).
   - The only code that clears `pending` is `farmResetStep`, called only from `LevelTo` (`internal/bot/task.go:1187`; `grep` shows no other caller). Its age drop uses the virtual clock (`farmreset.go:184`, `farmPendingMax` 5 min), which cannot expire at a frozen clock.
   - 40 ms later recovery started and the chain became `recovery`, which sweeps via `sweepPass` without passing through `LevelTo`, so `farmResetStep` never ran.
   - In `sweepPass`, after the explore returns, `if l.farm.pending == area { return nil }` (`goal.go:1725`) exits with no pause and without marking the area cleared. The `defer` pause (`goal.go:1624-1634`) only exists when `cleared[area]` was already true. Next tick: same pass, `roam: done` again.
   - Fits: no `area cleared`, no `area abandoned`, chain `recovery`, `visited=points`, 15 passes per second, zero steps.
   - Does not yet prove: which caller sits above `sweepPass` (the stack is cut at five frames), and the value of `farm.pending`. Both are one log line each (section 6).
2. **Any other `sweepPass` early return with no kill, no clear and no pause** (`goldStop`, `shrineStep`, `emptyAreaLeave`, the quest `finish && !ended` return at `goal.go:1734-1737`). Same effect, same fix. Lower rank: each would normally leave a log line (`area cleared`, `quest area explored ...`, `area abandoned`), and none appears. `exploreGaveUp` cannot count here because `keepRoaming` or the kill counter keeps `f.n` below 2 only if a quest run is open; no `area abandoned` line exists in the whole log (VERIFIED count 0).
3. **A d2d or harness hang** (lowest, mostly excluded): reads kept answering, the socket existed until `Save and Exit`, the process exited normally, and the other five seeds on the same binary and tip did not freeze. A frozen frame stepper would also have stopped `state` growth only if it blocked the main loop; it did not (VERIFIED counters in section 1).
4. **Lockstep time-scale stopped stepping** (PR #855 `--lockstep` / `--time-scale`): not supported. `pace` lines keep reporting wall time with a constant `virtual`, and the `ratio` decays from 3.85 as wall grows; had the scaler failed we would expect `step` errors or a changed `step` n, neither is in the log. UNVERIFIED that no step error was logged elsewhere (d2d log not read; it is outside the run folder).

## 5. Smallest offline reproduction (not run; proposal)

Rig: `newRig(t)` and `g.clock` as in `internal/bot/flail_test.go` (`TestFlailHoldInClearedAreaLetsTimePass`, line 103). A `mem.Fake` world, no game.

1. Put the hero in Blood Moor (area 2), set `g.r.loop.farm.pending = 2`, `g.r.loop.farm.pendingAt = now`, `g.r.loop.broke.on = true` (recovery), `g.r.loop.levelSlice = false`, `g.r.loop.cleared[2] = false`.
2. Use a Mover whose `Explore` returns nil at once (the adapter does that for `ErrExplored`).
3. Run `sweepPass` 50 times. Assert `g.clock.Now()` advanced (today: unchanged) and `farm.pending == 0` after the first pass (today: still 2).
4. Run it for a second build: the same test with a Paladin world, as `flail_test.go` does (`for _, class := range []d2.Class{d2.Paladin, d2.Sorceress}`).

If the test passes unchanged the hypothesis is wrong and hypothesis 2 is next: add the other early returns to the same table test.

Proposed fix (small, one package, not applied here): (a) in `sweepPass`, at the `pending == area` return, drop `pending` when the pass is not a leveling slice or recovery is active, and take `r.pause(ctx, TickMs)` before returning; (b) make `farmResetDue` honour `recoveryActive()` before the `pending` shortcut at `farmreset.go:126`; (c) a generic guard in the runner's action loop: if N (say 200) consecutive actions ran with no change of `Clock.Now()`, force `r.pause` and log `no-time loop: <caller>` with the chain and the `farm`, `loop.cleared` and `broke` state. (c) also protects against every sibling, present and future.

Harness side (no root cause there, but it cost 5.4 h of a drain row): the runner or tapper should read `pace`/`d2dtrace` and fail the row as STALLED when `virtual` is unchanged for 10 minutes of wall time (3 `pace` samples at the 3 min cadence seen here), kill the slot and start the next seed, instead of idling to the window end.

## 6. What to log next (so the next occurrence names itself)

- In `sweepPass`: one `Info` line per return path (`return nil` reasons: pending reset, goldStop, shrine, emptyArea, quest not ended), rate-limited by the existing "last line repeated" collapse.
- When the no-time guard fires: chain, goal, `farm.pending`/`pendingAt`, `loop.cleared` keys, `broke.on`, `levelSlice`, `run` key and kind, and a goroutine stack of the acting goroutine (full stack, not five frames).
- Keep the `roam: done` line but add `"vt"` (virtual ms) so a repeat at the same value is visible in a grep.
- Harness: write `stalled-at=<time>` into `results.json` and `ledger.jsonl` when the watchdog fires.

## 7. Consequence for the recert report

Seed 6111's row is valid for the first 3.1 h only (clvl 4 to 15), as the potionq doc says. The stall is a bot defect found by the recert: cite it as one of six seeds with a frozen clock from 03:07, reproduced class TASK-1103. It would also stop an 8 h soak at the moment it triggers; the trigger is a farm reset decided in the same tick that recovery starts, which needs a gold-poor hero near full coverage of a field (seen once in 6 runs of about 8.5 h; U for the true rate).
