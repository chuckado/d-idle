---
id: TASK-74668
title: 'uiresp7: density and text scale'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-16T19:01:00Z'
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
  - "ui/lib/theme/tokens.json"
  - "ui/lib/settings"
exclusive: []
contracts: []
partial: true
partial_reason: "The scope widget (ui/lib/layout/responsive_scope.dart) is not yet wrapped around the Shell: that is one line in hot file ui/lib/app.dart (ResponsiveScope(pref: DensityPref(path: prefsFilePath(Platform.environment)), child: Shell(...))), left to the lead."
result: "merged, not verified live: density by class (auto tight at compact/medium, comfortable above), Settings Spacing override stored in a local ui-prefs file, text scaler clamp 1.0-1.5 (opinion, research s9), 1.5x test at 700/1000/1300; not live until app.dart wraps the Shell"
evidence: "flutter test test/uiresp7_density_test.dart settings_test shell_test a11y_test tripwire_source_test window_class_test tokens_test shell_golden_test contrast_test: all pass; flutter analyze clean"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Read ui/lib/theme and the Settings panel first; fix owns to the real paths. Source: docs/research/ui-responsive-layout-2026-12-16.md section 11 and section 13 addendum. Owner GO 2026-12-16. Game-look principle (docs/ui-rc.md): labels, order, terms follow the game; no Blizzard art, text names only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Density by window class with a user override in Settings; text scaler clamp; a 1.5x text-scale test
<!-- AC:END -->
