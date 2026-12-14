# Draft lines for docs/decisions.md: the lane split (for the owner to check before filing)

> status: DRAFT, not filed. Agents may not edit `docs/decisions.md` or `docs/adr/`; the coordinator files these after the owner has checked them, under a card that carries `allow-adr: true`. Card lanedec2 (TASK-74502). Source of every line: the owner's popup answers of 2026-12-14 and his one-by-one review the same day, relayed by the coordinator; the reasons and evidence are in [lanes-proposal-2026-12-14.md](lanes-proposal-2026-12-14.md) and in cards `lanedec-01` to `lanedec-12`.

Format: the same as the dated index lines at the end of the "Current truth" part of `docs/decisions.md` (`- <date> (owner, <how>, <ADR or no ADR>; <reference>): <the decision>.`), one line per decision. Links are written relative to `docs/` as that file needs them, so they are shown as code here and do not resolve from this folder.

## Proposed "Current truth" bullet (one, at the top block)

```
- **Lanes, first revision** (owner, popup and review, 2026-12-14; [proposal](research/lanes-proposal-2026-12-14.md), cards lanedec-01 to lanedec-12; not permanent): work is split by path into lanes. Session lanes: ui, api, bot (a lead session plus workers each; whether api gets its own session is decided after the ui pilot) and lab (a lead session, no workers: it checks main, keeps results outside the repo, files cards to the owning lane, fixes nothing). Core is shared and protected with no session; release is a plain category. The coordinator manages the board only, from a clean worktree, through the merge queue. The ui lane is the pilot; nothing else moves until its record says go.
```

## Index lines (twelve)

```
- 2026-12-14 (owner, popup and review, no ADR yet; [proposal](research/lanes-proposal-2026-12-14.md) decision 1, card lanedec-01; FIRST REVISION, not permanent): lanes are ui, api and bot, each with a session; core is shared and has no session. With decision 12 below the session lanes are four: ui, api, bot, lab.
- 2026-12-14 (owner, popup and review, no ADR; lanes proposal decision 2, card lanedec-02): whether the api lane is split from the bot lane into its own session is decided after the ui pilot, with the pilot-window numbers; until then one Go lane.
- 2026-12-14 (owner, popup and review, no ADR yet; lanes proposal decision 3, card lanedec-03): core (game reading, shared types, the knob registry) is a protected path class with no session: a core file may ride along in another lane's card when the card's `owns:` names it; a change of an exported name in a kernel package is its own `lane-core` card, one in flight at a time; knob files and plan tables belong to the lane of their content.
- 2026-12-14 (owner, popup and review, no ADR; lanes proposal decision 4, card lanedec-04; confirms the 2026-12-05 choice of card backlogcfg): the Backlog.md branch scan (`check_active_branches`) stays off; the board on main is the official view and the coordinator reconciles it after merges.
- 2026-12-14 (owner, popup and review, no ADR yet; lanes proposal decision 5, card lanedec-05): the api lane owns the UI and bot wire contract (`internal/watch/testdata/contract/`, the route table, [watch-api.md](watch-api.md)); the ui lane asks for changes through cards and never edits it.
- 2026-12-14 (owner, popup and review, no ADR; lanes proposal decision 6, card lanedec-06; KEPT FOR NOW): the code lane of a card is a label `lane-ui` .. `lane-ops`, not a front matter key; the `lane:` key stays the planning lane. We may shift to a lane field when a card needs two lanes, when `tools/backlog/check.py` cannot express a rule on labels, when an areas level makes label names multiply, or when the Backlog tools can filter custom keys.
- 2026-12-14 (owner, popup and review, no ADR yet; lanes proposal decision 7, card lanedec-07): each lane's instructions are one committed file `lanes/<lane>/CLAUDE.md`, imported by the gitignored `CLAUDE.local.md` of that lane's worktree; lane sessions start at the worktree root.
- 2026-12-14 (owner, popup and review, no ADR yet; lanes proposal decision 8, card lanedec-08): the coordinator works in its own clean worktree at `origin/main`, never edits code, and its card changes reach main through the merge queue like any branch.
- 2026-12-14 (owner, popup and review, no ADR; lanes proposal decision 9, card lanedec-09): CI stays one workflow with jobs scoped by the lanes a diff touches; a new ui job starts non-blocking and becomes REQUIRED after 20 consecutive green runs on main over at least 7 days (card uici-required); the Go lanes keep the whole-repo job.
- 2026-12-14 (owner, popup and review, no ADR; lanes proposal decision 10, card lanedec-10): the lane tooling cards start now, one at a time, each merged before the next starts: main green first, then lanemanifest, lanelink, uici, wirepin; the lane manifest leaves room for an areas level.
- 2026-12-14 (owner, popup and review, no ADR yet; lanes proposal decision 11, card lanedec-11): a lane session is the lane's lead and briefs one worker per card on its own `agent/<card>` branch; it is not the only hand in its lane. The lab lane (decision 12) is a lead with no workers.
- 2026-12-14 (owner, review, no ADR yet; lanes proposal decision 12, card lanedec-12; CHANGED from the proposal's recommendation and from the popup answer of the same day): the lab is a lane of its own with a lead session and NO workers: it runs checks against main, keeps run results outside the repo, and files a card to the lane that owns the code when it finds a bug; it never fixes anything. Release stays a plain category with no session.
```

## Does each need an ADR, and who files it

One ADR is proposed for the layout as a whole, not one per line: "Lanes, first revision" (next free number at filing time; the last one on main today is 0043). It would carry decisions 1, 3, 5, 7, 8, 11 and 12, because those change who may edit what and the rules of `AGENTS.md` will have to say so. The other five are choices of tooling or timing and need only their index line.

| # | Decision | ADR? | Who files |
|---|---|---|---|
| 1 | lanes ui, api, bot with sessions; core shared (first revision) | in the lanes ADR | coordinator, after the owner checks the text |
| 2 | api and bot split decided after the pilot | index line only; the outcome amends the ADR later | coordinator |
| 3 | core rule (protected class, ride-along, kernel cards) | in the lanes ADR | coordinator |
| 4 | branch scan stays off | index line only | coordinator |
| 5 | api lane owns the wire contract | in the lanes ADR; also one line in `docs/contracts/backend-contract.md`, by an api card that names it in `contracts:` | coordinator (ADR), api lane (contract) |
| 6 | lane labels for now, may become a field | index line only, with the triggers | coordinator |
| 7 | `lanes/<lane>/CLAUDE.md` through `CLAUDE.local.md` | in the lanes ADR | coordinator |
| 8 | coordinator in a clean worktree, through the queue | in the lanes ADR; the `AGENTS.md` wording is a card of its own | coordinator |
| 9 | CI by lane; ui job required after 20 green runs over 7 days | index line only | coordinator |
| 10 | order of the tooling cards | index line only (it expires when the four are merged) | coordinator |
| 11 | lane lead plus workers | in the lanes ADR | coordinator |
| 12 | lab lane, lead only; release a category | in the lanes ADR | coordinator |

The ADR text itself is not drafted here: the owner said first revision, so the ADR should be written once, after he has checked these lines, with status `proposed` until the ui pilot record exists.

## Things for the owner to check in the lines above

1. Decision 9: the number 20 is the proposal's value for "N consecutive green runs over 7 days". Say another number and the coordinator changes the line and card uici-required.
2. Decision 12: "release stays a plain category" is written as the manifest class `ship` (launcher, updater, bundles, containers, release files). If release should mean less than that, say which paths.
3. Decision 1 says "four session lanes" by reading decisions 1 and 12 together. If the lab should not be counted as a lane in that sentence, the line is easy to split.
