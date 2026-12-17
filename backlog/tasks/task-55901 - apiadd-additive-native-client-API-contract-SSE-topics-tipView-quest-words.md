---
id: TASK-55901
title: >-
  apiadd: additive native-client API (contract, SSE topics, tipView, quest
  words)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T05:19:00Z'
updated_date: '2026-12-15T20:56:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 52906000
card: "apiadd"
no_milestone: "follows apigaps (TASK-55700)"
branch: agent/w-apiadd
lane: next
verified: U
evidence: "merged via queue #2899 (commit 45b0225, 2026-12-11); not verified live"
result: "Additive only: contract 1.1 in /api/config, SSE change topics, tipView on /api/vault/item, words on /api/quests. Not verified live."
owns:
  - "internal/watch"
  - "docs/watch.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 contract in /api/config
- [x] #2 topics on change events
- [x] #3 tipView and quest words, old JSON unchanged
<!-- AC:END -->
