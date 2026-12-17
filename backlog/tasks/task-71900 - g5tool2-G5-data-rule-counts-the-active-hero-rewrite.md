---
id: TASK-71900
title: 'g5tool2: G5 data rule counts the active hero rewrite'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T03:31:00Z'
updated_date: '2026-12-15T20:47:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 68715000
card: "g5tool2"
no_milestone: "owner-approved gate tool fix"
branch: agent/g5tool
lane: next
verified: U
evidence: "merged via queue #3054 (commit 3f03cf1, 2026-12-12); not verified live"
result: "New data rule in tools/updatedrill-evidence.sh with tests (bash tools/updatedrill-evidence_test.sh passes); run on the saved Neo paste gives GATE G5: MET. Offline only, not verified live."
owns:
  - "tools/updatedrill-evidence.sh"
  - "tools/updatedrill-evidence_test.sh"
  - "docs/process/update-drill-neo.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the first real start of a new version saves the active hero, so G5 cannot require equal hash lists (owner decision 2026-12-11). Done when: the evidence tool applies the new data rule (docs/process/update-drill-neo.md) and its tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Evidence tool applies the new data rule; tests cover real shape, corrupt, lost, other-hero, active-char, rollback-differs
- [x] #2 Doc and evidence text state the rule
<!-- AC:END -->
