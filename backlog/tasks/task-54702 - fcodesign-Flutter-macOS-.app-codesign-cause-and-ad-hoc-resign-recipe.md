---
id: TASK-54702
title: 'fcodesign: Flutter macOS .app codesign cause and ad-hoc resign recipe'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T04:05:00Z'
updated_date: '2026-12-15T20:51:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 52904000
card: "fcodesign"
result: "Cause (V): the app CodeResources cdhash for App.framework is stale because that framework was re-signed after the app seal; frameworks verify alone. Inside-out ad-hoc resign verifies strict+deep, and the tar round trip through the w-symlinks extractor still verifies. Run on the lab Mac, not live game; notarization section is U."
no_milestone: "spike result doc"
branch: agent/fcodesign
lane: next
verified: U
evidence: "merged via queue #2853 (commit c0c062d, 2026-12-11); not verified live"
owns:
  - "docs/research/flutter-codesign-recipe-2026-12-10.md"
  - "experiments/flutter-mac/resign-adhoc.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause of the nested-code failure found
- [x] #2 Inside-out resign recipe verifies strict+deep
- [x] #3 Tar round trip through the symlink extractor still verifies
<!-- AC:END -->
