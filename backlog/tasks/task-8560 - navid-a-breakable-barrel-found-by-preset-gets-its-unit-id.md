---
id: TASK-8560
title: 'navid: a breakable barrel found by preset gets its unit id, so the sealed gate opens'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T17:40:00Z'
updated_date: '2026-12-07T17:40:00Z'
labels:
  - ops
  - bug
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 856000
card: "navid"
no_milestone: "nav fix from earned Paladin runs 2604/2605"
branch: agent/navid
lane: next
verified: U
owns:
  - "internal/nav/breakers.go"
  - "internal/nav/seed242_test.go"
evidence: "go vet and go test ./internal/nav -p 1; logs f-b2604 and f-a2605 show 'break interact failed ... NPC range' on every barrel in Tower Cellar Level 3"
result: "nav breakBlockers sent Interact with unit id 0 for barrels found through map presets; the d2d controller refuses that (NPC-range message), so the stairs to Tower Cellar Level 4 (gate sealed by barrels, class 7/11) never opened and the area was skipped nav-stuck. Fix: the blocker takes the id of the listed object at the same spot (NPCIDBase + preset index). Test on Paladin and Sorceress subtests. NOT verified live (no live runs): that an interact on the barrel clears its footprint in d2d."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Tower Cellar Level 3 stairs sealed by barrels; the break interact was sent with id 0 and refused. Done when: blocker carries the listed object id.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a preset blocker takes the listed object's unit id (Paladin and Sorceress subtests)
- [x] #2 go vet and go test of internal/nav pass
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
