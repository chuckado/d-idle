---
id: TASK-74549
title: 'tablewire: wire the Druid and Assassin v2 tables into leveler, gear, buildlint and the goldens'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T13:10:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies:
  - TASK-74541
priority: medium
ordinal: 68823000
card: "tablewire"
no_milestone: "wiring for drudefault and assfade"
branch: agent/tablesplan
lane: next
verified: U
partial: true
partial_reason: "two tests outside owns still encode the old defaults: internal/leveler/palzeal_test.go and internal/combat/barbshouts_test.go (patch in the worker report)"
result: "partial, not merged, not verified live: wiring done in the six owned files; plandata, gear, buildlint, buildfile, reach pass, go build and go vet of cmd/d2bot pass, windows vet passes; leveler TestSelectionUnchangedForAllClasses and combat TestDefaultTableBuysWhatItsProfileNames fail until their expectations are updated (druid and assassin fresh table is now the v2; knownTableGaps loses Fade and Cyclone Armor)"
owns:
  - "internal/leveler/build.go"
  - "internal/gear/gear.go"
  - "internal/buildlint/allowlist.json"
  - "internal/combat/testdata/tablerotations.golden.txt"
  - "internal/buildfile/share_test.go"
  - "internal/reach/known_flags.txt"
  - "internal/leveler/palzeal_test.go"
  - "internal/combat/barbshouts_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: drudefault (74541) and assfade (74544) add build-druid_fire_normal30-v2 and build-assassin_fireblast_normal30-v2 in internal/plandata; without wiring they turn buildlint, combat, gear, buildfile and reach red (worker report 2026-12-15). Same branch agent/tablesplan. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 freshBuild[druid] and freshBuild[assassin] point at the v2 names (constants in internal/leveler/build.go); both names are in internal/gear/gear.go buildNames
- [x] #2 buildlint allowlist has the B10 entries of both old tables under the v2 names; tablerotations golden regenerated (D2LOD_WRITE_GOLDEN=1); capBanked and known_flags.txt list the assassin v2
- [ ] #3 go test -count=1 -p 1 passes per package for plandata, leveler, gear, buildlint, combat, buildfile, reach; GOOS=windows go vet on the same
<!-- AC:END -->
