---
id: TASK-2470
title: 'labwinleak: labwin.sh removes its /tmp tarballs on every exit path'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-06T12:00:00Z'
updated_date: '2026-12-06T12:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ops
dependencies: []
priority: medium
ordinal: 736000
card: "labwinleak"
no_milestone: "tooling fix"
branch: agent/labwinleak
lane: next
verified: U
owns:
  - "tools/labwin.sh"
evidence: "bash -n tools/labwin.sh ok; with ssh stubbed and scp failing on the tree tarball, the old script left a 48 MB labvenus-tree tgz in /tmp and the new one leaves none"
result: "labwin.sh lists every /tmp tarball it builds (tree, scenario, fetch, corpus) in TMPF and removes them in an EXIT trap (INT and TERM exit 130/143 through it), so a busy or unreachable lab no longer leaks tarballs. Verified offline with stubbed ssh/scp (old script leaked, new one does not). NOT verified against the real Windows lab."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a failed copy to the Windows lab left the tree tarball (tens of MB, up to ~270 MB) in /tmp. Done when: every exit path removes the files the invocation built.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 EXIT/INT/TERM trap removes all /tmp/labvenus-* files the invocation built
- [x] #2 stubbed-ssh test: old script leaks the tree tgz when scp fails, new one does not
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
