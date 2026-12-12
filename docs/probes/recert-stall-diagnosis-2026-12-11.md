# Andariel recert drain 12-10/12-11: why the six Sorceress heroes never fought Andariel

> status: diagnosis, read-only (no game, no code change). Evidence: the six slot folders `level.fresh-andariel-sorc-b-recert-6110..6115` of the recert cache (`out/*.bot.log`, `*.board.jsonl`, `*.taps.log`), engine pin `e882f88b`. Tags: VERIFIED = a log line or code line quoted here; UNVERIFIED = inference. Companion plan: `docs/process/next-night-plan-2026-12-11.md`.

## Answer in four lines

1. VERIFIED: the gate that never opened is `gate_level`. The Sorceress Andariel row wants clvl 18 with or without a merc (`internal/plandata/actgates.json`, class `sorceress`: `level 18, levelMerc 18, potions 6`). The heroes ended at clvl 17, 17, 17, 17, 16, 16 and 15 (6111, killed early in the pace data). Total XP for clvl 18 is 430,010 (`internal/telemetry/exp.go:8`); the best hero had 331,198.
2. VERIFIED: XP income at clvl 15-17 is about 40 to 80 XP per virtual minute, so the missing 100k to 200k XP is 1300 to 6000 more virtual minutes. No amount of gold or potion fixing makes the 490 min wall budget reach clvl 18 on this path.
3. VERIFIED: the potion/gold loop is a second, separate drag: every seed spends about 90 percent of its gold income on Minor potions and sits at 0 to 100 gold, which keeps `gate_potions`, the route and tower guards and the Malus/Countess holds permanently "needs_gold_farm", and forces a "poverty farm" in Blood Moor (4.8 XP/min).
4. VERIFIED: the quest tapper (the scenario stand-in for the player) Starts Malus, Countess and Andariel again after every park; each Start walks the Monastery road and the hero chickens out (about 550 to 790 "left the game to survive" lines per seed). That is lost time and deaths, not a gate.

## 1. What the hero did with its last 600 virtual minutes (question 1)

Method: `minute` lines (every virtual minute), windows `age` = last-600 to last. VERIFIED, quoted from the log fields `step`, `area`, `xp`, `kills`, `potionsUsed`, `deaths`.

| seed | clvl at end | XP in window (to end) | kills | potions used | deaths in window | steps (virtual min) |
|---|---|---|---|---|---|---|
| 6110 | 17 | 245,241 to 291,773 (+46.5k) | 3301 | 492 | 0 | Quest fighting 204, Quest travelling 152, field fights ~170, Chores in town 44 |
| 6112 | 17 | 281,905 to 329,416 (+47.5k) | 3117 | 421 | 0 | Quest fighting 237, travelling 131, Blood Moor 50, Stony Field 41, town 34 |
| 6113 | 17 | 289,511 to 331,198 (+41.7k) | 3082 | 479 | 0 | Quest fighting 283, travelling 102, town 45 |
| 6114 | 16 | 211,367 to 229,794 (+18.4k) | 2646 | 447 | 2 | Quest fighting 209, travelling 122, Blood Moor 50, town 48 |

(6111 was killed after 709 virtual minutes by a pace line, see the plan doc; 6115 matches 6114: clvl 16, 221,675 XP.)

- "Quest: fighting (Level up to 18)" is the leveling slice that runs while the board holds Andariel back (6113: 233 of the 600 minutes). "Quest: travelling (Go to the Tower Cellar / the Barracks / Catacombs level 4)" is the Countess, Malus and Andariel road (6110: 152 minutes, 6112: 131).
- About 20 to 25 percent of the window is spent in town (`area 1`: 138 of 600 minutes in 6110) and the rest in the field. Town visits: 209 to 258 per window (`town budget` lines).
- Deaths in the window are few (0 to 2). The "deaths" in the plan table (3 to 5) include the early game. But game exits are not: `grep -c 'left the game to survive'` gives 780, 377, 792, 741, 564, 547 lines (6110..6115), and 284 `Save and Exit requested (chicken / leave game)` lines in 6112. VERIFIED. Each one ends the game and starts a new one (`restarts` 36 to 57 in the last `minute` line).
- XP per virtual minute by area for all six seeds at clvl 15 or higher (sum over `minute` lines, area of the previous line; the `area` field lags a little and town rows are not reliable): Blood Moor 2004 minutes at 4.8 XP/min (10,892 kills), Black Marsh 1297 at 127, Stony Field 428 at 52, Tower Cellar 1 270 at 270, Tamoe Highland 130 at 153, Barracks 355 at 58. UNVERIFIED as exact rates; VERIFIED that about a quarter of all high-level time is Blood Moor at under 5 XP/min.

## 2. Why needs_gold_farm and needs_potions never cleared (question 2)

### Income and spend

