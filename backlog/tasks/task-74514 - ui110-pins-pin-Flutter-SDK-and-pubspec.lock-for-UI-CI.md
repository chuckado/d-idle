---
id: TASK-74514
title: 'ui110-pins: pin Flutter SDK and pubspec.lock for UI CI'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T02:25:00Z'
updated_date: '2026-12-15T22:37:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 68803000
card: "ui110-pins"
no_milestone: "part of the 0.1.10 UI packaging plan"
branch: agent/ui110c
lane: next
verified: U
evidence: "merged via queue #3288 (commit 69e59ba, 2026-12-15); not verified live"
result: "pins + check script + test done; run offline, pub get step not exercised (no SDK here)"
owns:
  - "release/ui-pins.json"
  - "tools/ui-ci-check.sh"
  - "tools/ui-ci-check_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release/ui-pins.json pins Flutter 3.50.3 (commit), the ui/pubspec.lock sha256 and the media_kit libs
- [x] #2 tools/ui-ci-check.sh checks version, lock hash and enforce-lockfile; exit codes 0/1/2
- [x] #3 tools/ui-ci-check_test.sh covers pass, lock mismatch, version mismatch
<!-- AC:END -->
