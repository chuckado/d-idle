---
id: TASK-44901
title: 'w-tidy1: Vault Tidy is a single press'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T22:42:00Z'
updated_date: '2026-12-15T20:53:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: medium
ordinal: 44201000
card: "w-tidy1"
no_milestone: "owner request 0.1.8"
branch: agent/w-tidy1
lane: next
verified: offline
evidence: "go vet ./internal/watch; go test -p 1 -count=1 -run 'TestVaultTidy' ./internal/watch: PASS (TestVaultTidyJS runs testdata/vault_tidy.mjs: one press, 'Tidied 3 items.', partial and empty-plan cases; TestVaultTidyRoute)"
owns:
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault.json"
  - "internal/watch/testdata/vault_tidy.mjs"
  - "internal/watch/vaultapi_tidy.go"
  - "docs/automation-unlocks.md"
result: "Verified offline on main 2026-12-17: vault.js Tidy asks POST /api/vault/tidy {} only for the vault version, then posts {ver, confirm:true} at once, no preview sheet; the toast says 'Tidied N items.'. Not verified on a live vault."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One press tidies, no preview or confirm sheet
- [x] #2 Result summary Tidied N items
<!-- AC:END -->
