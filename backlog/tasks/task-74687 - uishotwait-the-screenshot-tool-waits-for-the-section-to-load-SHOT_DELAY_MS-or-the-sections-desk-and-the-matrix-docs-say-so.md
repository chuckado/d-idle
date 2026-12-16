---
id: TASK-74687
title: >-
  uishotwait: the screenshot tool waits for the section to load (SHOT_DELAY_MS
  or the section's desk) and the matrix docs say so
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T21:29:00Z'
updated_date: '2026-12-16T22:33:00Z'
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
result: "merged candidate. shoot() waits for SHOT_DELAY_MS and for the Loading text to go (3 clean polls, 15 s bound); verified on the lab Mac fixture viewer: Builds loaded at 900x600, 1300x800, 1800x928 (looked at the PNGs); live, hero, vault at 900x600 still shoot. Not verified against a live bot."
evidence: "flutter test test/shot_settle_test.dart tripwire_source_test.dart; flutter analyze; bash -n shotmatrix.sh; SECTIONS=builds ui/tools/shotmatrix.sh OUT 900x600 1300x800 1800x1000 on build 37a4e14ea (Mac, UI_MAC_DIR maclab/uishotwait)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From uibuildsload (TASK-74682): lib/main.dart shoots through shootLive as soon as Live has hero, quest board and feed; Builds loads 4 sequential GETs from initState, so the capture is taken before the load ends; SHOT_DELAY_MS is only read in shootWhenReady (ui/lib/shot.dart), which main never calls, so the env var does nothing. Mac captures only via ui/tools/mac.sh and shotmatrix.sh, own window only. ui/lib/main.dart is not a listed hot file.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 shootLive (ui/lib/main.dart, ui/lib/shot.dart) waits for the section's desk or honours SHOT_DELAY_MS; ui/tools/shotmatrix.sh passes SHOT_FORCE_MS through; docs/ui-test-howto.md section 6 stops blaming a stale binary or a Builds bug (the 'stuck on Loading builds' line was the shot race, card uibuildsload) and corrects the uiresp9 findings; Builds shots re-run at 900/1300/1800 on a Mac build rebuilt from the branch tip (not the pre-merge build uibuildsload used), and only then does the doc claim Builds judged at 900+
<!-- AC:END -->
