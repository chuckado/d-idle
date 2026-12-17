---
id: TASK-15400
title: 'rel015: prepare didle 0.1.5 pre-release (notes, README, version, bundle drill)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T21:00:00Z'
labels:
  - docs
  - chore
  - merged-not-verified
  - lane-ship
dependencies: []
priority: medium
ordinal: 760000
card: "rel015"
no_milestone: "release prep, no initiative"
branch: agent/rel015
lane: next
owns:
  - "release/release.json"
  - "docs/releases/0.1.5.md"
  - "docs/probes/bundle-drill-0.1.5.md"
  - "README.md"
  - "CHANGELOG.md"
  - "docs/self-update-didle.md"
exclusive: []
contracts: []
evidence: "docs/probes/bundle-drill-0.1.5.md"
result: "release.json 0.1.5 seq 6 rc (fork pin unchanged), notes docs/releases/0.1.5.md and a CHANGELOG section, README moved from 0.1.3 to 0.1.5, Linux bundle built locally with the workflow steps and drilled (docs/probes/bundle-drill-0.1.5.md: VERSION, selftest, ABI floor glibc 2.38, licences byte-equal). NOT done: Windows bundle, signed manifest, tag, GitHub draft; no new Verified numbers claimed."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: owner decision 2026-12-07, cut d.idle 0.1.5 as a pre-release. Done when: notes, README and release.json (0.1.5, seq 6, rc) are on main and the Linux bundle drill is written. Not tagged here; the coordinator pushes the tag.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release.json is 0.1.5 seq 6 rc
- [x] #2 docs/releases/0.1.5.md and the CHANGELOG section list what changed since 0.1.4 and honest known issues
- [x] #3 README points at 0.1.5 with no private hostnames
- [x] #4 bundle drill for 0.1.5 written
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