VERIFIED (`town budget` lines, window sums): 6110 earned 28,115 and spent 31,114 gold in 600 minutes; 6112 29,019 and 28,501; 6113 26,039 and 27,310; 6114 27,000 and 25,303. That is about 42 gold per virtual minute earned, 90 to 100 percent spent. Whole run 6110: earned 120,636, spent 126,575, of which shop 89,540 (`byChore`).

What the shop bought in 6110 (`shop: bought`): Minor Healing Potion 1061 (29,124 gold), Minor Mana Potion 509 (28,524), Scroll of Town Portal 331 (30,520). So the gold is not lost to a bug; it is consumed. Potions used: 1813 (6110), 2109 (6112), 2377 (6113), 2043 (6114), 1883 (6115), about 0.8 a minute (`potionsUsed` in `minute` lines).

### Why the hero never has 6 healing potions and the gold to buy them

- VERIFIED: vendor stock read by the bot is only `Minor Healing Potion/30` and `Minor Mana Potion/60` for the whole run (1520 `shop: potion stock` lines, none with a higher tier, `maxHPTier` 2 then 4). Whether the real Act 1 vendor sells Light potions at clvl 15+ is UNVERIFIED (D2 vendor tables, not checked; the bot's list may be a reader limit). If stock is truly Minor only, a clvl 17 hero with 157 life burns about one potion per 80 seconds of game and income cannot grow ahead of it.
- VERIFIED: every closed gate quotes the same shortfall. `act gate unmet` (314 `gate_level`, 159 `gate_potions`, 59 `gate_torso` lines in 6110): `gate_potions: carry 1 healing potions of the 6 the boss wants`; hold reasons in the board log: `route guard (0 healing potions < 5); needs 180 more gold for healing: sell, then recovery`, `tower guard (2 healing potions < 4); needs 120 more gold for healing`, `quest walk (0 healing potions < 2 for a quest walk, 60 gold needed: farm gold first)`. The gold needed is 30 to 180, i.e. one to six potions. The thresholds are not unreachable; the hero is simply at 0 to 100 gold every time it asks, because it spends each visit's income on refilling the belt (mana potions included: 509 of them).
- VERIFIED: the shortage feeds itself. `poverty mode: on` 38 to 59 times per seed (`gold 77 below kit cost 190`); poverty mode farms the povertyfarm area (Blood Moor, `internal/bot/leveling.go:232`, `povertyfarm.go:76`), and the generic farm picker collapses the same way: at clvl 17 the picker lists 12 candidates but the guards `route=1 healing potions < 5; forgotten=1 healing potions < 5; early10=1 healing potions < 2` exclude Black Marsh, Stony Field, Tamoe and the dungeons, and it `chose 2` (Blood Moor) (`farm picker` line 08:29:39, 6112; code `internal/bot/goal.go:1171-1259`). Blood Moor gives about 5 XP per minute and little gold, so the loop does not heal itself.
- Merc cost is not the cause: `merc: revive skipped (gold) price=1080 gold=5 need=1130` appears 218 times in 6112, but `mercReserve` is 0 and the gate does not count the merc (`levelMerc` equals `level` for the Sorceress). Hero has no merc at the end in most seeds (VERIFIED only by the skip lines; hire state not traced).
- Gold is counted correctly (`town budget` sums match the `gold` field; `gold in purse or stash` wake in `internal/bot/outcome.go:52`). I found no sign that gold or the belt count is broken (UNVERIFIED for the belt refill in general; the `shop: potion plan` lines show `wantHP` 0 when the belt is full and 4 when empty, which matches).
- `needs_gold_farm` is chosen by `internal/task/gate.go:289-296,403` when the missing gold is the cause and by `internal/bot/kitgate.go:183` for kit trips; `needs_potions` (gate.go:380, 427; kitgate.go:167) when the hero has the gold but not the potions. Same root: the belt is empty the moment the hero leaves town.

## 3. Why Malus and Countess are parked; would w-tapskip or a 6-failure give-up have helped (question 3)

- VERIFIED: parks per seed (`quest board: parked` lines): Malus 18, 8, 27, 23, 20, 14; Countess 18, 4, 18, 19, 14, 10; Andariel 8, 4, 13, 8, 11, 8 (6110, 6111, 6112, 6113, 6114, 6115). Reasons are almost always `gave up after 3 tries: exit to Monastery Gate: combat: left the game to survive` or `exit to Forgotten Tower` / `Tower Cellar Level N` (the chicken), sometimes `needs_attention: ... route guard (0 mana potions < 2 (caster))` or `no exit to that level: level 28 from 1`. The 3-try limit is `MaxFailures` (`internal/questboard/exec.go:63,81`).
- VERIFIED: the taps log shows the loop: each park is followed by a Stop, a pause (`skipped for 600 s`) and a new `tap start malus` (18 starts, 18 stops in 6110; `tap start andariel` 8 times). Malus and Countess are `readiness "safe"`, Andariel `readiness "risky"` in the `not startable` lines; the board lets the walk start anyway, the guards only block when a kit is short.
- w-tapskip (`6223c05b7`, `cmd/d2scenario/tap.go`) would stop the tapper from Starting an optional quest again after 2 parks. VERIFIED from the diff: it is a scenario-harness change only (the stand-in player), no bot code, so it is hash-neutral for the bot; it applies to Malus and Countess if `data/questboard` marks them `optional` (the log line `imbue quest skipped: optional` suggests the kind exists; the kind of these two quests not read, UNVERIFIED). Effect estimate, UNVERIFIED: Malus plus Countess walks are about 100 to 150 of every 600 minutes ("Quest: travelling (Go to the Tower Cellar / Barracks)": 84 + 63 minutes in 6110) plus most of the chickens. Removing them returns that time to leveling, roughly +30 to +40 percent XP, which still leaves the clvl 18 gate 1000+ minutes away for the slower seeds. Not enough alone.
- Andariel is a required story quest, so tapskip does not touch it; the Andariel walk is also chickened out (`to-catacombs: exit to Monastery Gate: combat: left the game to survive`), 4 to 13 parks per seed, at clvl 12 to 17.
- The 6-failure give-up knob (held for 0.1.9): no code found on origin/main (grep for `giveUp`/`MaxFailures` finds only the 3-try park), so what it would change is UNVERIFIED. Raising 3 to 6 would make each park cycle longer, not shorter, unless "give up" means "stop retrying for the run"; then it equals tapskip for these quests.

## 4. Single most likely blocker per seed (question 4)

All seeds share cause A (gate_level 18 unreachable at 40 to 80 XP/min) and aggravator B (potion/gold poverty loop plus the Monastery-road chickens).

| seed | clvl at end, XP missing for 18 | Blocker | Note |
|---|---|---|---|
| 6110 | 17, 138k | gate_level (+ gate_potions 1 of 6) | 78 XP/min over the last 600, so about 1800 more minutes |
| 6111 | 15, 230k | killed after 709 virtual minutes (pace line stale) | not a stall, a run cut short; its gates read the same (`gate_level 3 under`) |
| 6112 | 17, 100k | gate_level (potions 4 of 6) | best case: about 1300 more minutes at 78 XP/min |
| 6113 | 17, 99k | gate_level (potions 5 of 6) | most chickens of the batch after 6112 (741) |
| 6114 | 16, 200k | gate_level plus Blood Raven history (too_weak, 6 parks) | 31 XP/min in the last window |
| 6115 | 16, 208k | same as 6114; Blood Raven `too_weak` | w-brcount addresses its attempt counting only |

## 5. Smallest fixes (ranked; hash note per item)

1. Lower the gate for the recert arm: knob `quests.andarielGateLevel` already exists (dark, default 0 = data row 18; `internal/env/tuning_quests.go:77`, `docs/knobs.md:629`, `docs/MILESTONES.md:25`, arms `level.fresh-andariel-sorc-b-andy11`). Setting it is a knob override, not a data edit: the config hash `bfaf8094fdc6` is a function of the knob defaults and data (UNVERIFIED whether a run-time knob override changes it; a default or `actgates.json` change certainly would). Whether a clvl 11 to 14 Sorceress kills Andariel is exactly what the andy11 research doc and that arm test; it is not a stall fix, it is a different question (what level should the gate want).
2. Stop re-Starting parked optional quests: land w-tapskip's effect for the bot too, or confirm the recert tapper includes it (the night used `f2da05a42`; whether `6223c05b7` is in that tip is UNVERIFIED: the merge appears after the night in the log order). Hash-neutral, harness only.
3. Break the potion/gold loop, smallest Go: let the farm picker and `povertyFarmArea` choose by XP and gold per minute when the hero has the town portal and 1 or more healing potion instead of collapsing to Blood Moor at clvl 15+ (`internal/bot/goal.go:1259` guards, `povertyfarm.go:76`). Alternative: cap the mana potions bought (509 mana potions cost as much as all healing, 28.5k). Both change play, not the config hash if done by code path; a new knob default changes `docs/knobs.md` and the hash (UNVERIFIED).
4. Chickens on the Monastery road at clvl 12 to 17 (780 exits a seed): the route guard (`routeFloor`, `internal/task/route.go:214`) already needs a merc or clvl 10 to 15; the hero starts the walk with a full-looking kit and still chickens. Needs a look at one fight (Barracks, Devilkin, `Death Clan`) with the d2-sme; not a quick fix.

## Open questions

- Does Act 1 Akara really sell only Minor potions at clvl 15+ in 1.14d Normal? If Light potions exist, the shop reader (`shop: potion stock`) is dropping them and the potion budget halves.
- Is the config hash sensitive to a run-time knob override or only to defaults and data files?
- 6113 reports `age` 2217 in the last `minute` line while the plan table says 3104 virtual minutes; the two clocks differ (game age versus the pace line). The XP per minute above uses `age` and is consistent within this doc.
