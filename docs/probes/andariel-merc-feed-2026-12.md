# Andariel stage: why "merc not fed" is logged on every merc feed (diagnosis, 2026-12-15)

> status: offline diagnosis, card `mercfeed` (task-74552). Read-only on code and on the bot logs of the recert runs (seeds 6101 and 6102, bot commit `91bba9d58`). No fix here. Evidence base: [earned-andariel-recert-2026-12-15.md](earned-andariel-recert-2026-12-15.md). Tags: V = read in code or logs for this doc; U = inferred or not shown by a log line.

## Question
`feed merc: boss stage: merc not fed (no antidote or no verb)` appears 3 times on 6101 and 12 on 6102. Which part is missing?

## Code path (V)
- Emitter: `cmd/d2bot/bossstage.go:63-69`. The default `stageKit.feed` calls `g.f.GiveMercAntidotes(n)` and logs the error when it returns 0.
- Caller: `restockVisit` (`internal/boss/encounter.go`, the block after `PortalTrip`): only when `share > 0`, i.e. `v.MercAlive && r.o.MercShare` (merc share `e.MercAntidotes`, 4 in the notes). It runs through `stagedActs.FeedMerc` (`bossstage.go:126-131`). The error is a note only; the attempt goes on.
- The verb: `Fighter.GiveMercAntidotes` (`internal/combat/mercfield.go:141-163`). It returns 0 without touching the game in two places: `input.AsSemantic(f.e.In)` false (`:142`), or `BeltOf(snap.Inventory, f.cat).ColumnFor(PotionAntidote, false)` finds no belt column holding an antidote (`:152-155`, column search in `internal/combat/safety.go:94-105`, which skips columns with `Count == 0`). Only after both does it send `sem.Belt(col, true)` (`:156`), which is the d2d verb `cmd belt <col> merc` (`internal/d2dctl/verbs.go:237-243`, "shift-click: the merc drinks"; `internal/d2dinput/controller.go:571`). A failing verb would log `merc: antidote failed col=...` (`:157`).

## Evidence (V, bot logs of 6101 and 6102)
| fact | 6101 | 6102 |
|---|---|---|
| restock visits with `merc share 4` (merc alive, feed attempted) | 3 | 12 |
| `merc not fed` lines | 3 | 12 |
| `merc: gave antidote` lines (success) | 0 | 0 |
| `merc: antidote failed` lines (verb sent and failed) | 0 | 0 |
| `beltBoxes` fields of `minute` lines that list an antidote | none read | 0 |
| `combat potion: pack drink` with `kind antidote` | not counted | 34 |

- Every feed attempt failed (15 of 15) and none reached the verb: no `antidote failed` line exists, so the exit is `:142` or `:152`, before `sem.Belt`.
- The merc is alive and claimed (`merc: claimed free rogue`, `merc: claim verified`, `"merc":"alive"` in 800 of 6102's `zone entry` lines), and `restockVisit` reads `antidotes 4 to 8` held (belt plus pack: `AntidotesHeld`, `internal/combat/fighter.go:520-531`, counts pack items too).
- The antidotes are bought into the pack: `shop: bought ... Antidote Potion` with `path":"verb"` (`internal/town/shop.go:974-1018`, no belt placement step), the hero drinks them from the pack (`combat potion: pack drink`, 34 lines on 6102), and no `beltBoxes` reading shows an antidote column. So the belt has no antidote column when `FeedMerc` runs.

## Root cause
The verb exists and is wired (V: `d2dctl.CmdBelt`, `d2dinput.Controller.Belt`), but it only drinks from a belt column, and the stage kit buys the merc's antidotes into the pack and never moves them to the belt (`buyAntidotes` has no belt step; `AntidotesHeld` and the restock count make the pack stock look sufficient). `ColumnFor` therefore finds nothing and `GiveMercAntidotes` returns 0 on the first read, which the stage logs as "no antidote or no verb". It is the "no antidote in the belt" half of the message, not a missing verb.

## Not shown (U)
- Whether `input.AsSemantic` is true for the d2d input at that point: the d2d controller implements `Belt` (V, code), but no log line proves the type assertion at run time. Because `GiveMercAntidotes` has no log line for either early exit, `:142` versus `:152` is not told apart by the logs; the pack-only evidence above makes `:152` the likely one (U).
- Whether the belt has a free column to hold antidotes at all: `beltSlots` is 8 and the minute lines show healing and mana columns only; the belt planner's column budget for antidotes was not read (U).
- Whether `cmd belt <col> merc` feeds a potion in a real game: the comment says "shift-click variant"; no live feed line exists in these runs (no success was ever logged), so the verb is UNVERIFIED live. The repo's own doc of the merc verbs was not re-read for this card.
- Effect on the kill: none shown (the merc share is 4 of a carry of 8; feeding is not the cause of the retreats).

## What a fix card owns (proposal, nothing built)
Minimal fix:
1. Make the failure visible: one log line in `GiveMercAntidotes` for each early exit (`no semantic input`, `no belt antidote column (pack N)`), so the next run tells `:142` from `:152`.
2. Put the merc share where the verb reads it: after the restock chores, move `share` antidotes from the pack into a free belt column (the d2d verb for that exists: `d2dctl.BeltPut`, `internal/d2dctl/verbs.go:245-248`, "d2d has no shift-click to belt"), or reserve an antidote column in the belt plan while a merc lives and `MercShare` is on. Cheapest: do the `BeltPut` inside `GiveMercAntidotes` when `ColumnFor` fails and the pack holds an antidote.
3. If the fix card instead drops merc feeding (the merc is `none` in about 2/3 of the zone entries and feeding was never shown to matter), say so in its result and remove the share from `restockVisit` so the note stops.

Files and tests the fix card should own:
- `internal/combat/mercfield.go` (+ `internal/combat/mercfield_test.go` or the existing mercfield tests): tests for belt column present, pack-only antidote (move then feed), no antidote, no semantic input; two builds (Sorceress and Paladin) per the build-flexibility rule.
- `cmd/d2bot/bossstage.go`, `cmd/d2bot/bossstage_test.go` (the feed default and the message) and, only if the planner route is chosen, the belt plan in `internal/town` (`FillBelt`, `internal/town/shop.go`).
- `internal/boss/encounter.go` only if option 3 is chosen.

Hot file `internal/bot/goal.go`: NOT touched by any of these. (`internal/combat`, `cmd/d2bot` and `internal/town` are not hot files.)
