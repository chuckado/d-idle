---
id: TASK-44600
title: 'cutcmds: owner command list for the 0.1.7 stable cut'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T21:00:00Z'
updated_date: '2026-12-10T21:00:00Z'
labels:
  - research
  - docs
milestone: m-16
dependencies: []
priority: medium
ordinal: 744600
card: "cutcmds"
branch: agent/cutcmds
lane: next
verified: U
owns:
  - "docs/process/cut-0.1.7-commands-2026-12-10.md"
evidence: "docs only; commands were checked on the local branch release/0.1.7-prep (gate table, dry-run, config hash), nothing tagged or pushed."
result: "Exact owner command list for cutting 0.1.7 from the local release branch release/0.1.7-prep. Docs only, not run live."
controls: "no measurement: docs only"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner cuts 0.1.7 by hand; one doc lists every command in order with its expected output.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The doc lists the checks, the tag, the push, the dry run, the sign approval and the publish, in order
- [x] #2 It names which gates are MET, PENDING and what file closes each
<!-- AC:END -->
