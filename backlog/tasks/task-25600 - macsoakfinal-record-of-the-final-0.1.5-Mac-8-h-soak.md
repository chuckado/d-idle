---
id: TASK-25600
title: 'macsoakfinal: record of the final 0.1.5 Mac 8 h soak (M4)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T22:30:00Z'
labels:
  - docs
  - probe
dependencies: []
priority: medium
ordinal: 25600000
card: "macsoakfinal"
no_milestone: "records the final signed 0.1.5 Mac soak"
branch: agent/macsoakfinal
lane: next
verified: U
owns:
  - "docs/probes/mac-soak-0.1.5-final-2026-12-08.md"
exclusive: []
result: "Mac 8 h soak gate MET for 0.1.5: 48 of 48 samples running, kills 142 to 2844 (about 350 per hour), clvl 3 to 10, 1 death, d2d RSS max 870 MiB, bot RSS 119 to 188 MiB flattening, log rotated, clean stop. Recomputed from the copied samples.log and progress.log; bot log not read, so the death cause and panic lines are U. Offline analysis."
contracts: []
evidence: "docs/probes/mac-soak-0.1.5-final-2026-12-08.md on origin/main"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the first Mac soak could not judge progress. Done when: the final run is judged per criterion.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Per-criterion verdict recomputed from the raw files, gate status stated
<!-- AC:END -->
