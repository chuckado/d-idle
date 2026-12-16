---
id: TASK-74599
title: 'portalsupply2: never return to an area with no walk home when no scroll is held (chainHome 33-36)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-16T06:33:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 68853000
card: "portalsupply2"
no_milestone: "earned Act 1 first (owner 2026-12-14); part A of the fix proposal in docs/probes/portal-supply-2026-12-16.md (branch agent/portalprobe, queued), fix list accepted by owner 2026-12-16"
branch: agent/portalsupply2
lane: now
verified: U
owns:
  - "internal/resource/town.go"
  - "internal/resource/town_test.go"
  - "internal/town/trip.go"
  - "internal/town/backtofield_test.go"
  - "internal/resource/policy_test.go"
exclusive: []
contracts: []
result: "Code and tests written, tested offline only, NOT verified live; blocked at the gate: internal/resource/policy_test.go TestChainHomeIncludesTheTowerAndTheMonasteryRoute (not in owns) still expects 33-36 chain home (patch in the report); the new town tests need game tables (skip here, run on the worker host). Build-specific: none (area data table). Live proof: drill of the 6101 storm under the earned runner, not done."
evidence: "go vet and GOOS=windows go vet of internal/resource and internal/town clean; internal/town tests skip without /tmp/d2mpq; resource test fails only on the old policy_test row"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: seed 6101 of the earned run: a 30 game-minute standoff in area 33 (minutes 3477-3507) made the 4088-line 'from 33' storm and most of the 4484 'no town portal scroll or tome' lines; the stall watchdog ended it with Save and Exit. Cause: resource/town.go lists area 33 as a walkable way home but its exit is a far-side door, and BackToField re-enters through the standing portal with 0 scrolls (trip.go ~395). Part A only (S): data row so ChainHomeArea(33) is false (check 34-36 the same way, tag U if unproven) and BackToField refuses a return (typed error) when the target has no walk home and no scroll or tome charge is held. Part B (shop ordering) is NOT in this card. internal/bot/goal.go is NOT touched. Build-specific: none (area data table).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 internal/resource/town.go: ChainHomeArea(33) is false and 34-36 are judged from the doc and the code (each tagged VERIFIED or U in a comment); internal/town/trip.go BackToField returns a typed error (ErrNoWayHome or similar) when the target is not a walkable home, no waypoint there, and the pack has no scroll and the tome has 0 charges; the caller handles it (read the caller; if it needs a file outside owns, stop and report); tests in owned files: for the Sorceress kit and the Paladin kit, (1) 11 gold, 0 scrolls, tome 0 charges, standing portal to 33: refused, no area change; (2) same hero with 1 scroll or 1 tome charge: succeeds; plus ChainHomeArea(33) false and a real field (area 4) true; tested offline, NOT verified live
- [ ] #2 go vet and go test -p 1 ./internal/resource ./internal/town pass; gofmt clean; GOOS=windows go vet ./internal/town ./internal/resource; tools/preflight-local.sh last line pasted; result says what is build-specific (none) and that the live proof is a drill of the 6101 storm under the earned runner (not done)
<!-- AC:END -->
