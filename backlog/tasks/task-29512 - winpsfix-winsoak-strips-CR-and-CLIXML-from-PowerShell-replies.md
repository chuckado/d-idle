---
id: TASK-29512
title: 'winpsfix: winsoak strips CR and CLIXML from PowerShell replies'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T15:46:00Z'
updated_date: '2026-12-15T20:44:00Z'
labels:
  - ops
  - bug
milestone: m-23
dependencies: []
priority: medium
ordinal: 27964000
card: "winpsfix"
branch: agent/winfix
lane: next
verified: U
evidence: "merged via queue #2698 (commit ca2be49, 2026-12-10); verified live"
owns:
  - "tools/winsoak.sh"
  - "tools/winsoak-win.ps1"
  - "docs/probes/windows-smoke-0.1.6-2026-12-10.md"
  - "docs/probes/windows-soak-0.1.6-2026-12-10.md"
exclusive: []
contracts: []
result: "Verified live on the owner Windows PC: the 0.1.6 smoke ran 30 of 30 samples and passed all checks but clean-stop (a didle.exe lingered 45 s after stop); G4 MET after the follow-up probe showed the lingering didle.exe is the by-design tray helper (excluded like macsoak); probe doc windows-smoke-0.1.6-2026-12-10.md. Four script bugs fixed."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 winsoak smoke gets past the drill-folder step on a real Windows PC
<!-- AC:END -->
