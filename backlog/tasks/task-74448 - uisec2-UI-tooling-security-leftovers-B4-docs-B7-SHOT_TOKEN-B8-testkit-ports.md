---
id: TASK-74448
title: >-
  uisec2: UI tooling security leftovers (B4 docs, B7 SHOT_TOKEN, B8 testkit
  ports)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T04:20:00Z'
updated_date: '2026-12-15T22:34:00Z'
labels:
  - ops
  - chore
milestone: m-19
dependencies: []
priority: medium
ordinal: 68759000
card: "uisec2"
branch: agent/uisec2
lane: next
verified: U
evidence: "merged via queue #3252 (commit e0c92f1, 2026-12-14); not verified live"
owns:
  - "ui/tools/mac.sh"
  - "ui/tools/testkit.sh"
  - "ui/tools/testkit_proxy.py"
  - "ui/tools/test_testkit.py"
  - "docs/ui-test-howto.md"
  - "docs/ui-build.md"
exclusive: []
contracts: []
result: "B7 SHOT_TOKEN replaced by SHOT_TOKEN_FILE (old var refused); B8 proxy binds port 0, viewer retried, 0700 dir and 0600 token tested offline; B4 xattr advice dropped, residual documented. Offline only, no Mac run."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 B7: mac.sh shot takes SHOT_TOKEN_FILE, SHOT_TOKEN refused
- [x] #2 B8: testkit proxy binds port 0, viewer retried, perms tested
- [x] #3 B4: howto drops xattr, residual documented in ui-build.md
<!-- AC:END -->
