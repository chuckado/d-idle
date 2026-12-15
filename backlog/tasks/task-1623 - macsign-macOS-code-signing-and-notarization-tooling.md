---
id: TASK-1623
title: 'macsign: macOS code signing and notarization tooling'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T16:08:00Z'
updated_date: '2026-12-04T16:33:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 734000
card: "macsign"
no_milestone: "follows macrelease line"
branch: agent/macsign
lane: next
verified: U
owns:
  - "tools/macsign.sh"
  - "tools/macsign_test.sh"
  - "release/macos/entitlements.plist"
  - "docs/research/macos-signing-2026-12-04.md"
  - ".github/workflows/didle-release.yml"
evidence: "tools/macsign_test.sh ok (offline); Mac: macsign.sh --adhoc-test on a copy of the 0.1.4 bundle, 7 Mach-O signed and verified, zip unpacks and verifies"
result: "tools/macsign.sh (sign inside-out, verify, zip, notarize, dmg+staple, tar for the updater), dry-run test, entitlements plist (none active), mac-sign CI job (off, DIDLE_MAC_SIGN), owner steps in docs/research/macos-signing-2026-12-04.md. Verified on the Mac with the ad hoc identity on a copy of the 0.1.4 bundle (sign, verify, zip). NOT verified: Developer ID signing, notarization, stapling, hardened-runtime start of d2d, the CI job (no certificate yet)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/macsign.sh with dry-run test and ad hoc mechanics test on the Mac
- [x] #2 CI job mac-sign (off) and owner steps documented
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
