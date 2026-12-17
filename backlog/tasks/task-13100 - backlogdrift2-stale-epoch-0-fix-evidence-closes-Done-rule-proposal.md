---
id: TASK-13100
title: 'backlogdrift2: stale() epoch-0 fix, 15 evidence closes, Done rule proposal'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T22:10:00Z'
updated_date: '2026-12-07T22:10:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ops
dependencies: []
priority: low
card: "backlogdrift2"
no_milestone: "housekeeping, no milestone"
branch: agent/backlogdrift2
lane: next
verified: offline
owns:
  - "backlog/tasks/task-11300 - *.md"
  - "backlog/tasks/task-12600 - *.md"
  - "backlog/tasks/task-1411 - *.md"
  - "backlog/tasks/task-1450 - *.md"
  - "backlog/tasks/task-1518 - *.md"
  - "backlog/tasks/task-1563 - *.md"
  - "backlog/tasks/task-1581 - *.md"
  - "backlog/tasks/task-1585 - *.md"
  - "backlog/tasks/task-1703 - *.md"
  - "backlog/tasks/task-1812 - *.md"
  - "backlog/tasks/task-1910 - *.md"
  - "backlog/tasks/task-2030 - *.md"
  - "backlog/tasks/task-2042 - *.md"
  - "backlog/tasks/task-2191 - *.md"
  - "backlog/tasks/task-2192 - *.md"
  - "backlog/tasks/task-2291 - *.md"
  - "backlog/tasks/task-2330 - *.md"
  - "backlog/tasks/task-2340 - *.md"
  - "backlog/tasks/task-2352 - *.md"
  - "backlog/tasks/task-2462 - *.md"
  - "backlog/tasks/task-2463 - *.md"
  - "backlog/tasks/task-2464 - *.md"
  - "backlog/tasks/task-2466 - *.md"
  - "backlog/tasks/task-4610 - *.md"
  - "backlog/tasks/task-8902 - *.md"
  - "docs/process/backlog-drift-2026-12-07.md"
  - "tools/backlog/drift.py"
  - "tools/backlog/test_drift.py"
evidence: "python3 -I tools/backlog/test_drift.py ok (12 tests incl. test_stale_never_reports_epoch_zero); python3 -I tools/backlog/check.py 0 findings; drift.py E rows 24 -> 0"
result: "stale() no longer prints 'no activity for 20794 days': last activity = newest of unmerged branch commit, owns commit on the ref, updated_date; nothing known = skipped. 15 of the 19 skipped all-ticked cards set to Done with real evidence (merge hash on origin/main plus the test or doc of the card), 4 left open (TASK-10501, 2026, 9902: controls checklist missing; TASK-2461: runs unfinished, controls TODO). Done-rule proposal (111 of 188 would be refused) is a section of the report doc, not implemented. Offline only."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: follow-up of backlogdrift1207 (report docs/process/backlog-drift-2026-12-07.md). Done when: stale() is fixed with a test, the closable cards are Done with real evidence, the Done-rule proposal is written.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 stale() never reports epoch 0, with a fixture-repo test
- [x] #2 All-ticked open cards with real evidence are Done, the rest listed with why
- [x] #3 Done-rule proposal written, not implemented
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
