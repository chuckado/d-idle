---
id: TASK-26531
title: 'updrun: real 0.1.5 to 0.1.6 update drill record, drill script fixes'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-10T14:00:00Z'
labels:
  - ops
  - drill
  - merged-not-verified
  - lane-ops
dependencies: []
priority: medium
ordinal: 26101100
card: "updrun"
no_milestone: "follow-up of drills card"
branch: agent/updrun
lane: next
verified: offline
result: "The loopback drill cannot run against the real 0.1.5 bundle: it predates DIDLE_UPDATE_BASE and calls the real feed (V, mirror saw 0 requests). updatedrill.sh now refuses such a bundle (exit 2) and has --channel rc (0.1.6 is an rc manifest). Verified offline with the 0.1.5 code: 0.1.6 manifest signature, admit (rc only), asset hash and unpacked layout all pass. Swap, rollback and data survival with the real launcher are NOT run (U): need a published prerelease or a 0.1.6-based drill. Not run with the game."
controls: 'free: offline, no game, nothing published'
owns:
  - "docs/probes/update-drill-0.1.5-to-0.1.6-2026-12-10.md"
  - "tools/updatedrill.sh"
  - "docs/bundle-drills.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Run the new update drill against the real 0.1.5 and 0.1.6 draft assets on Linux and record it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 drill run against the real 0.1.5 bundle and 0.1.6 signed assets, outcome per assertion recorded
- [x] #2 script bugs found are fixed (rc channel, old bundle without the override)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
