---
id: TASK-58600
title: >-
  apiadd2: additive native-client API batch two (vault/quests/alerts topics, log
  cursor, engine block, choice words, API docs)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T13:00:00Z'
updated_date: '2026-12-15T20:57:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 52907000
card: "apiadd2"
no_milestone: "follows apiadd (TASK-55901)"
branch: agent/w-apiadd2
lane: next
verified: U
evidence: "merged via queue #2908 (commit 4c485bb, 2026-12-11); not verified live"
result: "Additive only, contract 1.2: SSE topics vault, quests, alerts (probes), /api/log seq and since, engine block on /api/characters and /api/config, item-choice words in /api/quests words, shape goldens, docs/watch-api.md (query, kinds, codes, formatting) with code-walk tests. A9 skipped (owner-visible). Offline only, not verified live. Red on origin/main at RUNTIME (the new tests compile there, run in a throwaway worktree): TestSSEAlertsTopic, TestSSEVaultTopic, TestSSEQuestsTopic (no change event named the alerts/vault/quests topic), TestLogRowsCarryASeqCursor (no seq on the log), TestQuestChoiceWordsMatchThePage (strip head empty, words.choices null), TestDocNeedsKinds, TestDocRefusalCodes, TestDocVaultQueryParams (no docs/watch-api.md), TestGoldenViews (config differs: contract 1.2) and TestCharactersGoldens list-switching (engine block). Green on base by design: shape goldens, engine-absent check."
owns:
  - "internal/watch"
  - "internal/charsel"
  - "docs/watch.md"
  - "docs/watch-api.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Batch two of docs/research/flutter-client-api-gaps-2026-12-10.md: cards A2, A6, A7, A8, A10, A11 and the open parts of A3 and A5.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SSE topics vault, quests and alerts are emitted
- [x] #2 item-choice words in /api/quests words, cross-checked with the page JS under node
- [x] #3 log cursor, engine block, shape goldens, docs/watch-api.md with code-walk tests
- [x] #4 old JSON unchanged (goldens only gained fields), hash-neutral
<!-- AC:END -->
