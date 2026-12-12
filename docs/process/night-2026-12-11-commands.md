# Night 2026-12-11 command sheet (window 00:00 to 08:30 EST on Sat 2026-12-12)

> status: rewritten 2026-12-11 for the owner's window (00:00 to 08:30 EST, 510 min, no midnight crossing; the owner allows unlimited concurrency there). Replaces the 23:00 to 07:00 draft. Runbook: `docs/process/night-runbook-2026-12-10.md`; plan: `docs/process/next-night-plan-2026-12-11.md`. Tags: V = seen in a dry run or test, U = unverified. Nothing here starts by itself; every start is a `--go`.

Window arithmetic (V): a Sorceress drain slot needs 490 min and starts at 00:00, so it ends about 08:10, inside 08:30. The default `ANDY_NEED_SORC=490` is right; no override and no `ANDY_END_EPOCH`. The 8 h soak from 00:00 ends 08:00.

Owner decisions: 3 drain slots (`ANDY_SLOTS=3`, seeds 6110, 6111, 6112), the Linux stand-in soak on the worker host, one Mac soak; a PARTIAL G1 (3 Sorceress rows) is accepted. Run from the night worktree (`night.sh` defaults `NIGHT_WT` to it):

    cd ~/code/d2lod-wt/nightrun

Night id (V): the date the window ends, `2026-12-12` tonight. It names this night's folders: soak `~/.cache/linuxsoak5/run-night-2026-12-12`, drain `~/.cache/andyrecert/night-2026-12-12`. `--go` writes them to `~/.cache/tick/night-state.env`; `tools/morning.sh` reads that file, so it reports tonight and nothing older. A folder that already holds a run is REFUSED with the `mv` command printed; nothing is reused or moved by a tool.

## 22:55 stop the nightly timers (BEFORE 23:10: d2-nightly-race fires 23:10, d2-pg-nightly 23:40)

    systemctl --user stop d2-pg-nightly.timer d2-nightly-race.timer
    systemctl --user is-active d2-pg-nightly.timer d2-nightly-race.timer     # both: inactive
    systemctl --user list-units --state=running 'd2-*'                       # a service already running is not stopped by the timer stop; wait or ask
    tools/agentreap.sh --list | grep alive                                   # report others' jobs, do not reap them

## 23:05 gates

    git -C ~/code/d2lod-bot fetch origin -q; git -C ~/code/d2lod-bot merge-base --is-ancestor eaecc7f01 origin/main && echo merged   # w-brcount (#2914): V merged at 10:10 on 12-11
    tools/mergeq.sh list             # no preflight running; mergeq entries of the day done
    labrun hosts                     # worker host load; pin refuses above 2 per core

If w-brcount is NOT merged at 23:30, skip the pin step and run the night on the worktree as it is: `night.sh soak` and `drain` then refuse only when HEAD differs from a recorded pin (none recorded: the soak prints a WARN).

## 23:30 pin (engine and config)

    tools/night.sh status
    tools/night.sh pin --dry         # fetch ok; would check config hash bfaf8094fdc6; would record origin/main
    tools/night.sh pin               # advances the night worktree, writes ~/.cache/tick/night-engine-commit.txt
    git -C ~/code/d2lod-wt/nightrun merge-base --is-ancestor eaecc7f01 HEAD && echo has-w-brcount

Expect: config hash `bfaf8094fdc6` ok (else STOP, do not start); engine `d2d.line20261209-e882f88b-linuxbuild` already `d2d.current`.

## 23:40 engine flip (expected no-op)

    tools/night.sh flip --dry        # "already on the shipped build" when d2d.current is e882f88b
    # rollback if a run does not start: cd ~/d2d-lab/fork/bin && ln -sfn d2d.rebase-20261208-e1c33aac-linuxbuild d2d.current

## 23:45 arm the Linux stand-in soak (it waits for 00:00 itself)

    tools/night.sh soak --dry        # prints "run night-2026-12-12 ...; start 2026-12-12 00:00 EST, end 2026-12-12 08:00 EST, window end 08:30 EST"
    START_AT=00:00 tools/night.sh soak --go    # agent linuxsoak5w ttl 86400 -> tools/linuxsoak-launch.sh -> agent linuxsoak5e (8 h + 10 min ttl)

`tools/linuxsoak-launch.sh` replaces the old `~/.cache/linuxsoak5/launch.sh` (outside the repo, hardwired to run E). Its identity comes from `night.sh` defaults (`NIGHT_SOAK_BUNDLE/TAG/CFG/SHA`: still the 0.1.6 rc bundle; override all four for another release). It refuses: a missing or non-matching bundle, a run folder with a non-empty `out/` (prints `mv <run> <run>-<mmdd>-old`), a soak that would end after 08:30 EST, a worktree other than the night one. A `START_AT` that passed up to 30 min ago starts now, older means tomorrow; the resolved times are always printed.

