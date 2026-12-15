---
id: TASK-74430
title: >-
  h264prod-sign: sign nested frameworks, ffmpeg hook, notarization checklist for
  the H.264 video app
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T01:25:00Z'
updated_date: '2026-12-15T22:31:00Z'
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
evidence: "merged via queue #3234 (commit 102d52f, 2026-12-14); not verified live"
result: "macsign.sh now signs every nested Mach-O and bundle of a 23-framework media_kit app deepest first with stable identifiers (--hardened, --audit added); ffmpeg hook, manifest and notarization checklist script written. Verified on the lab Mac with ad hoc signing only: no Developer ID, no notarization, Gatekeeper rejects ad hoc as expected; no entitlement beyond sandbox-off was shown necessary."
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
Why: the H.264 video app brings ~23 nested frameworks and an ffmpeg binary; the release signing had to cover them. Done when: nested signing, hardened-runtime test, entitlement decision, ffmpeg hook and notarization checklist are in and tested on the lab Mac (ad hoc).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 macsign.sh signs every nested Mach-O and bundle of a media_kit app inside-out and deterministically; hardened ad hoc verified on the lab Mac
- [x] #2 entitlements need decided and justified; ffmpeg hook and manifest; notarization checklist script; CI workflow text in docs/ui-build.md
<!-- AC:END -->
