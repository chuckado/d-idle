---
id: TASK-74710
title: 'charboxfix: correct the A y column of the Character screen box doc'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T01:08:00Z'
updated_date: '2026-12-17T08:37:00Z'
labels:
  - docs
  - research
  - lane-lab
dependencies: []
priority: low
ordinal: 68932000
card: "charboxfix"
no_milestone: "doc correction, no milestone"
branch: agent/lab-cards-2026-12-17
lane: next
verified: U
owns:
  - "docs/probes/charboxes-2026-12-17.md"
exclusive: []
contracts: []
result: "docs only, not verified live; numbers come from the ui lane's measurement (hero_section.dart at d1226a79d)"
evidence: "docs/probes/charboxes-2026-12-17.md (banner and Correction section); source: ui lane probe, ui/lib/panels/hero_section.dart"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator order 2026-12-16 (owner lane: lab, the measurement was lab's). Source: lane-ui uiarthero4 re-measured the box rects directly in the served 320x432 panel-char picture (V, +-1 px, numbers only). Doc edit only by a Haiku or Sonnet worker, no capture, no game. Corrected B column is a later card after tonight's drain. Done when the banner and table are in and preflight is clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/charboxes-2026-12-17.md carries a '> status:' banner under its title and a correction table of the A y deltas (name/class 10, Level/Experience/Next Level 9, Strength 7, Damage rows 8 and 6, Dexterity 6, Attack Rating rows 6 and 6, Defense 6, Vitality 5, Stamina 5, Life 4, Energy/Mana 3, resists 3/2/1/0; measured y is higher than the doc's A y), says widths, heights and x are unchanged, names ui/lib/panels/hero_section.dart at d1226a79d as the V constants, and notes that the B column may carry a scale/offset error ('picture y offset 50' was a guess; B minus 50 does not hold uniformly)
<!-- AC:END -->
