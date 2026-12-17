---
id: TASK-74462
title: 'vaultdetail: vault click opens a read-only detail pane'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T18:22:00Z'
updated_date: '2026-12-15T22:36:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: medium
ordinal: 68765000
card: "vaultdetail"
no_milestone: "small UI feature"
branch: agent/vaultglow
lane: next
verified: U
evidence: "merged via queue #3279 (commit 6f5f2e3, 2026-12-15); not verified live"
owns:
  - "ui/lib/panels/vault.dart"
  - "ui/test/vault_detail_pane_test.dart"
exclusive: []
contracts: []
result: "Click on a vault item opens a read-only pane (reuses VaultTipCard; beside the grid at 720 px or wider, bottom overlay when narrow); selection tracked by item id. Widget tests and analyze pass; not verified visually or live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 click selects and shows the pane; second click, Esc, X close it
- [x] #2 selection survives a refresh (widget tests)
<!-- AC:END -->
