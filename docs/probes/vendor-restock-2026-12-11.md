# Vendor stock restock rule: game.exe 1.14d against d2d (decompnext2, 2026-12-11)

> status: result, docs and a tools/emu script only (card decompnext2). Closes the open items "setter of `+0x23` / `+0x27`" and "no timer found" of [fid-stock-oracle](fid/fid-stock-oracle.md) Q2 and of [prnext7 scope](../research/prnext7-vendor-refresh-scope-2026-12-11.md) section 1, which are both **wrong or stale in what they call unknown**. Result: **clean for single player, no PR candidate.** Tags: V read (disassembly of game.exe 1.14d, whole-binary listing from the emulator image's `disasm.py --all`), V run (game.exe's own FUN_00537230 run under Unicorn, 640 cases, committed `tools/emu/dp2_restock.expect`), I inferred, U unverified. Nothing pushed or posted; no game, no d2d build.

## Result in four lines

1. A vendor's stock is re-rolled when the **last player leaves its town** (V read + V run) and, only when other players stay, by a **4 minute timer** (0x3a980 ms, V read + V run). The earlier "no timer" and "no setter of `+0x27`" statements were sweeps for `byte ptr [reg+0x27], 1` and missed it: the store is `mov byte ptr [esi], dl` with `esi = entry + 0x27`.
2. d2d's `World::leave_town` (`stocks.clear()` when the party leaves a town; upstream main, `components/game/world/travel.cpp:293..308`) is the same rule for a single player: the player is the only one, so game.exe takes its "alone" branch (V read).
3. The two `+0x27` stores found earlier (0x5b8b17, 0x5bbce7) belong to the Act 3 quest record 0x10, a different struct (V read): they are not vendor flags.
4. So: no d2d deviation for the bot's play; D1..D3 below are multiplayer or order-only. No PR candidate.

## Q1. What is an NPC entry and which table? (V read)

