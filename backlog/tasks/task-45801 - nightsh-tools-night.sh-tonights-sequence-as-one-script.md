---
id: TASK-45801
title: 'nightsh: tools/night.sh, tonight''s night sequence as one script'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T23:11:00Z'
updated_date: '2026-12-15T20:47:00Z'
labels:
  - ops
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 45201000
card: "nightsh"
branch: agent/nightsh
lane: next
verified: U
evidence: "merged via queue #2783 (commit 67e116f, 2026-12-10); not verified live"
result: "tools/night.sh and tools/night_test.sh pass with fakes (load, late drain, missing macsoakfix refusals); runbook written. Not run against the real lab: U."
owns:
  - "tools/night.sh"
  - "tools/night_test.sh"
  - "docs/process/night-runbook-2026-12-10.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pin, soak, flip, drain, status subcommands with --dry; refusals tested in tools/night_test.sh
- [x] #2 runbook docs/process/night-runbook-2026-12-10.md
<!-- AC:END -->
