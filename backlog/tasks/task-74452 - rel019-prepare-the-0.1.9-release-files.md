---
id: TASK-74452
title: 'rel019: prepare the 0.1.9 release files'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T14:18:00Z'
updated_date: '2026-12-15T22:34:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 68761000
card: "rel019"
no_milestone: "release prep"
branch: agent/rel019
lane: next
verified: U
evidence: "merged via queue #3259 (commit 2ee2aa8, 2026-12-14); not verified live"
owns:
  - "release/release.json"
  - "release/gates.json"
  - "tools/night-precheck.sh"
  - "tools/night-precheck_test.sh"
  - "docs/releases/0.1.9.md"
  - "docs/probes/waiver-G1-0.1.9-2026-12-14.md"
exclusive: []
contracts: []
result: "Release files for 0.1.9 prepared (rc, seq 10, hash pin 8d39e0c57491, G1 waived by owner 2026-12-14); offline only, not verified live, not queued, tagged or published."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release.json, gates.json and the night-precheck hash pin follow main's effective config hash
- [x] #2 docs/releases/0.1.9.md and the G1 waiver say plainly the earned gate was not met and the owner waived it
<!-- AC:END -->
