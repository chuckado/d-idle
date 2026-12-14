---
status: accepted
date: 2026-12-09
decision-makers: user
---
# 0036: The agency contract: the hero survives on its own, the choices are the player's until earned

Source: owner, grill 0006 on 2026-12-09 ([prebrief](../grills/0006-idle-vs-play-balance/prebrief.md), [outcome](../grills/0006-idle-vs-play-balance/outcome.md)). Tags: V = read in a repo file, D = a decision of the user (date given), U = unverified.

Amended (proposed, 2026-12-14) by [ADR 0039](0039-free-rogue-auto-claim.md) (item 1: the free Rogue is claimed by the untended hero; paid hire and revive stay the player's), [ADR 0040](0040-quest-auto-start-at-andariel.md) (item 5: quest auto-start unlocks at the Andariel kill on Normal) and [ADR 0041](0041-play-time-cap-ab.md) (item 6: play-time cap A/B in the tester evening).

Amends [ADR 0018](0018-fun-loop-expedition-ledger-2026-11-07.md) item 3 (zones). Refines, without amending, ADR 0018 item 5 and [ADR 0034](0034-no-live-questions.md) item 2 (the play-time cap bounds the safe farming). Withdraws the 2026-12-08 rule "no advertised feature ships off in the app" for automation (`cmd/d2bot/ladder.go:644`, V) and reverses the 2026-12-08 app preset decision (card appprog) that turned gear decisions and quest auto-start on in the packaged app. Reaffirms the 2026-12-03 gear rule (memory:d2-solid-build-definition, D) and [docs/gear-policy.md](../gear-policy.md) ("Fully player-only", Gear Sets later as an unlock). Reverses the "the item exists in exactly one place" rule of [the vault design](../design/loot-vault-2026-11-16.md) section 1.2.

## Context

Two rulings stood next to each other (prebrief section 6): the earned rule (2026-11-29 to 2026-12-03, D: friction-free is earned, the bot equips only after a late unlock) and the 0.1.6 app preset (2026-12-08, V `internal/apppreset/apppreset.go:45-50`: `resource.gearDecisions`, `leveler.gearScore`, `quests.autoAll` all 1 from minute one). The soaks showed that a hero nobody plays plateaus (V: Mac 0.1.5 soak, clvl 10 and no level in the last 119 min; Linux 0.1.6 soak, clvl 13 at 414 min with defence 6, one worn item, no merc). The owner's reading: those soaks measured a hero nobody played, which no real player does; the plateau is a lab design fault, not an argument for automating the player's choices.

## Considered Options

- R1: defaults on for the first hour, automation earned later.
- R2: everything on forever; only power and twists are earned (the prebrief author's recommendation, with R3 switches).
- R3: everything on, each automation a visible off switch.
- R4 (chosen, refined): manual first; survival and upkeep always automatic; each player choice is automated only by an earned unlock (hero feat, then account count), which then becomes a switch. Owner's comparison: automation games such as Factorio and Satisfactory start with manual work.

## Decision Outcome

The 1.0 contract sentence: **"The hero fights and survives on its own; the choices are yours until you earn the automation that makes them."**

1. **Always automatic** (app and lab): fights, skills, potions, chicken, retreat, town portal, death handling and corpse run, repair (2026-12-06, D), restock and the other town chores under the policy sheet, the hero's upkeep pickup, stat and skill points from the chosen plan or the class default plan (2026-12-08, D; Auto-spend defaults On and the player can turn it off at creation or later), the free Rogue from Blood Raven (the game hands her over).
2. **The player's in player runs** (the packaged app, not lab runs): every gear choice (equip, swap, filling an EMPTY slot, shop buys once shops exist, merc gear); every quest Start (the board waits for the tap; EXCEPTION, owner 2026-12-10: the Act 3 to 4 hop, quest `act3_done` "Take the red portal to Act 4", is automatic after a character's first Mephisto kill, autoStart policy `firstKill`, shown on the board and never taken while the bot is farming Mephisto; all other hops and Start taps stay the player's); the choice of a farm route; every action on a vault item (keep, sell, identify, discard, cube). A paid merc hire and gambling are Orders.
3. **Zones follow the started quest.** No separate zone tap; between quests the hero stays in the current safe zone. "Grind zone X" is a free Order. Amends ADR 0018 item 3.
4. **Farm routes.** Any place the hero can reach by the game's own rules may be assigned as a route (no route unlocks); the list says what can be farmed, never why. The hero repeats an assigned route under the usual chores and the play-time cap. Picking a route by goal (XP, a rune, an item kind) and route rotations are Earned; the picker is where the "why" is revealed.
5. **Earned automation.** Auto-equip by the gear score, quest auto-start, the route picker and rotations, finer loot words, vault auto-sort and auto-sell, auto-cube and auto-gamble are earned in two scopes:
   - **Hero unlock**: a hero feat turns it on for that hero from then on. Owner-favoured rung for auto-equip: Baal killed on Nightmare (gear decisions turn from fun to chore as Hell begins).
   - **Account unlock**: the same hero achievement on N heroes (example 3) turns it on for every hero of the account, existing and future, from clvl 1.
   - Once earned, each is a per-hero switch in the options, default On.
6. **Play-time cap.** One clock, counted from the last player action (Start, an equip, any tap; an auto-started quest does not reset it). At the cap whatever runs pauses, a running quest included (a boss that keeps killing the hero ends in a check-in), the quest is stored and resumes on the next Start, and the hero waits in town (Idle) with a "parked: waiting for you" notification. Starting value 1 h (owner), raised by unlocks or currency. It refines ADR 0018 item 5 and ADR 0034 item 2: the hero can still be left for hours and still farms safely after an objective, only no longer productively past the cap until unlocks raise it.
7. **Lab runs use a player stand-in.** Every lab, soak, verification and Earned run puts automation in the player's seat (auto-equip by the gear score, scripted taps) and never parks. The gear score is a heuristic that knows no runewords, +skill items or breakpoints, so the stand-in is a median, competent player: the tuning target; stand-in pace is neither a ceiling nor a floor and is not a product promise.
8. **Loot.** A drop may be both recorded in the vault (the player's copy) and picked up and sold by the hero (its own copy); the player may restore and use the vault copy and the UI never says the hero sold one. The hero picks up and sells for itself only when it is poor (early game, or after a bad stretch) and is otherwise funded by the stash gold (owner statement 2026-12-09, U in repo). The resulting double gold is accepted.
9. **Advertised automation may ship locked.** An automation the release notes advertise may be an unlock in the app.

## Consequences

- The 0.1.6 app preset and `release/features.json` disagree with this record (V): `resource.gearDecisions`, `leveler.gearScore` and `quests.autoAll` leave `DIdleTuning`, features.json gets an unlock state, the lab keeps laying them on (`D2BOT_RUN`, V apppreset.go). Follow-up card; release timing is the coordinator's.
- New mechanisms: the quest Start tap as the default, the play-time cap with park and notification, two-scope unlock rows and the per-hero switches in the options.
- Docs follow-up: `docs/standalone-quickstart.md`, the 0.1.6 release notes ("Unattended progress"), docs/vault.md (the one-place rule), the hero's purse versus stash funding rule, docs/questboard.md.
- Prebrief evidence answered: the plateau of an untended hero becomes a check-in forced by the cap; pace is measured on stand-in runs only.

### Gates and triggers
- **Gate (U):** with auto-equip on, the hero leaves an item the player equipped by hand alone (docs/standalone-quickstart.md line 15 says so; not checked against the 0.1.6 code). A card checks it before auto-equip ships as an unlock.
- **Known gap, non-blocking:** the shipped config (gear manual, no taps) is never soaked for long; wider human playtests close it. Owner expects it never to be a real issue.
- **Tuning trigger:** the cap value (1 h), the unlock rungs and the stand-in pace are tuned from human playtests.

### Parked
- Unlock ladder: the exact feats, account counts, prices (achievement, Marks or both) and whether locked automations are shown in advance (tech-tree style, the next-unlock chip) or stay hidden until revealed.
- 0.1.6 release timing against this record.
- Farm route content and data.
- Notification cadence beyond the park notification; a pace promise.
- Whether hardcore heroes count toward an account unlock (ADR 0035 one-system rule applies).
- The questions system, the Marks sink and altar (unchanged parks).

## Sources
- [Prebrief](../grills/0006-idle-vs-play-balance/prebrief.md); [outcome](../grills/0006-idle-vs-play-balance/outcome.md).
- `internal/apppreset/apppreset.go`, `release/features.json`, `cmd/d2bot/ladder.go` (V).
- [linux-soak-0.1.6-2026-12-09](../probes/linux-soak-0.1.6-2026-12-09.md), [mac-soak-0.1.5-final-2026-12-08](../probes/mac-soak-0.1.5-final-2026-12-08.md), [sorc-earned-2026-12-07](../probes/sorc-earned-2026-12-07.md) (V).
- [docs/vault.md](../vault.md), [loot-vault design](../design/loot-vault-2026-11-16.md), [docs/policy-sheet.md](../policy-sheet.md), [ADR 0029](0029-vault-gold-payment.md) (V).
- ADR 0016, 0017, 0018, 0019, 0034, 0035; memory:friction-free-is-earned, memory:d2-solid-build-definition, memory:d2-default-to-game-behaviour (D).
