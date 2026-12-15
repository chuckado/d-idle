---
id: TASK-41700
title: 'hopgate: is quest Done the same as bit 0 for the hoprowfix hop rows'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T16:00:00Z'
updated_date: '2026-12-10T16:00:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: low
ordinal: 741701
card: "hopgate"
no_milestone: "offline read-only check of hoprowfix against decomp67"
branch: agent/hopgate
lane: later
verified: offline
owns:
  - "docs/research/hoprowfix-gate-check-2026-12-10.md"
  - "backlog/tasks/task-41700 - hopgate-is-quest-Done-the-same-as-bit-0-for-the-hoprowfix-hop-rows.md"
evidence: "code read of internal/quest/state.go, internal/saves/progress.go, internal/questmem, cmd/d2bot/task.go, internal/talk/talk.go on agent/hoprowfix"
result: "Done is bit 0 or bit 15, the kill word 0x200a is Started, so the hoprowfix gate is right for Go East and Sail East; the one-line gap is cmd/d2bot/task.go:160 Status(0, ...) reading Normal only. Meshif bit 0 setter unverified. Not run."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: confirm the hoprowfix gate means reward taken. Done when: the findings doc names the decoding, the real-run behaviour and the fix line.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc states what Done means and the real-run behaviour with file:line
<!-- AC:END -->
