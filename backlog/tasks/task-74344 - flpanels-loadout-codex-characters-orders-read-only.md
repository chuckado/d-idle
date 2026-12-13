---
id: TASK-74344
title: 'flpanels: loadout, codex, characters, orders (read-only)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T00:10:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 68731000
card: "flpanels"
no_milestone: "owner decided Flutter 2026-12-10; native UI week one"
branch: agent/uipanels
lane: next
verified: U
owns:
  - "ui/lib/state/read_model.dart"
  - "ui/lib/state/panel_models.dart"
  - "ui/lib/panels/section_bits.dart"
  - "ui/lib/panels/hero_section.dart"
  - "ui/lib/panels/characters.dart"
  - "ui/lib/panels/orders.dart"
  - "ui/test/panels_test.dart"
  - "ui/test/fixtures/loadout.json"
  - "ui/test/fixtures/codex.json"
  - "ui/test/fixtures/characters.json"
  - "ui/test/fixtures/commands.json"
  - "ui/lib/app.dart"
  - "ui/lib/panels/shell.dart"
  - "ui/test/shell_test.dart"
  - "ui/test/wire_support.dart"
  - "ui/test/goldens/macos/shell_*.png"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Hero (loadout+codex), Characters and Orders read-only sections with loading/empty/error states
- [ ] #2 Widget tests fail on a stub; mac.sh check green; goldens regenerated on the Mac
<!-- AC:END -->
