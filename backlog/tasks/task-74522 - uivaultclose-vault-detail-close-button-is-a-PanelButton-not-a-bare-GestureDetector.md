---
id: TASK-74522
title: 'uivaultclose: vault detail close button is a PanelButton, not a bare GestureDetector'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T02:52:00Z'
labels:
  - docs
  - bug
  - lane-ui
dependencies: []
priority: medium
ordinal: 68805000
card: "uivaultclose"
no_milestone: "found by uitest23, coordinator go 2026-12-14"
branch: agent/uivaultclose
lane: next
verified: U
owns:
  - "ui/lib/panels/vault.dart"
  - "ui/test/a11y_test.dart"
exclusive: []
contracts: []
evidence: "merge of agent/uivaultclose on origin/main (c2ea5ca5b); checks as stated in result"
result: "Close button is a PanelButton (same key, same onClose, semantic label Close details). a11y_test passes on the worker host (Linux). Not verified on Mac, not live. Vault tests otherwise pass except vault_golden_test (4) and rarity_cue_test tooltip, which fail identically before this change (no linux goldens)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: uitest23 found the pane close button at vault.dart:1122 is a bare GestureDetector, which fails the a11y gate. Hot file: one integrator, the lane lead. Done when: the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui/lib/panels/vault.dart close button of the detail pane (key vault-detail-close) is a PanelButton with the same onClose; Escape still closes
- [x] #2 flutter test ui/test/a11y_test.dart passes on Linux (a11y: no panel draws its own tap target)
<!-- AC:END -->
