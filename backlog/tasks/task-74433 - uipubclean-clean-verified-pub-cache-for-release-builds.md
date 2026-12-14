---
id: TASK-74433
title: 'uipubclean: clean verified pub cache for release builds'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T01:44:00Z'
labels:
  - docs
  - feature
milestone: m-19
dependencies: []
priority: medium
ordinal: 68754000
card: "uipubclean"
branch: agent/uipubclean
lane: next
verified: U
owns:
  - "ui/tools/mac.sh"
  - "ui/tools/verify_pubcache.py"
  - "ui/tools/test_verify_pubcache.py"
  - "docs/ui-build.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 app and dmg build with a private PUB_CACHE verified against pubspec.lock; a tampered file fails the build
- [x] #2 SDK dirty/version refusal and manifest in dist
<!-- AC:END -->
