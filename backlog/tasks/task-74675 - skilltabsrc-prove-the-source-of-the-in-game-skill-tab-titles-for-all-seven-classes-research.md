---
id: TASK-74675
title: 'skilltabsrc: prove the source of the in-game skill tab titles for all seven classes (research)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T20:02:00Z'
labels:
  - docs
  - research
  - lane-bot
milestone: m-19
dependencies: []
priority: low
ordinal: 68904000
card: "skilltabsrc"
branch: agent/skilltabsrc
lane: next
verified: U
owns:
  - "docs/probes/skilltabsrc-2026-12-16.md"
exclusive: []
contracts: []
result: "Titles are StrSklTree6..34 (V); Paladin page 1 = Combat (key 15) by elimination (V text, U selection rule); decomp needed only to prove the rule; not verified live"
evidence: "docs/probes/skilltabsrc-2026-12-16.md; read-only LoadInstall probe on the worker host; Game.exe grep 0 hits"
partial: true
partial_reason: "box 2 stays open: the page-to-key rule is U (decomp or screen check first)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: skilltabnames follow-up (suppression data row for Paladin page 1). Why: lane-bot read all 21 class pages: 20 of 21 StrSkillTab[page-1] texts match the first skill of the page; only Paladin page 1 reads Summoning Skills (StrSklTabItem6) where the game shows Combat Skills; likely source is the two-line StrSklTree6..34 strings but the key a page selects is unproven (U). Tables first; decomp is another lane and outside the coordinator queue.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc maps each class and page to the string the game shows for its skill tab title, from the string tables and charstats (tags V/U); Paladin page 1 reads Combat; says whether game.exe or d2d decomp is needed
- [ ] #2 if the mapping is proven, a follow-up card drops the Paladin suppression row of skilltabnames
<!-- AC:END -->
