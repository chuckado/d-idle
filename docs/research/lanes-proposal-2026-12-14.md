# Splitting d.idle into lanes: what the code allows, what to change in the plan, and the pilot

> status: DECIDED by the owner 2026-12-14, FIRST REVISION, NOT PERMANENT. The owner went through the twelve decisions one by one (relayed by the coordinator): eleven kept, some with notes, and one changed: **the lab is a lane of its own, with a lead session and no workers** (decision 12). So there are four session lanes: ui, api, bot, lab; core and release have none. The answers are in cards `lanedec-01` to `lanedec-12`; the lines for `docs/decisions.md` are drafted in [lanes-decisions-lines-draft-2026-12-14.md](lanes-decisions-lines-draft-2026-12-14.md) and not filed yet. `check_active_branches` stays off; the ui lane is the pilot; the api and bot split is decided after the pilot. Cards lanes (TASK-74464) and lanedec2 (TASK-74502). No lane is live yet: the pilot cards of section 13 do that. Sections 2 to 12 keep the analysis as it was written before the review; where the review changed the outcome the text says so.

Tags: **V** = read or run in this job on 2026-12-14 (the command or file is named); **S** = from a source that was read but not re-run here; **U** = not verified, with the way to settle it. Numbers come from `origin/main` at 609a844c8 and the 30 days from 2026-11-14, and are reproduced by `python3 -I docs/research/lane-drafts/lanegraph.py` (needs `go` and `git`; about a minute).

## 1. The answer in one screen

