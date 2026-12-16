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

## Done (bot lane, TASK-74647 apiwordsbot)

Text only; `internal/watch/testdata/contract` unchanged (V: `go test -p 1 ./internal/watch` green, no contract file in the diff). The plan facts text drops its level, because every card already prints "Level N:" in front (the old text printed it twice).

| Field | Before | After |
|---|---|---|
| plan facts youWillSee[].text | Around level 12 the hero is swinging hammers, with a red aura around it. / By level 30 the hero is still X, with more points in it. / ...moving on to X | Swinging hammers, with a red aura around it. / Still X, more points in it. / Now X. / Plain weapon attacks. |
| loadout ceiling (reason after "not supported yet:") | the summon / trap / curse loop does not read slots yet; a utility slot needs a word; a passive has nothing to cast | summons / traps / curses are not slotted yet; needs a word; nothing to cast |
| loadout problem file_class | the file is for class X, the hero is Y | file is for X, hero is Y |
| problem follow | class X has no example / has no Auto preset here / has no preset P; follow F is not example, auto, preset:<id> or empty; a file that follows F carries no slots | no example for X / no Auto preset for X / no preset P for X; follow F is not example, auto or preset:<id>; following F takes no slots |
| problem slots, skill | N slots, at most M; X is not in the capability table; X is a A skill, the hero is B | N slots, most is M; X is not a known skill; X is a A skill, not B |
| problem words | the word W is not in the word table / cannot narrow S (a P slot) / has no number N / is not yours to use on S yet; choosing the amount of W is not yours yet | unknown word W / W cannot narrow S (P slot) / W has no number N / W is not yours yet on S; the amount of W is not yours yet |
| problem no_fallback | all N attack slots have a word: keep one attack without a word (the basic attack will do) so a fight where no word holds still has one | all N attack slots have a word: keep one without |
| codex.recent[].tip | e.g. Fallen run when a Shaman or the leader dies; do not chase them into the dark. | They flee when a Shaman or the leader dies. Do not chase. (all 34 tips in `internal/decide/firsts_act1.json`, waypoint tips share one line) |

"not supported yet" is unchanged (already short). Unchanged and not mine: the `ceiling` line "your hero follows its example for now" (internal/watch, lane api).
