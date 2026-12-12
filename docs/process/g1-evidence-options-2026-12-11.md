# G1 evidence options for 0.1.8 (2026-12-11)

> status: current, docs only, nothing run (card 65207, task asked as 65900; the id allocator gave 65207). Classic 1.14d, engine d2d (not D2R). Tags: V = read in the named file this session, ESTIMATE = my arithmetic from V data (method given), U = unverified or judgment. Times EST. Sources: the recert time budget is on branch `agent/timebudget` commit 862c3cfe6 (`docs/probes/recert-time-budget-2026-12-11.md`, not on main; cited as TB), [g1-recert-meaning](../probes/g1-recert-meaning-2026-12-10.md) (GM), [run-labels](run-labels.md) (RL), [ADR 0037](../adr/0037-release-gates-and-night-window.md), [cut-0.1.8-plan](cut-0.1.8-plan-2026-12-10.md) (CP), [andyrecert-runbook](../probes/andyrecert-runbook.md) (RB), [night-plan-v2](../probes/night-plan-v2-2026-12-10.md) (NP), [cloud-lab-recheck](../research/cloud-lab-recheck-2026-12-10.md) (CL).

## 0. Answer first

1. V: G1 is "Andariel kill, 8 of 10 seeds per class, shipping engine" (`release/gates.json`, marker `^GATE G1: MET` in `docs/probes/andariel-table-*.md`). ADR 0037 item 2 keeps it a hard gate and has no 7-of-10 fallback (GM section 4). It needs both classes: Paladin and Sorceress, 10 valid runs each (RB, "Judge"). The judge counts only Earned kills with writes after start 0 on the pinned engine (GM section 2).
2. V: the only shipped-engine Sorceress evidence is the six recert heroes (seeds 6110-6115): none reached clvl 18 (gate 344,008 XP) in the 510 wall minute window, best 329,416 XP (TB section 0). Paladin has no shipped-engine run at all (GM section 3; the 12-11 drain started Sorceress only, `coordinator-handoff-2026-12-11.md` line 15).
3. ESTIMATE: an unchanged rerun on today's main (poverty and Blood Moor fixes merged) gives about 3 to 5 Sorceress kills of 10 in one 510 minute night, so G1 does not read MET that way (P(8 or more) about 1 percent, section 3). It reaches MET only with a horizon of roughly 900 wall minutes per seed, which today means a new harness feature (resume from an earned save), not another night.
4. The only options that give 8 of 10 per class by the cut are label changes the owner must make: B (declared start, label Verified from gate, which RL section 4 and 6 exclude from the 8-of-10 count) or E (waive). Option C (speed) is not available in the lab; D (class mirror) is invalid by the gate's own wording.
5. Recommendation (section 7): run A on the 0.1.8 cut bytes anyway as the honest rate measurement (Paladin first, it is cheap), decide the label question for B3/B1 before the first morning read, and be ready to waive with a quote (E) for the rc. Do not tag stable on a PARTIAL table without the owner quote.

## 1. What is fixed (do not relitigate)

- V `release/gates.json`: G1 files glob `docs/probes/andariel-table-*.md`, marker `^GATE G1: MET`. The glob is not version-bound, so a table for the 0.1.7 bytes would satisfy the script mechanically; it would not be evidence for 0.1.8 whose Group 1 changes boss paths (CP line 74, "A Go-only fix that touches internal/boss ... changes shipped boss paths").
- V RL section 1, 4, 6: labels Unverified, Verified (kit), Verified from gate, Earned. "The 8-of-10 pass rule stays on strict Verified until Earned has enough data; Verified from gate never counts toward it." The recert judge counts Earned only, and the recert rows can never read Verified (GM section 2). Nobody has written down that Earned is the gate; GM asked the owner to confirm once (checklist item 1, `morning-0.1.7-checklist-2026-12-11.md` line 97): U whether answered.
- V RL section 5 and 6: a declared start may write the gear tier only (Verified), or level, XP, purse, merc, quest words, waypoints, belt, board plus the tier under a named `gate_profile` (Verified from gate). Nothing may be written after the start (`writes after start: 0`); one gameplay write after it makes the run CHEATED and Unverified (AGENTS.md CRUTCH RULE).
- V rule `d2-gates-never-depend-on-drops` (cited in `docs/research/clvl31-45-sme-answers-2026-12-10.md` line 83): unkitted runs never gate; kits are fixed per level. The recert rows are unkitted earned runs, so they sit in tension with it (GM section 2). Any option with a kit must use the fixed tier files (`data/gearTiers/sorceress.json`, T18).
- V one attempt per code version (`release_rule`, `data/seeds/heldout.json`); evidence binds to the cut commit and config hash `bfaf8094fdc6` (CP, ADR 0037 item 5). A fix after the pin is a new attempt.
- V timeline (CP section 7): Group 1 merged 12-12 daytime, N1 night 12-12 to 12-13, N2 12-13 to 12-14, best case stable 12-14, realistic 12-15 to 12-16. So at most two full nights (N1, N2) of worker-host window exist for G1 on the cut bytes; a third (12-14 to 12-15) delays stable by a day.

