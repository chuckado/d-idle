---
id: TASK-74693
title: 'uirespbuilds: centre and cap the Builds panel by window class like Live and Hero, and survey the other panels'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-16T22:05:00Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From uishotwait (TASK-74687): on the lab Mac at 1300 and 1800 wide the Builds content column is about 760 px wide and left-aligned with a large empty area on the right; uiresp3 centred Live and Hero but not Builds. Survey Quests, Journal, Characters, Orders for the same and list what is found; if they need fixes, the lead cuts a follow-up card. Mac shots only via ui/tools/mac.sh and shotmatrix.sh, own window; screenshots outside the repo. Depends on nothing; runs after uiartguard (one UI worker at a time).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Builds is centred and capped by contentCap(WindowClassScope.of(c), ContentKind.<right kind>) like Live and Hero (uiresp3); a widget test at 760, 1300 and 1800 wide proves the column is centred and not wider than the cap; the result lists, for Quests, Journal, Characters and Orders, whether each is left-aligned at wide widths (from a widget test or a Mac shot taken with the settle wait of uishotwait), fixing ONLY Builds in this card
<!-- AC:END -->
