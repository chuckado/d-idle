---
id: TASK-74649
title: 'uiskills: the Builds section shows the hero''s real skills from GET /api/skills'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T18:04:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74630
priority: medium
ordinal: 68882000
card: "uiskills"
branch: agent/uiskills
lane: next
verified: U
owns:
  - "ui/lib/panels/builds.dart"
  - "ui/lib/state/panel_models.dart"
  - "ui/test"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: uibuilds (TASK-74630) derived its skill list from the plan road because it thought /api/hero/points lacks per-skill points. Source check (V, read in the repo 2026-12-16): GET /api/skills already serves the hero's class trees with per-skill verdicts (skillsapi.go, SkillsSource.View() skilltree.View, bound in cmd/d2bot/skillswire.go), so no new wire is needed: this is a UI card, no bot or api card. Builds on branch agent/uibuilds (merge it first).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Builds section shows the hero's class skill trees with points per skill, like the game's skill screen (three trees, skill name, points), read from GET /api/skills (internal/watch/skillsapi.go, docs/skilltrees.md); the plan-road skill list of uibuilds stays as the plan's target and is labelled as such
- [ ] #2 Fixture reply under ui/test/fixtures (recorded from the Go struct skilltree.View, marked with the card id), widget test, wirecheck green; no extracted game art
<!-- AC:END -->
