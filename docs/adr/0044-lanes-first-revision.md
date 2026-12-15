---
status: proposed
date: 2026-12-14
decision-makers: user
---
# 0044: Lanes, first revision: work is split by path into session lanes

Source: owner, 2026-12-14 (V, relayed by the coordinator): popup answers to the twelve questions of [the lanes proposal](../research/lanes-proposal-2026-12-14.md), a one-by-one review the same day (eleven kept, one changed), and approval of the drafted index lines as written ([draft](../research/lanes-decisions-lines-draft-2026-12-14.md)). The owner's words for the whole: a FIRST REVISION, NOT PERMANENT. This ADR carries decisions 1, 3, 5, 7, 8, 11 and 12; decisions 2, 4, 6, 9 and 10 are index lines in [decisions.md](../decisions.md) only. Status stays `proposed` until the ui pilot record (card uipilot, `docs/probes/lane-pilot-ui.md`) exists; the record's go or no-go decides whether it becomes `accepted` or is amended.

## Context

- The owner asked to split d.idle into lanes (UI, bot, backend, and a coordinator that manages only the board), each with its own instruction file, worktree and session, migrating one lane at a time with no big rewrite, and asked that every point of that plan be checked against the code and the tools first.
- The code (V, `docs/research/lane-drafts/lanegraph.py` on main 609a844c8): one Go module of 285 packages and a Flutter client under `ui/`. The client imports no Go and talks to the bot over the loopback JSON and SSE API; 140 of its 147 commits in 30 days touched nothing else. The HTTP and SSE layer (`internal/watch`) is compiled into the bot binary. The layering core, then bot, then api holds for all but 10 import edges. Of 1,499 code branches merged in 30 days, 1,127 stay in one path class when core may ride along.
- The rules already in force: every job is a card with `owns:`; agents never push; only the merge queue writes main; `docs/decisions.md`, `docs/adr/` and `GLOSSARY.md` are written by the coordinator or the owner's own session only (AGENTS.md).

## Decision Outcome

1. **Lanes (decision 1).** Work is split by path. The path classes are ui, api, bot, core, lab, ship (release) and ops, listed file by file in a manifest (`tools/lanes/lanes.tsv` once card lanemanifest merges; the draft is `docs/research/lane-drafts/lanes-draft.tsv`). The session lanes are four: ui, api, bot and lab. Core is shared and has no session; release is a plain category with no session; ops has none. Whether api runs as its own session or together with bot is decided after the ui pilot (index line, decision 2).
2. **Core (decision 3).** Core (reading and driving the game, shared types, the knob registry) is a protected path class. A core file may ride along in another lane's card when the card's `owns:` names it. A change of an exported name in a kernel package (a core package imported by ten or more packages outside core) is its own `lane-core` card, one in flight at a time. Knob files and plan tables that sit in core packages belong to the lane of their content.
3. **The wire contract (decision 5).** The api lane owns the contract between the client and the bot: `internal/watch/testdata/contract/`, the route table and `docs/watch-api.md`. It only grows. The ui lane asks for changes through cards and never edits it; the coordinator links the cards and edits neither side.
4. **Lane instruction files (decision 7).** Each lane has one committed file `lanes/<lane>/CLAUDE.md`, imported by the gitignored `CLAUDE.local.md` of that lane's worktree. Lane sessions start at the worktree root.
5. **The coordinator (decision 8).** The coordinator manages the board only and never edits code. It works in its own clean worktree at `origin/main`; its card changes reach main through the merge queue like any branch.
6. **Lead and workers (decision 11).** A lane session is the lane's lead: it pulls the lane's ready cards, briefs one worker per card on that card's own `agent/<card>` branch and worktree, and tells the coordinator what to queue. There is no long-lived branch per lane.
7. **The lab lane (decision 12).** The lab is a lane with a lead session and NO workers. It runs checks against main, keeps run results outside the repo, and files a card to the lane that owns the code when it finds a bug. It never fixes anything. Its lead writes no tracked file other than card files. A change to the lab's own tooling is a `lane-lab` card worked by a worker the coordinator briefs.
8. **First revision.** The lane list, the classes and these rules are expected to change. The ui lane is the pilot; no other lane session starts, and no file moves, until the pilot record says go.

