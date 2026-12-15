---
id: TASK-74563
title: 'laneopsdoc: lanes/ops/CLAUDE.md, the lane file for the ops lane lead'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T18:18:00Z'
updated_date: '2026-12-15T22:41:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 68831000
card: "laneopsdoc"
no_milestone: "owner order 2026-12-15: second lane after ui"
branch: agent/laneopsdoc
lane: now
verified: U
evidence: "merged via queue #3343 (commit 1039dc1, 2026-12-15); not verified live"
owns:
  - "lanes/ops/CLAUDE.md"
exclusive: []
contracts: []
result: "docs only: lanes/ops/CLAUDE.md written (36 lines); lanes/check.py and tools/ops.sh link --lane ops pass; not verified live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner 2026-12-15 started a second lane session, lane-ops (the lane with the most cards: tools, CI, docs, root files). Model it on lanes/ui/CLAUDE.md. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 lanes/ops/CLAUDE.md exists, loads through tools/ops.sh link --lane ops, and says: what the lane owns (python3 -I tools/lanes/check.py --list ops), how the lead takes cards (backlog task list -l lane-ops), lead briefs workers and does not queue, branch ready message to didle-coordinator per lanes/MESSAGING.md and the coordinator's reply rule, gates (tools/preflight-local.sh; shell tests next to each script), protected paths (.github/workflows YAML and secrets are owner-applied: prepare text, never push; docs/adr, docs/decisions.md and GLOSSARY.md only with allow-adr), no bot, ui or lab code, windows vet rule, lane handoff at ~/.cache/tick/lane-ops-handoff.md
- [x] #2 python3 -I tools/lanes/check.py passes; tools/ops.sh link --lane ops succeeds in a scratch worktree
<!-- AC:END -->
