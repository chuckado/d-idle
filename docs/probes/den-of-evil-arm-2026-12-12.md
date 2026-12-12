# Den of Evil paired arm: plan for the night slots (2026-12-12)

> status: proposal, docs only, nothing run. Card den-of-evil-arm. Owner decides. Tags: V = read in a repo file (cited), S = secondary (prior-art notes of ours, not the upstream source), U = unverified or reasoned.

## 1. The rows already exist (do not add new ones)

The three arms, both classes, and their seeds are on main already (card denarm, TASK-26203, done 2026-12-10). A second set would split the evidence, so this note adds no rows. V (tools/provingground/scenarios/levelfresh.json rows `level.fresh-andariel-{b,sorc-b}-denarm-{sl,sp,ours}`; data/seeds/heldout.d/denarm.json).

| Arm | Meaning | Knobs on top of the base row (V levelfresh.json) |
|---|---|---|
| `-denarm-sl` | SoloLeveling: Den first at clvl 1 | `campaign.denMinLevelMelee/Caster` 1, `denNoKitMinLevel` 1, `kitMinPotions` 1, `denPotionEntry/Stay/WaiverPotions` 0, `denYieldGap` 1 |
| `-denarm-sp` | SoloPlay: Den at clvl 8 | `campaign.denMinLevelMelee/Caster` 8 |
| `-denarm-ours` | control, defaults as shipped (3/5) | none |

Seeds, shared by all three arms so results pair by seed: Paladin 13000 to 13003, Sorceress 13004 to 13007 (registered before any run, V denarm.json). Heroes are fresh, zero setup writes, so the runs are Earned-eligible if the other label rules hold (V docs/process/run-labels.md section 1: judgment, writes after start 0, registered seed, clean tree on origin/main). Arms are scenario-row knobs, so the app hash `bfaf8094fdc6` does not change; the per-row `config_hash` differs by arm (V docs/research/scenario-overrides-and-hash-2026-12-11.md).

Known gap (V row notes): the SoloPlay 1000 gold test and its clvl 9 to 11 skip window have no knob, so `-sp` is the "clvl 8" half only. A gold gate needs a new knob (changes the app hash, see that doc section 4), so it is not part of tonight.

## 2. Hypotheses

- H1 (S: priorart notes, docs/research/barb-sololeveling-read-2026-12-10.md): SoloLeveling takes Den at clvl 1, SoloPlay defers to clvl 8 and 1000 gold. The skill point is the same whenever it is taken; the difference is risk and time.
- H2: a clvl 1 Den costs more deaths than clvl 8 or ours (U: the note above says only "slow", it has no death data).
- H3: Den at clvl 1 is slower in game minutes to clvl 10 but not slower to Andariel, because the quest skill point and the Den XP come early (U).
- H4: ours at 3/5 sits between the two on deaths and time; if so no change is warranted (U).

## 3. What is measured

Per run, from the runner result and the bot log (V field names are in the existing row notes and probes; the XP/h field is U, check the result JSON before the night):
- boss_killed (Andariel) and runner judgment.
- Deaths before the Den clear and after it (bot log; the Den clear time is the quest-complete line, U for the exact string).
- Game minutes to Den clear and to Andariel; game minutes to clvl 10 (XP/h to clvl 10 derived from them, U: needs a level-up timeline in the log).
- Gold at Den clear and at clvl 10 (U: only if the bot log prints gold; otherwise leave out).
- `writes after start: 0`, label, `config_hash` per arm (record all three in the report).
Pair by seed across arms; with 4 seeds per class per arm this is an indication, not a verdict (S: small n, the same caveat as the other 4-seed arms).

## 4. Night slots (proposal)

Load rule: 1.2 cores per slot, total load under 6 (check the worker host with `labrun` top before starting, not `tools/capacity.sh`). So at most 4 slots at once; stay at 2 to 3 if the owner's games run.
- Wall time (V docs/probes/night-plan-2026-12-10.md): Paladin to Andariel 64 to 96 min wall, Sorceress 318 to 490 min wall, with VOIDs at the wall caps.
- Night A: Paladin 12 runs (3 arms x 13000 to 13003), 3 slots in parallel, 4 runs each, about 5 to 6 h (U for tonight's load). Order each slot so every seed has its three arms started close together.
- Night B (only if Night A shows an arm difference): Sorceress 13004 to 13007, one arm per slot (3 slots), 4 runs each is too long for one night (8 h per run, V); run 13004 and 13005 first, the rest on a later night.
- Do not start these with the 0.1.9 deathrules branch in the same night: a changed config hash breaks pooling (V scenario-overrides doc section 4).

## 5. What each result would change (proposal only)

| Result | Proposal |
|---|---|
| `-sl` kills as often as `-ours` with equal or fewer deaths and fewer game minutes | consider lowering `campaign.denMinLevelMelee/Caster` toward 1, with the potion floor kept (needs the owner's go; changes defaults, so a config-hash bump and new pins) |
| `-sl` has clearly more deaths | keep 3/5; note the SoloLeveling rule as not transferable |
| `-sp` (clvl 8) beats `-ours` on deaths without a time loss | consider raising the Den floor to 8 for melee classes |
| all arms within noise | keep defaults; do not spend more slots (S: n=4) |
| any arm VOIDs or hits the wall cap | report as censored, not as a loss |

No default changes from this note; any change is the owner's call and a separate card.

## 6. Open items

- Whether the result JSON carries per-clvl timestamps (XP/h to clvl 10) is U; if not, derive from bot log level-up lines or drop that metric.
- The gold gate (SoloPlay 1000 gold) needs a knob first.
