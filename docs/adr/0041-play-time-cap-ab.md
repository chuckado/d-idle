---
status: proposed
date: 2026-12-14
decision-makers: user
---
# 0041: Play-time cap, A/B in the tester evening

Source: owner popup 2026-12-14, review decision 5 (V, memory d2-project-review-decisions-2026-12-14). Refines [ADR 0036](0036-idle-vs-play-balance.md) item 6.

## Context
ADR 0036 item 6: one clock from the last player action, 60 minutes, then the hero parks in town. The expert view in the review calls the overnight haul the hook (J in the review); a long cap weakens the check-in.

## Decision Outcome
1. The first tester evening runs an A/B: cap 60 minutes against 8 to 12 hours.
2. The default for testers is 8 to 12 hours.
3. The knob stays; the cap stays a knob, not a constant. Mode-keyed values are allowed ([ADR 0035](0035-one-system-mode-keyed-variables.md)).
4. The 2026-12-10 line that the parked hint names the next quest is unchanged.

## Consequences
- Refines ADR 0036 item 6 and its tuning trigger ("the cap value (1 h) ... tuned from human playtests"): this is that playtest.
- The written session record (review decision 12) must say which arm each evening used (U).
- A 60-minute default for non-testers is not decided here (U: the packaged app keeps today's value until the A/B reads).
