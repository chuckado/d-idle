---
id: TASK-16100
title: 'qsave: d2d quest save reader finding (no gap, the live dump is the source)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T23:50:00Z'
updated_date: '2026-12-07T23:50:00Z'
labels:
  - docs
  - chore
  - merged-not-verified
dependencies: []
priority: low
ordinal: 735000
card: "qsave"
no_milestone: "follows savedirs"
branch: agent/qsave16100
lane: next
verified: U
owns:
  - "backlog/tasks/task-15800 - savedirs-the-d2d-backend-finds-hero-saves-in-every-folder-d2d-uses.md"
  - "internal/enginesave/"
  - "cmd/didlebundle/savedir.go"
  - "cmd/didlebundle/known_windows.go"
  - "cmd/didlebundle/known_other.go"
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/wizard.go"
  - "cmd/didlebundle/winfix2_test.go"
  - "cmd/d2bot/d2dsaveroots.go"
  - "cmd/d2bot/d2dsaveroots_test.go"
  - "cmd/d2bot/charwire.go"
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/d2dloadsave.go"
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/savedexp.go"
  - "cmd/d2bot/savedexp_test.go"
  - "cmd/d2bot/savesafewire.go"
  - "cmd/d2bot/supportwire.go"
  - "internal/watch/web/characters.js"
  - "internal/watch/charactersui_test.go"
  - "docs/probes/d2d-quest-save-reader-2026-12-07.md"
evidence: "code read of cmd/d2bot/task.go and internal/d2denv/quest.go; earned logs e5/e8/e9 show memory quest words, no save read line"
result: "Finding only: on d2d the quest reader lists the live dump source first, the Wine-path save is never needed and never read; no code change. Not verified live beyond the existing earned logs."
wireframe: n/a
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: savedirs (TASK-15800) left the d2d quest reader's Wine save path unfixed. Done when: finding documented.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 what depends on the save dir and what happens when the read fails is documented
- [x] #2 decision recorded: real gap or dead leg
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
