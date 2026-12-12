# Softened-rules arm: test the death-rules design on the shipped engine, no hash change (2026-12-12)

> status: research and plan, docs only, nothing run, nothing built (quiet host, the owner's overnight run is live). Card softarm, task 71920 (the brief asked for an id near 74000; `new_task.py` allocated the next free one). Classic 1.14d Normal softcore; nothing here is D2R. Hardcore out of scope.
> Tags: V = read in the repo or held patch this session (file named), S = my inference from V facts (method stated), U = unverified or not run.
> Inputs: `docs/research/death-is-inevitable-act1-2026-12-11.md` (R1..R13), `docs/process/progression-levers-2026-12-11.md`, `docs/research/scenario-overrides-and-hash-2026-12-11.md`, the held stack `~/.cache/tick/held/deathrules-0.1.9.patch` (agent/deathrules @ fd83eb2b6, hash 4d96b7722a05) and `potion-policy-a-0.1.9.patch` (agent/potionA @ eb3e6c395).

## 0. Answer first

1. Four of the six held softenings are NOT hash-changing as overrides, because the engine reads them as knobs: R1 (`route.kitRelaxMin`), R11 (`bot.repeatSiteEscalate`), R4 (`quests.andarielGateLevel`) are knobs today (V, `docs/knobs.md:502, 324, 629`). The overrides ride in `D2SCEN_KNOBS` or a row's `trigger.knobs`, which are never part of the app hash (V, scenario-overrides doc section 1).
2. NOT testable on the shipped build: **R2** (road gate stops asking the Andariel kit profile) and **R3** (lean loop ends at clvl 13) are code changes in `internal/bot/routeguard.go` and `internal/bot/povertyfarm.go` (V, held patch `kitPlanFor`, `leanBelowLevel`). **R5** (retry spacing levels 2 to 1) is quest data `data/questboard/act1.json` (V, patch header), no knob. R3 has no lean knob either: `noPortalLean.potionsBelow` is a data row of `admission.json` (V, death doc table R3); the only switch near it, `route.earlyRoute` 0, turns off far more than the lean rule (V, `povertyfarm.go` condition in the patch), so do not use it as a stand-in.
3. `tools/provingground/run.sh` forwards `D2SCEN_KNOBS`: it sets no env scrub and ends in `exec d2scenario run ...`, which reads `os.Getenv("D2SCEN_KNOBS")` (V, `run.sh` last line, `cmd/d2scenario/run.go:901, 1495`; `pgenv.sh` has no D2SCEN line, V by grep). `andyrecert.sh run` exports only its own vars and calls `run.sh` in the same shell (V, `run_one`). Only U: not exercised in this session.
4. So arm B on the shipped engine is "R1 + R11 + R4 as knobs, R2/R3/R5 still ON". That is a PARTIAL test of the design and, for R2, a pessimistic one (section 3). A pass is real evidence; a fail does not sink the held stack.

## 1. Rule by rule: what the shipped engine (pin e882f88b, hash bfaf8094fdc6) can do

Rules as listed in the death doc; the held stack's treatment from the held README and patch header (V).

| rule | held stack | override on the shipped engine | knob or file | testable |
|---|---|---|---|---|
| R1 potion-floor closure | `route.kitRelaxMin` 30 to 5 | `route.kitRelaxMin=5` | knob, `docs/knobs.md:502` (V) | YES |
| R2 Andariel kit on the road gate | code: road guards ask the road kit always (`kitPlanFor(s,false)`) | none | `internal/bot/routeguard.go` | NO, code |
| R3 lean loop above clvl 13 | code: `leanHero` false from clvl 13, `leanFarAreas` removed | none | `internal/bot/povertyfarm.go`; data `admission.json` `noPortalLean` | NO, code |
| R4 clvl 18 gate | `quests.andarielGateLevel` 0 to 11 | `quests.andarielGateLevel=11` | knob, dark, `docs/knobs.md:629`; existing arm rows use it (V, `levelfresh.json` andy11) | YES |
| R5 retry spacing | `data/questboard/act1.json` andariel `autoRetry.levels` 2 to 1 | none | quest data, no knob | NO, data |
| R11 ban escalation | `bot.repeatSiteEscalate` 1 to 0 | `bot.repeatSiteEscalate=0` | knob, `docs/knobs.md:324` | YES |
| R6 chicken, R7 in-fight, R9, R12 | kept | n/a | n/a | kept |
| R8 Countess floor, R10, R13 | not in the held stack | n/a | `route.towerMinLevel` exists | out of scope here |

(The brief wrote "R1..R11"; R6..R10 are the "keep" rules of the death doc section 4 and are not touched by the held stack, so the arm has nothing to soften there.)

Hash facts (V, scenario-overrides doc and `effcfg.go:204`): a `D2SCEN_KNOBS` layer and a row's `trigger.knobs` land in the per-row scenario hash and the `<result>.effcfg.json` dump, source `env D2SCEN_KNOBS`; the app hash `bfaf8094fdc6` is untouched. `EnvKnobs` accepts numbers only and silently ignores anything else (V, `internal/scenario/d2dargs.go:67-80`): a typo in a knob NAME is caught by `tools/provingground/nightcheck.sh` (every knob key must be a row of `docs/knobs.md`, V header) but a malformed VALUE is dropped silently, so check the dump (section 5).

## 2. The experiment

Question: with the three knob-level softenings on, does a fresh Sorceress reach and attempt Andariel inside the window, with deaths that stay bounded?

- **Arm A (shipped)**: row `level.fresh-andariel-sorc-b-recert`, no override. If tonight's recert already ran seeds 6110 to 6112 on this engine and hash, REUSE those results (same `config_hash`, effective-config.md pooling rule, V per scenario-overrides doc section 4); do not spend a second run.
- **Arm B (knob-testable softenings)**: same row and seeds, `D2SCEN_KNOBS="route.kitRelaxMin=5,bot.repeatSiteEscalate=0,quests.andarielGateLevel=11"`. Everything else equal (build `sololeveling_sorceress_leveling`, `leveler.gearScore` 1, tapskip default).
- **Seeds**: Sorceress 6110, 6111, 6112 (registered, V `data/seeds/heldout.d/andyrecert.json`; spares 6130 to 6133 replace a VOID run). When the Paladin night is armed: Paladin 6100 to 6103 on row `level.fresh-andariel-b-recert`, same override. Note: these are the G1 seeds. An arm run is NOT G1 evidence (scenario-overrides doc section 3, andyrecert.py counts recert rows) and never replaces a control; use a separate `ANDY_OUT` so the drain's `done_p` markers of the real recert are not touched (V, `andyrecert.sh` `out`, `done_p`).
- **Optional arm C** (only if B is ambiguous and a night is spare): B without `quests.andarielGateLevel` (R1 and R11 only). It separates the R4 effect from the rest, and tells whether the gate or the potion floor is the limiter, which is the question the andy11 note left open (V, `andy11-arm-2026-12-09.md`: the arm may stall at the road guard).

### Why arm B is pessimistic for R2 (S)

`andarielKitOn` switches the road kit profile on from `andarielKitFrom - 2` (V, `routeguard.go:576`, kit shopped two levels below the gate level), and `quests.andarielGateLevel` moves that start (death doc table R2). With the gate at 11 the hero is asked for the boss kit's 5 healing potions on the road from about clvl 9, 7 levels EARLIER than in arm A (clvl 16). In the held stack R2 is removed, so the road asks 3. The arm therefore carries the worst of R2 and may stall on the road earlier than the held design would (S, from V code and the death doc; the exact floor numbers 3 and 5 are U: judgment constants, `internal/task/route.go:202`). Read a B stall at the road guard as "R2 not yet removed", not as "the principle fails".

### Measures (per run, from the result JSON, `RUN.txt`, the run log)

1. Virtual minutes to the first Andariel attempt, and to the kill if any (A: 0 of 6 heroes reached an attempt, V, LEV section 4 item 8).
2. Attempts used and outcome of each; clvl at each attempt.
3. Hero deaths and chicken exits before the kill; `death autopsy` lines with step (picker or quest board).
4. Minutes in "closed on potions" state and the share of picker lines naming the floor (the metric behind the 59 percent figure, V death doc R1).
5. Spiral or repeat-site bans: count and longest wait.
6. Stall signals: `INVALID-STALLED`, `ttl`, rc lines. A VOID run is replaced by a spare, not counted as a miss (V, register `claim`).
7. Label and `writes after start: 0` for every run; `config_hash` of A and B and the dump's `env D2SCEN_KNOBS` layer, to prove the arm.

### What would justify merging the held stack (S, my proposal; the owner decides)

Merge case for the hash-changing 0.1.9 stack is made if ALL hold on Sorceress 6110 to 6112, B against A:
- B makes a first Andariel attempt in at least 2 of 3 seeds where A makes none (A baseline: 0 of 6), and the time to first attempt falls by at least 500 virtual minutes on those seeds (the pass line of the death doc section 5.2, V).
- Hero deaths stay bounded: no seed above 15 hero deaths before the first attempt, no ban longer than 60 minutes, no `INVALID-STALLED` (S: the death doc prices a death at 1 to 10 minutes, so 15 deaths is at most about 150 minutes, below the 500 gained; U for the death count at clvl 9 to 13, the older 17 Normal deaths were at clvl 9 to 12 with a median 40 s).
- A single kill is NOT required (a failed Andariel is a retry, the principle). If every attempt fails with 3 tries used, report R4 as the loser and ask for arm C and the R2/R3 code arm before judging R1 and R11.

NOT enough to merge: B equal to A in time to attempt (the knobs are then not the limiter; R2/R3 code is, which only the held build can show) or B faster only because it died more than the 15-death line. N is 3, so this is a go/no-go on direction, not a rate; it never replaces the Earned recert of the 0.1.9 hash (scenario-overrides doc section 4: new hash needs fresh rows).

Stop rule for abort mid-night: a seed with no Andariel attempt after 490 wall minutes is censored (RED), recorded, not rerun.

## 3. Exact commands for a night (NOT RUN)

Prerequisites (V from `andyrecert.sh` header and body): `PG_D2D_BIN` is the lab build of pin `e882f88b` (default found through `LABFORK`), window rules unchanged (00:00 to 08:30 EST; no LONG-RUN without the owner), one slot per run at nice 19, Sorceress needs 490 min left. The overnight owner run uses the same lab: schedule after it, never beside it.

Env override route (no repo change, nothing to merge; recommended):

```
# arm B, Sorceress, one seed per line (each run is the drain's unit; run in the lab lane)
export ANDY_OUT=$HOME/.cache/andyrecert/softarm-B
export D2SCEN_KNOBS="route.kitRelaxMin=5,bot.repeatSiteEscalate=0,quests.andarielGateLevel=11"
tools/provingground/andyrecert.sh run level.fresh-andariel-sorc-b-recert Sorceress 6110
tools/provingground/andyrecert.sh run level.fresh-andariel-sorc-b-recert Sorceress 6111
tools/provingground/andyrecert.sh run level.fresh-andariel-sorc-b-recert Sorceress 6112
```

Or a drain over a subset seeds file (same checks, window-aware, 3 slots):

```
ANDY_OUT=$HOME/.cache/andyrecert/softarm-B ANDY_CLASS=sorceress ANDY_SLOTS=3 \
  ANDY_SEEDS=/path/softarm-seeds.json \
  D2SCEN_KNOBS="route.kitRelaxMin=5,bot.repeatSiteEscalate=0,quests.andarielGateLevel=11" \
  tools/provingground/andyrecert.sh drain
```

with `softarm-seeds.json` a copy of the register keeping `registered_before_any_run` true and `"sorc-b-recert": [6110, 6111, 6112]`, `"paladin-b-recert": []` (the queue reads exactly these keys, V `queue()`). For the Paladin night use `ANDY_CLASS=paladin` and `"paladin-b-recert": [6100, 6101, 6102, 6103]`, `ANDY_NEED_PAL` as the runbook says.

Row route (a permanent arm row, needs its own card, `levelfresh.json` and `tiers.json` are not owned by this doc): copy `level.fresh-andariel-sorc-b-recert` (`levelfresh.json:2743`), change `id` and `title`, set matrix seeds `[6110, 6111, 6112]`, add the three knobs, say "arm, not official" in the notes as the andy11 rows do (V, scenario-overrides doc section 2), and map the tier like `tiers.json:1834`:

```
"id": "level.fresh-andariel-sorc-b-recert-soft",
"matrix": {"classes": ["Sorceress"], "seeds": [6110, 6111, 6112]},
"trigger": {
  "goals": "reach:30",
  "knobs": {
    "quests.board": 1, "resource.pointsDecisions": 1, "resource.gearDecisions": 1,
    "boss.retreat": 1, "leveler.gearScore": 1,
    "route.kitRelaxMin": 5, "bot.repeatSiteEscalate": 0, "quests.andarielGateLevel": 11
  },
  "driver": "board-taps",
  "tap_quest": "den_of_evil,sisters_burial_grounds,search_for_cain,forgotten_tower,tools_of_the_trade,sisters_to_the_slaughter",
  "build": "sololeveling_sorceress_leveling"
}
```

(all other keys, `pre`, `budget`, `asserts`, copied unchanged from the control row; the five base knobs above are the control's V at `levelfresh.json:2743+`.)

Arm C is the same command with `D2SCEN_KNOBS="route.kitRelaxMin=5,bot.repeatSiteEscalate=0"`.

## 4. Checks before and after (all read-only)

- Before: `nightcheck.sh` accepts the knob keys (V header); `andyrecert.sh drain --dry` prints the plan and the engine line. Do not run `effcfg --app --check` for this: it cannot see the arm, and it is expected to print `bfaf8094fdc6` (U, not run).
- After: in each result, `config_hash` differs from arm A's and `<result>.effcfg.json` lists the three knobs with source `env D2SCEN_KNOBS` (V design, scenario-overrides doc section 2); `RUN.txt` has the `tapskip` line, which must match arm A. A dump without the layer means the env was dropped on the way (the one U of section 0 item 3): discard the night and say so.
- Report each result with row, seed, label, `writes after start`, hash and dump path; never label arm kills as G1.

## 5. What this experiment cannot tell (do not skip)

- R2, R3 and R5 are untested here; the 500-minute and 15-death lines are my proposal (S), not an owner number.
- 3 seeds; arms diverge after the first different decision, so "same seed" gives the same start, not paired paths (S: the bot's pick changes the game's RNG consumption; U not measured).
- `potionA` (heal-only portal trips, `resource.healPortalPct` 35) is a NEW knob and hash-changing as a default (V, held README); on the shipped engine it does not exist, so it is not in arm B. It is the likely root fix for R1 and R3 (LEV L1, L2, V), so a pass of B understates the combined stack and a fail of B does not condemn it.
- Hero death count before clvl 14 is U; the death price (about 40 s) comes from October-engine logs (V, death doc section 2.1; engine age U).

## 6. Open questions for the owner

1. Run arm B on the three Sorceress seeds, and the Paladin night after, in the 00:00 to 08:30 window after tonight's recert (not beside it)?
2. Accept my merge line (2 of 3 attempts, 500 minutes earlier, at most 15 deaths), or give another?
3. Is a code-level arm worth a separate card: a lab build of the held branch run as a scenario WITHOUT bumping the shipped pin, to test R2 and R3? It needs a bot binary, not the engine: the bot is built by `run.sh` from the worktree (V, `run.sh` go build d2bot), so a worktree at the held tip may already run on the same engine pin; only the hash and gates differ. U, not tried.
