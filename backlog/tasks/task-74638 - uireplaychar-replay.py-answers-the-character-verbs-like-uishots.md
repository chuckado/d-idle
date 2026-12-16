---
id: TASK-74638
title: 'uireplaychar: replay.py answers the character verbs like uishots'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T17:03:00Z'
updated_date: '2026-12-16T18:47:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74636
priority: medium
ordinal: 68870000
card: "uireplaychar"
branch: agent/uireplaychar
lane: next
verified: U
result: "replay.py answers the character verbs (rules, plans, create, switch, delete, restore; ok stateful, refuse 409 measured_run) like the Go fixture. Merged, not verified live (no app run against it)."
evidence: "python3 -I -m unittest discover -s ui/tools -p test_replay.py (12 ok); python3 -I ui/tools/wirecheck.py (0 UNPINNED, 0 bad paths)"
owns:
  - "ui/tools/replay.py"
  - "ui/tools/test_replay.py"
  - "docs/ui-test-howto.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Characters section (card uicharsui, TASK-74626) needs fixtures that answer the verbs; the Go side is TASK-74636 (api lane, uishotschar): add dependencies: TASK-74636 when that card is on main. Mirror its answers; do not invent wording: copy the bot's refusal words from internal/watch/charactersapi.go and tag any wording not copied as U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui/tools/replay.py answers GET /api/characters/rules, GET /api/plans?class=, POST /api/characters, /switch, /delete, /restore under scenario ok and refuse like the Go fixture of TASK-74636, test in ui/tools/test_replay.py
- [x] #2 docs/ui-test-howto.md section 8 lists the character verbs
- [x] #3 python3 -I ui/tools/wirecheck.py stays green
<!-- AC:END -->
