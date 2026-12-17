---
id: TASK-74380
title: 'uirc: RC packaging for the d.idle Flutter window'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T18:54:00Z'
labels:
  - docs
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68740000
card: "uirc"
branch: agent/uirc
lane: next
verified: U
owns:
  - "ui/lib/data/token.dart"
  - "ui/lib/data/connection.dart"
  - "ui/lib/main.dart"
  - "ui/tools/"
  - "ui/macos/"
  - "ui/pubspec.yaml"
  - "ui/test/rc_test.dart"
  - "docs/ui-rc.md"
exclusive: []
result: "RC checklist docs/ui-rc.md; token file fallback, adviceFor, AboutInfo, --version, mac.sh app/dmg/locked, version 0.1.8, bundle id; analyze and 259 tests pass on the lab Mac (verified); mac.sh app/dmg NOT run (console locked), shell wiring is hook-only"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner wants a first release candidate of the native window. Done when: docs/ui-rc.md checklist exists and everything in the owned files is implemented.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/ui-rc.md RC definition of done written
- [x] #2 token file fallback, connection advice, about info, mac.sh app/dmg implemented and tested
- [ ] #3 mac.sh dmg run on the lab Mac (live check, console was locked)
<!-- AC:END -->
