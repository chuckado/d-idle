---
id: TASK-74435
title: 'rcfinal: final RC video check (H.264 vs MJPEG, live)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-14T02:04:00Z'
labels:
  - docs
  - probe
  - lane-ui
dependencies: []
priority: medium
ordinal: 68755000
card: "rcfinal"
no_milestone: "RC final check"
branch: agent/rcfinal
lane: next
verify: live
verified: live
controls: TODO
owns:
  - "docs/probes/ui-rc-final-2026-12-14.md"
  - "docs/ui/window-final/"
exclusive:
  - "instance:i4"
contracts: []
result: "Final RC check, verified live on i4 with the real game picture: H.264 app CPU 15.0 % (18.7 % with the VideoToolbox helper), RSS <= 163 MB, 237 kB/s; MJPEG 34.6 % fails the 25 % gate. Not done: a truly focused run (a system dialog was frontmost), glass-to-glass latency, app-side fps. Retry works. dmg sha256 92cce465f3828c3b807aa7fdfa065d263330449c89dfdb1c7a97ed6791df5c10. See docs/probes/ui-rc-final-2026-12-14.md"
evidence: "docs/probes/ui-rc-final-2026-12-14.md:18-26 (V: ps cputime, nettop, RSS over 172 and 222 s): H.264 15.0 % app CPU (18.7 % with the helper) vs MJPEG 34.6 % against the 25 % gate. Measurement probe on i4, live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 dmg built and recorded
- [x] #2 H.264 and MJPEG runs measured against owner gates
- [x] #3 retry and cleanup done
<!-- AC:END -->
