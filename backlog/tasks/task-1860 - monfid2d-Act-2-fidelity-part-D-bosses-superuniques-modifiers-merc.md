---
id: TASK-1860
title: >-
  monfid2d: Act 2 fidelity part D, bosses, superuniques, modifiers, Act 2
  mercenary
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T13:00:00Z'
updated_date: '2026-12-05T17:18:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 736000
card: "monfid2d"
no_milestone: "docs follow-up of monfid1, fidstatic and act1matrix"
branch: agent/monfid2d
lane: next
verified: U
owns:
  - "docs/research/act2-monster-fidelity-d-bosses-2026-12-05.md"
  - "docs/research/data/act2-d-fidelity-chart.json"
evidence: "static decomposition; python3 -I -c json.load of the chart file; no emulator, no game"
result: "docs only, nothing run, not verified live. docs/research/act2-monster-fidelity-d-bosses-2026-12-05.md: the ten Act 2 superuniques, Duriel, modifiers in Act 2 and the Desert Mercenary decomposed against fork cbd04ef7b: 1 MATCH (Dark Elder), 14 UNTESTED, 0 DEVIATES, 13 untested deviations D1 to D13 ranked with differentials, top 10 closing steps, bot findings B1 to B6, no PR candidate. New: hireling damage on boss rows (50 / 35 / 25 percent, FUN_0057c060) read on both sides but stubbed out in every oracle; long melee poison conversion (Radament, Kaa, mummies) not understood. Chart data docs/research/data/act2-d-fidelity-chart.json (15 families, 11 layers)."
controls: "docs only; the d2d side is read-only at fork commit cbd04ef7b; nothing run; every V run count is quoted from an earlier trace and named"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner question 2026-12-05, does d2d behave like game.exe 1.14d for the Act 2 bosses, superuniques, the unique and champion modifiers and the Act 2 mercenary, so none throws the gate numbers out of whack. Done when: one trace doc with per-boss rows, a modifier table, a mercenary section, ranked deviations with differentials, bot findings, drill recipe and proposed matrix text, plus chart data.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace doc with per-boss rows, modifiers, merc, ranked deviations, top 10 closing steps
- [x] #2 chart data JSON in the Act 1 schema
<!-- AC:END -->
