# Class fallback audit, 2026-12-10

> status: current. Rule: AGENTS.md "Build flexibility" (no silent fallback to the Sorceress or another class).

Searched internal/plandata, internal/bot, internal/combat for lookups that pick a class table for an unknown class. Tags: V = read in code and run in a test.

| # | Where | Behaviour | Verdict |
|---|---|---|---|
| 1 | bot `Plan.stepsFor` | class with no ClassSteps walked `p.Steps` (shared progression rows, Sorceress-shaped) | FIXED (V): after `ApplyFarmBand` a class outside the schedule's families gets no rows and one slog error naming it. Knob off keeps the documented legacy rows |
| 2 | `ApplyFarmBand` / martial family | classes with no active v3 plan take the family bands | LEFT: sharing is explicit data (`farmband.json` families); an unknown class is an error in `FarmBand.Family/Bands/Pick` (V, already tested) |
| 3 | combat `SelectProfileChecked` | profile with no used skill: best-scoring profile of any class | LEFT: deliberate misread-class guard, own-class profile first; unknown class still errors |
| 4 | combat `attackOrder`, `buffOrder`, `Layout` | hard Sorceress | LEFT: test-only helpers, no production caller (V, grep) |
| 5 | combat `lifeFactorPct`, `classOptions` | unknown class gives no factor / empty workaround | LEFT: never another class's value |
| 6 | bot task.go `BRHigh` | class list in Go, others false | LEFT: a class check in Go, not a fallback; belongs to the build-flexibility audit |

plandata Family/Bands/ladder runewords/boss levels/chores/catalog/actgates already return errors naming the class.
