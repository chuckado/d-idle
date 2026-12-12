# Draft (local, NOT posted): "Meshif's boat lands the hero at Lut Gholein's spawn index 5, as FUN_00579d60 asks"

> status: r2, the independent verifier's three changes applied (card meshfix, task 53102); re-verify pending. Branch `didle/meshif-arrival-pr` on the private fork remote, two commits on upstream `953ef361b`: oracle and test `57163836d`, claim `183fa8313` (both authored under the owner's GitHub noreply identity with the trailer `Agent: Claude Code`; r1 was `9d05d5a75` and `3cbed021d`). Trace and the attack list: [../../research/pn-meshif-boat-landing-2026-12-10.md](../../research/pn-meshif-boat-landing-2026-12-10.md). Verification: `docs/probes/meshif-pr-verification-2026-12-10.md` (branch agent/meshverify). Nothing here is posted.

> POSTED 2026-12-10 as https://github.com/psi29a/d2decomped/pull/1042 (head shatteredeagle:didle/meshif-arrival-pr, tip 183fa8313, on upstream 953ef361b, no rebase). Watch it each tick; never reply unasked.

PR title: `Meshif's boat lands the hero at Lut Gholein's spawn index 5, as FUN_00579d60 asks`

## What changes

`World::deal`'s Meshif (Kurast Docks, hcIdx 0x108) arm took the hero to `Level::start` of Lut Gholein, the start of spawn group 0 (the south gate), the spot Warriv's caravan uses. game.exe's `FUN_00579d60` calls `FUN_0054b830(0x28, 5)` for that NPC (`0x57a743..0x57a756`); `FUN_0061b060` turns index 5 into the tile of the DS1's special 31, which in Lut Gholein is the harbour (tile 41,11; the south gate is index 0 at tile 30,40). The arm now uses `spawn_at[5]` and falls back to `start`, the way the Warriv Act 2 arm four lines below already does. The comment above the arm said `FUN_0054b830(0x28, 0)`; the call pushes 5, and the comment is corrected in the same diff. One source file, 6 added and 2 removed lines.

## Evidence

| Address | What it shows |
|---|---|
| `FUN_00579d60` `0x57a743..0x57a756` | class 0x108: `push 5 / push 0x28 / call FUN_0054b830`; class 0x9b pushes `0 / 0x28`, class 0xaf pushes `5 / 1` |
| `FUN_0054b830` `0x54b901..0x54b90b`, `FUN_0053aec0` `0x53af37..0x53af4f`, `FUN_0053acc0` `0x53ad73..0x53ad87` | a hero in Kurast Docks (act 3) taking the boat to act 2 goes through the act-change arm of `FUN_0053aec0` (the player's act, byte `+0x1ac` of the client block, differs from the destination's); that arm hands the index unchanged to `FUN_0061b060` |
| `FUN_0061b060` / `FUN_0066ac40` / `0x667d09` | index to a spawn entry of the level (special 30 + n gives n, 31 + n gives 5 + n), the tile `*5+3`, the nearest free subtile |

Counted differential (V run, the worker host; tree = upstream `953ef361b` plus the branch): `tools/emu/act_hop_landing.py CLASS SRCLEVEL DESTLEVEL SEEDS` runs game.exe's real 0x38 packet path (`FUN_0054d750` through `FUN_0053aec0` and the act-change arm `FUN_0053acc0` to `FUN_0061b060` and the arm's own free-spot search `FUN_0064e7e0`) on game.exe's own DRLG level with every room up, the player standing in the source town, and prints where the hero is put, level-relative subtiles; `tests/game/test_act_hop_landing.cpp` runs the real `World::deal(cmd::Caravan{npc})` on a `World` built from the real data for the same seeds.

| 48 rows (16 seeds; Warriv Act 1, Warriv Act 2, Meshif Act 3) | differ |
|---|---|
| parent plus the test | **16** (all Meshif: game.exe 208,58, d2d arrived 153,203, on every seed; the 32 Warriv rows equal) |
| claim | **0** |

The Warriv Act 2 rows include a camp variant (133,123) that only some seeds produce; d2d already matches it.

## How to re-check

The test needs the game data. Without `D2_MPQ_DIR` and `D2_PATCH_INSTALLER` it prints `SKIP` and exits 0, which tested nothing and is not a pass. Set `D2_REQUIRE_DATA=1` and the same case fails.

```sh
python3 tools/pr_guard.py upstream/main HEAD
cmake --build build --target test_act_hop_landing
export D2_MPQ_DIR=<directory with d2data.mpq> D2_PATCH_INSTALLER=<the 1.14d patch installer> D2_REQUIRE_DATA=1
build/tests/test_act_hop_landing tools/emu/act_hop_landing.expect   # expect: mismatches 0 of 48
```

`tools/emu/act_hop_landing.expect` is the oracle's committed output. To regenerate it (needs game.exe and the emulator image, see `tools/emu`):

```sh
cd tools/emu && uv sync
for a in "264 75 40" "175 40 1" "155 1 40"; do uv run python act_hop_landing.py $a 1 2 3 5 7 11 23 82 4 9 13 42 100 777 31337 65535 | grep '^expect'; done > /tmp/expect.txt
```

(class, level the hero stands in, level it arrives in.) At the parent plus the test the same run prints `mismatches 16 of 48`.

## Limits (said plainly)

- The oracle runs the act-change arm natively (`FUN_0053aec0` to `FUN_0053acc0`, with the player data and client block native and the player's act set to the source town's act). It stubs, and records, the player's room and level (`FUN_00620bb0`, `FUN_0061a1b0`), `FUN_00537340` (leaving the old act), the unit's room link and unlink `FUN_00650be0` (its second call's coordinates are the landing), and the act bookkeeping and sound calls listed in the oracle's header. Quest words are all 0xff; 200 random sets on 6 seeds give the same landing for Meshif.
- The two comparands are the free subtile `FUN_0061b060` returns and the hero's subtile after `arrive`, on a level with no other unit; nearest-free ordering against a populated town is not part of this claim (unverified).
- Live game: not verified. The two-player case is not run. Two other hops (`FUN_00579d60` classes 0x208 and 0x16f) were read but are not part of this PR.

## How this could be wrong (the verifier attacks first)

1. A populated Lut Gholein: an NPC or object standing on the harbour tile would add a nearest-free step that the oracle does not have (unverified; both comparands are on an empty level).
2. The oracle's hand-set state: the player's room and level are stubbed and the quest words fixed; Meshif A3 has no quest gate, and the random-words run did not change the landing.
3. d2d's level for a seed against game.exe's: the landing equals on 16 seeds, including three camp variants of the Warriv rows.
4. The Kurast Docks Meshif is looked up by `hc_idx == 264` in the real level; check that this is the NPC the client's click sends.
