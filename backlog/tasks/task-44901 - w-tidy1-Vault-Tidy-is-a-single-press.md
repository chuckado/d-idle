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
verified: U
evidence: "merged via queue #2879 (commit 0809e10, 2026-12-11); not verified live"
owns:
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault.json"
  - "internal/watch/testdata/vault_tidy.mjs"
  - "internal/watch/vaultapi_tidy.go"
  - "docs/automation-unlocks.md"
result: "Owner decision 2026-12-10 (single press). vault.js openTidy asks POST /api/vault/tidy {} only for the vault version, then confirms at once (server all-or-none batch, stale check, idempotence and never-sell rules unchanged; no server or contract change; no cancel, it is an instant batch). Empty plan toasts Everything is already in place with no confirm. Toast: Tidied N items. User note: Tidy now runs on one press, nothing to confirm; nothing is sold or discarded. Test TestVaultTidyJS (testdata/vault_tidy.mjs): red on old code with message one press: plan then confirm with its version: [[/api/vault/tidy,{}]] (also no preview sheet, result, partial, stale, empty plan); green now. Fakes only (stub DOM, class-agnostic UI). Not verified live."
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