## 2. The measured Sorceress curve (from TB)

V per seed at the 510 minute kill (TB section 0, 4): 6112 329,416 XP clvl 17 (4.9x, 14.6k short); 6113 331,198 (about 6.0x, 12.8k short); 6110 291,773 (52k short); 6114 229,794 (114k); 6115 221,675 (122k); 6111 killed early at 200,749 (clvl 15). Poverty or lean mode held 961 of 2,496 virtual minutes (38 percent) in 6112, 400 of them in Blood Moor at 5.3 XP/min (TB section 0). Late rate 79 XP per virtual minute (TB section 4).

ESTIMATE, wall minutes to clvl 18 plus the walk to Andariel, as run (no fix), using the remaining XP over 75 to 79 XP/vmin and each seed's own speed (6112 4.9x, 6113 6.0x, 6115 4.4x, others 4.9x assumed):

| seed | to clvl 18 (wall min) | method |
|---|---|---|
| 6113 | about 537 | TB section 4 (V quoted) |
| 6112 | about 545 | TB section 4 (V quoted) |
| 6110 | about 650 | 508 + 695 vmin / 4.9 |
| 6114 | about 820 | 508 + 1,520 vmin / 4.9 |
| 6115 | about 880 | 508 + 1,630 vmin / 4.4 |
| 6111 | not estimable | killed at clvl 15; its frozen-clock bug is the `roamloop` fix (git log 01df3f6e3) |

Add 20 to 60 wall minutes for the Monastery road, Catacombs 1-4 and the fight (ESTIMATE; the 13 Andariel tap windows were 1 to 29 vmin each, TB section 1d, but the road to them was not separated).

