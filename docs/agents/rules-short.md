# Agent rules, short (stable path; every brief links this file)

> status: current (TASK-310). Replaces the per-session "overnight-rules" scratchpad file that was missing in later sessions. The binding text is AGENTS.md; this is the page a brief points to.

## Sizing
1. One agent = one PR = one package family: about 400 lines of Go plus tests, one doc, 60 to 90 minutes. Above about 400 k tokens an agent is in rollover and its summary loses detail: split it.
2. Shared registry/data files get one owner per wave; feature agents run after, never in parallel on the same file.
3. Docs-only work: batch three or more docs into one branch; a research doc needs a named consumer card, else it is a section of an existing doc.
4. Report under 250 words unless the brief says otherwise; no logs pasted.

## Reading (no standing re-reading)
5. Read: START-HERE, your task, the area doc (docs/digest/<area>.md first). On demand only: memory doc, GLOSSARY, contracts README, the rest of backlog-howto. Never re-read a file you already read this run.
6. Brief size budget: at most 12 lines (docs/agents/brief-template.md); the agent definition and this file carry the standing rules, a brief never repeats them.

## Model table (review 2026-11-10 section 6.4)
| Work | Model |
|---|---|
| status, drift, merge-lines, cards, archive stubs, link fixes, running a given command | Haiku |
| implementation, bot fixes, live checks, oracles, most docs | Sonnet (default) |
| review of a merged family, merge-risk read, hard bug after two Sonnet failures | Opus, singly |
| direction and whole-project reviews, design partner rounds | Fable, only when the user asks |

## When NOT to spawn an agent
7. A lookup or edit of a few tool calls; a check you can run inline; a question an existing running agent can answer (SendMessage it); a fix inside the current agent's branch; a second agent on a symptom another card owns; "while we wait" work; research with no consumer card.

## Always (details in AGENTS.md)
8. Own worktree and branch `agent/<name>`; commit often; never push, never `git stash`, never pkill, never edit docs/adr, GLOSSARY.md, docs/decisions.md unless named.
9. Commit trailers: Co-Authored-By (the model that ran the work), Claude-Session, Change. Shared files (BACKLOG, CHANGELOG, INDEX, OWNERS, STATUS) are generated at merge from your card; write no lines for them (a `backlog/merge-lines/<branch>.txt` is optional and legacy).
10. Processes only through `tools/agentrun.sh`; reap before the report. Whole-repo go test/vet and stress runs go to the builder's long lane (rule 13), never its main lane. Before the report run `tools/preflight-local.sh` (one command, the queue's own preflight set) and paste its last line.
11. Tag claims V (say how), S or U. No live game unless the brief names the instance.
12. No agent cap; keep at least 3 running; the real limits are worker-host capacity checks (`tools/capacity.sh`) and merge queue depth.

## Where whole-repo and stress runs go (2026-12-12)
13. The builder's MAIN lane is shared with the merge gate. Agent runs stay out of it: no whole-repo `go vet ./...` or `go test ./...` (lockrun refuses them from agent branches unless the coordinator sets `BLDR_ALLOW_WHOLE=1`), and no `-count`/`-cpu` loops, `-race` or stress runs. Those go to the long lane: `labrun <builder> --lane long -- ...` (own lock, beside main, nice 12, 150 min limit; `<builder>` is the builder host name, see `labrun hosts`). Main is for short single-package `go test -p 1` runs and the gate; read-only probes use `labrun <builder> --light`.
14. Why: a wall-clock test (for example TestClearIdleQuietWhileMoving) flakes when the gate is crowded. Agent stress loops in main queued ahead of the gate and made it slow and flaky (analysis 2026-12-12). A flaky test found in a gate is reported in your result, not looped in main.
