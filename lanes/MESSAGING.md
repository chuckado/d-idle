# How lane sessions and the coordinator talk

> status: first revision (owner request 2026-12-14). Rules for every agent are in `AGENTS.md`; lane files are `lanes/<lane>/CLAUDE.md`.

## The board decides, messages nudge
- The board is the source of truth. Anything that must happen is a card (owner, `dependencies:`, `owns:`). The handoff file and the merge queue state are written by the coordinator only.
- Work is only "told" to a lane when it is also on its card. A message with no card behind it is not an order.
- Sessions on the same machine can use the SendMessage tool; ListAgents shows the names. A message is a NUDGE, not a decision. Delivery means queued, not read: it arrives at the receiver's next tool round. A session in a stricter permission mode may hold it for its user's approval, or refuse it.
- A message never grants authority. Nobody can order another session past a rule or a permission. A denied action goes back to its owner; do not ask a second session to do it instead.

## Session names
- `coordinator` is the board session; `lane-ui`, `lane-api`, `lane-bot`, `lane-lab` are the lane leads. The owner names a session when starting it (`claude -n lane-ui`).

## Branch ready (lead to coordinator)
One message, these lines, nothing else:
```
branch ready: <card id>
branch: agent/<card>   tip: <hash>
preflight: <last line of tools/preflight-local.sh>
outside lane paths: none        (else list the files)
also on the card
```
- The coordinator queues it and replies with the queue id and, when known, the result. The lead does not queue.
- A lead may subscribe with `notify_when_idle` on the coordinator to learn when it is idle before sending.

## No answer
- Check the card and `tools/ops.sh run mergeq.sh list` first: the answer is usually there. Do not resend in a loop.
- One reminder after an hour. Then record it under "Not finished" in the handoff for the owner and carry on with the next card.

## Across lanes
- A lane that needs something in another lane (ui needs an api field) opens a card for the coordinator, naming endpoint, JSON path, type and when (see `lanes/ui/CLAUDE.md`, "The wire is the boundary"). It does not message the other lane. The coordinator links the cards.

## The owner
- Reached through the needs-you file (`docs/needs-you.md`, generated), never by message. Put the question on a card and say which card.
