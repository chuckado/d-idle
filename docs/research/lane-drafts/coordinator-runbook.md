# Coordinator runbook (draft)

> status: DRAFT of `docs/process/coordinator-runbook.md` (card coordrunbook). Source: [lanes-proposal-2026-12-14.md](../lanes-proposal-2026-12-14.md), sections "The coordinator" and "Restart from the repo".

## What a fresh session can rebuild, and from what

| State | Where it lives | Rebuilt with |
|---|---|---|
| The board (cards, status, dependencies, lane) | `backlog/tasks/` on `origin/main` | `python3 -I tools/backlog/plan.py`, `board.py` |
| What merged and when | git history of `origin/main` | `git log --merges --first-parent`, `docs/plan/STATUS.md` generated block |
| Cards that disagree with git | computed | `python3 -I tools/backlog/drift.py` |
| Decisions | `docs/decisions.md` ("Current truth" first), `docs/adr/`, the `lanedec-*` cards | read them; `backlog task list -l lane-ops --search lanedec --plain` |
| Lane boundaries | `tools/lanes/lanes.tsv` | `python3 -I tools/lanes/check.py --list <lane>` |
| The wire contract | `internal/watch/testdata/contract/`, `docs/watch-api.md` | `python3 -I ui/tools/wirecheck.py` |
| Work in flight that is not merged | the `agent/*` branches and their worktrees | `git worktree list`, `git branch --no-merged origin/main` |
| What the lab last checked and found | the lab's result index, outside the repo on the machine that ran it (`~/.cache/d2lab/index.tsv`); the findings themselves are cards | read the last lines of the index on that machine; the cards are on the board like any other |
| The merge queue | the queue's own store, outside the repo (ops) | `tools/ops.sh run mergeq.sh list` |
| What the last session was in the middle of | the handoff file (ops repo, private) | read it |

Not in any repo today, and so lost on a fresh machine: the queue store, the handoff file while it stays in the home cache, the owner's answers that were only said in chat. The rule that closes the last gap: an answer is not a decision until it is in a `lanedec-*` card's `result:` or in `docs/decisions.md`.

## Handoff file

Five headings, at most 40 lines, written at the end of every session and at the session cap:

1. Running now (agent, branch, card, what would tell you it finished)
2. In the queue (entry, state, what to do if it fails)
3. Waiting on the owner (card ids only; the question is in the card)
4. Next three cards per lane (ids)
5. Not finished (what, where the partial work is)

It holds pointers, not content: anything that needs more than a line belongs in a card.

## Card batch to main

```sh
git worktree add ../board-$(date +%F) -b agent/board-$(date +%F) origin/main
cd ../board-$(date +%F) && tools/ops.sh link
python3 -I tools/backlog/new_task.py "<card>: <what>" --card <card> --owns <path> --component <c> --kind <k> \
    --milestone m-N -l lane-<lane> --branch agent/<card> [--after <card>] --ac "<a check that can fail>"
git add backlog && git -c user.name=Claude -c user.email=noreply@anthropic.com commit -m "board: <what>"
tools/preflight-local.sh
tools/ops.sh run mergeq.sh add agent/board-$(date +%F)
```

`--branch agent/<card>` matters: without it every new card carries the batch branch and the merge step sets them all Done.

## Splitting a job that crosses lanes

1. Name the lanes: `python3 -I tools/lanes/check.py --lane-of <path>` for every path of the job.
2. One card per lane, bottom-up (core, bot, api, ui), each `--after` the one below.
3. Each card states: what it adds, that main is green after it alone, the rollback, the green checks.
4. The lower card's `result:` carries what the upper card needs (function name, JSON path and type).

## Session lanes (first revision, owner 2026-12-14)

| Lane | Session | Workers | Writes |
|---|---|---|---|
| ui, api, bot | a lead each (api only if the split is decided after the pilot) | yes, one per card | its paths, through cards |
| lab | a lead | none | run results outside the repo, and cards; never code |
| core, release (ship), ops | none | workers briefed by the coordinator or by the lane that needs the change | through cards |

The lab's cards reach main the same way as yours: a card-only branch that you queue.

## Reconcile after merges

`python3 -I tools/backlog/drift.py`, then `python3 -I tools/backlog/board.py` (READY list), then one line per lane lead: what merged, what is now unblocked.
