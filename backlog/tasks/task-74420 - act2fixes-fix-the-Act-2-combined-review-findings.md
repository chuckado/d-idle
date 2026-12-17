---
id: TASK-74420
title: 'act2fixes: fix the Act 2 combined review findings'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T23:57:00Z'
updated_date: '2026-12-15T22:30:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 68751000
card: "act2fixes"
no_milestone: "review fixes"
branch: agent/act2fixes
lane: next
verified: U
evidence: "merged via queue #3226 (commit c8d6fb6, 2026-12-14); not verified live"
result: "Review findings H1, M1-M7 and Low L1, L5, L6 fixed offline with tests (wpHub inactive-hub skip and next-candidate try, short walk-fault memory, Duriel-untouched gate, staff proof by item, LevelTo pre-check and town hop, gotoAnchor, blind farm goal recheck, hop-area farming flag); unread questspec pre/initial lines removed; H2, L2, L3, L4, L7 not changed. Not verified live; drill rerun needed."
owns:
  - "internal/bot/goal.go"
  - "internal/bot/waypoints.go"
  - "internal/bot/waypoints_test.go"
  - "internal/bot/fakes_test.go"
  - "internal/bot/plan_gate.go"
  - "internal/bot/plan_gate_test.go"
  - "internal/bot/task.go"
  - "internal/bot/runner.go"
  - "internal/bot/actgate.go"
  - "internal/boss/run.go"
  - "internal/boss/anchorwalk_test.go"
  - "internal/bot/observe.go"
  - "internal/bot/actallowed_test.go"
  - "internal/bot/plan.go"
  - "data/questspec/act2.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Findings of docs/research/act2-combined-review-2026-12-13.md (branch agent/act2review). H2 (config hash pin) is an owner decision, not touched.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 H1 wpHub skips inactive hubs and tries the next
- [x] #2 M1 to M7 fixed or documented
- [x] #3 Low one-liners
<!-- AC:END -->
