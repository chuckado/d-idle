---
id: TASK-74576
title: 'uidocbuild: ui-linux-build.md lists build-essential'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T21:59:00Z'
updated_date: '2026-12-15T22:17:00Z'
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
evidence: "git diff origin/main -- docs/ui-linux-build.md (one list line); CI dry run 2 failed without build-essential and passed after the workflow apt fix 2706642c8 (coordinator report 2026-12-15)"
lane: next
verified: U
owns:
  - "docs/ui-linux-build.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the coordinator asked (2026-12-15): a minimal Debian 13 install without recommends has clang but no make or g++, so the documented package list was incomplete. Done when: the doc lists build-essential with the reason.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/ui-linux-build.md step 2 lists build-essential and says why clang alone is not enough on a minimal Debian
<!-- AC:END -->
