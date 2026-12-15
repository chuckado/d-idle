---
id: TASK-74560
title: 'hashpinops: night.sh and night-precheck.sh default the config pin to 7b7012c6c52b'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T15:35:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68830000
card: "hashpinops"
no_milestone: "owner order 2026-12-15"
branch: agent/hashpin
lane: next
verified: U
owns:
  - "tools/night.sh"
  - "tools/night-precheck.sh"
  - "tools/night_test.sh"
  - "tools/night-precheck_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: NIGHT_CFG and PC_CFG defaults still say d7bdc011c09b. Change only those two defaults (NIGHT_SOAK_CFG and the gate-evidence BIND_CFG bfaf8094fdc6 belong to the Linux soak and stay). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 NIGHT_CFG default in tools/night.sh and PC_CFG default in tools/night-precheck.sh are 7b7012c6c52b; bash tools/night_test.sh and bash tools/night-precheck_test.sh pass
<!-- AC:END -->
