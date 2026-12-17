---
id: TASK-3520
title: 'crutchlabel: CRUTCH RULE names the Unverified, Verified and Earned run labels'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-06T12:00:00Z'
updated_date: '2026-12-06T12:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ops
dependencies: []
priority: medium
ordinal: 735000
card: "crutchlabel"
no_milestone: "follows runlabels"
branch: agent/crutchlabel
lane: next
verified: U
owns:
  - "AGENTS.md"
evidence: "tools/preflight-local.sh; owner approval 2026-12-06 in chat for this one sentence"
result: "One sentence appended to the CRUTCH RULE bullet of AGENTS.md pointing at docs/process/run-labels.md. Docs only, no allow-adr needed (AGENTS.md is not a guarded path in ownscheck)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the CRUTCH RULE must state the run labels. Done when: the approved sentence is in AGENTS.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The approved sentence is appended to the CRUTCH RULE bullet, no other change
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
