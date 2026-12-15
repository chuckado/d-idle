---
id: TASK-74325
title: 'flalerts: read-only Alerts section'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T16:33:00Z'
updated_date: '2026-12-15T21:19:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 68722000
card: "flalerts"
no_milestone: "owner decided Flutter 2026-12-10; native UI week one"
branch: agent/uialerts
lane: next
verified: U
evidence: "merged via queue #3118 (commit 4c3acf1, 2026-12-12); not verified live"
result: "Read-only Alerts section (nav entry, panel, model on GET /api/alerts re-read on SSE topic alerts); 6 widget tests (stub proof: emptied list fails); mac.sh check green (164 tests); 5 shell goldens regenerated for the new nav entry. Not run against the live bot."
owns:
  - "ui/lib/panels/alerts.dart"
  - "ui/lib/state/alerts_model.dart"
  - "ui/test/alerts_test.dart"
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
- [x] #1 Alerts section lists kind, severity, text, seq and time; newest first
- [x] #2 New alerts arrive through the SSE alerts topic; loading, empty and error states
- [x] #3 Widget tests incl. a stub-proof; mac.sh check green
<!-- AC:END -->