With the Blood Moor loop gone the same hero reaches clvl 18 at about 2,090 vmin, 427 wall min at 4.9x, 348 at 6.0x (V TB section 4; the old engine's four earned Sorceress kills took 1,931 to 2,402 vmin, GM section 3). Fixes now in main: `roamloop` (merged, `9fa36a523`), `leanloop` partial, `w-brcount` (TB header). The farm band data fix is held for 0.1.9 and is only a 1.7 to 3.3x gain on one row (xp-reconcile, quoted in the brief), so it is not assumed here.

Per-level minutes without the loop (V TB section 4): clvl 13 169, 14 257, 15 185, 16 423, 17 680 vmin. Start of clvl 13 is minute 375. These give the B-option savings below.

## 3. Option A: rerun the fresh-start rows unchanged

Label Earned, valid for G1 (the intended path). Row `level.fresh-andariel-sorc-b-recert` (seeds 6110-6119, spares 6130-6133) and `level.fresh-andariel-b-recert` (Paladin 6100-6109, spares 6120-6123) on the 0.1.8 cut bytes.

Fraction reaching Andariel in 510 wall min:
- As run (V data above): 0 of 6 reached clvl 18, so 0 of 6 attempted. Within 600 wall min about 2 of 6 (6112, 6113 plus the attempt); within 700 about 3 of 6; within 900 about 5 of 6 (ESTIMATE, section 2).
- With today's main fixes (ESTIMATE): the 2,090 vmin figure moves the 6112/6113 type to about 350 to 430 wall min. The weaker seeds (6110, 6114, 6115) shared the same loop (38 to 59 poverty on/off cycles per seed, GM/TB section 6) but 6114 and 6115 also hit Blood Raven `too_weak` (TB section 4), so I assume about half of seeds reach clvl 18 with an attempt inside 510 minutes: 3 of 6, range 2 to 5.
- Kill given an attempt (U): 4 of 4 on the old engine (GM section 3, lower bound 47 percent), and 0 of 2 on the shipped engine's earned Act 2 Paladin runs (GM section 3, those stalled at gold and potions, root cause reported fixed, handoff line 138). Take 0.75 (range 0.5 to 0.9).
- Expected Sorceress kills of 10 in 510 min: about 10 x 0.5 x 0.75 = 3.8 (ESTIMATE). Binomial P(8 or more) at p=0.375 is about 1 percent; at an optimistic p=0.7 (reach 0.8, kill 0.9, rounded) about 38 percent. So MET after one worker-host night is unlikely and MET after N1+N2 cannot be better, because the same 510 minutes cap every seed.

Horizon needed: for 8 of 10 the 8th-best seed must finish, which as run is about 880 wall min (the 5th of the 6 measured, scaled to 10 seeds), with fixes ESTIMATE 600 to 700 wall min. Row budget today: wall 600, virtual 4,000 vmin (V TB section 5; 4,000 vmin is 645 wall min at the 6.2x baseline), so even the row caps stop it near 600 to 650. Window: `andyrecert.sh drain` kills a run at the 08:30 window end ("ttl window end, not a try", V RB) and refuses a Sorceress start after 00:20 (`ANDY_NEED_SORC` 490, V NP). There is no resume; a killed run is not counted.

Two nights: only if a run can continue from a saved hero. RL section 1 allows "an EARNED-chain save" as an Earned start, and split snapshots exist for the earned runs (den, blood_raven, cain, countess; V `docs/probes/earned-snapshots-2026-12-08.md` section 2 and 3), but no `before-andariel` or end-of-window save is exported and no `earned export` verb exists (V same, section 3 items 1, 2). U: that the recert drain's runs write snapshots at all. Building resume is a harness card (not mine): export a save at the window end, stage it with `pre.from_save`, tag the second leg Earned-chain. The judge (`andyrecert.py`) would need to join two legs into one run, and the 600 wall budget and 4,000 vmin cap raised. Cost: one worker-host dev day plus the owner accepting that a two-leg run is one "fresh hero" (U; they would be, since no write happens between legs, but the engine bytes must be identical across the two nights).

Capacity (V NP, CL): about 1.2 cores per run, knee at K=8 on 16 cores, speed 6.2 vmin per wall s flat for K=4 to 8, 79 percent of that at 8, collapse at 10 (19 to 40 percent). 10 Sorceress seeds need two nights (6 then 4, CL baseline row). Paladin runs take 64 to 96 wall min each (RB; old engine, U on the shipped one) so ten fit in one night in two extra slots; I would run them first, because their result decides whether Sorceress matters (GM section 3: two shipped-engine Paladin stalls).

Expected valid rows by the cut: Paladin up to 10 (N1); Sorceress 6 (N1) plus 4 (N2), of which about 3 to 5 kills (ESTIMATE). Owner decision needed: none to run it; a decision to accept PARTIAL (E) or change the horizon. Risk: it can end PARTIAL on N2 morning, one day before the earliest stable date, leaving no time for a second attempt (one attempt per code version).

## 4. Option B: a declared SETUP start

Three variants, all with a SETUP write before the start and zero after.

| variant | start | label (V RL) | counts for 8 of 10 today | saves (V TB per-level minutes, ESTIMATE wall at 4.9x) |
|---|---|---|---|---|
| B1 | existing `official.sorceress-andariel-t18-town` (clvl 18, T18 kit, Rogue merc, purse 2,900, `gate_profile andariel-town-gate`, V `official.json`) | Verified from gate once its profile is declared and the row reruns on a registered seed; it printed Unverified before (V `official-rows-label-2026-12-08.md`) | no (RL section 6: reported on a separate line) | saves all 2,090 vmin; about 45 vmin per run (row budget), 10 seeds in one night |
| B2 | new gate profile "clvl 16" (level, XP, fixed kit tier, belt, purse, merc) | Verified from gate | no | saves up to clvl 16 start; remaining about 1,103 vmin (423 + 680) = about 225 wall min |
| B3 | `pre.from_save` an earned snapshot (countess split, clvl 14 to 15) | Earned (EARNED-chain save, RL section 1) | yes, if the owner accepts "chain" | remaining about 1,288 vmin = about 263 wall min from clvl 15 |

V: B1 is already measured: 10 of 10 Sorceress kills on seeds 9600-9609 and 10 of 10 Paladin on 9500-9509, labelled EXPLORATORY because the Mac lab had no git root; the later 12-cell official runs were 12 of 12 GREEN but `Unverified, OFFICIAL [CHEATED setup]` (V `official-town-2026-12-06.md`, `official-rows-label-2026-12-08.md`). Those ran on an older engine, not `e882f88b` (U which; the 12-08 cells are on origin/main af8496ef9).

What ADR 0037 accepts (V text): it says "the Andariel table (8 of 10 per class on the shipped engine) stays a hard gate" and names no label. The label rule is RL section 4 and 6 plus `release_rule` ("Verified from gate never counts toward it"). So B1 and B2 need an owner rule change, not an ADR 0037 change: a one-line decision that "Verified from gate counts toward G1 for 0.1.8", and `andyrecert.py` plus the `GATE G1` header wording changed to say it (GM section 6 proposes wording; it must not read "earned", V GM section 4).

Honesty and the kit rule: B1 and B2 write a fixed tier (the file `data/gearTiers/sorceress.json`, V) so they obey `d2-gates-never-depend-on-drops`; the claim is "kit-solid Sorceress at clvl 18" and nothing about the economy that produced the clvl 18 hero. GM section 4 says exactly this: a kit claim and an earned claim are separate evidence; the stall found tonight is in the earned economy (poverty and lean loop, section 2), which B1 hides. A B1 pass says nothing about whether a player's hero gets there. It is a legitimate "fight" certificate and a misleading "release" one, unless the notes say both facts (not done in `docs/releases/0.1.8-draft.md`, U).

B2 adds one problem: a clvl 16 hero with no earned gold is still poverty-bound (the stall at the gold and potion floor, GM section 3), so a declared kit must include belt and purse, which then is B1 with less XP. B2 has no row and no register entry; it needs a data card (the profile, goldens, seeds registered before use) and about a night of exploratory runs first, so by the cut it yields no more than B1 and costs more. I would not build it.

B3 keeps Earned, but its 10 runs fork from at most 6 parent heroes (the recert six) unless new recert runs are made to the countess split, and the parent bot was the pre-fix one. The 10 are then not "10 fresh seeds"; the wording becomes "10 continuations from an earned clvl 15 save". Valid under RL section 1 (EARNED-chain save); needs the owner to accept the wording and the "fresh" rule in `release_rule` to be read as "fresh seed", not "fresh hero" (U).

Expected valid rows by the cut: B1 10 per class (one night, about 10 wall min each, cheap) but label Verified from gate; B3 about 6 (N1) to 10 (N2) per class, Earned, only after the harness can export and stage the save (a card, not done: V earned-snapshots section 3 item 4 and 5). Decision: B1/B2 owner rule change (counts or not); B3 owner wording plus a harness card. Risk: B1 is the cheap way to tick a box with a claim the stall evidence contradicts; the owner has to choose it knowingly.

## 5. Option C: the virtual-clock speed knob (`--time-scale`, PR #855)

V `docs/d2d-lab6.md` line 15 and `docs/d2d-backend.md` 277-292: the fork already carries `--lockstep`, `--time-scale`, `step`, `clock` (patch P2, kept in the shipped engine line `didle-line-20261209`). `--time-scale N` sets `virtual_ms = base + N x real_elapsed` in free-running mode; `--lockstep` replaces it: virtual time advances only on `step n`, one 40 ms world frame each, no pacer (design item 3). The lab runs in lockstep: "the Pacer steps the game as fast as the host allows" (V `docs/probes/wallclock-vs-gameclock-2026-12-07.md` line 9). So the 4.8 to 6x is the host's step rate, set by render and logic cost per frame (design item 4: render 8 to 20 ms per frame; `--no-render` while stepping "likely 20x or more", marked U there), not by a scale argument. Passing `--time-scale` under lockstep changes nothing that the bot sees (U on exact fork behaviour; the fork code is outside this repo).

Limits (V NP, CL): speed is flat at about 6.2 vmin per wall s from K=4 to K=8 concurrent runs and falls at the knee; the recert drain ran with load 37 on 16 cores, including agents, and measured 4.4 to 6.0x (V `coordinator-handoff-2026-12-11.md` line 135 and TB). So there are two levers, neither a knob: (1) a quiet host: agents off the worker host 00:00 to 08:30 could move 4.9x to about 6.2x, +26 percent (ESTIMATE), which pulls 6112 and 6113 from about 545 to about 430 wall min but changes nothing for 6114 and 6115; (2) more cores (the cloud comparison in CL: 12 slots, one night, about 3 dollars spot, speed per vCPU unmeasured, licence question open). `--no-render` stepping would be the real multiplier; whether the shipped build already skips it is U.

Validity: a faster step changes no label (labels read writes and basis, not speed, V RL section 1). Two risks: the lab's `gclock` deadlines are plain wall deadlines (V wallclock doc line 9), so a faster host moves bot time-outs relative to game time; the doc lists the sites fixed so far (cmd/bossrun, boss, combat) and says "b-cap" sites remain on the wall clock (V same doc, class (b-cap)). A speed change is a confound for deaths (V NP: "host load confounded with deaths" in phase 2, quoted in CL). The knob also is outside the engine pin: changing the engine binary or flags creates new bytes, which means a new G1 attempt (RB: the harness refuses any binary but the pinned name).

Expected valid rows: none gained from the knob itself; a quiet host gives about 3 to 4 Sorceress kills by N1 instead of 3 (ESTIMATE). Owner decision: none for the quiet host (it is a scheduling choice, the coordinator can do it); a cloud run needs the owner's account and licence call (CL). Risk: low for the quiet host, high for any engine change after the pin.

## 6. Options D and E

### D: stand-in rows and class mirror

- Stand-in: the `DIDLE_DEV` soak with scripted taps (ADR 0037 item 1) is a G2 progression check and records `h4` floor only; it takes the player's taps, not the Andariel table. V ADR 0037 item 2 names the Andariel table as its own gate on "the shipped engine". It is not a substitute: no kill assert, no 10 seeds.
- Class mirror: V `release/gates.json` says "8 of 10 seeds per class"; the table covers Paladin and Sorceress only (GM section 2). Counting Paladin kills for Sorceress, or the old-engine kills (9 Paladin, 4 Sorceress on `d7e6d7769`, GM section 3) for the shipped engine, breaks "per class" and "shipping engine". The Barbarian rows (6300-6309) wait for the 0.1.9 stack (handoff line 154). Verdict: invalid, not offered. The one honest use is the old-engine evidence as a prior in the notes (lower bound 72 percent for Paladin 9 of 9, GM section 3), labelled as old-engine and not Earned for 0.1.8 bytes.

### E: waive G1 again for 0.1.8

Precedent: 0.1.7 waived "G1 Andariel evidence" and the stand-in progression gates (V CP line 49, "Waived 0.1.7 gates to re-test"). V mechanics: a waiver is an owner statement quoted in the release commit message and in `docs/releases/<version>.md` (V `cut-0.1.7-owner-brief-v2-2026-12-10.md` step 4 and `morning-0.1.7-checklist-2026-12-11.md` line 97, 98); the gate script still prints MISSING or PARTIAL. Earlier briefs said "do not waive, no 7-of-10 fallback" (GM section 4, brief v2 step 5); that is a coordinator reading, the owner can waive. ADR 0037 does not need amending to waive; it would need amending (owner decision, one line in `docs/decisions.md`, written by the coordinator) to change the label rule or the hard-gate list.

The exact decision the owner would make, in words to quote:

> "G1 (Andariel table, 8 of 10 per class, shipping engine) is waived for 0.1.8. Evidence is the report-only reduced recert (K of M kills per class, label Earned, engine e882f88b, commit <hash>) and the note that the earned Sorceress economy stalls below clvl 18 in the 510 minute window (recert time budget). 0.1.8 is Go-only with config hash bfaf8094fdc6 unchanged; the table is required again for 0.1.9 (hash-changing). Not claimed: that an earned hero kills Andariel on this engine."

Then: `docs/releases/0.1.8.md` carries that line, the gate check prints G1 PARTIAL or MISSING, and the commit message quotes the waiver. CP section 8 item 3 already recommends "carry a WARN plus a non-blocking reduced recert (recommended, U)".

Expected valid rows by the cut: N1 and N2 still produce an A-type table (about 3 to 5 Sorceress kills, up to 10 Paladin), reported not gating. Risk: a second consecutive waiver of the one gate that measures the product's headline claim (the hero reaches and kills Andariel unaided), with a measured stall behind it; the stable release then ships a claim the evidence does not support. It also means the 0.1.9 attempt carries the whole load, with a Barbarian row added (handoff line 48).

## 7. Comparison

| option | label | valid for G1 as written | wall time | cost | expected valid kills by the cut (ESTIMATE) | owner decision |
|---|---|---|---|---|---|---|
| A fresh rerun, 510 min | Earned | yes | N1+N2 (12-12 to 12-14) | worker-host nights | Sorc 3 to 5 of 10, Pal up to 10 of 10 if the shipped engine kills | none |
| A2 two-leg resume | Earned (chain) | yes if owner accepts | 2 nights per seed, 20 seeds in 3 to 4 nights | harness card, about 1 dev day | Sorc 6 to 8 of 10 | wording of "fresh"; horizon |
| B1 T18 town rows | Verified from gate | no, owner rule change | about 10 wall min per run, one night | profile declaration, 20 seeds | 10 of 10 per class (old engine: 10 of 10) | count it, knowingly |
| B2 clvl 16 profile | Verified from gate | no | about 225 wall min per run | data card, exploratory night first | no gain over B1 by the cut | not worth building |
| B3 earned save | Earned (chain) | yes if owner accepts | about 263 wall min per run | harness card (export, stage, judge) | Sorc 6 to 10 of 10 after the card | wording of "fresh" |
| C speed knob | n/a | n/a | quiet host +26 percent | scheduling | +0 to 1 kill | none (quiet host); cloud needs the owner |
| D mirror, stand-in | invalid | no | n/a | n/a | 0 | none |
| E waive | n/a | no (waived, quoted) | 0 | 0 | A-type table, non-gating | the quote above |

## 8. Recommendation

1. Run A on the 0.1.8 cut bytes regardless, with Paladin first (10 runs, about 5 per slot, 64 to 96 wall min each, V RB) and Sorceress 6 then 4. It is the only evidence that is Earned and valid today, it measures whether the shipped engine kills at all (the 0.1.7 stall risk, GM section 3), and it costs nothing the other options need. Keep the quiet host rule for 00:00 to 08:30 (C lever 1). Pin the bytes before N1 (CP section 7) and do not change them: one attempt per code version.
2. Start the harness card for A2 or B3 (export a save at window end, stage it, join legs in `andyrecert.py`) only if the owner wants a chance at MET before 12-16; it is the one route to 8 of 10 Earned Sorceress kills without lowering the gate, and it also helps the 0.1.9 table. Do not start B2.
3. Ask the owner two questions, once, before the N1 morning read: (a) does Earned count for the 8-of-10 rule (still open, GM section 4); (b) if G1 reads PARTIAL on 12-14, will they waive with the section 6 quote, or hold the stable tag. Offer B1 only as a labelled "kit-solid at clvl 18" side line in the notes, never under the G1 line, because the stall evidence says the economy, not the fight, is the weak part (TB section 0).
4. Default if no answer: carry the report-only reduced recert, WARN, and cut the rc, not the stable (CP recommendation, U); the stable waits for the table or the quoted waiver.

## 9. Open questions

- U: do the recert drain runs write the countess split snapshot and where it lives (needed for B3 and A2).
- U: shipped-engine Paladin kill rate; none measured. If the first two Paladin runs miss quickly, read it as the Act 2 stall reproducing (GM section 3), and A and B3 both change meaning.
- U: whether the fork honours `--time-scale` under `--lockstep` and whether `--no-render` stepping is already on (fork code, not in this repo).
- U: whether 0.1.7 G1 ended MET, PARTIAL or waived; the 12-11 04:02 status was MISSING with Sorceress slots running (V handoff line 11 and 15).
- Glossary: "Verified from gate counts toward G1" would be a new rule line for `release_rule`; proposed text only, I do not edit `docs/decisions.md`.
