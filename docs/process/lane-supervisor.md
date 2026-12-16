# Lane session supervisor

> status: new (card lanesup, 2026-12-16). Script `tools/lanes/supervise.sh`, test `tools/lanes/supervise_test.sh`. The offline test uses a fake `claude` and a fake multiplexer. It has NOT been run against a real claude or a real multiplexer session: every claim about the multiplexer output and key names below is tagged U.

## What it does
A lane session (`claude -n lane-<lane>`) or the coordinator session runs interactive (so SendMessage works) in a detached multiplexer workspace on the worker host, started at its worktree root. A respawn loop inside the pane relaunches claude whenever it exits. Restart means a fresh `claude -n` process, not `/clear`: the handoff file is the continuity (AGENTS.md: the file replaces the old session's history).

| Item | Value |
| --- | --- |
| Lane session | `claude -n lane-<lane>` in `$LANESUP_WT_BASE/lane-<lane>` (default `$HOME/code/d2lod-wt`) |
| Coordinator session | `claude -n didle-coordinator` in `$LANESUP_COORD_DIR` (default `$HOME/code/d2lod-bot`) |
| Handoff | `$LANESUP_TICK_DIR/lane-<lane>-handoff.md` (default `~/.cache/tick`), coordinator: `coordinator-handoff.md` |
| Boot prompt | read the handoff and the board, then start `/loop` with `lane-<lane>-loop-prompt.md` when it exists; the coordinator prompt also says to recreate the tick and weekly crons |
| Restart request | `touch ~/.cache/tick/<lane>.restart` (the session or the owner) |
| State | `$LANESUP_STATE_DIR` (default `~/.cache/tick/lanesup`): pid, workspace and pane ids, launch times, stop flag |

## Design decisions (lane lead defaults, the coordinator can overrule)
1. The supervisor owns the clock. The loop ends the session at `LANESUP_MAX_SECS` (default 82800, 23 h, below the 24 h hard stop) or on a restart request: it types `/exit` into the pane through the multiplexer, waits `LANESUP_GRACE_SECS` (60), then stops the process group with `tools/agentreap.sh lanesup-<lane>-claude` and relaunches. A session that exits by itself (turn cap, crash) is relaunched the same way. The turn cap needs no detection: the existing hook warns at 300 turns or 6 h and the session writes its handoff; the cap ends the process and the loop relaunches.
2. Rate limit: at most `LANESUP_MAX_RESTARTS` (3) restarts per rolling hour. The next one is refused, the loop stops, and the reason is written to the handoff. Every launch appends one dated line `supervisor(<lane>): ...` to the handoff.
3. Permission mode: the script never sets or widens it and never adds `--dangerously-skip-permissions`. The owner passes flags in `CLAUDE_ARGS` (whitespace separated, default empty) when starting the supervisor. A respawned session has nobody to answer a permission prompt, so choose the mode once; a mode that prompts will sit at the prompt until you attach.
4. A tick cannot start it (a capped session cannot tick). The owner starts the supervisor once per session; after that the loop keeps it alive. The coordinator's boot prompt recreates the tick and weekly crons, which die with the old session.
5. Processes: the loop runs under `tools/agentrun.sh lanesup-<lane>`, claude under `lanesup-<lane>-claude` with a hard TTL of cap plus grace plus 30 s. No pkill, killall or kill of foreign pids; stopping goes through `tools/agentreap.sh` and `workspace close` of the multiplexer. A pid file per session prevents a double start (`start` on a running session is a no-op).

## Owner commands (run once, on the worker host, from a checkout of main)
The multiplexer is the terminal-workspace manager on the worker host (the `mux` of the tests). Its binary is a host value: set `LANESUP_MUX_BIN` in the gitignored `local.env` (or the environment); the script refuses to run without it. The calls it relies on: `workspace create --cwd --label --no-focus`, `pane list --workspace`, `pane run <pane> <cmd>`, `pane send-text`, `pane send-keys <pane> Enter`, `workspace close`.
```
# one time per lane: the worktree and its link (see lanes/ops/CLAUDE.md), then
CLAUDE_ARGS="<your usual claude flags, e.g. your permission mode>" tools/lanes/supervise.sh start ops
CLAUDE_ARGS="<same>" tools/lanes/supervise.sh start coordinator
tools/lanes/supervise.sh status            # all recorded sessions; or: status ops
tools/lanes/supervise.sh restart ops       # clean restart (touches the request file; starts it if not running)
tools/lanes/supervise.sh stop ops          # graceful /exit, then reap, then close the workspace
tools/lanes/supervise.sh start --dry-run ops   # print the plan, change nothing
```
Attach to look at a session with the multiplexer (workspace `lane-<lane>`). Tuning variables are listed in the script header; all are optional.

## labctl registration (checklist, run by the owner or the lead after starting; NOT run by the agent)
```
labctl owners                      # confirm: dev-workflow
labctl add --id <host>-lane-supervisor-ops --host <host> --kind cmd --owner dev-workflow \
  --name "lane supervisor: ops" --note "tools/lanes/supervise.sh, keeps claude -n lane-ops alive" \
  --start-cmd "tools/lanes/supervise.sh start ops" --stop-cmd "tools/lanes/supervise.sh stop ops" \
  --status-cmd "tools/lanes/supervise.sh status ops"
# repeat for each lane and for coordinator; remove with: labctl rm <id>
```
Flags taken from `labctl add --help` (-id -host -kind -owner -name -note -start-cmd -stop-cmd -status-cmd -project -protected); run from the project checkout so the commands resolve, or use absolute paths. `<host>` is the worker host's lab name.

## What is verified and what is not
- V (offline test, `bash tools/lanes/supervise_test.sh`): argument and name checks, `--dry-run` changes nothing, start calls the multiplexer with the lane dir and label, the respawn loop relaunches, the rate limit stops after 4 launches and writes the reason, the restart file and the time cap trigger `/exit`, reap and relaunch, claude is run in the lane dir with `CLAUDE_ARGS` and the boot prompt, status is read-only, stop ends the loop.
- U: the real output of `workspace create` (the script reads `workspace_id` and `pane_id` from JSON, then falls back to `pane list --workspace`); that `pane run`, `pane send-text` and `pane send-keys <pane> Enter` behave as assumed; that the multiplexer server starts on demand (the box showed `server: not running`); that interactive claude works under `agentrun.sh` (setsid) inside the pane; that `/exit` ends a real session; that `claude -n NAME "<prompt>"` takes the boot prompt as its first message. The first real start should be watched by the owner.
