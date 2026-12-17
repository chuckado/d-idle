---
id: TASK-74397
title: >-
  uifixes: cheap UI audit fixes (contrast, rarity cue, font, scoped Live
  refresh, tripwire)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T21:06:00Z'
updated_date: '2026-12-15T21:26:00Z'
labels:
  - docs
  - feature
  - lane-ui
dependencies: []
priority: medium
ordinal: 68744000
card: "uifixes"
no_milestone: "ui audit follow-up"
branch: agent/uifixes
lane: next
result: "Done on the lab Mac (flutter test, analyze, format clean; goldens regenerated there), not verified in a live window. Contrast: textMute 3.83->4.72, bad 3.86->4.54 (worst surface), life/mana track 2.2->3.07/3.10; rarity mark+edge+tooltip name; IBM Plex Sans (OFL) bundled; LiveModel and LiveViewModel refresh by topic (vault change: 0 GETs); FrameSource held in app state; tripwire tests for contrast and repeat/BackdropFilter."
verified: U
evidence: "merged via queue #3201 (commit 4199e87, 2026-12-13); not verified live"
owns:
  - "ui/assets/tokens.json"
  - "ui/assets/fonts"
  - "ui/pubspec.yaml"
  - "ui/lib/state/live_model.dart"
  - "ui/lib/live/live_view_model.dart"
  - "ui/lib/app.dart"
  - "ui/lib/theme"
  - "ui/lib/panels/vault.dart"
  - "ui/lib/panels/live.dart"
  - "ui/lib/panels/hero_panel.dart"
  - "ui/test"
  - "ui/DEPENDENCIES.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Contrast tokens fixed, tripwire test
- [x] #2 Rarity second cue
- [x] #3 Bundled open-licence font
- [x] #4 Scoped Live refresh by topic, FrameSource held
- [x] #5 Source tripwire test
<!-- AC:END -->
