---
id: TASK-74639
title: 'uimercwords: shorten the mercenary lines on the Hero panel'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T17:11:00Z'
updated_date: '2026-12-16T18:03:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68871000
card: "uimercwords"
branch: agent/uimercwords
lane: next
verified: U
result: "merged, not verified live: merc line is name, Lv, Life with a [dead] marker, cost on the Revive button, refusals and reasons behind a Why toggle; name/level/life/life_max are optional wire fields the bot does not send yet (api card needed). Hero goldens unchanged (golden has no merc bar), so no Mac run."
evidence: "flutter test test/merc_bar_test.dart test/hero_scroll_test.dart test/hero_panel_golden_test.dart green on Linux"
owns:
  - "ui/lib/panels/merc_bar.dart"
  - "ui/test/merc_bar_test.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner says the UI is far too wordy; uiwords (TASK-74627) left ui/lib/panels/merc_bar.dart alone because it is not in its owns. It still shows 'Mercenary: dead. Revive costs 600 gold (you have 1289).' and the 'Mercenary claim: the free Rogue is not on offer: ...' refusal sentence. Follow the game's merc panel (name, level, life, equipment); public repo, no game art.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hero shows one mercenary line in the game's terms (name, level, life) and the Revive or Claim button; the claim-refusal reason is behind an expand control or in a tooltip, and the revive cost shows on the button
- [x] #2 Widget test for dead, alive and none; goldens for the Hero panel regenerated on Linux and on the lab Mac if they change
<!-- AC:END -->
