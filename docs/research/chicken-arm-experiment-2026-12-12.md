# Chicken line arm: combat.chickenPct 25 against 10 (and 15), shipped engine, no hash change (2026-12-12)

> status: research and plan, docs only, nothing run, nothing built. Classic 1.14d Normal softcore; nothing here is D2R. Card chickenarm, task 74304 (the id allocator gave it). Same arm mechanics as `docs/research/softened-arm-experiment-2026-12-12.md` (branch agent/softarm, queued #3073, not yet on main).
> Tags: V = read in the repo or the named note this session, S = my inference (method stated), U = unverified or not run.
> Inputs: the read-only parse `chicken-pricing-2026-12-12.md` (held notes, tonight's recert logs 6110, 6113, 6115; later "the pricing note"), the verify note on the softarm doc (held notes), `docs/knobs.md`, `tools/provingground/andyrecert.sh`, `levelfresh.json`, `docs/research/death-is-inevitable-act1-2026-12-11.md` (price of a death).

## 0. Answer first

1. Arm B (`combat.chickenPct` 10) needs no code and no new row: it rides in `D2SCEN_KNOBS` on the existing control row. The knob exists, default 25, range 10..45, `Life percent at or below which the bot leaves the game (Normal, Nightmare)` (V, `docs/knobs.md:86`). An env layer is hash-neutral (V, verify note: `run.sh` ends in `exec d2scenario` with no env scrub; `effcfg --app` blanks `BehaviourEnv`; the env layer shows only in a row's dump as source `env D2SCEN_KNOBS`).
2. The shipped chicken line is 25, not 10 (V, pricing note section 0: effcfg of 6110 says `combat.chickenPct` 25, source default). The owner's 10 percent is the held 0.1.9 branch, so tonight's recert says nothing about 10.
3. The recert logs cannot price the threshold (V, pricing note section 6): 1 of 160 chickens was at or below 10 percent, 70 percent sat in 11 to 25, and P(death | no chicken) is unknown. This arm measures it.
4. HARD PREREQUISITE: run it only on a tree that contains the deskpanic fix (branch agent/deskpanic, not on origin/main when this was written, V `git branch -r --contains` empty). Without it the stat-desk panic (`points.(*Desk).SpendStat`, `desk.go:208`) voids about 1 run in 2: 5 of 17 early relaunches crashed within 1.5 s in the logs of the night (V, panic note). A voided run costs a whole 490-minute slot. State the tip in every `RUN.txt` (the script writes `tip <hash>`, V `run_one`).
5. Gap from the verify note: the control row carries `"expect_label": "Earned"` and `predict.go:60-73` rejects a mismatch (V, verify note (c)). An env arm uses the SAME row, so there is no copy to relabel; whether the env knob changes the judged label is U until one run. How to label: section 5.

## 1. Arms

| arm | chickenPct | how | note |
|---|---|---|---|
| A | 25 (shipped default, the existing recert row, no env) | control row, no `D2SCEN_KNOBS` | rerun on the SAME fixed tree; do not borrow tonight's A (different tree, panic-voided, hash may differ) |
| B | 10 | `D2SCEN_KNOBS="combat.chickenPct=10"` | the owner's number; the held 0.1.9 value |
| C (optional) | 15 | `D2SCEN_KNOBS="combat.chickenPct=15"` | only if B vs A is ambiguous; the in-between point of the 11 to 25 band |

Everything else equal: row `level.fresh-andariel-sorc-b-recert` (build `sololeveling_sorceress_leveling`, knobs `quests.board` 1, `resource.pointsDecisions` 1, `resource.gearDecisions` 1, `boss.retreat` 1, `leveler.gearScore` 1, driver `board-taps`, `pre.hero_profile` "banked", budget 4000 virtual min, 600 wall min, stop on `boss_killed`; V `levelfresh.json`, the row's `provenance`: fresh level 1 hero, zero setup writes). Fresh heroes on every run, no carry-over.

Seeds (V, `data/seeds/heldout.d/andyrecert.json`, same as the softened arm): Sorceress 6110, 6111, 6112; Paladin 6100, 6101, 6102, 6103 on row `level.fresh-andariel-b-recert`. Spares in the register: Sorceress 6130 to 6133, Paladin 6120 to 6123 replace a VOID run (V, row notes). The seeds are G1 seeds: an arm run is NOT G1 evidence and never replaces a control (S, softarm doc section 2; `andyrecert.py` counts control rows only, V verify note). Same seed means the same start, not the same path: the first different decision diverges the RNG use (S, not measured, same caveat as the softarm doc).

## 2. What to measure (per run, from `results.json`, `RUN.txt`, `*.bot.log`, `effcfg.json`)

1. Deaths (hero deaths before the kill or the cap) and deaths per virtual hour. Cost per death below.
2. Chickens per virtual hour, split clvl 1 to 9 and 10 to 14 (the pricing note's table: 2.3/vh and 8.2/vh at 25, V). The log line `chose chicken first life=N%` plus the relaunch causes `chicken / leave game` and `combat abort without a chicken decision` (V, pricing note section 0).
3. Repeat-site chickens: chickens with an earlier chicken in the same fight area within 30 virtual minutes (64 percent at 25, V pricing note section 2), and the densest hour per site.
4. Virtual minutes to the first Andariel attempt, and to the kill if any (G1 baseline 0 of 6 heroes at an attempt in the Sorceress control, V softarm doc LEV item 8, quoted there).
5. XP per virtual hour (total XP over virtual minutes, and per clvl band), clvl at 8 virtual hours (480 vmin), the log/minute line `clvl`.
6. Time lost per exit: virtual minutes from the chicken (or death) to the first minute line where cumulative kills rise (median 1 vmin at 25, V pricing note section 3; baseline 14 to 25 percent of minutes have zero kills anyway).
7. Life at the decision (min, quartiles) so B can be checked to fire at or below 10: if B's chicken lives are still mostly above 10, the knob did not bite (S).
8. Per run: label, `writes after start: N` (must be 0), `config_hash`, the effcfg dump layer, `INVALID-STALLED` / `ttl` / rc lines. A VOID run is replaced by a spare, never counted as a miss.

### What a death costs (price used in the rule)

- Real cost: about 40 s of wall time, no XP lost in Normal (V, `death-is-inevitable-act1-2026-12-11.md` section 2.1, October engine, engine age U; pricing note section 5 quotes the same).
- Virtual cost seen once tonight: 10 vmin from death to the next kill, corpse retrieval failed 3 times and the hero was reset to a new game; 0 XP lost (V, pricing note section 4, one case). Use 1 vmin as central and 10 vmin as pessimistic, as the pricing doc does (V). The measured arm replaces both: report virtual minutes from each death to the next kill.
- Chicken cost: 1 vmin median, about 9 to 11 percent of virtual time at 25 percent (V, pricing note section 3).
- Break-even on minutes alone (S, pricing note section 5): a chicken pays only if P(death | no chicken) times the death cost exceeds the chicken cost, i.e. P above 1.0 to 1.4 at a 40 to 60 s death (never) and above 0.1 at a 10 min death.

## 3. PROPOSED decision rule (PROPOSED; the owner decides, nothing here is a gate)

B (10) is preferred over A (25) if ALL hold on the pooled Sorceress seeds (same tree, same label state):
- XP per virtual hour of B at least that of A (S: less time spent in town and in chicken loops, 9 to 11 percent of time at 25).
- Deaths per virtual hour of B at most A plus N, with N proposed as 0.25 deaths per virtual hour (about one extra death per four virtual hours; at the pessimistic 10 vmin per death that is 10 percent of time and would cancel the gain, at 1 vmin it is 1.7 percent; U, the number is mine, an owner number should replace it).
- No `INVALID-STALLED`, and no seed where the hero dies more than 15 times before the first attempt (the same line as the softarm doc, S).
- B reaches a first Andariel attempt at least as early as A in virtual minutes, or clvl at 480 vmin at least A's.

If B has more deaths but the same or better XP/h, report it as "B trades deaths for time" and let the owner price the death (40 s against corpse failures). If A and B are equal, keep 25 (no change is the default, S). Arm C is run only if B shows more deaths than the line AND better XP/h: it asks whether 15 keeps the gain.

Power: 3 Sorceress seeds per arm is a direction check, not a rate (S). The pricing note itself saw 1 death in 160 chickens, so death counts per arm will be small; a difference of one or two deaths is noise. The Paladin night (4 seeds, 64 to 96 wall min each, V, runbook cost line) is cheap and gives more heroes per arm; use it first for the death count, Sorceress for XP/h and the attempt time.

## 4. Exact commands (NOT RUN)

Same mechanism as the softarm doc, from `andyrecert.sh` (V, header and `run_one`): the script exports only its own variables, builds from the worktree, and `D2SCEN_KNOBS` passes to `run.sh`. The rows and the seed register are unchanged; each arm uses its own `ANDY_OUT` so the `done_p` markers of the real recert (`$ANDY_OUT/ROW-SEED/RUN.txt` with an `rc` line, V) are untouched. The tree must be at origin/main plus the merged deskpanic fix.

```
# arm A (control, no env)
ANDY_OUT=$HOME/.cache/andyrecert/chicken-A tools/provingground/andyrecert.sh run level.fresh-andariel-sorc-b-recert Sorceress 6110
# arm B
ANDY_OUT=$HOME/.cache/andyrecert/chicken-B D2SCEN_KNOBS="combat.chickenPct=10" \
  tools/provingground/andyrecert.sh run level.fresh-andariel-sorc-b-recert Sorceress 6110
# arm C (optional)
ANDY_OUT=$HOME/.cache/andyrecert/chicken-C D2SCEN_KNOBS="combat.chickenPct=15" \
  tools/provingground/andyrecert.sh run level.fresh-andariel-sorc-b-recert Sorceress 6110
# Paladin: row level.fresh-andariel-b-recert, class Paladin, seeds 6100..6103, same env per arm
```

Or the window-aware drain for a whole arm (the queue reads the register; limit it with a subset seeds file, copy of the register with `registered_before_any_run` true and `"sorc-b-recert": [6110, 6111, 6112]`, `"paladin-b-recert": []`; V `queue()` reads exactly these keys):

```
ANDY_OUT=$HOME/.cache/andyrecert/chicken-B ANDY_CLASS=sorceress ANDY_SLOTS=3 ANDY_SEEDS=/path/chicken-seeds.json \
  D2SCEN_KNOBS="combat.chickenPct=10" tools/provingground/andyrecert.sh drain
```

Checks (read-only, V from the verify note): the arm's `<result>.effcfg.json` lists `combat.chickenPct` 10 with source `env D2SCEN_KNOBS` and A's does not; `config_hash` differs between A and B; `RUN.txt` shows the same `tip`, `engine` and `tapskip` lines. `EnvKnobs` drops non-numbers silently (V, `internal/scenario/d2dargs.go:67-80`), so a typo in the value reads as arm A: read the dump before trusting a night. 10 is the range floor, 15 and 25 are inside 10..45 (V, knobs.md).

## 5. Labels

The env arm runs the control row, whose `expect_label` is `Earned`. There is no copied row to edit. What can be said (V = read, U = untried):
- The run labels itself by the runner (docs/process/run-labels.md): a run with a write after start, an unregistered seed, or a dirty or off-main tree is Unverified (V, AGENTS.md). Seeds are registered, so the arm is Earned only if the tree is clean and on main with the fix merged. Run from a clean checkout of main, not a dirty worktree.
- If the env knob makes the judged label differ from `Earned`, `predict.go` rejects the run (V, verify note). U whether it does; the first A and B run settles it. If it rejects, do not edit the row in this card: report it and ask for a row copy `level.fresh-andariel-sorc-b-recert-chicken10` with `"expect_label"` re-judged and a `tiers.json` entry (the softarm doc section 3 shows the row shape with its own `trigger.knobs`).
- Whatever the label, report the arm as "arm, not G1, not official": the `ANDY_OUT` directory name and the effcfg dump are the evidence of the arm, because `RUN.txt` records no `D2SCEN_KNOBS` line (V, `run_one` writes tip, engine, bin, row, tapskip, start only; U whether a later change adds it).

## 6. Slots and the load rule

- Sorceress run: 318 to 490 wall minutes (V, runbook cost line); start-by need `ANDY_NEED_SORC` 490 (V, header); the brief gives 497 minutes as the budget, which is the window `00:00` to `08:30` less the start margin (S, 510 minus a start margin; U for the exact 497). One Sorceress run per slot per night.
- Load: 3 to 4 slots (the brief), `nice -n 19` (V, `run_one`), never beside the owner's overnight run (the softarm doc's rule). `ANDY_SLOTS=3` default for this arm.
- Plan for A and B on 3 Sorceress seeds = 6 runs = 2 nights at 3 slots (night 1: A 6110, B 6110, A 6111; night 2: B 6111, A 6112, B 6112; interleaved so a lost night does not leave one arm empty); arm C adds a third night. Paladin A and B on 6100 to 6103 is 8 short runs and fits one night of 3 to 4 slots with ANDY_NEED_PAL (default 96, V). All of this waits on deskpanic being merged.
- Never start past 00:20 for a Sorceress; a run still going at 08:30 is `ttl`, not a try (V, header): delete its folder to rerun, spare seeds stay unused.

## 7. What this cannot tell

- Only the knob at 10, 15, 25 on a fixed tree; the repeat-site problem (64 percent of chickens return to the same pack, V) is not touched by the line and may dominate (S, pricing note section 6).
- The in-fight predictive chicken rules ("portal cast refused: expected damage reaches 50 percent of life", crowd retreat) fire above the line and are not changed by the knob (V, pricing note section 0; the single death of 6113 happened before the line was reached, so a lower line would not have changed it).
- Hardcore is out of scope; Normal only (the knob says Normal, Nightmare; Hell is not covered by the cited text, U).

## 8. Questions for the owner

1. Is 0.25 extra deaths per virtual hour the right N, or give another?
2. Run Paladin first (cheap, more heroes) or Sorceress first?
3. If `predict.go` rejects the env arm, a card for a relabelled row?
