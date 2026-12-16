---
id: TASK-74702
title: >-
  uiarthero3a: turn the panel-char backdrop off on the live Hero screen (class
  art stays)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T23:16:00Z'
updated_date: '2026-12-16T23:50:00Z'
labels:
  - bot
  - chore
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74697
priority: high
ordinal: 68925000
card: "uiarthero3a"
branch: agent/uiarthero3a
lane: next
verified: U
owns:
  - "ui/lib/panels/hero_section.dart"
  - "ui/test"
exclusive: []
contracts: []
result: "merged, not verified live; heroFrameBackdrop = false, the live Hero screen draws class art and no backdrop, no worse than before uiarthero2"
evidence: "flutter test uiarthero2_test uiarthero_test hero_* art_guard art_test tripwire_source shell uiresp3_widths: 41 pass; flutter analyze clean"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follows the real-art look of uiarthero2 (TASK-74697): the panel-char backdrop at 0.55 opacity draws small under the stat columns and the numbers collide with the frame's boxes (poor readability; text verdict in that card). Minimal safe fix until uiarthero3 lays the stats out on the frame's boxes. Requires uiarthero2 merged (it adds the code path).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The live Hero screen no longer draws the panel-char backdrop behind the stat text; class-<code> art stays; the backdrop code path stays behind ONE named constant or flag (e.g. heroFrameBackdrop = false) so uiarthero3 can reuse it; tests cover art present with the flag off (class art drawn, no panel-char fetch) and the code path still exercised by a test that sets the flag on; art_guard green; labels, order, terms unchanged; result says the live screen is no worse than before uiarthero2
<!-- AC:END -->
