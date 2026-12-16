---
id: TASK-74615
title: >-
  lanesup: lane session supervisor so lane and coordinator sessions restart
  themselves at the time or turn cap
status: Done
assignee:
  - credit-runner
created_date: '2026-12-16T16:15:00Z'
updated_date: '2026-12-16T17:14:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-23
dependencies: []
priority: high
ordinal: 68866000
card: "lanesup"
branch: agent/lanesup
lane: next
verified: U
owns:
  - "tools/lanes/supervise.sh"
  - "tools/lanes/supervise_test.sh"
  - "docs/process/lane-supervisor.md"
  - "tools/ci/scripts.sh"
exclusive: []
contracts: []
result: "script, offline test with fake claude and fake multiplexer, doc; not run against a real claude or multiplexer session (see U list in the doc)"
evidence: "bash tools/lanes/supervise_test.sh -> supervise_test: ok; shellcheck clean; leakcheck 0 hits; tools/preflight-local.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner request 2026-12-16: he should not restart every lane session by hand when it hits the 24 hour or turn cap (the coordinator warns at 300 turns or 6 h and stops spawning at 450 turns or 24 h). Today a lane session is an interactive claude -n lane-x started by hand; a closed or capped session does not come back. Open design points for lane-ops: how the session learns it hit its cap, whether a restart should /clear or start fresh, keeping the permission mode the owner uses, and whether the coordinator may start it from a tick. Anything long-running registered with labctl add (owner value: dev-workflow).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/lanes/supervise.sh start|stop|status|restart <lane|coordinator>: each session runs interactive (so SendMessage works) inside a detached terminal multiplexer session on the worker host, in its lane worktree, with a boot prompt that reads ~/.cache/tick/<lane>-handoff.md and the board; a respawn loop relaunches it when it exits
- [x] #2 rate limit (at most 3 restarts per hour, then stop and write the reason to the handoff), every restart appended to the lane handoff, never pkill/killall, processes through tools/agentrun.sh, the coordinator boot prompt also recreates the tick and weekly crons
- [x] #3 shell test with a fake claude command; docs/process/lane-supervisor.md says how the owner starts it once, how to stop it, and registers the services with labctl
- [x] #4 sessions live in the terminal-workspace app: supervise.sh run <lane> is the foreground respawn loop, start creates or reuses the lane space (lane-<x>, coordinator: coordinator) with that loop as terminal program; the multiplexer stays an option; app binary and commands are parameters, faked in the offline test; doc carries the owner checklist (ls shows claude-code, nests under d.idle, Lanes tab live, same space after forced restart) with U tags
<!-- AC:END -->
