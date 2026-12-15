---
id: TASK-49801
title: 'buildstamp: BUILD stamp hashes every file and symlink'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T01:17:00Z'
updated_date: '2026-12-15T20:50:00Z'
labels:
  - ops
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 47002000
card: "buildstamp"
branch: agent/w-buildstamp
lane: next
verified: U
evidence: "merged via queue #2841 (commit 45745e8, 2026-12-11); not verified live"
result: "Tooling, not verified on a Mac. tools/buildstamp.sh hashes path+mode+sha256 or link target of every file and symlink of the bundle (BUILD excluded, C-locale sorted); format sha256:HEX unchanged. First launch of the new build sees a different stamp than a 0.1.6 copy and refreshes once (designed, install.go equal-version rule). Red-before: buildstamp_test.sh fails on the old tree (script absent; old formula gives the same stamp when only bin/ changes), macapp_test.sh fails on old macapp.sh (no buildstamp.sh step)."
owns:
  - "tools/buildstamp.sh"
  - "tools/buildstamp_test.sh"
  - "tools/macapp.sh"
  - "tools/macapp_test.sh"
  - "cmd/didleapp/install.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/buildstamp.sh hashes all files and symlinks (path, mode, content, link target) in sorted order
- [x] #2 buildstamp_test.sh covers repeat, bin-only change, symlink target, order independence
<!-- AC:END -->
