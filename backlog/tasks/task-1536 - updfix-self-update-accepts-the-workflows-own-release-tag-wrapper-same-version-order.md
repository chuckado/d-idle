---
id: TASK-1536
title: >-
  updfix: self-update accepts the workflow's own release (tag, wrapper,
  same-version order)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T04:27:00Z'
updated_date: '2026-12-03T05:12:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-ship
milestone: m-1
dependencies: []
priority: medium
ordinal: 709000
card: "updfix"
branch: agent/updfix
lane: next
owns:
  - "internal/didleupdate/"
  - "cmd/didlepack/"
  - "docs/self-update-didle.md"
  - "cmd/didlebundle/update_test.go"
exclusive: []
contracts: []
result: "Fixed review findings 1-3: rc manifest accepted on plain tag, Stage strips the didle-<version>/ wrapper (strict), same-version order by seq against the recorded floor. Verified offline by an end-to-end test on real didlepack and didlemanifest output; not verified live, no real release was made. Installed 0.1.2 and 0.1.3 cannot self-update; one manual install of the next release is needed."
evidence: "cmd/didlepack TestUpdateClientAcceptsWorkflowOutput (fails on the old client); internal/didleupdate TestExtractWrapper, TestAdmit, TestPlainTagCarriesRCManifest"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: security review 2026-12-03 findings 1 to 3: no client could update to the published release. Done when: a test built from the real packer and manifest tool passes through Check, Admit, Download and Stage.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Client accepts an rc manifest on the workflow's plain didle-vX.Y.Z tag
- [x] #2 Stage accepts the didle-<version>/ wrapper and still refuses traversal, absolute paths, links, non-program items
- [x] #3 Same-version rc1 to rc2 and rc to stable admitted by seq; replay and downgrade refused
- [x] #4 CI test drives the real client against didlepack and didlemanifest output
- [x] #5 docs/self-update-didle.md true, incl. which installs can self-update
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
