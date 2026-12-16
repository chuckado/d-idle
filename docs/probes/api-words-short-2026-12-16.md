# Short wire words (TASK-74640, 2026-12-16)

Text content only. No field added, removed or retyped; `internal/watch/testdata/contract` unchanged (V: contract test green, no UPDATE_CONTRACT). Consumer: lane-ui card TASK-74627 (uiwords). Wording goldens `testdata/whyline-*.json` and `testdata/glance/*` moved by wording only (V: diff read).

## Done (api lane)

| Field | Before | After |
|---|---|---|
| loadout.summary[] cast | Your Sorceress fights with A and B. | Fights with A and B. |
| summary plain | Your X fights with its plain attack. | Fights with its plain attack. |
| summary aura | It keeps A running to help while it fights. | Auras: A. |
| summary move | To get around it uses A. | Moves with A. |
| summary later | Not learned yet: A. The list uses them as soon as the hero has them. | Not learned yet: A. |
| summary origin | This is your own list. / The list picks itself as the hero learns skills. / This is the ready-made list for your class. Open Advanced to make it your own. | Your own list. / The list follows new skills. / Ready-made list; Advanced makes it yours. |
| hero.why.now | whyline.json, 2 variants per code, e.g. In a fight at A with N% life. | Fight in A, N% life. (all 25 codes shortened, same {params}) |
| hero.why.change | whychange.json, e.g. Life under my retreat line sends me to town; an order from you ends the fight sooner. | Life under my line sends me to town; your order ends it. (all codes) |
| hero.why.next | After this order (about N min left) the plan takes over again. / No order from you: the hero follows its own plan. | Then the plan again (about N min left). / No order: following its plan. |
| glance sentence reason | derived from why.now | shorter with it; "you ordered it" unchanged |
| glance sentence word | already one word (Dead, Active...) | unchanged |

Dropped from summary: the class name (the page header has it) and the explanation after "Not learned yet".

## Not done: text made outside lane api (U: not edited)

- loadout `ceiling` and `problem`: text comes from `internal/loadout` (caps.go, tactics.json) and the bot, lane bot.
- hero.plan.facts.youWillSee[].text: `internal/plandata/planfacts.go`, lane bot.
- codex.recent[].tip: the codex data in the bot lane (not under internal/watch).
- Meaning-change candidates: none found.
