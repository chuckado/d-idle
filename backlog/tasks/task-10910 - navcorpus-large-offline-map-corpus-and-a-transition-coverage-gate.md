---
id: TASK-10910
title: 'navcorpus: large offline map corpus and a transition coverage gate'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T20:30:00Z'
updated_date: '2026-12-07T21:56:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
dependencies: []
priority: high
ordinal: 734300
card: "navcorpus"
no_milestone: "owner-approved nav rebuild (nav-root-cause-2026-12-07), after navexec and navact25: prove every transition offline on many seeds"
branch: agent/navcorpus
lane: next
verified: U
ship: on
owns:
  - "cmd/navinfer/collect.go"
  - "internal/nav/corpus_test.go"
  - "internal/nav/coverage_test.go"
  - "internal/nav/testdata/navcorpus/"
  - "tools/navcorpus.sh"
  - "tools/navcorpus_sample.py"
  - "tools/mac/navcorpus-mac.sh"
  - "docs/nav-corpus.md"
evidence: "offline only, no canary judgement: TestTransitionCoverage on internal/nav/testdata/navcorpus in CI (go test -run TestTransitionCoverage ./internal/nav/), tools/navcorpus.sh gate on the full corpus"
result: "navinfer collect -lite (no edge warps, MANIFEST.json, goto cell marked setup), tools/navcorpus.sh (gen on the Mac within capacity-mac.sh, fetch, unpack, gate, sample) and tools/mac/navcorpus-mac.sh (pack <seed>.tar.zst, 0.45 MB a seed), packed-seed loader, TestTransitionCoverage (every walkable row of the five tables, play entries only, reason codes, baseline regression with a serial retry) on a committed 20-seed sample (8 MB). Coverage, 24 complete old seeds: act 1..5 94.9/94.1/80.3/61.7/90.0 %, all 88.3 % of 12487 pairs (31 seeds incl. partial: 80.0 %). First 100 lite seeds (900001..900100) started on the M4 as labrun job 20261207-151649-33a940-420fe5 (TTL 12 h), waiting for a free slot; no lite seed measured yet. Offline only, NOT verified live. Build-specific: none."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the offline proof of the nav executor rests on 31 recorded seeds made by `navinfer collect`, whose warps beside every edge cost most of the time and whose arrival cells are `debug goto` pockets, not play entries; the owner wants every transition of the five act tables proven on many seeds. Done when: a lite generator records every level of all five acts per seed without edge warps, packs a seed into one zstd file kept out of git, a committed sample of seeds runs a coverage gate in CI (every walkable row, every play entry; per-act shares; fails on a regression of a pair that passed before; unwalkable pairs listed with a reason code), and docs/nav-corpus.md describes format, generation, gate and the coverage per act.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 navinfer collect -lite (no edge warps, MANIFEST.json) and tools/navcorpus.sh + tools/mac/navcorpus-mac.sh (gen on the Mac within capacity-mac.sh, pack .tar.zst, fetch, unpack, gate, sample)
- [x] #2 TestTransitionCoverage: every walkable row of act1..act5 from every play entry on every seed, per-act table, reason codes, fails when a pair of the baseline regresses; runs on the committed sample in CI
- [x] #3 docs/nav-corpus.md: format, where it lives, how to add seeds, how the gate works, seeds per hour, coverage per act before (31 seeds) and after the first batch if it finished
- [x] #4 first batch of 100 new seeds started on the M4 with a TTL (job id in the result)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
