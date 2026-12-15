---
id: TASK-74576
title: 'uidocbuild: ui-linux-build.md lists build-essential'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T21:59:00Z'
labels:
  - docs
  - chore
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68838000
card: "uidocbuild"
branch: agent/uidocbuild
result: "docs/ui-linux-build.md step 2 now lists build-essential and says why (minimal Debian 13 with --no-install-recommends has clang but no make/gcc/g++). Doc-only, not verified live here; the CI fix is 2706642c8."
lane: next
verified: U
owns:
  - "docs/ui-linux-build.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/ui-linux-build.md step 2 lists build-essential and says why clang alone is not enough on a minimal Debian
<!-- AC:END -->
