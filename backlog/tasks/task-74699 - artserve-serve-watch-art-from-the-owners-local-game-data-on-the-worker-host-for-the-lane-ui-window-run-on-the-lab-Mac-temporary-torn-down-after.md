---
id: TASK-74699
title: 'artserve: serve /watch/art from the owner''s local game data on the worker host for the lane-ui window run on the lab Mac (temporary, torn down after)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T23:02:00Z'
labels:
  - docs
  - chore
  - lane-lab
milestone: m-19
dependencies: []
priority: high
ordinal: 68923000
card: "artserve"
branch: agent/artserve
lane: next
verified: U
owns:
  - "docs/probes/artserve-2026-12-17.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: uiarthero2 (TASK-74697), real-art window run. Owner rule 2026-12-16: art may be extracted from the game files and used, never shipped in the repo. This is the lab half of the lane-ui request; the Mac half is lane-ui's own window.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 lane-lab started a hidden art-serving process on the worker host (no game start needed unless the serving path requires an instance: say which), reachable from the lab Mac by base URL, with the token in a 0600 file on the Mac that is never printed; served keys panel-char, class-<code> for all seven classes, optionally classtab-<code>; art read at runtime from the owner's own files, nothing extracted into any repo
- [ ] #2 lane-ui reported its window verdict; lane-lab tore the process, tunnel and token file down; docs/probes/artserve-2026-12-17.md records how it ran (commands, teardown, no token, no image)
<!-- AC:END -->
