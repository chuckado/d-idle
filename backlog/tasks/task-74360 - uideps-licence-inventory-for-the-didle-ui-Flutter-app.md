---
id: TASK-74360
title: 'uideps: licence inventory for the didle-ui Flutter app'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T04:57:00Z'
updated_date: '2026-12-15T21:23:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 68734000
card: "uideps"
no_milestone: "docs-only release prerequisite for the Flutter UI"
branch: agent/uideps
lane: next
verified: U
evidence: "merged via queue #3163 (commit 0ee9855, 2026-12-13); not verified live"
owns:
  - "ui/DEPENDENCIES.md"
  - "THIRD_PARTY.md"
exclusive: []
result: "ui/DEPENDENCIES.md inventories the 24 hosted packages plus Flutter 3.50.3, Dart 3.14.3 and the engine bundle, and THIRD_PARTY.md gained 4 rows; licences read from a pub cache and the lab Mac SDK, not run in a game. 0 GPL, LGPL or MPL found; one CC BY-SA data file in characters flagged; 8 open legal questions left to the owner."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Prerequisite named in the proposed Flutter ADR items 3 and 8. Done when the three acceptance criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui/DEPENDENCIES.md lists every pubspec.lock package with licence read from source
- [x] #2 THIRD_PARTY.md rows for Flutter, Dart, engine and shipped packages
- [x] #3 open legal questions listed for the owner, none decided
<!-- AC:END -->
