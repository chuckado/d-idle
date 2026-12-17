---
id: TASK-74461
title: 'vaultglow: vault tooltip glow hugs the card'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T18:03:00Z'
updated_date: '2026-12-15T22:36:00Z'
labels:
  - watch
  - bug
  - lane-ui
dependencies: []
priority: medium
ordinal: 68764000
card: "vaultglow"
no_milestone: "small UI bug fix"
branch: agent/vaultglow
lane: next
verified: U
evidence: "merged via queue #3279 (commit 6f5f2e3, 2026-12-15); not verified live"
owns:
  - "ui/lib/panels/vault.dart"
  - "ui/test/vault_tip_glow_test.dart"
exclusive: []
contracts: []
result: "Fixed: the tooltip glow Stack took the tight 270 px slot; VaultTipCard now shrink-wraps (Align widthFactor 1). Widget test passes; not verified visually or live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 glow box equals card size (widget test)
<!-- AC:END -->
