---
id: TASK-25736
title: 'questnext: Journey says when the next quest unlocks'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-09T16:01:00Z'
updated_date: '2026-12-09T16:26:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 25616000
card: "questnext"
no_milestone: "small UI card from a user request"
branch: agent/questnext
lane: next
ship: on
evidence: "display only: GET /api/quests carries next when no offer exists"
verified: U
wireframe: n/a
result: "Not verified live. When no quest is on offer, GET /api/quests carries next and the Journey and strip say No quest available. Next: Den of Evil at level 3 (or: The Guardian, finish Khalims Will first / Radaments Lair needs Act 2 / All quests done for this difficulty). Release note: the Journey now says when the next quest unlocks."
owns:
  - "internal/questboard/nextunlock.go"
  - "internal/questboard/nextunlock_test.go"
  - "internal/questboard/desk.go"
  - "internal/watch/web/panels/quest-board"
  - "internal/watch/questnext_test.go"
  - "internal/watch/questsapi_test.go"
  - "internal/watch/testdata/quests"
  - "internal/watch/testdata/questui"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 View.next names the nearest locked quest (level, prerequisite, act, all done), pure over quest data and hero state
- [x] #2 The Journey and strip empty state reads No quest available plus the next unlock, unchanged by mode or pause
- [x] #3 Goldens for level, prerequisite, act and all-done cases, two classes
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
