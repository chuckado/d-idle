---
id: TASK-1903
title: 'holyfirst: Paladin table variant: Holy Fire before Might, A/B in the arena (SoloLeveling idea)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 762000
card: "holyfirst"
no_milestone: "follows sololeveling research"
branch: agent/holyfirst
lane: later
verified: U
result: "merged, not verified live. Variant table paladin_holyfire_first (data only, opt-in by build name, default unchanged). Arena A/B in docs/probes/palholy-holyfire-ab-2026-12-05.md: no difference at clvl 18 (a ceiling, 22 to 24 of 24 kills across both hosts, M4 hf 11 vs ours 10 vs A/A 12, p 0.5). Arena cells use setup-equipped kit (CHEATED/IMPOSSIBLE): direction only, not an earned run."
evidence: "internal/plandata/consistency_test.go TestBuildTablesConsistent (covers build-*.json) and docs/probes/palholy-holyfire-ab-2026-12-05.md section 3"
owns:
  - "internal/plandata/build-paladin_holyfire_first.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: SoloLeveling buys Might 1, Holy Fire 3, Zeal 4 by clvl 12 and uses Holy Fire as the aura from clvl 6 (Paladin.Start.js lines 94-98, 159-163); our v2 table buys Might 5 to 6 first. Our model says Might wins on a lone boss, Holy Fire may win in crowds (docs/research/paladin-skill-usage-audit-2026-12-04.md section 4). Done when: a data only variant table exists and the arena A/B (n at least 8 per arm, variable control list) reports kills and time in contact. Do not copy their Resist Fire spend.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 variant table passes TestBuildTablesConsistent
- [x] #2 A/B report with controls filled; result states sign and size, or "no difference"
<!-- AC:END -->
