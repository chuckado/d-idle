# Healer talk refills stamina in game.exe, not in d2d (decompnext, 2026-12-11)

> status: result, card decompnext. Closes the "designed, not run" status of [prnext6-scope](../research/prnext6-scope-2026-12-11.md). Tags: V read (disassembly of game.exe 1.14d read today), V run (game.exe's own code run under the emulator, answer compared byte for byte with d2d), I inferred, U unverified. Nothing posted, nothing pushed to GitHub. Docs and `tools/emu` only; no game.

## Result

The prnext6 claim holds and is now a differential: game.exe's healer handler `FUN_00578d30` sets life, mana **and stamina** to their maxima when each is below; d2d's `rules::heal` sets only life and mana. 20,006 cases per seed, two seeds:

| | cases that differ (seed 1) | seed 7 |
|---|---|---|
| d2d at upstream base `7d2e71db1` | 11,968 | 11,896 |
| d2d with the one-line fix | 0 | 0 |

The count before equals the number of cases whose stamina is below its maximum (11,968 and 11,896 by `awk`), so the fix removes exactly the stamina deviation and nothing else. After the fix the d2d answer file is byte-identical (`cmp`) to game.exe's (md5 of the seed-1 answer `bd03ec01470b...`, seed 1 cases `0ddec1640b8e...`, seed 7 cases `f4387d17e0d0...`, seed 7 answer `077460af7e67...`, first 12 hex digits). Tag: V run.

## Q1. What game.exe does (V read + V run)

`FUN_00578d30` (0x578d30), ecx = NPC record, edx = player unit, one stack argument (the NPC id):
- 0x578d3c: owner check `FUN_00554d00` must equal the stack argument, else return. V read.
- For life (stat 6, maximum `FUN_00625d10`), mana (stat 8, `FUN_00625d60`), stamina (stat 0xa, `FUN_00625db0`): read the current with `FUN_00625480`; `cmp eax, edi; jae` (unsigned, at 0x578d6c, 0x578d9c, 0x578dce); only when below the maximum: `FUN_00627260` sets it to the maximum, `FUN_00548520` tells the client, changed flag `[ebp-4] = 1`. V read. A value at or above the maximum is left alone (the test case "above_max" returns 30000 for life with max 23296). V run.
- Then the cures (states 2 and 1 via `FUN_006256b0`, curses `FUN_00578c20`, merc and pets through the walker `FUN_00574de0`). Not part of the claim; hooked off in the oracle (V run).
- Last: `cmp [ebp-4], ebx; jne end` then `FUN_00553380(npc, 0xa, 0)`. So the NPC feedback call runs only when something changed (the changed flag equals 1), not when nothing changed. V run (the oracle counts one call for "stamina_low" and none for "full"). This corrects the wording in prnext6-scope Q1 ("if nothing changed it plays the sound").
- Caller list: `FUN_00578e70` calls it for classes 0x94, 0x201, 0xb0, 0xb2, 0x195, 0xff, equal to d2d's `is_healer` (V read both, prnext6-scope).

## Q2. What d2d does (V read, fork checkout at upstream base `7d2e71db1`)
`components/game/world/tick.cpp:805` on a healer talk: `rules::heal(stats)` then `fight.cure(now_ms, false)`. `components/rules/rules.cpp:1537` `heal`: life and mana only (two `std::max` lines). `rules::heal` has one caller (grep). Stamina in d2d is `stats.values[kStamina]` in 256ths, the same unit the oracle uses (the respawn refill test uses the same fields).

## The oracle (V run)
`tools/emu/pn6_heal.py` (this repo, GPL header, same boot as `fr_revive.py`): maps game.exe in the upstream emulator and calls `FUN_00578d30` at its real entry. Real: the entry function, the three maxima getters, the current-value getter, the setter. Hooked (not the claim): owner check (returns the case's id), client update (recorded), poison/freeze getter (no state), curse removal (none), unit walker (no merc or pets), the "changed" feedback (counted). The unit's other stats are zero, so no item raises a maximum (I: a maximum raised by items would pass through the same getters; not exercised). Cases: 6 named rows (full, stamina low, all low, fractions, above max, max zero) plus 20,000 random rows per seed: each current value one of 0, the maximum, uniform below, uniform below rounded to whole points, above the maximum; maxima 256 to 1,048,575 (life) and 0 to 262,143 (mana, stamina), seeds 1 and 7. 20 s of CPU per seed at nice 19.

Where it ran: the shared d2-decomp container, own dir `/data/decompnext/` (load average 15 to 25 from the resident agent during the run, one job at a time, nice 19, ninja `-j3`, one target `test_healer_refill`). Commands (from the container's emulator checkout, env as in imbue-oracle-rerun-2026-12-11): `pn6_heal.py gen 20000 SEED > cases`, `pn6_heal.py game cases > game`, `test_healer_refill --heal-stats cases | grep -E ... > d2d`, `diff game d2d`.

## Deviation list

| # | Rule in game.exe | Rule in d2d | Tag | Differential |
|---|---|---|---|---|
| D1 | healer talk sets stamina to max when below | `rules::heal` leaves stamina | V read both, V run (11,968 and 11,896 cases differ) | yes: `pn6_heal.py` + `test_healer_refill --heal-stats` (fork branch below) |
| D2 | the "changed" feedback `FUN_00553380(npc, 0xa, 0)` plays only when a stat or cure changed something | d2d emits nothing for the NPC on a healer talk (not read beyond tick.cpp:805; the NPC voice may be elsewhere) | I | no: needs the NPC voice path read in d2d; low value |
| D3 | owner check `FUN_00554d00` against the NPC id | no counterpart read | I | not needed (a healer is always the NPC being talked to) |

Not in scope and unchanged: the cure half (poison, freeze, curses, merc, pets) follows `FUN_00578d30` already (prnext6-scope).

## PR candidate: yes (local only)
Private fork remote, branch `didle/healer-stamina-pr`, commit `f339e219c` (one claim, 1 line in `components/rules/rules.cpp`, new test `tests/game/test_healer_refill.cpp` with 106 embedded rows `healer_refill_cases.inc`, `tools/emu/pn6_heal.py` and `pn6_inc.py`), based on upstream `7d2e71db1` (U: the newest upstream main was not fetched; rebase before any post). Test result on the branch: `test_healer_refill` (no args) prints `OK: 106 healer talks leave life, mana and stamina as FUN_00578d30`, rc 0; at the parent it aborts on the first stamina-low row. Whole `test_game` and the other tests were NOT run (only the new target was built); the three risks: another test pinning stamina after a heal (grep: none), a tick test that calls `heal` through the world (grep: none), a CI check on the test list (not run). Needs: a rebase onto upstream main and one full `ctest` run, then the independent Opus verifier with its own harness (standard of the `d2-pr-proof-standard` memory) before the owner decides. Draft PR text below stays here; nothing is posted.

Draft title: "A healer's talk also refills stamina to its maximum".
Body: game.exe's healer handler FUN_00578d30 sets life, mana and stamina to their maxima when below (0x578d6c, 0x578d9c, 0x578dce); `rules::heal` set two. The oracle runs FUN_00578d30 itself: 11,968 of 20,006 random cases differed before (stamina), 0 after, for two seeds. One line plus `tests/game/test_healer_refill.cpp`.

## Effect on the bot (I)
Small, as prnext6-scope sized it: at most one stamina bar per healer visit, a few seconds of walking at the bot's run policy (`internal/d2dinput/run.go:27`, on at 25 percent, off below 8). Value: a clean parity claim, not XP per hour.

## Bot findings
- B1: the bot never relies on a healer's stamina (`internal/town` has no stamina reference; `internal/bot/observe.go` only reports it in the minute line). If the fix lands in d2d, the run policy at `internal/d2dinput/run.go:27` already copes; no change. Nothing to change today. Tag I (grep only).
- B2: [potion-open-questions-2026-12-11.md](potion-open-questions-2026-12-11.md) section 2 ("Akara's free heal restores mana", verified from logs) is correct for mana; game.exe also refills stamina, d2d today does not (this doc). Proposed edit: add one sentence "game.exe also refills stamina (healer-stamina-2026-12-11.md); d2d did not until the fork fix."

## Drill recipe (lab d2d; writing only, no game run)
Per docs/forkcheats.md and docs/forkdbg.md, on the lab binary with a throwaway character: set stamina to 0 with the cheat verb (SETUP), `dump stats` (expect stamina 0), `interact` the healer (Akara), `dump stats` again: today expect stamina still 0 (confirms D1 live, U), after the fork fix expect max stamina. Run once on the lab binary of the unfixed build, once on a fix build. Use Akara and one other healer (Atma or Fara) to confirm the NPC list.

## Matrix cell updates (proposed text)
- Fidelity matrix, vendors/NPC row HE01 (prnext6-scope section 7): replace "Differential: designed, not run" with "Differential run 2026-12-11: 11,968 of 20,006 cases differ at d2d upstream base 7d2e71db1 (seed 1; 11,896 seed 7), 0 with the one-line fix; fork branch didle/healer-stamina-pr (healer-stamina-2026-12-11.md). V run."
- prnext6-scope Q1 wording: the NPC feedback call happens when something changed, not when nothing changed (this doc, Q1).

## What stays open
U: current upstream main not fetched; items raising the maxima not exercised; D2 (NPC feedback) unread on the d2d side. Next after this by value: the vendor stock flags `+0x23`/`+0x27` (prnext7-scope; read the callers of 0x5b8b00 and the types behind `FUN_00543640(unit, 0x10)` and `FUN_00535f10` first).

## Missing glossary term
None needed.

## Leak check
No hostnames, addresses, home paths or keys (the container and the private remote are named by role).
