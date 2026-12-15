---
id: TASK-74364
title: 'updharden: harden the updater symlink rule (review fixes M1 M2 L2 L3)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T05:06:00Z'
updated_date: '2026-12-15T21:24:00Z'
labels:
  - bot
  - bug
milestone: m-1
dependencies: []
priority: medium
ordinal: 68734000
card: "updharden"
branch: agent/updharden
lane: next
verified: U
evidence: "merged via queue #3165 (commit 2dea1e9, 2026-12-13); not verified live"
owns:
  - "internal/didleupdate/"
  - "cmd/didleapp/install.go"
  - "cmd/didlepack/ui.go"
  - ".github/workflows/didle-mac-bundle.yml"
exclusive: []
contracts: []
result: "Offline, not run on macOS (verified on Linux only). M1: didleupdate.CheckLink + Limits.LinkScope (DefaultLimits = bin/didle-ui.app) is the one link rule; extractor, packer checkUILink and install copyTree call it (existing generic-rule tests set LinkScope empty). M2: macOS-job go test step in didle-mac-bundle.yml. L2: total cap checked before createFile. L3: symlink() refuses off darwin (linkOS seam). L1 skipped (not small: tar may leave trailing bytes unread, needs a drain). L4 covered by M1."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 M1 one shared link rule (CheckLink) used by extractor, packer, install copy
- [x] #2 M2 macOS CI step runs the link tests
- [x] #3 L2 total cap checked before the file is created; L3 links refused off darwin in symlink()
<!-- AC:END -->
