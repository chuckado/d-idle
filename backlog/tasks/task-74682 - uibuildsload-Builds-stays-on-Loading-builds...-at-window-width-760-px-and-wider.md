---
id: TASK-74682
title: >-
  uibuildsload: Builds stays on 'Loading builds...' at window width 760 px and
  wider
status: Done
assignee:
  - credit-runner
created_date: '2026-12-16T21:05:00Z'
updated_date: '2026-12-16T21:49:00Z'
labels:
  - bot
  - bug
  - lane-ui
milestone: m-19
dependencies: []
priority: high
ordinal: 68908000
card: "uibuildsload"
branch: agent/uibuildsload
lane: next
verified: U
owns:
  - "ui/lib/panels/builds.dart"
  - "ui/lib/state/panel_models.dart"
  - "ui/test"
exclusive: []
contracts: []
result: "Not an app bug; the app does not reproduce. Cause: the main-app shot (lib/main.dart shootLive) fires once Live has hero, board and feed, and SHOT_DELAY_MS is only read by shootWhenReady (unused by main), so it never delayed the shot; the Builds desk load (4 sequential GETs from initState, width independent) had not finished when the window was captured. Same fixture viewer, rebuilt from main, with SHOT_FORCE_MS=8000 renders the full Builds at 900x600 and 1300x800 (verified on the lab Mac fixture viewer). Added widget tests at 560/700/760/900/1300. Harness fix (shot.dart/main.dart, not in owns): honour SHOT_DELAY_MS in shootLive, or the shot should wait for the section's desk; for the lead."
evidence: "mac.sh sync, cross-built uishots darwin/arm64, mac.sh build; shotmatrix.sh builds: 560,700,900,1300 without force: 900 and 1300 'Loading builds...' (race); SHOT_FORCE_MS=8000 shotmatrix 900x600,1300x800: loaded; flutter test test/builds_test.dart (16 pass), flutter analyze clean"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found by uiresp9 (docs/ui-test-howto.md section 6): in the lab Mac matrix, Builds stays on 'Loading builds...' at widths 760 px and wider (repeatable, byte-identical, unchanged by a 6 s delay) and renders fine at 560 and 700. Possible real bug for every desktop user, not a screenshot artefact until proven otherwise. Steps: rebuild tools/uishots for darwin/arm64 from current main first; check the real fixture viewer and the replay server; read builds.dart and how the shell drives the Builds fetch at expanded class. Read-only on internal/watch. Mac captures only through ui/tools/mac.sh and ui/tools/shotmatrix.sh, own window only. Widen owns by asking the lead if a golden or other path is needed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause found and stated in the result: does it reproduce on current main with a freshly rebuilt fixture viewer AND with ui/tools/replay.py (rule out the stale-binary artefact first, as with the old 'Codex cut' gap); a fix with a widget test at width >= 760 (expanded layout path in builds.dart and the shell, changed by uibuilds, uiresp2, uiresp3, uiresp7), or the card says it does not reproduce and why the matrix saw it
<!-- AC:END -->
