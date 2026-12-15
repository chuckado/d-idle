---
id: TASK-58301
title: 'lp4fix2: correct the lp4 cap-break counts (main buildlint B8: Assassin Wake of Fire clvl 15-30, Sorceress Fire Ball clvl 20-22)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T12:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 58301000
card: "lp4fix2"
no_milestone: "docs-only correction of the lp4 research doc and its SME file; no data changed"
branch: agent/lp4fix2
lane: later
verified: offline
owns:
  - "docs/research/levelplan-four-classes-2026-12-11.md"
  - "docs/research/levelplan-four-classes-sme-2026-12-11.md"
exclusive: []
contracts: []
result: "Docs only. Status banner 2 on the lp4 doc; cap-break counts in sections 0, 3.3, 6 and the fix-before-activation line corrected to main buildlint B8 (Assassin Wake of Fire clvl 15-30, Sorceress Fire Ball clvl 20-22); SME file notes the Fire Blast and Fire Bolt picks as power choices. Verified: buildlint on main a3c269ad8 and on agent/w-capdata3 5042c9358 (exported trees); table replay. Not verified live. The table fix is on agent/w-capdata3 5042c9358, not on main."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the lp4 doc and its SME file gave wrong cap-break counts (14 Assassin breaks from clvl 16; Sorceress breaks at 21 and 22). Done when: the counts match buildlint on main and the fix-before-activation line names the unmerged table fix.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cap-break counts in the lp4 doc match buildlint B8 on main (a3c269ad8)
- [x] #2 SME file: Assassin and Sorceress lines corrected; Fire Blast and Fire Bolt picks noted as power choices
- [x] #3 fix-before-activation line names the table fix on agent/w-capdata3 5042c9358 (not on main)
<!-- AC:END -->
