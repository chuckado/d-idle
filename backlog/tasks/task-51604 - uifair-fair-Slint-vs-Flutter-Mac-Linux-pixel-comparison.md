---
id: TASK-51604
title: 'uifair: fair Slint vs Flutter Mac/Linux pixel comparison'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T02:15:00Z'
updated_date: '2026-12-15T20:49:00Z'
labels:
  - docs
  - research
  - lane-ui
dependencies: []
priority: medium
ordinal: 50302000
card: "uifair"
no_milestone: "prep for the owner's pending native toolkit choice (2026-12-10)"
branch: agent/uifair
lane: next
verified: U
evidence: "merged via queue #2831 (commit 2dfa732, 2026-12-11); not verified live"
owns:
  - "docs/research/ui-fair-pixel-compare-2026-12-10.md"
  - "docs/research/data/ui-fair"
  - "experiments/uifair"
exclusive: []
contracts: []
result: "Same renderer class on both OSes (Slint software; Flutter flutter_tester golden path, CPU): Slint 0 to 20 px differ (0 over 2 levels); Flutter 3.0 to 3.8 % differ (2.7 to 3.4 % over 2) at 1x, 1.7 to 2.3 % at 2x, all of it glyph edges (text crops 5 to 12 %), gradients 0 %. The earlier 64 to 80 % was GPU vs software GL. 30 pictures + metrics in docs/research/data/ui-fair. Offscreen, not a real window; verified by measurement here, Retina and compositor colour management not verified (owner steps in the doc)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Same-renderer-class Mac vs Linux renders of the bake-off fixture in both toolkits, with the bake-off metrics
- [x] #2 Text and gradient crop comparison, remaining differences by cause, owner steps for the real Retina and scroll re-run
<!-- AC:END -->
