---
id: TASK-44302
title: 'macsoakfix2: initialise lastnote in macsoak.sh (run-E died under set -u)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-10T22:34:00Z'
updated_date: '2026-12-15T20:46:00Z'
labels:
  - ops
  - bug
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 42102000
result: "tools/macsoak.sh: lastnote initialised (the run-E crash, set -u); test added; offline only, not verified live"
card: "macsoakfix2"
branch: agent/macsoakfix
lane: next
verified: U
evidence: "merged via queue #2772 (commit a968b59, 2026-12-10); not verified live"
owns:
  - "tools/macsoak.sh"
  - "tools/macsoak_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 lastnote initialised; regression test runs the record-only note path under set -u
<!-- AC:END -->
