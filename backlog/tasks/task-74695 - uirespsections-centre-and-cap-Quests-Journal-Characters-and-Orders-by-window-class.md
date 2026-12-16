---
id: TASK-74695
title: >-
  uirespsections: centre and cap Quests, Journal, Characters and Orders by
  window class
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T22:31:00Z'
updated_date: '2026-12-16T23:12:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74693
priority: low
ordinal: 68919000
card: "uirespsections"
branch: agent/uirespsections
lane: next
verified: U
owns:
  - "ui/lib/panels/quests.dart"
  - "ui/lib/panels/journal.dart"
  - "ui/lib/panels/characters.dart"
  - "ui/lib/panels/orders.dart"
  - "ui/test"
exclusive: []
contracts: []
result: "merged, not verified live. Quests, Journal, Characters, Orders centred and capped per kind via a private _Capped (contentCap); Quests/Journal lost the fixed 760 box, Characters/Orders pass maxWidth to SectionPage."
evidence: "flutter test test/uirespsections_test.dart (12 pass, all 12 fail without the fix); quests_*, journal_test, characters_actions_test, orders_actions_test, shell_test, art_guard_test, tripwire_source_test, uirespbuilds_test pass; flutter analyze clean"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From uirespbuilds (TASK-74693) survey, all four sit at the LEFT edge of the shell content box at wide widths (measured through the real DidleApp shell with empty data): Quests left 314.5 / width 238 at 1300 and 474.5 / 238 at 1800 (fixed 760 ConstrainedBox at quests.dart:340); Journal 314.5 / 252 and 474.5 / 252 (journal.dart:40); Characters 225 / 294 and 304.5 / 294 (SectionPage default 760; a cards section, so its box is wider: caps 1180/1440 vs 920/1100 for list sections); Orders 314.5 / 238 and 474.5 / 238 (SectionPage default 760). Cause: SectionPage (ui/lib/panels/section_bits.dart, not in owns) defaults maxWidth to 760 and the shell puts content Align.topLeft inside its centred cap box. Prefer fixing in the four panels; if a shared change to section_bits.dart is cleaner (it is also used by hero_section.dart and builds.dart), ask the lead to widen owns first. Mac shots only via ui/tools/mac.sh and shotmatrix.sh, own window. Runs after uirespbuilds is merged (same pattern).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Quests, Journal, Characters and Orders are centred in the shell's content box and no wider than their own cap, using contentCap(WindowClassScope.of(c), ContentKind.<their kind>) the way builds.dart does after uirespbuilds; a widget test at 760, 1300 and 1800 per panel; Quests and Journal lose their fixed 760 ConstrainedBox (quests.dart:340, journal.dart:40) and Characters/Orders stop using the SectionPage default 760; no change in labels, order or terms; hot files untouched
<!-- AC:END -->
