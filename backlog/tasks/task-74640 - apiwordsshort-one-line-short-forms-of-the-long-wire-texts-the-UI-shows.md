---
id: TASK-74640
title: 'apiwordsshort: one-line short forms of the long wire texts the UI shows'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-16T17:12:00Z'
labels:
  - watch
  - feature
  - lane-api
milestone: m-19
dependencies: []
priority: medium
ordinal: 68872000
card: "apiwordsshort"
branch: agent/apiwordsshort
lane: next
verified: U
owns:
  - "docs/probes/api-words-short-2026-12-16.md"
exclusive: []
contracts: []
updated_date: '2026-12-16 18:04'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: uiwords (TASK-74627) found that much of the Hero and Live wordiness is the bot's own wire text. Owner: the UI is extremely wordy and should follow the game's own terms. Text content only, no new fields, no renamed fields; if a field is truly needed, add it (additive) and list it. The UI today shows only the first two sentences of loadout.summary[] and collapses the rest. Owner decision is not needed for shorter wording that keeps the facts; changes of meaning are.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Short one-line forms (text content only, no shape change; the shape goldens in internal/watch/testdata/contract do not move) exist for: loadout.summary[] (7 sentences), loadout problem/ceiling, hero.why.{now,change,next}, hero.plan.facts.youWillSee[].text, codex.recent[].tip, glance word and reason
- [ ] #2 The UI card that consumes them is named; the owns of this card are widened to the internal/watch files by the api lead when the card is taken
<!-- AC:END -->
