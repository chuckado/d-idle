# Baal kill credit PR: independent verification (2026-12-10)

> status: current, 2026-12-10 (card baalverify, Opus reviewer; docs only, no game, nothing pushed or posted). Subject: fork branch `didle/baal-credit-pr` commit `4bc24d074` (one commit on upstream `953ef361b`) and the draft [docs/upstream/drafts/baal-kill-credit.md](../upstream/drafts/baal-kill-credit.md). Game side: [decomp76](../research/decomp76-baal-unlock-2026-12-10.md).

Tags: **V run** re-run by this verifier on the worker host; **V read** read in the source or the oracle; **S** opinion; **U** not checked.

## Verdict: PASS WITH CHANGES

The deviation is real and the fix is minimal and correct. Three wording and test-fidelity changes (H1 to H3) are needed before posting; none changes the code fix.

## What was re-run (V run)

| Check | Command | Result |
|---|---|---|
| Oracle from the real entry | `tools/emu/d76_run.sh OUT` (entry `FUN_00543a30`, record built by its own init `FUN_0058e500`) | kill 264 cases, 0 mismatches; output identical line for line to the committed `docs/research/data/decomp76-kill.txt`; party, join and diffbox also 0 mismatches |
| d2d before | `git archive 953ef361b` plus only `tests/game/test_baal_kill_credit.cpp` from `4bc24d074`, clang++ Release, target `test_baal_kill_credit` | 6 FAIL rows (Throne hero and town hero, every difficulty: bits [] progression 0), exit 1 |
| d2d after | `git archive 4bc24d074`, same build | 12 of 12 ok, exit 0; 2 gold piles logged, same as before the fix |

Both builds were fresh trees in a scratch directory; the fork checkout was not touched.

## Re-derived from the decomp and the oracle

1. **Claimed game.exe behaviour (V read decomp76 Q2 to Q4, V run oracle).** `FUN_00543a30` -> Eve record slot `+0xc0` = `FUN_0058df20` -> per-player walk `FUN_005537d0` with `0x58dea0` (own level 132, bits 0 and 1 clear -> `FUN_0058dd30`: bits 13 and 0 = 0x2001, progression `max(old, factor x d + 5)`, factor 5 expansion / 4 classic), then the party share, then `0x58dde0` (bit 14 to those without bit 0). The Nightmare unlock is the progression byte only (5 / 10 / 15). The draft states this correctly.
2. **Differential coverage (V read).** Game side covers credited (Chamber) and not credited (Throne 131, Harrogath 109 as killer, Act 1 town as other), bit 0 or bit 1 already held, record shut, three difficulties, expansion and classic, progressions 0..20. The d2d test covers only the 4-hero row (expansion, progression 0, nobody held a bit). "Other difficulty" does not apply: every player of a game shares its difficulty. Dead players: not run on either side (U); the fix does not change how a dead hero on the Chamber is treated.
3. **The d2d change (V read).** Two lines: `in_chamber` becomes a per-player `level_of(player)` test and both passes use `each_in_game` instead of `each_player`. With split levels off, `level_of` returns the turn's level and `elsewhere` is empty, so `each_in_game` visits the same players as `each_player` (`here()` is always true): no change for single player or one-screen co-op. Gold piles (`done_here`), the save, `party_bits_all` and `EveQuest::reward` are untouched. No private paths, hostnames or names in the diff; author is the owner's noreply identity with `Agent: Claude Code`; one topic.

## Findings

| # | Rank | Finding | Evidence | Recommendation |
|---|---|---|---|---|
| H1 | high | The draft and the test header say the oracle rows have "nobody in a party". The rig hooks `FUN_00554630` (party id) to return **1** and stubs `FUN_00540510` (the party walk) to a no-op recorder, so the rows are "party share suppressed", not "no party" | V read `tools/emu/d62_mephisto_death.py` lines 65..66 | Reword both to: "the party walk `FUN_00540510` is stubbed in the oracle, so these rows are the credit without any party share; d2d side: `auto_party` off". A reviewer re-running the rig would otherwise catch it |
| H2 | high | The oracle's "other, town" hero is in **level 1** (Rogue Encampment, Act 1); the test's town hero is in **Harrogath (109)**. The 109 result is covered only by the single-killer row "killer in Harrogath" (bit 14). The table in the draft presents 109 as the same row | V read `d76_baal.py` (`TOWN1 = 1` in the 4-hero case), test file | Either set the test's town hero to the Rogue Encampment (exact match to the row) and keep a Harrogath hero as a fifth, or state in the draft and test which oracle row each hero matches |
| H3 | high | Impact is overstated. With d2d's default `auto_party = true`, partners on the Throne or in Harrogath already get bits 0 and 13 from `party_bits_all` (their act is 5), so the bit-14 pass skips them; and in real split-level play Baal dies on the Chamber's turn, whose `players` are exactly the Chamber heroes, so the credit pass is unchanged. The observable change is bit 14 for un-partied heroes elsewhere and partners outside Act 5 | V read `world.hpp` 387..450 (`each_player`, `each_in_game`, `party_bits_all`, `auto_party`), `tick.cpp` 457..490 (turn layout) | Add one sentence to the PR body: "with autoparty on (the default) Act 5 partners already get bits 0 and 13 from the party share; the change is bit 14 for heroes outside the party or outside Act 5" |
| M1 | medium | The upstream base was not refetched: the fork's `upstream/main` ref equals `953ef361b`, which may be stale | V read `git log upstream/main` | Before posting: fetch, rebase the one commit, rerun the test before and after |
| M2 | medium | The test does not assert the gold pile count or the save, the two side effects the diff could in principle move | V run: both builds log "2 pile(s)" | Optional: count the gold on the ground (2) and `save_due` in the test, to show nothing else changed |
| L1 | low | The test puts all heroes in `players` (the between-turns layout); during a real turn the others are in `elsewhere`. `each_in_game` walks both, so the result is the same | V read | Optional second layout; not required |
| L2 | low | Draft status line still says decomp76 is on `agent/decomp76 until it merges`; it is merged | V read `git log` | Fix the link text |
| L3 | low | Pre-existing, not in this PR: the progression write uses each hero's `active_difficulty()` instead of the game's difficulty (decomp76 D2), the party share's progression byte, and the order of the party share against a second Chamber hero (only matters with parties; oracle did not run it) | V read decomp76 | Keep out of this PR, as the draft already says |

## Edge cases checked

- Multiple players: 4 heroes, 2 credited, 2 bit 14 (V run both sides).
- Hardcore and ladder: `FUN_0058dea0` reads only bits 0/1 and the room's level (decomp76 Q3, V read there; not re-disassembled here); the d2d block reads neither. No difference.
- Killer not in the Chamber: game gives bit 14 (oracle row); d2d after the fix the same by construction (V read), not in the d2d test.
- Hero with no level under split levels (`on_level` null): `level_of` falls back to the turn's level (the Chamber), so credited; game.exe needs a room. Only reachable mid-join (S, U).

## Safe to post?

Yes, under the owner's standing decomp PR approval, once H1 to H3 are applied and M1 is done. Never ping the maintainer.
