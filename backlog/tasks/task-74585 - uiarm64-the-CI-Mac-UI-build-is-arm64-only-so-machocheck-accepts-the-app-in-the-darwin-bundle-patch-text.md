---
id: TASK-74585
title: >-
  uiarm64: the CI Mac UI build is arm64 only so machocheck accepts the app in
  the darwin bundle (patch text)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T01:27:00Z'
updated_date: '2026-12-16T01:52:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: high
ordinal: 68843000
card: "uiarm64"
no_milestone: "dry run 8 finding (run 49690864514), 0.1.10 UI in the downloads"
branch: agent/uiarm64
lane: now
verified: U
result: "docs only: cause is Flutter 3.50.3 building universal unless flutter config --enable-macos-arm64-only is set (V, ui-mac log); patch text with arm64 assert step in the doc, git apply --check ok, nothing run on a Mac, not verified live"
evidence: "gh api jobs logs of run 49690864514 (ui-mac: Xcode 27 arm64-only message; mac: 23 universal findings); git apply --check of the doc diff on the real workflow; PyYAML parse of a scratch copy"
owns:
  - "docs/research/ui-mac-arm64-workflow-patch-2026-12-15.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: dry run 8 (DIDLE_UI_PACK true) assembled bin/didle-ui.app into the darwin bundle in job mac, then machocheck failed every binary of the app (didle_ui and all Frameworks, e.g. Mpv, Mbedtls, Xml2): 'universal binary (arm64 only expected)'. Flutter builds universal (arm64 + x86_64) by default; the bundle policy is arm64 only (the lab build was arm64 only). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/ui-mac-arm64-workflow-patch-2026-12-15.md explains from the dry run 8 log and the repo (ui/tools/mac.sh, docs/ui-build.md, release/machocheck, the ui-mac job, macapp.sh) why the CI build is universal while the lab build was arm64 only, and gives the smallest exact fix with reasons: build arm64 only (a flutter or xcodebuild setting such as the arm64-only architecture flags, verified against the Flutter version pinned in ui/.flutter-version and what the lab script does), else thin with lipo then ad hoc sign, else relax machocheck for the UI app (say why that is worse); the exact diff for the protected .github/workflows/didle-release.yml ui-mac job (or the tool file) checked with git apply --check on the real file and a YAML parse of a scratch copy
- [x] #2 the doc says how the result is checked (an arm64-only check on the built app in the ui-mac job, machocheck on the artifact), lists what else the mac job still has to pass after machocheck (macsign --audit etc, UNVERIFIED), owner steps and rollback; no workflow or tool file edited
<!-- AC:END -->
