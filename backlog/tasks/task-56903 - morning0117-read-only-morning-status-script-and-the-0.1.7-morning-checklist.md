---
id: TASK-56903
title: 'morning0117: read-only morning status script and the 0.1.7 morning checklist'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T07:08:00Z'
updated_date: '2026-12-15T20:53:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 56401000
card: "morning0117"
branch: agent/morning
result: "tools/morning.sh (read-only status screen) with fakes test tools/morning_test.sh, and the ordered morning checklist; not verified against the finished night (U), status screen run live read-only at 02:05 EST."
lane: next
verified: U
evidence: "merged via queue #2880 (commit 365571c, 2026-12-11); not verified live"
owns:
  - "tools/morning.sh"
  - "tools/morning_test.sh"
  - "docs/process/morning-0.1.7-checklist-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/morning.sh prints the morning status read-only; test with fakes passes
- [x] #2 morning checklist doc written
<!-- AC:END -->
