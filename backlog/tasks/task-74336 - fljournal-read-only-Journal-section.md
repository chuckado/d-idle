---
id: TASK-74336
title: 'fljournal: read-only Journal section'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T19:56:00Z'
updated_date: '2026-12-15T21:20:00Z'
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
evidence: "merged via queue #3133 (commit c46f968, 2026-12-12); not verified live"
result: "Read-only Journal section (nav entry, panel, model on GET /api/journal lines newest first, re-read on SSE topic glance because the bot has no journal topic); 5 widget tests (stub proof: unreversed order fails); mac.sh check green (174 tests); 5 shell goldens regenerated on the Mac. Progress sparkline NOT done (it edits the Live view and its goldens). Not run against the live bot."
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
- [x] #1 Journal section: nav entry, panel (newest first, kind, text, time; loading/empty/error), model on GET /api/journal
- [x] #2 Widget tests fail on a stub; mac.sh check green; goldens regenerated on the Mac
<!-- AC:END -->
