# Gate conflicts: owner per OPEN conflict (2026-12-12)

> status: current. Docs only: no data, code or knob changed. Author: Claude (agent gateown2). Follows [gates-conflicts-2026-12-08](gates-conflicts-2026-12-08.md) and [gates-synthesis](gates-synthesis-2026-12-08.md). Tags: V = read in this worktree (origin/main adb520656) today; S = from the cited doc; U = inference.

## 1. Result: no conflict is OPEN as a decision

Later cards settled all eight: `data/gates/owners.json` (card gateown, 2026-12-10, V, `status` per row) and `dde1ecd47 resistown` (V, git log). Config hash: nothing here moves it (the owners registry is test-checked only, V `owners.json` note).

| # | Conflict | State | Evidence |
|---|---|---|---|
| 1 | Resist floor 20/25 vs 10/30 | SETTLED (was the one OPEN row on 12-08) | V `internal/leveler/resistgate.go:13-14` still 20/25 post-penalty; V `data/questboard/readiness.json` kit has only `minPotions`, tag says `kit.minResist` removed, board asks `leveler.ResistGate` (commit dde1ecd47) |
| 2 | admission.json vs act2plan.json floors | SETTLED, pinned | V owners.json row 2 (owner `admission.json` `minMaxLife`; act2plan display, golden test + `TestAct2PlanShape`) |
| 3 | `act2.json` legacyFloor | SETTLED, display | V owners.json row 3 |
| 4 | Andariel level text | SETTLED, closed | V `actgates.json` rows 15/14/18; owners.json row 4 |
| 5 | Den level knobs vs legacyFloor | SETTLED, display | V owners.json row 5; knobs `campaign.denMinLevelCaster` 5 / `Melee` 3 (docs/knobs.md) |
| 6 | Forgotten Tower 14 vs board 15/14 | SETTLED, display | V owners.json row 6, `task/campaign.go:133` 14 |
| 7 | Death budget 3 vs 5 | SETTLED, different units | V owners.json row 7 |
| 8 | Andariel act gate vs boss abort | SETTLED, different questions | V owners.json row 8 |

## 2. Residuals worth a decision (not conflicts of the eight)

R1. `act2plan.json` `entry` levels (e.g. 21 for the Claw Viper slice, V `act2plan.json:104`) vs `admission.json` `minLevel` 18/20 (V `admission.json:14`). Only reachcheck and the sweep generator read act2plan (S conflicts doc row 2), so the bot is unaffected. Proposed owner: `internal/plandata/admission.json` `minLevel`; act2plan `entry` stays the chooser's slice start (U, they answer different questions: where a slice starts vs the entry floor). Action: a one-line note in act2plan `_comment`, or a test asserting entry >= admission minLevel. Hash-neutral cleanup (data read by tools only; U that `effcfg` does not hash act2plan, unchecked here: run `go run ./cmd/effcfg --app --check` before and after to confirm).

R2. `actgates.json` `minResist` 0 (V lines 8-10) is a third resist number beside the leveler floor. It is a Normal-only act-boss row and 0 passes (V `plandata/actgates.go:18`). Keep; if removed, the loader field goes too. Hash-neutral if the field is unhashed (U; same check).

R3. Death budget naming (row 7) is documented only in owners.json; `docs/knobs.md` has no unit note. Docs-only cleanup, hash-neutral.

## 3. Verdict

Nothing needs the 0.1.9 stack. R1 to R3 are optional hash-neutral cleanups for any later data-touching card. Not verified: the gate values were read, not run.
