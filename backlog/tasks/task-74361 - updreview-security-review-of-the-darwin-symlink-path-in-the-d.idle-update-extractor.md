---
id: TASK-74361
title: >-
  updreview: security review of the darwin symlink path in the d.idle update
  extractor
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T04:59:00Z'
updated_date: '2026-12-15T21:23:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: high
ordinal: 68734000
card: "updreview"
no_milestone: "one-off security review"
branch: agent/updreview
lane: next
verified: U
evidence: "merged via queue #3164 (commit 825f35d, 2026-12-13); not verified live"
owns:
  - "docs/research/updater-symlink-review-2026-12-13.md"
exclusive: []
contracts: []
result: "Review doc only, no code changed. Verdict SAFE TO SHIP the Flutter .app through the darwin extractor: the archive hash is checked against the signed manifest before extraction; no escape or write-through found. Recommended: M1 scope extractor links to bin/didle-ui.app like the packer, M2 run the darwin tests in CI; four low items. Extractor tests pass on Linux on the worker host; darwin tests not re-run. Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Is it safe to ship the Flutter .app bundle (framework symlinks) through internal/didleupdate on darwin? Done when the doc gives a verdict with file:line fixes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Review doc with attack sketches, V/U tags and a ship verdict
- [x] #2 Existing extractor link tests pass on the worker host
<!-- AC:END -->
