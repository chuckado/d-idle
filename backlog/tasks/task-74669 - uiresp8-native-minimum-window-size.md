---
id: TASK-74669
title: 'uiresp8: native minimum window size'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T19:01:00Z'
updated_date: '2026-12-16T21:16:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68899000
card: "uiresp8"
branch: agent/uiresp8
lane: next
verified: U
owns:
  - "ui/macos/Runner/MainFlutterWindow.swift"
  - "ui/linux/runner/my_application.cc"
exclusive: []
result: "Minimum 560 x 480 (U, opinion from the research note section 7) set natively: macOS contentMinSize (was 800 x 560, lowered; D2_SIZE test aid clamp follows) and Linux gtk_window_set_geometry_hints GDK_HINT_MIN_SIZE; no maximum, fullscreen/zoom untouched, default size 1280x720 stays. Merged, not verified live: compiled only, no window opened."
evidence: "ui/tools/mac.sh sync && ui/tools/mac.sh build: Built didle_ui.app (Release). g++ -std=c++14 -fsyntax-only on ui/linux/runner/my_application.cc against the SDK flutter_linux headers and gtk+-3.0: OK. No window run."
partial: true
partial_reason: "compiled only, no window run; uiresp9 matrix checks the minimum live"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Not a ui/lib change. Source: docs/research/ui-responsive-layout-2026-12-16.md section 11 and section 13 addendum. Owner GO 2026-12-16. Game-look principle (docs/ui-rc.md): labels, order, terms follow the game; no Blizzard art, text names only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Window cannot shrink below the minimum; no maximum. Read the macOS and Linux runner files first and narrow owns to the files actually edited. No dependency, may run any time
<!-- AC:END -->
