---
id: TASK-74491
title: >-
  areavault-knobs: vault knob list moves to internal/env/tuning_vault.go (no
  value changes)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T20:23:00Z'
updated_date: '2026-12-15T01:16:00Z'
labels:
  - bot
  - chore
  - lane-bot
  - merged-not-verified
milestone: m-10
dependencies:
  - TASK-74489
priority: medium
ordinal: 68791000
card: "areavault-knobs"
branch: agent/areavault-knobs
lane: next
verified: offline
result: "Done offline, nothing live; no behaviour change. The 15 loot.vault* knob registrations moved from lootKnobs() in internal/env/tuning_loot.go to vaultKnobs() in internal/env/tuning_vault.go; lootKnobs() puts them first as before. Keys, defaults, ranges and order unchanged: go run ./tools/knobdump is byte-identical before and after (sha1 f21ff42a...), go run ./cmd/effcfg --app prints hash d7bdc011c09b and --lab aa50190f7ee0 on main and on the branch, --app --check exits 0, go run ./cmd/d2scenario setup-golden prints setup golden ok. TestVaultKnobsLiveInTheirOwnFile passes and fails on the old layout (run against the old tuning_loot.go: 'tuning_loot.go registers loot.vaultKeep'). go vet ./internal/env clean; D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 ./internal/env ./tools/areas ok. Manifest lines added: the file is a bot knob file (lane draft) of area bot/vault. Build-specific: nothing; no knob value, class or skill is touched. Not verified live (nothing to verify live: the effective config is identical)."
evidence: "effcfg --app hash d7bdc011c09b before and after; --lab aa50190f7ee0 before and after; knobdump sha1 f21ff42ad511dca849c6eb1b140e6408402d6847 before and after; setup golden ok; go test ./internal/env ok"
owns:
  - "internal/env/tuning_vault.go"
  - "internal/env/tuning_vault_test.go"
  - "internal/env/tuning_loot.go"
  - "tools/areas/areas.tsv"
  - "docs/research/lane-drafts/lanes-draft.tsv"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: in the 30 days to 2026-12-14, internal/env/tuning_loot.go was the file outside the vault slice that vault branches touched most (15 of 109 branches), because the 15 loot.vault* knob registrations sit in the loot list. Step (mechanical, no behaviour change): the 15 registrations move to vaultKnobs() in internal/env/tuning_vault.go; lootKnobs() puts them first as before, so Knobs() order, docs/knobs.md and the effective config are unchanged. Keys stay loot.vault*, values stay fields of LootTuning. The new file is a bot knob file (lane manifest draft line added) of area bot/vault (areas.tsv line added). Build-specific: nothing. Green checks: go vet and D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 on the packages named; tools/preflight-local.sh. Rollback: git revert of the merge commit. Packages: ./internal/env ./tools/areas. Done when: the boxes hold on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestVaultKnobsLiveInTheirOwnFile (internal/env) passes; it fails on the old layout (tuning_loot.go registering loot.vault* knobs)
- [x] #2 go run ./cmd/effcfg --app prints hash d7bdc011c09b and --lab prints aa50190f7ee0, as on main before the move; go run ./cmd/effcfg --app --check exits 0
- [x] #3 go run ./tools/knobdump prints byte-identical output before and after (same knobs, same order)
- [x] #4 go run ./cmd/d2scenario setup-golden prints setup golden ok
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
