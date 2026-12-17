---
id: TASK-7460
title: 'questbot: quest talk and hand-in through the d2d quest verbs, clicks as fallback'
status: Verify
assignee:
  - pro-runner
created_date: '2026-12-07T15:30:00Z'
updated_date: '2026-12-07T15:30:00Z'
labels:
  - bot
  - feature
  - unverified-live
  - lane-bot
dependencies: []
priority: medium
ordinal: 734200
card: "questbot"
no_milestone: "owner decisions 2026-12-07 (chat): NPC quest dialogue by a d2d verb, click path kept as fallback behind a knob; design docs/design/quest-verbs-and-ui-text-2026-12-07.md cards Q3 and Q4"
branch: agent/questbot
lane: next
verified: U
ship: on
evidence: "bot log line 'npc: talk by verb' (and 'npc: quest verb failed before the talk opened, using the click dialogue' on a fallback) once the lab image carries fork branch didle/quest-verbs"
owns:
  - "internal/d2dctl/quest_verbs.go"
  - "internal/d2dctl/quest_verbs_test.go"
  - "internal/input/questverbs.go"
  - "internal/d2dinput/questverbs.go"
  - "internal/talk/talk.go"
  - "internal/talk/verbs.go"
  - "internal/talk/verbs_test.go"
  - "internal/town/imbue.go"
  - "internal/town/socket.go"
  - "internal/town/service_verb.go"
  - "internal/town/service_verb_test.go"
  - "internal/env/tuning_quests.go"
result: "Typed d2dctl wrappers for quest talk/status/hear/close/service/text (refusals as VerbRefusal, caps input.quest-talk); input.QuestVerbs implemented by the d2d controller; talk.Adapter (the hand-in tap, the auto runner and every quest talk go through it) uses the verbs when caps list input.quest-talk and knob quests.talkVerb (default 1) is on: one talk per call, the greeting does the step, a topic is heard only when no greeting played (several topics: matched by title text read at run time, never stored), close, the Akara skill-point check; Charsi's imbue and Larzuk's sockets by quest service on the town's chosen item (or the player's choice, pick imbue:<id> / sockets:<id>). Fallback to the click dialogue on any non-rule failure before the talk opened; rule refusals and failures after it opened fail the step with the reason (board attempts and park as before). Tests offline on fakes, Sorceress and Paladin. NOT verified live (the lab engine has no quest verbs yet). Build-specific: none (NPC classes from the talk tables, item choice from PickImbue's class weights)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decisions 2026-12-07: replace the click-based NPC quest dialogue with the d2d quest verb (fork branch didle/quest-verbs, b5e2e924c), keeping the click path as a fallback behind a knob until the verb is proven live. Done when: the bot wraps the verbs with a caps check, the quest hand-in and item services use them when supported, knob quests.talkVerb (default 1) forces clicks at 0, and offline tests cover the verb path on two builds, a refusal, missing caps and the knob.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2dctl quest verb wrappers with the fork's reply parsing and refusal codes, caps name input.quest-talk; input.QuestVerbs on the d2d controller
- [x] #2 talk.Adapter verb path (talk, hear when needed, close; quest service for Charsi and Larzuk with the item choice as an argument), click fallback before the talk opened, rule refusals fail visibly
- [x] #3 Knob quests.talkVerb (default 1, 0 forces clicks) in docs/knobs.md via tools/knobdump
- [x] #4 Tests on fakes: verb path on Paladin and Sorceress, refusal fails visibly, a failure before the talk opened falls back, caps missing and knob 0 click
- [ ] #5 Live drill on two hidden d2d instances, two classes, writes disabled after the start (after the coordinator updates the lab engine)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
