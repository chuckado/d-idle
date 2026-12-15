---
id: TASK-74460
title: 'uilinux2: build the Linux Flutter UI on the worker host'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T17:24:00Z'
updated_date: '2026-12-15T22:36:00Z'
labels:
  - docs
  - chore
milestone: m-19
dependencies: []
priority: medium
ordinal: 68763000
card: "uilinux2"
branch: agent/uilinux2
lane: next
verified: U
evidence: "merged via queue #3280 (commit 471fecc, 2026-12-15); not verified live"
owns:
  - "ui/linux"
  - "ui/pubspec.yaml"
  - "ui/pubspec.lock"
  - "docs/ui-linux-build.md"
exclusive: []
result: "Linux runner generated, media_kit_libs_linux 1.2.1 pinned, release bundle builds (24 MB, 42 s) and runs under guirun against the fixture viewer; all nine sections shot. Finding: volume_controller aborts the app without an ALSA mixer. libmpv loads; real H.264 playback not tested; not run against a live game."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 linux runner generated, release bundle builds
- [x] #2 run under guirun, screenshots saved
<!-- AC:END -->
