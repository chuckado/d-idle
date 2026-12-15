---
id: TASK-19900
title: 'macsoakread: read of the first Mac 8 h soak samples (didle 0.1.5, M4)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T13:40:00Z'
labels:
  - docs
  - probe
dependencies: []
priority: medium
ordinal: 15990000
card: "macsoakread"
no_milestone: "reads the soakmac1208 result"
branch: agent/macsoakread
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/mac-soak-0.1.5-2026-12-08.md"
exclusive: []
result: "Read of samples.log only (no bot log): d2d churn is the designed fresh-game cycle (U, not proven from this folder), no leak in d2d (RSS resets per game), bot RSS slope about 7 MB/h and flattening; criteria 1, 3 (partly), 5, 6 met or partly met; criteria 2 and 4 NOT proven (no xp, kills or deaths in the samples). Offline analysis, nothing run on the M4."
contracts: []
evidence: "docs/probes/mac-soak-0.1.5-2026-12-08.md on origin/main"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Samples read, churn and memory questions answered with tags, gate status stated
<!-- AC:END -->
