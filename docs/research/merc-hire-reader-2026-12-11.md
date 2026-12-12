# Merc hire window reader, game.exe 1.14d and d2d (hirereader, card 56500, 2026-12-11)

> status: research, docs plus one emulator chain under `tools/emu` (prefix `hrr_`). Nothing built in Go, no game run, nothing posted. Brief: how a hire reader could work for BOTH engines (merc spec `docs/research/merc-player-managed-spec-2026-12-10.md` section 5, `docs/research/merc-and-sellprompt-2026-12-10.md`). Earlier traces this builds on: `hire-window-trace.md` (menu gate), `hirereader-trace.md` and `hirereader-design.md` (what d2d dumps, purse differential), `mercstats-trace.md` (offer maths). Tags: **V run** = game.exe's own code run in the emulator and compared byte for byte with an oracle of the reader's own arithmetic (counts given), **V read** = read in the disassembly (address given; never proof for a PR), **D** = MPQ table (hireling.txt of the patched 1.14d stack), **S** = an existing doc or upstream note, **I** inferred, **U** unverified. d2d code is cited by function and file of the private fork checkout (no patches here).

## 0. Answer in eight lines

1. In game.exe the offers are not read from the screen and not stored as numbers: the server sends the list as packets, the client keeps ten 16-byte entries `{u16 name id, u32 seed, in-use}` at `0x7c0c85` (RVA `0x3C0C85`), and the window computes each row ON THE CLIENT from `(name id, seed)` with FUN_006637f0 when it opens. Q1, Q2 (V read, V run).
2. So the reader needs only the ten entries, the seller's act, the difficulty and the player's level. Everything the window shows (level, life, defence, price) AND the hireling Id (hence the aura) is a pure function of those; a table-only model matched game.exe on **15,120 of 15,120 offers** (id, level, life, price, defence; V run, section 3).
3. The entries are filled when the NPC MENU is built (the client asks with packet 0x38 action 3, the server answers 0x4f then up to ten 0x4e), before the player clicks "hire". The reader can scout without opening the window (V read; the live memory value is U).
4. d2d keeps the same data (`HireEntry {name, seed}`, `MercOffer`) and its `menu` verb already prints each shown row's first line "Name - Lvl: n Life: n Def: n Cost: n" with a click point. So `Offers()` erroring on d2d is stale: the numbers are readable today; not readable are the aura (second line, the Id), rows 8 to 10 (scroll) and the seed. Q3, B1.
5. One resolver, two thin adapters: `hirewin.Resolve(table, entries, act, difficulty, clvl)`, a game.exe memory adapter, a d2d adapter (a new fork verb `dump hire` is the exact one; the `menu` text is the fallback without aura). Section 4.
6. Issue the hire with the real input channel only: open the NPC menu, click the "hire" line, click a row (game.exe: hover bands measured by game.exe's own list-box code, 34 px pitch, 7 whole rows); when a merc is owned game.exe asks for a confirmation first (V read), d2d does not (D1). Section 4.3.
7. Main unknown (U): that the `0x7c0c85` list holds the entries at the moment the bot reads (needs a live fixture); second, the confirm box text and clicks when a merc is owned.
8. No d2d deviation that a PR could rest on; no PR candidate.

## 1. Questions answered

### Q1. What does game.exe do from the NPC click to the hire window? (V read, addresses; V run where marked)

| Step | Where | What | Tag |
|---|---|---|---|
| NPC menu table | `0x726c48` (RVA `0x326C48`), built by FUN_004b4830, rewritten by FUN_004b66b0 | Kashya's record gets "hire" (string `0xd45`, handler `0x4b5c60`) only above character level 7 (FUN_004b6410); Greiz, Asheara, Qual-Kehk carry it statically; "Resurrect %s: %d" (`0x1507`) is inserted before "hire" while a dead merc's name is known (`0x725494 != 0xffff`) | S upstream (`npc-menu.md`), `hire-window-trace.md` Q1 |
| Client asks for the list | FUN_004b4830 sends C->S 0x38 `{3, npc id, player id}` for hcIdx `0x96`, `0xc6`, `0xfc`, `0x203`; server FUN_0054bca0 | leads to FUN_00576770 | S upstream (`quests-act1.md`, offer-list paragraph) |
| Server: send the list | FUN_00576770 `SendMercForHireList` (`0x576770..0x576885`) | for seller class `0x96`/`0xc6`/`0xfc`/`0x203` only (`0x57678e..0x5767a8`): state command `0x4f` (`0x5767ae`, FUN_0053b320); rolls the list with FUN_00576070 when the NPC record's `+0x21` byte is clear; then for each entry with offered (`+0xc`) set and hired (`+8`) clear one packet `0x4e`, 7 bytes `4e`, u16 name, u32 seed (`0x57685b..0x576872`, FUN_0053d7b0) | V read, V run (Q2) |
| Client: 0x4f | table `0x711878` (12-byte rows by packet id): `0x4f -> 0x45e3c0 -> jmp 0x4b3290` | zeroes the in-use dword (`+8`) of the ten entries | V read |
| Client: 0x4e | `0x4e -> FUN_0045e3d0` (copies the 7 bytes) `-> FUN_004b3240` | scans the ten entries (`0x7c0c8d`, step `0x10`, to `0x7c0d2d`) for the first with `+8 == 0`; writes `+0` u16 = packet `+1`, `+4` u32 = packet `+3`, `+8` = 1 (`0x4b3264..0x4b3279`) | V read, V run (Q2) |
| The client list | `0x7c0c85 + 16 * i`, i = 0..9 | `+0` u16 name id (an index from the seller's NameFirst), `+4` u32 seed, `+8` in use. Nothing else: no level, price or Id | V read |
| Hire window | FUN_004b5c60: window 490x350 at `((W-490)/2, H/2-0xc3)`, header `0xd24` "Your Gold: %d ..." with stat 14 + stat 15 (`0x4b5d3d..0x4b5d58`), "cancel" `0xd48`, list box FUN_004bf8f0 at `((W-490)/2, H/2-0xa0)`, 490x280, row gap 6, row callback `0x4b3660` | window object `0x7c0d77`, list box `0x7c0d83` | V read |
| Rows | loop `0x4b5e61..0x4b6319`, i = 0..9, skips entries with `+8 == 0` | per entry: FUN_00663750(name) (the act word), FUN_0044dcd0 (difficulty byte), then **FUN_006637f0(seed, act, difficulty, out)** for the local player (stat 12 = level, FUN_00625480); row text `name - Lvl: l  Life: n  Def: n  Cost: n`, under it the hireling's HireDesc (FUN_00663720 of the row's `+0xd2`) | V read, V run (Q2) |
| Row click | callback `0x4b3660` | selected row r -> `[0x7c0c60] = r`, `[0x7c0c64]` = the talking NPC id (`0x7c0d25`). With no merc (`FUN_00478f20(player, 7) == -1` and, in an expansion game, `FUN_00478ee0(player, 7) == 0` and `0x725494 == 0xffff`, `0x4b36a1..0x4b36e5`) it calls FUN_004b1e80; otherwise FUN_004b3610 (`0x4b36ef`) closes the window and opens the confirm box FUN_004b2f50 with mode `[0x7c0d31] = 5` | V read |
| The hire send | FUN_004b1e80 | C->S 0x36 through FUN_004786a0 with the NPC id and the u16 name id of **entry r** (`(r << 4) + 0x7c0c85`, `0x4b1e94`), closes the window, shows the waiting box (string `0xd19`, 60 s timer `0x7c0d53`) | V read |
| Server pays | C->S 0x36 -> FUN_0054bbd0 -> FUN_00577fe0 -> FUN_005770e0; payment FUN_00576d90 (carried gold then stash) | the name must lie in NameFirst..NameLast and its entry be unhired, else refused (lines `0x685`, `0x693`, `0x69a`) | S upstream; the purse V run, `hirereader-trace.md` Q5 (200,000 cases) |

Row r maps to entry r only while the in-use entries are contiguous from 0 (the row loop skips unused ones; the callback indexes entries by row). The server's 0x4f + 0x4e burst always rebuilds them contiguously, and the 0x50 subtype 2 handler FUN_004b3340 only LOOKS UP the entry (`0x4b3340..0x4b3354`, no write), so no hole is expected (U); the reader maps row to entry by in-use order anyway.

### Q2. Is the whole chain reproducible with game.exe's real code? (V run)

`tools/emu/hrr_chain.py` (this card) runs, in the emulator on the real game.exe and the real tables, with nothing set by hand but the inputs (a game seed, the seller class, the character level, the difficulty):

1. FUN_00576770 for the four seller classes, the packet sends recorded (FUN_0053b320 and FUN_0053d7b0 hooked to capture the bytes; FUN_005387c0 and FUN_00535f10 hooked to hand back the test's game and NPC records; FUN_00576070, FUN_00575ff0 and FUN_006564d0 are game.exe's own);
2. the recorded bytes through the client's own handlers (`0x45e3c0`, `0x45e3d0`), then the ten entries read from `0x7c0c85`;
3. per entry FUN_00663750 and FUN_006637f0 (FUN_00625480 hooked to the chosen level, FUN_00463dd0, FUN_0044dcc0 and FUN_0044dcd0 hooked, each V read).

Result: 1,512 cases (3 seeds x 504); every case sends 11 packets (one 0x4f, ten 0x4e) and the client holds exactly ten in-use entries; FUN_00663750 returns the 0-based act 0, 1, 2, 4 for Kashya, Greiz, Asheara, Qual-Kehk (D, hireling.txt Seller 150, 198, 252, 515). Command: `tools/emu/run-on-worker.sh --ttl 900 hrr_run.sh 504` (about 10 s per seed).

### Q3. What does d2d do for the same? (V read of the fork source; S probes)

d2d is a merged client and server, so there is no packet for the list: `World::hire_list(act)` (`components/game/world/commands.cpp`; FUN_00576070 is `rules::hire_entries`, `components/rules/monsters/hire.hpp`) is rolled when the player joins the NPC's talkers (`world/tick.cpp` near line 824, classes Kashya, Greiz, Asheara, Qual-Kehk) and again on `cmd::OpenHire`; `hire_offers(act)` (`MercOffer {id, level, life, str, dex, cost, def, dmg, exp, seed, name}`) is copied into every `View` (`world/view.cpp:320`) and the client builds the window from it in `open_hire_menu` (`apps/d2d/panels/store.cpp:34`): the same text, two lines per row, the same list box (`rules/ui/hire_list.hpp`; S: upstream's `hire_list_box.py` compares it with FUN_004be340 and FUN_004bea50). A row click sends `cmd::Hire{name}` (`apps/d2d/session/update.cpp:967`); the World pays with `rules::hire` (equal to FUN_00576d90, V run, `hirereader-trace.md` Q5). `rules::merc_offer` equals FUN_006637f0 on 108,000 offers (S, `mercstats-trace.md` Q2).

