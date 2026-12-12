# Merc hire price: the real ranges and the wrong "360" (2026-12-11)

> status: current, 2026-12-11 (card mercprice, TASK-56600). Docs only, nothing run live. Corrects `docs/town.md:63`, `docs/items.md:19` and the merc spec docs. Tags: V run = ran the resolver or read the table this card, V read = read at the cited place, S = secondary, U = unverified. Classic 1.14d; nothing here is D2R.

## 1. Why 360 is impossible (V run)

The hire window price is a pure function of the hireling.txt row and the offered level (`docs/research/merc-hire-reader-2026-12-11.md` section 3; `tools/emu/hrr_model.py` matched game.exe on 15,120 of 15,120 offers):

- price = `max(Gold, Gold x (15 d + 100) / 100)`, d = offered level minus the band level, offered level = `max(2, clvl - 5 + r)`, r in 0..4.
- Normal Act 2 Desert Mercenary: Gold 350, band level 9. d is a whole number, so the price steps are 350, 402, 455, 507, 560 ... (52.5 per level, integer division). 360 is not in the sequence. The live hire at clvl 13 paid 350 (gold 20000 to 19650); the row text "360" was a misread.

## 2. Real price ranges (V run: `hrr_model.py`'s own row and price lines over the Version 100 rows of hireling.txt from the 1.14d MPQ stack)

Min-max over every row of the band and every r, by character level at the moment the window opens. Band level and Gold: Rogue 3 (100 Fire, 150 Ice), Desert 9 (350), Iron Wolf 15 (1000 Fire and Lightning, 1500 Cold), Barbarian 28 (9000).

| Seller, difficulty | clvl 8 | 10 | 12 | 15 | 20 | 30 | 45 | 60 |
|---|---|---|---|---|---|---|---|---|
| Act 1 Rogue, Normal | 100-240 | 130-285 | 160-330 | 205-397 | 280-510 | 430-735 | 655-1072 | 880-1410 |
| Act 2 Desert (Greiz), Normal | 350 | 350 | 350-455 | 402-612 | 665-875 | 1190-1400 | 1977-2187 | 2765-2975 |
| Act 3 Iron Wolf, Normal | 1000-1500 | 1000-1500 | 1000-1500 | 1000-1500 | 1000-2400 | 2500-4650 | 4750-8025 | 7000-11400 |
| Act 5 Barbarian, Normal | 9000 | 9000 | 9000 | 9000 | 9000 | 9000-10350 | 25200-30600 | 45450-50850 |

Nightmare and Hell sit at the table's Gold floor until the offered level passes the NM or Hell band level (Rogue NM band 36: 6000-7500; Desert NM band 43: 7900; Iron Wolf NM band 49: 9500-12000; Barbarian NM band 58: 18000; Hell floors Rogue 12500-14000, Desert 15000, Iron Wolf 21000-27000, Barbarian 32000). Consistent with the independent merc table in `docs/research/mercstats-trace.md:56` (clvl 30 Desert 1,190..1,400).

Earned clvl 10-20 hero (purse not measured here; the stand-in's earned gold was 22-26, `docs/research/merc-and-sellprompt-2026-12-10.md`): Rogue 130-510 gold (the free Rogue makes it moot), Desert 350-875 (350 up to clvl 11, 455 at most at clvl 12, 875 at most at clvl 20), Iron Wolf 1000-2400, Barbarian 9000 flat: Act 5 is out of reach before clvl 30 at any realistic purse. The window shows carried plus stash gold, and the server pays carried first, then stash (V run, hire-reader B5).

## 3. Findings for a worker (code NOT changed here)

| Where | Says | Real | Verdict |
|---|---|---|---|
| `internal/task/act2.go:446` (`hireGold(w, 0, 1000)`) and `:447` ("about 360 at merc level 9") | gate 1000 gold, comment 360 | Desert price 350-875 at clvl <= 20; 1000 is a purse margin, not a price | comment wrong (350, not 360, and it rises with clvl); the gate is a margin, tune it from the table |
| `internal/env/tuning_route.go:86,88,90` `campaign.hireGoldAct2/3/5` 1000 / 1500 / 20000 | gates | Act 3 Normal 1000-2400 up to clvl 20, 2500-4650 at 30; Act 5 9000 at clvl <= 28, 25200+ at 45 | Act 3 gate 1500 is below the Cold price 1500 plus margin and below 2400 at clvl 20; Act 5 gate 20000 is below the real price from clvl ~40 (compute from clvl, not a constant) |
| `internal/bot/resource.go:417` with `bot.mercHireMinGold` 400 (`tuning_bot.go:196,431`) | hire at gold >= 400 | Desert 350 floor, 402+ from clvl 12 (up to 612 at 15) | 400 is fine at clvl <= 11, short from clvl 12 |
| `cmd/d2bot/mercwire.go:77` `hireQuoteNormal = 400` | "360 at merc level 9" in the comment | 350 floor | comment wrong; 400 is acceptable only below clvl 12 |
| `internal/town/merc.go:32` and `:176` (`floor := 400`, "factor 350 read 360 at merc level 9") | 360 | 350 | comments wrong |
| `internal/merc/logs.go:32,49`, `logs_test.go:8,11`, `cmd/d2bot/mercwire_test.go:378` | price=360 samples | impossible value | test data only; use 350 or 402 |
| `docs/merc.md:26`, `docs/items.md:19`, `docs/sme/mercenary.md:44,81`, `docs/sme/economy-data.md:158`, `docs/sme/blood-raven-caster.md:79`, `docs/research/merc-revive-economics-2026-12-02.md:30`, `docs/research/open-questions-mechanics-2026-11-30.md:198`, `docs/contracts/merc-policy.md:159`, `docs/survival/ledger.md:20` | 360 as a live price | 350 | doc claims, not fixed here (only `docs/town.md`, `docs/items.md:19` and the two merc research docs are); the contract line and the SME pages are for their owners |
| `docs/research/merc-and-sellprompt-2026-12-10.md:13` | "Order of magnitude low hundreds at clvl 10" for the Rogue | 130-285 | consistent |

Also: the knob comments in `docs/merc-wire.md` that call the offer rows unreadable are stale (hire-reader B1 to B3).

## 4. Sources

- `docs/research/merc-hire-reader-2026-12-11.md` (branch agent/hirereader, e9942f6ba) Q4, section 3, B1-B6.
- hireling.txt Version 100 rows, 1.14d patch stack, read through `tools/emu/mpq-table.sh hireling`; the table and the clvl sweep were computed with `hrr_model.load` over those rows (V run).
