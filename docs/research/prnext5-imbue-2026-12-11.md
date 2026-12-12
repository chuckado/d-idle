# prnext5: Charsi's imbue, game.exe FUN_00579d60 vs d2d (2026-12-11)

> status: current, 2026-12-11 (card prnext5). Docs, one emulator oracle under `tools/emu` (prefix `pn5_`) and a LOCAL fork branch; nothing built into this repo, no game run, nothing posted. Fork branch `didle/imbue-diff` (private remote only), tip `35c6cbe61` on upstream `db6d9cb32`, two commits authored under the owner's noreply identity with the trailer `Agent: Claude Code`. Verdict: **PR candidate, not yet verified by an independent reviewer.** Draft: [../upstream/drafts/imbue-staff-mods.md](../upstream/drafts/imbue-staff-mods.md). Survey this follows: [prnext4-radament-search-2026-12-11.md](prnext4-radament-search-2026-12-11.md) section 5 (Gidbinn, Radament, Council, Meshif, Guardian and Baal credit are done and not touched here).

Tags: **V run** game.exe's own code under the emulator (or d2d's compiled code) with the counts given; **V read** disassembly read; **S** another doc's claim; **I** inferred; **U** unverified.

## 0. Answer

1. **Chosen item:** Charsi's imbue (the Tools of the Trade reward, C->S 0x38 kind 0, NPC class 0x9a, `FUN_00579d60`). Why: the bot's Barbarian, Paladin and Assassin legs imbue a weapon or body armor in Act 1 (`internal/task/act1.go:283`, `internal/town/imbue.go:160`), d2d's imbue was written from a read only (upstream `act1-end.md`: "V read"), and the item-generator oracle (`itemgen-oracle.md` section 1) names "gambling and imbue entry points" as not covered.
2. **Verdict: one proven deviation (D1) and a PR candidate.** game.exe sets bit `0x20` of the item-creation record's `+0x80` in the imbue (`0x57a047`); `FUN_005c1260` reads it (`0x5c12af`) and passes the record's item level as the percent add to the class-skill roll `FUN_005c0f90` (V read). d2d rolls every item with an add of 0. So an imbued class item (wand, orb, staff, scepter, katar, class helm or pelt: 107 bases) has more class skills, and higher ones, in game.exe than in d2d.
3. **Differential (V run):** game.exe's `FUN_00579d60` from its first instruction, 1050 imbues of class bases (one seed each, 0 to 1 ethereal, character levels 1 to 99): **816 differ before the fix, 0 after**; 653 of the 816 differ only in the item_singleskill (stat 107) mods, the other 163 differ later in the same line because the extra rolls move the seeds that the tail draws from. Control runs with the fix: 960 imbues of 16 mixed bases 0 differ; `tools/drop-dump imbuable` against `FUN_0062c590` over every base x quality 1..9 x classic/expansion 11,862 cases 0 differ; upstream's own oracles (`drops.py igo` 2,800 items, `drops.py` 3,000 drop rolls) still match.
4. **Everything else in the imbue equals d2d:** record copy, ilvl `player + 4 past 5`, ethereal kept and forced, the quality, the base, the affix ids and values, durability, sockets, seeds after (V run, the 960 + 1050 lines, per field).
5. No bot change (B1, B2).

## 1. Questions answered

### Q1. What does game.exe do from the packet to the new item? (V read, V run in section 3)

