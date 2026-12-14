---
id: TASK-74491
title: 'areavault-knobs: vault knob list moves to internal/env/tuning_vault.go (no value changes)'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-14T20:23:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-10
dependencies:
  - TASK-74489
priority: medium
ordinal: 68791000
card: "areavault-knobs"
branch: agent/areavault-knobs
lane: next
verified: U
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
- [ ] #1 TestVaultKnobsLiveInTheirOwnFile (internal/env) passes; it fails on the old layout (tuning_loot.go registering loot.vault* knobs)
- [ ] #2 go run ./cmd/effcfg --app prints hash d7bdc011c09b and --lab prints aa50190f7ee0, as on main before the move; go run ./cmd/effcfg --app --check exits 0
- [ ] #3 go run ./tools/knobdump prints byte-identical output before and after (same knobs, same order)
- [ ] #4 go run ./cmd/d2scenario setup-golden prints setup golden ok
<!-- AC:END -->
