---
id: TASK-74523
title: 'goldens-linux: generate goldens/linux from the debian:13 CI image, then drop the golden skip'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T02:53:00Z'
labels:
  - docs
  - chore
  - lane-ui
dependencies: []
priority: medium
ordinal: 68806000
card: "goldenslinux"
no_milestone: "coordinator decision 2026-12-14 after uitest23"
branch: agent/goldenslinux
lane: next
verified: U
owns:
  - "ui/test/goldens/linux"
  - "ui/test/golden_guard.dart"
exclusive: []
contracts: []
partial: true
partial_reason: owner applies the protected workflow
result: "Verified in a debian:13 container on the worker host (Flutter 3.50.3 SDK copy, apt: clang cmake ninja-build pkg-config libgtk-3-dev libmpv-dev; flutter pub get --enforce-lockfile; no desktop): 21 goldens generated into ui/test/goldens/linux, committed; golden_guard.dart skip removed; GOLDEN_STRICT=1 flutter test passed twice from the committed tree (419 pass, 1 skipped, 0 fail both times), so the goldens are stable. Box 3 left open: owner adds the env line GOLDEN_STRICT=1 to the ui-linux job (protected workflow). Not verified: CI itself."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: uitest23 (TASK-74521, must merge first) skips goldens with no per-OS file as a bridge; Linux compares no pixels until goldens/linux exists. Done when: the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui/test/goldens/linux/ holds the goldens generated in the debian:13 CI image (not a lab desktop) and committed
- [x] #2 golden_guard.dart skip removed and flutter test passes with GOLDEN_STRICT=1 in that image
- [ ] #3 The ui-linux job text (card 5 of docs/research/ui-in-0.1.10-packaging-plan-2026-12-14.md) sets GOLDEN_STRICT=1 so a missing goldens/linux file is RED in CI; the owner applies the protected workflow
<!-- AC:END -->
