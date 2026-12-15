---
id: TASK-9702
title: 'choiceservice: item service verbs as the board choice source, three choice chunks, push on first appearance'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T19:00:00Z'
updated_date: '2026-12-07T19:30:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 970200
card: "choiceservice"
no_milestone: "imbue and socket choice UI, card C2 of docs/design/imbue-socket-ui-2026-12-07.md"
branch: agent/choiceservice
lane: next
verified: U
owns:
  - "internal/town/choice.go"
  - "internal/town/choice_test.go"
  - "internal/talk/"
  - "internal/task/act1.go"
  - "internal/task/act5.go"
  - "internal/task/act45_test.go"
  - "internal/task/choicepick_test.go"
  - "internal/bot/questboard.go"
  - "internal/bot/questchoice.go"
  - "internal/bot/questchoice_test.go"
  - "internal/bot/runner.go"
  - "cmd/d2bot/questwire.go"
  - "cmd/d2bot/cain_test.go"
  - "data/questboard/act1.json"
  - "data/questboard/act5.json"
  - "data/alerts/rules.json"
  - "internal/watch/unlockalerts.go"
  - "internal/watch/unlockalerts_test.go"
  - "docs/town.md"
evidence: "go vet and go test -p 1 for internal/town, talk, task, bot, questboard, watch, cmd/d2bot at nice 19 on the worker host; town sim and FakeItemService, Sorceress and Paladin; offline only"
result: "town.ChoiceCandidates (rule per service as data, imbue hint sorted first), PrepareChoice (re-check, take a worn pick off), WalkToService; talk.Choices is the questboard.ChoiceSource: spend through input.ItemServiceVerbs (walk to the NPC on not_in_range and ask again, typed refusals no_such_item, not_eligible, not_in_range, cursor_busy, reward_unavailable), reward state from the verbs, dialogue flow fallback for imbue and sockets when cap input.item-service is absent or the verb fails outside the game's rules; bot runs the spend on the loop (boardJob mailbox). choice flag set on the Charsi, Larzuk and Anya chunks; the three reward steps carry task.Pick*Choice and talk refuses them (ErrChoiceNeeded), imbue:best is gone from the tasks. OnChoiceWaiting: one feed line (Hub.Note) and one alert choice_waiting (gated by the alerts ladder row; the outbound sender stays off unless configured). Offline only, NOT verified live. NOT done: personalize has no dialogue flow (needs the verbs, U live); imbue property pool and stat words on the cards are empty or short (C3 shows what is there); the quest data tags handin.pick stays imbue (unused now)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: C1 (agent/choiceboard) made the board wait for the player's item choice; C2 gives it the bot side: candidates, spend by the fork's item service verbs and the three chunks that carry the flag. Done when: the board lists what each service can take, spends on the player's pick through the verb (walking to the NPC when out of range) and verifies by the reward state, with the dialogue flow as fallback, and no task step picks an item itself.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 town.ChoiceCandidates per service (imbue, sockets, personalize) and PrepareChoice: sim tests on Sorceress and Paladin
- [x] #2 talk.Choices over FakeItemService: not_in_range walks and retries, reward_unavailable, cursor_busy, not_eligible, item gone sends nothing, worn pick taken off, fallback to the dialogue, restart while waiting
- [x] #3 choice flag on the Charsi, Larzuk and Anya chunks; no task step emits imbue:best or a bare sockets pick
- [x] #4 OnChoiceWaiting wired to one feed line and one alert
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
