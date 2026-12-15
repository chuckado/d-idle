---
id: TASK-9301
title: 'itemsvc: bot client for the fork''s item imbue, socket and personalize verbs'
status: Verify
assignee:
  - pro-runner
created_date: '2026-12-07T17:55:00Z'
updated_date: '2026-12-07T18:28:00Z'
labels:
  - d2d
  - feature
  - unverified-live
dependencies: []
priority: medium
ordinal: 6612000
card: "itemsvc"
no_milestone: "owner design 2026-12-07 imbue-socket-ui; fork verbs on didle/item-verbs"
branch: agent/itemsvc
lane: next
ship: on
evidence: d2d replies 'item imbue/socket/personalize' result spent and 'item reward-state' on a lab engine built from didle/item-verbs
verified: U
result: "d2dctl.ItemService/ItemRewardState (caps input.item-service; refusals as VerbRefusal with codes no_such_item, not_in_range, not_eligible, reward_unavailable, cursor_busy), input.ItemServiceVerbs + FakeItemService + ItemOutcome, the d2d Controller implements it (SpendReward, RewardStates); offline tests only, NOT verified live. Fork side: didle/item-verbs 1f136abb4 on the private remote (build at a new path, lab binary untouched). Live checklist: build the lab engine from that branch, stand within 50 cells of Charsi with the Tools quest bit 1 set and a plain pack axe, item imbue <id> then item reward-state (pending false, granted true), repeat gives reward_unavailable; same for Larzuk and Anya. Build-specific: none (the NPC and quest per service come from the fork table)."
owns:
  - "internal/d2dctl/item_service.go"
  - "internal/d2dctl/item_service_test.go"
  - "internal/input/itemservice.go"
  - "internal/input/itemservice_test.go"
  - "internal/d2dinput/itemservice.go"
  - "internal/d2dinput/itemservice_test.go"
exclusive:
  - "fork-branch:didle/item-verbs"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner design (docs/design/imbue-socket-ui-2026-12-07.md) spends Charsi's imbue, Larzuk's sockets and Anya's name through fork verbs instead of the NPC dialog. Done when: the d2d backend client calls the fork's `item imbue|socket|personalize <unit id>` and `item reward-state` (capability `input.item-service`, fork branch didle/item-verbs), with a fake and offline tests. The board and UI integration is not part of this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2dctl client for item imbue|socket|personalize and reward-state with refusal codes, caps input.item-service
- [x] #2 input.ItemServiceVerbs, a fake, the d2d controller implementing it, tests offline
- [ ] #3 live check on the lab engine with didle/item-verbs (checklist in the result)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
