---
id: TASK-23400
title: 'cloudlab: price cloud VMs for a night of parallel earned runs'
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
ordinal: 734100
card: "cloudlab"
no_milestone: "user decision 2026-12-08, research only"
branch: agent/cloudlab
lane: next
verified: U
owns:
  - "docs/research/cloud-lab-runs-2026-12-08.md"
evidence: "docs only; prices fetched 2026-12-08 from public pages, tagged V/S/U in the doc"
result: "docs/research/cloud-lab-runs-2026-12-08.md: 4 options priced (AWS c7a spot about 6 USD per 10 h night, Hetzner CCX53 about 7.3 EUR, GCP c3 spot about 6.6 USD, Vultr bare metal about 11 USD), sizing, risks, step list. Nothing purchased or started. Run times on cloud cores are NOT measured."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the 76-run phase-2 queue is CPU-bound; the user wants to know what a rented VM costs. Done when: the research doc prices 3 to 4 options with sources and a step list.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/cloud-lab-runs-2026-12-08.md with prices, risks, recommendation and step list
- [x] #2 no secrets, private hostnames or IPs in the doc
<!-- AC:END -->
