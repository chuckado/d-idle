# Potion study: two open questions (2026-12-11)

> status: research note, docs only, nothing run live. Follows `docs/process/potion-spend-policy-proposal-2026-12-11.md` (branch `agent/potionpol`, commit 954a8a99b). Classic 1.14d lab build.

Tags: VERIFIED (a log line was read this run, quoted or counted), UNVERIFIED (inferred). Sources are the recert run folders of 2026-12-11 (seeds 6110 to 6115) under the andyrecert summary directory, read with `grep`/`wc` only.

## 1. Why seed 6111's bot log is a third of the others

Answer: seed 6111 stalled at about 03:05 EST and idled until the window end. Its log is small because the bot stopped playing, not because the run was cut or restarted. Do not use 6111 after the stall; its first three hours are normal play.

| Fact | 6111 | 6112 (comparison) | Tag |
|---|---|---|---|
| Start / end (EST, from log `time`) | 00:03:17 / 08:30:05 | 00:01:19 / 08:30:04 | VERIFIED |
| `d2bot start` count (restarts) | 1 | 1 | VERIFIED (`grep -c`) |
| Exit reason (`run.log`, `results.json`) | `ttl window end, not a try`, BLOCKED, exit status 143 | identical | VERIFIED |
| Scenario / budget | `level.fresh-andariel-sorc-b-recert`, budget 4000 vmin, same binary and tip | same | VERIFIED (`RUN.txt`) |
| Final summary line | clvl 15, xp 192095, activeSeconds 42524, kills 4344, deaths 0 | clvl 17, xp 323718, activeSeconds 153268, kills 16763, deaths 1 | VERIFIED |
| Log lines per hour (00h..08h) | 99.8k, 96.8k, 66.5k, 10.1k, then 660, 660, 660, 660, 354 | 74k to 148k every hour | VERIFIED (counts of `"time":"2026-12-11T<hh>`) |
| Taps log last write | 03:05 (`playcap resume (virtual 42063 s)`) | 08:29 (virtual 152750 s) | VERIFIED |

Mechanism, VERIFIED from the log: the last real activity is a `status ... "state":"clearing","area":2 ... "stuckFor":0` at 03:07 and then, from 03:09:48, the repeating pair `roam: done visited 359 points 359 legs 284` ("last line repeated ... times 462 in 27s", later "times 603 in 30s") plus an identical `d2dtrace` line every time with `"virtual":42524000000000` unchanged (about 42,524 virtual seconds) until 05:30 and, per the 660-lines-per-hour rate, until 08:30. So the bot loop kept spinning in `roam: done` with the game clock frozen, one status block per 30 s. Why it entered that state is not diagnosed here (UNVERIFIED; the `stuck`/`hang` grep gives 10,517 lines, mostly normal `stuckFor` fields). It is probably the roam-exhausted loop seen in `recert-stall-diagnosis-2026-12-11.md` (on its own branch); not checked against that doc.

Verdict on comparability:
- Purchases and visits counted in the potion study's 6111 row (220 visits, 399 healing, 132 mana, 120 scrolls) are real but cover only about 3 hours (up to clvl 15, about 42,500 virtual seconds), against 8.5 hours for the others. Per-hour rates and shares for 6111 are usable for its first 3 h; its absolute totals must not be summed or averaged with the other five. VERIFIED (follows from the table).
- Its "visits under 100 gold" share (33 of 220) is lower than the others (about 40 to 50 percent); with only 3 h at clvl 4 to 15 that is a different mix (more low-level visits), so treat it as a different population, not as contradicting evidence. UNVERIFIED reading; the clvl-band split was not redone.
- Recommendation: exclude 6111 from any total or per-run mean in the potion policy; keep it, labelled "3 h only, stalled", as a data point for the early band. The stall itself is a bug to cite in the recert report (one of six seeds produced no play for 5.4 hours).

## 2. Does Akara's free heal restore mana in the lab build?

