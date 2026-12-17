---
id: TASK-74457
title: 'uilinux: Linux runner prep and build doc for ui/'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T17:05:00Z'
updated_date: '2026-12-15T22:35:00Z'
labels:
  - docs
  - chore
  - lane-ui
dependencies: []
priority: medium
ordinal: 68763000
card: "uilinux"
no_milestone: "scope card 2 of ui-all-platforms-scope"
branch: agent/uilinux
lane: next
verified: U
evidence: "merged via queue #3265 (commit a27f90f, 2026-12-14); not verified live"
owns:
  - "docs/ui-linux-build.md"
exclusive: []
contracts: []
result: "docs/ui-linux-build.md written; no Flutter SDK on dev box or worker host, so linux/ and pubspec change are steps, not generated. Not built, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
No Flutter SDK on the dev box or the worker host, so the linux/ folder and pubspec change are written as steps, not generated. Done when the doc exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/ui-linux-build.md written (commands, packages, guirun test, CPU-gate note, UNVERIFIED list)
- [x] #2 Flutter SDK location recorded; runner patch documented
<!-- AC:END -->
