---
id: TASK-74647
title: 'apiwordsbot: short one-line text for the loadout ceiling and problem, the plan facts youWillSee and the codex recent tip (bot-lane text behind the wire)'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-16T18:02:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-19
dependencies: []
priority: medium
ordinal: 68882000
card: "apiwordsbot"
branch: agent/apiwordsbot
lane: next
verified: U
owns:
  - "internal/loadout/caps.go"
  - "internal/loadout/tactics.json"
  - "internal/plandata/planfacts.go"
exclusive: []
contracts: []
updated_date: '2026-12-16 18:47'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lane-api finished the api half of apiwordsshort (TASK-74640): loadout.summary[], hero.why.{now,change,next} and the glance reason. These three fields are bot-lane text, per tools/lanes/check.py; the ui card uiwords (TASK-74627) consumes the short forms. Old wording is still quoted in docs/whyline.md, docs/ui-design-system.md and docs/mockups: not edited by anyone yet.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 loadout problem/ceiling (internal/loadout/caps.go, tactics.json), hero.plan.facts.youWillSee[].text (internal/plandata/planfacts.go) and codex.recent[].tip have short one-line forms; text only, no shape change, the shape goldens in internal/watch/testdata/contract do not move
- [ ] #2 tests and text goldens updated; the before/after table of each field is appended to docs/probes/api-words-short-2026-12-16.md if the api lane agrees, else in the card result; the card finds the file that feeds codex.recent[].tip and widens owns inside the bot lane
<!-- AC:END -->
