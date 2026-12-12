# Night rehearsal, 2026-12-11 (dry runs only)

> status: rehearsal record for the night of 2026-12-12 (window 00:00 to 08:30 EST). Sheet: `docs/process/night-2026-12-11-commands.md`. Nothing was started, stopped or pinned; every command below was a dry mode or a read. Tags: V = seen in this rehearsal, U = unverified.

Rehearsed 12:17 to 12:45 EST on origin/main `874ef0c0f` plus the merges listed under "Merge state".

## Merge state

Waited 20 minutes (12:17 to 12:37). NOT merged at the end of the wait: #2938 `agent/roamloop` was still `running` (preflight, 23 min after queueing) and #2939 `agent/soakfreeze` still `queued`. #2937 stallwatch is merged. The dry outputs below therefore do NOT include the roamloop fix (the frozen-clock seed 6111 symptom) or the soak freeze check; the stallwatch watchdog does catch the freeze and releases the slot, but the fix is what keeps the seed from being burnt. Re-run `tools/night.sh pin --dry` and the soak/drain dry modes once both are merged (23:05 gate).

## Dry outputs (night worktree detached at origin/main, V)

- `tools/night.sh status`: load 10.5 on 16 cores (the worker host is busy by day); no night state yet; `d2d.current` is the `e882f88b` linuxbuild; soak dirs: only the old `run-E`. The closing line still says "next: pin then soak at 22:00" (stale text, harmless; the sheet's times win).
- `pin --dry`: fetch ok; macsoakfix present on origin/main; would advance the worktree to origin/main; would write `night-engine-commit.txt`. The existing file holds an OLD commit, so `soak` and `drain` refuse until `pin` runs at 23:30 (V: `soak --dry` printed "REFUSED: night worktree HEAD differs from night-engine-commit.txt").
- Config hash (V, `go run ./cmd/effcfg --app --check` in the night worktree): `bfaf8094fdc6`, 12 features and 2 off items hold. Matches the sheet.
- `flip --dry`: "already on the shipped build" (`d2d.line20261209-e882f88b-linuxbuild`).
- `soak --dry` (V, with a scratch pin file for HEAD via `NIGHT_CACHE`, nothing written under the real cache): run `night-2026-12-12`, start 2026-12-12 00:00 EST, end 08:00 EST, window end 08:30 EST; command `WT=<night worktree> SOAK_RUN=night-2026-12-12 tools/agentrun.sh linuxsoak5w --ttl 86400 -- tools/linuxsoak-launch.sh`; launcher dry: "nothing created". Bundle: the 0.1.6 rc tarball, tag `1767faa24`, effective config `bfaf8094fdc6`.
- `drain --dry` (3 slots): engine pin `e882f88b`; `ANDY_OUT=~/.cache/andyrecert/night-2026-12-12 ANDY_SLOTS=3`; command `... tools/agentrun.sh andyrecert --ttl <s> -- tools/provingground/andyrecert.sh drain`. At 12:20 the ttl printed 72848 s (to 08:35 tomorrow); at 23:50 it is about 31900 s. Slots print seeds 6110, 6111, 6111: the repeat is a dry artefact (the dry slot releases its claim at once; a real run keeps the `.claim` dir, V from reading `andyrecert.sh`), so real seeds are 6110, 6111, 6112. Window: `ANDY_NEED_SORC=490` fits from 00:00 (510 min).
- Stallwatch (V, grep): `andyrecert.sh` line 47 runs `tools/provingground/stallwatch.sh poll` per row (default 10 min frozen clock, polled every 60 s); a stall writes `STALLED:` and `INVALID-STALLED` to RUN.txt, exit 75, slot released.
- `tools/morning.sh` with no state: prints "night UNKNOWN (no state file)", no slots, "nothing here is guessed". Both nightly timers show `active`. Three old failed mergeq rows listed (paldiffs x2, questgatefix), none from this week.
- Side effect of the dry drain: it created the EMPTY folder `~/.cache/andyrecert/night-2026-12-12` (`mkdir -p`). Empty, so `--go` accepts it (U: the refusal only fires on a non-empty run folder per the sheet).

## Mac host (read only, V)

- Load 1.1 to 1.8 on 10 cores, 11 GB free, 113 GB disk.
- Something is running there already: a `d2d` headless process (act2m4 data, seed 3801, started by another job) plus the Flutter `didle_ui` app. Not ours; it competes for the Mac host tonight. Ask its owner to finish it before 00:00.
- `labmac.sh official --dry` is the certifying-run wrapper, not the soak; the soak command is `tools/macsoak.sh [--dry-run]` run ON the Mac. Not run (it needs a bundle folder first).
- What exists on the Mac host: `macsoak-0.1.6/` holds `didle-0.1.6-darwin-arm64.tar.gz`, `effcfg`, `effrepo`, run folders C to F with `run-E.sh` and `run-F.sh`, and game folders `Diablo II soak-C` to `soak-G`. `run-G` does not exist; `soak-G` game folder does (U: whether it is clean).
- Tonight's Mac command is therefore NOT ready to paste: the sheet says "U". Template (run-F.sh): `export DIDLE_DEV=1 SOAK_TAP_S=1200 TRIP_SHIPPED=0`, then `bash tools-G/macsoak.sh --bundle <run-G>/bundle/didle-0.1.6 --game "<game>/Diablo II soak-G" --name <Hero> --class Sorceress --hours 8 --out <run-G>/out --effcfg-bin ... --effcfg-repo ... --bundle-sha256 9860ced38cffd8a9781777bede1fcdaad470b29ae0765015be9a67ffaa5b89fc`, with `HOME` pointed at `<run-G>/home`. It needs a run-G folder (unpack the tarball, copy the current `macsoak.sh` as `tools-G`) and one `--dry-run` first. The sha above is the 0.1.6 tarball (S: copied from run-F.sh).

## Manual steps tonight, in order

| Time (EST) | Step | Command or action |
|---|---|---|
| before 22:55 | worker-host check | owner's gaming PC: if they are playing, stop; today it already runs at load 17 on 16 cores |
| 22:55 | stop both timers | `systemctl --user stop d2-pg-nightly.timer d2-nightly-race.timer`, then `is-active` (both inactive) and `list-units --state=running 'd2-*'` (a service already running is not stopped; now `d2-draft`, `d2-streamctl` only, unrelated) |
| 23:05 | gates | `git merge-base --is-ancestor eaecc7f01 origin/main`; `tools/mergeq.sh list` idle; `labrun hosts` |
| 23:30 | pin | `tools/night.sh pin` then expect hash `bfaf8094fdc6` |
| 23:40 | flip | `tools/night.sh flip --dry` (no-op expected) |
| 23:45 | arm soak | `START_AT=00:00 tools/night.sh soak --go` |
| 23:50 | arm drain | `tools/night.sh drain --go` |
| 23:55 | Mac soak | prepare run-G as above; start at 00:00; export `MAC_LABRUN_HOST` and `MAC_SOAK_OUT` |
| 00:30, 02:00, 05:00 | status | `tools/night.sh status` |
| about 01:10 | Mac h1 sample | tail its `samples.log` |
| 08:30 | morning | `MAC_LABRUN_HOST=.. MAC_SOAK_OUT=.. tools/morning.sh`, restart timers when `slots alive` is 0 |

Possible blockers (V unless marked): stale pin file (fixed by the 23:30 pin); the Mac command not prepared and a foreign `d2d` on the Mac host; high daytime load on the worker host (pin refuses above 2 per core, so re-check at 23:30; U for night load); another agent's mergeq run during the night; the owner playing on the worker host.

## Go / no-go

| # | Check | Result |
|---|---|---|
| 1 | roamloop merged | NO (running at 12:37); needed before 23:30 or accept a stalled-and-released seed |
| 2 | soakfreeze merged | NO (queued at 12:37); soak runs without the freeze check if late |
| 3 | stallwatch wired in the drain rows | GO (V, `andyrecert.sh` line 47) |
| 4 | config hash `bfaf8094fdc6` | GO (V, effcfg check) |
| 5 | engine `e882f88b` is `d2d.current` | GO (V, flip dry: already shipped) |
| 6 | soak dry: start 00:00, end 08:00, window end 08:30 | GO (V) |
| 7 | drain dry: 3 slots, seeds 6110 to 6112, ttl computed from the clock | GO (V; the repeated 6111 is a dry artefact) |
| 8 | morning.sh with no state | GO (V: reports unknown, guesses nothing) |
| 9 | Mac soak command | NO-GO as written (U): run-G not prepared, a foreign `d2d` runs on the Mac host |
| 10 | worker host load, owner playing | WATCH: load 10 to 18 on 16 cores by day; decide at 23:30 |

Verdict: CONDITIONAL GO for the Linux soak and 3-slot drain, provided roamloop is merged by 23:05 (else say the seed risk to the owner); NO-GO for the Mac soak until run-G is prepared and its dry run passes.
