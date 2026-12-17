---
id: TASK-74712
title: 'boardlanes: every open card carries one lane label'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T02:26:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68932000
card: "boardlanes"
no_milestone: "board bookkeeping sweep"
branch: agent/board-lanelabels
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "252 open cards labelled (bot 148, ship 23, ops 22, lab 35, api 15, ui 9); 127 multi-code-lane and 326 no-code-lane cards left unlabelled; merged, nothing to verify live"
evidence: "python3 -I tools/lanes/check.py loader sweep script over backlog/tasks; python3 -I tools/backlog/check.py clean; tools/preflight-local.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: every open card with one code lane carries its lane label. Done when: swept.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 open cards with a single code lane carry one lane-* label
<!-- AC:END -->
