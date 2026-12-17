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
result: "merged (#3530), verified live on the lab Mac, text verdict only: artserve 6b (fresh main with herostatwire and herostatar), level-1 Paladin, 1300x800 and 1000x800: Stamina shows 89 and 89, Attack Rating row 1 shows 260, boxes centred like the others; Damage row 2 and Attack Rating row 2 stay empty (U, not served). With the older artserve 6 (no fields on the wire) the boxes were empty, as designed. Only a level-1 Paladin seen; attackRating is raw stat 19 (U against the game screen)"
evidence: "flutter test (whole ui suite, 563 passed); dart format and flutter analyze clean on hero_section.dart and uiarthero3_test.dart; python3 -I ui/tools/wirecheck.py green"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Third link: api card herostatapi (74781) is on main (docs/watch-api.md, section Hero stamina and attack rating). attackRating is the raw stat 19 without the dexterity share, U against the game screen. The bot fills the fields later (herostatwire 74797, herostatar 74796). Remove the 'bot has none of them' comment in hero_section.dart. Real-art look on the lab Mac is the lead's, text verdict only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Stamina (stamina1/stamina2, current and max) and Attack Rating row 1 draw stats.stamina, stats.maxStamina, stats.attackRating from the hero reply and stay empty when a field is absent; Damage row 2 and Attack Rating row 2 stay empty (U, the api does not serve them); fixture ui/test/fixtures/hero.json carries the three fields; widget tests for present and absent
- [x] #2 text placed like the other boxes (measured rects in heroSheetBoxes); only 'what the API sends' is shown, nothing invented
<!-- AC:END -->
