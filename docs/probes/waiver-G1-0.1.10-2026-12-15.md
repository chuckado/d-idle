# Waiver G1 for 0.1.10 (Andariel table and earned Act 1 gate)

> status: owner waiver, 2026-12-15. Recorded for `tools/didle-gate-check.sh` (release/gates.json). Same form as docs/probes/waiver-G1-0.1.9-2026-12-14.md, which this carries over.

"G1 WAIVED for 0.1.10 by the owner, 2026-12-15 (popup answer: carry the 0.1.9 waiver over). The earned Act 1 gate (5 of 10 earned Andariel kills) is not met. 0.1.10 is a release candidate, a test version. A stable release needs the gate met or a new owner decision."

## What the gate required
Andariel kill, 8 of 10 seeds per class on the shipping engine (G1), and the earned Act 1 gate: 5 of 10 earned Andariel kills.

## Evidence that exists
- Baseline 2026-12-14, earned Paladin, default shipping config: 0 of 2 killed Andariel (seeds 6100, 6101); Sorceress 0 of 1 (seed 6117). VERIFIED from docs/probes/earned-act1-baseline-2026-12-14.md.
- 2026-12-15, fix P1 only (the shipping default; P2 to P4 are dark knobs, off): 0 of 2 judged earned Paladin runs killed her (6101, 6102 RED); 6100 VOID (never fought), 6103 BLOCKED (window end, no result). VERIFIED from docs/probes/earned-andariel-recert-2026-12-15.md.
- With the dark knobs P2, P3 and P4 switched on in a lab run config only (NOT the shipping default): seed 6102 GREEN, 6101 RED, 6103 RED, 6104 RED, 6100 VOID, 6105 unfinished when the window ended. NOT VERIFIED (lab run logs, no doc on main). One kill is not a rate.

## Consequences
- The rc is a test version; the packaged app has not shown a reliable earned Andariel kill on these bytes.
- The waiver covers 0.1.10 only. Stable needs the earned gate met, or a new owner decision.

GATE G1: WAIVED
