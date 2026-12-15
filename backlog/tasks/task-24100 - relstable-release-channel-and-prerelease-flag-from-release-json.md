---
id: TASK-24100
title: 'relstable: release channel and prerelease flag derived from release.json (stable from 0.1.6)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T19:00:00Z'
labels:
  - docs
  - chore
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 18210000
card: "relstable"
no_milestone: "update path 2026-12-08 design, user decisions"
branch: agent/relstable
lane: next
verified: U
result: "tools/didle-release-meta.sh derives version check, channel (stable|rc) and prerelease flag from release/release.json (rc default true, stable false, rc+false refused, --dry-run prints the gh release create line); the build and draft jobs use it; tools/didle-release-meta_test.sh (in tools/ci/scripts.sh) proves stable gives a non-prerelease draft, rc a prerelease, tag/version mismatch fails; docs/self-update-didle.md has the stable/rc rule. Offline only: the workflow has not run on GitHub. release.json 0.1.6 edit left to the coordinator."
owns:
  - ".github/workflows/didle-release.yml"
  - "tools/didle-release-meta.sh"
  - "tools/didle-release-meta_test.sh"
  - "tools/ci/scripts.sh"
  - "docs/self-update-didle.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: user decision D1 (2026-12-08), 0.1.6 and later are published as stable. Done when: the workflow takes channel and prerelease from release.json, a test covers it, the doc states the rule.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Workflow derives channel and prerelease from release.json through one script, tag guard unchanged, dry-run prints the create line
- [x] #2 Offline test: stable non-prerelease, rc prerelease, mismatch fails
- [x] #3 docs/self-update-didle.md states the stable/rc rule
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
