---
id: TASK-74516
title: 'ui110e: Mac ffmpeg source pin, CI step text and pin check'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T02:34:00Z'
updated_date: '2026-12-15T22:38:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 68804000
card: "ui110e"
no_milestone: "ui 0.1.10 packaging side task"
branch: agent/ui110e
lane: next
verified: U
evidence: "merged via queue #3292 (commit 0801bdd, 2026-12-15); not verified live"
owns:
  - "release/macos/ffmpeg.manifest"
  - "tools/ffmpeg-pin-check.sh"
  - "tools/ffmpeg-pin-check_test.sh"
  - "docs/research/mac-ffmpeg-ci-step-2026-12-14.md"
exclusive: []
contracts: []
result: "Manifest now a FFmpeg 9.1 source pin (tarball sha256 re-verified, configure line, LGPL, source offer, CI expectations); CI YAML text in the doc for the owner; offline pin check plus test pass. Nothing built or run; first CI dry run is the proof. Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 manifest records the FFmpeg 9.1 source pin, configure line, licence, source offer and CI expectations
- [x] #2 CI step text for the owner to apply plus the UNVERIFIED list in the doc
- [x] #3 tools/ffmpeg-pin-check.sh and its test pass offline
<!-- AC:END -->
