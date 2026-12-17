---
id: TASK-2460
title: 'tmpfix: Go temp dir on disk, not tmpfs /tmp'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-06T02:01:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 2421000
card: "tmpfix"
branch: agent/tmpfix
lane: next
evidence: "bash -n on the three scripts; tools/agentrun.sh X -- sh -c (echo GOTMPDIR) prints the disk dir; an already set GOTMPDIR is kept"
result: "agentrun.sh, preflight-local.sh and gowhole-early.sh set GOTMPDIR=$HOME/.cache/gotmp (mkdir -p) when unset, so Go build/test scratch leaves the tmpfs /tmp. Verified offline, not in a merge gate. The ops-side half (merge.sh, mergeq, janitor) is branch agent/tmpfix-ops in the ops repo."
verified: offline
owns:
  - "tools/agentrun.sh"
  - "tools/preflight-local.sh"
  - "tools/ci/gowhole-early.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Go build and test temp dir defaults to a disk GOTMPDIR in agentrun, preflight-local and gowhole-early
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