Answer: YES, VERIFIED from logs. The bot's `heal` chore (talk to Akara, NPC class 148) takes life and mana to full without any potion being used.

Evidence, seed 6112, the first heal-only town visit (chore list `done: ["heal"]`, no `shop`, no `beltbuy`). Lines are `zone entry` events (each logs `life`, `mana`, belt potion count `heal`):

- Arrival in town (01:37:30): `"area":1,"clvl":11,"life":"22/122","heal":4,"mana":"62/79"`.
- Chore (01:37:34): `npc: interact ... "class":148`, then `chores done ... "done":["heal"] ... "shop (not needed)"`, `trip budget: trip done ... "goldBefore":496,"goldAfter":496,"spent":0`.
- Back in the Blood Moor (01:37:35): `"area":4,"clvl":11,"life":"122/122","heal":4,"mana":"79/79"`.

Mana went 62 to 79 (full), life 22 to 122 (full), gold unchanged (no purchase), belt healing count unchanged. The `minute` line before and after shows `"mana":4` (belt mana potions) unchanged, so no potion was drunk in town.

Eleven more heal-only visits of the same seed (log line numbers of the `chores done` line 126506 to 492449), before arrival then after leaving, VERIFIED:

| clvl | arrival life / mana | after heal chore |
|---|---|---|
| 12 | 31/127, 18/85 | 129/129, 85/85 |
| 12 | 33/129, 42/85 | 129/129, 85/85 |
| 12 | 32/129, 51/85 | 129/129, 85/85 |
| 13 | 35/136, 37/91 | 136/136, 91/91 |
| 13 | 41/136, 74/91 | 136/136, 91/91 |
| 14 | 33/143, 69/97 | 143/143, 97/97 |
| 15 | 32/150, 28/103 | 150/150, 103/103 |
| 16 | 39/157, 46/109 | 157/157, 109/109 |

(All 12 checked visits ended with mana at maximum; the table lists eight of them. Arrival mana was read from the last town-arrival `zone entry` before the chore, so a few points may be regeneration on the walk.) The belt potion counts in those rows are unchanged between arrival and exit, so the refill is not from potions.

What this means for the policy:
- A visit that includes the `heal` chore does not need to buy mana potions to refill mana; the heal does it, free, in one NPC talk (about 0.4 s in the log: `npc: time-to-panel ms 320`). VERIFIED.
- Mana potions only matter for the stretch between town visits. The question for the policy is how many the hero should carry for a farming leg, not whether to top up in town. A cap on mana purchases in town is therefore not a loss of in-town mana. UNVERIFIED consequence (it depends on leg length and mana burn, not measured here).
- Caveat on the earlier proposal: it says only 316 of 3,373 visits ran the `heal` chore and guesses most skip it because life is above 70 percent. This run does not test that guess, but note the heal chore is gated on life (`HealBelowLifePct` 70) or mana (`HealBelowManaPct` 30) per the proposal's reading of `needHeal` (`internal/town/chores.go:161`, not re-read here). A visit made for shopping with life above 70 percent and mana between 30 and 100 percent skips the free refill and may then buy mana potions. Lowering that gate (heal whenever mana is below, say, 70 percent) would use the free refill more often. UNVERIFIED (proposal only; check the gate in code before changing it).
- Game-rule side: that Akara restores mana is the classic rule (healer NPCs restore life and mana). S, from memory; the fork source was not read, the logs above are the evidence. UNVERIFIED in code, VERIFIED in the lab build's behaviour.

## 3. Open points

1. Why 6111 entered the `roam: done` loop with a frozen virtual clock at 03:05 (check against the stall diagnosis doc; likely the same defect).
2. How many of the 3,373 shopping visits happened with mana below 70 percent but no `heal` chore (these could have skipped mana purchases). Count `chores done` lists without `heal` against the preceding arrival mana.
3. The proposal's numbers for 6111 should carry the "3 h only" note.
