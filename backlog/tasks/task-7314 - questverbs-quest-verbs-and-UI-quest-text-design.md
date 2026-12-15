---
id: TASK-7314
title: 'questverbs: quest talk verbs in the fork and quest text in the UI (design)'
status: Done
assignee:
  - pro-runner
created_date: '2026-12-07T14:40:00Z'
updated_date: '2026-12-07T14:40:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 734100
card: "questverbs"
no_milestone: "owner decisions 2026-12-07 (chat): NPC quest dialogue by a d2d verb, quest text in our UI"
branch: agent/questverbs
lane: next
verified: U
owns:
  - "docs/design/quest-verbs-and-ui-text-2026-12-07.md"
evidence: "fork tests/quest_verbs_d2d.py on headless d2d (worker host), classes Amazon and Sorceress: OK; input_verbs_d2d.py still OK"
result: "Design doc docs/design/quest-verbs-and-ui-text-2026-12-07.md (verb surface, game window, UI text source, migration, risks, cards Q1-Q8). Fork verb quest talk/status/hear/close/service/text built on private branch didle/quest-verbs (b5e2e924c, pushed to the private remote only), V run on headless d2d with two classes (Den given and rewarded, Charsi imbue, Cain topic). Not verified live on a lab instance; no bot adapter or UI yet (cards Q3-Q5). Build-specific: none (the verbs take NPC indices and string ids from the World)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decisions 2026-12-07: replace the click-based NPC quest dialogue (accept, hand-in, reward claim) with a d2d control verb, and move almost all quest text out of the game into our UI. Done when: the design doc names the verb surface with engine facts tagged, what the game window shows, the UI side and where its text comes from at run time, a migration plan with the click path as fallback, risks, and a card breakdown; and, if the engine side is small and safe, the verb exists on a private fork branch with a test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/design/quest-verbs-and-ui-text-2026-12-07.md: verb surface, game window, UI text source, migration, risks, card breakdown
- [x] #2 Fork verb on a private branch with a test, pushed to the private remote the same day, or the blockers listed
<!-- AC:END -->
