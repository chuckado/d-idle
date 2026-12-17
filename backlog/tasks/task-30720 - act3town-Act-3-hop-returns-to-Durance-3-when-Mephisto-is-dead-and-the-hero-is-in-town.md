---
id: TASK-30720
title: 'act3town: Act 3 hop returns to Durance 3 when Mephisto is dead and the hero is in town'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T18:00:00Z'
updated_date: '2026-12-10T18:00:00Z'
labels:
  - bot
  - chore
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 30720000
no_milestone: "ad hoc fix"
branch: "agent/act3town"
card: "act3town"
owns:
  - "internal/task/act3.go"
  - "internal/task/act3town_test.go"
exclusive: []
contracts: []
verified: offline
evidence: "go test -count=1 -p 1 ./internal/task/... ./internal/questboard/; go run ./cmd/effcfg --app (hash bfaf8094fdc6 before and after)"
result: "The hop's travel step is done only once the hero stands in Durance 3 after the kill, so a hero killed-in-town walks back (x.Travel: town portal or route) and then takes the red portal. Tests for Paladin and Sorceress worlds. A restarted bot (new game, no red portal) fights Mephisto again, no workaround. Farm runs never start the hop (act34auto autoStart firstKill). Effective config unchanged. Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Mephisto dead and hero in town idled the Act 3 hop. Done when the hero returns to Durance 3 and takes the portal.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Killed-in-town hero returns to Durance 3 (Paladin and Sorceress tests)
- [x] #2 effcfg hash unchanged
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
