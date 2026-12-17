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
evidence: "go vet ./internal/watch; go test -p 1 -count=1 -run TestLoadoutSummary ./internal/watch: PASS; tools/uishots/fightcheck.py not run (needs a browser)"
result: "Offline-proven part (2026-12-17): loadoutsummary.go mercLine and gearLine append a Mercenary and a Gear line, an unread part says 'not read yet'; TestLoadoutSummary covers Sorceress (not read yet) and Paladin (merc plus gear) and a Necromancer none-hired case; fixtures_loadout.go fills Sorceress merc and gear and leaves the Paladin gear unread, and fightcheck.py asserts both lines (read, not run here). Still needs: run tools/uishots/pagechecks.sh (fightcheck.py, rendered page at 390 and 1280 px) on the worker host, and AC3 (real desk wiring, follow-up card, live line 'Mercenary: ...' on a real hero)."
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
