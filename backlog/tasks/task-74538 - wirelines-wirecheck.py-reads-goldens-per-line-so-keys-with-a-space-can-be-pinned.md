---
id: TASK-74538
title: >-
  wirelines: wirecheck.py reads goldens per line so keys with a space can be
  pinned
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T05:08:00Z'
updated_date: '2026-12-15T22:39:00Z'
labels:
  - docs
  - chore
  - lane-ui
dependencies: []
priority: medium
ordinal: 68814000
card: "wirelines"
no_milestone: "coordinator request 2026-12-15 (loadout .sealed.not immune)"
branch: agent/wirelines
lane: next
verified: U
evidence: "merged via queue #3324 (commit 7afc2e5, 2026-12-15); not verified live"
result: "merged, offline only: goldens read one entry per line; 2 new tests; wirecheck counts unchanged (14 pinned, 239 known)"
owns:
  - "ui/tools/wirecheck.py"
  - "ui/tools/test_wirecheck.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: loadout golden path '.sealed.not immune:string' has a space and wirecheck.py splits goldens on whitespace; the last gap cannot be pinned. Done when: the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 wirecheck.py parses a golden line as path:type (split on the last colon, whole line, not whitespace), so a key containing a space is read as one path
- [x] #2 test_wirecheck.py covers a golden line with a space in the key; python3 -I ui/tools/wirecheck.py still exits 0
<!-- AC:END -->
