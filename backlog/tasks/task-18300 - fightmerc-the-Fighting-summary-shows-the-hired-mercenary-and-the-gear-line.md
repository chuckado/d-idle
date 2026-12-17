---
id: TASK-18300
title: 'fightmerc: the Fighting summary shows the hired mercenary and the gear line'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T12:00:00Z'
labels:
  - watch
  - feature
  - unverified-live
  - lane-api
dependencies: []
priority: medium
ordinal: 15002200
card: "fightmerc"
no_milestone: "follows uifighting (TASK-17300)"
branch: agent/fightmerc
lane: next
wireframe: n/a
verified: U
owns:
  - "internal/watch/loadoutapi.go"
  - "internal/watch/loadoutsummary.go"
  - "internal/watch/loadoutsummary_test.go"
  - "tools/uishots/fixtures_loadout.go"
  - "tools/uishots/fightcheck.py"
  - "backlog/tasks/task-18300 - fightmerc-the-Fighting-summary-shows-the-hired-mercenary-and-the-gear-line.md"
evidence: "go test ./internal/watch (TestLoadoutSummary), tools/uishots/pagechecks.sh"
result: "The Fighting summary ends with a Mercenary line (name, type, level, alive or dead, or none hired) and a Gear line (weapon, armor, gear tier) from new optional LoadoutView.Merc and .Gear; a part the desk did not read says not read yet. The fixture desk fills them; the bot's real desk does not yet, so live shows not read yet until it is wired (the hero API has only merc alive/dead/none and no worn gear). Offline only, not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Fighting summary says nothing of the mercenary or the worn gear. Done when: two summary lines show read values or "not read yet", fightcheck covers both, height and asset gates pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Mercenary and Gear lines in the summary, unread parts say not read yet
- [x] #2 fightcheck and fixtures cover Sorceress (full) and Paladin (gear unread)
- [ ] #3 desk wiring to real merc and gear data (a follow-up card; live check)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
