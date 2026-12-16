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

## Where the loop lives
- `supervise.sh run <lane>` is the respawn loop, in the foreground: it relaunches `claude -n lane-<lane>` in the lane worktree, enforces the rate limit and writes the handoff lines. It is the terminal program of the session's home.
- App mode (preferred; `LANESUP_APP_BIN` names the terminal-workspace app binary, a host value in the environment or `local.env`; the app runs on the same machine as the lane sessions): `start` runs `<app> do space.new` with name `lane-<lane>` (coordinator: `coordinator`), folder the lane worktree, tab `1`, argv `env NAME=value ... bash supervise.sh run <lane>`, `focus:false`. The owner's lane sidebar reads status from the app's terminals, so the session must live there. When the space already exists (found with the read-only `<app> ls`) and no loop runs, `start` adds a terminal with `tab.new` to the same space; `stop` closes it with `space.close` (confirmed). Spaces named `lane-<x>` nest under `d.idle` (owner statement, U for the script).
- Multiplexer mode (`LANESUP_MUX_BIN`, hosts without the app): a detached workspace as below. In app mode there is no pane to type `/exit` into, so a time cap, restart request or stop ends claude with TERM through `tools/agentreap.sh` right away (the 5 s KILL wait applies).
- Both are parameters; the offline test fakes both binaries.

## Design decisions (lane lead defaults, the coordinator can overrule)
1. The supervisor owns the clock. The loop ends the session at `LANESUP_MAX_SECS` (default 82800, 23 h, below the 24 h hard stop) or on a restart request: it types `/exit` into the pane through the multiplexer, waits `LANESUP_GRACE_SECS` (60), then stops the process group with `tools/agentreap.sh lanesup-<lane>-claude` and relaunches. A session that exits by itself (turn cap, crash) is relaunched the same way. The turn cap needs no detection: the existing hook warns at 300 turns or 6 h and the session writes its handoff; the cap ends the process and the loop relaunches.
2. Rate limit: at most `LANESUP_MAX_RESTARTS` (3) restarts per rolling hour. The next one is refused, the loop stops, and the reason is written to the handoff. Every launch appends one dated line `supervisor(<lane>): ...` to the handoff.
3. Permission mode: the script never sets or widens it and never adds `--dangerously-skip-permissions`. The owner passes flags in `CLAUDE_ARGS` (whitespace separated, default empty) when starting the supervisor. A respawned session has nobody to answer a permission prompt, so choose the mode once; a mode that prompts will sit at the prompt until you attach.
4. A tick cannot start it (a capped session cannot tick). The owner starts the supervisor once per session; after that the loop keeps it alive. The coordinator's boot prompt recreates the tick and weekly crons, which die with the old session.
6. Reset: `supervise.sh reset <lane>` clears the launch counter and a stale pid, stop or restart file, refuses while the loop is alive, and logs a handoff line. The rate-limit STOPPED line names it. Use it after fixing the cause of repeated exits, then `start` again.
5. Processes: the loop runs directly on the pane's or terminal's tty (no agentrun, no setsid), and so does claude: the loop starts it with an explicit `<&0` and signals only its own child pid (`/exit` through the multiplexer when there is one, then TERM, then KILL). Reason (V, 2026-12-16 trial): under `agentrun.sh` (setsid, stdin `/dev/null`) interactive claude exits at once with "stdin is not a terminal". Registry and `agentreap.sh` do not cover claude any more; stop and the time cap use the child pid. No pkill, killall or kill of foreign pids.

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

## Owner checklist before closing the card (ready to run; none of it was run by the agent)
1. `LANESUP_APP_BIN=<app> tools/lanes/supervise.sh start --dry-run ops`: read the plan. Then `tools/lanes/supervise.sh start ops`.
2. `<app> ls` shows a space `lane-ops` whose terminal is recognised as claude-code (U: the terminal runs the loop, claude is its child).
3. The row nests under `d.idle` (U: nesting is by name per the owner).
4. The Lanes tab shows live status and the last report for lane-ops (U: whether claude status reports reach the app from a child of the loop is untested).
5. Force a restart: `tools/lanes/supervise.sh restart ops`. After the loop acts (within `LANESUP_POLL_SECS`), `<app> ls` shows the same space and the same terminal, with a fresh claude; the handoff gained a `restart (restart file)` line.
6. `tools/lanes/supervise.sh stop ops` closes the space; `status` says not running.
V (offline, pty case in `supervise_test.sh` via script(1); the test fails when the `<&0` is removed): claude gets the terminal as stdin. U: the app showing the claude-code status for a child of the loop.

Existing spaces: `start` adds a second tab next to a manual session in a space that already exists (`lane-<lane>`). Decision: before `start` the owner exits the manual session in that space (or closes its tab); two live sessions with the same name `lane-<lane>` fight over the name. `start` does not adopt a terminal.

## What is verified and what is not
- V (offline test, `bash tools/lanes/supervise_test.sh`; app mode against a fake app: space.new arguments, tab.new reuse, space.close; no multiplexer call in app mode): argument and name checks, `--dry-run` changes nothing, start calls the multiplexer with the lane dir and label, the respawn loop relaunches, the rate limit stops after 4 launches and writes the reason, the restart file and the time cap trigger `/exit`, reap and relaunch, claude is run in the lane dir with `CLAUDE_ARGS` and the boot prompt, status is read-only, stop ends the loop.
- V (read-only, 2026-12-16): the app answers `--help`, `commands` (space.new, tab.new, space.close, terminal.send_key exist with the argument names used) and `ls` (spaces with id, name, folder, tabs). NOT run: space.new, tab.new, space.close, a forced restart, a real claude session (all U, owner checklist above).
- U: the real output of `workspace create` (the script reads `workspace_id` and `pane_id` from JSON, then falls back to `pane list --workspace`); that `pane run`, `pane send-text` and `pane send-keys <pane> Enter` behave as assumed; that the multiplexer server starts on demand (the box showed `server: not running`); that interactive claude works under `agentrun.sh` (setsid) inside the pane; that `/exit` ends a real session; that `claude -n NAME "<prompt>"` takes the boot prompt as its first message. The first real start should be watched by the owner.
