---
id: TASK-56700
title: 'w-hirereader: Offers() reads the hire window rows from the d2d menu verb'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-11T12:00:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
card: "w-hirereader"
branch: agent/w-hirereader
lane: next
no_milestone: "0.1.9 held reader, no hiring behaviour"
verified: U
owns:
  - "internal/d2dmerc/**"
exclusive: []
contracts: []
result: "Reader only: Reader.Menu plus ParseOffers and Affordable in internal/d2dmerc, fixture testdata/menu_hire.txt (rows partly derived from the formatter text, U). Offline tests only, not verified live; nothing hires, no knob."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Offers() on d2d parses the open hire window from the menu verb (name, level, price) behind the existing Reader interface.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 parse ok, fail closed naming the line, affordability, tests red on the stub base
- [ ] #2 live capture of a full window (aura, rows 8 to 10) stays open
<!-- AC:END -->
