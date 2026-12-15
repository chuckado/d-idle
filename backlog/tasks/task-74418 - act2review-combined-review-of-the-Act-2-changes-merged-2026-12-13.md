---
id: TASK-74418
title: 'act2review: combined review of the Act 2 changes merged 2026-12-13'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T23:46:00Z'
updated_date: '2026-12-15T22:30:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 68750000
card: "act2review"
no_milestone: "act 2 closing push, review only"
branch: agent/act2review
lane: next
verified: U
evidence: "merged via queue #3221 (commit ef80bfa, 2026-12-14); not verified live"
result: "Review doc written from code and tests on origin/main b36379383; not verified live, no game or drill run. No Blocker. High: wpHub ignores inactive waypoints and stops after one failed hub; release/gates.json and night-precheck still name config hash bfaf8094fdc6 while main prints c39c1d973780. Seven Medium, seven Low. Per-package tests ok for plandata, task, boss, nav, questspec; internal/bot whole package stopped at the 4 minute limit, its change-set tests pass. Nothing build-specific added."
owns:
  - "docs/research/act2-combined-review-2026-12-13.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the five Act 2 branches of 2026-12-13 were drilled one by one; their interactions were not. Done when: the review doc is written.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Review doc with ranked findings (file:line, scenario, fix) for the five Act 2 fixes as one change set
- [x] #2 Per-package tests of the touched packages run and recorded
- [x] #3 Verdict on safe to ship and on the config hash and 0.1.8 questions
<!-- AC:END -->
