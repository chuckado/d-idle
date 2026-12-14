---
id: TASK-74430
title: 'h264prod-sign: sign nested frameworks, ffmpeg hook, notarization checklist for the H.264 video app'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T01:25:00Z'
labels:
  - ops
  - feature
milestone: m-19
dependencies: []
priority: medium
ordinal: 68753000
card: "h264prod-sign"
branch: agent/h264prod-sign
lane: next
verified: U
owns:
  - "tools/macsign.sh"
  - "tools/macapp.sh"
  - "tools/macsign_test.sh"
  - "tools/macapp_test.sh"
  - "tools/macnotarize.sh"
  - "tools/macnotarize_test.sh"
  - "release/macos/ffmpeg.manifest"
  - "docs/ui-build.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 macsign.sh signs every nested Mach-O and bundle of a media_kit app inside-out and deterministically; hardened ad hoc verified on the lab Mac
- [ ] #2 entitlements need decided and justified; ffmpeg hook and manifest; notarization checklist script; CI workflow text in docs/ui-build.md
<!-- AC:END -->
