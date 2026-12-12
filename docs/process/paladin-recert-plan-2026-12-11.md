# Paladin G1 recert plan for the 0.1.8 release candidate (2026-12-11)

> status: current, docs only, nothing run, nothing started. Classic 1.14d, engine d2d (not D2R). Tags: V = read in the named file on origin/main (232dcf3a2) this session, or on the named branch; S = my arithmetic from V data (method given); U = unverified or judgment. Times EST. Owner decision 2026-12-11: 0.1.8 gets real Andariel rows (8 of 10 Earned kills per class, gate G1, ADR 0037) on the exact cut bytes, Paladin first, over several nights, and 0.1.8 is cut as a release candidate (not stable). Sources: G1 options (branch agent/g1options, ac6ba45f6, `docs/process/g1-evidence-options-2026-12-11.md`, cited GO), recert time budget (branch agent/timebudget, 862c3cfe6, `docs/probes/recert-time-budget-2026-12-11.md`, cited TB), [runbook](../probes/andyrecert-runbook.md), [g1-recert-meaning](../probes/g1-recert-meaning-2026-12-10.md) (GM), [M4 Act 2 stall](../probes/m4-act2-andariel-stall-2026-12-10.md) (M4), [night sheet](night-2026-12-11-commands.md) (NS), [run-labels](run-labels.md) (RL).

> UPDATE 2026-12-11 (ready018b): `<cut>` in section 3 means the pinned MAIN commit `$PIN`, never the release-branch tip: Earned needs a commit that is an ancestor of origin/main (V run-labels section 1) and the release branch is never on main. The rc tag does not wait for these rows and the rows cannot gate it (V `tools/didle-gate-check.sh`: rc only warns on MISSING); see [readiness](cut-0.1.8-readiness-2026-12-11.md) sections 3 to 4. `paladintools` (ANDY_CLASS filter, start-by from measured time) is queued and replaces the `ANDY_NEED_SORC=99999` workaround of section 1.4 once merged.

## 0. Answer first

1. V: the Paladin row exists and is registered: `level.fresh-andariel-b-recert`, seeds 6100-6109, spares 6120-6123 (`tools/provingground/scenarios/levelfresh.json`, `data/seeds/heldout.d/andyrecert.json`). No Paladin run has ever been started on the shipped engine in the drain: `~/.cache/andyrecert/sum` holds Sorceress folders 6110-6115 only (V `ls`), so all ten Paladin seeds are still unspent. Little must be created; the gaps are in section 1.4.
2. V/S, the blocker: a recert run has a hard ceiling of 510 wall minutes in the drain (window 00:00 to 08:30, killed at the end, no resume, "not a try") and 600 wall minutes in the row budget. The owner's figure of 600 to 900 wall minutes per Paladin hero does not fit either. At 600 or more, zero heroes can finish in a night. Which per-hero time is real decides everything (section 2); nobody has measured it on the shipped engine.
3. S, the schedule by case (3 slots as the owner set; 6 if the host allows): per-hero 90 to 150 min (old-engine Paladin, GM section 3): 1 night. 400 to 500 min (a Sorceress-like curve): 4 nights at 3 slots, 2 at 6. 600 to 900 min: not possible without a longer window, a raised row budget or a resume harness (owner decision 1 and 2).
4. V: the M4 loop (potion and gold route guard at clvl 18, no merc, chickens at 4 to 22 percent life) is only partly addressed in main (section 4). I would not predict 8 of 10; GM section 3 put the shipped-engine Paladin at 0 of 2 earned.
5. Recommendation: night 1 is a 6-slot Paladin probe of seeds 6100-6105 with a start-by rule matched to a 510 minute ceiling, read at 03:00 and 08:30 for the real per-hero time and the first kills. Do not queue Sorceress alongside (one heavy job class at a time).

## 1. Does a Paladin row exist, and what must be created

