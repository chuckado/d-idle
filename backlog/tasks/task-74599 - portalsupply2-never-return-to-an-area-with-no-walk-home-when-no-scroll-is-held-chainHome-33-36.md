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
partial: true
partial_reason: "internal/town/beltfix3_test.go (not in owns) still walks the chain from area 35; with that row changed to 22 and 32 the town package passes on the gate host; live proof not done"
owns:
  - "internal/resource/town.go"
  - "internal/resource/town_test.go"
  - "internal/town/trip.go"
  - "internal/town/backtofield_test.go"
  - "internal/resource/policy_test.go"
  - "internal/town/beltfix3_test.go"
exclusive: []
contracts: []
result: "Code and tests written; policy_test.go row updated; resource tests pass on the worker host; the town tests (new and old) SKIP there too (no /tmp/d2mpq), so the guard is NOT exercised. Tested offline only, NOT verified live. Build-specific: none (area data table). Live proof: drill of the 6101 storm under the earned runner, not done."
evidence: "the worker host, nice -n 19 go test -p 1 ./internal/town ./internal/resource: ok, but every town sim test skipped (no game tables); resource tests incl. TestChainHomeAreaFarSideDoor pass; go vet and GOOS=windows go vet clean"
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
