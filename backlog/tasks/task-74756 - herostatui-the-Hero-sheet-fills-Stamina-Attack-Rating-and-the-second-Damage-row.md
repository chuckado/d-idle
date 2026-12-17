---
id: TASK-74756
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
  - TASK-74755
priority: medium
ordinal: 68943000
card: "herostatui"
branch: agent/herostatcards
lane: next
verified: U
owns:
  - "ui/lib/panels/hero_section.dart"
  - "ui/test"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Third link: needs the api card (herostatapi). Remove the 'bot has none of them' comment in hero_section.dart. Real-art look on the lab Mac is the lead's, text verdict only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the empty boxes (stamina1/stamina2, both Attack Rating, damage2) draw values from the hero reply and stay empty when the field is absent; widget tests for both
- [ ] #2 text placed like the other boxes (measured rects in heroSheetBoxes); only 'what the API sends' is shown, nothing invented
<!-- AC:END -->
