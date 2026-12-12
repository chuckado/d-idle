# Worker host restart plan after the owner stop (2026-12-11)

> status: PLAN, nothing here starts by itself and nothing was run for it. Owner order at 11:05 EST: all worker host load stopped. Tags: V = read in the repo today, S = reported to me in the brief (not re-checked), U = unsure or estimate. Related: `docs/process/night-2026-12-11-commands.md`, `docs/process/worker-capacity.md`, `docs/process/update-drill-neo.md`.

## State at the stop (S)

- Stopped, partial: flakes (harden `TestPacingEndToEnd` in `cmd/d2dview`, `TestRegistersAndReregisters` in `internal/dbusmini/sni`; branch `agent/flakes`); Council packaging rebuild (fork branch `didle/council-rounds-pr3` at `bfdd9be9a`, needs rebase on upstream main, rebuild, ship oracle; PR text prepared on `agent/councilfix5`); Opus imbue verification (fork branch `didle/imbue-diff`); next decomposition item `prnext6`.
- Stopped with the owner's approval: five old d2d rebase test instances and three play containers (`d2play-20261125q`, `d2play-20261108`, `d2play-20261128-sorc`; `docker stop`, restart with `docker start`).
- Worker host load was 62 to 82 (16 cores) with `d2-pg-nightly.timer` (23:40) and `d2-nightly-race.timer` (23:10) active.
- Tonight's planned run, 00:00 to 08:30 EST: 3 drain slots (seeds 6110 to 6112), the Linux stand-in soak, one Mac soak. A race run of main is owed (two load-flaky tests). Whole-repo main digest `391b18840c62`.

## Sizing rules used here

- the worker host has 16 cores. The repo rule of thumb is about 1.2 cores per game slot with the knee near 8 concurrent (S; the exact line in `worker-capacity.md` was not re-read, U). Target `load1` under 2 per core, so under 32; hold under 24 when a measured run is on, because load flakiness is what cost us two tests.
- A load of 62 to 82 means the box was at 4 to 5 times its target: the nightly timers plus agent work plus slots. Do not return to that.
- Rule that follows: measured runs (drain, soak, gate) get the box first; everything else waits or goes to another host.

## 1. Order of resumption and load budget

Cores are the expected steady draw, not the peak. Phase gates: start the next phase only when `load1` of the previous one has stayed under its limit for 10 minutes.

