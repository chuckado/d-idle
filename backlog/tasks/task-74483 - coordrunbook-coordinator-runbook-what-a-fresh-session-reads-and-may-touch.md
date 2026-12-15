---
id: TASK-74483
title: 'coordrunbook: coordinator runbook: what a fresh session reads and may touch'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T19:46:00Z'
updated_date: '2026-12-15T22:38:00Z'
labels:
  - docs
  - chore
  - lane-ops
milestone: m-10
dependencies:
  - TASK-74473
  - TASK-74479
priority: medium
ordinal: 68783000
card: "coordrunbook"
branch: agent/lanecoord
lane: next
verified: U
evidence: "merged via queue #3300 (commit f8fe494, 2026-12-15); not verified live"
result: "docs/process/coordinator-runbook.md and lanes/coordinator/CLAUDE.md (45 lines) written from the drafts; the first five commands were run on main (plan.py, mergeq.sh list via ops.sh, drift.py --summary: last lines pasted by the agent report). Not verified live; lanes/MESSAGING.md and ui/tools/wirecheck.py are cited as 'when present'."
owns:
  - "docs/process/coordinator-runbook.md"
  - "lanes/coordinator/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the coordinator must be restartable from the repo alone and must never edit code. Step: docs/process/coordinator-runbook.md from docs/research/lane-drafts/coordinator-runbook.md (first five commands of a session, the write list, how a card batch reaches main, how to split a two-lane job into linked cards, reconcile after merges, the end-of-session handoff) and lanes/coordinator/CLAUDE.md pointing at it. Private host values stay in the ops repo. Rollback: git revert of the merge commit; nothing else depends on it. Green checks: tools/ci/check.sh --hygiene-only; go run ./cmd/leakcheck -mode fail. Done when: the boxes below hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A fresh session that reads only the runbook can print the board state with the commands it names (run them, paste the last line of each into result:)
- [x] #2 The runbook lists every path the coordinator may write and says who writes docs/decisions.md and docs/adr/
- [x] #3 It names where the handoff file lives and its five headings
<!-- AC:END -->