- The vendor "record" is an entry of the proxy table at `[game + 0x1d24]` (header: `[0]` count, `[4]` entries, `[8]`/`[0xc]` the proxy seed pair). `FUN_00535ea0` finds an entry by NPC class id: it scans up to 0x40 entries of 0x44 bytes (`cmp [esi + idx*0x44], edx`); `FUN_00535f10(game, unit)` is the same keyed on `[unit + 4]`. V read, 0x535ea0..0x535f24.
- Table builder (loop 0x536160..0x5363f8, per class row of the data table at 0x731184/0x731188): `+0x00` class id, `+0x04` a seed from `FUN_0063abd0`, `+0x1c` = 0, `+0x20..0x21` zeroed (stock made / hire made), `+0x22` act byte (`[row+5]`), **`+0x23` = `[row+4]`: a static "vendor" flag from the data table** (the compare `cmp cl, 1` at 0x53622c selects the vendor classes, whose list sets are built by `FUN_00535fb0`), `+0x27` = 0, `+0x28` = 0. So `+0x23` is not a restock flag (my earlier reading and prnext7's "no setter" were wrong: the writer is the table builder, 0x53622f).
- `FUN_00579430` (the NPC interact / open-trade entry, 0x579430..): finds the entry (`FUN_00535f10`), sets **`[entry+0x1c] = 1`** (0x579465: "this NPC was interacted with") and `[entry+0x40] = unit id` (0x579472), then `FUN_00578b30` (makes the stock once, flag `+0x20`, as in fid-stock-oracle Q2). Then for classes other than 0x96/0x203/0xc6, with the packet's trade flag set and the "last" argument zero: if `[entry+0x27] != 0` it clears `+0x27` (0x5794af), `FUN_00536d10` (reset) and `FUN_00576980` (new stock), `+0x20 = 1`. V read, 0x579430..0x5794c7.
- `FUN_00536d10(game, entry)`: `FUN_00536580` (frees the stock lists), `+0x20 = 0`, `+0x28 = 0`, and a **new entry seed** `[+4] = FUN_0063abd0(...)`. V read, 0x536d10..0x536d45.
- Reader "A" (0x579090..0x579124, tests `+0x23`, regenerates): it reads the global `[0x88cac4]` (set at 0x578e85 by the NPC talk dispatch), is guarded by a vendor flag, and **has no caller and no data reference** in the binary (call/jmp sweep of the listing and a scan of every section for the dword 0x579090 both empty): dead or unreachable (I). It is not a runtime path.

## Q2. Who sets `+0x27`, and when does a stock reset? FUN_00537230 (V read, V run)

`FUN_00537230(game, act, alone)` (stdcall, ret 0xc, 0x537230..0x537336) walks the 0x44-byte entries (`esi = entry + 0x27`). It acts only on an entry with **`+0x1c == 1`, `+0x20 == 1`, `+0x22 == act`, `+0x23 == 1`** (0x53726c..0x53729b). Then:

| `alone` | NPC unit (`[entry+0x40]` by `FUN_00552f60`) | action | address |
|---|---|---|---|
| 1 | not found, or its class `[unit+4]` differs from `[entry+0]` | free the stock (`FUN_00536580`), `+0x20 = 0`, `+0x28 = 0`, new seed | 0x5372e4..0x537305 |
| 1 | found, nobody on its interaction list (`FUN_00535e80`, `FUN_00572da0` counts live nodes of `[unit+0x14]+0x30`) | `FUN_00536d10`: reset now (free, `+0x20 = 0`, new seed) | 0x5372c0..0x5372dd |
| 1 | found, someone interacting | `[entry+0x27] = 1` (reset at that NPC's next open, reader B above) | 0x5372df |
| 0 | any | if `now > [entry+0x28] + 0x3a980` (**240,000 ms = 4 minutes**): `[entry+0x27] = 1`, `[entry+0x28] = now` | 0x537307..0x537316 |

Callers: `FUN_00537340(from, to)` for each town act (from `FUN_005380d0`, the level-change handler, 0x538191, and `FUN_0053af40`), with `alone` = "no player is left in the level being left": the callback `FUN_00536820` counts players whose room's level equals the left level (`FUN_005538d0` walks them), `alone = (count == 0)`, 0x53738b. And `FUN_00537580` (called from the player-removal routine `FUN_00539da0`, 0x53a07f), which subtracts the leaving player first. The player's room is already the new room when `FUN_00537340` runs (0x538107 reads `FUN_00620bb0(player)` before the call; I, not run). So a single player leaving a town is always `alone = 1`.

**V run** (`tools/emu/dp2_restock.py`, expect file `tools/emu/dp2_restock.expect`, 640 lines): game.exe's own FUN_00537230 at its real entry over a synthetic table, hooks only the unit lookup, the three stock functions (recorded) and GetTickCount. The 2 x 2 x 2 x 2 x 2 x 5 x 2 x 2 grid of (`+0x1c`, `+0x20`, act match, `+0x23`, `+0x27`, unit state, alone, clock past the 4 minutes) gives: **600 of 600 ungated cases do nothing**; of the 40 gated cases the actions are exactly the table above (8 free+seed, 8 reset, the rest flag or nothing; the `late` flag decides the timer and nothing else; `now == stamp + 0x3a980` does not fire, `+1` does). Reproduce: `python3 dp2_restock.py > g.txt; cmp g.txt dp2_restock.expect` from `tools/emu` (about 6 s, 1 job, nice 19, on the d2-decomp container).

## Q3. What does d2d do? (V read, upstream main in the container checkout)

- `World::leave_town(from)` (`components/game/world/travel.cpp:303..308`, comment cites FUN_005380d0 / FUN_00537340 / FUN_00537230 / FUN_00536d10 / FUN_00536580): when the party leaves one of the five towns and none is left in it: `stocks.clear()`, `kept_gambles.clear()`, each player's open store dropped. Stock is rolled anew at the next opening (`commands.cpp:201`). The comment already says the 4-minute restock "doesn't come up" because the party always leaves together. **That matches the `alone` row above (V read both sides, V run for game.exe).**
- Our checkout used by the earlier docs (`palD2D3`, `travel.cpp:147`) cleared stocks on an act change only: prnext7 section 2 D1 describes a stale tree. Whether the newest upstream is as above was not fetched (U): rebase before any claim.

## Deviations (d2d against game.exe)

| id | rule, game.exe | rule, d2d | tag | differential |
|---|---|---|---|---|
| D1 | multiplayer: a town left while others stay never resets; the 4 minute timer sets `+0x27` and the next open re-rolls | no multiplayer, no timer | V read + V run (game side) | n/a for single player. Could be built with the same script: add a second player to the left level's list; d2d has no such state |
| D2 | the reset only touches entries with `+0x1c == 1`, `+0x20 == 1`, matching act, vendor flag; a stock made at the first **interaction** (talk), not only at the trade open (`+0x1c` set before `FUN_00578b30`) | `stocks` holds a vendor only after a trade opened; `clear()` takes all of them | V read both | outcome equal for a single player (the map only ever holds vendors of the town the player is leaving, all gated true). Order only: if d2d rolls the stock at trade open and game.exe at the first talk, the draws on the shared game seed (`make_store_item`) happen at different moments, so the same game seed gives different affixes; the per-vendor seed `[+4]` is independent (U) |
| D3 | a reset draws a new entry seed `FUN_0063abd0` immediately (idle NPC, unit gone) or at the next open (NPC busy) | one rule, at the next open | V read game side; draw consumer U | needs `FUN_0063abd0` read (does it consume the game seed?) |

None changes what the bot can buy in a way a drill could see: stock persists inside a town visit and is new after a trip outside, in both.

## Bot findings (described, not changed)

- B1: nothing in `internal/` assumes the stock persists across a trip or re-rolls on a timer (grep for restock/re-roll/refresh of vendor stock finds only potion-restock trip logic, `internal/bot/goal.go:264,474`; a full audit was not done, U). So the earlier fid-stock-oracle B1 caution ("re-read the vendor list") applies exactly like this: re-read after every trip out of town, not after a wait inside town.
- B2: the bot standing in town for more than 4 minutes does not change a single-player vendor's stock (V read: the timer is the `alone = 0` branch). A plan that waits in town for "a new stock" gets nothing; the trip outside is the only trigger.

## PR candidate

No PR candidate: d2d's `leave_town` already matches game.exe for a single player, and a multiplayer timer has no place in d2d. Nothing to build.

## Drill recipe (U; lab d2d, fork verbs; not run)

Lab binary and verbs: docs/d2d-fork.md, docs/forkcheats.md, docs/forkdbg.md. Throwaway character in Act 1 town (log in the test-characters table).
1. `interact` Akara, open trade, `dump` her stock A, buy one healing potion, close. Reopen, `dump`: expect A minus the purchase (permanent items stay). Expect the same after waiting 5 minutes in town (D1: no timer in single player).
2. Walk out of the town gate into Blood Moor and back, open Akara, `dump`: expect a new stock B (differs from A in the non-permanent rows). Compare with the Charsi stock before and after the same trip: both re-rolled, a vendor never opened (Gheed) shows no change in `dump`, it was never made.
3. Talk to Charsi without opening trade (quest line), then trip out and in, open trade: stock exists for the first time (D2: game.exe made it at the first talk; d2d at the open) and nothing to compare except the seed order. Skip unless D2's order claim needs checking.
Expect-lines go in the card result only after a run.

## Matrix cell updates (proposed text)

- VN05 (fidelity-matrix.md): "Stock refresh rule read: re-rolled when the last player leaves the town (FUN_00537230 via FUN_005380d0, `+0x1c`, `+0x20`, act, vendor flag gate); a 4-minute timer (0x3a980 ms) only when other players stay. d2d `leave_town` equals it for a single player (V read both, V run game side: 640 cases, tools/emu/dp2_restock.py). Multiplayer timer not modeled in d2d (D1). Live stock check: not run (U)."
- fid-stock-oracle.md Q2 / D2 and prnext7 sections 1-2: replace "setter of `+0x23`/`+0x27` not found, no timer found" by this doc's Q1/Q2 (`+0x23` is the table builder's vendor flag at 0x53622f; `+0x27` is set at 0x5372df and 0x537314; the 0x5b8b17 / 0x5bbce7 stores are the Act 3 quest record's struct); fid-stock-oracle's table rows "second open keeps stock: equal if those flags are never set" becomes "equal in single player, flags are set only by the restock rule".

## Dead ends

- Sweeping only `mov byte ptr [reg + 0x27], 1`, the way the earlier traces did: the real stores use an aliased base (`esi = entry + 0x27`, `edi = entry + 0x20` then `[edi + 7]`). Sweep every store shape and every base, then group by function.
- The `+0x27` stores at 0x5b8b17 / 0x5bbce7: found and named by the earlier traces, but their record comes from `FUN_00543640(game, 0x10)`, the quest record list at `[game + 0x10f4]` (0xf8-byte records, built at 0x545d80..0x545ef1 from a 37-row table at 0x731510; type 0x10 is row 19, init `FUN_005bda30`, Act 3, which allocates a 0xb0-byte struct at `[rec+0x18]`), not the NPC table at `[game + 0x1d24]` (0x44-byte entries). Same offsets, different structs (V read).

## What was not done

- A d2d-side run: not needed (the rule is equal, no after/before to measure).
- The room of the player at the moment `FUN_00537340` runs (I, read at 0x538107 only), and any caller of `FUN_0053af40` beyond its call to 0x537340 (not read).
- A live game.exe or lab-d2d stock observation (drill recipe above).

## Load and cost

One 6 s emulator job, nice 19, own directory on the d2-decomp container; no other file of the container touched. Missing glossary term for the report: "restock rule" (vendor stock re-roll on town exit).
