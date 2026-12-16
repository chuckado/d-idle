---
id: TASK-74693
title: >-
  uirespbuilds: centre and cap the Builds panel by window class like Live and
  Hero, and survey the other panels
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T22:05:00Z'
updated_date: '2026-12-16T22:41:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68917000
card: "uirespbuilds"
branch: agent/uirespbuilds
lane: next
verified: U
owns:
  - "ui/lib/panels/builds.dart"
  - "ui/test"
exclusive: []
contracts: []
evidence: "flutter test builds_test uirespbuilds_test shell_test uiresp3_widths_test art_guard_test tripwire_source_test: 48 pass; flutter analyze clean; new test fails without the fix"
result: "merged, not verified live (no Mac shot). Cause: Builds used SectionPage whose default maxWidth is 760 inside the shell's topLeft Align, so the column was a left-aligned strip; fixed in builds.dart (contentCap cards, centred, no double cap). Survey at 1300/1800 via the real shell (empty data; panel left/width): Quests 314.5/238 and 474.5/238, Journal 314.5/252 and 474.5/252, Orders 314.5/238 and 474.5/238 (list area 290.5..1210.5 and 450.5..1550.5), Characters 225/294 and 304.5/294 (cards area 201..1300 and 280.5..1720.5). All four are left-aligned in the shell cap box with a 760 limit: Journal and Quests fixed ConstrainedBox 760 (journal.dart:40, quests.dart:340), Characters and Orders SectionPage default 760. Each needs a follow-up card."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From uishotwait (TASK-74687): on the lab Mac at 1300 and 1800 wide the Builds content column is about 760 px wide and left-aligned with a large empty area on the right; uiresp3 centred Live and Hero but not Builds. Survey Quests, Journal, Characters, Orders for the same and list what is found; if they need fixes, the lead cuts a follow-up card. Mac shots only via ui/tools/mac.sh and shotmatrix.sh, own window; screenshots outside the repo. Depends on nothing; runs after uiartguard (one UI worker at a time).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Builds is centred and capped by contentCap(WindowClassScope.of(c), ContentKind.<right kind>) like Live and Hero (uiresp3); a widget test at 760, 1300 and 1800 wide proves the column is centred and not wider than the cap; the result lists, for Quests, Journal, Characters and Orders, whether each is left-aligned at wide widths (from a widget test or a Mac shot taken with the settle wait of uishotwait), fixing ONLY Builds in this card
<!-- AC:END -->
