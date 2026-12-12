---
id: TASK-27361
title: 'soakh4: h4 clvl floor of the stand-in soak is record-only, plus the run E launcher'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T13:59:00Z'
labels:
  - ops
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 27311000
card: "soakh4"
branch: agent/soakh4
lane: next
owns:
  - "tools/macsoak.sh"
  - "tools/macsoak_test.sh"
  - "docs/probes/standin-soak-tonight-2026-12-10.md"
exclusive: []
contracts: []
result: "Closed by owner popup 2026-12-12 (all criteria evidenced on main): tools/macsoak.sh h4 clvl floor is record-only (warning plus verdict note), the h8 floor stays hard; launch sheet and launcher for run E. Tested offline with tools/macsoak_test.sh; nothing run live."
evidence: "tools/macsoak.sh:49,196 (h4 record-only); tools/macsoak_test.sh:75-77; docs/probes/standin-soak-tonight-2026-12-10.md:1 (run E); merge 536aa55c8"
verified: offline
closed_by: owner popup 2026-12-12
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: two rc builds reached clvl 9 at 4 h and run D aborted. Done when: h4 level is record-only and run E has a launch sheet.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/macsoak.sh: the h4 clvl tripwire records a warning and a verdict note, abort stays for crash, stall, memory, death, disk, h4 area and the h8 floor
- [x] #2 tools/macsoak_test.sh covers the record-only h4 and the hard h8 floor
- [x] #3 docs/probes/standin-soak-tonight-2026-12-10.md has the launch commands for run E
<!-- AC:END -->
