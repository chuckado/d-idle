---
id: TASK-1658
title: 'sorcstatic: default Sorceress owns Static Field and Frost Nova? (owner question)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T19:56:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-6
dependencies:
  - TASK-1653
priority: low
ordinal: 743000
card: "sorcstatic"
branch: agent/sorcstatic
evidence: docs/research/skill-usage-review-2026-12-04.md
verified: offline
partial: true
partial_reason: "criterion 2: the table row is done and tested offline; the Duriel and Mephisto arena cells with and without combat.staticCasts (n >= 8 per cell) were not run, so any benefit of Static Field is unmeasured (U)"
result: "Owner decision 2026-12-04: default Sorceress (sorceress_normal30_atk) buys one Static Field point at clvl 6 (replaces the clvl 6 Fire Bolt point; Warmth at clvl 26 becomes Fire Bolt, so Fire Bolt is 10 from clvl 11 to 25, 11 from 26). Static opener and immune fallback are now live for her; the crowd cast and Frost Nova stay dead (Frost Nova not bought). Offline only (not verified live); Duriel/Mephisto arena cells with and without combat.staticCasts not run. Build-specific data: internal/plandata/build-sorceress_normal30_atk.json."
controls: "table rows only; stats, gear tiers and knobs unchanged; the cold table sorceress_normal30 untouched (docs/process/variable-control.md)"
owns:
  - "internal/plandata/build-sorceress_normal30_atk.json"
  - "internal/leveler/build.go"
  - "internal/leveler/early_test.go"
  - "internal/leveler/palzeal_test.go"
  - "cmd/d2bot/class_test.go"
  - "internal/buildfile/sorcatk_test.go"
  - "internal/combat/sim_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-07 21:47'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER QUESTION, not decided here. Review section 7 point 2 and gap 3 in docs/research/skill-usage-review-2026-12-04.md. Today the Static opener, fallback and Frost Nova crowd cast are dead for the default Sorceress because the table buys neither skill. Depends on card slotwhen for the row form. Stat and skill plans are not changed by any other card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Owner decision recorded: one Static Field point after Andariel (reviewer recommendation) or stay two-button until a measured boss needs it
- [ ] #2 If yes: table row plus Duriel and Mephisto arena cells with and without combat.staticCasts, n >= 8 per cell (variable-control rules)
<!-- AC:END -->