## Consequences

- **Who may edit what.** A lane's lead and workers: the paths of their lane in the manifest, through cards whose `owns:` stays inside it (core may ride along). The lab lead: card files, and run results outside the repo. The coordinator: `backlog/`, and decision records when the owner decided and the brief names the file. Nobody hand-edits the generated shared files.
- **AGENTS.md is not changed by this ADR.** The wording change is card agentsmd-lanes (Proposed), which starts when the manifest and the first lane file are on main.
- A job that crosses lanes becomes one card per lane, linked bottom-up (core, bot, api, ui) with `dependencies:`, each leaving main green on its own. In the 30 days measured, 372 of 1,499 code branches would have been cut this way, 142 of them at the api and bot seam (V).
- Cards carry one `lane-*` label (index line, decision 6); the planning `lane:` key keeps its meaning.
- The first cards: lanemanifest, lanelink, uici, wirepin, in that order (index line, decision 10); then the ui lane file, the wire check, the coordinator runbook and the pilot.

## Alternatives considered (the owner's first plan, and why each point changed)

- **Three lanes: UI, bot (D2 logic and game-state reading), backend (services, data, the API).** The backend is not a service: it is the presentation layer inside the bot binary. "Bot" is two things, play logic and a shared core that everything imports. Kept as ui, api and bot; core became a class.
- **Shared code to the coordinator or a small core lane.** The coordinator cannot hold code by its own rule. Core is 60 packages and 56,047 lines, and only 48 of the 195 commits that touched it in 30 days touched nothing else, so a core session would stand in the path of about five changes a day (V).
- **One folder, one worktree and one session per lane, doing its own cards.** A lane is many directories, so only `ui/` could hold its own CLAUDE.md; and a `CLAUDE.local.md` import loads only when the session starts at the worktree root (V, Claude Code 2.1.328). With 2,329 branches merged in 30 days one serial session per lane cannot carry the load, hence lead plus workers.
- **The coordinator runs on main.** Nothing commits on main but the merge queue; the coordinator reads `origin/main` from a clean worktree.
- **Turn on the Backlog.md branch scan.** Rejected (index line, decision 4): 42.7 s against 0.8 s per board read, and 42 cards from stale branches on the board (V).
- **Lab and release as plain classes with no session** (the proposal's own recommendation). The owner changed it for the lab: a lead that only checks and files cards.
- **Separate Go modules or a directory move per lane.** Not taken: the Go documentation advises one module at the repository root, and the owner ruled out a rewrite.

## Rollback

Nothing depends on the lanes yet. Until the pilot starts, the whole of it is: the `lane-*` labels (`backlog/config.yml`, `tools/backlog/check.py`), the draft manifest and the lane drafts under `docs/research/lane-drafts/`, and the cards. To undo: revert the merge of card lanetags (the labels) and of card lanemanifest when it exists (the manifest and its check), and set this ADR to `superseded`. No code moved and no import changed, so no build or test is affected.

## Evidence

- [lanes-proposal-2026-12-14.md](../research/lanes-proposal-2026-12-14.md): sections 2 (plan corrections), 3 (numbers), 5 (core), 6 (wire), 9 (coordinator), 10 (pilot), 14 (decisions), 15 (sources).
- Cards lanedec-01, 03, 05, 07, 08, 11 (TASK-74466, 74468, 74470, 74472, 74473, 74476) and lanedec-12 (TASK-74503): the question, the evidence and the owner's answer for each.
- `docs/research/lane-drafts/`: the draft manifest, `lanegraph.py`, the draft lane files.
