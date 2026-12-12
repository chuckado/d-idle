# Gidbinn drop trigger PR candidate: independent verification (2026-12-10)

> status: current (card gidverify, Opus verifier, docs only). Subject: card gidpr (task-50800), draft `docs/upstream/drafts/gidbinn-drop-trigger.md`, verdict `docs/research/gidpr-gidbinn-verdict-2026-12-10.md`, private fork commit `282ba4aef` (branch `didle/gidbinn-pr`). Nothing posted, nothing pushed, the fork was only read.

Tags: **V run** (executed here), **V read** (disassembly or source read here), **D** (game tables), **I** inferred.

## Verdict: FAIL

The PR would move d2d **away** from game.exe. The draft's central claim, "FUN_005b9980 runs for every monster that dies", is false. The oracle that supports it binds quest record 0x11 to every test unit by hand, which game.exe does only for units of MonStats BaseId 407 (`fetish11`, the guardian). The 5 "before" mismatches are artifacts of that fixture. Upstream's `killed(unit_id == guardian)` already matches game.exe for every unit d2d can make. The patch also adds a real bug: a second Gidbinn can drop.

Do not post. Drop the fork branch, or keep only a test that pins the current behaviour (below). The pack size (decomp78 D2) is still a separate candidate.

## Findings

| # | Rank | Finding | Evidence | Tag |
|---|---|---|---|---|
| F1 | blocker | **The death slot runs only for units carrying record 0x11, and only class-407 units carry it.** `FUN_00543a30` returns at once when the dying unit's record list `+0x74` is empty (`543a39 cmp [ebx+0x74],0` / `543a40 je 543b57`). `FUN_005439a0` calls slot `+0xa0+4*event` only for the records in that list (`5439a7 mov esi,[eax+0x74]` .. `5439f9 call eax`). The only bind of record 0x11 anywhere in the exe is `FUN_005b1cf0` at `5b1f67 push 0x11` / `5b1f6d call 5436b0`. That function switches on the class's BaseId (`5b1d29 movsx eax, word [row+2]`, table `0x5b20a4`/`0x5b2060`), and only BaseId **407** reaches `5b1f67` (table decoded here). In MonStats only `fetish11` (407) has BaseId `fetish11`; the minion `fetish3` (143) has BaseId `fetish1` (D). The other 31 callers of the bind `FUN_005436b0` push other ids (5, 0x13, 0x17, 4, 0x1f, 0x22, 0x23, 0x12, 0x20, 6, 2, 8, 9, 0xc, 0xd, 0x16, 0x18), or take the id from a level byte (`545cd0`, which I take to be Levels.txt `Quest`: 0 for level 78, D/I) or from an item's `+0x12a` (`555d82`, items). `FUN_005b1cf0` runs unconditionally in the monster spawn (`5b2edf`). | V read; **V run**: `FUN_005b1cf0` called under the emulator with `FUN_005436b0` hooked binds `0x11` for class 407, nothing for 141 or 143, `0x6` for 156 (Andariel), `0xd, 0x9` for 211 |
| F2 | blocker | **The oracle's fixture causes the claimed deviation.** `d78_gid.py kill` calls `rig.mon(cls, flags, r, uid)`, and `d74_orb.Rig.monster_unit(cls, rec, uid)` writes the record into the unit's `+0x74` list for every kind: champion 141, unique 141, boss class 156 and so on. Those units cannot carry record 0x11 in game.exe (F1), so the rows "champion / flag8 / boss_class / unique_elsewhere / champion_minion drop" describe a state game.exe never reaches. The 40 rows are correct as a model of `FUN_005b9980` alone. They are not correct as a model of "a monster dies". The "oracle starts at the real entry" rule was met in form only: the entry ran, but on an impossible input. | V read (`tools/emu/d78_gid.py` `mon`, `d74_orb.py:179-195`) |
| F3 | blocker | **The patch lets more than one Gidbinn drop.** `BladeQuest::killed(bool flagged)` tests `spawned`, `open` and `flagged`, and none of them changes after a drop (`found = true` and `guardian = -1` are set but not read there). game.exe clears the slot (`5b9a0e mov [esi+0xc0],0`). Upstream relied on `guardian = -1` to make it one-shot. Probe (verifier-only test, not for upstream): a unique then a champion killed through `Fight::killed` give **2 drops**. | V run (`test_gidbinn_twice`, built on `282ba4aef`: "drops after two flagged deaths: 2", exit 1) |
| F4 | high | **The test's d2d-to-oracle mapping is partly invented.** "superunique elsewhere (flags 0x02)" has no oracle row; its 4 rows are I. "ghostly only (flags 0x40)" is built as `Boss::none` and is the same unit as "plain", so it tests nothing. The test labels the unique as 0x02 while the new `deaths.cpp` comment says "a unique 1 \| 8, a superunique also 2". The labels and comments disagree, and in common D2 notation bit 2 is superunique and bit 8 unique. The mask `0xe` covers all three, so the outcome is unchanged, but the flag wording would draw review comments. | V read (`tests/game/test_gidbinn_drop.cpp`, `components/game/fight/deaths.cpp`) |
| F5 | medium | **"Drops g33 at its own spot" is supported by the disassembly only as far as the code is written to the dying unit** (`5b99de mov [ecx+0xb8], 0x20333367`) and `FUN_00559a30(game, unit, 2, &out, 0, -1, 0)` is called once. The stub records the call, so the place of the item on the ground is not shown by the oracle. This was already the case upstream (`loot.put(..., kill.x, kill.y)`), so it is not part of the claim, but the draft states it as V. | V read (`5b99d1..5b99f0`) |
| F6 | medium | **Omitted kinds.** "Leader with flags 0" does not drop in game.exe (`5a0180(unit, 0xe)` false, 407 not a boss row). In d2d the guardian is always `make_boss(..., Boss::unique, ...)`. Upstream `killed(id)` would drop for an unflagged guardian, but d2d never makes one, so leaving the row out hides nothing at d2d level. The leader is flagged by the unique maker (`5a4599 or word [eax+0x16], 2`). | V read |
| F7 | low | **Before/after reproduces as written.** Before (upstream `953ef361b` plus the test with `.id` in place of `.flagged`): 5 of 36 FAIL. After: 0 of 36. `test_gidbinn_altar` passes after. Upstream main is still `953ef361b` (`git ls-remote`), so no rebase was needed. Both trees build (Release, Ninja, the targets above, scratch copies from `git archive`). The numbers are honest. They measure agreement with the F2 fixture, not with game.exe. | V run |
| F8 | low | Scope and hygiene: one commit, 5 files, `Agent:` trailer, no private paths in the diff. A dead `guardian` field stays written but unread. Moot given F1 to F3. | V read |

