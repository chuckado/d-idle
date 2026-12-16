---
id: TASK-74673
title: 'uivaultgold: vault_golden_test fails on the lab Mac (vault_tooltip_rare golden, 19% diff) on main'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-16T19:40:00Z'
labels:
  - bot
  - bug
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68902000
card: "uivaultgold"
branch: agent/uivaultgold
lane: next
verified: U
owns:
  - "ui/test/vault_golden_test.dart"
  - "ui/test/goldens/macos/vault_tooltip_rare.png"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found 2026-12-16 while regenerating uiresp2 goldens. Measured on pure origin/main 6a5a04ed1 (no uiresp changes) on the lab Mac with ui/tools/mac.sh sync then flutter test test/vault_golden_test.dart test/live_topics_test.dart: vault_golden_test 'keyboard cursor, tooltip after 400 ms, glow, plain fallback' FAILS at goldens/macos/vault_tooltip_rare.png, 19.27% (56120 px) diff; live_topics_test 'a vault change costs no request' PASSED there (its earlier red in a full-suite run was not reproduced: treat as flaky or an artifact of the run, retry before blaming). So the failure is pre-existing on main, not caused by uiresp2. It breaks the release ui-mac job. If the fix needs vault.dart, that is a hot file: this card runs alone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Cause of the Mac-only vault_golden_test failure found (renderer difference, stale golden, or a real Vault change); fix is the golden regenerated on the lab Mac or a Vault code change (HOT vault.dart: run alone, integrator lane-ui); ui-mac vault_golden_test green
<!-- AC:END -->
