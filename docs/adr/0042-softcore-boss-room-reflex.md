---
status: proposed
date: 2026-12-14
decision-makers: user
---
# 0042: Softcore boss-room reflex: potion, portal, then accept the death

Source: owner popup 2026-12-14, review decision 6 (V, memory d2-project-review-decisions-2026-12-14). Applies [ADR 0035](0035-one-system-mode-keyed-variables.md) (one system, mode-keyed variables).

## Context
In a boss room the bot saves and exits when in danger. In softcore that loses the attempt with no gain; death is inevitable and cheap there (memory d2-death-is-inevitable, U cited by the memory's "Related" line).

## Decision Outcome
1. Softcore: at the boss-room danger point drink a potion, then take the town portal, then accept the death. Save-and-exit only when the hero has neither a potion nor a portal.
2. The rule is a mode-keyed row in the existing reflex table. Hardcore keeps the current rule unchanged. No second routing system.

## Consequences
- More deaths per hour, fewer lost attempts (V review row 6).
- Test on two modes (AGENTS.md "Build flexibility"): softcore with and without potion or portal, and hardcore unchanged.
- Docs: `docs/bot.md` reflex lane (U which section). No code in this ADR.
