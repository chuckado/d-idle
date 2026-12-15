---
id: TASK-2160
title: 'macbuild5: kit5 and notarize-app5.sh with the GUI drill built in'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-05T20:00:00Z'
labels:
  - ops
  - probe
  - unverified-live
dependencies: []
priority: medium
ordinal: 2160000
card: "macbuild5"
no_milestone: "follows macbuild3"
branch: agent/macbuild5
lane: next
verify: live
verified: live
controls: "unnotarized app only (the notary profile is not readable by agents); throwaway hero created by d2d in a scratch support folder; no memory writes (writes after start: none)"
evidence: "docs/probes/mac-app-build5-2026-12-05.md: drill DRILL5 RESULT: 0 fail on the Mac in the GUI session; DRYRUN of the script DRY RUN OK"
result: "kit5 and notarize-app5.sh are on the Mac; the owner runs bash ~/macapp-work/notarize-app5.sh in their own Terminal. kit5 was rebuilt from plain main (8ca7f71d3, trayquit and macnotify included). The script runs the GUI drill (signed, not notarized app through open -n) before notarizing and stops when an item fails. Verified on the Mac: 0 drill failures (start, tray icon, Start and Stop rows, page 200, Quit d.idle, one icon, permission line in didle.log). NOT verified: notarization, a prompt answered (the screen was locked), the filled vault tab bar and the live Paladin 18 readout (a fresh hero shows neither)."
owns:
  - "docs/probes/mac-app-build5-2026-12-05.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner needs one more notarize run with the newest app features and a drill that runs every time. Done when: kit5, notarize-app5.sh and the drill are on the Mac and the drill passes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 kit5 and notarize-app5.sh prepared on the Mac, dry run ok
- [x] #2 GUI drill of the signed app through open -n, built into the script
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