| Phase | When | What | Cores | load1 limit |
|---|---|---|---|---|
| 0 | now, owner allows | Nothing new. Check `systemctl --user list-units 'd2-*'` and `labrun hosts`; confirm the stopped items stay stopped; keep both nightly timers stopped (they fire 23:10 and 23:40). | 0 | n/a |
| 1 | owner go, daytime | On the builder host (section 2): flakes (`go test -p 1 -count=3` on the two packages, no `-race`). | 1 to 2 | 16 |
| 2 | after 1 | Council rebase and rebuild on the builder host; the ship oracle (needs Wine) is the only daytime job on the worker host, nice 19, load1 under 8 outside 00:00 to 08:30. One build at a time. | 4 to 8 for the build, then 1 per oracle instance | 24 |
| 3 | tonight 00:00 | Measured night: 3 drain slots (about 3.6 cores) plus the Linux soak (about 1.2 plus tooling). Mac soak on the Mac. | 6 to 8 | 24 |
| 4 | tonight, only if load1 under 24 after an hour and before 00:20 | 4th drain slot (the night sheet's own rule). | +1.2 | 24 |
| 5 | after 08:30 | Race run of main (`-race`, whole repo), the two load-flaky tests rerun alone first. | 8 to 16 for the run | run alone |
| 6 | last | Three play containers back (`docker start`), nightly timers re-armed (`systemctl --user start d2-pg-nightly.timer d2-nightly-race.timer`). | 1 each (U) | 16 |

Never together:

- The race run with any measured run (drain, soak, Proving Ground). It is the load that made tests flake.
- Two Go builds, or a build with a Wine-based oracle run.
- The nightly timers with a manual run of the same job (they would double it); keep them stopped until phase 6.
- Any worker host work with the 23:10 and 23:40 timers armed on a night when the manual night is running; the night sheet stops them at 22:55.
- Decomposition/oracle Wine instances with a drain or soak slot on the same box (they share the Wine and display budget).

## 2. Placement (owner rule 11:30: the worker host is also the owner's gaming PC)

Rule: anything that can run elsewhere goes elsewhere; the worker host keeps only what needs Wine, Ghidra or the Linux game engine, one heavy job at a time, nice 19, load1 under 8 outside 00:00 to 08:30 (inside the window the 24 limit of section 1 applies).

Hosts (S from the brief and `tools/labmac.sh` comments, V for the script text):

- Builder host (`labrun` builder): capped, 6 cpu and 8 GB, one job at a time. Good for Go tests and vet, whole-repo gates, fork C++ builds.
- Mac host (`labrun` Mac, M4): 10 cores, 24 GB, idle, up to 4 lab slots (V `tools/labmac.sh` header; the M1 mini is 8 GB, 1 slot). Go tests, Mac bundle soaks, and Proving Ground runs through `tools/labmac.sh run|official` (V: `docs/probes/amazon-andariel-2026-12-06.md` ran a `bossarena` plan through it).
- Windows PC: UNAVAILABLE, it refuses ssh key login (publickey denied, S). To use it the owner must fix its ssh login (re-enable password or key auth for the lab key on the PC itself); credentials never pass through the coordinator or an agent. Until then nothing is planned on it.

| Job | Placement | Why and what it needs |
|---|---|---|
| flakes (two Go tests) | Builder host for `cmd/d2dview`; Mac host as second choice | Pure Go, `-p 1`, small. The `dbusmini/sni` test needs a D-Bus session (U), so builder host (Linux), not the Mac. Quiet host is the point: both fail under load. |
| Council packaging rebuild | Build on the builder host; ship oracle on the worker host only | Fork C++ build fits the builder (one job, 8 GB: U on peak memory; needs the fork checkout there). The oracle runs the game under Wine. |
| Opus imbue verification | Review anywhere; differential on the worker host | Mostly model time (U). |
| prnext6 decomposition | Trace and brief offline anywhere; oracle on the worker host | Needs Wine and Ghidra. |
| Race run of main (owed) | Worker host in a quiet window, or the Mac host | Builder host is too small for whole-repo `-race` (8 GB, U). The Mac pass is useful but is not Linux-race evidence. If the Mac run passes and the two flaky tests pass alone on the builder, the owner can accept that and skip the worker host. |
| Mac soak | Mac host (already) | Bundle soak, no Wine. |
| Linux stand-in soak | Worker host only | The point is the Linux bundle. |
| 3 drain slots (seeds 6110 to 6112) | Worker host tonight; Mac host only with a verified setup (below) | Pinned engine is a Linux build. |
| Play containers, rebase test instances | Worker host (they live there); stay off | Low value. |

### Can tonight's 3 drain slots move to the Mac host? (U, not verified)

- What exists (V): `tools/provingground/andyrecert.sh` runs `run ROW CLASS SEED` and refuses unless `PG_D2D_BIN` is a build of the pin in `release/fork-pins.json`; its default is a `*-linuxbuild` binary under the fork's `bin`. `tools/labmac.sh official` ships the current commit as a git bundle, clones it on the Mac, reads the engine commit and data version from the Mac's own records, and runs one attempt per seed (`-parallel 1`) with the label OFFICIAL; `labmac.sh sync-corpus` copies the hero corpus; `labmac.sh setup` installs the lab engine record.
- What I could not confirm: that the Mac host has an engine build of the pin (`e882f88b`, the shipped line), the game data the rows need, and the registered seeds 6110 to 6112 on the Mac. A Mac run of the Sorceress row would be a Mac-platform result: whether G1 accepts rows from a different platform than the Linux control is a G1 rule I did not read, so the owner or the gate spec must say.
- Cost: a Sorceress drain row is 490 min, about 1 slot of the Mac's 4 each, so 3 rows would fit the Mac's 10 cores beside the Mac soak only if load stays under 1.5 per core (the 2026-12-11 night plan's own E4 rule); otherwise 2 on the Mac and 1 on the worker host.
- To do it: run `labmac.sh setup` and `sync-corpus`, `labmac.sh official --dry` for each seed (it does everything except the game run) and read what the dry run says about the engine record; if the engine pin is missing on the Mac, build it there or fall back to the worker host. Nothing of this was run.

### Bringing the decomposition container ('wrought') back up (U: it is DOWN, I did not inspect it, no public doc names it)

1. On the builder host: `docker ps -a` and `docker inspect` to see whether it exists stopped (then `docker start`) or was removed (then rebuild from its definition, probably in the ops repo; the owner or its author says where).
2. Inputs it needs in general: the 1.14d game files (read-only mount), a Wine prefix, the Ghidra project with the `game.exe` database, the fork checkout. All mounts must be valid; the builder host's 8 GB is the limit for Ghidra's heap, so check free RAM first (U).
3. Wine on the builder host and the oracle's display: the oracle may need a private display (`tools/guirun.sh`-style Xvfb); if the container cannot run the game there, the oracle falls back to the worker host.
4. Cap its CPU (about 4 cores), run alone (one job at a time on that host), smoke test with one past item before real work.

## 3. Decisions for the owner (4)

1. Where tonight's budget goes: keep the plan (3 drain slots, Linux soak, Mac soak, race run only after 08:30), or drop to 2 slots for a quieter box? The cost is a thinner G1 row set (a PARTIAL with 3 Sorceress rows was already accepted).
2. Should the three play containers and the five old rebase instances stay off until after tonight, and the two nightly timers stay stopped until the morning? Recommended yes: they were the difference between target load and 62 to 82.
3. Council rebuild and ship oracle: run on the worker host in daytime phase 2 (needs Wine, competes with nothing if the box is idle), or wait until after the night and run on a quiet box?
4. Race run of main: the worker host in the morning (full coverage, 8 to 16 cores for the run), or the Mac host (free, but a different platform and not Linux-race evidence)?

## 4. Cost per job (core-hours; U unless noted)

Core-hours = average cores times hours. These are my estimates from the figures in the brief and the night sheet (a drain slot is 490 min, about 1.2 cores per slot); no job was timed for this plan.

| Job | Estimate | Basis |
|---|---|---|
| Drain slot, one (Sorceress, 490 min) | about 10 | 8.2 h times 1.2 cores (UNSURE on the 1.2; V on 490 min) |
| Three drain slots | about 30 | 3 times 10 |
| Linux stand-in soak (8 h) | about 10 to 14 | one game plus tooling, UNSURE |
| Mac soak (8 h) | 0 on the worker host | runs on the Mac host |
| Race run of main | about 8 to 16 | 30 to 60 min at all 16 cores, UNSURE (two tests flake under load) |
| flakes (two packages, a few repeats) | about 1 | nice 19, small packages |
| Council rebuild (rebase, build, package) | about 4 to 8 | one build at 4 to 8 cores for about an hour |
| Council ship oracle | about 2 to 4 | one Wine instance for 1 to 2 h; plus the container bring-up |
| Opus imbue verification | about 2 to 4 on the worker host | mostly model time, the oracle run is short |
| prnext6 | about 2 to 6 | oracle run only, depends on the item |
| Play containers, each | about 1 per hour (U) | idle bot; while stopped, 0 |
| `d2-pg-nightly` | UNSURE, large | Proving Ground tier runs, the heaviest of the timers |
| `d2-nightly-race` | same as the race run | whole-repo `-race` |

Total for tonight as planned: about 40 to 45 core-hours of measured runs over 8.5 h, which is about 5 cores average on a 16 core box: comfortably under target if nothing else runs. Day work adds about 10 to 25.

## Neo update drill

The single owner step for gate G5 (full block and the agent's follow-up are in `docs/process/update-drill-neo.md`):

1. Install the 0.1.5 build into `~/Library/Application Support/d.idle/bundle`, start it once so a hero exists, then quit it.
2. Edit `data/didle.json` in that bundle so it has `"update_channel": "rc"` (the 0.1.6 pre-release must be on the real feed first, checklist item 15).
3. Paste the shell block from `docs/process/update-drill-neo.md` into Terminal in one go; it writes `~/didle-update-drill.txt` and prints it.
4. When the block pauses, start d.idle, wait until its page loads, quit it, press Enter; it then runs the rollback and the hash checks.
5. Send `~/didle-update-drill.txt` to the agent, who runs `tools/updatedrill-evidence.sh` to write `docs/probes/update-drill-real-<date>-macos.md` (needs the line `GATE G5: MET`).
