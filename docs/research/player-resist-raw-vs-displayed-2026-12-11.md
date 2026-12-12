# Player.Resist: raw stat or displayed value? (card 57500, 2026-12-11)

> status: docs only, offline (no game, no emulator run, nothing pushed). Tags: V read (disassembly, via existing traces), V-d2d (observed on the d2d lab), S (existing proof in the repo), I inferred, U unverified. Nothing here is a new V run; the game.exe rules are quoted from `playerdef-trace.md` Q12, `playerdef-diff-resist-dr.md` D4/D5 and `resistorder.md`.

## Answer

`d2.Player.Resist` has NO single meaning: it depends on the backend.

| backend | where filled | value | tag |
|---|---|---|---|
| memory (game.exe) | `internal/d2/player.go:203` from stat ids 39 fire, 41 lightning, 43 cold, 45 poison (max variants 40/42/44/46; NOT "39-42") via `st.Get` of the merged stat list | RAW: plain sum of base, gear, skill, state. No penalty, no clamp | S (`playerdef-trace.md` Q12: "the stat list itself holds the raw sum"; `difficulty.md` line 23), I for this repo's reader (never compared live with the panel) |
| d2d (the lab and the live backend) | `internal/d2dsrc/player.go:307-311` from `dump stats` `res.fire/cold/light/poison` | DISPLAYED: the char panel value `clamp(raw + penalty, -100, cap)` | V-d2d (`d2d-fidelity.md` section 7: a Nightmare character with no gear reads -40 on all four, Hell -100; `playerdef-trace.md` B1, `character.hpp:251-257`) |

The reader does not subtract anything on either side. Its own comment says "after difficulty penalty and caps? U" (`d2dsrc/player.go:316`).

## Where game.exe applies the penalty

- Damage path: `FUN_0057be00` adds the difficulty row's `ResistPenalty` (0/-40/-100, expansion; DifficultyLevels.txt) at `0x57be5b..0x57be72`, then clamps to `[-100, min(75 + max stat, 95)]` once (`decomp37-combat.md`, `playerdef-diff-resist-dr.md` D5, V read, V run for the penalty and clamp arithmetic).
- Char panel: `FUN_004a7d00` does the same when drawing (`playerdef-trace.md` Q12, S; not re-read here).
- The stat list is never written with the penalty: that is why `FUN_0057be00` has to add it. So the memory backend value is raw (S), the panel and d2d value is displayed.
- Conversion: displayed = clamp(raw + pen, -100, 75 + maxbonus (cap 95)), pen = 0 / -40 / -100 (`d2.ResistTable.Effective`, `internal/d2/resist.go:44`). Inverse raw = displayed - pen, exact only while displayed is strictly inside (-100, cap); at Hell with displayed -100 or at the cap the raw is lost (I).

## How the bot uses the field (B findings, described, not changed)

- B1. `leveler.ReadContainsPenalty = false` (`internal/leveler/resistgate.go:62`) makes `RawResists` return `Player.Resist` unchanged, i.e. it treats the value as raw. Right on the memory backend, WRONG on d2d: a Nightmare hero with raw 30 reads displayed -10 and then `ResistGate` and `diffready` (`bot/diffready.go:135`) add the -40 again (-50). Already named in `playerdef-trace.md` B1; the flag is global, not per backend.
- B2. `ReadinessHero` (`bot/readinessfacts.go:30,33`) passes `p.Resist` with `Basis: readiness.DefaultResistBasis` = `ResistRaw` (`readiness/model.go:27`): the readiness model adds the penalty itself, so it double-counts on d2d. The basis exists as a field (`ResistWithPenalty`) but is never set from the backend.
- B3. `geargate.go:54` and `actgate.go:136` compare `min(p.Resist...)` directly with floors: correct only when the floor is in the same basis as the backend value (raw on memory, displayed on d2d). `power/hero.go:121` and `combat.ResistsOf` have the same dependency (`resistorder.md` row 27: "panel value read as shown, U").
- B4. The farm gates (`agent/w-farmgates2` `farmHero` from the snapshot Resist; `agent/w-past30b` rows) compare `Player.Resist` with "raw 30" Nightmare floors (the patch note: "SME displayed -40 is raw 0", "displayed + 40 in Nightmare"). On d2d the value is already displayed, so a floor of 30 demands displayed +30 (raw 70): the rows never open (fail closed, no harm, but the gate is dead). On the memory backend the floor means what it says.

## What the SME numbers assume

`clvl31-45-sme-answers-2026-12-10.md` section 3 states "Displayed resist = gear total minus the penalty" and its table gives DISPLAYED floors, with the raw reading in brackets: Nightmare Act 1 at least -10 displayed (raw 30), Act 2 at least 0 (raw 40), Act 3 at least +20 (raw 60); poison displayed -40 / -20 / 0 (raw 0 / 20 / 40). So the SME intent is "displayed -10" etc.; "raw 30" is only a conversion (displayed + 40).

## Recommendation for the gate floors

1. Store floors in the SME's own unit: DISPLAYED (-10/0/+20, poison -40/-20/0), the unit players and d2d use, with the difficulty in the row.
2. Add one reader function `DisplayedResists(p, backend)`: d2d returns `Player.Resist` as is; memory returns `ResistTable.Effective(raw, maxBonus, diff)`. Make the basis a property of the snapshot's backend, not the global `ReadContainsPenalty` and not `DefaultResistBasis`; set the readiness hero `Basis` from it too (B1, B2).
3. Until that exists, a gate that wants "raw 30 in Nightmare" must compare against `Resist` only on the memory backend; on d2d the equivalent is displayed >= -10. A tolerant interim: `displayed := raw`-basis value + pen when the backend is memory, else as is, compared with the displayed floor.
4. Ceiling note: at Hell the clamp at -100 hides the raw; gate Hell on displayed floors only.
5. Live confirm (U to V): on a Nightmare character with known gear, dump stats (`res`) on d2d and read stat 39 through the memory reader on the lab game, compare with the panel (`docs/forkdbg.md` verbs; recipe: `debug difficulty 1`, `dump stats`, expect -40 with no gear; then equip a known +fire amulet and expect -40 + amulet).

## Test the gates branch should add

Table test over `{backend: memory, d2d} x {Normal, Nightmare, Hell} x floors`, in the gate's package (pure, no game):

- Nightmare hero whose raw is 30 on all elements: build the snapshot as the memory backend (`Resist` 30) and as d2d (`Resist` -10). Assert the same gate verdict (open for a displayed floor of -10) on both. Today the d2d case fails (B4): that is the red test.
- Raw 29 (displayed -11) must fail on both.
- Hell: displayed -100 must fail on both whatever the raw (clamp).
- A second class/build row (fixed kit) per the build-flexibility rule.

## Matrix and queue notes

No PR candidate (nothing about d2d vs game.exe differs: d2d's panel value matches game.exe's displayed value, `d2d-fidelity.md` section 7). This is a bot-side basis bug (B1 to B4). Proposed glossary term (not edited): "raw resist" = stat sum without penalty or clamp; "displayed resist" = panel value.
