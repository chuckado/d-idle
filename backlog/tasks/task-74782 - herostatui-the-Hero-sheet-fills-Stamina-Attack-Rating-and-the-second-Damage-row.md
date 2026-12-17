---
id: TASK-74782
title: 'herostatui: the Hero sheet fills Stamina, Attack Rating and the second Damage row'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-17T03:19:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74781
priority: medium
ordinal: 68943000
card: "herostatui"
branch: agent/herostatui
lane: next
verified: U
owns:
  - "ui/lib/panels/hero_section.dart"
  - "ui/test"
  - "ui/tools/wirecheck.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Third link: api card herostatapi (74781) is on main (docs/watch-api.md, section Hero stamina and attack rating). attackRating is the raw stat 19 without the dexterity share, U against the game screen. The bot fills the fields later (herostatwire 74797, herostatar 74796). Remove the 'bot has none of them' comment in hero_section.dart. Real-art look on the lab Mac is the lead's, text verdict only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Stamina (stamina1/stamina2, current and max) and Attack Rating row 1 draw stats.stamina, stats.maxStamina, stats.attackRating from the hero reply and stay empty when a field is absent; Damage row 2 and Attack Rating row 2 stay empty (U, the api does not serve them); fixture ui/test/fixtures/hero.json carries the three fields; widget tests for present and absent
- [ ] #2 text placed like the other boxes (measured rects in heroSheetBoxes); only 'what the API sends' is shown, nothing invented
<!-- AC:END -->
