# Backlog board (Backlog.md) - how to use it

> status: STAGE 3 done (openspec/ removed, tag `openspec-final`; contracts in `docs/contracts/`; the copier and ledger scan run only on that tag). Original text: STAGE 1 of docs/process/openspec-removal-plan.md (migration only). The 12 active and 5 parked cards were COPIED into `backlog/tasks/` on 2026-11-04. `openspec/` and `cmd/changecheck` were removed on 2026-11-04 (tag `openspec-final`); the merge queue and `tools/ci/check.sh` are the current gates; `docs/cards.md` is generated. Tags: V verified in this job (ran the binary on the files), S from the trial report (Backlog.md 1.55.3), U unverified.

## For agents (one page; read this, the rest is on demand)

- Your task is `backlog/tasks/task-<n> - <slug>.md` (the brief names it; `backlog task <n> --plain` also works). Read its keys `owns:`, `exclusive:`, `contracts:` and the acceptance criteria. Edit only paths under `owns:`; use only resources under `exclusive:`; change a contract only if `contracts:` names it. Need more: say so in your report.
- Create a task only when the brief says so: `python3 -I tools/backlog/new_task.py "<card>: <what>" --card <card> --owns <path> --component <c> --kind <k> --milestone <m-N|title> [--after <card>|TASK-N] [--verify live] --ac ".."` (closed label set below; keep the title under 80 characters; every card names its milestone, see "Milestones: one per initiative"; `python3 -I tools/backlog/milestones.py` shows where each stands).
- Statuses: Proposed, To Do, Deferred, In Progress (active branch), Queued (in the merge queue), Dark (merged behind a knob, needs testing), Verify (merged, live check open), Done (section "Statuses"). Your merged card lands in Verify when it carries `verify: live` or its `result:` says "not verified"; set `verify: live` (`new_task.py --verify live`) when only a live run proves the change. A card closes with three required fields (section "Closing fields"): `result:`, `evidence:`, `verified:`.
- Tick criteria with `backlog task edit <n> --check-ac <k>` (or the checkbox by hand), fill `result:` by hand (say verified live or not). After ANY CLI edit run `git diff` (expect quote-style noise) and `python3 -I tools/backlog/check.py`; a folded `title: >-` breaks the checker, rewrite it as one quoted line.
- Never run `backlog init`, `archive` or `delete`; never edit another task's file or the status; the coordinator closes tasks at merge.
- Shared files (BACKLOG.md, INDEX.md, CHANGELOG.md, OWNERS, STATUS.md) are not yours and need no lines from you: the merge step generates them from your card (`title`, `result:`, ticked boxes, `owns:`), the queue summary and the branch name (`tools/sharedgen/sharedgen.py`). Keep the card true instead. A `backlog/merge-lines/<branch>.txt` (`BACKLOG: ..`, `CHANGELOG: ..`) is still accepted and then replaces the generated line; `INDEX:` lines are ignored (INDEX.md is built from the docs' own titles). Boxes that only ask for a live check may stay unticked: at merge they move to `docs/live-checks.md` and the card still closes; any other unticked box keeps it open.
- Owns is enforced: `tools/ci/ownscheck.py` (in `tools/ci/check.sh` and the merge preflight) fails a branch whose changed files fall outside the card's `owns:` (warning only until 2026-12-01) and any branch that touches `docs/adr/`, `docs/decisions.md` or `GLOSSARY.md` without `allow-adr: true` as a line of the card's front matter (set by the coordinator when the brief names those files).
- Threshold rows and knobs: a floor changes only with the margin model's number or a seed set (`evidence`, `evidence_ref` on the row), and a card that adds a knob gives it a default, a test and a graduation plan (docs/process/threshold-governance.md, `tools/ci/knobbudget.py`).
- Fixes key (optional): `fixes: main-red`, the only allowed value, goes only on a card whose branch fixes a red main; the merge queue's `--fix-red` lane requires it, and protected paths additionally need the owner token. `new_task.py --fixes main-red` writes it; `check.py` rejects other values.
- Ship lane (optional key, [docs/process/fast-lane.md](process/fast-lane.md)): `ship: on` (the default path: ships on to the canary) needs `evidence: <log line, scenario or drill>`; `ship: dark` needs `knob: <name>` (or a list) with a row `data/darklaunch/<knob>.json`. `new_task.py --ship on --evidence ".."` or `--ship dark --knob K` writes them; `tools/backlog/check.py` enforces both.
- Branch key: `new_task.py` writes `branch: agent/<name>` from the current git branch (or `--branch agent/<name>`; a harness `worktree-...` branch writes nothing and asks for `--branch`). Several cards on one branch: see "One branch, many cards" below. Before reporting, `python3 -I tools/backlog/cardstate.py` should print `cardstate ok`.
- Before reporting: `tools/preflight-local.sh` (one command; it runs the backlog check, the contracts check, ownscheck, leakcheck and the other queue preflight checks; AGENTS.md).
- Brief shape you will receive: `docs/agents/brief-template.md`.

---

## What is where

- `backlog/config.yml`: project `d.idle`, statuses Proposed, To Do, Deferred, In Progress, Queued, Dark, Verify, Done (meanings in "Statuses" below; a To Do or Queued card needs an assignee like Proposed), labels: see "Labels and fields" below; `auto_commit: false`. V
- `backlog/tasks/task-N - <slug>.md`: one file per card, markdown with YAML frontmatter. V
- `tools/backlog/openspec_to_backlog.py`: the one-shot copier (dry run by default, `--apply`, `--force`; idempotent, keeps a card's TASK number). Re-running without `--force` skips cards that already have a file, so CLI edits are not overwritten.
- `tools/backlog/check.py` (+ `test_check.py`, run `python3 -I tools/backlog/test_check.py`): read-only checker. It checks the closed label scheme and fields (section "Labels and fields"), an `owns` key on every task, unique card and task ids, no folded `title: >-` block. V

## Conventions

- The card id is the title prefix: `<card-id>: <what>`. Task ids are `TASK-N` (assigned by the tool, not settable); the card id still names the branch `agent/<id>`, the `Change:` trailer and the merge subject. V
- Labels: see "Labels and fields" below. Keep a title under 80 characters: the CLI rewrites a longer title as a folded `title: >-` block on its next edit, which hides the card id from greps and from `check.py` (it now fails such a file; `new_task.py` unfolds on create; after any `task edit` on a long title look at the first lines). V (2026-11-06, TASK-24 showed a bare `>-`).
- Priority and dependencies: see "Labels and fields".
- Acceptance criteria are the tasks.md checkboxes (checked stay checked). The card's gates are listed in the description, not as criteria, so the progress count shows work, not prose.

## Statuses (user go 2026-11-29)

The board shows these columns in this order; `tools/backlog/check.py` fails any other status.

| Status | Means | Who sets it |
|---|---|---|
| Proposed | an idea, not accepted yet | `new_task.py` (default); a `mergeq drop` sends a card the queue had started back here |
| To Do | accepted and scheduled, no branch yet | the coordinator |
| Deferred | parked on purpose; the `lane_note` says why | the coordinator, `reap_stale.py --apply` |
| In Progress | an active branch, not in the merge queue yet | the coordinator or the agent; auto-done when a merge leaves a Queued card open |
| Queued | the card's branch has an open merge-queue entry (queued, running or failed) | the queue's status sync after `mergeq add` (ops repo, docs/merging.md) |
| Dark | built and merged, behind a knob (code default 0), needs testing: dark, in trial, or enabled on sandboxes but not graduated | `tools/backlog/darkcards.py sync` (mirror cards of the dark-launch ledger, `tools/darklaunch/ledger.py status`); exempt from drift and `reap_stale.py`; auto-done never closes it (ops repo) |
| Verify | merged and ON, code-complete, NOT yet checked live in a running sandbox or hero | auto-done at merge, when the card carries `verify: live` or its `result:` contains `not verified` (any case) |
| Done | merged, and verified live or needing no live check | auto-done at merge otherwise; a Verify card by hand after its live check |

- `verify: live` (optional front matter key, set by the author, `new_task.py --verify live`): the merge closes the card as Verify whatever the result says. Use it for any change whose real proof is a live run (a page, a bot behaviour, a sandbox flow). A `result:` that says "not verified live" has the same effect without the key.
- Verify to Done: whoever ran the live check runs `backlog task edit <n> -s Done` and adds ONE front matter line `verified: <date> <where> <how>` (example: `verified: 2026-11-30 sandbox i2, moved a charm between tabs, log line vault move ok`). A failed check reopens the card instead: `-s "In Progress"` with a note, or a new bug card that depends on it.
- A dependency on a Verify card counts as met (the code is on main); `drift.py` code F lists Verify cards older than 14 days so unverified work does not rot.
- Backfill of 2026-11-29: docs/probes/backlog-verify-2026-11-29.md (127 cards merged in the 48 hours before, result "not verified live").

## Closing fields (replaces the Definition of Done block, 2026-12-03)

`backlog/config.yml` no longer has `definition_of_done` and new cards get no DoD block (governance review 2026-12-03). A card that reaches Verify or Done carries three fields instead, all in the front matter:

1. `result:` the commands run and what they showed (say "not verified live" when it was not)
2. `evidence:` the log line, scenario or drill that shows it works
3. `verified:` `live`, `offline` or `U` (unverified)

`new_task.py` writes `verified: U`; change it when the card closes. `tools/backlog/check.py` reports a finding for a card in Verify or Done with an empty `result:` or `evidence:` (also `u`, `none`, `tbd`, `todo`, `-`, `n/a`) or a `verified:` outside `live|offline|U`. Grandfathered: only cards whose `created_date` AND `updated_date` are 2026-12-05 or later are held to it (the merge step touches `updated_date` of old cards, so it alone would flag them all). Cards that still have a `## Definition of Done` block keep parsing; `cardstate.py` keeps its warn-only DoD line for them.

### `controls:` (variable control, owner decision 2026-12-04)

A card of kind `probe`, `drill`, `model-check` or `d2d-measure`, or with the `gate` label, carries a `controls:` key: the ten lines of the checklist in [variable-control](process/variable-control.md) (a value for each, or `free: <reason>`). `new_task.py` writes `controls: TODO` for those cards; fill it before the card starts measuring, and `check.py` reports a finding for such a card in Verify or Done whose `controls:` is empty or `TODO`. Grandfathered like the closing fields: only cards whose `created_date` AND `updated_date` are 2026-12-05 or later are held to it. Tests: `python3 -I tools/backlog/test_check.py`.

## Labels and fields (closed scheme of 2026-11-07)

User go 2026-11-07. The label set is CLOSED: `backlog/config.yml` lists it and `tools/backlog/check.py` fails any card (not archived) that breaks the rules below. The CLI and MCP do not validate labels; the checker does (V). Cards are tracked by area: filter the board by component, kind, track or milestone.

| Family | Labels | Rule |
|---|---|---|
| Component | `bot` (the d.idle bot core: internal/, cmd/d2bot, combat, nav, town, merc, decide, ladder), `d2d` (the engine fork and its lab verbs/overlay), `container` (tester image, wizard, compose, licence pack), `watch` (watch screen, orders map, video, cards UI), `ops` (lab tooling, gates, merge pipeline, board), `docs` (docs, decisions, glossary) | exactly one per card |
| Kind | `feature`, `bug`, `probe`, `oracle`, `drill`, `research`, `chore`, `readonly`, `d2d-measure`, `model-check`, `upstream-pr`, `bot-fix` | exactly one per card |
| Track | `fidelity`, `gate`, `tester`, `onboarding`, `metacurrency`, `ladder` | at least one when it applies |
| Tier / gate | `T0`..`T5` (at most one), `G-A`..`G-G` (the Gate A..G groups, exactly as used) | when it applies |
| Code lane | `lane-ui`, `lane-api`, `lane-bot`, `lane-core`, `lane-lab`, `lane-ship`, `lane-ops` | at most one per card, optional; see "Code lanes" below |
| Modifier | `soak` (needs a soak slot), `parked` (kept, not ranked; also status Deferred), `dark` (mirrors an open dark-launch ledger row, or a ship: dark card whose knob is open), `by-design` (a by_design ledger row) | when it applies; `dark` and `by-design` are set by `tools/backlog/darkcards.py sync`, not by hand |

Mapping of the retired labels: `bot-defect` is kind `bug` (or `bot-fix` for a bot change that answers a d2d deviation) with component `bot`; `upstream` is kind `upstream-pr` with component `d2d`; `drills` is kind `drill`; `tooling` is component `ops`; `decisions` is component `docs`; `watch` stays as a component; `tester`, `onboarding`, `gate` stay as tracks. Component by `owns:` paths: internal/ and cmd/ is `bot` (cmd/d2dsetup, deploy/, the image is `container`; internal/watch is `watch`; fork work is `d2d`), tools/ and ops is `ops`, docs only is `docs`. A fidelity card is `d2d` for oracle, probe, upstream and measure work on the engine, `bot` for tooling and policy work in internal/. `docs/cards.md` shows the tier, else the first label (the component), in its goal column.

Fields on every card (the checker enforces the first three for all cards, the rest for Proposed and In Progress):
- `priority`: `high` = blocks a gate or the friends/tester build; `medium` = planned; `low` = parked or nice to have.
- `dependencies`: real task ids (`backlog task edit N --dep M`, or `new_task.py --after <card key or TASK-N>`, which resolves a card key to its id), never a label or a card name in the file. `check.py` fails an id that is not a task and any cycle. A dependency is met when its card is Done or Verify; `board.py` shows `blocked by <cards>` and a READY list (open cards whose dependencies are all met).
- `assignee`: the runner or agent type that does the work: `pro-runner` (bot defects only), `credit-runner` (docs, tooling, offline Go), `live-agent` (needs a live game instance), `user` (a user decision). Required on Proposed and In Progress; Deferred and Done cards may stay empty (a Done card keeps the runner when its result line says so).
- `milestone`: the native Backlog.md mechanism, one per initiative: section "Milestones: one per initiative" below. `check.py` fails a `milestone:` that has no file, and a new card without one. V
- Description: a one-sentence why (no Size line, owner decision 2026-12-03; `check.py` no longer demands one), and a `Done when:` line derived from the acceptance criteria. Do not invent facts.

Cutting merge conflicts (2026-11-24): queue only a clean worktree (`mergeq add` refuses uncommitted tracked changes before its preflight). Stepground verdicts live in `data/stepgrounds/verdicts/<group>.json`: add your results to a file of your own (any name; a scenario id must live in exactly one file) instead of one shared file. Scenario files are already a directory (`tools/provingground/scenarios/*.json`): put new scenarios in a new file. At merge time the queue union-merges those two data sets key by key (a real clash of the same key or id still fails and names the file and the other branch); code files such as `internal/scenario/setup.go` are never auto-merged, so merge `origin/main` into your branch yourself when you see another branch touched your file.

`docs/cards.md` is generated and gitignored (TASK-116): it is not committed and nothing regenerates it for you. Run `python3 -I tools/backlog/cards_md.py --write` locally if you want to read it; CI only checks `cards_md.py --check` (the generator runs). If a merge of main reports a conflict in `docs/cards.md` (your branch still edits it), take the deletion: `git rm --cached docs/cards.md` and keep the file out of your commit.

Creating a card: `python3 -I tools/backlog/new_task.py "<card>: <what>" --card <card> --owns <path> --component <c> --kind <k> [-l <track|tier|modifier>] [--priority medium] [--assignee credit-runner] (--milestone m-N|"title" | --no-milestone "reason") [--after <card>|TASK-N] [--verify live]`. `--component` and `--kind` are required (an old call without them stops with the allowed values); an unknown or retired label is refused. Fidelity cards: map docs/research/fidelity-cards.md. Dependencies are the `dependencies:` key, never a label.

## Milestones: one per initiative

User request 2026-11-29 (TASK-1251): every initiative is its own milestone with ALL its cards under it, so a milestone shows where the initiative stands without asking.

- Look one up: `python3 -I tools/backlog/milestones.py` (DARK NOW first, then one line per active milestone: cards, Done, In Progress, To Do + Proposed, percent, newest card, open boxes, next three open cards; `--all`, `--json`, `--md`), the generated page `docs/MILESTONES.md`, `backlog milestone list`, `backlog task list -m m-N --plain`, or the browser (`backlog browser`, filter by milestone). V
- Model (Backlog.md 1.55.3): one file per milestone in `backlog/milestones/` (`m-N - slug.md`, front matter `id` and `title`, a `## Description` with the goal), created with `backlog milestone add "<name>" -d "Goal: ..."`; a card carries `milestone: m-N` (the CLI writes it after `labels`; `backlog task edit N -m m-N`). V
- New initiative: create its milestone first (`backlog milestone add`, one paragraph goal and Done when), add its card-id pattern to `INITIATIVES` in `tools/backlog/milestone_map.py` (that is also the branch-name default for `new_task.py`), then create the cards with `--milestone`.
- `new_task.py` needs `--milestone m-N` (or the title), else the branch name picks one from the map, else it stops with the list; `--no-milestone "<reason>"` writes `no_milestone:` when nothing fits. `check.py` FAILS a card numbered `MILESTONE_FROM` (1252) or later without a milestone or `no_milestone:`, and WARNs for older ones; `cardstate.py` WARNs on the branch's cards.
- Older cards were backfilled by `tools/backlog/milestone_fill.py --write` from the keyword map (docs/probes/milestone-map-2026-11-29.md); it never moves a card that already has a milestone.
- `docs/MILESTONES.md` is generated: `python3 -I tools/backlog/milestones.py --write`, and `tools/backlog/status.py status --write` (the merge step's sharedgen hook) rewrites it at every merge. Do not edit it by hand; `--check` says whether it is current.
- Dark ledger: milestone `Dark ledger` holds one mirror card per dark-launch ledger row that is open (dark, trial, enabled: Dark, label `dark`) or by_design (Deferred, labels `dark` and `by-design`); a row that goes default-on or retired closes its card. The ledger files (data/darklaunch/*.json) stay the source of truth: `tools/darklaunch/ledger.py status <word> <knob>` syncs the cards itself, `python3 -I tools/backlog/darkcards.py sync` does it by hand, and `check.py` WARNs about an open row without its card. Mirror cards have the status `Dark` while the row is open, so drift E and `reap_stale.py` never see them (they only look at In Progress); the board lists them in its DARK section, not under In Progress. `Dark ledger closeout` is the history of graduation work.
- `tools/backlog/board.py` leads with the milestone summary and groups In Progress by milestone.

## Standing rule: strategy changes need a paired A/B (user 2026-11-06)

A change that claims to be a strategy improvement (not a bug fix) gets a paired A/B (at least 8 seeds, paired mean with a 95 percent interval) before its long gate; a bug fix gets a short drill in its exact failing scenario. Tooling and protocol: `tools/ab/`, docs/ab-design.md (the "Variants" section covers effects that a clvl 1 run does not reach). The task for a strategy change lists the A/B as an acceptance criterion; the task for a bug fix names its drill.

## Standing rule: docs diet (user decision D5, 2026-11-07)
- Batch small doc fixes into one branch (no daily number; the user dropped the 3-per-day cap on 2026-12-03).
- No new contract (docs/contracts/*.md) without a consumer: a test, a gate or a named task that reads it.
- No new research doc without a reader: name who reads it (a task, a PR draft, a decision) in its status banner.
- Finished one-off reports are archived with `git mv` into docs/archive/research/ and a one-line stub stays at the old path.

## The rule that keeps the board true

Every agent job gets a task. Create it BEFORE launching the agent (`new_task.py`, status Proposed) or name an existing one in the brief; a job with no task is invisible on the board and was the main cause of the mess found on 2026-11-06 (merged work with Proposed tasks, stale statuses, 14 pieces of open work with no task). The agent ticks its boxes and fills `result:`; the coordinator sets the status at merge (Done only when every box is ticked, else In Progress with a note naming the open box). `python3 -I tools/backlog/drift.py` in the coordinator tick shows the misses. The grooming pass of 2026-11-06 is in docs/research/backlog-groom-2026-11-06.md.

## One branch, many cards

A branch may carry several cards (loadout model + exec, words data + reveal + ui). The schema is plain: every card of the group has the same `branch: agent/<name>` line, nothing else. Rules:

- Auto-done at merge sets Done on EVERY card whose `branch:` equals the merged branch (each judged by the card-state rule below), not only the first match. Without a `branch:` key a card is only found by `card:` = branch name, which is the drift cause of 2026-11-29 (231 cards).
- `tools/ci/ownscheck.py` allows the union of the group's `owns:` and `contracts:` and the group's own card files; a file outside every card's owns still fails; `allow-adr: true` on any card of the group opens the guard paths.
- `new_task.py` names the cards that already carry the branch when it adds one to a group. `drift.py` code D matches every card of a merged group.

Card-state rule (`tools/backlog/cardstate.py`, run by `tools/ci/check.sh` and the merge preflight; WARN by default, `CARDSTATE_STRICT=1` makes it fail): for each card whose `branch:` is the current branch, `result:` is filled and every acceptance box is ticked, or the card carries `partial: true` with a `partial_reason:` line (it then stays open after merge, on purpose). An unticked box that only asks for a live check is allowed once another box is ticked (it moves to `docs/live-checks.md`). A branch with no card carrying its `branch:` is reported too. `check.py` fails a `branch:` that is not `agent/<name>` and a `partial: true` without `partial_reason:`. Tests: `python3 -I tools/backlog/test_cardstate.py`, `test_new_task.py`, `test_check.py`, `test_drift.py`, `python3 -I tools/ci/test_ownscheck.py`.

## Wireframes (user decision 2026-11-29: wireframe-first for UI work)

- When they pay: a card that changes a screen's layout or adds an interaction the user will judge by feel (new layouts, new panels, anything where "looks right" is the acceptance test). Show before and after where it makes sense.
- When to skip: backend, API, data or copy-only edits. Write `wireframe: n/a` on such a card that would otherwise look like UI (owns under `internal/watch/web/`).
- How: an agent builds the mockup with the Artifact tool (quickstart intent `other`, the dashboard CSS tokens, placeholder numbers labelled as placeholders), publishes it private and puts the URL on the card as `wireframe: https://...` (`new_task.py --wireframe URL`). The link is private: never paste it into docs or code (see the card).
- The user approves the wireframe BEFORE the build agent starts. The build card then follows the wireframe, and the result line says where it deviates.
- Checks: `check.py` accepts the key (https URL or `n/a`) and never fails on its absence; `cardstate.py` WARNs for a UI card (label `ui` or `web`, or owns under `internal/watch/web/`) with neither.

## Custom frontmatter fields (ours; the tool has no native field)

`card`, `owns` (list), `exclusive` (list), `ship` (`on` or `dark`), `evidence` (with `ship: on`), `knob` (with `ship: dark`), `fixes` (`main-red`), `branch` (agent/<name>; shared by a branch group), `partial` and `partial_reason`, `agent`, `result` (say verified live or not), `live`, `merge_hash`, `wireframe` (https URL of the mockup, or `n/a`), `overlap` (declared overlap paragraph), `skip_specs`, `source` (old openspec path).

| tool | can read them |
|---|---|
| a text editor, `grep`, `tools/backlog/check.py`, a future changecheck port | yes (plain YAML in the file) |
| `backlog task N --plain`, `list --json`, `task N --json`, search | no: `--json` shows only native fields. V |
| `backlog task edit` | keeps them untouched when it rewrites the file. V (2026-11-05, see below) |
| `backlog task create` | cannot write them: add the lines by hand after creating (at least `card`, `owns`). The checker fails a task with no `owns`. |

## Install

Pinned to 1.55.3 everywhere. User-level, no root, no sudo: `tools/backlog/install.sh` runs a user-level `npm install -g --prefix ~/.local` of the npm package `backlog.md` at exactly 1.55.3 (npm checks the registry integrity hash; the prebuilt Bun binary for the platform comes as the optional dependency `backlog.md-<os>-<arch>` of the same version, MIT licence). It is idempotent (prints `already installed` when the version matches) and prints the path and version. V: installed and run on the dev box (linux-x64) and on the worker host on 2026-11-05; both give `~/.local/bin/backlog` and `backlog --version` = 1.55.3.

- Dev box: `tools/backlog/install.sh`
- Worker host: from inside a worktree, `labrun <worker> -- tools/backlog/install.sh` (the worker name from `labrun hosts`) (touches only `~/.local`; never its cache or game dirs)
- Contributors (Linux or macOS, needs Node.js and npm): `sh tools/backlog/install.sh`, then put `~/.local/bin` on PATH. Another prefix: `sh tools/backlog/install.sh /some/dir`. No Node: `install.sh` does NOT fall back; it checks `command -v npm`, prints "npm not found; install Node.js (or download the release binary from the project's GitHub releases)" to stderr and exits 1, installing nothing. V (read the script 2026-11-05). The no-Node route is manual: download the release binary of 1.55.3 for your platform from the project's GitHub releases page, check it against the checksums listed there, `chmod +x`, put it on PATH as `backlog`, and confirm `backlog --version` prints 1.55.3. U (macOS path and the release asset names not tried; S from the npm optional dependency list: darwin-x64, darwin-arm64).
- Upgrade only by changing `VERSION` in the script and this page together.
- `backlog init` is not needed (`backlog/config.yml` is in the repo); if you ever run it, use `--agent-instructions none`.

## What the CLI can and cannot do with our tasks

Checked 2026-11-05 on the 21 real tasks in a scratch worktree (1.55.3).

- Reads: `task list --plain`, `task N --plain`, `task list --json`, `search <word> --plain` all work (rc 0). V. `task N --plain` prints the file path, native fields, description and criteria, no custom keys. V. `list --json` has schemaVersion and only native fields (id, title, status, labels, priority, ordinal, ac counts, isReady, ...). V.
- `backlog board view` with output not on a terminal prints a Markdown kanban table (same as `board export`) after a few "Loading tasks from ... branches" lines; the interactive TUI needs a TTY. V.
- `backlog browser --no-open --port 6420`: binds 127.0.0.1 only; `/` gave 200 and `/api/tasks` gave 200 with the task list as JSON. V. Stopped after the check. Still no authentication.
- `task edit N -s <status>`, `--add-label`, `--check-ac`, `-a`: custom keys (`card`, `owns`, `exclusive`, `contracts`, `result`, ...), their order and the body are kept. V. It DOES rewrite the frontmatter formatting: double quotes become single quotes or none (`title`, labels), `assignee: []` becomes a list when set, and `updated_date` is refreshed to the current time. Expect noise in the diff on the first edit of each file; the data is the same. V.
- `task create "x" -s Proposed -l G-G --ac "a"`: writes `task-N - <slug>.md` with id, title, status, assignee, created_date, labels, dependencies, ordinal and the criteria block. No `card`, `owns`, `exclusive`, `contracts`, no `priority` unless given. `python3 tools/backlog/check.py` then fails it with `no owns key`. V. The id is the next free number (22 here).
- The CLI has no way to set or show our custom keys. V (no option; not in `--json`).
- `auto_commit: false` kept: none of the commands above created a commit. V.

Config (`backlog config list`) matches what we need: check_active_branches true, remote_operations true, auto_commit false, bypass_git_hooks true, filesystem_only false, active_branch_days 30, default_status Proposed, labels and statuses as in config.yml. V. Nothing to change.

## Wrapper conventions (recommended)

1. Create with the CLI, then add the custom keys by hand in the same edit session: at least `card:` and `owns:` (a list), plus `exclusive:`, `contracts:` when they apply; run `python3 tools/backlog/check.py` before committing. Or write the whole file by hand from a sibling task.
2. Use the CLI for status, labels, criteria ticks and assignee (`task edit`); it keeps custom keys. Commit the file yourself.
3. For anything that must see custom keys (owns, exclusive, contracts) read the files or use `tools/backlog/check.py`; do not build on `--json`.
4. After a CLI edit run `git diff` once: quote-style churn and `updated_date` are expected, anything else is a finding.
5. Do not run the browser on the worker host or expose it; use it on the dev box only, loopback, short lived.
6. The MCP server is evaluated (section "MCP server (verified)"); `tools/backlog/new_task.py` is the create wrapper (card, owns, exclusive, contracts from flags).

## CLI recipes

Run the binary by absolute path or from PATH once the user installs it; never from inside an untrusted download directory. Never pipe its output to `head` (see problems).

```
backlog task create "<card-id>: <what>" -s Proposed -l bot -l bug -a credit-runner --priority medium --ac "first step" --ac "second step"
backlog task edit 12 -s "In Progress"            # status (must be one of config.yml)
backlog task edit 12 --check-ac 2                # tick criterion 2
backlog task edit 12 --add-label soak
backlog task edit 12 --dep 3                     # on create: --dep TASK-3
backlog task list --plain                        # grouped by status
backlog task list -s "In Progress" -l d2d --plain
backlog task list --json                         # versioned (schemaVersion 1); no description
backlog task list --ready --plain                # not blocked by an open dependency
backlog task 12 --json                           # one task with description and dependency graph
backlog search nexthit --plain
```

Statuses and labels cannot be added by the CLI: hand-edit `backlog/config.yml`. S

## Git rules

- Keep `auto_commit: false`. With it on, the tool commits on every edit and fails without a git identity (it failed three times in the trial; the edit still applied and stayed staged). S
- Commit task files yourself with the agent identity (`git -c user.name=Claude -c user.email=noreply@anthropic.com commit`), like any other file.
- Worktrees are fine: the tool reads and writes the worktree's own `backlog/`. Two agents editing different files merge cleanly; the same field gives ordinary conflict markers inside the frontmatter. S

## Drift report

`python3 -I tools/backlog/drift.py [--repo DIR] [--ref origin/main] [--days 3]` is read-only (it never edits a task and exits 0 always). One line per finding, `<code> TASK-N <card> [<status>]: <what>`: A = Proposed/In Progress with every acceptance box ticked; B = Done with an unticked box; C = In Progress whose `owns:` paths have no commit on the ref in the last 14 days; D = a merge subject on the ref names the task (`Merge agent/<card>`, `task-N`) but the task is not Done or Verify; F = Verify for more than 14 days (from `updated_date`, which the merge sets): run the live check and set Done, or reopen; E = In Progress with no sign of life for 3 days (no unmerged commit on its `agent/<card>` or `branch:` ref, no open entry in the merge queue; a merged commit naming the card and commits to shared `owns:` paths do not count). `--json` prints one object `{"ref", "total", "counts": {"A".."F": n}, "ids": {"A".."F": [TASK-N, ...]}}` for a timer or loop. The dispatcher tick prints `DRIFT n tasks` plus the first three lines under `--delta` when the count changed. Tests: `python3 -I tools/backlog/test_drift.py`. V (ran on this repo and on a temp-repo fixture).

## The board and the In Progress rule

`backlog board` (the TUI) shows `TASK-N - title` columns; every id starts with `TASK-`, so the card key is hard to see. `backlog/config.yml` now sets `max_column_width: 60` (any positive integer is accepted by 1.55.3, default 80; V from the binary's config parser, the TUI itself needs a terminal and was not rendered here). `task_prefix` stays `task`: renaming the ids is out of scope.

`python3 -I tools/backlog/board.py [--json] [--new 10] [--days 7] [--done-list 10]` prints a plain text board that leads with the card key: In Progress first (card, boxes, title, branch, last activity, merge-queue status from `~/.cache/d2-mergeq/queue.jsonl`, read-only, and `blocked by` when a dependency is open), then QUEUED (open merge-queue entry), DARK (ledger rows dark/trial/enabled: knob, status, since, review_by), VERIFY (age in days, oldest first), READY (open cards with dependencies, all met), BLOCKED (open cards waiting on a dependency, with `blocked by`), then Proposed and To Do counts with the newest cards, then the Done count of the last 7 days. `--json` has the same keys (`queued`, `verify`, `ready`, `blocked`). `tools/backlog/plan.py` treats Queued as lane now and leaves Verify out like Done. Tests: `python3 -I tools/backlog/test_board.py`.

`In Progress` means an ACTIVE branch (an unmerged commit on the card's `agent/<card>` or `branch:` ref, local or remote, in the last 3 days) that is not in the merge queue yet; an OPEN queue entry makes the card `Queued` (see "Statuses"), a merge makes it `Verify` or `Done`; anything else is not In Progress. A merged commit that names the card is a merged slice, not activity. Everything else is one of: Done (merged, every box ticked, `result:` filled); `To Do` (a partially merged slice: some box ticked or its branch already merged, the rest is real future work; the card gets a line `remaining: <open boxes>`); or `Deferred` (parked, superseded or abandoned: a note says why). `python3 -I tools/backlog/reap_stale.py [--days 3] [--apply]` (dry run by default) applies it: drift.py category E is the same test (default `--days 3`; category C keeps its 14 days on the card's `owns:` paths). It moves a stale card to To Do when partially merged and to Deferred otherwise, appends the note line, and prints one line per card; set the card back to In Progress when work restarts. A card with no branch ref yet counts as active for 3 days from `created_date` (grace for a card just started) unless its branch is already merged. The first triage (2026-11-29) is in docs/probes/backlog-inprogress-2026-11-29.md. `check.py` also fails a card whose front matter repeats a key (the Backlog CLI and `backlog board` refuse such a card).

## Status rules

- A task is Verify when merged with the live check still open (see "Statuses"), Done when its code or docs are merged on main AND every acceptance box that can be checked offline is ticked AND it was verified live or needs no live check. A criterion that only a live run can satisfy is not left as an unticked box on a Done task: remove it (`task edit N --remove-ac`, or by hand) and carry it in the Implementation Notes as `merged, offline tested; live proof pending: <log line / gate>`. Say verified live or not in `result:`.
- A task stays In Progress while real work is open (an unbuilt slice, a drill row still to run, a verdict table still to fill).
- A fix card for an upstream PR is Done when that PR is merged upstream (`gh pr list --repo psi29a/d2decomped --author shatteredeagle --state all`), the note names the PR number; it stays In Progress while the PR is only a draft or open.
- `python3 -I tools/backlog/drift.py` (read-only, run it in the tick) reports the mismatches: A all boxes ticked but not Done, B Done with an unticked box, C no recent commit on owned paths, D merged branch but not Done. Fix them with `task edit`; do not leave a D line without a reason in the task's note.
- Caution: some old tasks have duplicate `#N` criterion numbers (tasks 10, 11, 18 before 2026-11-05); `--remove-ac N` and `--check-ac N` act by position, so read `task N --plain` first and verify with `git diff`.

## Verified edge cases

Checked 2026-11-05 in scratch worktrees and clones of main (backlog 1.55.3).

- Cross-branch id allocation. V. `new_task.py` (CLI) in worktree A gave TASK-22; in worktree B on another local branch, created afterward, TASK-23; a third and fourth gave 24 and 25, and a clone whose origin held those local branches gave 26. The CLI reads the other local branches and remote-tracking branches (`check_active_branches`, 30 days), also while the first task was not yet committed. So two worktrees of one repo do not collide. It DOES collide when the other branch is not visible: a single-branch clone of main created TASK-22 again, the same id as an unmerged branch. In this project agents never push, so a branch only another clone has seen is the only case. Rule: ids come from the CLI at creation; create tasks from a checkout that has all live branches (the main clone and its worktrees), `git fetch` first on a separate clone. Backstop: `tools/backlog/check.py` now fails on a duplicate `TASK-N` (new, with a test), so a merge of two colliding branches is caught by `tools/ci/check.sh`; fix by renumbering one file (id, filename) before merging. Update 2026-12-08: parallel worktrees DID collide (22200, 22300, 22500), so `new_task.py` now reserves the id itself (`tools/backlog/taskids.py`: max over this checkout, origin/main and every worktree, plus an atomic mkdir under `<git-common-dir>/didle-task-ids/<id>`; abandoned reservations leave gaps, which are fine). `python3 -I tools/backlog/check.py --ids-across-worktrees` lists ids shared by two card names (optional, not in CI).
- The Pro runner and MCP. V (read `tools/plan-agent.py` in the ops repo, no change made). It starts `claude -p ... --setting-sources user --settings <job settings> --disable-slash-commands --strict-mcp-config` (the health probe uses `--strict-mcp-config` too) and passes no `--mcp-config`. With `--strict-mcp-config` only servers named by `--mcp-config` are used, so a project `.mcp.json` is NOT loaded, and `--setting-sources user` also skips project settings. A Pro-runner job therefore has no Backlog MCP; it uses the CLI (`backlog task ...`, `tools/backlog/new_task.py`, `check.py`) through Bash, subject to the job's permission list (the Bash allow for `backlog` is not checked here: U). Giving it MCP would need an ops-repo change (`--mcp-config <file>`); not made.
- No-Node install: see "Install" above (U for macOS).

## Known problems

- Piping to `head` (or any early-closing reader) crashes the Bun binary with a stack dump (EPIPE). Cosmetic; redirect to a file instead. S
- `backlog browser` binds 127.0.0.1 only and has NO authentication; an unauthenticated POST created a task in the trial. LAN access would need a reverse proxy, which would expose an unauthenticated write API. The user chose to SKIP the phone view (2026-11-04). S
- Ids are `TASK-N` and cannot be set; creating tasks on two branches gives distinct ids locally, a race between machines is untested. U
- No link to spec deltas, `merge-lines.txt` or `docs/OWNERS`; cards with `specs/` directories keep them under `openspec/` for now. S
- The binary is a prebuilt Bun executable from npm; treat it as third-party software. No network features are used or needed.

## Plan reference

docs/process/openspec-removal-plan.md (branch agent/removalplan2 until merged): stage 1 = this migration (copy, nothing removed); later stages switch consumers (changecheck, CI, merge scripts, pre-push hook, STATUS block) to read `backlog/`, then retire `openspec/`. None of that is done.

## Config requirements (from the read-only mirror test, 2026-11-04)

- `backlog/config.yml` sets `check_active_branches: true` and `remote_operations: true`; with either off, cards that exist only on unmerged `agent/*` branches do not show in the web board. The fetch remote must be named `origin`.
- Cards are visible only when COMMITTED on the agent branch (uncommitted worktree edits are invisible): workers commit card changes with their other work.
- Keep `auto_commit: false` and `bypass_git_hooks: true`: the merge queue needs main == origin/main and a clean clone, and Backlog.md auto-commits would break that.
- Pin Backlog.md to one version everywhere (1.55.3). Run `backlog init` with `--agent-instructions none` (AGENTS.md is guard-protected; init otherwise writes agent instruction files).
- `backlog task list` (CLI) does NOT show branch-only cards; only the web board does. Tooling that needs the cross-branch view uses the web API or reads the files, not the CLI list.
- `active_branch_days` (default 30) limits which branches count; very old agent branches do not show.
- The web board is a read-only mirror on another machine fetched every 60 s (no phone view, no write API exposed).

## MCP server (verified)

Checked 2026-11-05, Backlog.md 1.55.3, in a scratch worktree on a branch, with a stdlib JSON-RPC stdio client (initialize, tools/list, tools/call) and with `claude -p` (Haiku). Tags V (ran it), U (not tried).

- Start: `backlog mcp start` (stdio, no port, no daemon, no auth; `backlog mcp --help` has only `start`). It works on the cwd's repo, also from a subdirectory (V: a `claude -p` call from `internal/` read TASK-10). It sends instructions "list the resources and read the first one". V
- Tools (24): `get_backlog_instructions`, `task_create`, `task_list`, `task_search`, `task_edit`, `task_view`, `task_archive`, `task_delete`, `task_restore`, `milestone_list|add|rename|remove|archive`, `definition_of_done_defaults_get|upsert`, `document_list|view|create|update|archive|restore|delete|search`. V
- `task_create` fields: title, description, status, priority, labels, assignee, dependencies, references, documentation, acceptanceCriteria, ordinal, milestone, parentTaskId, finalSummary, ... No free-form frontmatter. `task_edit` adds status, labels, notesSet/notesAppend (the "Implementation Notes" block), planSet, comments, acceptanceCriteriaSet|Add|Remove|Check|Uncheck, finalSummary. V (schema read from tools/list)
- Create (`task_create` with status Proposed, label G-G, priority, two criteria, a reference): wrote `task-22 - mcptest-scratch-task.md` with id, title, status, created_date, labels, ordinal and the criteria block; NO card/owns/exclusive/contracts (check.py would fail it). V
- Edit on a real task (TASK-10: status, check criterion, `notesAppend`): `git diff` shows the custom keys (card, owns, exclusive, branch, agent, result, live, ...) untouched and in order. Same churn as the CLI: title quotes become single, `- "G-C"` becomes `- G-C`, `updated_date` refreshed; `notesAppend` appends a `## Implementation Notes` block with SECTION:NOTES markers at the end of the file (a place for notes we do not use today). V
- Edit on the new task: status In Progress, `notesSet`, `acceptanceCriteriaCheck`, labels `["G-G","soak"]` all landed. V
- Config: statuses are validated (`Bogus` is rejected with the allowed list; `Draft` is also accepted because the tool has it built in, not in our config). Labels are NOT validated: label `nonsense` was accepted on create. So G-A..G-G discipline stays with check.py. Prefix `task`, default status Proposed, ids = next free number (22, then 23 after the archive of 22: ids are not reused) are respected. V
- `task_list`/`task_search`/`task_view` work (text output with file path, status, labels, criteria counts; no custom keys). `task_archive` moves the file to `backlog/archive/tasks/` (the CLI/MCP archive path is not one our checks read; do not use it for finished cards, the coordinator closes by status). V
- Commits: none. `auto_commit: false` holds; every call only changed files in the worktree. V
- Branch behaviour: ran inside a worktree on `agent/backlogmcp`; tasks of that worktree's `backlog/tasks` were listed and written there. Cross-branch id allocation (check_active_branches) with another unmerged branch: not tried. U. File locking between two servers on one repo: not tried. U
- End to end from a worktree: `.mcp.json` at the worktree root with `{"mcpServers":{"backlog":{"command":"backlog","args":["mcp","start"]}}}` made `claude -p --permission-mode dontAsk --allowedTools mcp__backlog__task_view` call the tool and return TASK-10 (V; the same via `--mcp-config` plus `--strict-mcp-config`). Interactive sessions ask once to approve a project-scope server. V for -p, S for the prompt.
- Where it does not fit: the credit runner (`tools/api-agent.sh`) starts `claude` with `--strict-mcp-config` and `--setting-sources user`, so a project `.mcp.json` is ignored and its permission list has no `mcp__backlog__*` rule: no MCP there without changing the runner (S, docs/api-agent.md in the ops repo). The Pro runner sandbox: not checked here, U (stdio MCP is a local child process, so it should work if `backlog` is on PATH).

### Decision: use with the wrapper, CLI stays the default

MCP does nothing the CLI cannot do (same code, same file edits, same churn) and cannot write our keys. Agents keep using the CLI (it works in every runner, `--plain` output is the same text). The committed `.mcp.json` lets main-account sessions and subagents call `task_view`, `task_list`, `task_search` and `task_edit` as tools without a shell; they must still create tasks with `tools/backlog/new_task.py` and edit custom keys by hand. Do not use `task_archive`, `task_delete` or the document/milestone tools.

### The create wrapper

`python3 -I tools/backlog/new_task.py "<card>: <what>" --card <card> --owns <path> --component <c> --kind <k> [--owns ..] [--exclusive ..] [--contracts ..] [-l <label>] [-s Proposed] [--priority medium] [--assignee ..] [--ac ".."] [-d ".."]` runs `backlog task create`, inserts `card`, `owns`, `exclusive`, `contracts` before the closing `---` of the new file and runs `check.py`. `--card` and `--owns` are required. Tests: `python3 -I tools/backlog/test_new_task.py` (a fake CLI) and one live run against a scratch repo (V: the new file passed check.py with 0 findings).

## Agent instructions

`backlog init` in a scratch copy of the repo (never in the real one), 1.55.3, `--agent-instructions claude,agents,gemini,copilot --integration-mode cli --defaults`: V.

- It APPENDS a `<!-- BACKLOG.MD GUIDELINES START -->` block (about 24 lines) to the existing `AGENTS.md` and `CLAUDE.md` and creates `GEMINI.md` and `.github/copilot-instructions.md` (the same short block, 1.2 KB). It leaves `backlog/config.yml` untouched in an existing project. `cursor` writes AGENTS.md. `--integration-mode mcp` cannot be combined with `--agent-instructions` (init refuses) and writes nothing in that case.
- The block tells agents to run `backlog instructions overview` at the start and to "not edit task markdown files directly, use the CLI". That clashes with us: our custom keys (`card`, `owns`, ...) can only be set by hand, and CLAUDE.md here is the one line `@AGENTS.md`, so the generated copy in CLAUDE.md would be duplicated text. Decision: do NOT run `init` with instruction files here (keep `--agent-instructions none`, as the config requirements say) and use the one block in AGENTS.md ("Backlog.md for agents") instead.
- The ops repo `claude/agents/*.md`: d2-worker, d2-live, d2-general and d2-decomp carry the line "your job is the Backlog.md task the brief names, `backlog/tasks/<id>.md` (keys `owns:` ..)" (d2-decomp in "Conventions" and in the boilerplate); d2-merger checks the tasks; spec-sme and grill only mention tasks. None tells agents HOW to edit tasks beyond that line, so the update is one added sentence at the end of that line in the four agents: "Task how-to: the 'Backlog.md for agents' block in AGENTS.md." (not edited in this job).

## Code lanes

> status: PROPOSED with the lane split ([research/lanes-proposal-2026-12-14.md](research/lanes-proposal-2026-12-14.md)); the labels exist so cards can be tagged for review. Nothing requires one yet. Lane names and count are open questions for the owner.

A code lane says WHICH session does a card (the part of the tree it works in). It is a label, so the board and the CLI filter on it: `backlog task list -l lane-ui -s "To Do" --ready --plain` is how a lane pulls its own ready cards. Set it with `new_task.py -l lane-ui` or `backlog task edit <n> --add-label lane-ui`.

| Label | Paths (draft; the list is `docs/research/lane-drafts/lanes-draft.tsv`) |
|---|---|
| `lane-ui` | the Flutter client `ui/` and its docs |
| `lane-api` | `internal/watch`, `internal/api`, `internal/server`: the HTTP and SSE layer, the web screen it serves, the wire contract |
| `lane-bot` | play logic (`internal/bot`, combat, nav, town, quests, loot, plan data, knob files), `cmd/d2bot` |
| `lane-core` | reading and driving the game and the shared kernel (`internal/mem`, `d2`, `data`, `input`, `d2dctl`, `goals`, ...) |
| `lane-lab` | Proving Ground, drills, soaks, probes |
| `lane-ship` | launcher, updater, bundles, containers, release |
| `lane-ops` | process tooling, CI, the backlog tools |

Rules (`tools/backlog/check.py`, tests in `test_check.py`): the label is in the closed set and a card carries at most one, because one lane does a card; a job that needs two lanes is two cards linked with `dependencies:` (`new_task.py --after`). It is optional: an untagged card is worked as before.

Not the planning lane. The `lane:` front matter key below (`now`, `next`, `later`, ...) says WHEN a card is worked and keeps its meaning. Say "code lane" and "planning lane" in prose; never write a code lane into the `lane:` key (`check.py` fails it).

The component label stays required and is not replaced: it is the area a card is filed under on the board (six values, user go 2026-11-07); the code lane is who works it.

## Planning lanes

Statuses say where a card is in its life; lanes say when it is worked. Optional frontmatter keys (checked by `tools/backlog/check.py`, all cards, absent = default):

| Key | Values | Meaning |
|---|---|---|
| `lane` | `now` `next` `later` `blocked` `waiting-owner` `parked` | when it is worked. Default when absent: In Progress = now, Deferred = parked, everything else open = next |
| `lane_note` | one line | REQUIRED for `parked` and `waiting-owner`: why parked, or what the owner must decide |
| `due` | `YYYY-MM-DD` | optional date; past due shows under OVERDUE |
| `epic` | card id | optional parent (an `epic-*` card from docs/epics/, or a roadmap card); `plan.py --epic <card>` filters |
| `dependencies` | task ids (native key) | a now/next card whose dependencies are not Done is shown BLOCKED |

Rules: a card created without a lane is `next` (`new_task.py --lane/--due/--epic/--depends`, lane default next); every open card has an owner (assignee) or a lane note; Done cards leave the view; `parked` needs a reason line.

Cadence: the coordinator runs `python3 -I tools/backlog/plan.py` at the start and the end of every session (one screen: NOW with age and owner, NEXT ordered by priority then due then id, WAITING ON OWNER, BLOCKED, OVERDUE, STALE = In Progress or To Do with no commit on its `owns:` for 14 days, DARK-LAUNCH from `tools/darklaunch/report.py`), and decides lane changes weekly (edit the `lane:` line by hand; the CLI keeps it). Flags: `--lane X` (full list of one lane, also `overdue`, `stale`), `--epic CARD`, `--json`, `--days N`. `plan.py --write docs/plan/QUEUE.md` writes the same view as a generated page (do not edit it by hand; not wired into CI, regenerate when asked). `waiting-owner` cards are the same asks as the owner list: when you set that lane also run `tools/needs-you.sh add` if the item is not there yet (not automatic). Built-but-dark features live in `data/darklaunch.json` (docs/process/dark-launch.md); the plan view only shows them.

Migration of 2026-11-25 (explicit `lane:` written to every open card, no status changed): R1 In Progress with a commit on its owns in the last 14 days = `now` (18); R2 In Progress with none = `parked` with a lane_note (1); R3 Deferred = `parked`, lane_note quotes its result line (52); R4 epic-* cards = `later` (16); R5 assignee `user` = `waiting-owner` (2); R6 everything else = `next` (149). The fable roadmap cards get `lane: next` and `epic:` when the roadmap doc lands.

## Documents, subtasks, priority sync, archive (card backlogutil, 2026-11-29)

- Documents: `backlog/doc-map.json` (title, repo path, milestone, summary) is the data; `python3 -I tools/backlog/docs_sync.py [--write|--check]` regenerates the linking Backlog.md documents in `backlog/docs/` (links only, never copies). `backlog doc list` shows them.
- Subtasks: `backlog/families.json` maps a parent card (`fam-dlv`, `fam-town`, `fam-vaulttabs`, `fam-vaultv`) to a regex over child card keys; `python3 -I tools/backlog/parent_sync.py [--write]` writes the native `parent_task_id:` line (the CLI can only parent at create time).
- Priority: `python3 -I tools/backlog/prio_sync.py [--write]` sets open cards: parked or Deferred = low, tier T0/T1 high, T2/T3 medium, T4/T5 low, lane now high, later low, else unchanged. The assignee set stays the four runner types (check.py), so agent names stay in `agent:` and `branch:`.
- Archive: `python3 -I tools/backlog/archive_old.py [--write] [--days 14]` runs `backlog task archive` (reversible with `backlog task restore`) for Done cards older than 14 days in a milestone with no active card (Deferred does not count), unless a staying card depends on them, they parent a staying card, or a hand-written doc names `TASK-N`.
