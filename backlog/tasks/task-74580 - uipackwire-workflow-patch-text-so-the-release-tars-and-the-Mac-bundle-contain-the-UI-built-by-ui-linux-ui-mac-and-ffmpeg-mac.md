---
id: TASK-74580
title: >-
  uipackwire: workflow patch text so the release tars and the Mac bundle contain
  the UI built by ui-linux, ui-mac and ffmpeg-mac
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T22:30:00Z'
updated_date: '2026-12-15T23:07:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: high
ordinal: 68840000
card: "uipackwire"
no_milestone: "0.1.10 with the UI in the downloads (owner decision 2026-12-14), plan cards 3 and 5"
branch: agent/uipackwire
lane: now
verified: U
evidence: "git apply --check of patch A and B on the real file; yaml.safe_load of patched scratch copies; bash -n of every run block (doc section 6); not run in CI"
result: "docs only, workflow NOT edited: docs/research/ui-pack-wire-workflow-patch-2026-12-15.md holds patch A (pack wiring behind DIDLE_UI_PACK, darwin UI and ffmpeg go through didlepack in the mac job, no macapp.sh change) and optional patch B (mac-sign never on a dry run); git apply --check, YAML parse and bash -n done, nothing run in CI (U)"
owns:
  - "docs/research/ui-pack-wire-workflow-patch-2026-12-15.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the ui-linux, ui-mac and ffmpeg-mac jobs of didle-release build the UI and ffmpeg and upload artifacts (didle-ui-linux, didle-ui-mac, didle-ffmpeg-mac) but nothing packs them: the build and mac jobs do not call didlepack --ui-dir or --ffmpeg (workflow comment ~line 753: 'a later card'). didlepack --ui-dir for linux and windows is merged (packlinux #3342); the Mac path exists (tools/macapp.sh). Owner applies the protected YAML. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/ui-pack-wire-workflow-patch-2026-12-15.md has the exact diff for .github/workflows/didle-release.yml: build job downloads the didle-ui-linux artifact and passes --ui-dir to didlepack for the Linux tar; the mac job downloads didle-ui-mac and didle-ffmpeg-mac and passes the app and --ffmpeg to tools/macapp.sh (read how it is invoked today); all behind a repository variable DIDLE_UI_PACK (default OFF, so a release without it is exactly what it is today); needs: edges so a failed non-blocking UI job does not break the release when DIDLE_UI_PACK is off, and fails loudly when it is on and an artifact is missing; the dry run with ref still never signs
- [x] #2 the doc lists the Verify steps that must pass for the tars to count (the existing Verify what was built step, ABI check for bin/didle-ui/**/*.so, macsign --audit), the owner steps, rollback, and is checked by git apply --check and a YAML parse of a scratch copy; no workflow file is edited
<!-- AC:END -->
