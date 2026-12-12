# Rules engine tidy replay differential, 2026-12-11

> status: probe result for the dark-launch knob `loot.rulesEngineLate` (enable criterion: "tidy stash/drop decisions replay differential equal to today's tidy table"). Offline, no game, no memory writes. The knob was not flipped.

## Result

0 mismatches in 264,600 replayed tidy decisions (engine Starter preset vs `tidy.Default()` policy). V: run on a lab Mac worker (Go 1.26.3, darwin/arm64, nice 19).

## What was replayed

The existing differential is `internal/loot/lootshadow_test.go` (`TestShadowStarterPackStageNoDisagreements`, the `loot.rulesEngine` stage-2 path) plus `TestEngineTidyStageEqualsToday` and `internal/lootrules` `TestStarterPackEqualsTidyPolicy`. Their committed coverage is small: 2 classes, 1 to 2 pack levels, one stash level. Run as is (`go test -count=1 -p 1 -v -run "Tidy|StarterPack|Shadow" ./internal/loot ./internal/lootrules ./internal/tidy`):

| test | decisions | disagreements |
|---|---|---|
| TestShadowStarterPackStageNoDisagreements | 5,040 | 0 |
| TestEngineTidyStageEqualsToday (real `ShadowPass.TidyDecision`) | 840 | 0 (rows with a stat list are skipped by design) |
| TestStarterPackEqualsTidyPolicy | 432 | 0 |
| TestShadowSellStageDisagreementsAreTheFiveKinds (sell, not tidy) | 6,720 | the documented five sell kinds, by design |

Wider replay (temporary test, not committed, deleted after the run; same body as the shadow pack test): all 7 classes x pack fill {0,30,60,80,90,100} x stash fill {0,50,89,90,100} x marks {none, keep, sell} x every base item in the item table at every quality, identified and not, with and without a stat list (420 fixture units): 264,600 decisions, 0 mismatches, 0.3 s. The two sides compared are `tidy.Policy.Decide` and `lootrules.Compiled.Decide` folded through `norm(ShadowTidy, ...)`.

Mismatches (item, legacy vs engine, which is right by docs/lootrules.md): none.

## What this does not prove

- U: the inputs are synthetic fixtures over the whole item table, not recorded live pack contents; no recorded `loot shadow: tidy` log exists in the repo to replay (grep over the tree finds none). The live shadow counter (`GET /api/lootrules/shadow`, `bot.lootShadow` 1 by default) is the real-traffic equivalent and was not read here (no live bot).
- U: `town.tidyPlan` itself (the `sp.TidyDecision` call in `internal/town/tidy.go:120`, the stat read through `t.unitStats`, `planDecided` ordering and cap) is covered by `internal/town/tidyengine_test.go` (planDecided equals `Policy.Plan` with nothing decided; not re-run here, town tests need game tables).
- U: the sell stage (value 2) is a different question: it differs from today's code in five documented kinds on purpose, and has no equality criterion.
- Unchanged: the "2 h flip window with value 1" of the enable criteria is a live step.

## Recommendation

Enable value 1 (tidy only) for the 2 h flip window: the differential half of the criterion is met (V for the policy layer, U for live traffic). Keep value 2 (sell) dark until the owner accepts the five sell kinds. Retire is not indicated. The knob stays at 0 and the config hash is untouched (this branch changes docs only).

## Commands

```
labrun <mac worker> -- nice -n 19 sh -c 'go test -count=1 -p 1 -v -run "Tidy|StarterPack|Shadow" ./internal/loot ./internal/lootrules ./internal/tidy'
```
