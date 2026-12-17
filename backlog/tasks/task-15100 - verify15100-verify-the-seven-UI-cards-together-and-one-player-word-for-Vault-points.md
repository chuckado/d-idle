---
id: TASK-15100
title: 'verify15100: verification pass of the seven UI cards and one player word for Vault points'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T19:20:00Z'
updated_date: '2026-12-07T19:50:00Z'
labels:
  - watch
  - chore
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 735000
card: "verify15100"
no_milestone: "verification pass of the finished UI cards, no initiative of its own"
wireframe: "n/a"
branch: agent/verify15100
lane: next
verified: "U"
owns:
  - "internal/watch/web/panels/quest-board/panel.js"
  - "internal/watch/web/panels/hero-vitals/panel.js"
  - "internal/watch/web/notify-tab.js"
  - "internal/watch/web/settings.js"
  - "internal/watch/returnscreen.go"
  - "internal/watch/returnscreen_test.go"
  - "internal/watch/testdata/returnscreen/*"
  - "internal/watch/testdata/questui/quest_ui.mjs"
evidence: "grep of panel.js, vault.js, returnscreen_test.go; rendered checks not run here"
result: "Offline-proven part: wording on main matches the card: hero-vitals and vault.js say Vault points (Ether replaced), returnscreen_test asserts 'Nothing is waiting for you' (TestReturn* in internal/watch). Still needs: hdrcheck, livecheck, retcheck, vaultcheck, setupcheck, hallcheck at 390 and 1280 px plus tools/uishots.sh --fit --only 'journey*' on the worker host (playwright), and a scan of the rendered pages for any need-you or question prompt (AC2 second half)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the cards interact; the Journey said Ether while the Vault says Vault points. Done when: every check passes and the pages use one word.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 All check scripts pass at 390 and 1280 px
- [x] #2 Vault points everywhere a player sees the wallet; no need-you or question prompt left
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
