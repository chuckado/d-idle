# POSTED as psi29a/d2decomped#1041 on 2026-12-10 (head shatteredeagle:didle/baal-credit-pr, commit 18e00ac49). Watch CodeRabbit on it. Original draft heading follows.

# Draft (local, NOT posted): "Baal's credit goes by each hero's own level (FUN_0058dea0)"

> status: r2, reviewer changes H1 to H3 and M1 applied, ready for the re-verify (2026-12-10; review: docs/probes/baal-credit-pr-verification-2026-12-10.md). Branch `didle/baal-credit-pr` on the private fork remote, commit `18e00ac49`, ONE commit on upstream main `953ef361b` (upstream refetched 2026-12-10: main is still `953ef361b`, so the rebase is a no-op). Method: decomp76 (docs/research/decomp76-baal-unlock-2026-12-10.md) (game.exe side, V run) and the card baalpr (d2d side, V run). Nothing here is posted.

PR title: `Baal's credit goes by each hero's own level, not the level of the kill`

## What changes

One block in `components/game/world/quests/act5.cpp` (Baal's death, `World::act5_kill`) plus one test. game.exe's Eve of Destruction death slot `FUN_0058df20` walks **every player of the game**: `FUN_0058dea0` gives quest word 40 bits 13 and 0 and the progression byte (`FUN_00538680`) to those whose **own** level is 132 (the Chamber); `FUN_0058dde0` gives bit 14 to everyone else without bit 0. d2d computed `in_chamber` once from the level of the kill and walked only the heroes on the level of the current turn (`each_player` keeps the `here()` ones), so with split levels (a LAN joiner who travels alone) a hero on the Throne (131) or in town at Baal's death got nothing instead of bit 14. With `auto_party` on (the default), partners in Act 5 already get bits 0 and 13 from the party share, so the change is bit 14 for heroes outside the party or outside Act 5 (the credit itself, bits 13 and 0 and the progression byte, stays with the Chamber heroes).

The fix walks `each_in_game` (every hero, any level) and tests `level_of(player)->id == kChamber` in both passes. With one level (no split levels) `level_of` is the level of the turn, so single player and shared-screen co-op do not change. The party share (`party_bits_all`), the gold piles and the save are untouched.

## Evidence from game.exe 1.14d

| Address | What it shows |
|---|---|
| `FUN_00543a30` | the monster-died event: walks the unit's quest records, calls slot `+0xc0` |
| `FUN_0058df20` | Baal's record: runs the per-player walk `FUN_005537d0` with the four callbacks, then gold, then the save |
| `FUN_0058dea0` | per player: bit 0 clear, the player's room's level is `0x84` (132), bits 0 and 1 clear -> `FUN_0058dd30` (bits 13 and 0, progression) |
| `FUN_0058dde0` | per player without bit 0: bit 14 |

## Differential (V run, game.exe's own code under the emulator vs the d2d test)

Game side: `tools/emu/d76_baal.py kill` starts at `FUN_00543a30` with the record built by `FUN_0058e500`, 264 cases, 0 mismatches against the rule read beforehand (`docs/research/data/decomp76-kill.txt`). The row this PR is about, "killer in the Chamber, other heroes in the Chamber / Throne / town" (expansion character; the oracle stubs the party walk `FUN_00540510` and returns a constant party id, so these rows are the credit without any party share):

| difficulty | killer | other, Chamber | other, Throne | other, town | progression (killer, Chamber, Throne, town) |
|---|---|---|---|---|---|
| Normal | 0, 13 | 0, 13 | 14 | 14 | 5, 5, 0, 0 |
| Nightmare | 0, 13 | 0, 13 | 14 | 14 | 10, 10, 0, 0 |
| Hell | 0, 13 | 0, 13 | 14 | 14 | 15, 15, 0, 0 |

d2d side: `tests/game/test_baal_kill_credit.cpp` builds the oracle's four heroes (killer and one in the Chamber, one on the Throne, one in level 1, Rogue Encampment, as the oracle's "other, town" hero) plus a fifth in Harrogath (109), which maps to the oracle row "killer in Harrogath" (bit 14, progression unchanged) applied to a non-killer; `split_levels` on, `auto_party` off, matching the stubbed party walk) and calls `World::act5_kill` with Baal's class and level 132, three difficulties, and compares the quest word 40 bits and the progression byte per hero with the table above.

| | rows that differ from game.exe |
|---|---|
| before the fix (upstream `953ef361b` plus the test) | 9 of 15 (the Throne, Rogue Encampment and Harrogath heroes, every difficulty: d2d bits [], game bits [14]) |
| after the fix | 0 of 15 |

## Reproduce

```
# game side (needs the emulator environment and game.exe; the recorded output is committed)
tools/emu/d76_run.sh OUTDIR          # kill.txt: 0 mismatches expected
# d2d side
git checkout didle/baal-credit-pr    # one commit on upstream main
cmake --build build --target test_baal_kill_credit && build/tests/test_baal_kill_credit
# before: check out only the test file onto upstream main; it prints 9 FAIL rows and exits 1
```

Other tests run after the change (all pass; `test_tyrael_leaves` skips without game data): `test_quest_log_sends_act5`, `test_quest_hooks_split`, `test_party_rewards`, `test_quest_portal_modes`, `test_act5_search`. clang-tidy (`misc-include-cleaner`, identifier length: the "Names and includes" job) on `act5.cpp` and the test: no findings.

## Not in this PR (found on the way)

- **Party partner's progression (U for upstream, V run both sides).** game.exe's party share `FUN_0058dc60` also writes the progression byte (5 x (difficulty + 1)) of a party member in any Act 5 level (decomp76 `party.txt`). d2d's `party_bits_all` sets bits 0 and 13 but not the progression byte: in the earlier four-hero run of the same test with `auto_party` on, the Throne and town (Harrogath) heroes got bits 0 and 13 and progression 0. Separate mechanism (the shared party helper), left for its own PR.
- Gold bound (`1500 + 6000 d .. 2999` vs `FUN_004bc500`'s inclusive upper bound): not run.

## Re-verify (reviewer changes H1 to H3, M1)

Re-run 2026-12-10 on the worker host (clang++ Release, nice 19, one target): `test_baal_kill_credit` before (upstream `953ef361b` act5.cpp plus the new test) 9 FAIL rows, exit 1; after (`18e00ac49`) 15 of 15 ok, exit 0; 2 gold piles logged both ways. `test_quest_log_sends_act5`, `test_quest_hooks_split`, `test_party_rewards`, `test_quest_portal_modes`, `test_act5_search`: exit 0. Commands: `git fetch upstream && git log --oneline -1 upstream/main`; build target `test_baal_kill_credit`; run `tests/test_baal_kill_credit`; for "before" restore `components/game/world/quests/act5.cpp` from `953ef361b` and rebuild.

## Post-ready state (coordinator runs; nothing posted)

Title as above; body = "What changes" to "Risk" of this file, without this section. Branch pushed to the public fork remote `didlegh`/`ghfork` (owner's noreply identity, trailer `Agent: Claude Code`); then `gh pr create --repo psi29a/d2decomped --base main --head shatteredeagle:didle/baal-credit-pr --title "Baal's credit goes by each hero's own level, not the level of the kill" --body-file BODY.md`.

## Risk

Touches the block that writes quest bits and the progression byte to saves. One level: identical (`level_of` returns the turn's level, `each_in_game` visits the same players as `each_player`). Split levels: heroes elsewhere now get bit 14 where they got nothing, as game.exe does.
