---
id: TASK-15500
title: 'macnotes: macOS signed and notarized wording in 0.1.5 notes, README, CHANGELOG'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T22:00:00Z'
updated_date: '2026-12-07T22:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ship
dependencies: []
priority: medium
ordinal: 735000
card: "macnotes"
no_milestone: "follows rel015"
branch: agent/macnotes0715
lane: next
verified: U
owns:
  - "docs/releases/0.1.5.md"
  - "README.md"
  - "CHANGELOG.md"
evidence: "workflow read: draft gets the notarized tar.gz from mac-sign (7 files); the dmg is only the artifact didle-mac-app"
result: "Mac wording corrected to Developer ID signed and notarized (CI dry run 2026-12-07), Apple silicon, macOS 15+, own Macs only; says the dmg is not on the release page yet. Not verified: a stranger's Mac, offline first start."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the notes still said ad hoc signed and not notarized. Done when: notes, README and CHANGELOG state the proven signing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Notes, README and CHANGELOG say Developer ID signed and notarized, with the real limits
- [x] #2 They say the dmg is not attached to the draft
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