| Step | Where (`FUN_00579d60`) | What | Tag |
|---|---|---|---|
| Lookups | `579d83`, `579d92..579ddf` | NPC unit by id (`FUN_00552f60`), a monster with MonStats row flags `+0xd & [0x6ce26c]` and data | V read |
| Kind and class | `579ef6..579f3d` | kind 0 (the only one for Charsi) and NPC class `0x9a` | V read |
| Cursor item | `579f5f..579f77` | `FUN_00578610(player, item id)`: the item must be the cursor item, else status 3 | V read |
| Quest | `579f9c..579fb8` | Tools of the Trade (quest 3) "reward pending" bit via `FUN_00543520` / `FUN_0065c310`; none: status 7 | V read |
| Eligibility | `579fed` | `FUN_0062c590` (quality 1..3, Items `+0xdc` bit 0, not socketed, not a quest item but Wirt's leg, throwable only in an expansion game); none: status 7 | V read; V run (`pn5_imbue.py elig`, 11,862 cases equal d2d's `imbuable`) |
| Record copy | `57a029` | `FUN_00558270(old item)` fills the 0x84-byte creation record: game, ilvl, class, mode, durabilities, item flags, the old item's seed fields | V read; V run (record dump of 7wb, hax: section 3) |
| Flags | `57a02f..57a04a` | record `+0x80 |= 0x20 | (FUN_0062a8d0(item) ? 4 : 2)`: 4 forces ethereal, 2 forbids it, **0x20 is new** | V read |
| Quality, level | `57a0a4..57a0c5` | record `+0x30 = 6`; `FUN_00558200(player)` is the level (at least 1), plus 4 when past 5, into `+0xc` | V read; V run (clvl 1..99) |
| Make | `57a0cb` | `FUN_00558d90(game, &record, 0)`: unit by `FUN_00555230` (two game-seed steps: the unit seed and the own seed), ilvl `FUN_00628220`, flag `0x2000`, then `FUN_00557ab0(record, 1)`, the same maker a drop uses | V read; V run |
| Place | `57a0f9..57a19a` | the old item leaves the cursor, the new one goes to the cursor or, when it cannot, to the floor | V read, hooked in the oracle |
| Quest, reply | `57a1a3..57a1bb` | `FUN_00591790` (bit 0 set, bit 1 clear), reply status 6 | V read, hooked |

### Q2. What does bit 0x20 do? (V read, V run)

`FUN_005c1260` (the finish of every rare, magic, low and superior item; version 0 uses `FUN_005c0d70` and ignores the flag) tests `byte [record + 0x80] & 0x20` at `0x5c12af` and calls `FUN_005c0f90(item, class, ilvl, add)` with `add = record + 0xc` (the ilvl) when set, 0 otherwise (`0x5c12b8`, `0x5c12d1`). In `FUN_005c0f90`:

- count roll (`0x5c0fb0..0x5c1002`): `r = rand(100) + add`; `r > 90` three mods, `r > 70` two, `r > 30` one, else none **only when `add == 0`** (`0x5c0ffa test eax, eax; je`: with an add a zero count becomes one);
- tier roll (`0x5c1065..0x5c10b4`): unchanged by the add;
- level roll (`0x5c11a0..0x5c11e9`, the loop body in the dump above `0x5c1237`): `r = rand(100) + add / 2`, `r >= 90` level 3, `r >= 60` level 2, else the base level (1).

d2d (`components/rules/rules.cpp`, `staff_mods`, upstream `db6d9cb32`): count `roll < 31 ? 0 : roll < 71 ? 1 : roll < 91 ? 2 : 3`, level `roll < 60 ? 1 : roll < 90 ? 2 : 3`, the add fixed at 0 ("A drop's percent add is 0"). That is the add-0 case exactly (V read both; V run: 2,800 igo items and 3,000 drops equal with add 0).

V run of the flag alone, `tools/emu` oracle of upstream (`drops.Oracle.igo` with the record's `+0x80` varied, game seed `0x82f8634a`, Wrist Blade, ilvl 54, rare): flags 0, 2, 4 give `107:275 = 2, 107:279 = 1`; flags 0x20, 0x22, 0x24 give `107:269 = 1, 107:275 = 3, 107:279 = 1`. The imbue handler produced the second (flags 0x22).

Who else sets it: a scan of every `call FUN_00558d90` in game.exe's code (`tools/emu/pn5_scan.py`, 19 call sites, the 400 bytes before each) finds one immediate `0x20` into a record flag: `0x57a047`, the imbue. Callers that load a flag word from a table are U (a drop's `((+0x80 & 0x40) | 0x20) >> 5` in `drops.md` is a quality constant, not this flag).

