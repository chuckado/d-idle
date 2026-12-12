# decomp78 correction: the Gidbinn drop trigger (2026-12-10)

> status: current (card gidfix, docs only). Corrects [decomp78](decomp78-gidbinn-2026-12-10.md) after the independent verification (`docs/probes/gidbinn-pr-verification-2026-12-10.md` on branch `agent/gidverify`, PR candidate FAILED). Nothing run here; every point below is the verifier's V read / V run, quoted.

Tags: V read, V run (the verifier's), I inferred.

## 1. What is retracted

Retracted from decomp78 (section 0 item 3, Q3, D1, the "first flagged death anywhere" wording in B3, the Q3 line of section 6, and the draft and verdict that built on them):

- "Record 0x11's death slot is called for **every monster that dies in the game**." False. The death handler `FUN_00543a30` returns at once when the dying unit's record list (`+0x74`) is empty (`543a39`/`543a40`) and `FUN_005439a0` calls the slot only for records in that list. Only `FUN_005b1cf0` attaches record 0x11 (`5b1f67 push 0x11`, `call 5436b0`), and only for MonStats BaseId 407 (`fetish11`, the guardian). The pack minion class 143 has BaseId `fetish1`, so it carries nothing (V read; V run: the verifier called `FUN_005b1cf0` with the bind hooked: 0x11 for class 407, nothing for 141, 143, 156) .
- "The **first flagged** unique, champion or bit-8 unit drops it, **whatever its id**; a champion or another boss dying first takes the drop." False in game.exe: such a unit never carries the record, so the slot never runs for it.
- D1 (d2d drops for the leader id only = deviation) and the 5 of 36 "before" rows of the PR test: setup artefacts (section 3). Upstream d2d `killed(unit_id == guardian)` already matches game.exe for every unit d2d can make.
- B3 (the pickup must not wait for the leader because a champion may drop it): retracted. The Gidbinn can only come from the class-407 leader's death spot.
- Section 6 matrix text ("from the first flagged ... or boss-class death in the game after that, not necessarily the leader"): replace with "from the death of the class-407 guardian (the only unit carrying record 0x11); it drops `g33` if it is flagged (`+0x16 & 0xe`) or a MonStats boss row, and the slot clears".

## 2. What survives

- Guardian class **407** (`fetish11`), minions class **143**, count 3 to 6 uniform (V run, 400 seeds). Pack made by `FUN_005b9930` after the 7-tick altar timer with a player in the room (V run, 32 cases). Altar drops nothing itself.
- The slot `FUN_005b9980` itself: given a bound record, which unit kinds drop `g33` and that the slot then clears (the 40 `kill` rows are correct as a model of that function alone; the verifier re-ran them byte-identical). "At its own spot" is I (the stub records the call only).
- Quest bits, Ormus (class 255, message 587) as the hand-in, the decoy `d33` (decomp77 Q7, Q9).
- D2 pack size (d2d 2 to 7 vs 3 to 6) stays a separate candidate; it needs its own d2d-side run. D3, D4 unchanged.
- The decision basis for "skip the leg by default" (reward is small: rare ring, free mercenary; no kill step in the bot) does not rest on the retracted claim and stands.

## 3. Lesson for the oracle method

`d78_gid.py kill` built each test unit with `rig.mon(cls, flags, r, uid)`, which calls `d74_orb.Rig.monster_unit(cls, rec, uid)` and writes quest record 0x11 into `+0x74` of **every** unit, champions and bosses included. That is a hand attachment. The oracle then answered correctly about `FUN_005b9980` and wrongly about "a monster dies". Rule: **an oracle must derive attachment from the game's own attach path.** Where a quest record lives on a unit, run the bind (`FUN_005b1cf0` at monster spawn, with `FUN_005436b0` as the real attach) for each unit class under test, or bind only the classes the attach path binds. A claim of the form "for every X" needs a case where the attach path is run on a non-X unit and shown to bind or not bind. A "two deaths" case (the slot clears after one drop) is also required. "The entry ran" is not enough if the input state is one the game never reaches.

## 4. Audit of the other users of the harness or the claim

Grep for `d78_gid`, `flagged unique`, `whatever its id`, `monster_unit`, `first flagged`:

| File | Use | Verdict |
|---|---|---|
| `docs/research/decomp78-gidbinn-2026-12-10.md` | source of the claim | retracted in part (section 1); banner added |
| `tools/emu/d78_gid.py` | the oracle (`kill`) | `kill` valid for the slot only; `timer`, `minions`, `bossflag` do not attach records and are unaffected; banner comment added; fix (bind via `FUN_005b1cf0`, two-deaths case) not built here |
| `docs/research/data/decomp78-kill.txt` | its output | rows are a model of the slot given a bound record; do not read them as game behaviour for non-407 units |
| `docs/research/gidpr-gidbinn-verdict-2026-12-10.md`, `docs/upstream/drafts/gidbinn-drop-trigger.md` | PR candidate | DROPPED (banners) |
| `docs/research/next-upstream-prs-2026-12-10.md` (rows 78-D1, PR B step 1 and 3) | lists the D1 candidate | D1 retracted; D2 (pack size) stays; banner added |
| `docs/research/decomp77-act3-chain-2026-12-10.md` Q8, B1(b) | altar drops nothing, pack made by timer, `g33` at the pack unit's death | unaffected (written for the class-407 pack; no "any flagged unit" claim). Its D3 and `act3.md` 'U5' recipe: unaffected |
| `docs/research/decomp74-act3-orb-2026-12-10.md` (Council, `d74_orb.py` `monster_unit`) | the Council slot `FUN_005bbc00` is run on hand-bound units | the slot logic (Q5, first death `qf1`, second `box`, orb monster 366 skipped) is a rule of the slot given a bound record: unaffected. Which units carry record 0x13 is already stated as S/U there (Q6, "not run"), so nothing claimed rested on the hand bind; **needs recheck** for any use of the words "every Council unit" or a death of a non-bound unit: run `FUN_005b1cf0` for classes 345, 346, 347, 366 and the Council's companions before a PR rests on Q6 |
| `tools/emu/d77_chest.py`, `d79_chest.py` | use `d74_orb` rig for chests | no quest record is bound by `monster_unit`; unaffected (I: not re-read for object records) |
| `docs/research/next-upstream-prs-2026-12-10.md` other rows, `docs/act3.md`, `docs/BACKLOG.md`, `docs/INDEX.md` | text citing decomp78 | `act3.md` row at line 36 does not carry the retracted claim (checked by grep); the generated BACKLOG/INDEX lines and the task cards 45500 and 50800 keep the old result text: the coordinator may correct them at merge |

## 5. Bot check

w-gidskip (`agent/w-gidskip` 3bdb99332): the diff changes `data/questboard/act3.json` (`autoStart` allowed to never; blurb and title say Ormus), plus a `g33` scan test. It relies on **no** retracted claim: skip-by-default rests on reward and the missing kill step (decomp78 section 0 item 8, B1). The Act 3 chain code on `agent/w-act3chain`: `internal/task/act3.go:303..309` (the leg: altar click, one pickup, hand-in) has no "any flagged unit" logic; `internal/task/act3.go:59`, `internal/bot/task.go:494,508` (`d33`/`g33` name map) rest on decomp77 Q9, unaffected. **No.** The only bot text touched by the retraction is the unwritten B3 advice (decomp78 section 4 "pickup ... look at every flagged or champion death spot"): a future builder should look at the class-407 leader's death spot only (plus the pack's ground around it).
