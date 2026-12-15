---
id: TASK-32631
title: 'cfgscope: config consolidation scope and challenge review'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T17:26:00Z'
updated_date: '2026-12-15T20:44:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 31011000
card: "cfgscope"
branch: agent/cfgscope
result: "docs/research/config-scope-2026-12-10.md: verdict reshaped. Do not widen the config hash (covers 96 of 247 embedded data files and no Go; half the cited misses are Go only); add a separate shipped-closure digest (TASK-32632 shipdigest) and one tested precedence table (TASK-32633 cfgorder); gate-owner registry is an inventory, knob deletion deferred. Found: the app hash depends on the caller environment (D2BOT_RUN). Docs and cards only, nothing verified live, no behaviour change."
lane: now
verified: U
evidence: "merged via queue #2708 (commit 6632118, 2026-12-10); verified live"
owns:
  - "docs/research/config-scope-2026-12-10.md"
  - "backlog/tasks/task-32632 - shipdigest-shipped-closure-digest-beside-the-config-hash-report-only-0.1.8.md"
  - "backlog/tasks/task-32633 - cfgorder-one-knob-precedence-table-tested-across-all-layers-0.1.8.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner question 2026-12-10: is configuration too spread out and is consolidating worth it. Done when the scope doc exists with V/S/U tags and the two Proposed cards are in the branch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/config-scope-2026-12-10.md: assessment with counts, verdict per item, ordered card list, disagreements
- [x] #2 cards shipdigest and cfgorder created as Proposed
<!-- AC:END -->
