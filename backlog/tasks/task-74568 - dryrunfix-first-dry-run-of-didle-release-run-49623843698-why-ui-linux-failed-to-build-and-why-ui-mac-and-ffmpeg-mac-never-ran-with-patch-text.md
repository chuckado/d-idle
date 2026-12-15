---
id: TASK-74568
title: >-
  dryrunfix: first dry run of didle-release (run 49623843698): why ui-linux
  failed to build and why ui-mac and ffmpeg-mac never ran, with patch text
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T19:29:00Z'
updated_date: '2026-12-15T22:42:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: high
ordinal: 68834000
card: "dryrunfix"
no_milestone: "0.1.10 UI in the downloads; plan card 7"
branch: agent/dryrunfix
lane: now
verified: U
evidence: "merged via queue #3349 (commit 96c6902, 2026-12-15); not verified live"
result: "docs only, not changed in any workflow. ui-linux: debian:13 apt step with --no-install-recommends lacks make/gcc (CMake Unix Makefiles generator finds no make program and reports both compilers unset), reproduced in a debian:13 container; fix is build-essential on the apt line. ui-mac/ffmpeg-mac: macos-15 job never acquired a runner (hosted macOS arm64 capacity, annotation in job JSON), GitHub cancelled at 15 min; re-dispatch is likely enough. Not verified in a full flutter build."
owns:
  - "docs/research/dryrun-1-findings-2026-12-15.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the first dry run (workflow_dispatch tag=didle-v0.1.9 dry_run=true ref=main, started 2026-12-15 19:10Z, run 49623843698) passed ref and build, passed the whole ui test suite with strict goldens in ui-linux, then ui-linux failed at 'flutter build linux --release' with CMake: no build program for Unix Makefiles, CMAKE_C_COMPILER and CMAKE_CXX_COMPILER not set (clang, cmake, ninja-build were installed by the apt step), and ui-mac and ffmpeg-mac were queued 15 minutes and cancelled without any step. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/dryrun-1-findings-2026-12-15.md names, from the run logs (gh run view 49623843698 --log), which CMake project or plugin invoked the Unix Makefiles generator and why the compiler was not found in the debian:13 container, and gives the exact YAML patch text (apt packages or CC/CXX env, protected path: owner applies) plus how to verify it; each claim V (log line cited) or U
- [x] #2 the doc says why ui-mac and ffmpeg-mac were cancelled with zero steps after about 15 minutes (runner availability, label, plan or concurrency: read the run and job JSON and the workflow), what to change, and whether a re-dispatch alone is the fix; no workflow file is edited
<!-- AC:END -->
