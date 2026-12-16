---
id: TASK-74670
title: 'uiresp9: screenshot matrix'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-16T19:01:00Z'
updated_date: '2026-12-16T21:27:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74663
  - TASK-74664
  - TASK-74665
priority: medium
ordinal: 68900000
card: "uiresp9"
branch: agent/uiresp9
lane: next
verified: U
owns:
  - "ui/tools"
  - "docs/ui-test-howto.md"
exclusive: []
contracts: []
partial: true
partial_reason: "Sizes 560x480 and 700x560 captured only with the unmerged uiresp8 change (merged main dd3758f82 in a throwaway copy); the minimum itself is live only once uiresp8 merges. Builds not judged at 760 px and wider (stays on Loading in the shot)."
result: "ui/tools/shotmatrix.sh written and run on the lab Mac for 9 sizes x Live, Hero, Vault, Builds (36 PNG, outside the repo); findings table and the 800 px height gap statement in docs/ui-test-howto.md section 6. Not part of the gates."
evidence: "bash -n ui/tools/shotmatrix.sh; UI_MAC_DIR=maclab/uiresp9m UI_FAKE_PORT=18963 ui/tools/shotmatrix.sh OUT 560x480 700x560 900x600 1000x640 1300x800 1600x900 1800x1000 1280x800 1000x800; mac.sh locked: console not locked"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Capture script plus doc. Source: docs/research/ui-responsive-layout-2026-12-16.md section 11 and section 13 addendum. Owner GO 2026-12-16. Game-look principle (docs/ui-rc.md): labels, order, terms follow the game; no Blizzard art, text names only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Six window sizes captured on the Mac mini through ui/tools/mac.sh only, committed list in docs/ui-test-howto.md section 6; closes the 800 px height untested gap. Own window only
<!-- AC:END -->
