---
id: TASK-21900
title: 'gateconf2: actgates tags.level text matches the Andariel rows (conflict 4)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T18:00:00Z'
updated_date: '2026-12-08T18:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 735600
card: "gateconf2"
no_milestone: "follows gatesyn (user directive 2026-12-08)"
branch: agent/gateconf2
lane: next
verified: U
owns:
  - "internal/plandata/actgates.json"
evidence: "text-only change in a tags string; loader ignores tags; go test plandata"
result: "Conflict 4 of gates-conflicts-2026-12-08 done: actgates.json tags.level now matches the rows (18 caster/Paladin/Sorceress, 15/14 melee/summoner); zero behavior change (tags are not read). Conflicts 2, 3 (act2plan/admission/legacyFloor) read by tooling only but with different level values (21 vs 18/20), so not neutral: left for the owner. Conflict 1 (resist floors) needs an owner decision, see report. Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: gates-conflicts doc conflict 4 (stale tag text). Done when the tag matches the rows.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tags.level text matches the rows, JSON valid, plandata tests pass
- [x] #2 other conflicts classified (neutral vs both-read) in the report
<!-- AC:END -->