## 2. Deviations D1.. (d2d vs game.exe)

| # | Rule on each side | Tag | Differential |
|---|---|---|---|
| D1 | Imbue of a class item: game.exe rolls the staff mods with percent add = the record's ilvl (count `rand(100) + ilvl`, a zero count becomes one, level `rand(100) + ilvl / 2`); d2d with add 0 | V run (816 of 1050 differ before, 0 after), V read both | exists, section 3, `pn5_imbue.py diff` against `drop-dump imbue` |
| D2 | Eligibility `FUN_0062c590` vs `rules::imbuable` | V run: 11,862 of 11,862 equal | `pn5_imbue.py elig` |
| D3 | Everything else of the made item (ids, values, ilvl, ethereal, seeds) | V run: 960 mixed-base imbues, 0 differ before and after | `pn5_imbue.py diff 1-960` |
| D4 | The staff-mod percent add on creators other than the imbue | U: none found by the scan (section 1 Q2); a creator that passes the flag in a table is not excluded | build: grep the table writers of the record's `+0x80` in `FUN_0055a550` callers, run `igo` with the found flags |

## 3. Differential and its result (V run)

Game side, `tools/emu/pn5_imbue.py` (run through `tools/emu/pn5_run.sh`; emulator image of `docs/emu-image.md`, upstream's `tools/emu` of the fork checkout for `drops.Oracle` and `drops.Cube`): `FUN_00579d60(ecx game, edx player; kind 0, npc id, item id)` from its first instruction, on a fake game (item version 101, expansion), fake player (level through the stat store, `FUN_006253b0`), fake NPC (class 0x9a), and the old item made by game.exe's own maker (`FUN_00557ab0`, quality normal, no sockets, ethereal or not) off its own seed. Per job: a seed (`s * 0x9E3779B1`), a base, a character level (1 to 99; every third job 1 to 8, which crosses the "past 5" rule), ethereal 0 or 1. Output line: base, quality, ilvl, rare names, class affix, the six affix ids, ethereal, sockets, defence, durability, every modifier, then the unit seed after, the fingerprint and the game seed after. `tools/emu/pn5_imbue.expect` holds 300 of the class-base lines.

d2d side: `tools/drop-dump/drop-dump <mpq dir> imbue` (fork branch commit `fd30f89a5`) calls `rules::imbue_item` on a fresh normal item (`made_quality` for the base) with real tables, the same seed, and prints the same line. A ring or amulet is never normal, so both sides call it refused (the game's `FUN_0062c590` says no, `rules::imbuable` says no).

| class bases, 1050 jobs | differ |
|---|---|
| upstream `db6d9cb32` plus `drop-dump imbue` (fork `fd30f89a5`) | **816** (653 only in item_singleskill) |
| plus the fix (fork `35c6cbe61`) | **0** |

| control | result |
|---|---|
| 960 imbues of 16 mixed bases (weapons, armor, shields, belts), after the fix | 0 differ |
| 480 of the same, before the fix | 24 differ, all Wrist Blades (the one class base in that list) |
| `FUN_0062c590` vs `rules::imbuable`, every base x quality 1..9 x classic / expansion, 11,862 cases | 0 differ (before and after: the fix does not touch it) |
| `drops.py igo rin,amu,jew,7wb,wnd,ob1,cap 6 60 1-400`, after the fix | 2,800 of 2,800 match |
| `drops.py 1-3000` (drop rolls), after the fix | 3,000 of 3,000 match |
| fork unit tests after the fix: `test_drops` (adds a wand shape test: 181 of 600 drops roll no staff mod, 0 of 600 imbues), `test_classic_items`, `test_cube` | exit 0; `test_game` exits 77 (skip: no game data on this box) |
| `test_drops` against the parent's `rules.cpp` | fails on the new wand assert (`imbued_none == 0`) |

Commands (the worker host, nice 19, each through `tools/agentrun.sh`):

```
FORK=<fork checkout with the drop-dump imbue commit> bash tools/emu/pn5_run.sh pn5_imbue.py diff 1-1050 class
PN5_DROPDUMP=<drop-dump binary before or after the fix> bash tools/emu/pn5_run.sh pn5_imbue.py diff 1-1050 class
bash tools/emu/pn5_run.sh pn5_imbue.py elig x
bash tools/emu/pn5_run.sh pn5_imbue.py classcodes x     # the 107 class bases (FUN_0062bbd0 answers class 0..6)
```

### The record `FUN_00558270` builds (V run)

Called on the old item after the harness made it (a normal Wrist Blade at ilvl 54, a normal Hand Axe, an ethereal Wrist Blade; the dump is the 0x84 bytes at `ecx`/`edx`): `+0x8` game, `+0xc` the old item's ilvl (the handler overwrites it at `0x57a0c5`), `+0x14` the class, `+0x28` word 1 and `+0x2a` word 101 (the item version, `game +0x78`), `+0x2c` 0, `+0x30` the old quality 2, `+0x38`, `+0x3c` the two durability stats, `+0x44` the item flags (0x10 identified, 0x400010 ethereal), `+0x48`, `+0x4c` the old item's fingerprint and seed word, everything else and `+0x80` zero. Nothing in it names an affix, a skill or a seed that the maker reads (`FUN_00558d90` takes `+0x48` into the new unit only when `+0x2c` or its own second argument is non-zero: `0x558e47..0x558e7e`, not taken here), so the fields the new item inherits are the base, the ilvl, the flags and the quality the handler sets.

### What the oracle stubs, and why

Real, from the handler's first instruction: the NPC and class checks, `FUN_0062c590`, `FUN_00558270` (record copy), `FUN_0062a8d0`, `FUN_00558200` (level), the personalization test, `FUN_00558d90`, `FUN_00628220`, `FUN_006280d0` (flags `0x2000`, ethereal), `FUN_00557ab0` with the quality step (the whole rare maker, the class skills, the ethereal and socket tails).
Hooked, with the reason:
- `FUN_00552f60`, `FUN_00578610`, `FUN_00543520`, `FUN_0065c310`, `FUN_00572da0`, `FUN_0055eea0`, `FUN_005761c0`, `FUN_0055fe00`, `FUN_00591790`, `FUN_0053d8d0`: world lookups, the quest bit, cursor and inventory moves, the reply packet (its status byte is read back: 6 done, 7 refused). None writes item content.
- `FUN_00555230`: the unit maker; a fresh item whose unit and own seeds come off the game seed as `FUN_00552df0` / `FUN_00552e90` draw them (the cube oracle's hook, run against 2,800 igo items and the cube rows before). The record is not read by the hook (its flags and ilvl reach the item through `FUN_00558d90` and `FUN_00557ab0`, which are real). U: the real `FUN_00555230` is not run, so a step in it that depends on the record's flags (`+0x80`) would be missed; the one flag-dependent effect found (the staff add) is read in `FUN_005c1260` after the hook, not inside `FUN_00555230`.
- `FUN_00558530`, `FUN_00558580` (stat-timer setup, V read `0x558530..0x558579`), `FUN_00628280` (writes item data `+0x45 = 0xff`, V read), `FUN_00624690`, `FUN_00555600`, `FUN_00560200` (placement, answers "placed"): the cube oracle's stubs. U for `+0x45` (not read inside the item maker by anything found; both oracle and d2d would miss an effect of it).
- The old item's `+0xc8` bit `0x2000000` (expansion flag) is set by the harness as `FUN_00555230` sets it (the throwable test of `FUN_0062c590` reads it).

## 4. Bot findings B1.. (described, not changed)

- **B1** `internal/town/imbue.go:160` (`PickImbue`) scores an imbued rare as "the leveler's flat rare expectation" (`leveler.Candidate` on a rare with its flags cleared): for a class base (a Paladin scepter or shield, a Barbarian helm, an Assassin katar) game.exe's imbue always carries at least one class skill and mostly +2 or +3 (D1: count and level rolls start `ilvl` and `ilvl / 2` higher). The expectation understates class bases, so the weights of `internal/plandata/imbue_slots.go` ("weapon and body armor first", U there) may rank them below what the game gives. Not measured with the bot; the effect on the pick is I.
- **B2** On d2d before the fix the same imbue gave fewer class skills than game.exe's: any bot soak that imbues a class base on d2d under-states the item. With the fork patch (or upstream once merged) the d2d item equals game.exe's.

## 5. PR candidate

Yes, local: fork branch `didle/imbue-diff`, tip `35c6cbe61`, on upstream `db6d9cb32` (pushed to the private remote only). Two commits: `fd30f89a5` (oracle `tools/emu/imbue_oracle.py`, `drop-dump imbue` and `imbuable`, the wand test; 816 of 1050 differ with it on the parent) and `35c6cbe61` (the fix: `kStaffPercent = 0x20` in `item_gen.hpp`, the two roll sites and `imbue_item` in `rules.cpp`; 0 of 1050 differ). Draft text: [../upstream/drafts/imbue-staff-mods.md](../upstream/drafts/imbue-staff-mods.md). **Independent verification not run;** per the proof standard the verifier (d2d-reviewer, own harness) attacks section 3's stubs first (the hooked unit maker, the record copy dump, the `0x20` scan) before the user is asked for a go. Nothing is posted.

## 6. Matrix cell updates (proposed text)

- `docs/research/next-upstream-prs-2026-12-10.md` section 1: add the row "imbue | prnext5 | Charsi's imbue sets creation-record bit 0x20: staff mod count and level rolls get the ilvl (and ilvl / 2) as percent add | V run game FUN_00579d60 vs compiled d2d, 816 of 1050 class-base imbues differ before, 0 after | `components/rules/rules.cpp` `staff_mods`, `imbue_item` | 3 lines + const + test | none | low (single player, class bases only) | PR candidate (prnext5), verification pending".
- `docs/research/itemgen-oracle.md` section 1, "Not hooked or not covered yet": strike "imbue entry points"; add "imbue: pn5_imbue.py (prnext5), the handler from its entry; gamble not covered".
- `docs/research/prnext4-radament-search-2026-12-11.md` section 5: no change (no row there for imbue).
- `docs/act1.md` (imbue row of the quest table, if the planner reads it): "game.exe: an imbued class base always has a class skill (prnext5 Q2); d2d matches only with the fork patch".

## 7. Drill recipe (docs/forkdbg.md, docs/forkcheats.md; not run)

Confirm on the lab binary built from `didle/imbue-diff` against one from upstream `db6d9cb32` (U until run):
1. Fresh Paladin, Normal; complete Tools of the Trade by the quest verbs (`docs/forkcheats.md`, `docs/design/quest-verbs-and-ui-text-2026-12-07.md`), put a normal Scepter (`scp`) in the pack and hand it to Charsi with `imbue <npc> [item]` (`apps/d2d/devctl/verbs.hpp:119`).
2. Repeat with the same `--seed` on both binaries over 20 fresh games; read the made item with the item dump verb.
3. Expected (D1): fixed binary, every imbued scepter has at least one "+n to Paladin skill" and mostly n = 2 or 3 at clvl 8 and up; unfixed, about three in ten have none and the levels are lower. On a base with no class skills (a Hand Axe) both binaries give the same item.

## 8. Not covered, and tests I did not run

- Low and superior old items (the oracle makes normal ones; `FUN_00558270` copies the quality only into a field the maker overwrites with 6); personalized items (the personalization copy is real code but not a row); a two-player game; a classic game (version 0 takes `FUN_005c0d70`, which ignores the flag, V read at `0x5c1298..0x5c12a3`).
- The real `FUN_00555230` (hooked), the floor drop when the pack is full (`57a156..57a19a`, hooked), the quest-state write and the reply packet (status read back only).
- The whole fork `ctest` (only `test_drops`, `test_classic_items`, `test_cube` run; `test_game` skips without game data), `d2d` binary build.
- Independent verification and a live drill.

## 9. Shared-file lines

None needed beyond the generated ones (the card's `result:`).
