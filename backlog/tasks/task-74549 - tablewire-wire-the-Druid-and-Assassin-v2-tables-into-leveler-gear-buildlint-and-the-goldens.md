---
id: TASK-74549
title: >-
  tablewire: wire the Druid and Assassin v2 tables into leveler, gear, buildlint
  and the goldens
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T13:10:00Z'
updated_date: '2026-12-15T22:40:00Z'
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
evidence: "merged via queue #3328 (commit 7cbf5bf, 2026-12-15); not verified live"
result: "merged, not verified live: Druid and Assassin v2 tables wired (freshBuild, gear buildNames, buildlint, golden, capBanked, known_flags) and the two tests that encoded the old defaults updated; per-package tests of plandata, leveler, gear, buildlint, combat, buildfile, reach pass, windows vet and go build ./cmd/d2bot pass"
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
- [x] #3 go test -count=1 -p 1 passes per package for plandata, leveler, gear, buildlint, combat, buildfile, reach; GOOS=windows go vet on the same
<!-- AC:END -->
