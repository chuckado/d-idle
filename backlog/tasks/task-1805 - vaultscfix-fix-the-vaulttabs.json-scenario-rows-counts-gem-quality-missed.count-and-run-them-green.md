---
id: TASK-1805
title: >-
  vaultscfix: fix the vaulttabs.json scenario rows (counts, gem quality,
  missed.count) and run them green
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T14:36:00Z'
updated_date: '2026-12-05T17:08:00Z'
labels:
  - ops
  - probe
  - unverified-live
dependencies: []
priority: medium
ordinal: 757000
card: "vaultscfix"
no_milestone: "follows vaultstatus"
branch: agent/vaultscfix
lane: later
controls: "free: scenario data and runner fixes; the check is the Mac lab matrix on seeds 11 and 3 (docs/probes/vault-tabs-graduation-runs-2026-12-05.md), writes after start 0 and the vault check clean in each run"
exclusive: []
contracts: []
result: "vault.tabs-place and loot.filter-reveal are GREEN on the Mac lab, Paladin and Sorceress, seeds 11 and 3 (8 of 8; with vault.tabs-nowhere 12 of 12, twice: once with loot.vaultTabs set by the scenario and once on the graduated build), writes after start 0, no_writes and vault_check (d2bot ops vault check on the store after the run: 0 findings) asserted in each run. Fixed: the counts are floors (a field start records more than the three seeded drops), the ground gem gcb has quality 2, vault_missed reads an omitted `missed` section as zero (it was RED on every clean run), and the hero starts with a potion kit (without one it walked to town first and left the drops: 2 of 12 RED on the first matrix). New runner pieces: pre.vault_records.tab_fill (copies of one 1 by 1 item into every cell of Main and the plain tabs, so the grid is really full), trigger.api until/within_s (read a reveal when it happened, not at a wall clock a fast host never reaches), assertion vault_check. vault.tabs-move is GREEN 4 of 4 as well (its calls now name the footprint). The other rows of vaulttabs.json stay pending: their runs and reasons are in docs/probes/vault-tabs-graduation-result-2026-12-05.md. Build-specific: none; the tabs data is data/vault/tabs.json."
evidence: "docs/probes/vault-tabs-graduation-runs-2026-12-05.md"
verify: live
verified: U
owns:
  - "internal/scenario"
  - "cmd/d2scenario"
  - "tools/provingground/scenarios/vaulttabs.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "docs/probes/vault-tabs-graduation-runs-2026-12-05.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: loot.vaultTabs graduation (docs/probes/vault-tabs-graduation-2026-12-05.md). Done when vault.tabs-place and loot.filter-reveal are GREEN with writes after start 0.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 counts follow what a field start really records; vault.tabs-place gem gcb has a quality; missed.count rule fixed; pending removed; scenarios green on a vault-verbs d2d, two classes
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
