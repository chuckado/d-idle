---
id: TASK-20900
title: 'sorcseeds: eight fresh registered seeds 2730 to 2737 for level.fresh-andariel-sorc-c'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T12:00:00Z'
updated_date: '2026-12-08T12:00:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 738000
card: "sorcseeds"
no_milestone: "seed registration for the sorcfaith sorc-c row, coordinator brief 2026-12-08"
branch: agent/sorcseeds
lane: next
verified: offline
partial: true
partial_reason: "the sorc-c runs themselves are the coordinator live check"
owns:
  - "data/seeds/heldout.d/earned14.json"
  - "tools/provingground/scenarios/levelfresh.json"
result: "Offline only. level.fresh-andariel-sorc-c now lists fresh seeds 2730 to 2737 (2710 to 2713 are spent), registered before any run in data/seeds/heldout.d/earned14.json; no clash with any other seed list. Stacked on agent/sorcfaith."
evidence: "go run ./cmd/d2scenario validate; tools/preflight-local.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: sorc-c reused sorc-b's spent seeds. Done when: sorc-c lists 2730 to 2737 and they are registered as held-out before any run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Seeds 2730 to 2737 registered in earned14.json
- [x] #2 sorc-c seed list switched, d2scenario validate green
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
