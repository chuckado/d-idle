# Potion spend policy: proposal for the owner (2026-12-11)

> status: proposal, no policy picked. D3 (potions before the first scroll) is a contract decision; every option below that touches it needs the owner. Docs only, nothing was run live.

Tags: V (read in code or logs this run, how stated), S (secondary: another doc or a veteran's statement), U (unverified or inferred). Classic 1.14d.

## 0. Summary

- The "90 percent on Minor potions" diagnosis is half right. V (6 seed logs, section 2): potions plus Town Portal scrolls take about 90 percent of income, but the split is about one third each: Minor Healing 33 percent, Minor Mana 32 percent, Town Portal scrolls 34 percent. Mana is not the largest line, and the bot already buys only 1 or 2 mana potions per visit.
- The bigger lever is the number of town visits (about 600 per run, 1,438 of 3,373 visits on the reason "heal below the resume line"), because every visit that uses a portal burns a scroll (about 94 gold) and tops up potions.
- 42 percent of visits end under 100 gold. The Tome of Town Portal is already bought in the first minutes (300 to 450 gold), so "buy the tome earlier" (the brief's option B) is already what happens.

## 1. The current rules

| Rule | Where | What it does |
|---|---|---|
| Belt plan | `internal/town/chores.go:191` `potionsWanted` (`band.Want`, `BeltFillPct`) | Wants each potion kind up to the planned belt columns; the default plan is a data spec (`resource.SpecOfEnv`). V |
| ManaBuyRule | `internal/resource/poverty.go:145-190`, `ManaBuy`, `ForPlan`, `ManaBuyOK` | Mana need >= 2 (Sorceress group): `Allow`, `MaxPerVisit 0` = "the belt plan decides". Need 1: healing floor `HPFirst`, keep the kit, 2 per visit. Need 0: never. V |
| manaReserve | `internal/town/shop.go:221-235`, used at `shop.go:313` | A mana purchase must leave one healing potion price and one portal scroll price, but only for the part of the kit still missing. With scroll and potions in the pack every coin may become mana. V |
| Purchase loop | `internal/town/shop.go:238-390` `buyPotions` (`buyKind`) | Passes: healing up to `HPFirst`, mana up to `MPFirst`, then healing, mana, rejuvenation to the plan. No per-visit cap on mana for a caster (the cap is only the early `mpCapped` lever below). V |
| Early mana cap | `town.mpCapLevel` / `town.mpCapEarly`, `internal/env/tuning_town.go:69-70`, default 0 (off); contract `docs/contracts/town-basics.md:222` | Exists, off after a failed A/B (docs/goldfloor.md finding 3). V |
| Defaults | `internal/env/tuning_resource.go:102-110` | `HPFirst` 3, `MPFirst` 2, `KitTPGold` 100, `KitPotionGold` 30, `KitMinHP` 4, `KitMinMP` 3, `KitGateLevel` 8, `RecoveryManaFloor` 2. V |
| D3 | `docs/contracts/early-game-policy.md:95`, `town-basics.md:29`, `town.potionsFirst` 1 | Kit potions before the first scroll; the scroll only when gold left covers it plus `tpScrollPotions` (2) healing potions. Source: decision D3 2026-10-31. V |
| Contract on mana cap at clvl 15+ | none | No contract line caps mana spend against healing at clvl 15+; `grep` of `docs/contracts/` finds only the early cap above. V (grep) |

**Belt cap for the bot.** There is no gold-based "stop buying at N potions". The cap is the belt plan: `band.Capacity(kind, slots)` columns times `BeltFillPct`, plus the pack kit (`KitMinHP` 4 healing, `ensureKitHealing` / `ensureKitMana`, `chores.go:208`). A trip is raised when the belt falls under the trip minimums (`chores.go:99-107`, "low on mana potions" when fewer than `MPFirst` at clvl 8+; `internal/resource/town.go:60-100`). V

**Akara's free refill.** The bot does use it. `Act 1 Heal` is NPC 148 (Akara), `internal/town/acts.go:42`; the `heal` chore (`internal/town/chores.go:656`) talks to the healer and waits for life and mana to be full, and `needHeal` (`chores.go:161`) fires when life is under `HealBelowLifePct` (70) or mana under `HealBelowManaPct` (30). `resource/town.go` also raises trips for a free heal ("mana-starved, free heal", "life low, cannot regenerate, free heal"). Kashya is the Rogue hire, not a healer, and is not used for healing. V
But note (V, logs): of 3,373 visits only 316 ran the `heal` chore; most chore lists skip it as "heal (not needed)" probably because life is already over 70 percent on arrival (U, not checked). Whether Akara's heal refills mana in the lab build (D2 does restore mana) is U in the logs (no before/after line).

## 2. Measured breakdown (last night's recert, seeds 6110 to 6115)

Source: the six `*.bot.log` files (about 200 MB each, 00:01 to 08:30 EST, clvl 15 to 17) in the recert summary dir, parsed for `shop: bought`, `trip budget: trip done`, `town: restocked mana potions`. The runs were reported BLOCKED (exit 143, window end), so these are play data, not a gate. Seed 6111's log is a third of the others' size (cause not read) (74 MB, 434 shop plans); read it separately.

| Seed | clvl | Healing (n / gold) | Mana (n / gold) | TP scrolls (n / gold) | Visits | Visits ending < 100 gold |
|---|---|---|---|---|---|---|
| 6110 | 17 | 1061 / 29,124 | 509 / 28,524 | 331 / 30,520 | 591 | 294 |
| 6111 | 15 | 399 / 11,220 | 132 / 7,596 | 120 / 11,320 | 220 | 33 |
| 6112 | 17 | 1284 / 34,890 | 597 / 33,138 | 370 / 33,820 | 636 | 274 |
| 6113 | 17 | 1454 / 40,200 | 637 / 35,970 | 427 / 39,710 | 675 | 327 |
| 6114 | 16 | 1250 / 34,653 | 572 / 32,586 | 464 / 43,420 | 663 | 248 |
| 6115 | 16 | 1071 / 29,340 | 557 / 31,020 | 441 / 40,350 | 588 | 247 |

V for every cell (script over the logs, counts of `shop: bought` events). Also V: one Tome of Town Portal per run at 300 to 450 gold within the first 3 to 10 wall minutes (three seeds checked).

- Shares across the six runs: healing 33 percent, mana 32 percent, scrolls 34 percent of about 520,000 gold spent on those three lines. V (sums of the table).
- Visits ending under 100 gold: 1,423 of 3,373 (42 percent). V. This is the poverty loop in numbers.
- Visit reasons (all six): "heal below the resume line" 1,438; "emergency town portal" 475; "[heal]" 199; the potion-kit reasons (low healing, low mana, kit n/4) a few hundred together; "[low on mana potions]" 87. V. So under 15 percent of visits are mana-driven.
- Mana bought per restock: exactly 1 (986 times) or 2 (1,009 times), never more. V. The mana per visit is already capped by the `MPFirst` pass (2) and the belt, so a per-visit cap of 2 changes nothing.
- Mana potions per run: 509 to 637 (about 60 an hour) at about 56 gold each. By clvl band over all seeds: clvl 5-9 543 mana, clvl 10-14 1,075, clvl 15-17 1,341 mana for 899 restocks. V.
- Healing potions drunk: 1,388 `combat potion` healing and 692 mana events in seed 6112's log (about 1,284 healing and 597 mana bought): the hero drinks what it buys. V (seed 6112 only).
- Scroll count: 331 to 464 scrolls bought per run, about one per visit. V that they are bought; U whether each visit consumes one (the bot may walk when near town, `ByWalk`, `resource/town.go:60`).
- Not read: gold income per visit (the ledgers hold run records, not a gold curve; the earlier probe gives 42 gold per vmin, S, `docs/probes/recert-time-budget-2026-12-11.md`), so "gold in per visit" is U here. The `spent` field of `trip budget: trip done` is not reliable (negative in two seeds), so it was not used.

## 3. Options

Veteran baseline (S, d2-sme): a clvl 15 to 17 human carries 4 to 6 Minor Healing, 6 to 8 Minor Mana, 2 to 3 TP scrolls (200 to 350 gold per run, which is per farming trip, not per 8 hours), stops at the belt cap, drinks mana only to finish a fight, uses Akara's free refill. Per hour the bot's 70 visits against a human's few is the visible gap.

### A. Fewer visits: stop the heal-only trips (recommended starting point)

Change: a heal-only or near-resume-line trip is not made by town portal unless the hero is in danger; the hero rests, walks (`ByWalk`) when in the first fields, or only portals when `Belt.HP` is at the floor. Numbers to try: `resource.tripHealPct` 50 down to 35 for a hero with regen; a heal-only trip by portal only when potions are also needed.
- Data or Go: the trip policy is Go (`internal/resource/town.go`, `internal/bot/goal.go:179` "heal below the resume line"); thresholds are knobs (`TripHealPct`, `HealBelowLifePct`, `resumeLifePct`). Knob-only first step changes the config hash; the portal-versus-walk rule is Go only (no hash change beyond the knob rows it adds).
- Gold effect (U, assuming 240 of the 600 visits per run are heal-only and each uses one scroll at 94 gold): about 22,000 gold per run saved, a quarter of spend.
- Survival risk: real. The resume line exists because hero chickening and death chains were seen (`goal.go:786`). A hardcore-style death costs the run; test with the death-rate on the Questy-type seeds (memory d2-hardcore-same-system-own-variables: the bot must not get safety from rules the player does not have).
- Does not touch D3.

### B. Cap mana per visit by level and prefer the free refill

Change: use the existing early cap (`town.mpCapLevel`, `town.mpCapEarly`) beyond clvl 10, e.g. `mpCapLevel 20`, `mpCapEarly 2`, and set the `HealBelowManaPct` trigger so the hero walks to Akara for mana rather than buying the next potion when the belt already holds `MPFirst`. A cap of 2 does nothing (section 2), so the effective numbers are a belt cap: 6 mana potions maximum in belt plus pack (the veteran number), and no restock trip for mana unless `Belt.MP` is 0 with mana under 30 percent.
- Data only for the knobs (config hash changes); the "belt plus pack maximum of 6" is Go (`buyPotions` loop) with the number as a knob.
- Gold effect (S): mana is 32 percent of spend; if the cap cuts 40 percent of purchases, about 13 percent of income, about 11,000 gold per run. The earlier A/B (goldfloor finding 3) at clvl 1-10 was OFF after failing, so the early-level result was not positive (V in docs, not re-read here).
- Risk: a Sorceress without mana potions cannot cast; Fresha soak (a comment in `shop.go:259`) shows the "broke caster cannot fight back" failure. Moderate; keep `RecoveryManaFloor` 2.
- Does not touch D3.

### C. Leave as is

Zero change, zero risk to survival; the lean loop stays 38 percent of the run (S) and the recert horizon problem stays. The recert stall doc already has a separate fix for lean mode itself (the Blood Moor confinement, `leanHero`), which does not depend on this proposal.

### D (reaches D3, owner only): scroll before mana top-up, not before healing

Change: keep D3 for healing but make mana purchases wait until the hero holds a portal source (already true after the tome: the tome is bought within minutes in every log), so this option is mostly a no-op now. Listed only to answer the brief's "buy the tome once clvl >= 8" idea: the data says the tome is bought at clvl 1 to 3 already. Recommend dropping it. V.

## 4. Recommendation and the test

Recommend A first (fewer heal-only portal trips), B second, C only if A fails the death gate. Reason: trips, not the mana line, are what the data shows (section 2: mana is one third, visits under 100 gold are 42 percent, mana is 1 or 2 potions a visit already). Do not touch D3.

Test that would prove it (offline-first; the live recert is the real test):
1. Replay of a seed set (6110 to 6115 plus the Questy-type seeds) with A on, run on the worker host in the night window: compare visits per hour, scrolls bought, gold at the end of each visit, share of visits under 100 gold, `lean` virtual minutes, deaths and chickens.
2. Pass: visits under 100 gold below 25 percent, lean minutes below 20 percent, no rise in chicken or death count over the baseline in the same seed set (the deaths are the cost; hardcore view).
3. A unit test for the trip rule against two builds (Sorceress and a martial class), per the build-flexibility rule.

## 5. Open questions for the owner

1. Are heal-only portal trips allowed to be replaced by rest or walking for a hero in the first fields (A)?
2. Is a belt-plus-pack mana ceiling of 6 acceptable for the Sorceress build (B), or should it come from the build profile row?
3. Does Akara's heal restore mana in the lab build? (Unread: no log line gives mana before and after the `heal` chore.) A one-line probe on a throwaway character would settle it.
4. Seed 6111 ended with a third of the log of the others: separate stall, not read.
