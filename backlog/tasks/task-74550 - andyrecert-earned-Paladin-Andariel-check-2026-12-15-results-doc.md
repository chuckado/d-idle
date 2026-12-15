---
id: TASK-74550
title: 'andyrecert2: earned Paladin Andariel check 2026-12-15 results doc'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T13:42:00Z'
labels:
  - docs
  - probe
  - lane-bot
dependencies: []
priority: medium
ordinal: 68824000
card: "andyrecert2"
no_milestone: "result doc of an owner-run lab check"
branch: agent/andyrecert-doc
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/earned-andariel-recert-2026-12-15.md"
exclusive: []
contracts: []
result: "0 of 2 judged earned Paladin runs killed Andariel (6101, 6102 RED; 6100 VOID, 6103 BLOCKED); P1 live (retreats at 30-49% hero life), P2-P4 dark and off; writes after start 0 on all results; not verified live beyond what the runs show"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the overnight earned Paladin Andariel check (seeds 6100-6103, engine e882f88b, effcfg d7bdc011c09b, Andariel fixes P3 P1 P4 P2) ended 2026-12-15 08:30. Compare with docs/probes/earned-act1-baseline-2026-12-14.md (Paladin 0 of 3). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/earned-andariel-recert-2026-12-15.md has a per-seed table (seed, result, why it ended, clvl, deaths, potions, Andariel attempts and her life %, run label per docs/process/run-labels.md, writes after start from the ledger) and k of n against the 12-14 baseline
- [x] #2 top failure patterns from the bot logs and what to fix next, each tagged VERIFIED or UNVERIFIED
<!-- AC:END -->
