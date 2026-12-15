---
id: TASK-1815
title: 'macbuild3: kit3 and notarize-app3.sh for the next notarized d.idle.app'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-05T16:01:00Z'
labels:
  - ops
  - probe
  - unverified-live
dependencies: []
priority: medium
ordinal: 1806000
card: "macbuild3"
no_milestone: "follows macsign line"
branch: agent/macbuild3
lane: next
verify: live
verified: live
controls: "unnotarized app only (the notary profile is not readable by agents); the second app's BUILD file was hand edited, so only the refresh rule was tested; no memory writes (writes after start: none)"
evidence: "docs/probes/mac-app-build3-2026-12-05.md: dry run DRY RUN OK on the Mac; drill: working copy installed, BUILD stamp copied, real d2d in game (19 kill lines), open called when the page answered 200, different BUILD refreshed with data kept"
result: "kit3 (didle from main, launcher, tools, release/macos) and notarize-app3.sh are on the Mac; the owner runs bash ~/macapp-work/notarize-app3.sh in their own Terminal. Verified on the Mac: build and Developer ID signing dry run, first-run install, BUILD refresh keeping data, openwait, d2d in game within 2 minutes. NOT verified: notarization, stapling, Gatekeeper acceptance."
owns:
  - "docs/probes/mac-app-build3-2026-12-05.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner needs one more notarize run with main's app features. Done when: kit3 and a script are on the Mac and checked locally.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 kit3 and notarize-app3.sh prepared on the Mac, dry run ok
- [x] #2 local drill of the signed app: install, BUILD refresh, openwait, in game
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
