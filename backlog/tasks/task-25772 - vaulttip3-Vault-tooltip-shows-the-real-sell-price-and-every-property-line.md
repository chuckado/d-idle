---
id: TASK-25772
title: 'vaulttip3: Vault tooltip shows the real sell price and every property line'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T00:07:00Z'
updated_date: '2026-12-10T00:29:00Z'
labels:
  - watch
  - bug
  - merged-not-verified
milestone: m-5
dependencies: []
priority: medium
ordinal: 25633000
card: "vaulttip3"
branch: agent/vaulttip
lane: next
ship: on
evidence: "UI only: sellquote on tooltip open; statdesc fallback counter"
verified: U
result: "offline only, not verified live: tooltip fetches the engine quote on open (debounced, cached per record) and falls back to 'Base price N gold (affixes add to it)'; StatLines words unknown properties instead of dropping them (counted, debug log); per-kind tests"
owns:
  - "cmd/d2bot/vaulttip.go"
  - "internal/data/statdesc.go"
  - "internal/data/statdesc_test.go"
  - "internal/watch/web/inventory-tip.js"
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault-logic.js"
  - "internal/watch/testdata"
  - "docs/vault.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Tooltip fetches the engine quote on open (debounced, cached) and shows Sells for N gold; fallback Base price N gold (affixes add to it)
- [x] #2 StatLines never drops a property silently: Unknown property fallback, counted and logged at debug
- [x] #3 Per-kind StatLines tests, +0 never shown
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
