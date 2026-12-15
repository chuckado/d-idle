---
id: TASK-74515
title: 'ui110d: arm64 macOS ffmpeg pin options (LGPL, VideoToolbox)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T02:27:00Z'
updated_date: '2026-12-15T22:37:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 68803000
card: "ui110d"
no_milestone: "research for the 0.1.10 rc owner decision (ffmpeg pin)"
branch: agent/ui110d
result: "Research doc only, not verified live: no arm64 macOS prebuilt is LGPL-only (evermeet no arm64, osxexperts and martin-riedl GPL, Homebrew GPL); recommends a pinned 9.1 self-build with an unverified minimal configure line; no binary was built or hashed."
lane: next
verified: U
evidence: "merged via queue #3289 (commit 752ed01, 2026-12-15); not verified live"
owns:
  - "docs/research/mac-ffmpeg-pin-options-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc lists the realistic arm64 macOS ffmpeg sources with licence, hash, signing and pinning facts, tagged V/S/U
- [x] #2 Doc ends with a ranked recommendation and the manifest lines for the top choice
<!-- AC:END -->
