---
id: TASK-74677
title: 'skillswirenames: cmd/d2bot/skillswire.go sets Tables.TabKeys and calls CheckTabs so the live /api/skills carries tab names'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T20:29:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-19
dependencies: []
priority: medium
ordinal: 68906000
card: "skillswirenames"
branch: agent/skillswirenames
lane: next
verified: U
owns:
  - "cmd/d2bot/skillswire.go"
  - "cmd/d2bot/skillswire_test.go"
exclusive: []
contracts: []
result: "merged, not verified live. skillsSource.tables() sets TabKeys; skillsAPIChecked runs CheckTabs once at construction and errors loudly (skillsAPI panics on it, callers have no error path)."
evidence: "go test -p 1 -run SkillsWire ./cmd/d2bot (Sorceress names present, Paladin page 1 withheld, unknown class errors)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lane-api finished skilltabapi (TASK-74659) in the api lane; the live handler cannot show names until the bot wiring sets TabKeys. cmd/d2bot/skillswire.go:32 builds skilltree.Tables without TabKeys. lane-ui uiskilltabs (TASK-74660) needs it to show names on a real bot. Consumer: uiskilltabs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 skillsSource.View sets skilltree.Tables.TabKeys = skilltree.TabKeysOf(db.Classes); skilltree.CheckTabs runs once at construction (skillsAPI(db, ref)) and its error is returned loudly, no silent fallback
- [x] #2 test on two classes: Sorceress tab names present, Paladin page 1 withheld; card result says merged, not verified live
<!-- AC:END -->
