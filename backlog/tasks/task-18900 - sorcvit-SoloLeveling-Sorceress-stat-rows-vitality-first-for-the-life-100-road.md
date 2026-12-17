---
id: TASK-18900
title: 'sorcvit: SoloLeveling Sorceress stat rows, vitality first (life 100 road floor)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T09:00:00Z'
updated_date: '2026-12-08T09:00:00Z'
labels:
  - bot
  - bot-fix
  - unverified-live
  - lane-bot
dependencies: []
priority: high
ordinal: 736000
card: "sorcvit"
no_milestone: "fix from the sorc-b probe, follows the sorcbslow diagnosis"
branch: agent/sorcvit
lane: next
verified: offline
partial: true
partial_reason: "reruns 2720 to 2723 are the coordinator live check"
owns:
  - "internal/plandata/build-sololeveling_sorceress_leveling.json"
  - "internal/plandata/sorcvit_test.go"
evidence: "docs/probes/sorc-b-slow-2026-12-08.md on branch history (commit 1705f1350)"
result: "Offline only. Stat rows reordered (data only): vitality takes all points clvl 2 to 15, max life from the class base 117 at clvl 8 (was 47 at vitality 0) and 194 at clvl 15 (was 89 at clvl 16); stat totals at clvl 30 and every skill row unchanged. Test TestSololevelingSorceressLifeMilestones (two builds). Not run live: the coordinator reruns 2720 to 2723."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: sorc-b (2722) had max life 51 at clvl 12, so the underground_passage road (caster max life 100) refused her 1412 times. Done when: the table reaches life 100 by clvl 8 and about 190 by clvl 15, proven offline.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Stat rows reordered, skill rows and stat totals unchanged
- [x] #2 Plan-data test proves the life milestones for two builds
- [ ] #3 Reruns 2720 to 2723 on the merged code (coordinator, live)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