What the control channel shows today:
- `menu` (`apps/d2d/devctl/verbs.hpp:316-337`): after the hire line is clicked, one line per window line and then, for each row SHOWN (from the scroll position), the row's FIRST text line plus a click point inside the row. No second line (HireDesc), no seed, no id; rows past the visible ones only after scrolling. V read.
- `dump merc` (fork patch `d2d.lab5-mercdump`, S `docs/merc-wire.md`) has the hired merc's `type` (the hireling Id), not the offers; `dump` has no `hire` section (V read, `hirereader-trace.md` Q1).
- No verb hires: the `cmd` usage line lists `interact`, `trade`, `buy`, ... and no `hire` (`verbs.hpp:132-135`). The bot hires by clicking (`d2dmerc.Hirer.Hire`, `internal/d2dmerc/hire.go:187`).
- d2d sends `OpenHire` only when the "hire" line is clicked (`update.cpp:1008-1009`); game.exe's client already holds the list when the menu is built (Q1). No gameplay difference (D2).

Why `Offers()` errors: `internal/d2dmerc/d2dmerc.go:59` returns `ErrNoOffers` unconditionally, written when `docs/d2d-probes.md` section 4 believed the rows were screen-only. `d2dmerc.Hirer.Rows` is the slot for a reader and nothing fills it (`cmd/d2bot/mercwire.go:156` builds `&d2dmerc.Hirer{C: c.C}`), so the Hirer refuses every window (`hire.go:88`). The cause is wiring, not the engine.