### 1.1 The row (V levelfresh.json lines 2675-2741)
`level.fresh-andariel-b-recert`: `expect_label` Earned; matrix class Paladin, seeds 6100-6109; `pre` `{"hero_profile": "banked"}` only (a fresh level 1 hero, no setup writes); trigger `goals reach:30`, knobs `quests.board`, `resource.pointsDecisions`, `resource.gearDecisions`, `boss.retreat`, `leveler.gearScore` all 1, driver `board-taps` with taps den_of_evil, sisters_burial_grounds, search_for_cain, forgotten_tower, tools_of_the_trade, sisters_to_the_slaughter, build `sololeveling_paladin_start`; budget 4000 virtual min, 600 wall min, stop 90 s after `boss_killed`; asserts `no_writes` and `boss_killed` Andariel. Tier map: T4 nightly (V `tiers.json`). Goldens: `tools/provingground/golden/setup-banked.tsv` has no line for `-recert` (the earlier `-b` rows are there); the recert rows are new since that golden (U whether `tools/preflight-local.sh` flags them, it did not on today's main).

### 1.2 Seeds (V RL section 1, `heldout.d/andyrecert.json`)
An unlisted four-digit seed reads Unverified with reason `seed not registered`. 6100-6109 and spares 6120-6123 are registered, "registered_before_any_run": true. Nothing to add. Rule that bites: the register says one attempt per code version (`release_rule.attempts`); the Paladin seeds are unused for any version, so 0.1.8 is their first attempt. A run cut by the window or cap is VOID, not a miss, and takes the next spare in order (6120 to 6123, only four spares: after four VOID runs the class cannot reach 10 valid, U what the owner wants then).

### 1.3 Minutes per hero
| source | Paladin | Sorceress |
|---|---|---|
| runbook and night plan v2 (S, phase 2, old engine `d7e6d7769`) | 64 to 96 wall min | 318 to 490 |
| GM section 3 (V) | 9 of 9 kills, median 456 virtual min, 0 deaths, clvl 18 | 4 of 4, 1,931 to 2,402 virtual min |
| shipped engine, Sorceress measured (TB) | n/a | 4.4 to 6.0 virtual min per wall min; clvl 18 not reached in 510 min on 0 of 6 |
| shipped engine, Paladin (M4 2800, 3800) | clvl 18 reached, 11 failed Andariel attempts, no kill | n/a |
| owner's figure for this plan | 600 to 900 | |

S: 64 to 96 wall minutes is the old-engine median 456 virtual minutes at the lab step rate (456 / 4.9 about 93 wall min); it is consistent. The owner's 600 to 900 reads like a Sorceress-curve guess (2,100 to 2,700 virtual minutes at 4.4 to 6.0 gives 350 to 610 wall min) plus the stall slack. I carry three cases, A 90 to 150, B 400 to 500, C 600 to 900, and say which to plan on only after night 1 (section 2). U: the shipped Paladin's real time to clvl 18; M4 reached it in about 100 wall minutes on a faster Mac host (the 99x speed in the M4 note), the Linux step rate is about 5x.

### 1.4 What must be created or checked (all docs/ops, no Go)
1. A Paladin-first drain order. V `andyrecert.sh queue` prints Sorceress rows first and `drain` takes the next undone queue entry that fits. There is no class filter. No code change needed: set `ANDY_NEED_SORC=99999` so no Sorceress ever fits and the slots take only Paladin (V script: `[ "$left" -ge "$need" ] || continue`). `tools/night.sh drain` passes the environment through (it only exports `ANDY_OUT` and `ANDY_SLOTS`, V). Cleaner would be an `ANDY_CLASS` filter in `andyrecert.sh` (a tools card, not mine, not needed for night 1).
2. The start-by rule for Paladin: V default `ANDY_NEED_PAL` 96 minutes, set for case A. Under B or C it starts runs at 06:54 that the window kills at 08:30 and burns slots for nothing. Set it from the measured time (section 3, 02:30 check): `ANDY_NEED_PAL=510` on the first night means each slot starts exactly one hero at 00:00 and none later; a later restart of the drain (next night) is then exact. V `night.sh drain` refuses to start after 00:20 and at any minute from 00:20 to 08:30 (hard-coded for the Sorceress), so a Paladin-only join later in the window is `andyrecert.sh drain` directly, as in night plan v2 (V `andyrecert2` join).
3. The judge for Paladin. V `andyrecert.py` `ROWS` has `paladin-b-recert` with the row and class, `judge_run` is class-neutral, `report` prints `Paladin: kills x of 10` and the `GATE G1` line (needs both classes at 10 valid for MET; a Paladin-only night prints PARTIAL). V `andyrecert_test.py` exists. U: a Paladin row has never gone through `report` on real data; run the offline test and a dry `report` on a fake out folder before night 1 (docs-only-checkable by the night owner).
4. The tree for the label. The 0.1.8 cut commit must be an ancestor of origin/main with a clean tree on the drain host (RL section 1: Earned needs a clean tree and a commit on main, else Unverified and the judge counts a kill as a miss). `tools/night.sh pin` advances the night worktree to origin/main HEAD (V `git checkout --detach origin/main`), which moves as main moves. For several nights the worktree must stay on the cut commit: `git -C <night worktree> checkout --detach <cut commit>` and write that hash into `~/.cache/tick/night-engine-commit.txt`; `night.sh soak` and `drain` then refuse any other HEAD (V). Do not run `pin` on nights 2 and up. U whether `pin` has a mode for a named commit; if not, that is a small tools card.
5. The engine pin. V `release/fork-pins.json`: commit `e882f88bd`, tag `didle-line-20261209`; `andyrecert.sh` refuses any `PG_D2D_BIN` whose name lacks the first 8 characters (V). Binary name `d2d.line20261209-e882f88b-linuxbuild` (V NS). Group 1 is Go-only, so the engine pin does not change for 0.1.8.
6. The window and night id. One empty `ANDY_OUT` folder per night (`~/.cache/andyrecert/night-<id>`; V `night.sh drain` refuses a non-empty one). Keep one folder per night and give the judge all of them with repeated `--out` (V `andyrecert.py` `--out` is `append`).

## 2. The schedule

Capacity facts (V NP/GO): about 1.2 cores per slot, the knee is 8 concurrent runs on 16 cores (speed 79 percent of baseline), 10 collapses; host rule load1 per core at most 1.5 before adding. The G2 stand-in soak occupies about one slot-equivalent in the same window (V NS). So at most 6 drain slots with the soak, 7 without; owner decision is 3. Every start is `nice 19`; one heavy job class at a time means no Sorceress drain next to the Paladin drain.

| case (hero time W) | what fits in one 510 min window | nights for 10 valid heroes (spares ignored) |
|---|---|---|
| A, W 90 to 150 | per slot 3 to 5 heroes (start-by 150) | 3 slots: 1 night (9 to 15). 6 slots: 1 night with margin |
| B, W 400 to 500 | 1 hero per slot (start only at 00:00) | 3 slots: 4 nights (3, 3, 3, 1). 6 slots: 2 nights (6, 4) |
| C, W 600 to 900 | 0 heroes (killed at 08:30, the row caps at 600) | never, unchanged harness |

S note on B with 6 slots: the speed falls to about 79 percent at 8 concurrent (6 drain plus soak plus a spare), W then grows 25 percent (a 400 min hero becomes 500). Use 5 slots plus the soak if the 01:00 speed reading is under 5.6 virtual min per wall min (night plan v2 gate, V).

More slots later in the window: useless under B and C (a hero started after 00:20 cannot finish before 08:30), useful under A (a freed slot restarts while `ANDY_NEED_PAL` minutes remain). So later slots are the A-case lever only.

Making case C possible needs one of: (a) a longer window for Paladin nights, for example 00:00 to 12:00 is 720 min, still short of 900 (owner rule 2026-12-10: heavy runs only 00:00 to 08:30, so this is an owner exception); (b) raise the row `wall_min` and virtual cap (a data change, goldens refreshed, new attempt hash) and run longer nights; (c) resume from a saved earned hero across nights (GO section 3, a harness card, about one dev day, and the owner accepting that two legs are one fresh hero). I would not choose any until night 1 shows which case holds.

## 3. Exact commands

Night 1 is the Paladin variant of the Sorceress sheet NS. Defaults: three slots (owner), the night worktree on the cut commit. Replace `<cut>` with the 0.1.8 rc commit hash and `<id>` with the date the window ends. Nothing here starts by itself; every start is a `--go`.

### 3.1 Before the night (daytime, read-only or cheap)

    cd ~/code/d2lod-wt/nightrun
    git fetch origin -q && git merge-base --is-ancestor <cut> origin/main && echo on_main    # must print on_main
    git status --porcelain                                  # empty (clean tree is part of the Earned label)
    git checkout --detach <cut> && git rev-parse HEAD > ~/.cache/tick/night-engine-commit.txt   # do NOT run `night.sh pin` on later nights
    env -u D2BOT_RUN go run ./cmd/effcfg --app --check      # expect config hash bfaf8094fdc6
    python3 -I tools/provingground/andyrecert_test.py       # offline judge test
    ls ~/d2d-lab/fork/bin/d2d.line20261209-e882f88b-linuxbuild && readlink ~/d2d-lab/fork/bin/d2d.current

### 3.2 22:55 to 23:50 (same as NS)

    systemctl --user stop d2-pg-nightly.timer d2-nightly-race.timer   # before 23:10
    labrun hosts                                           # load1 per core at most 1.5 before adding (lab rule)
    tools/night.sh status

### 3.3 23:50 arm the drain, Paladin only

    cd ~/code/d2lod-wt/nightrun
    export ANDY_NEED_SORC=99999          # no Sorceress fits: the slots take Paladin 6100.. in queue order
    export ANDY_NEED_PAL=510             # night 1: one hero per slot at 00:00, none later (change after the 02:30 reading)
    ANDY_SLOTS=3 tools/night.sh drain --dry                 # prints "slot N would run ... Paladin 6100/6101/6102"
    ANDY_SLOTS=3 tools/night.sh drain --go                  # waits for 00:00, ANDY_OUT=~/.cache/andyrecert/night-<id>, ttl to 08:35

`night.sh drain` reads the same night id and state file that `tools/morning.sh` reads. If `ANDY_SLOTS=6` is chosen (owner decision 3), the dry run must show load1 per core under 1.5 at 23:50 and the soak count included.

### 3.4 During the night

    tools/night.sh status                                  # 00:30, 02:00, 03:00, 05:00
    ls ~/.cache/andyrecert/night-<id>/*/RUN.txt; tail -n 3 ~/.cache/andyrecert/night-<id>/*/RUN.txt
    # speed reading: the `minute` lines of each bot.log, virtual min per wall min; 5.6 or higher is a clean reading
    # per-hero time: the first finished RUN.txt `rc` line minus its `start`; set ANDY_NEED_PAL from it for the next drain

### 3.5 The stall watchdog (V `stallwatch.sh`, V `andyrecert.sh`)
Armed automatically per run: `stallwatch.sh poll` samples the last `"msg":"pace"` `virtual` value; if it is unchanged for `ANDY_STALL_MIN` minutes (default 10) it appends `STALLED: ...` and `INVALID-STALLED exit 75, not a try, not a pass` to `RUN.txt`, TERMs only that run, and `run_one` returns 75. The slot is released and takes the next seed; the seed stays spent (`done_p` matches `^INVALID-STALLED`), so a stalled seed is not replaced by itself and the next spare in order stands in only by owner/coordinator decision (U: `queue()` lists only the ten primary seeds; spares are not auto-queued, V `andyrecert.sh`). Exit 75 is a harness event, not a bot kill: in the judge it is VOID, not a miss (V `judge_run`: no measured event). Morning check for it: `grep -l INVALID-STALLED ~/.cache/andyrecert/night-<id>/*/RUN.txt`.

### 3.6 08:30 morning check

    cd ~/code/d2lod-wt/nightrun && tools/morning.sh        # one line per seed: rc finished, or "ttl window end, not a try"; KILL or MISS
    systemctl --user start d2-pg-nightly.timer d2-nightly-race.timer           # once `slots alive` is 0
    python3 -I tools/provingground/andyrecert.py report --out ~/.cache/andyrecert/night-<id1> --out ~/.cache/andyrecert/night-<id2> --ledger <ledger.jsonl>   # prints Paladin: K of 10; no --write while only Paladin is done
    tools/agentreap.sh --list | grep andyrecert            # empty

U: where `<ledger.jsonl>` lives (the runbook and NS leave it as a placeholder; without it no run reads Earned and every kill counts as a miss, V `andyrecert.py`). Find it before night 1 (the d2scenario ledger written by `run.sh`); a morning with no ledger is the first thing to rule out.

### 3.7 What counts as a valid Earned row
Per run, all of (V `judge_run`, RL section 1, `andyrecert.sh`):
1. `RUN.txt` has `engine e882f88b` and `tip <cut commit>` (the pinned engine and tree) and an `rc` line (not `ttl window end`, not `INVALID-STALLED`).
2. results.json `boss_killed` Andariel ok, no `cause`, status not VOID, BLOCKED or PENDING.
3. `writes after start: 0` observed in the result state (unknown is not zero; V `judge_run` reads `state.writes_after_start`, missing is -1 and counts as a miss).
4. Ledger `run_label` Earned, which needs: seed registered (6100-6109 or spare 6120-6123), `label_basis` clean tree and `on_main` true, a runner judgment, scored equip policy. A run with any one false is Unverified and counts as a miss, never as a pass.
5. Binary: the bot binary sha is the one built from the cut commit. V RL says only "a clean bot binary"; U whether `label_basis` records a sha. Cheap check for the night owner: record `git rev-parse HEAD` and `sha256sum` of the built bot at 23:50 in the night folder, compare after.
6. A kill with writes after start N above 0 is CHEATED and Unverified, and the run never counts (AGENTS.md CRUTCH RULE).

G1 reads MET only with 10 valid runs per class and at least 8 kills each; with Paladin alone the file reads PARTIAL. RC rule: 0.1.8 is a candidate, so a PARTIAL table is carried with its real numbers in the notes; the stable tag needs MET or the owner's quoted waiver (GO section 6).

## 4. Known Paladin risks from the M4 earned runs and what main changes

M4 (V `m4-act2-andariel-stall-2026-12-10.md`, seeds 2800 and 3800, engine `e882f88b`, no merc): both reached clvl 18, then looped: `not ready: route guard (N healing potions < 5..7); needs 150-210 more gold for healing` (`needs_gold_farm` 360 and 165 times), gold 22 to 26 after reaching 3,000 at clvl 16, potionsUsed 880 and 990, 11 failed Andariel attempts, 222 to 272 chickens, `potion: not drinking because chose chicken first life=4..22% belt=hp=0..6`, lowest Andariel lifePct 93 and 48. Not a navigation stall.

| risk | what main changes (V git log on origin/main) | what it does not change |
|---|---|---|
| lean hero confined to a clvl 4 field (Sorceress finding, TB) | `6beffb219` leanloop: a lean hero from clvl 13 reaches kitFloor tier areas; 0.1.8 notes call it "partial, XP effect unproven" (V draft line 32) | the gold sink: about 90 percent of income buys Minor potions and Town Portal scrolls (TB), so the potion/gold floor can still hold the hero at clvl 18; no reading on the Paladin |
| potion/gold route guard loop at clvl 18 | nothing found on main that changes the Andariel floor, `needs_gold_farm` or the 8-potion boss kit (`andarielKitOn`, `internal/bot/andarielfloor.go`, `routeguard.go`, V per GM) | the loop itself; it burns the wall cap (GM section 3). A stalled-looking hero with a moving virtual clock is NOT caught by `stallwatch` (it only fires on a frozen clock) |
| no merc (`merc=none` raises the Andariel floor from 10 to 11) | merc work is plumbing and readers only: `mercalive` (task.MercAlive hook set in `cmd/d2bot`, V `merc-alive-wiring-2026-12-11.md`), hire window reader fails closed and reads only (V draft line 50), free Rogue claim HELD for 0.1.9 (V `223a898ad`) | the hero never hires; a Paladin recert hero still has no merc, so the floor stays 11 |
| chickens at 4 to 22 percent life, belt empty | no potion-timing change found; roamloop (`01df3f6e3`, `4173c0238`) and `stallwatch` (`58c108769`) fix the frozen clock of seed 6111 (a Sorceress stall), not chickens | `chose chicken first` with an empty belt; Andariel adds (8 to 27 around her) outpace 4 to 9 Minor potions (GM candidate cause, U) |
| harness time-out | stallwatch gives exit 75 on a frozen clock (section 3.5) | a loop with a moving clock: it runs to the 510 min kill (void, not a try) |

0.1.8 draft line 60 already says "The earned hero cannot kill Andariel unaided" (V `docs/releases/0.1.8-draft.md`); the rc notes should keep it unless a Paladin kill is measured. The Paladin 9 of 9 old-engine evidence (lower bound 72 percent) is a prior for a different engine and is not Earned evidence for these bytes (GO section 6).

Early read for the owner: the first two or three finished Paladin runs decide. If they show the M4 shape (clvl 18 and no kill within the hero's first hour at the wall rate, `needs_gold_farm` repeating in `bot.log`), stop adding nights: ten heroes of the same loop prove nothing new, and the right next step is a route-guard fix card, then a new attempt on a new cut (one attempt per code version).

## 5. Owner decisions needed (max 4)

1. Per-hero time and window. Night 1 finds the real Paladin time; but is the owner willing to move the Paladin nights to a longer window or a raised row budget (`wall_min` 600 and 4,000 virtual minutes, a data card) if W is 600 to 900? Without it, case C produces zero valid heroes in any number of nights.
2. Resume across nights (a harness card, about one dev day, GO section 3) versus longer windows. Both change what "fresh hero" means; pick one, or neither and accept PARTIAL.
3. Slots: stay at 3 (4 nights under case B) or 6 (2 nights, speed about 79 percent at the knee, soak in the same window).
4. Stop rule: after how many Paladin runs without a kill does the owner want the campaign paused for a fix card (my proposal: 4 finished runs with no kill, since four misses leave at most 6 of 10 possible, below 8), and may spare seeds 6120-6123 be queued automatically for VOID runs.

## 6. Open items (U)
- Real Paladin wall time per hero on the shipped engine (none measured).
- The ledger path for `andyrecert.py report` (section 3.6).
- Whether `night.sh pin` can take a named commit; otherwise the manual checkout in 3.1 (a small tools card).
- Whether the recert rows need a golden line in `setup-banked.tsv` (section 1.1).
- Glossary: "valid Earned row" is used here as defined in 3.7; proposed text only, I do not edit `GLOSSARY.md` or `docs/decisions.md`.