Stale folders from earlier nights (`run-E`, `andyrecert/sum/level.*`) are no longer reachable by tonight's ids, so nothing has to be moved; to tidy, run yourself: `mv ~/.cache/linuxsoak5/run-E ~/.cache/linuxsoak5/run-E-1211` and `mkdir -p ~/.cache/andyrecert/sum-1211-killed && mv ~/.cache/andyrecert/sum/level.* ~/.cache/andyrecert/sum-1211-killed/`.

## 23:50 drain, 3 slots (it waits for 00:00 itself)

    tools/night.sh drain --dry       # engine e882f88b; slots take seeds 6110, 6111, 6112 (V in a dry run at 10:10: "slot N would run ... Sorceress 611x")
    tools/night.sh drain --go        # ANDY_SLOTS=3 (NIGHT_SLOTS), ANDY_OUT=~/.cache/andyrecert/night-2026-12-12, agent andyrecert, ttl = arming time to 08:35 EST

Each slot is `nice 19` and killed at the window end by `andyrecert.sh`. The ttl is computed from the clock (a fixed 31000 s armed at 23:30 would end at 08:06 and cut a seed). A 4th slot only if load1 stays under 24 after an hour, and not after 00:20.

## Tapper arms (ANDY_TAPSKIP)

The stand-in tapper of the Andariel rows (harness, `cmd/d2scenario/tap.go`; the shipped bot is unchanged) gives up the optional quests Malus and Countess after 2 parks, which costs the hero an estimated 15 to 40 percent XP (docs/probes/tapskip-xp-sign-2026-12-11.md). `ANDY_TAPSKIP` picks the arm per run: unset = default (skip after 2), `0` = never skip optional quests (the arm before w-tapskip), `N` = skip after N parks; an invalid value stops the run (exit 2). It is exported as `D2SCEN_TAPSKIP`, logged once in the taps log and written as a `tapskip` line in each row's RUN.txt. Slots can be split, e.g. seeds 6110 and 6111 on the default arm and 6112 with `ANDY_TAPSKIP=0 tools/provingground/andyrecert.sh run ROW CLASS 6112` (or a second `drain` with the variable set). Label caveat: docs/process/run-labels.md derives the label from the runner judgment, writes after the start, seed registration, tree cleanliness and commit on main; harness config such as the tapper arm is not an input, so the label is unchanged (S: no line says so explicitly; flagged for the coordinator). Report the arm next to every row, since it changes the hero's XP.

## 23:55 Mac soak (one run)

On the Mac through its labrun host (name in `MAC_LABRUN_HOST`, not in the repo): start the 8 h bundle soak with `tools/macsoak.sh` at 00:00 (U: exact bundle and run name belong to the macdeploy owner). Note its out folder and export it for the morning: `export MAC_LABRUN_HOST=<mac> MAC_SOAK_OUT=<path to its out folder>`. Check its h1 sample at about 01:10.

## During the night

    tools/night.sh status            # 00:30, 02:00, 05:00: load, agents, soak dirs, night state, Mac tail (needs MAC_LABRUN_HOST and MAC_SOAK_OUT)
    # soak gate table checks at h1, h4, h6, h8 (docs/process/soak-gates.md); do not agentreap andyrecert, linuxsoak5w or linuxsoak5e

## 08:30 morning check

    cd ~/code/d2lod-wt/nightrun && MAC_LABRUN_HOST=<mac> MAC_SOAK_OUT=<path> tools/morning.sh

It prints the night id from the state file, one line per drain seed (RUN.txt `rc` finished, or `ttl window end, not a try`; `boss_killed` KILL or MISS), the Linux soak sample count (48 expected) and TRIPWIRE lines, the Mac samples and verdict, `mergeq failed`, both timers and a next step. Without the state file it says so and guesses nothing. Then, once `slots alive` is 0:

    systemctl --user start d2-pg-nightly.timer d2-nightly-race.timer
    python3 -I tools/provingground/andyrecert.py report --ledger <ledger.jsonl> --write docs/probes/andariel-table-e882f88b-2026-12-12.md   # G1 PARTIAL (3 Sorceress rows)
    tools/linuxsoak-gate-evidence.sh ~/.cache/linuxsoak5/run-night-2026-12-12

Nothing in this sheet kills a run. To stop one by hand: `tools/agentreap.sh andyrecert` or `tools/agentreap.sh linuxsoak5w`.

## What stays manual

The timer stop (22:55) and restart, the Mac soak start, `MAC_SOAK_OUT`, the pin decision if w-brcount is not merged, the evidence and report commands after the soak.
