---
id: TASK-74649
title: 'uiskills: the Builds section shows the hero''s real skills from GET /api/skills'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T18:04:00Z'
updated_date: '2026-12-16T20:14:00Z'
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
result: "Builds shows the hero's three skill trees from GET /api/skills (name and points, 0-point skills dimmed, tabs below 720 px, 'Tree N' names because the wire carries no tab names); the plan list is labelled 'Plan:'; 404/503/empty give one line. Merged, not verified live (fixture only)."
evidence: "cd ui && flutter test test/builds_test.dart (10 passed); python3 -I ui/tools/wirecheck.py green. Fixtures skills.json and skills_empty.json are hand-written from skilltree.View (_card uiskills), not recorded. tools/uishots does not serve /api/skills (no match in tools/uishots, ui/tools): a viewer card is needed for screenshots."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: uibuilds (TASK-74630) derived its skill list from the plan road because it thought /api/hero/points lacks per-skill points. Source check (V, read in the repo 2026-12-16): GET /api/skills already serves the hero's class trees with per-skill verdicts (skillsapi.go, SkillsSource.View() skilltree.View, bound in cmd/d2bot/skillswire.go), so no new wire is needed: this is a UI card, no bot or api card. Builds on branch agent/uibuilds (merge it first).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Builds section shows the hero's class skill trees with points per skill, like the game's skill screen (three trees, skill name, points), read from GET /api/skills (internal/watch/skillsapi.go, docs/skilltrees.md); the plan-road skill list of uibuilds stays as the plan's target and is labelled as such
- [x] #2 Fixture reply under ui/test/fixtures (recorded from the Go struct skilltree.View, marked with the card id), widget test, wirecheck green; no extracted game art
<!-- AC:END -->
