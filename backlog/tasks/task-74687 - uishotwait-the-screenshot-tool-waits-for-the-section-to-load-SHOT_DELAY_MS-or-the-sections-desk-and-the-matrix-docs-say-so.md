---
id: TASK-74687
title: 'uishotwait: the screenshot tool waits for the section to load (SHOT_DELAY_MS or the section''s desk) and the matrix docs say so'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-16T21:29:00Z'
labels:
  - bot
  - chore
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68911000
card: "uishotwait"
branch: agent/uishotwait
lane: next
verified: U
owns:
  - "ui/lib/shot.dart"
  - "ui/lib/main.dart"
  - "ui/tools/shotmatrix.sh"
  - "docs/ui-test-howto.md"
  - "ui/test"
exclusive: []
contracts: []
updated_date: '2026-12-16 22:18'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From uibuildsload (TASK-74682): lib/main.dart shoots through shootLive as soon as Live has hero, quest board and feed; Builds loads 4 sequential GETs from initState, so the capture is taken before the load ends; SHOT_DELAY_MS is only read in shootWhenReady (ui/lib/shot.dart), which main never calls, so the env var does nothing. Mac captures only via ui/tools/mac.sh and shotmatrix.sh, own window only. ui/lib/main.dart is not a listed hot file.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 shootLive (ui/lib/main.dart, ui/lib/shot.dart) waits for the section's desk or honours SHOT_DELAY_MS; ui/tools/shotmatrix.sh passes SHOT_FORCE_MS through; docs/ui-test-howto.md section 6 stops blaming a stale binary or a Builds bug (the 'stuck on Loading builds' line was the shot race, card uibuildsload) and corrects the uiresp9 findings; Builds shots re-run at 900/1300/1800 on a Mac build rebuilt from the branch tip (not the pre-merge build uibuildsload used), and only then does the doc claim Builds judged at 900+
<!-- AC:END -->