- **The one real line in the code is the wire.** The Flutter client under `ui/` imports no Go, talks to the bot only over the loopback JSON and SSE API, and 95 % of its commits touch nothing else. That is the first lane and the pilot.
- **"Backend" is not a separate program.** It is `internal/watch` (the HTTP and SSE layer, 29,762 lines), compiled into the bot binary; the api class imports play-logic packages over 25 edges. It can be a lane (`api`), but today 61 % of the branches that touch it also touch the bot. Whether it gets its own session is decided with numbers after the pilot (decision 02, so decided by the owner).
- **"Bot (D2 logic and game-state reading)" is two things.** Play logic (`bot`, 107 packages) and the layer that reads and drives the game plus the shared types (`core`, 60 packages, imported by everything). Core is too big and too entangled to be "a small lane" and the coordinator cannot own code, so core becomes a protected path class with a ride-along rule (decision 03).
- **Seven path classes, four session lanes (first revision).** `ui`, `api`, `bot` get a lead session with workers, in that order and only after each one before it is proved. `lab` gets a lead session with no workers: it checks main, keeps results outside the repo and files cards to the lane that owns the code; it never fixes (owner decision 12, changed from this proposal's recommendation). `core`, `ship` (release) and `ops` are classes in the manifest with rules but no session of their own.
- **A lane is path ownership plus an instruction file plus a lead session.** It is not a directory move and not a long-lived branch. With 78 merged branches a day, a lane session leads workers (one card, one branch, one worktree, as today); it does not do every card itself.
- **The coordinator never edits code, and also never commits on main.** Nothing does except the merge queue. It works from a clean worktree at `origin/main` and sends card batches through the queue's docs-only fast path.
- **Keep `check_active_branches` off.** Measured: 43 s per board read with it on, 0.8 s off, and it shows 42 cards from stale branches. Lanes read main and filter by the `lane-*` label.
- **First batch of cards:** the pilot only (8 cards), 4 placeholders for the later lanes with entry criteria, 12 decision cards (answered and reviewed 2026-12-14). Section 13.

## 2. Plan corrections

Each line: the owner's point, what is true, the evidence, the change.

1. **"Lanes: UI, bot (D2 logic and game-state reading), backend (services, data, the API the UI calls)."** UI survives as drawn. Backend survives as the `api` lane but is the presentation layer inside the bot binary, not a service. "Bot" splits into play logic and a shared core. Evidence: section 3 (V). Change: seven path classes; names in decision 01. After the owner's review: four of them are session lanes (ui, api, bot, and lab as a lead without workers, decision 12), as a first revision.
2. **"Each lane gets its own folder with its own CLAUDE.md."** A lane is many directories (the bot lane is 107 packages), so a CLAUDE.md inside "the lane's folder" only works for `ui/`. Evidence (V, run on Claude Code 2.1.328 in a throwaway repo): a nested `ui/CLAUDE.md` loads when a file under `ui/` is read; a root `CLAUDE.local.md` import loads only when the session starts at the root, not from a subdirectory. Change: one folder per lane at `lanes/<lane>/CLAUDE.md`, imported by the lane worktree's gitignored `CLAUDE.local.md`; sessions start at the worktree root (decision 07).
3. **"Its own git worktree and its own session."** One serial session per lane cannot carry the load: 2,329 branches merged in 30 days, 1,499 of them code (V, `git log --merges --first-parent`); the ui alone merged 52 branches in three days. A long-lived branch per lane is also the opposite of short-lived trunk branches (S, trunkbaseddevelopment.com). Change: the lane session is the lane's lead in a home worktree (detached at `origin/main`); each card still gets its own `agent/<card>` branch and worktree (decision 11).
4. **"A coordinator that only manages Backlog.md and never edits code."** Holds, with a precise meaning: it writes `backlog/` (cards, milestones) and, when the owner decided and the card carries `allow-adr: true`, the decision records. It does not hand-edit `docs/BACKLOG.md`, `CHANGELOG.md`, `docs/INDEX.md`, `docs/OWNERS` or the STATUS block: the merge step generates those from the cards (V, AGENTS.md). It runs the merge queue but the queue's code is the ops lane's. Change: a write list in the coordinator file (draft in `lane-drafts/coordinator-CLAUDE.md`).
5. **"The coordinator runs on main, so its board is the official view."** The board on `origin/main` is the official view, but no session can commit on main: agents never push and the merge queue worker is the only writer (V, AGENTS.md). The shared checkout is a detached HEAD and its local `main` is stale (V). Change: the coordinator works in its own clean worktree at `origin/main` and a card batch is a card-only branch through the queue, which batches docs-only entries (S, ops docs) (decision 08).
6. **"All its state lives in the repo, so it can be restarted fresh."** Not true today. Outside every repo: the merge queue's store, the coordinator handoff file (home cache, read by the session-cap hook) and owner answers given only in chat (V). Change: the handoff moves into the private ops repo; an answer is a decision only once it is in a `lanedec-*` card or `docs/decisions.md`; the runbook lists what is rebuilt from what (draft in `lane-drafts/coordinator-runbook.md`).
7. **"Backlog.md: turn on checkActiveBranches."** It was on until 2026-12-05 and the owner turned it off because `backlog task create` took minutes (V, card backlogcfg, TASK-2271). Measured again here: section 8. The combined view is also wrong in the way that matters: it adds cards from stale unmerged branches. Change: keep it off; lanes filter main by label (decision 04).
8. **"Mind the known issue where a local copy shadows another branch's copy."** Confirmed in the installed version: the working copy always sorts first, before status and date (V, function `lte` in the 1.55.3 binary; S, upstream issue 1024). With the scan off this cannot happen: every checkout shows its own files only, and "merge to main is when it counts" is already how the board works (the queue sets Queued, then Done or Verify).
9. **"One owner per task; the coordinator creates tasks on main."** Holds. The mechanism already exists: the `branch:` key on a card says which branch closes it, and the merge step closes every card that carries the merged branch (V, docs/backlog-howto.md "One branch, many cards"). One trap found while writing this batch: a card created on a batch branch inherits that branch and would be closed by the batch's own merge; the coordinator passes `--branch agent/<card>` (it is in the runbook draft).
10. **"Shared code belongs to the coordinator or a small core lane."** Neither. The coordinator cannot hold code by its own rule, and core is not small: 60 packages, 56,047 lines, with `internal/data` imported by 53 packages outside core and `internal/d2` by 52. Only 24 % of the commits that touch core touch nothing else, so a core session would be in the path of about five changes a day (V). Change: section 5.
11. **"CI runs per lane."** For the ui, yes, and it is new: no workflow runs Flutter today (V). For the Go lanes, per-lane test selection is unsafe in one module where a core change can break any package, and a workflow skipped by a path filter leaves a required check pending (S, GitHub docs). Change: one workflow, jobs scoped by the lanes a diff touches; Go lanes keep the whole-repo job (decision 09, section 7).
12. **"In the workspace tool, one d.idle tab with a sub-tab per lane."** The tool's own model is workspace, then tab, then pane (V, its `--help`). The match is one workspace with one tab per lane. Its name is also a machine name, which the leak check refuses in this repo, so the exact commands are in the private note named in section 12.
13. **"`claude agents` shows background sessions."** True (V, `claude agents --help`, 2.1.328: "Manage background agents"; `--json` prints active sessions, interactive and background; `--cwd` filters by start directory). A background session is started with `claude --bg`, attached with `claude attach`, stops when the machine shuts down and spends quota on its own (S, agent-view docs). It is a view, not a coordinator: it does not know about cards or lanes.
14. **"Tag each task with its lane."** The front matter key `lane:` already exists and means planning lane (`now`, `next`, `later`, ...), enforced by `check.py` (V). Change: the code lane is a label family `lane-ui` .. `lane-ops`, implemented on this branch for review (card lanetags, decision 06). Say "code lane" and "planning lane".
15. **"Migrate in steps; carve out one lane first, prove it, then the rest."** Kept, and made testable: section 10 defines the pilot, "proved", the go/no-go table and what is not touched meanwhile.

## 3. What the code says

Shape (V, `git ls-files`, `go list ./...`): one Go module, standard library only, 285 packages (154 under `internal/`, 80 under `cmd/`); a Flutter app under `ui/` (242 tracked files, 14,157 lines of Dart in `lib/`, 9,207 in `test/`); about 17.9 thousand tracked files, 7 workflows.

### 3.1 The draft manifest and the size of each class

`docs/research/lane-drafts/lanes-draft.tsv`: path prefix, lane; the longest prefix wins; every tracked file matches exactly one line (V, 0 unmatched).

| Class | Tracked files | Go packages | Go lines, no tests | What it is |
|---|---|---|---|---|
| ui | 502 | 0 | 0 | the Flutter client, its docs, the UI spikes under `experiments/` |
| api | 4,393 | 31 | 53,175 | `internal/watch` and the web screen it serves, `internal/api`, `server`, `status`, the view packages only the watch layer imports, `tools/uishots`, the wire docs (most of the files are web-screen screenshots under `docs/ui/`) |
| bot | 2,898 | 107 | 201,875 | play logic, `cmd/d2bot`, knob files, plan and build tables |
| core | 594 | 60 | 56,047 | memory and d2d reading, input, game data loader, saves, launch, goals and event types, the knob registry |
| lab | 1,899 | 48 | 57,418 | Proving Ground runner, drills, soaks, probes, emulator tools |
| ship | 526 | 37 | 29,813 | launcher, updater, bundles, containers, release |
| ops | 305 | 2 | 1,088 | backlog tools, CI scripts, hygiene (mostly Python and shell) |
| board | 2,838 | | | `backlog/`, the generated shared files, decision records |
| commons | 3,993 | | | research and probe docs, and evidence that travels with a change (scenario rows, verdicts, seeds, dark-launch rows) |

Three things the first draft got wrong and the numbers corrected (all V):

- **Knob files and plan tables are bot data inside core packages.** `internal/env` has fan-in 40 but 203 commits in 30 days, nearly all in `tuning_<group>.go`; `internal/plandata` has fan-in 27 and 161 commits, nearly all JSON tables. The manifest assigns those files to the lane of their content and leaves only the registry mechanism in core. After that, core's 30-day commit count is 195 and its top co-changed file has 10 touches.
- **The web screen stopped changing.** `internal/watch/web/` had 393 commits in 30 days but 0 since 2026-12-11, when the Flutter client landed (119 commits since). It stays with the server that serves it (api), and no Flutter commit ever touched `internal/watch` Go.
- **Evidence is not a lane.** Of the multi-lane branches in the first cut, 166 were a bot change carrying its Proving Ground rows, 50 its dark-launch ledger row (which AGENTS.md requires in the same change). Those paths are commons.

### 3.2 Import edges between classes

Production imports of the `internal/` and embedded data packages (V, lanegraph section 2). Row imports column.

| | api | bot | core | lab | ship |
|---|---|---|---|---|---|
| api | 18 | 25 | 16 | 0 | 1 |
| bot | 3 | 179 | 140 | 2 | 0 |
| core | 0 | 0 | 50 | 0 | 0 |
| lab | 0 | 20 | 14 | 5 | 1 |
| ship | 2 | 1 | 21 | 0 | 6 |

The layering **core, then bot, then api** already holds for all but **10 edges** (V):

- bot imports api: `internal/bot` imports `internal/api` and `internal/watch`; `internal/invdesk` imports `internal/status`
- bot imports lab: `internal/bot` imports `internal/splits` and `internal/stepgroup`
- ship imports api or bot: `internal/sentinel` imports `internal/server` and `internal/status`; `internal/fleet` imports `internal/bot`
- api imports ship: `internal/watch` imports `internal/selfupdate`
- lab imports ship: `internal/effcfg` imports `internal/apppreset`

Core imports nothing outside core. The mains under `cmd/` are composition roots (`cmd/d2bot` imports 101 internal packages) and are not bound by the layering; they are owned by a lane for editing only.

### 3.3 Who leans on core

Importers from outside core (V, lanegraph section 4): `internal/data` 53, `d2` 52, `env` 40, `input` 32, `d2dctl` 29, `goals` 22, `d2map` 19, `launch` 18, `mem` 17, `buildinfo` 14, `d2dinput` 11, `d2dsrc` 11, `cheat` 10, `quest` 10. Those fourteen are the **kernel**. Their churn is low: 30-day commits `mem` 0, `launch` 0, `goals` 4, `input` 11, `data` 16, `d2` 24.

### 3.4 How work actually crosses the lines

Branches merged in 30 days, by the classes their diff touches (V, lanegraph section 6; commons and board files ignored):

| | Branches |
|---|---|
| no code class (docs, cards) | 830 |
| one class | 1,052 |
| one class plus core | 75 |
| two or more classes besides core | 372 |

So 75 % of the 1,499 code branches already stay in one class when core may ride along. The 372 that do not: api+bot 142, bot+lab 95, ops+ship 23, lab+ops 23, bot+ops 15, the rest smaller.

Per class, branches that stay inside it over branches that touch it: **ui 59 of 71**, api 121 of 311, bot 572 of 872, core 16 of 150, lab 165 of 312, ship 97 of 164, ops 97 of 182. At commit level the ui is cleaner still: 140 of 147 commits touch ui only.

Reading: the ui is separable now. The api and bot seam is the most crossed line in the repo, because a feature today lands as one vertical branch (bot logic, its watch handler, its web panel). Since the Flutter client took over, 10 of 14 branches touching `internal/watch` Go were api only (small sample), so that seam may be getting quieter; the pilot re-measures it.

## 4. Lane by lane: who may import whom, who asks whom

| Lane or class | May import (internal/) | Asks for changes through | Session |
|---|---|---|---|
| ui | nothing in Go; the wire only | a card to api for a field, topic or verb | lane 1, pilot |
| api | api, bot, core | a card to bot when data is not exposed; owns the wire contract | lane 2, after the pilot, if decision 02 says so |
| bot | bot, core | a `lane-core` card for a kernel change; core files may ride along | lane 3 (or one Go lane with api) |
| core | core | nobody below it | no standing session; a session per `lane-core` card |
| lab | lab, api, bot, core | a bug card to the lane that owns the failing code (picked from the manifest) | a lead session, no workers (decision 12); not in the pilot. The lead edits no tracked file but cards; a change to the lab's own tooling is a `lane-lab` card worked by a worker the coordinator briefs |
| ship (release) | ship, core | cards to api or bot | class only, a plain category (decision 12) |
| ops | ops, core | | class only; worked by ordinary cards |
| board | | | the coordinator |
| commons | | | any lane, by the card's `owns:` |

A job that crosses lanes becomes one card per lane, linked bottom-up with `dependencies:` (core, bot, api, ui), each leaving main green alone. The owner's example (a ui task waiting on an api hook) is exactly this: the ui card depends on the api card, and the api card's `result:` carries the JSON path and type.

Paths are in the manifest, not here. Draft lane files: `lane-drafts/ui-CLAUDE.md`, `api-CLAUDE.md`, `bot-CLAUDE.md`, `core-CLAUDE.md`, `lab-CLAUDE.md`, `coordinator-CLAUDE.md`.

### 4.1 The lab lane (owner decision 12)

- **What it is.** One lead session, no workers. It runs checks against `origin/main`, keeps every run result outside the repo, and when a check fails it files a card to the lane that owns the failing code. It never fixes, retries until green, skips or quarantines.
- **What it may write.** Run results, outside the repo, and card files. No other tracked file. That is the whole of its edit rights, which is why the manifest's lab class (the runner, the drills, the emulator tools: 48 packages) is not "what the lab lead may edit": a card that changes that tooling carries `lane-lab` and is worked by a worker the coordinator briefs.
- **What it runs.** Every round (a new code head on main, at most hourly): the short tests as CI runs them, without game tables, and again with them. Daily: the whole gate, the Proving Ground smoke, the wire check, the manifest check. In the lab's night window only: the heavy tiers. The cadence is this proposal's (U until the lab runs for a week; the placeholder card records what was sustainable).
- **Where results live.** `~/.cache/d2lab/<date>/<check>-<main commit>/` on the machine that ran it (`RUN.txt`, the log, `verdict.txt`) and an index `~/.cache/d2lab/index.tsv`. Not in git; a card quotes at most 20 log lines and names the directory.
- **A bug card** carries the check and exact command, the commit, the table mode, seed or scenario, expected and got, how often it failed, the previous commit that passed, the suspected file, and no proposed fix. The owning lane is `tools/lanes/check.py --lane-of` of the failing test's file or of the first panic frame inside the repo; when two lanes are involved it says "owner unclear" and the coordinator settles it.
- **Why it earns a session** (evidence, V): the 2026-12-13 red main was a test that fails only without game tables, which a check of main in both modes finds; and after scenario rows and verdicts became commons, 165 of 312 branches touching the lab class stay inside it.
- Draft: `lane-drafts/lab-CLAUDE.md`. Placeholder card lanelab (TASK-74505) with entry criteria.

## 5. The shared-code rule

Two options were asked for. Neither fits the numbers (correction 10). The proposal (decision 03):

1. **Core is a protected path class with no standing session.**
2. **Ride-along.** A card of another lane may include core files when its `owns:` names them (the ownership check already enforces `owns:`) and the change does not rename or remove an exported name. The merge queue runs its whole-repo gates on every code branch already, so a core change is always tested against everything.
3. **Kernel cards.** Changing an exported name in one of the fourteen kernel packages is its own `lane-core` card, holding one `exclusive:` resource so that one is in flight at a time, done in three green steps: add the new name beside the old; move callers lane by lane; delete the old. Never one card that renames and moves callers across lanes.
4. **Content goes to its lane.** A knob file, a plan table or class data that sits in a core package is owned by the lane of its content, file by file in the manifest.
5. **The ratchet.** A Go test (card laneimports, a placeholder until lane 2) maps packages to classes from the manifest and fails on a new edge against the layering; the 10 edges of 3.2 are an allow list that may only shrink. It is a plain test that runs `go list`: standard library, no linter dependency (the linters that do this, go-arch-lint and depguard, are third-party tools, S).

Why not a multi-module split: the Go docs advise one module at the repository root for simpler maintenance and against committing `go.work` (S); `internal/` visibility would need an `internal` directory per lane, which is the rewrite the owner ruled out.

## 6. The wire contract between ui and api

What exists (V):

- Server side: `internal/watch/contract_test.go` compares each reply with a shape golden under `internal/watch/testdata/contract/*.shape` (a reply may add paths, never lose one or change a type; `UPDATE_CONTRACT=1` rewrites); `routetable_test.go` pins the route table (`testdata/routes.tsv`); `compat_test.go` pins older promises; `docs/watch-api.md` tables are checked by `apidocs_test.go`.
- Client side: `ui/test/fixtures/*_real.json`, recorded from a real bot on 2026-12-13 by `ui/tools/botsample.sh`, and `ui/test/realbot_test.dart` running the app's own parsers over them.

The gap (V): the shape goldens cover 3 of the 18 endpoints the client reads (config, hero, vault) plus the event stream, and no Go test reads the client's fixtures. The two halves are never compared. What the other fixtures under `internal/watch/testdata` pin was not traced (U; settle it inside card wirepin by listing the test that reads each).

Proposal (decision 05, cards wirepin and uiwirecheck):

- **One owner: the api lane.** The contract is the shape goldens, the route table and `docs/watch-api.md`. The ui lane never edits them; it asks with a card. The coordinator links the cards and edits neither side.
- **Pin every endpoint the client reads** with a shape golden (tests and goldens only).
- **Compare the halves without Flutter:** a standard-library Python check that every JSON path in a client fixture is in the server's golden. It runs in the hygiene step, so it guards both lanes on every branch.
- This is the light form of a consumer-driven contract (S, Fowler; Pact is the heavy form and a third-party dependency): the consumer's recorded expectations are checked against what the provider promises.

## 7. CI per lane, the serial queue and a red main

Today (V, `.github/workflows/ci.yml`, `tools/ci/check.sh`, `tools/ci/test.sh`): job `checks` always runs; job `test` runs the whole-repo gate and the short tests, and skips its heavy steps when a diff is only docs, cards and a few tool directories (a regex in the workflow); `test-windows` runs two packages on Windows; no job runs Flutter; `tools/ci/ui-gates.sh` exists and is called by nothing automatic. The merge queue is serial, runs whole-repo vet, test and race for code, batches docs-only entries, and holds every entry while main is red (S, ops docs; the fix-red entry is the one exception since 2026-12-13).

Proposal (decision 09):

1. **One workflow, lane-scoped jobs.** The manifest answers "which lanes does this diff touch"; each job has a job-level condition on that answer. No `on.paths` filter on a workflow whose check may become required.
2. **The ui job** (card uici): lockfile-enforced `pub get`, format, analyze, test; non-blocking at first, as the owner decided on 2026-12-14; a ui-only diff skips the heavy Go steps. **It becomes required at a set point** (owner note on decision 09): after 20 consecutive green runs of the job on main over at least 7 days, with no red or cancelled run in between, card uici-required (TASK-74504) removes `continue-on-error` and makes the skipped case report success so the required check never stays pending. The 20 is this proposal's value for the owner's N. Unknown until run: whether the golden tests pass on Linux fonts (U; the card says to tag them if not).
3. **Go lanes keep the whole-repo job.** One module; per-lane selection would let a core change through untested. Faster selection (the reverse-dependency closure of the changed packages) is possible later and is not part of this plan.
4. **The lab lane is not CI.** It runs after the merge, against main, on the lab's machines, and its output is cards. It does not gate a merge and does not replace any job; it is where the two table modes are both run on purpose.
5. **The queue** (placeholder card laneq, ops repo): a `ui-only` class beside `docs-only`, running the ui gates instead of the Go gates; later a red verdict that holds only the lanes it concerns. Not before the ui job has been green for two weeks.

**The tables mismatch.** CI runs the short tests with no game data: tests that need the extracted tables skip (V, the step name in ci.yml; `internal/gear/tables.go` reads `$D2_TABLES_DIR`, else the user cache; 43 test files skip without tables or an install). A machine with the table cache runs those tests. So "green here" and "green in CI" are different sets, in both directions: a table test can fail only where tables exist, and a test can pass only because tables are present. Every Go card in this plan therefore names the CI-like command, `D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 ./<pkg>`, next to the normal one. This is what turned main red on 2026-12-13 (V, `gh run view 49068369337 --log-failed`, run on main ce2668dc4 created 2026-12-13T04:47Z): job `test`, step "Tests (short, -p 2, no game data, tests that need tables skip)", `--- FAIL: TestRunD2DBootsOnFakeAndStopsCleanly` (`cmd/d2bot/d2dbackend_test.go:202`) with `gear: tables not extracted`; the other jobs of that run, `test-windows` included, were green. It is the CI short-test job, not the Windows job: the branch had passed the queue's gates on a machine where the tables exist, and a test that did not skip without them failed only in CI. (The Windows-only red the ops docs describe is another incident.) Whether the queue's worker always runs with tables was not checked directly (U; settle with one run of `tools/ci/test.sh` on the worker host with and without `D2_TABLES_DIR=/nonexistent` and compare the skip and fail counts).

## 8. Backlog.md: lane tags, the branch scan, decisions

**Lane tags (card lanetags, implemented on this branch for review).** Seven labels `lane-ui`, `lane-api`, `lane-bot`, `lane-core`, `lane-lab`, `lane-ship`, `lane-ops` in the closed set (`backlog/config.yml`, `tools/backlog/check.py`); a card carries at most one; optional for now. A lane lists its work with `backlog task list -l lane-ui -s "To Do" --ready --plain` (V, run). A label and not a key because the CLI and the web board filter labels and cannot filter custom keys (V, `backlog task list --help`). The component label stays: it is the area a card is filed under; the lane is who works it. Later (card lanemanifest) the check compares a card's lane label with the lane of its `owns:` paths.

**The branch scan.** What it does (V, from the source embedded in the installed 1.55.3 binary; S, README): with `check_active_branches` on, the tool lists branch tips newer than `active_branch_days` (local, and `origin/*` when `remote_operations` is on, after a fetch), loads task files from each, and for one task id picks: the working copy first; else the copy furthest along the status list (`most_progressed`); else the newest. Measured in a throwaway clone with 2,744 cards and 133 branches (V):

| Setting | `backlog board export` | `backlog task create` | Cards on the board |
|---|---|---|---|
| off (today) | 0.8 s | about 6 s (S, card backlogcfg) | 2,744 |
| on, 30 days | 42.7 s | 42.8 s | 2,786 |
| on, 2 days | 3.3 s | 3.4 s | 2,754 |

The 42 extra cards with the 30-day window are cards that exist only on unmerged branches: 35 Proposed, 4 In Progress, 3 Verify, from branches up to 16 days old (120 of 132 local branches are unmerged). No card changed column. `backlog task list` does not use the scan at all (V: identical output and time either way), and `check.py`, `board.py`, `plan.py`, `drift.py` and `new_task.py` read the working tree only. Upstream reports the same cost and two ranking problems (S: issue 1324 open, slow scans; 1325 open, a stale Done copy outranks In Progress on main; 1024 closed, working copy always wins).

Conclusion: keep it off. The view the owner wants (what is each lane doing) comes from main plus labels plus the queue; unmerged work is visible as `git branch --no-merged origin/main` and as Queued cards. If a combined board is still wanted, the cheap trial is the read-only board mirror with a 2-day window, not the shared config (decision 04).

**Decisions.** Backlog.md has a decision record (`backlog decision create` writes `backlog/decisions/decision-N - title.md` with Context, Decision, Consequences; V, tried in the throwaway clone). Not used: this repo's decision register is `docs/decisions.md` with its "Current truth" block, written only by the coordinator or the owner's own session, and a second register would compete with it; `check.py` does not look at `backlog/decisions/`; and a mirror of ADRs into that folder was already parked (TASK-22). Instead each structural decision is a card `lanedec-NN`: assigned to `user`, planning lane `waiting-owner` (so it shows on the coordinator's plan screen), carrying the question, the recommendation and the evidence (the eleven of this plan were answered on 2026-12-14 and are Done). When the owner answers, the coordinator writes the answer into `result:`, closes the card and files the line in `docs/decisions.md`. A fresh session finds them with `backlog task list -l lane-ops --search lanedec --plain` (V, run).

## 9. The coordinator, and restarting it from the repo

Job description (draft file `lane-drafts/coordinator-CLAUDE.md`): writes and splits cards, tags each with one lane, links dependencies bottom-up, keeps decision cards current, reconciles after merges (drift report, READY list), tells lane leads what unblocked. Never edits code, tests, tools, workflows, lane files or the wire contract. Keeps "the UI and backend contract current" by linking cards and reading `wirecheck`, not by editing the contract: that file has one owner, the api lane.

What a fresh session reads first (five read-only commands, in the draft), and what it can rebuild from git alone: the table in `lane-drafts/coordinator-runbook.md`. Not rebuildable from the repo today: the queue's store, the handoff file, chat-only answers (correction 6).

The lab lane (decision 12) is a second session that writes cards and no code. Its cards reach main the same way as the coordinator's, as a card-only branch the coordinator queues; the coordinator settles "owner unclear" cards and briefs a worker for `lane-lab` tooling cards. Its run results are outside the repo by decision, so they are not part of what a fresh coordinator rebuilds from git: it reads the cards.

Session limits (S, Claude Code docs; V for this repo's hook): a long session compacts and costs more per turn; this project already caps the coordinator at 300 turns or 6 hours by a hook, with a handoff file. The hook's scope is the working directory, so lane lead sessions are capped the same way and each needs its own handoff. Auto memory is shared by all worktrees of one repository (S), so lane-specific knowledge belongs in the lane file, not in memory.

## 10. Migration: the pilot, what "proved" means, and what waits

Rules for every card of the refactor (the owner's three):

- **Small steps, main always green.** A card is one shippable step. A mechanical step (a file added, a check wired as WARN) is separate from a behaviour change (WARN becomes FAIL). No card depends on a later card to compile. Each card's description carries its rollback (revert of the merge commit) and its green checks, including the CI-like command without tables for Go.
- **Decisions are written as they are made:** the `lanedec-*` cards.
- **One lane first.**

**The pilot lane is ui.** Reasons, all from section 3: no Go imports; 59 of 71 branches and 140 of 147 commits stay inside it; its hot files already need one integrator (owner decision 2026-12-14), which a lane lead is; its toolchain and gates are separate; and it exercises the one cross-lane link the owner named (a ui card waiting on an api card).

**What runs in the pilot:** a ui lane lead session in a home worktree linked with the ui lane file; cards pulled by label; one worker and one `agent/<card>` branch per card; the coordinator queues; the ui CI job; the wire check; the manifest check in WARN mode.

**"Proved end to end"** means all of:

| # | Criterion | Go when |
|---|---|---|
| 1 | Volume | 20 ui cards with `lane-ui` merged through the queue over at least 3 days |
| 2 | Lane escapes | 0 pilot branches changed a path outside ui, commons and their own card (manifest check WARN count) |
| 3 | The wire link | at least 1 ui card waited on an api card and both merged; no ui branch edited an api path; the wait is recorded |
| 4 | Main stays green | 0 minutes of red main caused by a pilot merge |
| 5 | CI | the ui job ran on every pilot merge that touched `ui/`; the Go steps skipped for ui-only diffs; verdicts recorded |
| 6 | The lane file loads | `/memory` shows `lanes/ui/CLAUDE.md` in every lane session (pasted into the record) |
| 7 | Restart | the lane session was restarted at least twice and resumed from the lane file, the board and the handoff without asking the owner anything |
| 8 | Throughput | merged ui cards per day not below 70 % of the three days before the pilot (6, 14 and 32 merged ui branches on 2026-12-11 to 13, V) |

Who verifies: the coordinator writes `docs/probes/lane-pilot-ui.md` from git and the queue log (card uipilot); one independent read of the record by a reviewer agent; the owner reads it and says go or no-go. A criterion that was not measured counts as no-go.

**The lab lane is not part of the pilot.** The pilot stays ui: the lab needs the manifest and the coordinator runbook on main first (it picks the owning lane from one and delivers cards through the other), and adding a second new kind of session would blur what the pilot proves. Its placeholder card lanelab starts after the pilot's go, or earlier on the owner's word.

**Not touched until the pilot says go:** no api, bot, lab or core lane session; no FAIL mode for the lane-escape check; no import ratchet; no queue change; no file moves anywhere. The manifest classifies everything from day one so the numbers of section 3.4 keep being measured.

**After a go:** lane 2 is api or "one Go lane" by decision 02 with the pilot-window numbers; then bot with the core rule; the lab lead can start as soon as its entry criteria hold. Each has a placeholder card with entry criteria (lane2-api, lane3-bot, lanelab, laneimports, laneq).

**Order of the tooling cards** (owner note on decision 10): one at a time, each merged before the next starts: main green first, then lanemanifest, lanelink, uici, wirepin. The cards' dependencies form that chain. lanemanifest leaves room for an areas level another agent may add: an optional third field per manifest line that the lane checks ignore (its acceptance box 5).

**Timing** (decision 10): the 2026-12-14 order of work puts process changes last and ties new code branches to the Verify column. The pilot's tooling cards are docs and tooling; its ui cards are ui work that happens anyway.

## 11. Failure modes of lane splits, and what this plan does about each

| Failure mode (S: shared kernel, Conway's law, trunk practice) | Here |
|---|---|
| Ownership gaps: files nobody owns | the manifest must match every tracked file; an unmatched file fails hygiene (card lanemanifest) |
| Shared-kernel contention: everyone waits on the kernel team | no kernel team; ride-along for additive changes, one kernel card at a time for renames (section 5) |
| Integration debt: lanes drift apart on long branches | no lane branches; one short branch per card; the serial queue tests every merge against main |
| Contract drift between client and server | one owner, shape goldens for every endpoint, the fixture check on every branch (section 6) |
| Stale worktrees and branches | 136 worktrees and 120 unmerged local branches exist today (V); the lane home worktree is detached at `origin/main` and holds no work; the branch scan stays off so stale branches cannot colour the board |
| The split fights how work is really done | measured first: 75 % of code branches already fit; the most crossed seam (api and bot) is not cut until its numbers say so |
| Coordinator becomes the bottleneck or loses state | it only writes cards; its state is the board plus a 40-line handoff; runbook for a fresh start |
| Hidden cross-lane edits | `owns:` is already enforced per card; the lane label is checked against `owns:` |

## 12. How to run it

Public half. `$MAIN` is the shared checkout, `$WT` the directory that holds the worktrees. The private half (the workspace tool's layout commands and the machine paths) is in the coordinator's private note `lanes-howto-private.md` beside the brief of this job; it cannot be in this repo (correction 12).

```sh
# the coordinator's clean worktree (read the board from origin/main, never from the shared checkout)
git -C $MAIN fetch origin
git -C $MAIN worktree add --detach $WT/board origin/main
cd $WT/board && tools/ops.sh link && claude -n coordinator

# the ui lane's home worktree (holds no work; refresh with: git fetch origin && git checkout --detach origin/main)
git -C $MAIN worktree add --detach $WT/lane-ui origin/main
cd $WT/lane-ui && tools/ops.sh link --lane ui     # after card lanelink; until then add the line @lanes/ui/CLAUDE.md to CLAUDE.local.md by hand
claude -n lane-ui                                 # start at the worktree ROOT: from a subdirectory the lane file does not load (V)
#   inside the session: /memory must list lanes/ui/CLAUDE.md

# what the lane lead runs to find work
backlog task list -l lane-ui -s "To Do" --ready --plain

# one card = one branch = one worktree, as today
git -C $MAIN worktree add $WT/<card> -b agent/<card> origin/main

# seeing the sessions
claude agents                 # agent view: background sessions (started with: claude --bg -n <name> "<prompt>")
claude agents --json          # active sessions, interactive and background, for scripts
claude attach <id|name>       # open a background session
```

Flags verified from `claude --help` and `claude agents --help` (2.1.328): `-n/--name`, `--bg/--background`, `-w/--worktree`, `attach`, `agents --json`, `agents --cwd`. Not used on purpose: `claude --worktree` creates its worktree under `.claude/worktrees/` on a `worktree-<name>` branch (S), which is not the `agent/<card>` branch the queue merges; and agent teams are experimental, off by default, and teammates share one checkout (S).

## 13. Cards created on this branch

On branch `agent/lanes` (done here): lanes (TASK-74464, this proposal), lanetags (TASK-74465, the labels).

Pilot (Proposed, planning lane next):

| Task | Card | Lane | Waits on |
|---|---|---|---|
| 74477 | lanemanifest: lane manifest and a check that every changed file has one lane | ops | lanetags, lanedec-01 |
| 74478 | lanelink: `tools/ops.sh link --lane` writes the lane import | ops | lanedec-07, lanemanifest |
| 74479 | laneui-claude: the ui lane file | ui | lanelink, lanemanifest |
| 74480 | uici: a ui job in ci.yml, non-blocking; Go tests skip ui-only diffs | ops | lanedec-09, lanelink |
| 74481 | wirepin: shape goldens for every endpoint the client reads | api | lanedec-05, uici |
| 74482 | uiwirecheck: the client's recorded replies must fit the server's goldens | ui | wirepin |
| 74483 | coordrunbook: coordinator runbook and role file | ops | lanedec-08, laneui-claude |
| 74484 | uipilot: twenty ui cards through the lane, go or no-go record | ui | all of the above, lanedec-10, lanedec-11 |

Placeholders (Proposed, planning lane later, entry criteria in each card): laneimports (74485), lane2-api (74486), lane3-bot (74487), laneq (74488), and since the owner's review uici-required (74504: the ui job becomes required after 20 consecutive green runs over 7 days) and lanelab (74505: the lab lane).

Decisions (assigned to `user`, Done since the owner's answers of 2026-12-14): lanedec-01 to lanedec-11 (74466 to 74476) and lanedec-12 (74503, the lab lane). The `docs/decisions.md` lines are drafted in [lanes-decisions-lines-draft-2026-12-14.md](lanes-decisions-lines-draft-2026-12-14.md) for the owner to check, and are the coordinator's to file.

Status after the answers: lanemanifest, lanelink, uici and wirepin are To Do and run in that order, each merged before the next starts; laneui-claude, uiwirecheck, coordrunbook and uipilot stay Proposed until the cards they wait on merge.

Every pilot card's acceptance criteria are checks that can fail when run (a test, an exit code, a CI run), and every description names the rollback and the green checks.

## 14. Decisions of the owner (were: OPEN QUESTIONS FOR THE OWNER)

First answered on 2026-12-14 by popup, then reviewed by the owner one by one the same day (relayed by the coordinator). Eleven kept, one changed. Each line is a decision of a FIRST REVISION of the lane layout, not a permanent one; the card holds the reason, the evidence and the owner's note. Nothing is open. The lines for `docs/decisions.md` are drafted in [lanes-decisions-lines-draft-2026-12-14.md](lanes-decisions-lines-draft-2026-12-14.md).

1. **Lane names and count** (lanedec-01). KEPT, as a first revision, not permanent: `ui`, `api`, `bot` each with a session; core shared, no session. With decision 12 the session lanes are four: ui, api, bot, lab.
2. **Split api from bot?** (lanedec-02). KEPT: decided after the ui pilot with the pilot-window numbers (rule of thumb: split when 60 % of api branches stay inside api for two weeks; 39 % over the last 30 days, 10 of 14 since the Flutter client landed). Until then one Go lane.
3. **Shared code** (lanedec-03). KEPT: core is a protected class with ride-along and single kernel cards; no core session.
4. **checkActiveBranches** (lanedec-04). KEPT: stays off; the coordinator reconciles the board after merges.
5. **The wire contract** (lanedec-05). KEPT: the api lane owns it (goldens, route table, `docs/watch-api.md`); the ui asks through cards.
6. **Label or key** (lanedec-06). KEPT FOR NOW: labels `lane-ui` .. `lane-ops`; `lane:` stays the planning lane. Note: we may need to shift to a lane field (a front matter key). Triggers that reopen it: a card legitimately needs two lanes and cannot be split into linked cards; `check.py` cannot express a needed rule on labels (a lane plus an area, or a rule that must read a value); the areas level adds a second axis and label names would multiply; or the Backlog CLI and board learn to filter custom keys.
7. **Lane files** (lanedec-07). KEPT: `lanes/<lane>/CLAUDE.md`, loaded through each worktree's `CLAUDE.local.md`; sessions start at the worktree root.
8. **The coordinator's place** (lanedec-08). KEPT: a clean worktree at `origin/main`; changes through the merge queue.
9. **CI per lane** (lanedec-09). KEPT: one workflow with lane-scoped jobs, a non-blocking ui job first, Go lanes on the whole-repo job. Note: the ui job becomes REQUIRED after 20 consecutive green runs on main over at least 7 days (card uici-required; the 20 is this proposal's value for the owner's N).
10. **When** (lanedec-10). KEPT: the tooling cards start now, in this order, each merged before the next starts: main green first, then lanemanifest, lanelink, uici, wirepin. Note: lanemanifest leaves room for the areas level (an optional field the lane checks ignore).
11. **Lane lead or lone session** (lanedec-11). KEPT: a lane session leads workers (the lab lead of decision 12 has none).
12. **Are lab and release lanes?** (lanedec-12, a card added for it: the question had none). CHANGED. This proposal recommended no session for either. The owner decided: the LAB gets its own lane with a lead session and NO workers; it runs checks against main, keeps run results outside the repo, and when it finds a bug files a card to the lane that owns that code; it never fixes anything itself. RELEASE stays a plain category with no session. Section 4.1.

Still the owner's own steps, not decisions of this plan: (a) `/.claude/` is gitignored, so path-scoped rule files cannot be committed; the plan avoids them, and if they are wanted later the change is two lines in `.gitignore`. (b) Moving the handoff file into the ops repo means editing the session-cap hook in the owner's home configuration.

## 15. Sources

Code and repo (V, 2026-12-14 unless marked):

- `go list ./...`, `git ls-files`, `git log` on `origin/main` 609a844c8, through `docs/research/lane-drafts/lanegraph.py` and `lanes-draft.tsv`
- `.github/workflows/ci.yml`, `tools/ci/check.sh`, `tools/ci/test.sh`, `tools/ci/ui-gates.sh`, `tools/preflight-local.sh`, `tools/ops.sh`, `.gitignore`
- `backlog/config.yml`, `tools/backlog/check.py`, `new_task.py`, `docs/backlog-howto.md`, card TASK-2271 (backlogcfg), TASK-22
- `internal/watch/contract_test.go`, `compat_test.go`, `routetable_test.go`, `internal/watch/testdata/contract/`, `ui/test/realbot_test.dart`, `ui/tools/botsample.sh`, `docs/watch-api.md`, `internal/gear/tables.go`
- `docs/adr/0038-flutter-second-toolchain.md`, `docs/decisions.md` (Current truth and the 2026-12-14 lines), `docs/ui-linux-build.md`, `docs/process/red-main-prevention-2026-12-11.md`, AGENTS.md
- Backlog.md 1.55.3: `backlog --help`, `backlog task list --help`, `backlog decision --help`; the JavaScript embedded in the installed binary (functions `lte`, `cte`, `listRecentBranchTips`, `computeActiveBranchSnapshot`); timings in a throwaway clone
- Claude Code 2.1.328: `claude --help`, `claude agents --help`; five headless runs in a throwaway repo for the CLAUDE.md loading rules
- the workspace tool's `--help` and its `workspace`, `tab`, `worktree` subcommand help (flags only; no command was executed, its server was not reachable: U until run once by hand)
- the private ops repo's merge docs (S: read, not run): docs-only fast path and batch, the red-main hold, the fix-red entry, the Windows gate

Web (S, read 2026-12-14 by two research agents; the pages were fetched, not re-read here):

- Claude Code docs: code.claude.com/docs/en/worktrees, /memory, /sub-agents, /agent-teams, /agent-view, /sessions, /settings, /hooks, /best-practices, /common-workflows, /context-window
- Backlog.md: the README on github.com/MrLesk/Backlog.md; issues 1324, 1325, 1024, 818, 689 (gists from a summariser, treat as paraphrase)
- Go: go.dev/doc/modules/managing-source, go.dev/ref/mod#workspaces, go.dev/doc/go1.4#internalpackages
- Import linters: github.com/fe3dback/go-arch-lint, github.com/OpenPeeDeeP/depguard, github.com/roblaszczak/go-cleanarch
- GitHub Actions: run 49068369337 of this repository's ci workflow (V, read with `gh run view --log-failed`)
- GitHub: workflow syntax (`paths`), troubleshooting required status checks, about code owners, managing a merge queue
- Practice: trunkbaseddevelopment.com (short-lived feature branches, branch by abstraction), martinfowler.com (ConwaysLaw, ContractTest, consumerDrivenContracts), docs.pact.io

## 16. Not verified, and how to settle each

| Unverified | Settle with |
|---|---|
| The workspace tool's layout commands | run the four commands of the private note once by hand, paste its tab list into the runbook |
| Whether the Flutter golden tests pass on a Linux runner | the first run of the ui job (card uici) |
| Whether the queue's worker always runs tests with the game tables (the 2026-12-13 red shows it did for that branch) | one `tools/ci/test.sh` run on the worker host with and without `D2_TABLES_DIR=/nonexistent`; compare skip and fail counts |
| What the non-shape fixtures under `internal/watch/testdata` pin | card wirepin lists the test that reads each |
| Interactive behaviour of the lane file (`/memory` listing) | first lane session (pilot criterion 6); headless runs already show the content loads |
| Whether project settings under `.claude/` load when a session starts in a subdirectory | not needed: lane sessions start at the worktree root |
| Which Backlog.md release fixed upstream issue 1024 | not needed while the scan is off; check the release notes before turning it on anywhere |
| The api and bot seam after the web screen froze (10 of 14 is a small sample) | `lanegraph.py --since <pilot start>` in the pilot record |
| Cost of a code merge in the queue (minutes) and so the wait a two-card split adds | read ten recent queue entries; record in the pilot's wire-link criterion |
