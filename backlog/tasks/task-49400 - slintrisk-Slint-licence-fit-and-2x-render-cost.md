---
id: TASK-49400
title: 'slintrisk: Slint licence fit and 2x render cost'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-11T02:30:00Z'
updated_date: '2026-12-11T02:30:00Z'
labels:
  - research
  - docs
  - unverified-live
dependencies: []
priority: medium
ordinal: 4940000
card: "slintrisk"
no_milestone: "one-off follow-up to the UI bake-off decision pack: checks the two Slint risks (licence option fit with GPL-3.0-or-later, Retina render cost)"
branch: agent/slintrisk
lane: next
verified: U
owns:
  - "docs/research/slint-licence-retina-2026-12-10.md"
exclusive: []
contracts: []
evidence: "Slint LICENSE.md, FAQ.md, royalty-free licence text and terms page fetched; cargo metadata licence tally of the bake-off lockfile; headless software render at scale 1 and 2, two runs each, sha256 compared; not legal advice; gnu.org blocked so GPLv3 section 13 reading is from memory"
result: "Note: Slint is triple licensed (GPLv3, royalty-free with AboutSlint or badge, commercial); GPLv3 option fits, combination conveyed as GPL-3.0 only, d.idle files stay or-later (reading U, not legal advice, goes to the legal-note process). Measured 2560x1600 software render: first frame about 2.5x the 1x time (about 40 ms vs 16 ms, loaded host), RSS 51 vs 30 MB, PNGs byte-identical across runs. Docs only; not verified live on a Mac window."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Checks the two Slint risks named by the bake-off decision pack: whether a GPL-3.0-only Slint binary fits a GPL-3.0-or-later bundle and which licence option suits, and what the software renderer costs at Retina scale.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Licence section: three options, fit for d.idle, combination reading, distribution limits, one-sentence recommendation, marked not legal advice
- [x] #2 Retina section: 2560x1600 Live and Vault render time, memory, PNG determinism, compared with 1x
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
