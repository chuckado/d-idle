---
id: TASK-74344
title: 'flpanels: loadout, codex, characters, orders (read-only)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T00:10:00Z'
updated_date: '2026-12-15T21:21:00Z'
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
evidence: "merged via queue #3147 (commit 7657c16, 2026-12-13); not verified live"
result: "Read-only Hero (Loadout + Codex), Characters and Orders sections on GET /api/loadout, /api/codex, /api/characters, /api/commands (re-read on glance/hero/orders); loading/empty/error states; 11 widget tests (stub proof: removing the rows and plan lines fails them); mac.sh check green; 5 shell goldens regenerated on the Mac; reply shapes confirmed against a real bot on an M4 Proving Ground run (curl of the four routes, fixtures *_real.json). Not rendered against the live bot in the app window. Skipped: pause (shown as a note in Orders from commands.paused, no own endpoint to read), orders raw list (/api/orders; commands is the superset)."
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
  - "ui/test/fixtures/*_real.json"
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
- [x] #1 Hero (loadout+codex), Characters and Orders read-only sections with loading/empty/error states
- [x] #2 Widget tests fail on a stub; mac.sh check green; goldens regenerated on the Mac
<!-- AC:END -->
