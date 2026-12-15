---
id: TASK-25771
title: 'vaulttab: per-tab Identify all and Sell all, manual Tidy, earned auto Tidy'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T00:07:00Z'
updated_date: '2026-12-10T01:21:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
milestone: m-5
dependencies: []
priority: medium
ordinal: 25633000
card: "vaulttab"
branch: agent/vaulttab
lane: next
ship: on
evidence: vault ledger move lines (manual Tidy); town-visit tidy log line
verified: U
result: "Per-tab Identify all and Sell all (scope tab), manual Tidy (preview, one all-or-none move batch, idempotent) and the earned auto_vault_tidy row with its town-visit runner are in. Verified offline (planner, route, keeper and DOM tests); NOT verified live."
owns:
  - "internal/vault/tabs.go"
  - "internal/vaulttabs"
  - "internal/automation"
  - "internal/effcfg"
  - "internal/vaultkeep"
  - "internal/bulkid"
  - "internal/watch"
  - "cmd/d2bot/vaultkeep.go"
  - "cmd/d2bot/vaultpage.go"
  - "cmd/d2bot/vaulttidy.go"
  - "internal/env/tuning_loot.go"
  - "data/unlocks/automations.json"
  - "data/darklaunch/loot.vaultTidyAuto.json"
  - "release/features.json"
  - "docs/automation-unlocks.md"
  - "docs/knobs.md"
  - "tools/uishots"
  - "tools/provingground/scenarios/apppreset.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "docs/ui-design-system.md"
  - "docs/vault.md"
  - "data/vault/tabs.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Card C of docs/research/vault-actions-audit-2026-12-09.md; owner decisions 2026-12-09. Done when the four boxes are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Identify all and Sell all take scope tab (per-tab Orders)
- [x] #2 Manual Tidy: previewed Order, one planner shared with the record-time chain, idempotent, never sells or deletes
- [x] #3 auto_vault_tidy unlock row (locked by default) and its town-visit runner
- [x] #4 Tests and DOM goldens pass
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
