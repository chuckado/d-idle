# Can the Andariel recert drain run on the Mac host tonight? (2026-12-11)

> status: current (task 62200, read-only dry run). Question: can the 3 Sorceress drain slots (seeds 6110 to 6112, row `level.fresh-andariel-sorc-b-recert`, `tools/night.sh drain` / `tools/provingground/andyrecert.sh`) run on the Mac host instead of the worker host. Tags: V = seen on the Mac host or in a file this run, S = secondary (a doc), U = unverified. Nothing was started, stopped or copied on the Mac host.

## Answer: NO for 00:00 tonight

Four blockers, in order of cost. None is a missing data folder: the game data and an arm64 build of the shipped line are on the Mac host.

| # | Missing | Fix | Time |
|---|---|---|---|
| 1 | `andyrecert.sh` does not run on macOS (V: the Mac host has no `timeout`/`gtimeout`, BSD `date` rejects `-d`, bash 3.2; the script uses `timeout -k`, `TZ=EST5 date -d`, `read < <(...)`, `git rev-parse` in a mirror without `.git`) and `labmac.sh official` refuses the row (V: "row ... is not in tools/provingground/scenarios/official.json") | port the script (own clock arithmetic via python3, no GNU timeout), add the row to official.json and register the seeds, one PR, dry run on the Mac host | 2 to 3 h agent work plus a merge |
| 2 | The engine is not provably the pin. A macOS build named `d2d.line20261209-e882f88b` exists (V: Mach-O arm64, sha256 recorded next to it), but it is a copy of the 0.1.6 bundle's `d2d` whose commit was taken "per the coordinator" (S: docs/probes/act2-earned-m4-2026-12-10.md, no BINDING.md found). `release/fork-pins.json` names the macOS build as branch `didle/mac-artifact`, commit prefix `a2b3c04428` (V), not `e882f88b`. `andyrecert.sh` would accept it only because the directory name holds the pin string. | prove the commit (bundle binding file or `--version` banner), or rebuild from the fork at `e882f88b` on the Mac host | proof 15 min; rebuild 40 to 50 min cold (S: CI time in docs/research/macos-m1-engine-2026-12-03.md) |
| 3 | Not valid G1 evidence as it stands (below) | a cross-host determinism qualification, or the owner accepts Mac rows as supplementary | not doable before 00:00 |
| 4 | The Mac host is busy (V): load1 18.9 on 10 cores, a 14 h `d2d` of the Act 2 job (seed 3801, `--lockstep`) running, 115 GB free disk, 6 GB of old run dirs, a UI spike app running. `tools/mac/capacity-mac.sh` answers NO above load1 2.0 per core. Three 490 min slots at nice 19 would also slow the 8 h Mac soak planned for the same window. | wait for the Act 2 job to end | unknown |

## How a drain slot launches d2d (V: read)

- Worker host: `night.sh drain` runs `andyrecert.sh drain` under `agentrun.sh`; each slot is `nice -n 19 tools/provingground/run.sh -id ROW -class Sorceress -seed N -parallel 1`, with `PG_D2D_BIN` = `$LABFORK/bin/d2d.*-e882f88b-linuxbuild` (the pin from `release/fork-pins.json`), game data from `PG_DATA`, no hero corpus needed for a fresh row. The scenario row and seeds come from the repo (`data/seeds/heldout.d/andyrecert.json`).
- Mac host: `tools/labmac.sh run|official` mirrors the repo and starts `tools/mac/pg-mac.sh`, which defaults `PG_D2D_BIN` to `~/maclab/engine/d2d.lab` (V: commit `d7e6d7769` of the lab line, the old engine, not the pin) with data in `~/maclab/data` (V: the 1.14d MPQs, `Patch_D2.mpq`, `d2data.mpq`, `d2char.mpq`, `d2exp.mpq` present) and corpus in `~/maclab/corpus`. `PG_D2D_BIN` can be overridden. The 0.1.6 macOS bundle soaks and the Act 2 job used `~/act2m4/d2d.line20261209-e882f88b/d2d`.
- `andyrecert.sh` is not called by `labmac.sh` at all; the Mac path never went through the drain script (V: grep).

## Is a Mac run valid G1 evidence?

Probably not, and not on its own:
- ADR 0037 item 2: the Andariel table is "8 of 10 per class on the shipped engine"; the recert runbook (`docs/probes/andyrecert-runbook.md`) wants 10 valid runs per class, label Earned, writes after start 0, engine the pin, and the report marks other engines VOID. The shipped line pin is the Linux build `e882f88b`; the pin file lists the macOS build separately as `a2b3c04428` (V). A different binary and platform is a different engine for the gate unless shown otherwise.
- Label: a labrun mirror has no `.git`, so a mirror row is EXPLORATORY and cannot read Earned; only `labmac.sh official` (clean clone of origin/main) can, and it refuses this row today (docs/process/mac-lab.md, "Certifying runs").
- Lockstep equivalence: docs/contracts/d2d-farm.md ("Cross-host determinism as qualification") requires the same sha256 as the reference node and matching state-hash checkpoints on a recorded scenario. A macOS binary cannot have the Linux sha256, and I found no recorded Linux-vs-Mac replay (U: nothing in docs/contracts, ADR 0037 or the macOS engine notes says the lockstep clock gives identical results on both; floating-point and RNG-order differences are not excluded).
- Ledger rows from the Mac carry host role `mac-m4` and must not be mixed into Linux streaks (docs/process/mac-lab.md).

Use of Mac rows: a supplementary, clearly labelled column ("Mac, exploratory") is fine; counting them toward `GATE G1` needs the owner's decision.

## If the owner wants it anyway (earliest realistic: tomorrow night)

1. Port `andyrecert.sh` (or add a `labmac.sh andy` mode that runs `run.sh` per seed through `pg-mac.sh` with `PG_D2D_BIN` set).
2. Prove or rebuild the e882f88b macOS engine; record commit and sha256 in `~/maclab/engine`.
3. Run one slot as a determinism qualification (same seed on both hosts, compare kill outcome and per-minute pace lines) before spending 490 min per seed.
4. Check `tools/mac/capacity-mac.sh` and the 14 h Act 2 job first.

## Tonight instead

Keep the 3 drain slots on the worker host as `night-2026-12-11-commands.md` says; the Mac host takes the one 8 h bundle soak (its shipped-config gate), which is what it already supports.
