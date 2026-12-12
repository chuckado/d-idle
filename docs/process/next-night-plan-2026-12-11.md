# Next night plan 2026-12-11 (night of 12-11 to 12-12)

> status: plan only, nothing started. Window: 00:00 to 08:30 EST, owner-approved heavy runs. Runbook: `docs/process/night-runbook-2026-12-10.md`. Tags: V = read from the files named (not re-run), U = unverified or my inference.

## 1. What the overnight drain did (12-11, 00:00 to 08:30 EST)

V: `~/.cache/andyrecert/sum/level.fresh-andariel-sorc-b-recert-611{0..5}/` (RUN.txt, run.log, out/*.bot.log, out/*.board.jsonl, ledger.jsonl). Engine `e882f88b` (the pin), tip `f2da05a42`, 6 slots, all started 05:00Z, all killed at the window end (RUN.txt `ttl window end, not a try`, exit 143, ledger BLOCKED / Unverified). Nothing counts as a try, so the six seeds are reusable.

| seed | final clvl | where at the end | deaths (bot.log) | virtual min at end | virtual/wall |
|---|---|---|---|---|---|
| 6110 | 17 | Rogue Encampment (Andariel `ready`, Countess `needs_potions`) | 3 | 2623 | 5.2 |
| 6111 | 15 | Rogue Encampment (Andariel `needs_gold_farm`) | 0 | 709 at last pace line (U: pace line stale, see below) | 1.4 |
| 6112 | 17 | Rogue Encampment (Malus `needs_gold_farm`, Andariel `available`) | 1 | 2548 | 5.0 |
| 6113 | 17 | Rogue Encampment (Countess `needs_gold_farm`) | 4 | 3104 | 6.1 |
| 6114 | 16 | Rogue Encampment (Blood Raven still `available`, Andariel `ready`) | 5 | 2452 | 4.8 |
| 6115 | 16 | Rogue Encampment (Blood Raven `in_progress`, `too_weak`; Andariel `ready`) | 4 | 2436 | 4.8 |

- Wall time was about 507 min per slot; virtual game time 2400 to 3100 min (40 to 52 virtual hours). Early captures: Den done at game minute 23 to 50 (clvl 4 to 5), Cain at 318 to 1176 game minutes (clvl 11 to 14).
- Attempts: no Andariel fight started in any seed (bot.log has only `boss view: unique` and `act gate unmet: the board holds the boss back` lines, 100 to 314 per seed; `boss run` 47 to 153 and `boss run cancelled from outside` 26 to 98 are for other bosses, per-boss split U). Blood Raven: `blood_raven` chunk done in 6110 to 6113, never finished in 6114 (`available`) and 6115 (`too_weak`); lines mentioning Blood Raven with attempt/park/abandon/exit words: 12 to 32 per seed (U: not a clean attempt count; that is the w-brcount defect).
- Why none finished: progression, not load. V: the heroes ran 5x faster than the game clock (ratio 4.8 to 6.1, the 490 min wall budget is 2400+ virtual min) and sat at clvl 15 to 17 in town with the board holding Andariel back (`act gate unmet`) on `needs_gold_farm`, `needs_potions`, parked optional quests (Malus, Countess) and Barracks deaths (Devilkin, Death Clan, Black Rogue; 14 of 17 deaths in Barracks or Cloister). U: load did slow wall speed but is not the cause: even the slowest seed had 2400 virtual min. Load at slot start was 31.85 (ledger `load1`, 16 cores, 2.0 per core), peaks 50 to 60 were seen later (brief; not re-measured).
- Fixes aimed at exactly this: w-tapskip (merged: optional quests skipped after 2 parks), w-brcount (Blood Raven safety exits count as attempts; not merged), Group 1 merged work. Whether they unstick `needs_gold_farm` / `too_weak` is unproven (U): tonight tests it.
- Cost of the kill-at-window-end rule: `run_one` deletes `snaps` and `pg` after each run, so the per-slot captures at Den, Blood Raven and Cain (clvl 4 to 14) are gone; a stuck hero cannot be resumed.

## 2. Cheapest experiment sequence for tonight

Goal: evidence for 0.1.8 gates, mainly G1 (Andariel kills, 8 of 10 per class, `release/gates.json`, runbook `docs/probes/andyrecert-runbook.md`) and the 8 h stand-in soaks (`docs/process/soak-gates.md`).

Build: origin/main plus branch `agent/w-brcount` (eaecc7f01, tip of 2665b1581 and eaecc7f01; 7 files, `internal/bot` and `internal/attempt` only, no engine files, no knob changes seen in the diffstat: U, the `effcfg --check` hash must still read `bfaf8094fdc6`, else stop). The pin step of `night.sh` advances to origin/main only, so w-brcount must be merged to main before 22:00 (decision D1). The mercenary rule branches stay out (held for 0.1.9). Engine stays the pin `e882f88b` (`d2d.line20261209-e882f88b-linuxbuild`, already `d2d.current`; V: `night.sh status`).

Why this is already cheap: one fresh Sorceress slot (490 min) is the unit; no shorter route to a G1 row exists (the rows are fresh-start EARNED runs). So the saving comes from not wasting slots.

| step | what | cost | notes |
|---|---|---|---|
| E0 | `night.sh pin --dry`, `pin`, `effcfg --check` | minutes, idle host | gate for everything; refuses above 2 load per core |
| E1 | Linux stand-in 8 h soak (`linuxsoak5w`, `launch.sh` waits for 00:00) | about 1 slot-equivalent (U) | gate table h1/h4/h6/h8; h8 clvl floor 14 |
| E2 | Andariel recert drain, Sorceress seeds 6110..6115, reused (not tries) | 3 slots (see load) | first 3 of the queue: 6110, 6111, 6112; the rest wait for tomorrow |
| E3 | Mac host: one 8 h bundle soak (`tools/macsoak.sh`, run F tail path is a guess, U) | one Mac slot, 10 cores | independent of the worker host load |
| E4 | M4 earned runs (Mac) | on the Mac, in parallel with E3 only if load stays under 1.5 per core (U: unmeasured) | else tomorrow |

Honest limit (V arithmetic): G1 needs 10 valid runs per class. Tonight can give at most 3 Sorceress rows and 0 Paladin rows (a Paladin slot is 96 min, so Paladin rows can run in the same slots after a Sorceress is killed or finishes; the drain script does not schedule that, run by hand: U). Tonight yields an Andariel table with 3 rows and `GATE G1: PARTIAL`, not MET. Say this to the owner before the night.

### Capacity and load discipline

- V: previous night: 6 drain slots at `nice 19` plus the Linux soak plus merges and agents gave load 32 at start and 50 to 60 later on 16 cores. Roughly 4 to 5 load units per slot (U: derived from load 31.85 with about 7 runs and other work).
- Limit proposal: stay under 2.0 load per core, i.e. about 32 on the worker host, and target 1.5 (24).
- Proposed concurrency on the worker host: 3 drain slots (`ANDY_SLOTS=3`) plus 1 soak (E1) = 4 runs, expected load 16 to 22 (U). Add a 4th slot only if load1 stays under 24 after one hour (`tools/night.sh status`), then `ANDY_SLOTS=1` second `drain` adds it (the claim mkdir files make that safe; but the start-by rule refuses after 00:20: no late slot, so decide at 00:00). Therefore start 3, not 4.
- Must NOT run concurrently with E2/E1: whole-repo `go test` / `-race` (the nightly race timer and `d2-pg-nightly.timer` are stopped until 08:30: keep stopped), merge queue preflights beyond one at a time (`mergeq` preflight runs clean-merge plus `go run ./cmd/leakcheck`), other agents' the worker host Go builds, any other game instance, the Proving Ground T3/T4 jobs, heavy `labrun` jobs on the worker host from other sessions. Light per-package Go tests at `nice 19` are allowed by the private rules but cost load: avoid 00:00 to 02:00. Nothing may kill the runs: do not `agentreap` them.
- The Mac host (10 cores, 24 GB, the Mac labrun host): one soak (E3) uses it; keep the M4 earned runs (E4) off until the soak has passed its h1 check; if Mac load1 per core stays under 1.5 start E4 at 02:00, else not tonight (U).

## 3. Start time plan (EST), exact commands

From the night worktree (`~/code/d2lod-wt/main-night`, or any checkout of main with `tools/night.sh`). Always `--dry` first.

| Time | Command | Note |
|---|---|---|
| 21:00 | `tools/mergeq.sh list`; confirm agent/w-brcount merged (D1) | else D1 fallback below |
| 22:00 | `tools/night.sh status`; `tools/night.sh pin --dry`; `tools/night.sh pin` | writes `~/.cache/tick/night-engine-commit.txt`; update `NIGHT_BASE` if main moved (U: it still names 1767faa24) |
| 22:10 | `tools/night.sh soak --dry`; `tools/night.sh soak --go` | `linuxsoak5w`, ttl 86400, `launch.sh` waits for 00:00 |
| 22:15 | start the Mac soak (E3) from the Mac with `tools/macsoak.sh --bundle ... --hours 8`, via `the Mac labrun host` (exact line: owner or the macdeploy card; U, I did not verify the current bundle path) | after `macsoakfix` is on main |
| 23:30 | `tools/night.sh flip --dry`; nothing to do if `d2d.current` is already the pin (V: it is, at 09:00 12-11) | no runs active then, else skip |
| 23:50 | `tools/night.sh status` (load must be under 2 per core with no run active) | |
| 00:00 | `ANDY_SLOTS=3 tools/night.sh drain --dry`, then `ANDY_SLOTS=3 tools/night.sh drain --go` | U: `night.sh drain` may not forward `ANDY_SLOTS` (the underlying `andyrecert.sh drain` reads it; check with `--dry` output); start no later than 00:20 |
| 01:00 | `tools/night.sh status`; record load; decide E4 | |
| 04:00 | h4 soak check; `tools/night.sh status` | |
| 08:30 | runs end (ttl); `tools/morning.sh`; then `systemctl --user start d2-pg-nightly.timer d2-nightly-race.timer` | |

Changed from last night: none in the commands. Not done (D5): `run_one` in `tools/provingground/andyrecert.sh` deletes `snaps` and `pg` at the end, so a killed slot leaves no capture to resume or inspect; that is a code change on its own card.

## 4. Owner decisions needed to start

- D1 (needed): merge `agent/w-brcount` (eaecc7f01) to main before 22:00, or run the night on main without it (then G1 evidence says nothing about the Blood Raven fix). Fallback: build in a second worktree (`git merge agent/w-brcount` in a detached copy of main-night); then the config check and the pin note must name that commit.
- D2 (needed): accept that tonight gives a PARTIAL G1 table (3 Sorceress rows, 0 Paladin), and the choice of 3 slots, or demand 5 to 6 slots at the price of load 30 to 50 and slower wall (U: a 4.8x clock rate at load 32 suggests it still works, but sluggish rows risk the same non-finish).
- D3 (needed): Mac host use tonight: one soak (E3); whether the M4 earned runs (E4) run in parallel, or tomorrow.
- D4 (needed): confirm the nightly timers stay stopped until 08:30 and no merges beyond one at a time run during the night.
- D5 (optional, a follow-up card, not for tonight): stop `run_one` deleting the snaps, and add an early-out for a seed that is stuck in town with the Andariel gate held for hours.
- D6 (optional): a Paladin row each (96 min) after a Sorceress slot ends early, run by hand.

## Open questions

- Whether `needs_gold_farm` and Barracks deaths are a bot defect or a plan table issue (needs the d2-sme or a morning log read; the overnight bot.logs are 228 MB each, kept until the morning cleanup).
- 6111 shows virtual/wall 1.4 on its last pace line against 5 on the others; the cause is not read (U).
