---
id: TASK-74413
title: 'uifixture2: fixture and replay POST verbs for the UI QA'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T23:39:00Z'
updated_date: '2026-12-15T22:30:00Z'
labels:
  - watch
  - chore
dependencies: []
priority: medium
ordinal: 68750000
card: "uifixture2"
no_milestone: "ui tooling follow-up of the 2026-12-13 Marionette QA"
branch: agent/uifixture2
lane: next
verified: U
evidence: "merged via queue #3223 (commit bc1212c, 2026-12-14); not verified live"
result: "Offline only, not verified live or in the app: uishots serve -scenario ok|refuse and replay.py --scenario answer the merc, order charter, repair, automation, quest and vault verbs statefully; go test -p 1 ./tools/uishots and python3 -I ui/tools/test_replay.py pass."
owns:
  - "tools/uishots/main.go"
  - "tools/uishots/serve.go"
  - "tools/uishots/fixtures_actions.go"
  - "tools/uishots/fixtures_actions_test.go"
  - "tools/uishots/fixtures_vault.go"
  - "tools/uishots/fixtures_vaulttabs.go"
  - "tools/uishots/fixtures_glance.go"
  - "tools/uishots/fixtures_chars.go"
  - "tools/uishots/fixtures_loadout.go"
  - "tools/uishots/fixtures_quests.go"
  - "ui/tools/replay.py"
  - "ui/tools/test_replay.py"
  - "docs/ui-test-howto.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 uishots serve answers merc, order charter, repair, automation, quest and vault verbs (go test -p 1 ./tools/uishots)
- [x] #2 replay.py answers the same verbs; python3 -I ui/tools/test_replay.py passes
- [x] #3 scenario ok and refuse documented in docs/ui-test-howto.md section Action fixtures
<!-- AC:END -->
