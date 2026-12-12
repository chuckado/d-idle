# Keeping the worker host quiet while the owner plays (options, 2026-12-11)

> status: analysis only, nothing was changed. Tags: V = read in the ops repo or on the host during this run, S = derived from a log or listing, U = estimate or not checked.
> Wording: "the worker host" is the owner's desktop that also runs the merge queue worker, the agents' checkouts and the timers; "the build host" is the remote machine the merge gate sends Go tests to.

## 1. Finding in one paragraph

The load spikes the owner sees are mostly the merge queue's LOCAL phases and a handful of frequent timers, not the Go gates. V: this session's host is the worker host itself, the merge worker (`mergeq.py run --watch`) and every `merge.sh` child run there, and `labrun <host>` for the host that is the current machine runs locally. The Go gates are already sent to the build host (the queue's env file sets `D2_LABRUN_HOST` to it; the log line is `gate host (configured): <build host>`). The `local.env` of the bot checkout still says the worker host, which is a different setting: it is read by the lab tools (`tools/env.sh`), not by the queue worker, whose env file wins because a variable already set is not overridden (V: `_load_env_file` in `mergeq.py`).

## 2. Merge queue: which host runs which phase (V unless noted)

| Phase | Host | Notes |
|---|---|---|
| `mergeq add` preflight (contracts, merge-lines, cardstate, backlog check, leakcheck, hygiene; parallel, about a minute, budget 300 to 600 s) | worker host (local, in a throwaway worktree) | CPU: leakcheck (a Go program) is the heavy one; the rest is Python and `git`. About 1 to 2 CPU-minutes per add (U). Every agent branch is preflighted at add time and again at merge unless the tree hash is cached (`MERGE_PF_CACHE=1`). |
| merge.sh prepare, scan, rebase onto main | worker host (merge worktree) | `git` only, light. |
| local gate chain: `leakcheck`, `hygiene`, `go build ./...` | worker host | Runs in the background next to the remote gate (`MERGE_GATE_PARALLEL=1`). `go build ./...` of the whole module is the biggest local cost: roughly 1 to 3 CPU-minutes when the build cache is warm, more when cold (U). Not niced. |
| go gate (`go vet` plus `go test -short`, scoped by `MERGE_SCOPED=1` to the touched packages, whole repo every 5th merge) | build host through labrun, `nice -n 10` (`D2_GATE_NICE`), `-p 12` | The worker host only pays the rsync of the merge worktree. The brief's "25 to 45 minute whole-package gate" is the full run; scoped runs are shorter (S: median queue item about 2.4 min, mean about 4 min over 234 merges in the last day). |
| go race gate | build host, `-p 2`, started in parallel (`MERGE_RACE_PARALLEL=1`) | same. |
| flake retry | build host | same. |
| push, CI wait | the forge; the worker only polls | negligible. |
| post-merge: auto-done card commit, status sync, `autodeploy.py` (every merge, via its timer) | worker host | a few `git` and Python calls; the auto-done step runs `backlog check` and leakcheck on the staged files (visible in the worker log). |

Why the gates sit on the build host: the 2026-11-14 stage-1 change moved them off the worker host (V: comment in `local.env`, rollback is to set the worker host name again). Go cache locality is not a reason to move back: the build host keeps its own cache under the labrun mirror (V: gate logs say `synced ... -> <build host>:~/labrun/...`). The local phases stay on the worker host because the merge worktree and the main checkout live there, and because `go build` and leakcheck need the tree before it is shipped.

Cost on the worker host per merge, rough (U, no CPU accounting exists for these jobs): preflight 1 to 2 CPU-min, local chain 2 to 4 CPU-min, rsync and git 0.5 CPU-min. At about 230 merges per day (S) that is 12 to 25 CPU-hours per day of mostly short bursts, concentrated while agents are active. The CPU-minutes are not recorded in the queue logs (V: `queue.jsonl` carries wall time only), so measure before deciding (option F).

## 3. Timers on the worker host (V: `systemctl --user list-timers` on this host; `Nice` from the unit files)

The head box and the worker host are the same machine here, so one list covers both; there is no second user-timer set that touches it.

| Timer | Frequency | Nice | What it does and cost |
|---|---|---|---|
| wow-addon-mirror | every 5 s | 10 | file mirror for the owner's addon work; the most frequent timer on the host, unrelated to this project (V). |
| backlog-mirror-sync | every 60 s | 0 | syncs a backlog mirror, about 0.3 s CPU per run (S: journal). |
| comfy-idle-unload | every 2 min | 0 | unrelated to this project. |
| d2-mergeq-watchdog | every 5 min | 10 | `mergeq.py watchdog`, reads files only, about 0.3 s CPU (S: journal). |
| d2-coordinator-watchdog | every 5 min | 0 | a hook script of the coordinator session (U cost). |
| d2-pg-ledger-pull | every 10 min | 10 | ingests Proving Ground ledger spools that labrun mirrored locally (no ssh) and, in a disposable checkout of main, regenerates the status page; python plus `git`, a few seconds (U). |
| d2-autodeploy | boot+5 min, then re-armed (about every 10 min in the listing) | 10 | checks main for a new deploy; `git` calls. |
| d2-gocache-trim | 15 min | 19 | only acts when free disk is under 40 GB. |
| d2-tmpjanitor | 15 min | 15 | scans the scratch dirs. |
| projects-hub-scan | 15 min | 10 | unrelated to this project. |
| d2-vaultsync | at :00 and :30 | 15 | vault sync, python. |
| d2-backlog-drift | hourly, at :00 | 15 | see below. |
| labctl-vault-export | hourly | 0 | unrelated. |
| d2-vaultsync-drift, d2-dailyreport | 6-hourly / daily | | negligible while playing. |
| d2-nightly-race, d2-pg-nightly, d2-gate-measure | 23:10, 23:40, 01:30 | | inside the agreed night window; the nightly runs go to the build host through labrun (V: pg-ledger-pull header). |

The hourly drift run is the `drift.py --summary` plus "many `git log`" burst the owner saw: V: `backlog-drift-report.sh` runs the read-only `tools/backlog/drift.py` against origin/main, and `drift.py` calls `git log` once or twice per task card with `--since`/`--grep` on `--merges` (hundreds of cards, each a process fork). It is niced (15) but git over a big history is IO and short CPU bursts, not a sustained load. The leakcheck process in the same view is the merge queue's (section 2), not a timer.

### The `pgrep -f "Xvfb :103( |$)"` calls

V: the pattern comes from the stream control service (`streamctl.py`, `running_ids()`): it runs `pgrep -f "Xvfb :10N( |$)"` for N=1..5, i.e. five pgreps in a row, to learn which hidden game displays are up. It is called by `get_selection`/`instances()` (every `/instances` or selection API request, polled by the stream desk and the board) and by the scheduler's tick (`run_scheduler(interval=10)`, V) when the rule is "auto". The service is a long-lived user service (`d2-streamctl.service`, nice 5, about 11 days up, V), not a timer. `pgrep -f` scans the full command line of every process on the host, so five of them in a burst can show as a spike; the 225% reading is that scan (S, a single snapshot). Rate: at least every 10 s when the auto rule is active, plus once per API call (U: the exact poll rate of the desk and board was not measured). `scene.sh` has a similar one-shot `pgrep` but only when a stream starts (V).

## 4. Options (nothing exists today: V, `grep` for a gaming or quiet flag found none in the queue or timer tools)

| # | Option | Where the change goes | Risk | Effort |
|---|---|---|---|---|
| A | Gaming-mode flag file (for example a file in the user runtime dir) that non-essential timers check first and exit 0 on: backlog-drift, pg-ledger-pull, vaultsync, projects-hub-scan, tmpjanitor, gocache-trim, autodeploy (not the watchdogs). One systemd drop-in per unit: `ConditionPathExists=!<flag>` needs no script change at all. | ops repo (unit files and an on/off helper), or just the user systemd config for a drop-in | Low: timers resume after the flag is removed; drift and ledger data are stale meanwhile. Keep the mergeq watchdog and autodeploy running or the pipeline stalls unseen; autodeploy only if the owner accepts a deploy delay. | 1 to 2 hours; the helper plus the drop-ins, no queue change. |
| B | Pause the merge queue while gaming: the queue already has a stop file (`stopped` in its state dir, V: `watchdog_alarms` reads it) so queued items wait and no preflight or local gate runs. | none (existing), a one-line helper in the ops repo | Medium: merges stop, agents queue up; `mergeq add` preflight still runs on the worker host in the agent's shell. | minutes (a helper that touches and removes the file). |
| C | Move the local phases (preflight, leakcheck, hygiene, `go build`) to the build host: today only the Go tests are remote. Run the preflight and the local chain through labrun too, or move the merge worktree and the whole `merge.sh` onto the build host. | ops repo (`merge.sh`, `mergeq.py`); the merge worktree and its caches would have to exist remotely | Medium to high: merge.sh reads and writes the main checkout and pushes from it; a half move gives rsync races (the script already notes two labrun syncs must not overlap). The cheapest slice is `go build ./...` and leakcheck in the existing remote job. | 1 to 2 days for the slice, more for a full move. |
| D | Nice the queue's local work: `nice -n 19` and `ionice -c3` on the worker's children (set once in the worker launch via `agentrun`/env, or `Nice=`/`CPUWeight=` on a systemd scope), and `go build -p 4` (`GOMAXPROCS`) for the local chain. | ops repo (worker launch, `merge.sh` local chain) | Low: merges get slower under load, nothing else changes. A game keeps its priority but nice does not cover IO or GPU/memory-bandwidth contention. | 1 hour. |
| E | Lower the poll rates: streamctl scheduler 10 s to 30 s when no stream is live; cache `running_ids()` for a few seconds; one `pgrep -f` with a regex for all five displays (one scan instead of five). `d2-pg-ledger-pull` 10 to 30 min outside the nightly window; backlog-drift hourly is fine but run it niced with `ionice`. | ops repo (`streamctl.py`, timer units) | Low. | 1 to 2 hours; the streamctl change needs its own tests (`test_streamctl.py` exists). |
| F | Measure first: wrap the worker's children with `systemd-run --user --scope` or `/usr/bin/time -v` and log CPU-seconds per phase into the queue's timing file (`MERGE_TIMINGS=1` already records wall time). Two weeks of data turns section 2's estimates into numbers. | ops repo | None. | 2 hours. |
| G | Agent-side: run `tools/preflight-local.sh` and per-package tests on the build host through labrun instead of in the agent's shell on the worker host; most agent runs are on the worker host too (V: the agents' worktrees are here). | public repo docs and `AGENTS.md`/rules, plus an ops wrapper | Medium: more rsync traffic; agents already follow `labrun` rules for whole-repo runs. | 0.5 day. |

## 5. Suggested order (an opinion, U)

1. B now when the owner starts a session (zero risk to the pipeline, it only pauses it) and A for the timers, as the "gaming mode" pair: one helper that creates the flag and the queue stop file, one that clears both.
2. D and E next: nice 19 plus ionice on the local chain, one `pgrep` instead of five, slower idle poll.
3. F in parallel, then C only for the `go build` slice if the numbers say it is the biggest local cost.
4. Keep D2_LABRUN_HOST on the build host for the queue; do not roll the gates back to the worker host (the env file there is the single source for the worker; `local.env` is for the lab tools).

## 6. Not verified here

- CPU-minutes per merge (no accounting; estimates only).
- Whether the board and stream desk poll the stream service more often than the scheduler's 10 s.
- That nothing else on the host (agent shells, game helpers, the nightly) adds to the 14:13 spike; this run took one process-list sample and no live measurement.
