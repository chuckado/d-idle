---
id: TASK-1806
title: >-
  vaultnowhere: add the vault.tabs-nowhere scenario (tabs seeded full, one drop:
  miss nowhere, the three ladder entries open)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T14:38:00Z'
updated_date: '2026-12-05T17:39:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies:
  - TASK-1805
priority: medium
ordinal: 758000
card: "vaultnowhere"
no_milestone: "follows vaultstatus"
branch: agent/vaultnowhere
lane: later
controls: "free: a new scenario row and its golden rows; the check is the Mac lab matrix on seeds 11 and 3 (docs/probes/vault-tabs-graduation-runs-2026-12-05.md), writes after start 0 and the vault check clean in each run"
exclusive: []
contracts: []
result: "vault.tabs-nowhere exists (tools/provingground/scenarios/vaulttabs_nowhere.json) and is GREEN on the Mac lab, Paladin and Sorceress, seeds 11 and 3 (4 of 4, twice: with the knob set by the row and on the graduated build), writes after start 0, vault_check 0 findings. Every cell of Main and the three plain tabs is filled by tab_fill (card vaultscfix), a field start with rare gloves (2 by 2) on the ground: at least one missed drop with reason nowhere, nothing recorded, the shop and the filter read locked at the start and open after the miss (read when it happened); vaultaffinity has no read route and shares the trigger (data/unlocks/ladder.json). Tier T3 row added to tiers.json; the golden rows are in setup-banked.tsv. Depends on TASK-1805 (tab_fill, until, vault_check). Verified live on the Mac lab; not on the worker host."
evidence: "docs/probes/vault-tabs-graduation-runs-2026-12-05.md"
verify: live
verified: U
owns:
  - "tools/provingground/scenarios/vaulttabs_nowhere.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "internal/scenario/vaulttabs_scen_test.go"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: enable criterion of loot.vaultTabs names it; it does not exist as an id. Done when green.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 scenario id vault.tabs-nowhere exists per design section 13 and is green on a vault-verbs d2d
<!-- AC:END -->
