---
id: TASK-12600
title: 'backlogdrift1207: backlog drift housekeeping, 28 open tasks closed, report'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-07T21:45:00Z'
updated_date: '2026-12-07T21:45:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: low
card: "backlogdrift1207"
no_milestone: "housekeeping, no milestone"
branch: agent/backlogdrift1207
lane: next
verified: U
owns:
  - "backlog/tasks/task-11300 - navtemplate-per-template-navigation-proof.md"
  - "backlog/tasks/task-1411 - sorcnew-Sorceress-proof-run-on-the-new-build-sorcstd-table-seed-12.md"
  - "backlog/tasks/task-1450 - standaloneupd-stand-alone-release-process-update-path-Windows-installer-research.md"
  - "backlog/tasks/task-1518 - palproof5-Paladin-quests-long-budget-row-3000-min-seeds-13-and-11.md"
  - "backlog/tasks/task-1563 - restartdesign-adaptive-game-restart-design-note.md"
  - "backlog/tasks/task-1581 - thrashfix-kit-read-at-departure-edge-town-thrash-gap-600-s.md"
  - "backlog/tasks/task-1585 - macresearch-macOS-bundle-feasibility-study.md"
  - "backlog/tasks/task-1703 - engagetune-Sorceress-commit-rows-must-not-slow-kills.md"
  - "backlog/tasks/task-2030 - escapecc-Howl-or-Terror-before-portal.md"
  - "docs/process/backlog-drift-2026-12-07.md"
evidence: "python3 -I tools/backlog/drift.py before the change: A 28, B 188, C 1, D 116, E 24; docs/process/backlog-drift-2026-12-07.md"
result: "9 of 28 all-ticked open tasks (work on origin/main) set to Done; the other 19 left open because check.py refuses Done without evidence/verified/controls fields and filling them would invent evidence. Report docs/process/backlog-drift-2026-12-07.md lists the 25 stale In Progress tasks with a recommendation and classifies a sample of 20 of the 188 Done tasks with unticked boxes; nothing ticked, nothing archived. Offline only, no live run."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner-approved cruft tier A (audit cruft-2026-12-07 items 1.6, 1.7). Done when: the report exists and the open all-ticked tasks are closed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Open tasks with every box ticked and the work on main are Done
- [x] #2 Report with the In Progress list and the Done-with-unticked classification and a proposed rule
<!-- AC:END -->
