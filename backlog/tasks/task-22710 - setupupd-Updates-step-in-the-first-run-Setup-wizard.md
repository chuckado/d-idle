---
id: TASK-22710
title: 'setupupd: Updates step in the first-run Setup wizard'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T19:00:00Z'
updated_date: '2026-12-15T20:39:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 18209000
card: "setupupd"
no_milestone: "update path 2026-12-08 design D3, user decision"
branch: agent/setupupd
lane: next
wireframe: n/a
verified: U
evidence: "merged via queue #2520 (commit b877a74, 2026-12-08); not verified live"
result: "Setup wizard has a sixth step 'Updates' before softcore/hardcore: plain words (GitHub sees address and version, off by default, checks once a day, skip keeps it off), an unchecked switch 'Check for updates when d.idle starts' (same server state as Settings: GET /api/update/settings, POST /api/update/setting) and a Check now button. Update client and defaults untouched. Node DOM-stub test, uishots fixtures and setupcheck extended. go test ./internal/watch and tools/uishots pass; pagechecks.sh passes (setupcheck both classes, 390 and 1280 px); not viewed by a person."
owns:
  - "internal/watch/web/characters.js"
  - "internal/watch/web/characters.json"
  - "internal/watch/charactersui_test.go"
  - "tools/uishots/setupcheck.py"
  - "tools/uishots/serve.go"
  - "tools/uishots/fixtures_update.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Decision D3 (user 2026-12-08): update_check is off by default with a visible Check now. updcards built the Settings section; this adds the first-run Setup step.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Setup has an Updates step: plain words about GitHub, off by default, unchecked switch, Check now; skipping leaves it off
- [x] #2 One source of truth with Settings (server setting), update client and defaults unchanged
- [x] #3 setupcheck and uishots fixtures extended; pagechecks.sh run on the worker host (passes)
<!-- AC:END -->
