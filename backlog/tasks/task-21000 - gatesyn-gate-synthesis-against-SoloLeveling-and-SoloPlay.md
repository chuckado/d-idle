---
id: TASK-21000
title: 'gatesyn: gate synthesis, every A-D gate against SoloLeveling and SoloPlay, phase-2 proof plan'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T17:00:00Z'
updated_date: '2026-12-08T17:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 735500
card: "gatesyn"
no_milestone: "user directive 2026-12-08: re-evaluate all progression gates against prior art"
branch: agent/gatesyn
lane: next
verified: U
owns:
  - "docs/research/gates-synthesis-2026-12-08.md"
evidence: "docs only; 209 rows judged from registers A-D and the SoloLeveling/SoloPlay reads, repo values spot-checked V"
result: "docs/research/gates-synthesis-2026-12-08.md: one row per gate (209): 64 ADOPT-PRIOR-ART, 77 KEEP, 45 REMOVE, 23 UNKNOWN; rules each adoption presumes; 10-step phase-2 proof plan (caster life floor first: measured stall); register disagreements listed. Not verified live: no run launched."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: user directive 2026-12-08, trust the prior art until a measured failure in our lab under their rule proves it false; the four gate registers and the two prior-art reads need one verdict per gate. Done when: the synthesis doc has the verdict table, the supporting-rules section and a prioritised proof plan.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One row per gate of registers A-D with prior-art equivalents from both sources, agreement and a verdict with evidence strength
- [x] #2 Rules they rely on for each adopted family, and a 10-step phase-2 proof plan with scenario rows, seeds, metrics, offline checks and snapshots
- [x] #3 Register disagreements and unverified claims flagged
<!-- AC:END -->
