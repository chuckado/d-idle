---
id: TASK-18000
title: 'earned13: register seeds for more earned Andariel runs'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T07:00:00Z'
updated_date: '2026-12-08T07:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 800000
card: "earned13"
no_milestone: "evidence registration"
branch: agent/earned13
lane: next
verified: U
owns:
  - "data/seeds/heldout.d/earned13.json"
evidence: "tools/preflight-local.sh clean; seeds 2720-2727 and 2620-2627 listed under seeds"
result: "Registers Sorceress seeds 2720-2727 (level.fresh-andariel-sorc-a) and Paladin seeds 2620-2627 (level.fresh-andariel-b) before any run. No code change. Runs not yet judged."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the earned label needs a registered seed. Done when: the register is on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 8 Sorceress and 8 Paladin seeds registered in data/seeds/heldout.d/earned13.json
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
