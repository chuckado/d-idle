---
id: TASK-1589
title: 'macengine: macOS M1 engine artifact from the fork'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T01:02:00Z'
updated_date: '2026-12-04T04:14:00Z'
labels:
  - docs
  - research
  - unverified-live
milestone: m-8
dependencies: []
priority: medium
ordinal: 726000
card: "macengine"
branch: agent/macengine
lane: next
owns:
  - "docs/research/macos-m1-engine-2026-12-03.md"
exclusive:
  - "fork-branch:didle/mac-artifact"
contracts: []
result: "Fork branch didle/mac-artifact (final commit 85da5254e, pushed to the private remote and the public didle/line-ci-mac) builds a macOS arm64 d2d folder (d2d plus SDL3, OpenAL, StormLib dylibs, no Qt) in CI run 47254441117: 704/704 tests, no-Homebrew start, minos 15.0 on macos-15, 6.8 MB tar.gz. Not run on a real Mac; not verified live (needs the user's Mac and game files, doc section 6)."
evidence: "CI run 47254441117 log, steps Test, Bundle and Run it without Homebrew"
verify: live
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: milestone M1 of docs/research/macos-bundle-2026-12-03.md needs an arm64 engine artifact the bundle can use. Done when: the fork builds it in CI from the pin line and the doc records what it needs and what still needs a Mac.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fork branch didle/mac-artifact builds an arm64 macOS d2d folder in CI and uploads it
- [x] #2 Runtime dependencies and size recorded from the CI log
- [x] #3 Doc lists what still needs a real Mac
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
