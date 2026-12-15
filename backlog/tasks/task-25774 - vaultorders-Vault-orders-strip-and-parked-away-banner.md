---
id: TASK-25774
title: 'vaultorders: Vault orders strip and parked/away banner'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T00:22:00Z'
updated_date: '2026-12-10T01:29:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
milestone: m-5
dependencies: []
priority: medium
ordinal: 25634000
card: "vaultorders"
branch: agent/vaultorders
lane: now
ship: on
evidence: DOM goldens vault_orders; page and order list only, no change to what orders do
verified: U
result: "One Your orders strip on the Vault page for gold reveal, sale, keep, scroll identify, old sell and equip orders with state, wait reason, age and Cancel only while it can cancel; parked / away banner from GET /api/playcap and the hero state; clock sentence (every vault POST, the Sell quote included, still resets the play-time clock: owner decision 2026-12-09). Keeper.Run is skipped while parked (code read: playCapStep returns before vaultKeepStep), banner says so. Offline tests only (keeper lifecycle on two classes, DOM harness vault_orders); not verified live."
wireframe: n/a
owns:
  - "internal/vaultkeep"
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault-logic.js"
  - "internal/watch/web/vault.json"
  - "internal/watch/web/vault.css"
  - "internal/watch/vaultorders.go"
  - "internal/watch/vaultapi.go"
  - "internal/watch/vaultorders_ui_test.go"
  - "internal/watch/testdata"
  - "cmd/d2bot/vaultkeep.go"
  - "docs/vault.md"
  - "internal/watch/assetbudget_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One Your orders strip lists every order kind with state, wait reason, age and Cancel only while it can cancel
- [x] #2 Parked / away banner and the clock sentence on the page
- [x] #3 Keeper.Run while parked traced and the banner says it truthfully
- [x] #4 DOM goldens: parked, away, running, failed, done, cancelled; lifecycle unit tests on two classes
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
