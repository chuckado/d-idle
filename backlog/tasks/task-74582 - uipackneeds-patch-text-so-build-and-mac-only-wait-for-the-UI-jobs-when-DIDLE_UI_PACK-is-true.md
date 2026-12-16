---
id: TASK-74582
title: >-
  uipackneeds: patch text so build and mac only wait for the UI jobs when
  DIDLE_UI_PACK is true
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T23:14:00Z'
updated_date: '2026-12-16T01:12:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: high
ordinal: 68841000
card: "uipackneeds"
no_milestone: "dry run 3 finding (run 49666763799)"
branch: agent/uipackneeds
lane: now
verified: U
result: "docs only: option (d), no needs edge, wait step in build and mac; patch checked with git apply --check, YAML parse, bash -n and a stub run; not run on GitHub"
evidence: "git apply --check OK on the real workflow; PyYAML parse of the patched copy OK; bash -n OK; stub-gh run: success rc0, cancelled rc1, in_progress rc1 at deadline"
owns:
  - "docs/research/ui-pack-needs-workflow-patch-2026-12-15.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: dry run 3 (DIDLE_UI_PACK unset) showed the build job started only after ui-mac and ffmpeg-mac were cancelled (17:46 to 18:01 EST, no hosted macOS runner), then passed in 3 minutes. Patch A added needs edges from build and mac to the UI jobs; with the pack off they must not wait. The owner applies the protected YAML. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/ui-pack-needs-workflow-patch-2026-12-15.md has the exact diff against the CURRENT .github/workflows/didle-release.yml (main) so that with DIDLE_UI_PACK unset or false the build and mac jobs do not depend on ui-linux, ui-mac or ffmpeg-mac at all (start immediately, as in dry run 2), and with it true they wait for them and fail loudly if an artifact is missing; the UI jobs themselves still run when DIDLE_UI_LINUX or DIDLE_UI_MAC is true (non-blocking, as today)
- [x] #2 the doc shows how it was checked: git apply --check on the real file, a YAML parse of the patched scratch copy, and a table of the cases (pack off with ui jobs running or cancelled, pack on with all artifacts, pack on with a missing artifact); with owner steps and rollback; no workflow file is edited
<!-- AC:END -->
