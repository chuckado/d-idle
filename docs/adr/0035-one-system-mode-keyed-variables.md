---
status: accepted
date: 2026-12-07
decision-makers: user
---
# 0035: One difficulty-agnostic system, mode-keyed variables (hardcore)

Source: owner, 2026-12-07, correcting how the 2026-12-05 hardcore rule was written down: "when I said softcore and hardcore should be identical I meant we shouldn't be making design changes around differences, but rule changes are fine: the chicken rules should be different; hardcore is much more difficult and literally unforgiving, one death in the run is over, so the chicken rules would necessarily have to be different to even succeed. What I meant was we shouldn't have a different routing system for hardcore; we might be able to tweak the variables in the existing routing system, that's fine, but the actual system itself should be difficulty agnostic."

Applied (proposed, 2026-12-14) by [ADR 0042](0042-softcore-boss-room-reflex.md): the softcore boss-room reflex is a mode-keyed row; hardcore keeps today's rule.

Amends [ADR 0034](0034-no-live-questions.md) (hardcore parity): the last sentence of its item 1 ("Softcore and hardcore differ only in what follows a death") and its second "What was built" bullet ("no hardcore risk rows, no hardcore default, the `hc` field is a constant in the key"). Neither is rewritten; this record says how they are read from now on. Design note: [mode-keyed-variables-2026-12-07](../design/mode-keyed-variables-2026-12-07.md).

## Decision
1. **One system.** Softcore and hardcore run the same routing, plan, executor, quest board, policy sheet, decision catalogue and gates (kit gates, boss readiness gates). There is no hardcore routing system, no hardcore plan, no hardcore-only code path in plan, route, nav, combat or boss code, and no class literal added for it.
2. **Per-mode variables are allowed and expected.** A variable of an existing rule may take a different value in hardcore: chicken (leave-game) lines, retreat lines, potion floors and town-trip potion minimums, the town-portal-versus-leave-game choice at low life, boss-fight risk thresholds (retreat, chicken, crowd lines, pull minimums), and the default position of an existing risk dial. The rule that reads the variable is the same code in both modes.
3. **The mode is a key into data, not a branch in code.** A mode value is a row in the data or knob table it belongs to (default row = softcore, optional hardcore override row), resolved once when the character loads. Code reads the resolved value and never asks which mode it is in, except for item 4.
4. **The consequence branch stays.** What follows a death differs because the game differs: a hardcore hero has no corpse run, no gold sweep, and its run ends. These branches (`internal/bot/death.go`, `internal/bot/goldsweep.go`) remain the only places code reads the hardcore flag.
5. **The decision data stays mode-blind.** The `hc` field of the decision key stays a constant (TASK-2341); the decision catalogue picks the same kind of action in both modes, and the thresholds that make that action fire come from the mode-keyed variables of item 2. Hardcore rows in the decision data or a hardcore default are still not allowed.
6. **Values need evidence.** A hardcore row ships with a starting value tagged S (inferred) and becomes measured only through a hardcore arena cell (character flag set, uncheated, registered seeds, A/A noise) as described in the design note.

## Consequences
The 2026-12-05 parity work (TASK-2341) stands: it removed mode branches from the decision data, which this record keeps. What changes is that per-mode values of existing knobs and data rows are no longer forbidden. Hardcore itself stays unbuilt until the T4 acceptance (docs/decisions.md Current truth); the follow-up cards in the design note build the mechanism first and the values when hardcore play exists.
