# Night detach proof (2026-12-11)

> status: current. Stub proof of `tools/night.sh soak --go` and `drain --go` (nightfix, mergeq 3008, merged). Nothing real ran. Tags: V = observed in the scratch run below, S = from code reading, U = not tested.

## Method (V)
Scratch root under the session scratchpad: copies of night.sh, linuxsoak-launch.sh, agentrun.sh, agentreap.sh, lib/portable.sh, stallwatch.sh, andyrecert.sh from the nightfix branch (byte-identical to main afterwards, `cmp`), own registry `D2D_PROCS_DIR`, own `NIGHT_CACHE`, `NIGHT_STATE`, `NIGHT_ANDY_BASE`, `NIGHT_SOAK_DIR`, `NIGHT_WT`, a fake bundle with its sha. Differences from the real scripts:
- `linuxsoak-launch.sh`: everything between the dry exit and the START_AT wait (tar, game copy, effcfg) deleted; the final `exec agentrun ... macsoak.sh` became `... -- sleep 600`. A byte copy `linuxsoak-launch.real.sh` was used for the 08:30 tests.
- `provingground/andyrecert.sh`: stub that runs the real script (`andyrecert.real.sh`) for `drain --dry` and otherwise `exec sleep 600`.
No game, no d2d, no real run folder, real registry untouched. A decoy `sleep 601` was started unregistered.

## Results
1. V soak --go returns at once (3 s register check), log `$NIGHT_CACHE/linuxsoak5w-go.log` appears, state file gets NIGHT_ID/NIGHT_SOAK_OUT. Run as `bash -c 'tools/night.sh soak --go; echo parent-gone'`: after it ended, `linuxsoak5w` (the launcher, waiting) and the inner `linuxsoak5e` (sleep 600) were still alive, parent pid the session reaper (not the shell). Same for drain --go (`andyrecert`).
2. V `agentreap --list` shows linuxsoak5w, linuxsoak5e, andyrecert alive. `night.sh stop` stopped andyrecert, linuxsoak5w (and the inner group died with it) by registered name; the decoy sleep 601 survived (I killed it myself later).
3. V second `soak --go`: REFUSED (`linuxsoak5w is already registered`). DEFECT, fixed here: second `drain --go` was NOT refused (two andyrecert registered, both would claim slots, doubling the load; the arming folder is still empty before 00:00 so the stale-folder check cannot catch it). Fix in night.sh: refuse while `andyrecert` is registered alive (same rule as soak); test in tools/night_test.sh (own registry, decoy name ignored). To add slots deliberately run `ANDY_SLOTS=N tools/provingground/andyrecert.sh drain` by hand.
4. V 08:30 rule intact: real launcher, `SOAK_DRY=1`: START_AT 03:00 and "2026-12-12 01:00" REFUSED (ends 11:00 / 09:00 after 08:30), 00:00 passes (ends 08:00). Through night.sh the dry check makes soak --go die. V `night.sh drain` refuses 00:20 to 08:30 (fake date 0100), not with ANDY_CLASS=paladin; real `andyrecert.sh` refuses ANDY_WIN_END=09:30 without ANDY_LONG_RUN=yes and ANDY_I_HAVE_OWNER_GO=yes.
5. V `night.sh status` lists the registered detached jobs (agent, pid, age, ttl, alive) and the state file. (Soak run dir shows "none" until the launcher creates it after START_AT.)
6. V stallwatch: the drain path itself does not start it; `andyrecert.sh run_one` starts `stallwatch.sh poll W RUNPID 600 60` for every row (stub test: three rows, three polls, marker file). S real stallwatch logic unchanged by nightfix.

## Commands for the 00:00 tick (S, from the code)
- `tools/night.sh status`
- `ANDY_SLOTS=3 tools/night.sh drain --dry` then `ANDY_SLOTS=3 tools/night.sh drain --go` (returns in about 3 s, log `~/.cache/tick/andyrecert-go.log`, waits for 00:00 itself)
- soak (only if not armed): `START_AT=00:00 tools/night.sh soak --go`
- stop: `tools/night.sh stop`; check `tools/agentreap.sh --list`.

## Not tested (U)
Real macsoak/andyrecert bodies, stall detection on a frozen clock, Darwin paths.
