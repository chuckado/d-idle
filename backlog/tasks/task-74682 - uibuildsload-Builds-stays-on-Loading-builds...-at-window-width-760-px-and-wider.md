---
id: TASK-74682
title: 'uibuildsload: Builds stays on ''Loading builds...'' at window width 760 px and wider'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-16T21:05:00Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found by uiresp9 (docs/ui-test-howto.md section 6): in the lab Mac matrix, Builds stays on 'Loading builds...' at widths 760 px and wider (repeatable, byte-identical, unchanged by a 6 s delay) and renders fine at 560 and 700. Possible real bug for every desktop user, not a screenshot artefact until proven otherwise. Steps: rebuild tools/uishots for darwin/arm64 from current main first; check the real fixture viewer and the replay server; read builds.dart and how the shell drives the Builds fetch at expanded class. Read-only on internal/watch. Mac captures only through ui/tools/mac.sh and ui/tools/shotmatrix.sh, own window only. Widen owns by asking the lead if a golden or other path is needed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Cause found and stated in the result: does it reproduce on current main with a freshly rebuilt fixture viewer AND with ui/tools/replay.py (rule out the stale-binary artefact first, as with the old 'Codex cut' gap); a fix with a widget test at width >= 760 (expanded layout path in builds.dart and the shell, changed by uibuilds, uiresp2, uiresp3, uiresp7), or the card says it does not reproduce and why the matrix saw it
<!-- AC:END -->
