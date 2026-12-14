---
status: proposed
date: 2026-12-14
decision-makers: user
---
# 0039: The free Rogue is claimed by the untended hero

Source: owner popup 2026-12-14 on the whole-project review, decision 15 (V, memory d2-project-review-decisions-2026-12-14). Amends [ADR 0036](0036-idle-vs-play-balance.md) item 1 (clarified) and the 2026-12-10 mercplayer card as implemented.

## Context
- ADR 0036 item 1 lists "the free Rogue from Blood Raven (the game hands her over)" as always automatic (V docs/adr/0036).
- Card mercplayer (owner, 2026-12-10) made the mercenary the player's until Andariel: `release/features.json` feature `merc-care` said the bot does not claim, hire or revive by itself, and `docs/watch-api.md` row `merc_hire` offered "Take her" with `merc.auto` 0 (V).
- The review found the two disagree. The owner chose the ADR 0036 reading for the free Rogue only.

## Decision Outcome
1. An untended hero claims the free Rogue by itself once Blood Raven is dead on Normal and no merc was seen: it is a quest reward the hero plays.
2. Paid mercenary hiring and every revive stay player-managed. `merc.auto` 0 still governs them; `POST /api/merc/revive` keeps working.
3. Auto-revive stays an earned unlock at the first Andariel kill on Normal (hero) or on 3 heroes (account), as today.

## Consequences
- Implemented by branch agent/earned-rogue and agent/earned-rogue2 (V: merged on main; `internal/bot/leveling.go` `rogueClaimStep` no longer waits on `merc.auto`, test `TestRogueClaimRunsEvenWhenMercAutoIsOff`).
- The `merc_hire` row (V `cmd/d2bot/mercrows.go`, `internal/bot/mercclaim.go` `MercClaimOffer`) is still produced while the Rogue is claimable and unclaimed; the claim runs by itself, so the row is a short window and `Take her` stays a valid earlier claim.
- Docs and `release/features.json` carry the stale-line fixes of the decisions-apply card.
- Amends: ADR 0036 item 1 (clarified), the 2026-12-10 mercplayer note.
