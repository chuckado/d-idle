---
id: TASK-14700
title: 'uivault2: Vault page in plain words'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T20:00:00Z'
updated_date: '2026-12-07T20:00:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 735000
card: "uivault2"
wireframe: n/a
no_milestone: "UI audit 2026-12-07 build card 6 (finding 10, 11)"
branch: agent/uivault2
lane: next
verified: U
owns:
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault.css"
  - "internal/watch/web/vault.json"
  - "internal/watch/testdata/vault_logic.mjs"
  - "internal/watch/testdata/vault_ether.mjs"
  - "internal/watch/testdata/vault_reveal.mjs"
  - "internal/watch/testdata/vault_sell.mjs"
  - "internal/watch/assetbudget_test.go"
  - "docs/ui-design-system.md"
  - "tools/uishots/vaultcheck.py"
  - "tools/uishots/vaultwords_test.go"
evidence: "tools/uishots/vaultcheck.py on the fixture server (pop, empty, eth, eth-short, revealing at 390 and 1280 px): one header, no sideways scroll, no control under 44 px, no question text, no Ether; go test ./tools/uishots -run VaultPageWords | Verify batch 3 (api-verify-20261217c, 2026-12-16): offline-proven on main: tools/uishots TestVaultPageWords (no Ether word, no question text in the fixture states); vault.json has only Ethereal; go vet and go test -p 1 -count=1 ./internal/watch ./tools/uishots ok. Still needs: vaultcheck.py at 390 and 1280 px (chips wrap, no sideways scroll, 44 px, one header)."
result: "Vault page: wallet called Vault points everywhere (JSON text, server lines swept on the page), no question text, own title and a kept-items line instead of a second Vault heading, slot chips wrap, the dead Upgrade placeholder is hidden without a wallet, one Identify all reason line without the doubled name. NOT done: Hall table at 390 px (hall.go belongs to uiret2, card 4), a per-item verb menu rewrite (the menu already exists). Fixture pictures only, not live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: audit findings 10 and 11 (docs/research/ui-audit-2026-12-07.md): Ether jargon, questions, chips off the edge, no summary. Done when: the fixture check passes at 390 and 1280 px.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 No Ether word and no question text on the Vault page in the fixture states
- [ ] #2 Chips wrap, no sideways scroll, controls at least 44 px, one shared header at 390 and 1280 px
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