### Q4. What price can the reader promise? (V run, D)

For Act 2 Normal (Gold 350, band Level 9) the offered prices are 350 (levels up to 9), then 402, 455, 507, 560 ... in steps of 52.5 per level (V run, Greiz offers at clvl 8, 14, 20, 30, 45, 60, 85). `docs/town.md:63` and the merc spec section 1.2 quote a row of "360" that was paid as 350 (gold 20000 to 19650): **360 is not a price the table can produce**, 350 is (clvl 13 offers levels 8..12, so 350, 402, 455 or 507). The "360" is a misread (I); the paid 350 is consistent. Proposed correction in section 8.

## 2. The data the window and the reader depend on (D, hireling.txt, Version 100, Normal)

| Id | Hireling | Act, seller | Gold | band Level | Skills (aura = the second) | HireDesc |
|---|---|---|---|---|---|---|
| 0, 1 | Rogue Scout Fire, Ice | 1, 150 | 100, 150 | 3 | Inner Sight + Fire Arrow / Cold Arrow | `farw`, `carw` |
| 6 | Desert Mercenary Combat | 2, 198 | 350 | 9 | Jab, Prayer | `comb` |
| 7 | Desert Mercenary Defensive | 2, 198 | 350 | 9 | Jab, Defiance | `def` |
| 8 | Desert Mercenary Offensive | 2, 198 | 350 | 9 | Jab, Blessed Aim | `off` |
| 15, 16, 17 | Eastern Sorcerer Fire, Cold, Lightning | 3, 252 | 1000, 1500, 1000 | 15 | Fire Ball; Frozen Armor and Ice Blast; Lightning | `fire`, `cold`, `ltng` |
| 24, 25 | Barbarian | 5, 515 | 9000 | 28 | Bash, Stun | none |

