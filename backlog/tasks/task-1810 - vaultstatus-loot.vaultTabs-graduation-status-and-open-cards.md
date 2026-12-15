---
id: TASK-1810
title: 'vaultstatus: loot.vaultTabs graduation status and open cards'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T14:42:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 761000
card: "vaultstatus"
no_milestone: "follows vaultstatus line"
branch: agent/vaultstatus
lane: next
verified: U
evidence: "docs/probes/vaultflip-2026-11-29.md (clean 2 h windows), docs/probes/darklaunch-ready-town-quests-vault-2026-12-03.md (scenarios RED), code read of tuning_loot.go at didle-v0.1.4"
result: "Status doc: 0.1.4 still has the item-count vault (loot.vaultTabs default 0, tabs dark; both sandboxes run it, clean 2 h windows). Graduation NOT ready: vault.tabs-place and the loot.* tab rows are RED on scenario data faults, vault.tabs-nowhere does not exist, and the image d2d line blocks seeding (item full #-1). Four To Do cards written (vaultscfix, vaultnowhere, vaultverbs, vaultgrad). No scenario was run (no lab tool for it here)."
controls: "none (docs only)"
owns:
  - "docs/probes/vault-tabs-graduation-2026-12-05.md"
  - "backlog/tasks/task-1805 - vaultscfix-fix-the-vaulttabs.json-scenario-rows-counts-gem-quality-missed.count-and-run-them-green.md"
  - "backlog/tasks/task-1806 - vaultnowhere-add-the-vault.tabs-nowhere-scenario-tabs-seeded-full-one-drop-miss-nowhere-the-three-ladder-entries-open.md"
  - "backlog/tasks/task-1808 - vaultverbs-item-full-answers-a-1-unit-on-the-rebase-20261130-d2d-line-vault-scenarios-blocked-at-seeding.md"
  - "backlog/tasks/task-1809 - vaultgrad-graduate-loot.vaultTabs-default-on-knob-deleted-retired-entry-row-default-on.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Done when the doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 status doc written
<!-- AC:END -->
