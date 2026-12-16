---
id: TASK-74652
title: 'uireplaybuild: replay.py answers /api/hero/build and /api/respec like uishots'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-16T18:04:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74651
priority: low
ordinal: 68885000
card: "uireplaybuild"
branch: agent/uireplaybuild
lane: next
verified: U
owns:
  - "ui/tools/replay.py"
  - "ui/tools/test_replay.py"
  - "docs/ui-test-howto.md"
exclusive: []
contracts: []
updated_date: '2026-12-16 19:16'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: twin of uireplaychar (TASK-74638). Depends on uishotsbuild (api lane): add dependencies when it is on main. Copy the bot's wording from the Go fixture; tag any wording not copied as U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 replay.py mirrors the answers of card uishotsbuild for scenario ok and refuse; test in ui/tools/test_replay.py; howto section 8 lists the verbs; wirecheck green
<!-- AC:END -->
