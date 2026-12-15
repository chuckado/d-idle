---
id: TASK-24700
title: 'cloudlab2: cheapest cloud rates for the earned-run queue, free capacity, break-even'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T12:00:00Z'
updated_date: '2026-12-08T12:30:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 734200
card: "cloudlab2"
no_milestone: "user decision 2026-12-08, research only"
branch: agent/cloudlab2
lane: next
verified: U
owns:
  - "docs/research/cloud-lab-runs-2026-12-08.md"
evidence: "docs only; prices from vendor APIs and feeds read 2026-12-08, tagged V/S/U in the doc"
result: "docs/research/cloud-lab-runs-2026-12-08.md rewritten: 15 options per vCPU-hour with source and tag, totals for 12/24/48 h, 4 detailed options, free capacity table, break-even. Cheapest verified: Azure Spot D32as_v5 about 2.7 USD for the queue; free the worker host night plus M4 beats it on cost. Nothing purchased. Cloud run times NOT measured."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: user asked 2026-12-08 for the cheapest rates. Done when: the doc compares providers per vCPU-hour, totals for 12/24/48 h, free capacity and a recommendation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/cloud-lab-runs-2026-12-08.md with prices, risks, recommendation and step list
- [x] #2 no secrets, private hostnames or IPs in the doc
<!-- AC:END -->
