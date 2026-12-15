---
id: TASK-74524
title: 'areascheck: run the areas manifest check in the ci hygiene step'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T03:28:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 68806000
card: "areascheck"
branch: agent/areascheck
lane: next
verified: U
partial: true
partial_reason: "card created ahead of the work; not started"
result: "not started: card created ahead of the work"
owns:
  - "tools/ci/check.sh"
  - "tools/ci/test_areascheck.sh"
exclusive: []
contracts: []
updated_date: '2026-12-15 03:58'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: main went red because areavault-knobs put internal/env/tuning_vault.go in area bot/vault while tools/lanes/lanes.tsv said core, and only the whole-repo go gate caught it. Step: run the lanes/areas manifest consistency check (tools/areas test plus the lanes.tsv rows) in the tools/ci/check.sh hygiene step so a mismatch fails at preflight. Rollback: git revert of the merge commit.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 check.sh hygiene step runs the areas and lanes.tsv consistency check
- [ ] #2 A test shows a deliberate lanes.tsv row mismatch fails tools/ci/check.sh --hygiene-only
<!-- AC:END -->
