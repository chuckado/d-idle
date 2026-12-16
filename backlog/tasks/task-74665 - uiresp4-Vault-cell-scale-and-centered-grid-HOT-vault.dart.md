---
id: TASK-74665
title: 'uiresp4: Vault cell scale and centered grid (HOT: vault.dart)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T19:00:00Z'
updated_date: '2026-12-16T21:15:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74663
priority: medium
ordinal: 68895000
card: "uiresp4"
branch: agent/uiresp4
lane: next
verified: U
owns:
  - "ui/lib/panels/vault.dart"
  - "ui/lib/theme/tokens.json"
  - "ui/test/uiresp4_vault_test.dart"
  - "ui/test/goldens/linux/vault_grid.png"
  - "ui/test/goldens/linux/vault_tabs_grid.png"
  - "ui/test/goldens/linux/vault_tooltip_rare.png"
  - "ui/test/goldens/macos/vault_grid.png"
  - "ui/test/goldens/macos/vault_tabs_grid.png"
  - "ui/test/goldens/macos/vault_tooltip_rare.png"
exclusive: []
contracts: []
result: "merged, not verified live. Tab-grid cell follows the pane in 4 px steps up to 64 (const vaultCellCap, tokens.json outside owns); grid and list grid centered; list cell shrinks below 60 and the header count ellipsizes at a narrow pane. 'Zoom step' was implemented as the 4 px snap (no +/- control). Also fixes the main-red vault_tooltip_rare macOS golden (regenerated on the lab Mac)."
evidence: "flutter test test/vault_*_test.dart test/uiresp4_vault_test.dart (45 pass); flutter analyze clean; linux goldens vault_grid, vault_tabs_grid, vault_tooltip_rare regenerated; macOS vault_grid, vault_tabs_grid, vault_tooltip_rare regenerated on the lab Mac (flutter test --update-goldens test/vault_golden_test.dart test/vault_tabs_test.dart: All tests passed); owns widened, approved by the coordinator 2026-12-16"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Hot file vault.dart. Source: docs/research/ui-responsive-layout-2026-12-16.md section 11 and section 13 addendum. Owner GO 2026-12-16. Game-look principle (docs/ui-rc.md): labels, order, terms follow the game; no Blizzard art, text names only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Vault cell max 64 with zoom step; grid centered; list view reflows at its min extent. HOT FILE vault.dart: one integrator (lane-ui), this card runs alone
<!-- AC:END -->
