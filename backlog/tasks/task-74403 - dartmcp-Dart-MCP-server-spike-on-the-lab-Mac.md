---
id: TASK-74403
title: 'dartmcp: Dart MCP server spike on the lab Mac'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T22:32:00Z'
updated_date: '2026-12-15T21:27:00Z'
labels:
  - docs
  - research
milestone: m-19
dependencies: []
priority: medium
ordinal: 68747000
card: "dartmcp"
branch: agent/dartmcp
lane: next
verified: U
evidence: "merged via queue #3210 (commit 46e4816, 2026-12-13); verified live"
owns:
  - "ui/tools/dartmcp-wrapper.sh"
  - "docs/research/dart-mcp-spike-2026-12-13.md"
exclusive: []
contracts: []
result: "Dart MCP server runs on the lab Mac behind a restricted ssh key and a sandboxed wrapper, registered user-scope as dart; run_tests on, mutating tools off, sandbox probes verified live through the MCP; speed gain over mac.sh check is small, recommendation keep as optional."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Restricted key, sandboxed wrapper and user-scope registration done and verified
- [x] #2 Timings, tool list, schema size and refusal tests recorded in the research doc
<!-- AC:END -->
