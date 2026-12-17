---
id: TASK-74790
title: 'herostatcards: Hero empty-boxes cards (bot, api, ui)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T03:27:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68940000
card: "herostatcards"
no_milestone: "board bookkeeping sweep"
branch: agent/herostatcards
lane: next
verified: U
owns:
  - "backlog/tasks"
result: "cards only: herostatbot 74754, herostatapi 74755, herostatui 74756; merged, nothing to verify live"
evidence: "python3 -I tools/backlog/check.py clean; tools/preflight-local.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: bookkeeping card so the card-only board branch passes cardstate. Done when: merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the batch is merged
<!-- AC:END -->
