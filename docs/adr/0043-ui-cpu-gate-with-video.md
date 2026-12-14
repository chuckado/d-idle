---
status: proposed
date: 2026-12-13
decision-makers: user
---
# 0043: UI CPU gate while the live video plays

Source: owner popup 2026-12-13 (V, memory d2-ui-principles-adoption, section "CPU gate decision"). Amends [ADR 0038](0038-flutter-second-toolchain.md) item 6.

## Context
ADR 0038 item 6 gates idle CPU and unfocused CPU at 10 % of a core. The real-game window run measured the video at 38 % focused and 50 % unfocused (software libjpeg decode), because the 10 % gate predates the video view (V memory).

## Decision Outcome
1. CPU gate is 10 % of one core without live video and 25 % while the live video plays. RSS stays at 250 MB or less.
2. The video frame rate stays at native 25 fps or more; the video keeps playing unfocused.
3. Optimisation continues on branch agent/uivideocpu (scaled JPEG decode, unfocused cost). H.264 hardware decode is a post-RC option (docs/research/video-transport-spike-2026-12-13.md).

## Consequences
- `ui/tools/gates.sh` needs a "video playing" scenario with the 25 % limit (V: today's header says 10 % for both, `ui/tools/gates.sh:5`); the card that owns `ui/tools` makes the change.
- Relation to the freeze list (no new video or codec work, decisions.md 2026-12-14): the video view and its decode path were built before the freeze; the CPU optimisation fixes a gate on that existing feature and starts no new video work. The CPU work is therefore not blocked by the freeze.
