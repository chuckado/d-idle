---
id: TASK-74331
title: >-
  wpsteps: activate the Outer Cloister, Jail 1 and Inner Cloister waypoints in
  the Tools chunk
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T18:18:00Z'
updated_date: '2026-12-15T21:20:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 68724000
card: "wpsteps"
no_milestone: "owner request in chat 2026-12-12"
branch: agent/wpsteps
lane: next
verified: U
evidence: "merged via queue #3127 (commit 468e378, 2026-12-12); not verified live"
owns:
  - "internal/task/act1.go"
  - "internal/task/world.go"
  - "internal/task/cloisterwp_test.go"
  - "internal/task/testdata/plans/act1.txt"
exclusive: []
contracts: []
result: "Offline only (sim), real-run effect UNVERIFIED: the audit says even with waypoint 32 active the Catacombs gave 9 of 1,545 leveling minutes. Option C: StepWaypoint (optional) wp-outer-cloister (27) before to-barracks, wp-jail1 (29) and wp-inner-cloister (32) after the Malus step; area constants OuterCloister, JailLevel1, InnerCloister; no class literals, walkableHops and kit floors untouched. Tests (Sorceress and Paladin rows) FAIL on origin/main sources: 'wp27 -1, barracks 7, smith 8, wp29 -1, wp32 -1', 'the other waypoints were skipped', 'chunk stopped after a failed waypoint'; pass on the branch. Golden plan act1.txt gained 3 lines."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: heroes without waypoint 32 never reach Catacombs 1 to 3 (check 2026-12-12). Done when: the Tools chunk activates 27 (before the Barracks) and 29 then 32 (after the Smith). Covers the old Proposed card 65218 (not edited).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 StepWaypoint nodes for 27, 29, 32 in toolsNodes, optional, data-driven
- [x] #2 Tests fail on origin/main sources and pass on the branch
- [x] #3 internal/task and internal/bot tests, vet and effcfg check pass
<!-- AC:END -->
