---
id: TASK-74482
title: 'uiwirecheck: the client''s recorded replies must fit the server''s shape goldens'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T19:46:00Z'
updated_date: '2026-12-15T22:38:00Z'
labels:
  - watch
  - chore
  - lane-ui
milestone: m-10
dependencies:
  - TASK-74481
priority: medium
ordinal: 68782000
card: "uiwirecheck"
branch: agent/uiwirecheck
lane: next
verified: U
evidence: "merged via queue #3293 (commit 336fc2d, 2026-12-15); not verified live"
owns:
  - "ui/tools/wirecheck.py"
  - "ui/tools/test_wirecheck.py"
  - "tools/ci/check.sh"
  - "ui/tools/wirecheck_known.txt"
exclusive: []
contracts: []
result: "wirecheck.py + test + check.sh hygiene hook; verified offline, not live. The goldens are a floor (idle-rig shapes) and the live fixtures are richer: 239 fixture paths are not pinned yet and are ratcheted in ui/tools/wirecheck_known.txt (new gaps fail, none edited in goldens or fixtures)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the wire contract has two halves that nothing compares: what the server promises (internal/watch/testdata/contract/*.shape) and what the client was built against (ui/test/fixtures/*_real.json). Step: a standard-library Python check (no Flutter needed, so it runs in hygiene on every lane): for each fixture with a golden, every JSON path of the fixture is in the golden; a fixture with no golden is listed as UNPINNED (WARN). Called from tools/ci/check.sh. Rollback: git revert of the merge commit; nothing else depends on it. Green checks: python3 -I ui/tools/test_wirecheck.py; python3 -I ui/tools/wirecheck.py; tools/ci/check.sh --hygiene-only. Done when: the boxes below hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 python3 -I ui/tools/wirecheck.py exits 0 on main and prints pinned and UNPINNED fixture counts
- [x] #2 A fixture path that the golden does not list makes it exit 1 and name fixture, path and golden (test)
- [x] #3 tools/ci/check.sh --hygiene-only runs it
<!-- AC:END -->
