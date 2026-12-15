---
id: TASK-74529
title: 'uiworkflow: ui-linux, ui-mac, ffmpeg-mac jobs in didle-release.yml'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T04:26:00Z'
updated_date: '2026-12-15T04:58:00Z'
labels:
  - ops
  - feature
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 68810000
card: "uiworkflow"
branch: agent/uiworkflow
lane: next
evidence: YAML parsed; existing release script tests pass
verified: U
owns:
  - ".github/workflows/didle-release.yml"
exclusive: []
contracts: []
result: "merged, not run in CI; YAML parsed and release script tests only. Needs repo variables DIDLE_UI_LINUX / DIDLE_UI_MAC = true."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui-linux job (debian:13, pinned SDK clone, ui-ci-check, flutter test with GOLDEN_STRICT, build, artifact) added, gated by DIDLE_UI_LINUX, continue-on-error
- [x] #2 ui-mac and ffmpeg-mac jobs added, gated by DIDLE_UI_MAC, continue-on-error; no existing job needs them
- [ ] #3 A real CI run of the three jobs is green (live check)
<!-- AC:END -->
