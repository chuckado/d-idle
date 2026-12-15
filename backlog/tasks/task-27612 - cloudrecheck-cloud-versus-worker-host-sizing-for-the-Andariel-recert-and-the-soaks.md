---
id: TASK-27612
title: 'cloudrecheck: redo cloud sizing and cost for the Andariel recert and the Windows and macOS soaks'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T12:00:00Z'
updated_date: '2026-12-10T12:00:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 734200
card: "cloudrecheck"
no_milestone: "owner request 2026-12-10, research only"
branch: agent/cloudrecheck
lane: next
verified: U
owns:
  - "docs/research/cloud-lab-recheck-2026-12-10.md"
evidence: "docs only; prices fetched 2026-12-10 from the Azure retail API and the AWS price feeds, tagged V/S/U in the doc"
result: "docs/research/cloud-lab-recheck-2026-12-10.md: decision table (the worker host at 3, 6 and 8 concurrent versus Azure spot, Windows VM about 3.4 USD, EC2 Mac 15.6 to 29.5 USD for the 24 h minimum), recommendation: baseline is the worker host at 6 concurrent in the 00:00-08:30 window, cloud comparison only, Windows soak dropped (owner decision). Nothing purchased; cloud run speed not measured."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the 2026-12-08 cloud sizing assumed 1.5 h per earned run; measured is 64-96 min (Paladin) and 318-490 min (Sorceress). Done when: the recheck doc has a decision table with nights, dollars, setup time and risks.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/cloud-lab-recheck-2026-12-10.md with sizing, prices, decision table and recommendation
- [x] #2 no secrets, private hostnames or IPs in the doc
<!-- AC:END -->
