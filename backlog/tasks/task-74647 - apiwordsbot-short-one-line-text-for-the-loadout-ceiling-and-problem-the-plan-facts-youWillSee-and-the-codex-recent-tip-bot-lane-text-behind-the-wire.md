---
id: TASK-74647
title: >-
  apiwordsbot: short one-line text for the loadout ceiling and problem, the plan
  facts youWillSee and the codex recent tip (bot-lane text behind the wire)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T18:02:00Z'
updated_date: '2026-12-16T19:16:00Z'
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
  - "internal/plandata/planfacts_test.go"
  - "internal/loadout/loadout.go"
  - "internal/loadout/words.go"
  - "internal/loadout/exec.go"
  - "internal/decide/firsts_act1.json"
  - "internal/watch/testdata/codex-sorceress.json"
  - "internal/watch/testdata/codex-paladin.json"
  - "internal/watch/testdata/proposals/sorceress-section.json"
  - "internal/watch/testdata/proposals/paladin-section.json"
  - "docs/probes/api-words-short-2026-12-16.md"
exclusive: []
contracts: []
result: "merged, not verified live"
evidence: "go test -p 1 ./internal/plandata ./internal/loadout ./internal/decide ./internal/watch green; contract goldens unmoved. codex.recent[].tip is fed by internal/decide/firsts_act1.json (decide.First.Tip into the codex view in internal/watch/codex.go), so owns is widened to it, to the loadout Problem texts in loadout.go/words.go/exec.go, and to four api-lane text goldens that quote the old wording (wording only); the before/after table is in docs/probes/api-words-short-2026-12-16.md Cross-lane exception approved by the coordinator 2026-12-16, generated goldens, wording only (four internal/watch/testdata wording goldens)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lane-api finished the api half of apiwordsshort (TASK-74640): loadout.summary[], hero.why.{now,change,next} and the glance reason. These three fields are bot-lane text, per tools/lanes/check.py; the ui card uiwords (TASK-74627) consumes the short forms. Old wording is still quoted in docs/whyline.md, docs/ui-design-system.md and docs/mockups: not edited by anyone yet.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 loadout problem/ceiling (internal/loadout/caps.go, tactics.json), hero.plan.facts.youWillSee[].text (internal/plandata/planfacts.go) and codex.recent[].tip have short one-line forms; text only, no shape change, the shape goldens in internal/watch/testdata/contract do not move
- [x] #2 tests and text goldens updated; the before/after table of each field is appended to docs/probes/api-words-short-2026-12-16.md if the api lane agrees, else in the card result; the card finds the file that feeds codex.recent[].tip and widens owns inside the bot lane
<!-- AC:END -->
