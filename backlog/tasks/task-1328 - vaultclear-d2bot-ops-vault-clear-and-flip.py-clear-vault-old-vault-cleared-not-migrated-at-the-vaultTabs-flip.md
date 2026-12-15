---
id: TASK-1328
title: >-
  vaultclear: d2bot ops vault clear and flip.py --clear-vault (old vault
  cleared, not migrated, at the vaultTabs flip)
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-29T23:02:00Z'
updated_date: '2026-11-29T23:32:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-5
dependencies: []
priority: medium
parent_task_id: TASK-1333
ordinal: 624000
card: "vaultclear"
branch: agent/vaultclear
lane: next
ship: on
evidence: go test ./cmd/d2bot -run OpsVaultClear and python3 -I tools/flip/test_vault_reset.py (temp dirs, fake docker, no sandbox touched)
wireframe: n/a
owns:
  - "cmd/d2bot/opsvaultclear.go"
  - "cmd/d2bot/opsvaultclear_test.go"
  - "cmd/d2bot/opscmd.go"
  - "tools/flip/"
  - "docs/vault.md"
exclusive: []
contracts: []
result: "Verb and flip flag built and tested offline (temp dirs, fake docker); NOT run on any sandbox, NOT verified live. Build-specific: none (hero dir layout only)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

User decision 2026-11-29: when loot.vaultTabs is turned on for Questy and the canary the old vault is CLEARED, not migrated. Done when the verb and the flip flag exist with offline tests.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ops vault clear archives the vault dir to vault.cleared-<ts>, refuses while a bot holds it or without --confirm, is idempotent
- [x] #2 flip.py --clear-vault: backup, stop, ephemeral clear, start with the knob flipped, restore on failure; guarded against sandboxes already on tabs
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
