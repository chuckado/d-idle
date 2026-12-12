# Recert plan for the 0.1.9 stack: proving the "death is inevitable" design (2026-12-12)

> status: PLAN, docs only (card recert19, task 71915; brief asked id 73500, `new_task.py` allocated the next free id). Nothing built or run. Tags: V = read in the named file or patch note this session, S = derived from V numbers (method stated), U = unverified or judgement, PROPOSED = a number for the owner to decide. Classic 1.14d Normal softcore; nothing is D2R. Companion: `stack-0.1.9-order-2026-12-12.md` (members, order), `night-final-sheet-2026-12-11.md` and `night-paladin-sheet-2026-12-12.md` (command shape).

## 0. Answer first
1. The new design is judged on **time to the first Andariel attempt, attempts, kills, deaths, XP/h and gold at the attempt**, per fresh hero, not on "did it reach clvl 18". The old gate made clvl 18 the entry ticket and no 0.1.8 Sorceress reached it (section 1).
2. Minimal proof: one night of Sorceress (3 slots) then one of Paladin (3 to 4 slots), registered fresh seeds, both on the final hash, Earned labels. Two nights cover 6 to 8 heroes. That gives direction and a death rate, not a pass rate (section 4).
3. Everything is bound to the NEW config hash. No 0.1.8 row carries over (ADR 0037, V `scenario-overrides-and-hash-2026-12-11.md` section 4).
4. The deathrules patch moves the gate from clvl 18 to **clvl 11** (`quests.andarielGateLevel` 0 -> 11, V held README). So the first attempt now comes about 7 levels earlier; the metric that matters is deaths bought per minute saved.

## 1. What must be measured, and why
Owner principle (V `death-is-inevitable-act1-2026-12-11.md` section 0): death in Normal softcore costs about nothing in XP (no XP loss in Normal, V section 2.1, 17 Normal deaths with no xp drop), so avoidance rules that cost hundreds of minutes are the wrong trade. Success = the hero reaches and attempts Andariel sooner, even at more deaths.

Baseline to beat (clvl-18 recert, 0.1.8 night rows; V `progression-levers-2026-12-11.md` line 9 and section 4):
- At the 510 minute kill, shortfall to clvl 18 (344,008 XP): 6112 14.6k, 6113 12.8k, 6110 52k, 6114 114k, 6115 122k; 6111 froze and is not comparable. So 0 of 6 reached an Andariel attempt (V death research R4 row).
- 6112 was at clvl 17 by about minute 2,000 and never reached 18; 6113 ended clvl 17 at 331k.
- Deaths: 5 Sorceress seeds, 8.5 h windows, clvl 14+: 10 Barracks and 2 Tamoe deaths (12), all on quest-chunk walks; 6114 had 5 deaths; 6112 had 1 hero death and 284 chicken exits (V death research 2.2).
- Poverty cost: closed-on-potions 59% of leveling minutes at 37 XP/min; 38 to 59 poverty-mode switches per seed (V levers).

Metrics per hero (all from `rowmetrics.py --json` and `results.json`; field names V in `rowmetrics.py` lines 70-191: clvl, xp, virtual_min, deaths, death_autopsies, gold_end, levelups_vmin, bought, picks_median_holding):
| metric | source | why |
|---|---|---|
| virtual and wall minutes to first Andariel attempt | first `Andariel` encounter in `bot.log`/`board.jsonl` (U: exact marker not read; rowmetrics has no "first attempt" field, so the readout script or a manual grep is needed) | the headline |
| attempts, kills (`boss_killed`) | `results.json` (V night sheet: the proof of a kill is `boss_killed`, not a grep) | the outcome |
| deaths total, deaths before attempt, deaths on the attempt | `deaths` and `death autopsy` lines (V rowmetrics) | the price paid |
| chicken exits | `left the game to survive`, `chicken / leave game` | cheap-death proxy |
| XP/h overall and at clvl 14-17 | `levelups_vmin`, `xp` (V) | does softening feed leveling |
| gold at the attempt and potions held | `town budget`, `picks_median_holding` (V) | kit at the attempt: attempt at clvl 11 with no kit is the risk |
| minutes in closed-on-potions and lean states | rowmetrics picker states (V) | the cost of R1/R3 that the patch removes |
Also record per hero: `writes after start: 0`, the label, `config_hash`, seed, engine pin (V run-labels section 1).

