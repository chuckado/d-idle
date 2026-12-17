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
result: "NIGHT_CFG and PC_CFG defaults set to 7b7012c6c52b in tools/night.sh and tools/night-precheck.sh; bash tools/night_test.sh and bash tools/night-precheck_test.sh both pass (all ok) on current main; merged, not verified live (script defaults only)"
evidence: "bash tools/night_test.sh -> night_test: all ok; bash tools/night-precheck_test.sh -> night-precheck_test: all ok; grep 7b7012c6c52b tools/night.sh tools/night-precheck.sh; merge bbe0fbed4 (agent/hashpin)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: NIGHT_CFG and PC_CFG defaults still say d7bdc011c09b. Change only those two defaults (NIGHT_SOAK_CFG and the gate-evidence BIND_CFG bfaf8094fdc6 belong to the Linux soak and stay). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 NIGHT_CFG default in tools/night.sh and PC_CFG default in tools/night-precheck.sh are 7b7012c6c52b; bash tools/night_test.sh and bash tools/night-precheck_test.sh pass
<!-- AC:END -->
