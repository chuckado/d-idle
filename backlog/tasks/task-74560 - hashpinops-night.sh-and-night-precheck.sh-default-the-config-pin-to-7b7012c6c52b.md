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
partial: true
partial_reason: "the 3 night_test drain cases fail only while a live andyrecert drain is registered on this box; re-run when it ends"
result: "text/config only, nothing verified live; NIGHT_CFG and PC_CFG defaults set to 7b7012c6c52b (effcfg printed 7b7012c6c52b); the pin and precheck-config cases pass, the 3 night_test drain cases (drain stale, tree clean, tree dirty) fail here only because a live andyrecert drain is registered on this box; re-run when it ends. AC #1 left unticked until that re-run passes."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: NIGHT_CFG and PC_CFG defaults still say d7bdc011c09b. Change only those two defaults (NIGHT_SOAK_CFG and the gate-evidence BIND_CFG bfaf8094fdc6 belong to the Linux soak and stay). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 NIGHT_CFG default in tools/night.sh and PC_CFG default in tools/night-precheck.sh are 7b7012c6c52b; bash tools/night_test.sh and bash tools/night-precheck_test.sh pass
<!-- AC:END -->
