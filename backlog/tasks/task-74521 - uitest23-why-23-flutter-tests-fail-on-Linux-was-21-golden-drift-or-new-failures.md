---
id: TASK-74521
title: 'uitest23: why 23 flutter tests fail on Linux (was 21): golden drift or new failures'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T02:48:00Z'
labels:
  - docs
  - bug
  - lane-ui
dependencies: []
priority: medium
ordinal: 68805000
card: "uitest23"
no_milestone: "lane-ui test health from the coordinator"
branch: agent/uitest23
lane: next
verified: U
owns:
  - "docs/ui-linux-build.md"
  - "ui/test"
exclusive: []
contracts: []
evidence: "merge of agent/uitest23 on origin/main (29a4c38e9); checks as stated in result"
result: "Ran flutter test on the worker host (Linux), not on the Mac. 21 failures were missing goldens/linux files (now skipped by ui/test/golden_guard.dart, none regenerated); 2 came from card vaultdetail (rarity_cue and the vault_golden tooltip step were stale: fixed; a11y tap-target rule fails on a GestureDetector in lib/panels/vault.dart: app bug, left red for the vault owner). Now 418 pass, 1 fail."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: ui110a saw 23 failing flutter tests on Linux where an earlier run saw 21, unexplained. Done when: the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The 23 failing tests are listed by name with the cause of each (golden pixel drift, platform, or a real regression); the difference from the earlier 21 is named
- [x] #2 Each failing test is fixed, or skipped with a platform guard and a reason, or listed in the report for an owner; ui/tools gates unchanged
<!-- AC:END -->
