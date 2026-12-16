---
id: TASK-74668
title: 'uiresp7: density and text scale'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T19:01:00Z'
updated_date: '2026-12-16T21:16:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74663
priority: medium
ordinal: 68898000
card: "uiresp7"
branch: agent/uiresp7
lane: next
verified: U
owns:
  - "ui/assets/tokens.json"
  - "ui/lib/theme/tokens.dart"
  - "ui/lib/theme/density.dart"
  - "ui/lib/layout/responsive_scope.dart"
  - "ui/lib/panels/settings.dart"
  - "ui/test/uiresp7_density_test.dart"
  - "ui/lib/app.dart"
  - "ui/test/goldens/linux/live_unlocks_800.png"
  - "ui/test/goldens/linux/shell_narrow_1000.png"
  - "ui/test/goldens/macos/live_unlocks_800.png"
  - "ui/test/goldens/macos/shell_narrow_1000.png"
exclusive: []
contracts: []
partial: true
partial_reason: "no window run of the Settings Spacing row; density sets and the 1.0-1.5 text-scale clamp are opinion numbers (U, research s9); uiresp9 matrix"
result: "merged, not verified live: density by class (auto tight at compact/medium, comfortable above), Settings Spacing override stored in a local ui-prefs file, text scaler clamp 1.0-1.5 (opinion, research s9), 1.5x test at 700/1000/1300; the Shell is wrapped in ResponsiveScope in app.dart (lead, hot file); prefs file path from prefsFilePath(Platform.environment); Spacing row choices and 1.0-1.5 clamp are opinion (U)"
evidence: "flutter test test/uiresp7_density_test.dart settings_test shell_test a11y_test tripwire_source_test window_class_test tokens_test shell_golden_test contrast_test: all pass; flutter analyze clean; owns corrected, approved by the coordinator 2026-12-16; goldens live_unlocks_800 and shell_narrow_1000 regenerated on Linux and the lab Mac (spacing tightens at compact/medium; owns widened for them, approved by the coordinator 2026-12-16)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Read ui/lib/theme and the Settings panel first; fix owns to the real paths. Source: docs/research/ui-responsive-layout-2026-12-16.md section 11 and section 13 addendum. Owner GO 2026-12-16. Game-look principle (docs/ui-rc.md): labels, order, terms follow the game; no Blizzard art, text names only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Density by window class with a user override in Settings; text scaler clamp; a 1.5x text-scale test
<!-- AC:END -->
