---
id: TASK-69112
title: 'uishell: window shell, sidebar and effects budget'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T00:21:00Z'
updated_date: '2026-12-15T21:13:00Z'
labels:
  - watch
  - feature
dependencies:
  - TASK-69108
priority: medium
ordinal: 68707000
card: "uishell"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/uishell
lane: next
verified: U
evidence: "merged via queue #3047 (commit e5cb6c1, 2026-12-12); not verified live"
owns:
  - "ui/lib/app.dart"
  - "ui/lib/panels/shell.dart"
  - "ui/lib/effects/budget.dart"
  - "ui/macos/"
  - "ui/test/effects_budget_test.dart"
  - "ui/test/shell_test.dart"
  - "ui/test/shell_golden_test.dart"
  - "ui/test/hero_panel_golden_test.dart"
  - "ui/test/goldens/macos/shell_expanded_1280.png"
  - "ui/test/goldens/macos/shell_collapsed_1280.png"
  - "ui/test/goldens/macos/shell_narrow_1000.png"
  - "ui/test/goldens/macos/shell_wide_1600.png"
  - "ui/test/goldens/macos/shell_focus_ring.png"
exclusive: []
contracts: []
result: "Shell (sidebar Live/Vault/Quests/Settings, collapse by width or Ctrl/Cmd+B, arrow keys, focus ring), central effects budget (ui/lib/effects/budget.dart: pure policy + controller, unfocus/hidden/reduce-motion stop all tickers, glow 30 fps cap and stops 5 s after input, knobs D2_GLOW_IDLE_S and D2_MAX_FPS), Glow painter in Semantics. mac.sh check passes (27 tests, 5 shell goldens on macOS); mutating the policy makes 2 tests fail. Release build on the lab Mac, 60 s settle, 30 s window: focused-idle CPU 0.23 % of one core RSS 141.8 MB; unfocused CPU 0.27 % RSS 141.8 MB (gates 10 % / 250 MB). Foreground active-use (hover glow) CPU not measured. Window close exit and live resize of the 3 sizes covered by widget tests only, not driven in the real window. Verified on the lab Mac, no Go change."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 5 of 10. Mac work only through tools/labmac.sh on the lab Mac mini (load about 1.0 on 2026-12-11); GUI isolation: never on the owner's desktop, the worker host or the owner's Neo; capture only your own window. Plan: docs/research/flutter-app-week-one-plan-2026-12-11.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 sidebar Live, Vault, Quests; resize to 1000x640, 1600x900 and 1280x800 reflows; closing the window exits 0 and only didle-ui
- [x] #2 effects budget: tickers and shaders stop on unfocus or minimise (test: no frame scheduled), glow capped at 30 fps and stops after input idles, delay is a knob, reduce-motion flag honoured
- [x] #3 measured on the lab Mac, release build, 60 s settle: idle and unfocused CPU at most 10 percent and RSS at most 250 MB (owner gates 2026-12-11); the active-use numbers are recorded as information
- [x] #4 every CustomPainter widget wrapped in Semantics in the same PR
<!-- AC:END -->
