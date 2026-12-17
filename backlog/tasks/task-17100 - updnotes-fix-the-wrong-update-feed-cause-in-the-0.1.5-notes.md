---
id: TASK-17100
title: 'updnotes: fix the wrong update feed cause in the 0.1.5 notes'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-08T00:30:00Z'
updated_date: '2026-12-08T00:30:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ship
dependencies: []
priority: medium
ordinal: 735000
card: "updnotes"
no_milestone: "docs fix for the 0.1.5 release candidate"
branch: agent/updnotes17100
lane: next
verified: U
owns:
  - "docs/releases/0.1.5.md"
  - "CHANGELOG.md"
  - "README.md"
  - "release/release.json"
  - "docs/friend-feed.md"
  - "docs/probes/bundle-drill-0.1.5.md"
  - "tools/release/feed-publish.sh"
evidence: "go test ./release/... ok; release.json parses; git grep 'update feed' shows no standalone claim"
result: "The 0.1.5 notes, CHANGELOG, README and release.json no longer blame the retired feed (the standalone app never used it); they give the real reasons (rc pre-releases are ignored by default installs, the darwin asset is rejected by the 0.1.4 parser, no real update between two releases was ever run) and the by-hand install steps. Added the Characters page saves fix line. Banners of friend-feed.md and feed-publish.sh say the container update feed. Docs only; versions not bumped. Not run on a real machine."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the update-path design found the standalone app never used the retired feed. Done when: the wording is true everywhere.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Wrong cause removed from the 0.1.5 notes, CHANGELOG, README, release.json and banners
- [x] #2 release.json valid and go test ./release/... passes
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
