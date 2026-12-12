# prnext7 scope: when does a vendor's stock refresh? 2026-12-11

> status: scope only, docs only (card prnext7). No oracle, game, emulator or lab-host run. The worker host is the owner's gaming PC (a game process was running at the check), and the decompilation helper checkout the old traces used (`d8_dis.sh`, `d5_callers.sh` cache) is not on this box, so nothing was re-read in the disassembly today. Everything below is quoted from earlier traces and read in the d2d source. Tags: V read, V run, S (earlier trace named), I inferred, U unverified.

## 1. What is known about the flags

Source: docs/probes/fid/fid-stock-oracle.md Q2 (V read, 2026-11-09) and docs/research/prnext3-council-rounds-2026-12-11.md Q3 and D4.

| Item | Address | What | Tag |
|---|---|---|---|
| First-open flag | `FUN_00578b30`, `cmp byte [esi+0x20]` at 0x578bbc | stock made once per NPC per game: `FUN_00576980` at 0x578bcb, then `[+0x20] = 1`. `[+0x21]` does the same for the hire list (classes 0x96, 0x203, 0xc6, 0xfc only) | V read |
| Reader A | 0x579105..0x579116 (function ending 0x579124) | if `[rec+0x23] != 0`: `[+0x20] = 0`, regenerate with `FUN_00576980`, `[+0x20] = 1` | V read |
| Reader B | 0x57949e..0x5794c7 (open-trade path, after `FUN_00578b30` at 0x579475) | if `[rec+0x27] != 0` and the packet's trade flags are set (NPC classes other than 0x96, 0x203, 0xc6): `[rec+7] = 0`, `FUN_00536d10`, `FUN_00576980`, `[+0x20] = 1` | V read |
| Setter of `+0x23` | none found (the only byte store to `[reg+0x23]` is `= 0` at 0x56a12b) | | U |
| Setter of `+0x27` | 0x5b8b17 (function 0x5b8b00) and 0x5bbce7 (inside 0x5bbc00..0x5bbe0e) | see below | V read for the code |

New in this scoping (V read in the council trace, S here): the inline setter 0x5bbce1..0x5bbce7 sits in the Act 3 Council (Travincal) death handler. Its order is: the drop `FUN_00559a30` lands `landed` items, then "record 0x10's data `+0x1c += landed`, `+0x27 = 1`" (prnext3 Q3 step 3, D4). The record is the one `FUN_00543640(unit, 0x10)` returns. The brief's earlier note on 0x5b8b00 says the same shape (find record 0x10, add a delta to `[+0x1c]`, `[+0x27] = 1`).

Inference (I, not read): reader B tests `[rec+0x27]` on the NPC record from `FUN_00535f10`, while the setters write `+0x27` on the record of type 0x10 of a unit. These may be two different structs that share the offset by chance. If record 0x10 is a per-unit "quest/drop counter" record and the NPC record is another type, the two setters have nothing to do with vendors, and the flags are set by nothing in normal play. That would match "no setter of `+0x23` found". What it cannot say is whether record type 0x10 and the NPC record are the same table (U). The one cheap read that settles it: what `FUN_00543640(unit, 0x10)` returns and what `FUN_00535f10` returns (same list or not), plus the callers of 0x5b8b00. Neither was done today.

Other facts: no timer, level-up or party-change trigger was found in the three paths (fid-stock-oracle Q2, "4-minute timer" row, U; the sweep was only for the two flags, so a tick-driven loop elsewhere is not excluded).

## 2. d2d's model (V read, fork checkout, branch palD2D3 worktree, `components/`)

- `game/world/commands.cpp:50..58` `OpenTrade`: gamble tab is generated fresh on every open (`open_gamble`, `rules.hpp:1890`); otherwise `stocks.find(npc)`: found, the kept `Store` is shown again; not found, `open_store` (`game/inventory.hpp:66`) generates it from the proxy seed.
- `commands.cpp:540`: after every deal the store (what the trade left) is written back to `stocks[npc]`. So d2d keeps what you bought and sold; the stock never re-rolls on its own.
- `stocks.clear()` at `game/world/travel.cpp:147` (on a change of act: "its vendors stock anew") and `game/world/setup.cpp:271` (a new game). Hire lists: cleared at `setup.cpp:272`, regenerated on every `OpenHire` (`commands.cpp:64`), and on hire (`commands.cpp:136..138`, `quests/act3.cpp:133..134`).
- Repair refills a throwable stack (`rules.hpp:631`, `751`, `FUN_005761c0`).