## 2. The rows
Rows (V `levelfresh.json`): `level.fresh-andariel-sorc-b-recert` (Sorceress, seeds 6110..6119) and `level.fresh-andariel-b-recert` (Paladin, 6100..6109). Both: `pre.hero_profile` banked, budget `virtual_min` 4000, `wall_min` 600, `stop_on` boss_killed, grace 90 s; knobs `quests.board` 1, `resource.pointsDecisions` 1, `resource.gearDecisions` 1, `boss.retreat` 1, `leveler.gearScore` 1. Earned needs both gear knobs, a judged result, zero writes, a registered seed, clean tree on origin/main (V run-labels). The row text says "banked" is the hero profile name; whether `banked` means a zero-write fresh hero is stated by the row's provenance (U: not re-read here; the 0.1.8 night sheets treat them as Earned rows).

Seeds: only seeds listed under a `seeds` key in `data/seeds/heldout.d/*.json` count (V run-labels section 1). Registered in `andyrecert.json` (V): `paladin-b-recert` 6100..6109 and 6120..6123; `sorc-b-recert` 6110..6119 and 6130..6133. Seeds are "reused, not tries" (V Sorceress night sheet), but a fresh hash is a new experiment, so reusing 6110..6112 gives a paired comparison to 0.1.8 and fresh seeds give independent data:
- Night A (Sorceress): 6110, 6111, 6112 again (paired with the 0.1.8 night; 6112 is the closest-to-18 hero) plus optionally 6114 (the 5-death seed) in a 4th slot. PROPOSED.
- Night B (Paladin): 6100..6103 (V night sheet's four).
- If an independent sample is wanted: 6130..6133 and 6120..6123 are registered and, as far as I read, never run (U: the ledger was not checked).
Do not register new seeds before any run unless the owner wants a different block: a new file under `data/seeds/heldout.d/` before the first run (AGENTS seed rule; V run-labels, "registered").

Slots and load: the owner rule is load1 under 8 until 23:45 and under 6 after, nice 19, no gaming; about 1.2 cores per slot (V Paladin sheet section 1). Result: 3 slots Sorceress (V Sorceress sheet), 4 Paladin only when load1 at 23:45 is at or under 2, else 3 (V Paladin sheet proposal). 6 slots exceed the rule (V).

Nights: A = 3 Sorceress heroes, B = 3 to 4 Paladin heroes. A third night (the rest of the seeds) only if A and B read ambiguous. With a window of 00:00 to 08:30 (510 min) and one hero per slot (V start-by rule: Sorceress needs ANDY_NEED_SORC=490 minutes left; Paladin `ANDY_NEED_PAL` default 96, but the Paladin sheet corrects it to 500 for the full window because 510 refuses every slot, V).
Start-by rules: if the new design really attempts Andariel near clvl 11 the hero may finish well before 510 minutes. Then a slot can host a second hero (PROPOSED: after the first night measures real hero wall time, set `ANDY_NEED_*` to measured wall time plus 20 percent, as the Paladin sheet case A says, S). Until measured keep one hero per slot: `ANDY_NEED_SORC=490`, `ANDY_NEED_PAL=500`.

## 3. Pins to change when the stack lands, in order
All of these name the hash `bfaf8094fdc6` today (V `scenario-overrides-and-hash` section 4 and section 1). Do them in ONE cut commit after the last stack member, and not before the hash is measured:
1. Measure the final hash on the worker host: `go run ./cmd/effcfg --app --check` (not now; heavy). Held members alone: deathrules 4d96b7722a05, potion A 1a70554341c7, band fix 43a8a4a2c04a (V held READMEs); the combined value is U until measured. Each member should have its own link recorded as in the stack order doc section 3.
2. `release/gates.json` field `config_hash` (V: "bump it in the same commit that changes the shipped config").
3. `tools/night.sh`: `NIGHT_CFG`, `NIGHT_SOAK_CFG`, `NIGHT_BASE`, `NIGHT_SOAK_TAG` (V section 4 of the hash note, `night.sh:20,24`). `night.sh pin` dies with `config hash is not ...` until these match (V).
4. `tools/night-precheck.sh`: `PC_CFG` and `PC_PIN` (V `night-precheck.sh:12`).
5. `features.json` rows if advertised (V hash note).
6. `docs/knobs.md` is generated: regenerate, do not hand-edit (V stack doc).
7. Only then `T/night.sh pin` on the night worktree, which writes `~/.cache/tick/night-engine-commit.txt`; the engine pin e882f88b is a different pin and stays (V: night sheets use `d2d.line20261209-e882f88b-linuxbuild`; whether the 0.1.9 night keeps that engine is the owner's call, U).
The old G1/G2/G3 evidence stays bound to `bfaf8094fdc6` and the 0.1.8 cut commit and does not count for 0.1.9 (V hash note section 4).

## 4. A/B design and what each claims
| design | what it needs | claims | cannot claim |
|---|---|---|---|
| A: old gate vs new design on the SAME hash through scenario arms | a new `-recert-<arm>` scenario row with `trigger.knobs` (`quests.andarielGateLevel` 18 vs 11, `route.kitRelaxMin` 30 vs 5, `route.roadFloorsOff`), same seeds, same engine pin. Knob overrides do not change the app hash (V hash note section 1); each result carries its own `config_hash` and `.effcfg.json` | causal effect of the rule on the SAME code: minutes to attempt, deaths. Pair on seeds 6110..6112 | code-path changes: R2 and R3 are code only in deathrules (V held README), so the knob arm cannot restore them; the "old" arm is therefore partial (S) |
| B: fresh-hash run vs the 0.1.8 night rows | the new hash night as in section 2; compare per seed with the 0.1.8 numbers of section 1 | whether the shipped 0.1.9 is better as a whole: attempt time, deaths, kills. It is the release claim | which member caused it. A red here is bisected by stack step list (V stack doc section 4) |
Both are Earned if clean. Pool results only with the same `config_hash` (V effective-config.md:31 cited in the hash note). A has the cost of 2 arms times 3 heroes (6 slots-nights); B costs 1 night per class. PROPOSED: run B first (the owner's actual question), run A only if B shows a regression or the owner wants attribution. With 3 heroes per cell, any rate difference under about 2 heroes is noise (S, andy11 doc says 4 seeds gives a direction only).

## 5. Death-rate sanity gate (PROPOSED, owner decides)
Data (V unless S): baseline 12 road deaths over 5 seeds x 8.5 h = about 42.5 hero-hours, about 0.28 per hero-hour (S). Per seed 0 to 5 (6114 had 5, 6112 had 1). The principle says more deaths are acceptable if time falls. A death costs minutes of walking back plus gear risk (no XP, V), so the break-even in the research was "any rise under 3 deaths per seed" at 10 minutes each (V death research 5.2, proposal).
PROPOSED lines, per hero, after the first attempt window:
- Green: at most 1.0 deaths per hero-hour and at most 6 deaths before the first attempt, AND first attempt earlier than the baseline's clvl-18 time (never reached) by at least 500 virtual minutes, the research's own pass line (V 5.2).
- Revisit a rule: more than 1.0 deaths per hero-hour averaged over the night, or any hero with 10 or more deaths before the attempt, or deaths clustering in one area (3 deaths in 15 minutes there triggers the spiral ban R11, V). That is about 3.5x the baseline rate (S).
- Stop and hold: attempts with 0 kills and more than 3 deaths on the attempt itself (the boss kit at clvl 11 may be the limiter, V andy11 doc: "tests whether our kit, not the level, is the real limiter").
The 1.0 figure is a judgement (U): the owner should set it; the table is only meant to make the readout mechanical.

## 6. Minimal first night
Use the Sorceress sheet as is (V `night-final-sheet-2026-12-11.md`, times in EST), changing only the pins of section 3, the seed set and the arm lines (no tapskip arms needed; drop `ANDY_TAPSKIP*`). Commands, from `cd ~/code/d2lod-wt/nightrun` with `T=tools` as in the sheet:
1. 22:52 stop timers; 23:05 `PC_LOAD_MAX=8 T/night-precheck.sh` (GO required; with new `PC_CFG`).
2. 23:30 `T/night.sh pin --dry; T/night.sh pin`; 23:40 `T/night.sh flip --dry`; 23:45 `T/night-precheck.sh --quiet`.
3. 23:50 `ANDY_CLASS=sorceress ANDY_SLOTS=3 T/night.sh drain --go` (the sheet's line without the tapskip variable; V the same tool exports and runs its own dry first).
4. 00:05 `ls ~/.cache/andyrecert/night-<ID>; T/agentreap.sh --list` (3 folders 6110..6112 and no Paladin folder, V); 00:10 and 02:00 `T/night.sh status`.
The Paladin night (B): `ANDY_CLASS=paladin ANDY_SLOTS=4 ANDY_NEED_PAL=500 T/night.sh drain --go` (V Paladin sheet), precheck run with `env -u ANDY_CLASS -u ANDY_SLOTS -u ANDY_NEED_PAL` because the precheck is Sorceress-shaped (V).
Skip the night when: owner gaming, load1 at 8 or more, or a NO-GO that cannot be cleared before 00:20. A row that ends early is not replaced (V). Soaks (Linux 5w) belong to the gate nights, not here (U for 0.1.9: G2/G3 need the new hash too).

## 7. Morning readout checklist
1. `T/morning.sh`: per seed `finished rc 0`, `killed at window end (not a try)`, `STALLED`; `slots alive` 0 before cleanup (V).
2. `python3 -I T/provingground/rowmetrics.py --json ~/.cache/andyrecert/night-<ID>`: clvl, virtual_min, deaths, death_autopsies, gold_end, levelups_vmin per hero.
3. Per hero write down: wall and virtual minutes to the first attempt, attempts, kill or miss (`boss_killed`), deaths before and on the attempt, gold and potions at the attempt, XP/h.
4. Check the label line: Earned, `writes after start: 0`, `config_hash` equal to the pinned one, seed registered. Anything else is Unverified and not a result (V run-labels).
5. `andyrecert.py report --out ... --ledger <folder>/out/*/ledger.jsonl` (one `--ledger` per seed): PARTIAL G1 rows (V sheets).
6. Apply section 5 lines: green, revisit, or hold, and name the rule involved (R1 floor, R5 retry spacing, R11 bans, R4 gate 11).
7. Compare each seed to section 1's 0.1.8 numbers (same seed) and write the table to a probe doc (`docs/probes/`, a new card).
8. Cleanup: `T/agentreap.sh --list` empty; the three timers stay stopped until the owner says (V sheet).

## 8. Open questions for the owner
1. Is the clvl 11 first attempt (`quests.andarielGateLevel` 11, flagged in the deathrules README) really intended? It decides what "time to first attempt" means.
2. Sorceress seeds: pair with 6110..6112 (paired, reused) or fresh 6130..6133?
3. Death-rate lines of section 5: accept 1.0 per hero-hour or give another number.
4. Run A (attribution arms) at all, or only B?
5. Does the 0.1.9 night keep engine e882f88b and the 08:30 window (V `ANDY_WIN_END` default; a longer window needs `ANDY_LONG_RUN=yes` and the owner's go, V andyrecert.sh)?

## 9. Not done
No effcfg run, no dry run of the drain, no read of the ledger for spent seeds, the exact "first Andariel attempt" log marker was not found in a quick read of `rowmetrics.py` (U), `hero_profile: banked` semantics not re-read.
