# arrivalcrowd: back-to-field portal into the pack that chased the hero

> status: research answer for TASK-1894 (a question, not a fix). Evidence: docs/probes/neo-incident-2026-12-05.md (log minutes 12:29:59 to 12:30:10, V there) and a read of origin/main. Nothing re-run; no live game.

Tags: V verified (say how), S source-read, I inferred, U unverified.

## Question

At 12:29:59 a clvl 8 Paladin returned by town portal to area 10 into an arrival crowd of 10 (life 66 to 44 in 0.1 s, merc dead at 30:10). Should the hero wait for life and for the pack to leave before the back-to-field step?

## What the return trip checks today (S)

1. `trip` stage "back to field" (`internal/bot/goal.go`, default branch): life below the resume line (`resource.EngageLifePct`, 65) ends the trip; `gateField` runs `redirectStalePack`, the gear verdict and `fieldVerdict` (restock, first field only); then `returnToField` -> `Town.BackToField` (portal, else waypoint, else walk).
2. `portalLandsBurned` (`internal/bot/tripreturn.go`): walks in from another side instead of the portal when `stalePackArea` equals the portal's area, or when the landing area is not allowed.
3. `stalePackArea` (`internal/bot/earlyexit.go`): the area of a pack noted at a chicken, town portal or crowd exit with `bot.stalePackHostiles` (4) hostiles in the fight radius is closed for `bot.stalePackMinutes` (10), unless the kit is rebuilt (`bot.stalePackMinHP` 5 healing potions and `bot.stalePackMinTier` 2).
4. The act gate (`internal/plandata/actgates.go`, `internal/bot/actgate.go`) is a BOSS gate for the quest board, not a field-return gate. "act gate unmet: carry 4 healing potions of 6" at 30:42 did not and does not govern a return into area 10 (S; the log line is from the board, I).

## What happened (I, from the probe's timeline plus the code)

- The return went through the portal to (507,68) with life 128/132, so the life check passed; life was not the missing wait.
- The pack was most likely still at the portal's landing: monsters of a live game stay where they are (knob text of `bot.stalePackMinutes`, U). The hold that exists for exactly this case did not stop the portal. Two candidate reasons, neither separable from the copied log (U, the log line `stale pack noted` and the later `field gate` lines are the check):
  a. The kit-rebuilt lift fired: a rebuilt kit (6 potions bought, 5 and tier 2 reached) releases the hold at once, although the pack is unchanged. The potion count says "my kit is fine", not "the pack is gone". 4 of 6 at 30:42 fits a kit of 6 at 29:59 (I).
  b. The pack was noted below 4 hostiles at the escape moment (the emergency portal fired earlier in the fight, fewer in the fight radius).
- Level 8 in area 10 (Underground Passage 1) with a boss pack: the field verdict has no pack-strength or level-vs-area input beyond the gear gate and the potion restock (S, `fieldVerdict`), so "too hard for the hero" was only visible to the act gate, which is not on this path.

## Answer

Yes, a hold is warranted, but not a generic "wait for the pack to leave" (the hero cannot see the pack from town; nothing in town reads the arrival area, S). What the rules can do with what they know:

1. A kit rebuild should not lift a stale-pack hold that was set by a crowd of 10 (a large pack, not 4). Proposal: lift early only when the kit is rebuilt AND the area also differs from the portal's landing (the walk-in path of `portalLandsBurned` already covers the "other side" case) OR a minimum time has passed (a shorter floor, for example 3 of the 10 minutes). Knob in `bot.*`, default today's behaviour for 4 to 7 hostiles, stricter at 8 or more.
2. On arrival with a crowd (hostiles at or above `bot.stalePackHostiles` within the fight radius in the first second after the portal), take the known exit at once: a town portal scroll in reach, or the first retreat, before the first fight tick. Today the safety ladder starts with the reflex drink at 57 percent (probe timeline 30:08.9), 9 s after arrival, with the merc already dead.
3. The merc: `waitForMerc` runs AFTER the portal; a dead or missing merc is not a reason to wait in town for the portal itself (U).

## Owner of the rules

- Town trip and return: `internal/bot/goal.go` (trip stage), `internal/bot/tripreturn.go`, `internal/town/trip.go` (BackToField). Stale-pack hold and its lift: `internal/bot/earlyexit.go`, knobs `bot.stalePackHostiles/Minutes/MinHP/MinTier` (docs/knobs.md, generated from `internal/env/tuning_bot.go`). Route guard and area picker: `internal/bot/routeguard.go`. Arrival reaction: safety ladder (`internal/bot/loop.go`, `earlyExit`) and combat (`internal/combat/crowd.go`).
- Human owner of the town-trip rules: the coordinator assigns; this card names no fix card. Suggested follow-up (not created): "stalepack-lift: kit rebuild does not lift a hold set by 8 or more hostiles", with two builds (melee Paladin, Sorceress) and a Fake-memory test that the portal return is refused while the 8-hostile hold is under 3 minutes old and the kit is rebuilt.

## Not answered (U)

Whether the stale pack was noted at 29:59 (needs the bot log lines `stale pack noted` and `field gate` around 12:29:50 to 12:30:00; the probe copy quotes none). Whether the pack really stood at the landing or walked to it. Reproduction needs a live hero (SETUP cheats on a throwaway) and was not done.
