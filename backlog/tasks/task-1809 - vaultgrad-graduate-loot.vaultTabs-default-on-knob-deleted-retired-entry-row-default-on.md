---
id: TASK-1809
title: >-
  vaultgrad: graduate loot.vaultTabs (default on, knob deleted, retired entry,
  row default-on)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T14:41:00Z'
updated_date: '2026-12-05T17:28:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-1805
  - TASK-1806
  - TASK-1808
priority: medium
ordinal: 760000
card: "vaultgrad"
no_milestone: "follows vaultstatus"
branch: agent/vaultgrad
lane: later
verified: U
owns:
  - "data/darklaunch/loot.vaultTabs.json"
  - "internal/env/retired_loot_vaultTabs.go"
  - "internal/env/tuning_loot.go"
  - "docs/knobs.md"
  - "cmd/d2bot/vaultkeep.go"
  - "cmd/d2bot/tabsenabled_test.go"
  - "tools/provingground/scenarios/vaulttabs.json"
  - "tools/provingground/scenarios/vaulttabs_nowhere.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "docs/probes/vault-tabs-graduation-result-2026-12-05.md"
exclusive: []
contracts: []
result: "loot.vaultTabs graduates: the tab model is the vault (cmd/d2bot tabsEnabled: on except in a measured run, as the knob was), the knob and its Tuning field are deleted, internal/env/retired_loot_vaultTabs.go keeps old tuning files loading, the row is default-on, docs/knobs.md regenerated (go run ./tools/knobdump -write), the vaulttabs rows drop the knob from trigger.knobs, goldens regenerated. Verified live on the Mac lab on the graduated build: vault.tabs-place, vault.tabs-nowhere and loot.filter-reveal GREEN 12 of 12 (Paladin and Sorceress, seeds 11 and 3), writes after start 0, vault check 0 findings. Tests: go test -p 1 of internal/vault, vaulttabs, loot, env, d2dctl, scenario, d2scenario, gclock, vaultkeep, watch, cmd/d2bot green; whole repo vet and short tests green on the worker host. Class and build: not specific (the vault is per hero), both classes ran the scenarios. Other rows of vaulttabs.json and their reasons: docs/probes/vault-tabs-graduation-result-2026-12-05.md."
evidence: "docs/probes/vault-tabs-graduation-result-2026-12-05.md"
verify: live
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: graduate_by 2026-12-10. Done when merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 steps of docs/probes/vault-tabs-graduation-2026-12-05.md section 6 done, tests green for two classes
<!-- AC:END -->