The aura is a function of the Id only. Ids 6, 7, 8 are equal in every number the row shows (life, defence, price) and differ only in the second line (HireDesc) and the Id. A reader of the first line alone cannot choose Defiance; a reader of `(name, seed)` can, because the row pick is the first draw of the seed's generator (section 3, V run). Nightmare and Hell rows exist with other Gold (Rogue 6000/7500 and 12500/14000, S `hire-window-trace.md` Q1.8).

## 3. The reader's arithmetic against game.exe (V run, this card)

`tools/emu/hrr_model.py` is the bot-side resolver in Python from hireling.txt alone (no game.exe, no d2d):

- rows = the Version 100 rows of the seller's act and the difficulty that share the FIRST such row's Level (file order);
- generator `{low = seed, high = 666}`; next: `p = low * 0x6AC690C5 + high; low = p mod 2^32; high = p >> 32`; `rand(n)` = next, then `low & (n-1)` for a power of two, else `low mod n` (the same as d2d's `rules::Rng`, V read `components/rules/rules.hpp:182-197`);
- row = `rows[rand(len(rows))]`; level = `max(2, clvl - 5 + rand(5))`; d = level - row Level;
- life = `max(40, HP + HP/Lvl d)`, price = `max(Gold, Gold (15 d + 100) / 100)`, defence = `max(0, Defense + Def/Lvl d)` (the clamp at 0 was learned from the run: the first draft without it differed on 1,101 of 2,520 offers).

Compared, per offer, with what FUN_006637f0 printed in `hrr_chain.py` for the client's own list (id, level, life, price, defence):

| run | offers | differ |
|---|---|---|
| 3 seeds x 504 cases, 10 offers a case, all four sellers, 3 difficulties, clvl 8, 14, 20, 30, 45, 60, 85 | 15,120 | 0 |
| mutant: price without the `max(Gold, ..)` floor | 5,040 | 2,986 (price) |
| mutant: life floor 30 instead of 40 | 5,040 | 2,125 (life) |
| mutant: generator constant `0x6AC690C4` | 5,040 | 2,900 id, 4,045 level, 2,394 life, 2,466 price, 2,358 defence |

The level draw uses the player's level when the window is built (FUN_00625480, stat 12, at `0x4b5e97`, V read), so the reader resolves with that level; a level-up between the read and the open changes the rows (R3). Not covered: strength, dexterity and damage columns (not needed by the reader; `rules::merc_offer` has them, S 108,000 offers) and the name string.

## 4. The hire window reader: spec

### 4.1 Data structures (package `internal/hirewin`, pure, no engine)

- `Entry {NameID uint16; Seed uint32; InUse bool}`: the ten client entries as stored.
- `Window {Seller int (hcIdx 150, 198, 252, 515); Act int; Difficulty int; Clvl int; Gold int (carried + stash, as the header); Entries []Entry}`.
- `Row {Index int (in-use order); NameID uint16; Seed uint32; HirelingID int; Class int; Aura string; Level, Life, Defense, Price int; Affordable bool}`.
- `Table`: hireling.txt as embedded data (`go:embed` of a JSON generated from the MPQ by a `tools/` script, D): per Version 100 row Id, Class, Act, Difficulty, Level, Seller, Gold, HP, HP/Lvl, Defense, Def/Lvl, Skill1..Skill6, HireDesc. Class and aura by name from the table (build-flexibility rule: no skill literal in Go).
- `Resolve(Table, Window) []Row`: the arithmetic of section 3 (a Go port of `hrr_model.py`; `merc.HireCost` is already the price line, `internal/merc/formulas.go:11-14`). The existing policy type `merc.HireOffer{Row, Name, Class, Aura, Level, Price}` (`internal/merc/types.go:105-112`) gains `ID`, `Life`, `Defense`, `NameID` (additive).
- Cost and affordability: `Row.Affordable = Window.Gold >= Row.Price`; the server pays carried gold first, then the stash (V run), so the purse is carried + stash (B5).

### 4.2 Readers (two adapters, one `Resolve`)

**game.exe (memory, read only).** `internal/mem` `Source.ReadAt` of `0x7c0c85` for 160 bytes gives `Entries`; `[0x7c0d77]` (window object, non-zero while the window is up), `[0x7c0d83]` (list box), `[0x7c0c6b]` (dialog state), `[0x7c0d25]` (the talking NPC's unit id; its class is the seller); the player's stats 12, 14 and 15 from the snapshot the bot already reads; the difficulty the bot already knows. Absolute addresses minus `mem.Base` give the RVAs (`0x3C0C85`, `0x3C0D77`, `0x3C0D83`, `0x3C0C6B`, `0x3C0D25`); build 1.14.3.71 (U for others). All V read; the live content at the moment of the read is U (R1). Reading is allowed (AGENTS.md); nothing is written. Rows map to entries by in-use order.

**d2d (control channel).**
- Exact: a fork verb `dump hire` (private fork, card 3 below; about 80 bytes a row, `[]` when no list) returning per offered entry `{name, seed, id, level, life, def, cost}` from `Town::hire_offers` (S `hirereader-design.md` item 3). The bot then calls the SAME `Resolve` over `(name, seed)` and compares with d2d's printed numbers; a mismatch is a bot or table bug and is logged.
- Fallback with no fork change: parse the `menu` rows (`d2dctl.ParseMenuLine`, `internal/d2dctl/parse.go:310`): level, life, defence, price and the click point of each shown row (up to 7 whole rows). No aura: Prayer cannot be told from Defiance (same numbers). A `menu` change to print the second line too would give HireDesc, but the text is localised; `dump hire` is preferred.

`d2dmerc.Reader.Offers()` becomes `Resolve` over the d2d adapter while the window is open (else `ErrNotOpen`); a `merc.Reader` for game.exe uses the memory adapter. The scouting step of the merc spec section 1.4 (open the window, read, close) can read before the "hire" click on game.exe (Q1) and after it on d2d.

### 4.3 Issue the hire (input channel only; CRUTCH RULE respected)

| Step | game.exe backend | d2d backend |
|---|---|---|
| Go to the seller, open the NPC menu | the existing click on the unit (`MercMenu`, hover then click, `docs/town.md:63`); lines known from the menu table `0x726c48` (S `docs/d2-1.14d-memory.md:203`) | `cmd interact <npc>` and `menu` (existing) |
| Click "hire" (never "resurrect") | by line text (as `hireLine`, `hire.go:75`) | same |
| Read the window | memory adapter | `dump hire` or `menu` |
| Click a row | box `y = H/2 - 0xa0` (140 at 600); row r's first line hover band starts at `y + 16 + 34 r`; click `(400, y + 26 + 34 r)` (V run below) | the row's own click point from `menu` (never a constant) |
| Owned merc: confirm | click the confirm box (FUN_004b2f50 mode 5; text and buttons U) | none (D1) |
| Verify | the purse fell by the price (carried first, then the stash), the merc appears (`dump merc` or the unit table), window flag 0 | same; `state gold=` is carried only (B5) |

Row geometry (V run: upstream's list-box harness `hire_list_box.py game`, which runs FUN_004be340 and FUN_004bea50 with the fields set as the window's constructor sets them: y 140, height `0x118`, gap 6, ten two-line rows, first row 0): **7 whole rows** are shown; the row under the mouse is 0 for y 156..176, 1 for 188..212, 2 for 224..244, 3 for 256..280, 4 for 292..312, 5 for 324..348, 6 for 360..380, 7 for 392..416 (the 8th, partly visible), x anywhere inside the box. Pitch 34 on average. `d2dmerc` uses `hireRowY0 136`, pitch 33 (`hire.go:35-38`): inside the bands for rows 0 to 6 but it drifts and cannot reach row 7. Rows 8 to 10 need scrolling (wheel or the arrows, FUN_004be860, upstream `npc-menu.md`); not needed when the best aura is in the first seven, but the best row may be the eighth to tenth (which input scrolls from outside: U).

A packet instead of a UI click (C->S 0x36 with name id and NPC id) is not offered: it is injection, not the input channel (AGENTS.md).

## 5. Deviations d2d vs game.exe (hire flow only)

| # | Rule | game.exe | d2d | Tag | Differential |
|---|---|---|---|---|---|
| D1 | Row click while a merc is owned (alive, or in an expansion game a dead one with a known name) | a confirm box before 0x36 is sent: `0x4b3660` calls FUN_004b3610 (`0x4b36ef`), FUN_004b2f50 with `[0x7c0d31] = 5` | `list_release` sends `cmd::Hire` at once (`update.cpp:967`); the probe saw a replace with no confirm (`docs/d2d-probes.md` row "Hire while owning a merc") | V read (both); V-d2d probe | not built. Buildable: run `0x4b36a1..0x4b36ef` in the emulator with FUN_00478f20 and FUN_00478ee0 hooked to return -1 or an index, `0x725494` set to `0xffff` or a name, and the expansion byte; oracle = which of `0x4b1e80` and `0x4b3610` is reached; d2d side: `list_release` has no branch. UI only: the server still replaces the merc either way. |
| D2 | When the client holds the list | at menu build (0x38 action 3, then 0x4f and 0x4e) | at the "hire" click (`cmd::OpenHire`, `update.cpp:1008`); the view carries offers always | I | not needed: no gameplay effect; it only decides when a bot may scout. |
| D3 | Rows visible without scrolling | 7 whole, an 8th hoverable (V run) | the same list-box code and tests (S), but `docs/d2d-probes.md` section 1 listed 8 rows at clvl 8 | U | a drill: count the `menu` rows with ten offers (7.3). |

No proven rule deviation: the offer maths, price, purse and list roll equal game.exe (S 108,000 offers, V run 200,000 purse cases, S list). **No PR candidate**: D1 is UI only, no differential harness exists and no mismatch count was measured, so nothing was built in the fork checkout.

## 6. Bot findings (described, not changed)

- **B1** `internal/d2dmerc/d2dmerc.go:59` `Offers()` always returns `ErrNoOffers`; the comments at `d2dmerc.go:23` and `hire.go:54` say d2d cannot read the rows. The `menu` verb prints them (Q3). `docs/merc-wire.md` ("Reader" row, "Verified vs not") repeats it.
- **B2** `internal/d2dmerc/hire.go:35-38,187` the click point is a constant (`400`, `136 + 33 r + 3`, U per its own comment) although d2d's `menu` returns an exact point per row and game.exe's measured bands are `y + 16 + 34 r`. `hireRowCount = 7` makes rows 8 to 10 `ErrRowOffscreen` (`hire.go:161`).
- **B3** `cmd/d2bot/mercwire.go:156,187` builds `&d2dmerc.Hirer{C: c.C}` without `Rows`: every window read fails (`hire.go:88`), so the rehire and the Act 2 hire stay dormant on d2d.
- **B4** `internal/merc/types.go:105-112` `HireOffer` has no hireling Id, life, defence or name id; the comment at `types.go:92` ("memory cannot read it") is true for a HIRED merc's aura, not for the offers (the Id follows from the seed, section 3).
- **B5** `internal/d2dmerc/hire.go:184` refuses a hire when `state gold` (carried only, fork `verbs.hpp:385`) is below the price, but the server pays carried first then the stash (V run) and the window header shows carried + stash: a hero with part of the price in the stash is refused. The same for the policy's `Ctx.Gold` when it quotes a hire.
- **B6** `docs/town.md:63` and the merc spec sections 1.2 and 2 quote a "360" Desert price; paid was 350 and no offer costs 360 (Q4).

## 7. Tests, live capture, drills, risks, cards

### 7.1 Tests (offline, no game)

1. `hirewin.Resolve` golden test fed by `hrr_chain.py` output: about 500 cases of the chain (`case ... [name seed actN id level life str dex cost exp def dmin dmax]`) committed as a fixture with the table JSON; the Go test reproduces every id, level, life, price and defence (the check `hrr_model.py` makes, 0 differ). Two builds at least: Rogue (Ids 0, 1) and Desert Mercenary (6, 7, 8), plus a Sorcerer or Barbarian row (nothing named in Go, ids from the table). The fixture is derived from game.exe's own path, nothing hand-set.
2. Memory adapter: `mem.Fake` with ten entries at `0x7c0c85`, the window flags and the NPC unit; asserts the entries, in-use order, a closed window (`ErrNotOpen`), a hole in the entries, and that nothing was written.
3. d2d adapter: `d2dctl.ParseMenuLine` over a recorded `menu` capture against `Resolve` of the same window; later a recorded `dump hire`.
4. Hirer: the click is on the row's reported point; a changed price between read and click is refused (`ErrPriceChanged`); carried 100 plus stash 300 hires a 350 row (B5).
5. Re-run `hrr_run.sh` when the table or the Go port changes; it stays the cross-check (V run, 0 differ).

### 7.2 What must be recorded live (fixture capture; hidden instance i1..i5, NEVER i0; not run here)

On a hidden slot with a fresh throwaway character made through the OOG tooling (listed in `docs/probes/test-characters.md`; any setup write is SETUP with a ledger reason before `runstart`; a cheated level or gold makes it CHEATED, usable as a fixture but never as evidence about game behaviour):
1. Level above 7 (Kashya's hire line) and gold for the rows; stand beside Kashya (Act 1) or Greiz (Lut Gholein).
2. Open the NPC menu but do NOT click "hire". Read 160 bytes at `0x7c0c85` and the dwords `0x7c0d77`, `0x7c0d83`, `0x7c0c6b`, `0x7c0d25` (read only, through `mem`), plus the player's stats 12, 14, 15 and the difficulty. This proves R1 (the list is there before the click).
3. Click "hire". `tools/shot.sh OUT.png iN` (the instance's private display) of the window, scrolled so all rows appear in turn; read the dwords again.
4. Compare each row of the picture with `Resolve` of the entries (name, level, life, defence, price, HireDesc for the aura). A difference means a wrong clvl, difficulty or act input: record it.
5. Hover rows 0, 3, 6, 7 (no click) and shoot; confirms the bands of section 4.3 on the live window.
6. Click the cheapest row: the purse falls by the price. Then with a merc owned repeat 2 and 3 and click a row: record the confirm box (picture, buttons, the clicks that confirm), confirm one: proves D1 and the replace.
7. The same on the lab d2d with `menu` captured at each scroll position.
The character stays alive in town with no panels open; no writes after `runstart` (`d2cheat ledger --since-run` prints `writes after start: 0`).

### 7.3 Drill recipe for the fork verbs (docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md; lab binary, to run later)

| U to confirm | Steps |
|---|---|
| d2d row count and click points (D3, B2) | `--no-save` throwaway, `debug stat` to clvl 9 and gold (ledgered), `cmd interact <Greiz>`, pick the "hire" line, `menu`: count the rows and compare the first lines with `Resolve`; click each reported point and read `state gold=`; scroll and repeat |
| The aura follows the Id (section 2) | hire two different Act 2 rows; `dump merc` `type` must equal the Id `Resolve` gave for that row |
| Replace without confirm (D1) | `debug merc hire 6`, then hire a row: gold falls and the merc is replaced with no extra window |
| Price floor | clvl 8, hire the first Greiz row: exactly 350 |
| Carried plus stash (B5) | 200 carried and 200 in the stash, hire a 350 row: it succeeds and the purse falls 200 then 150 |

### 7.4 Risks

- **R1** the list at `0x7c0c85` may still be empty when the bot reads (round trip 0x38 -> 0x4f/0x4e). Read after the menu lines are visible, retry for a bounded time; capture 7.2 step 2 decides.
- **R2** build or Wine address shifts: the RVAs are for 1.14.3.71 only; pin them with the version check the bot already does.
- **R3** the level draw uses the level at the open; resolve with the level read in the same snapshot as the entries, re-read after a level change.
- **R4** wrong act: take the seller from the NPC's hcIdx, never from the area.
- **R5** a stale list: the next menu build rebuilds it (0x4f, 0x4e); never reuse entries across a menu build.
- **R6** the confirm box and the 60 s waiting box after the send (U).
- **R7** text parsing is localised (fallback path only).
- **R8** the free Rogue: hiring before the claim forfeits it (S); the claim does not change the client list until the next menu build.

### 7.5 Cards (suggested ids; the coordinator creates them)

| Order | Card | Owns | Size | Notes |
|---|---|---|---|---|
| 1 | `hirewin-core`: `internal/hirewin` Resolve, the hireling table JSON, the golden test from the chain fixture | `internal/hirewin/**`, `data/hireling/`, `tools/hirewin_table.py` | M | pure Go, both-class test |
| 2 | `hirewin-d2d`: the d2d adapter over `menu`, the Hirer wiring (`Rows`, exact click points, purse, scroll) | `internal/d2dmerc/**`, the merc wiring part of `cmd/d2bot/mercwire.go` | M | `Offers()` stops erroring; fixes B1 to B3 and B5; dormant until the merc spec's routes exist |
| 3 | `hirewin-fork`: fork verb `dump hire` (private fork, same-day push) | `fork-branch:d2d.lab-hire-dump` | S | the exact adapter and the aura |
| 4 | `hirewin-live`: the capture of 7.2 and the drills of 7.3 | `docs/probes/`, one hidden instance | M | d2-live agent, lab binary |
| 5 | `hirewin-mem`: the game.exe memory adapter, `mem.Fake` tests, the recorded snapshot fixture | `internal/hirewin/mem.go` | M | after card 4's capture |
| 6 | `mercspec-hire`: the merc spec sections 5 and 1.4 rewritten from this doc, hire route steps 1 and 2 on the new reader | the merc spec, route code | M | after 1 and 2 |
| 7 | `hire-confirm-diff` (optional): the D1 differential | `tools/emu/hrc_*` | S | only if D1 ever matters for a PR |

Cards 1 to 3 can run in parallel (different owners); 5 follows 4; 6 is last.

## 8. Doc updates proposed (not applied)

- Merc spec section 5, row "Read rows ... the type is not in memory": "rows follow from the client list entries (name id, seed) with hireling.txt, the act, the difficulty and the character level; V run 15,120 of 15,120 (merc-hire-reader-2026-12-11.md)". Row "Offers() in the bot": "errors because nothing fills `Hirer.Rows`; d2d's `menu` prints the rows". Option 2 (memory) becomes the first option, with the entry layout. Section 1.2: replace "360" by "350 at the base level, then 402, 455, 507".
- `docs/merc-wire.md` "Verified vs not", row "hire window rows ... not readable": "rows readable from `menu` (level, life, defence, price); the aura needs `dump hire` or the memory entries".
- `docs/town.md:63`: the 360 datum (B6).

## 9. Dead ends

- Looking in the disassembly for a client merc-offer structure beyond the 16-byte entries: there is none; the numbers are computed when the window is built.
- A packet-level reader (sniffing 0x4e): not the input channel and not needed, the same bytes are in client memory.
- FUN_004b3340 (the 0x50 subtype 2 handler) does not clear the entry; the notes' "removal" of the free-Rogue offer is the next rebuild.
- The confirm box text (FUN_004b2f50 mode 5) and the exact input that scrolls the list from outside are not traced.

## Shared-file lines for the merger

BACKLOG: hirereader (TASK-56500): merc hire window reader for game.exe and d2d; the list is ten (name id, seed) entries at 0x7c0c85 and the rows follow from the hireling table (15,120 offers, 0 differ), docs/research/merc-hire-reader-2026-12-11.md.
INDEX: docs/research/merc-hire-reader-2026-12-11.md: how a hire window reader works on game.exe and d2d, spec, live capture recipe, cards.
CHANGELOG: hire reader trace: the hire list lives in the client at 0x7c0c85 and the window rows follow from (name id, seed); an emulator chain and a table-only model agree on 15,120 offers.
