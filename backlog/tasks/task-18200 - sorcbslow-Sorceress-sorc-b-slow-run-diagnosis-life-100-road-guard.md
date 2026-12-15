---
id: TASK-18200
title: 'sorcbslow: why Sorceress 2722 (sorc-b) was slow, the life-100 road guard'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T08:10:00Z'
updated_date: '2026-12-08T08:10:00Z'
labels:
  - docs
  - probe
dependencies: []
priority: medium
ordinal: 18200000
card: "sorcbslow"
no_milestone: "diagnosis of the sorc-b earned run"
branch: agent/sorcbslow
lane: next
verified: U
owns:
  - "docs/probes/sorc-b-slow-2026-12-08.md"
evidence: "bot.log of runs 20261208-051328-2b3c08-09ef39 (2722) and 20261208-023336-1bb4de-2bcd81 (2720) copied from the M4, read offline"
result: "docs/probes/sorc-b-slow-2026-12-08.md: 2722 lost about 1800 game minutes to the underground_passage road guard (caster max life 100) because the SoloLeveling stat table delays vitality; Stony Field loop at 137 XP/min, 4 deaths at life 55 to 121. Proposed fix card sorcvit. Diagnosis only, nothing run live."
controls: "free: offline log diagnosis, no measured run"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: sorc-b was at 2h40 with only Blood Raven killed while sorc-a reached Andariel in 76 to 82 minutes. Done when: the doc names where and why the time was lost.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Per-area timeline, deaths and the row difference written in docs/probes/sorc-b-slow-2026-12-08.md
- [x] #2 One fix card proposed
<!-- AC:END -->
