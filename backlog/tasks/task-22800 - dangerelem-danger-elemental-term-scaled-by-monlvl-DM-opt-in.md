---
id: TASK-22800
title: 'dangerelem: danger score elemental term scaled by the monlvl DM row (opt-in, default off)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T20:00:00Z'
updated_date: '2026-12-08T20:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: low
ordinal: 735800
card: "dangerelem"
no_milestone: "follow-up of dmgunits, user 2026-12-08: danger score stays off, keep the model correct"
branch: agent/dangerelem
lane: next
verified: U
owns:
  - "internal/danger/generate.go"
  - "internal/danger/bosses.go"
  - "internal/danger/params.go"
  - "internal/danger/elemscale_test.go"
  - "docs/research/danger-elemental-scale-2026-12-08.md"
evidence: "offline: go test internal/danger internal/power internal/agency (golden over extracted rows, Normal and Hell, physical-only and elemental monster, default off equals the old table)"
result: "Real: internal/danger added the elemental El*MinD/MaxD term as points while the physical term is scaled by the monlvl DM row; the elemental columns are on the same percent scale (V read: clawviper3 A1 51-92 vs fire 50-91, sandraider3 S1 80-100 vs fire 100-130). The earlier doc had the direction wrong: the unscaled term is too HIGH (Andariel Normal poison 33 vs 2.64). New danger.Params.ElemDMPct (default false, shipped table unchanged) scales it; missing monlvl row is an error naming monster, difficulty, table. Andariel Normal: 12.56 physical alone is 37 percent under the measured 17-23, 15.2 with poison is within 30 percent. Engine rule for the elemental slots is S (game.exe V run covers A1..S1 only); poison duration not modelled (U). No lab run, nothing verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: dmgunits listed that the danger table's elemental term is not scaled like the physical term. Done when: the correct term is verified from the extracted columns, fixed behind an opt-in with golden tests, and the default table is unchanged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Elemental scale verified from the extracted monstats columns (percent of the DM row; engine rule S)
- [x] #2 danger.Params.ElemDMPct opt-in, default off is zero-diff; error names monster, difficulty and table
- [x] #3 Golden tests at Normal and Hell: Andariel poison slot, physical-only and elemental monster
<!-- AC:END -->