## Answers to the brief's checks

1. Oracle re-run (`d78_gid.py --exe $GAMEEXE kill`, entry `FUN_00543a30`, 40 cases): **byte-identical** to `docs/research/data/decomp78-kill.txt` (V run). Valid for `FUN_005b9980` given a bound record; invalid as the death-of-any-monster model (F1, F2).
2. Boss kinds: d2d tags champions (`objgroups.cpp:775,782,804,867,872`), uniques (`728,810,881`), superuniques (`742`, `act4.cpp:65`) and minions (`727,747,809,880`). None of that matters, because in game.exe a flag on a non-407 unit never reaches the slot (F1).
3. Before 5/36, after 0/36: confirmed (F7), but against a wrong reference.
4. The stub is faithful to the call (code, once, made flag reset on failure `5b9a1e`). "At its own spot" is not proven by the oracle (F5).
5. Omitted kinds: no hidden deviation at d2d level (F6). Bit 8 alone has no d2d unit, and that is irrelevant after F1.
6. Scope: one topic, minimal. CodeRabbit-proof: no (F3, F4).
7. Build on current upstream: yes (F7).
8. Wording: "for every monster that dies" (draft, commit message, code comments) is false. It is tagged V run, but the run cannot show it (F2).

## What game.exe does (corrected rule)

With record 0x11 open and the pack made, the slot runs when a **class-407 unit** dies. It drops `g33` if that unit is flagged (`+0x16 & 0xe`) or is a MonStats boss row, then clears. The only 407 unit is the guardian made by `FUN_005b9930`, flagged by the unique maker. So the Gidbinn comes from the guardian, as d2d does today (I for "only 407 unit": no level preset or other spawner of 407 was found, decomp78 Q1).

A useful upstream test, if wanted: pin `killed(id)`, the one-shot after a drop, and the "unflagged guardian" row as a comment. No behaviour change is needed.

## Recommended actions

- Do not post the PR. Mark gidpr's verdict and draft superseded with a pointer here (coordinator: those files are owned by gidpr).
- Fix the d78 oracle: bind record 0x11 only through `FUN_005b1cf0` (or only to class 407), and add a "two deaths" case. Re-check decomp74's "record-bound unit" findings use the real bind too.
- Correct decomp78 section 0 item 3, Q3, D1, and bot finding B3 (the pickup can wait at the guardian's death spot).
- The pack size (D2, 3 to 6 against 2 to 7) is still a valid separate candidate. It needs its own d2d-side run.

## Reproduce

```
. $D2_EMU_DIR/env.sh; export D62_EMU=$EMU
$PY tools/emu/d78_gid.py --exe "$GAMEEXE" kill | diff - docs/research/data/decomp78-kill.txt
$PY tools/emu/dc22_dis.py 0x543a30 0x80 ; $PY tools/emu/dc22_dis.py 0x5439a0 0x90 ; $PY tools/emu/dc22_dis.py 0x5b1cf0 0x370
# bind probe: Rig from d78_gid; e.hook(0x5436B0, record (edx, arg0), 1); for cls in 407 141 143 156 211:
#   unit u {type 1, class cls}; s {game, 0, 0, cls}; e.call(0x5B1CF0, ecx=u, regs={"eax": s})
# d2d: git archive 953ef361b and 282ba4aef into two dirs; in the before copy replace `.flagged` with `.id` in
#   tests/game/test_gidbinn_drop.cpp; cmake -G Ninja -DCMAKE_BUILD_TYPE=Release; build test_gidbinn_drop (+ a two-kill test)
```
