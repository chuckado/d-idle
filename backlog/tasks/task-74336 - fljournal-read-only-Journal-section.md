---
id: TASK-74336
title: 'fljournal: read-only Journal section'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-12T19:56:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 68727000
card: "fljournal"
no_milestone: "owner decided Flutter 2026-12-10; native UI week one"
branch: agent/uijournal
lane: next
verified: U
owns:
  - "ui/lib/panels/journal.dart"
  - "ui/lib/state/journal_model.dart"
  - "ui/test/journal_test.dart"
  - "ui/test/fixtures/journal.json"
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
- [ ] #1 Journal section: nav entry, panel (newest first, kind, text, time; loading/empty/error), model on GET /api/journal
- [ ] #2 Widget tests fail on a stub; mac.sh check green; goldens regenerated on the Mac
<!-- AC:END -->
