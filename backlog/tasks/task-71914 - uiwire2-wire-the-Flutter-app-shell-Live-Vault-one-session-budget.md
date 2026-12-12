---
id: TASK-71914
title: 'uiwire2: wire the Flutter app (shell, Live, Vault, one session, budget)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T04:43:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 68717000
card: "uiwire2"
no_milestone: "Flutter week-one integration step"
branch: agent/uiwire
lane: next
verified: U
owns:
  - "ui/lib/app.dart"
  - "ui/lib/main.dart"
  - "ui/lib/data/session.dart"
  - "ui/lib/data/client.dart"
  - "ui/lib/data/sse.dart"
  - "ui/lib/data/token.dart"
  - "ui/lib/effects/budget.dart"
  - "ui/lib/effects/glow.dart"
  - "ui/lib/live/live_api.dart"
  - "ui/lib/panels/shell.dart"
  - "ui/lib/panels/vault.dart"
  - "ui/lib/state/live_model.dart"
  - "ui/test/wire_test.dart"
  - "ui/test/wire_support.dart"
  - "ui/test/shell_test.dart"
  - "ui/test/shell_golden_test.dart"
  - "ui/test/effects_budget_test.dart"
  - "ui/test/goldens/macos/shell_collapsed_1280.png"
  - "ui/test/goldens/macos/shell_expanded_1280.png"
  - "ui/test/goldens/macos/shell_focus_ring.png"
  - "ui/test/goldens/macos/shell_narrow_1000.png"
  - "ui/test/goldens/macos/shell_wide_1600.png"
  - "ui/tools/mac.sh"
  - "ui/tools/measure.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 main.dart builds the client from ClientEnv with a D2_API/D2_TOKEN fallback and a deprecation note
- [ ] #2 shell hosts Live, Vault, placeholder Quests/Settings from existing widgets
- [ ] #3 one client and one SSE session shared, 1.4 hello resumed/gap handled, disconnect banner
- [ ] #4 effects budget app-wide incl. vault glow
- [ ] #5 tests pass; mac.sh check green; idle/unfocused CPU and RSS measured
<!-- AC:END -->
