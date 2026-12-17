---
id: TASK-71918
title: 'uiquests: read-only Quests section in the Flutter app'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T04:54:00Z'
updated_date: '2026-12-15T21:16:00Z'
labels:
  - bot
  - feature
  - lane-ui
dependencies: []
priority: medium
ordinal: 68718000
card: "uiquests"
no_milestone: "Flutter week-one follow-up"
branch: agent/uiquests
lane: next
verified: U
evidence: "merged via queue #3083 (commit 6a37e0a, 2026-12-12); not verified live"
result: "Quests section (read-only, GET /api/quests via the shared Session) on top of the merged uiwire app. mac.sh check 144 tests green, gates.sh PASS: cpu 0.20 pct focused and unfocused, RSS 142.8 MB on the lab Mac with fake data; not verified against a live bot; no screenshot."
owns:
  - "ui/lib/panels/quests.dart"
  - "ui/test/quests_test.dart"
  - "ui/lib/app.dart"
  - "ui/test/wire_support.dart"
  - "ui/test/shell_test.dart"
  - "ui/test/wire_test.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Replaces the Quests placeholder. Based on agent/uiwire. Fake data only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Quests section lists accepted quests with state, progress and hand-in hint from GET /api/quests
- [x] #2 Widget test passes; ui/tools/mac.sh check green
- [x] #3 Idle and unfocused CPU <= 10%, RSS <= 250 MB on the lab Mac (gates.sh)
<!-- AC:END -->
