---
id: TASK-7800
title: 'fetishfix: Act 3 audit docs, FetishAura is not a deviation'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-07T15:30:00Z'
updated_date: '2026-12-07T15:30:00Z'
labels:
  - docs
  - research
  - fidelity
dependencies: []
priority: medium
ordinal: 780000
card: "fetishfix"
no_milestone: "follows the fetishaura card"
branch: agent/fetishfix
lane: next
verified: U
owns:
  - "docs/research/act3-monster-fidelity-2026-12-06.md"
  - "docs/research/data/act3-fidelity-chart.json"
  - "tools/research/act3_chart_gen.py"
  - "tools/research/check_act3_chart.py"
evidence: "python3 -I tools/research/act3_chart_gen.py and check_act3_chart.py ok (34 families, tally 8 MATCH / 5 DEVIATES / 21 UNTESTED); evidence for the correction is the fetishaura card (V read, V run, 1,008 pairs, none got the state)"
result: "Act 3 audit D1 / F1 / F3 / B3 / ranked item 1 corrected: FetishAura is not a deviation (game.exe never applies the state; d2d matches by omission). F3 becomes UNTESTED (its missile and cadence layers are still open), F1 stays DEVIATES for the 13 of 3,000 think ask; tally 8 / 5 / 21, DEVIATES share 29.6 percent. Docs and chart only; not verified live (no game run)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the fetishaura differential showed game.exe applies no attackrate state, so the audit's top risk is not a deviation. Done when: audit text, chart generator, chart and checker agree.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 audit D1, F1, F3, B3 and the ranked list corrected
- [x] #2 act3 chart regenerated and its checker passes with the new tally
<!-- AC:END -->