Where it may differ (little known):
- D1: game.exe generates once per NPC per game (flag `[+0x20]`); d2d clears the whole `stocks` map on an act change. Does game.exe also clear on an act change? Not read (U). A new act's vendors are other NPCs in any case, so only a return to an old act's town would show it (U).
- D2: flags `+0x23`/`+0x27` regenerate in game.exe if ever set; d2d has no such path. Probably never set in normal play (I above), so equal.
- D3: hire list once per NPC (game.exe) against every open (d2d), merc only (fid-stock-oracle D1, V read both).
- D4: how a bought staple (a potion stack) returns to the shelf. fid-stock-oracle shows generation equal; whether game.exe refills a bought stack at the next open and d2d's `stocks[npc]` write-back keeps it bought down was not compared (U). docs/research/akara-potion-stock-2026-12-03.md calls potions "restocked as a normal vendor stack" (S for the table row, not for the refill rule).

## 3. Trace plan (when allowed)

Native emulator, worker host or any box with the emulator image (no Wine, no Ghidra): about a minute of CPU per run at nice 19. Wine/Ghidra image on the lab game host: only for the Part C live check, and only in the 23:00 to 07:00 EST window with the owner not gaming (check `labrun <lab host> -- pgrep -af 'steamapps|Pixels'` first; it showed a Steam game today).

| Step | What | Where | Cost |
|---|---|---|---|
| A. Read | callers of 0x5b8b00 and 0x5bbcd0 (`d8_callers.sh` style, needs `d5_callers.sh` cache once); the return of `FUN_00543640` for type 0x10 and of `FUN_00535f10`; every store to `[reg+0x23]` and `[reg+0x27]` including word/dword writes and `or`/`mov` forms (the old sweep looked only at `byte ptr [reg+..], 1` forms) | emulator image, disassembly only | S, a few hours; settles "same struct or not" |
| B. Run | `FUN_00578b30` then reader A and reader B at their real entries (same hooks as fid-stock-oracle's `store.py`: record in memory with `[+0x20]`, `[+0x23]`, `[+0x27]` set from the case, `FUN_00576980` hooked to count calls and the seed it consumes). Oracle: number of regenerations and proxy-seed advance per open, for flag combinations 0/1 x 0/1 and NPC class in {0x94 Akara, 0x96, 0x203}. This tells the rule, not the setter | native emulator | M, half a day; reuses `store.py` |
| C. Observe | only if A shows a vendor path sets a flag: lab d2d is no oracle (it has no such path); game.exe under Wine needs the owner's go, a throwaway character, open Akara, buy, close, reopen, `dump` stock | lab game host, night window | one run |
| D. d2d side | `OpenTrade` twice in `test_game` with a purchase between; the expected value comes from B | fork build host | S |

Per `d2-pr-proof-standard`: oracle starts at the real entry, state from the game's own path, independent Opus check before any post.

Total: A is the deciding step (S to M). If A shows the setters are not on the NPC record, D2 closes as "equal" with no run needed. Total about one day of Sonnet agent time, no game host needed unless C.

## 4. What a deviation would mean for the bot's gold (all U)

- If a vendor event (a sale, a purchase, a quest drop) re-rolls stock in game.exe: the bot's potion and gear buys would see a new list after that event, and a plan that waits for an item to appear could get it earlier than in d2d. Gold cost per potion is unchanged (price traces equal), so the income effect would be about which gear is offered, not the potion price. Size: small for potions (a fixed row, same every roll, docs/research/akara-potion-stock-2026-12-03.md), larger for rares sold to the vendor or bought (U).
- If a bought-down stack is refilled at the next open in game.exe but not in d2d (D4): d2d would show scarcer stock than the real game. The bot buys 1 to 2 mana potions per visit (potion-spend proposal, 986 and 1,009 visits), far below a stack, so no effect expected (I).
- If the setters are not vendor-related (the likely reading above): no effect on the bot at all.

## 5. Bot finding (described, not changed)

- B1: the bot reads the vendor list at each visit through the trade panel (internal/town); it does not cache stock across visits (grep of internal/town for "stock" shows reads at open time only; not read line by line today, U). So it is already robust to a re-roll. Check `internal/town/potionact.go` before any change.

## 6. Matrix and upstream notes (proposed text)
- VN05 row: add "flags +0x23/+0x27: setter 0x5bbce7 lies in the Act 3 Council drop handler (record 0x10, prnext3 D4); whether that record is the NPC record is the open question (prnext7 scope)."
- No PR candidate: no differential exists for a second open, and nothing was run.
- Drill (later, lab d2d): not useful for D2 (d2d has no such path); only game.exe can answer it.

## 7. Leak and honesty check
No hostnames, addresses, keys or home paths. Nothing pushed or posted.
