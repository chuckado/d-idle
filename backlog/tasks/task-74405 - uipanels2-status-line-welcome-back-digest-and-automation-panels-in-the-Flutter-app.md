---
id: TASK-74405
title: >-
  uipanels2: status line, welcome-back digest and automation panels in the
  Flutter app
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T22:42:00Z'
updated_date: '2026-12-15T21:27:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: medium
ordinal: 68747000
card: "uipanels2"
no_milestone: "UI follow-up of the adopted design principles"
branch: agent/uipanels2
lane: next
verified: U
evidence: "merged via queue #3211 (commit fdaf9a8, 2026-12-13); not verified live"
result: "Three read-only Live panels (status line with two-level Why, welcome-back digest, automation card) wired to existing routes; flutter analyze, format and test green on the lab Mac; not verified against a live bot or by screenshot"
owns:
  - "ui/lib/panels/whyline.dart"
  - "ui/lib/panels/away.dart"
  - "ui/lib/panels/unlocks.dart"
  - "ui/lib/state/scoped_loader.dart"
  - "ui/lib/state/why_model.dart"
  - "ui/lib/state/away_model.dart"
  - "ui/lib/state/unlocks_model.dart"
  - "ui/test/uipanels_test.dart"
  - "ui/lib/panels/live.dart"
  - "ui/lib/app.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Status line under the video: verdict in words, whyline sentence, two-level Why (/api/whyline, /api/explain)
- [x] #2 Welcome-back digest: 1 to 3 headlines, deaths first, collapsible timeline (/api/return)
- [x] #3 Automation card: locked rows show unlock condition and progress (/api/automation, /api/unlocks/next)
- [x] #4 Tests green on the lab Mac (flutter test, analyze, format)
<!-- AC:END -->
