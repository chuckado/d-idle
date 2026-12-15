# Chunking the code base into areas: the map, the mechanisms, and the vault pilot

> status: PROPOSAL with a pilot implemented on branches `agent/areamap` to `agent/areavault-pilot` (not queued). Decisions 01 to 05 were made by the areas agent under the owner's free-rein order of 2026-12-14 and can be overturned; decisions 06 and 07 wait for the owner (section 9). It builds on the lanes plan ([lanes-proposal-2026-12-14.md](lanes-proposal-2026-12-14.md)) and corrects it in four places (section 2).

Tags: **V** = read or run in this job on 2026-12-14 (the command is named); **S** = from a source that was read but not re-run; **U** = not verified, with the way to settle it. Numbers come from `origin/main` at 183c5d9d2 plus this branch and the 30 days from 2026-11-14. Reproduce: section 12.

## 1. The answer in one screen

- **The lanes cut the repository by layer. The bot lane is still 107 packages and 202 thousand lines. An area cuts by subject:** `bot/vault`, `bot/quests`, `bot/combat`, `bot/nav`, `bot/town`, `bot/plan`, `bot/loop`. A session that works on the vault reads 162 files and 20,659 lines, not 2,898 files and 204,145 lines, and its tests take 12 seconds.
- **An area is a manifest entry, an instruction file, a test command and import rules. It is not a directory.** Moving packages buys nothing the manifest does not give, and costs import rewrites in 75 to 197 files per area plus a broken build for every active branch that adds a file in a moved directory (decision 01).
- **The same subject crosses the lanes, so an area name is a slice:** `bot/vault`, `api/vault`, `ui/vault`, `core/vault`, `lab/vault`. The lane rule still decides who edits what; the slice name is how the cards of one feature find each other (decision 04).
- **Only two subjects are real communities in the import graph: the vault and the quests.** The other five are working sets drawn by domain around one hub package each. Said plainly so nobody expects them to behave like modules.
- **The big packages cannot be split into sub-packages cheaply.** In `internal/bot`, `internal/combat`, `internal/watch`, `internal/town`, `internal/nav` between 85 and 96 percent of the lines sit in one cycle of files, held together by one type each. Areas claim file groups inside them by prefix instead (decision 05).
- **The thing that defeats focus today is not package layout. It is a dozen shared files every feature edits:** `internal/bot/goal.go` (80 merged branches in 30 days), `runner.go` (79), `loop.go` (62), `cmd/d2bot/d2dbackend.go` (56), `internal/watch/funwire.go` (54), the knob files. Only 20 to 34 percent of the branches that touch an area stay inside its slice. The cheapest real modularization is one registration file per area, the way retired knobs already have one file per knob. The pilot does the first one (`tuning_vault.go`).
- **Pilot: `bot/vault`,** six cards, implemented and green, behaviour unchanged (effective config hash and setup goldens identical). Section 6.

## 2. Corrections to the lanes plan

1. **"`internal/watch` is 58k lines, `internal/bot` 58k, `combat` 34k."** Those figures include the tests. Without tests: `internal/bot` 29,577, `internal/watch` 29,762, `internal/combat` 16,571, and `cmd/d2bot` is the fourth giant at 20,653 (V, `areagraph.py cuts`). The brief's figure for the lane (2,898 files, 107 packages, about 202k lines without tests) is right (V).
2. **"Bot lane: the knob files `internal/env/tuning*.go`."** The lane manifest lists the knob files one by one, so a new knob file falls into core until a line is added. This branch adds `internal/env/tuning_vault.go` and its line in the draft manifest. Card lanemanifest should either take the line or match `internal/env/tuning_*.go` by pattern (U: its matcher is prefix-only today).
3. **"The ui lane owns `ui/`; the api lane owns the wire."** True, and the areas show the price: 43 of the 71 branches that touched `bot/vault` in 30 days also touched `api/vault`, and 11 touched the Flutter vault panel (V, `areagraph.py history`). The three-card rule of the lanes plan (bot exposes, api wires, ui draws) will be the normal case for vault work, not the exception. The pilot record of the ui lane should count how often that wait happens.
4. **"The 10 edges against the layering."** Still 10 (not re-derived edge by edge here, S). Inside the bot lane this job adds the next level: 43 import edges between the six areas other than the hub, and the area graph is one cycle (section 3.3). The lane ratchet (card laneimports) and the area rules are the same kind of check (a Go test over import lines with a list that only shrinks); laneimports can reuse the import reader of `tools/areas`.

Nothing else in the lanes plan was found wrong. The effective config hash named in this job's brief (e695d04cfde3) was main's on 2026-12-13; main's is d7bdc011c09b now (V, `release/gates.json` and `go run ./cmd/effcfg --app`).

## 3. What the code says

### 3.1 The area map

`tools/areas/areas.tsv`: path prefix, area; the longest prefix wins; a prefix may end inside a file name. `python3 -I tools/areas/areagraph.py map` (V):

| Area | Packages | Lines, no tests | Test lines | What it is | Hub |
|---|---|---|---|---|---|
| bot/loop | 25 | 64,346 | 59,176 | the run loop, the arbiter and decision record, `cmd/d2bot` (the composition root), the d2d rigs | `internal/bot` (29,577), `cmd/d2bot` (20,653) |
| bot/town | 26 | 38,131 | 31,495 | town trips, vendors, loot and loot rules, gear, mercenary, the leveler | `internal/town` (11,368) |
| bot/combat | 16 | 36,929 | 33,466 | fighting, skills and loadout, survival, bosses, resources | `internal/combat` (16,571) |
| bot/vault | 12 | 20,659 | 15,114 | the item vault: store, keeper, cube, tabs, bulk identify, ether, advisor | `internal/vaultkeep` (7,827) |
| bot/quests | 9 | 18,228 | 17,701 | quest board, task engine, NPC talk, operator orders | `internal/questboard` (9,468) |
| bot/nav | 6 | 17,338 | 14,303 | pathing, map knowledge, the nav tools under `cmd/` | `internal/nav` (9,899) |
| bot/plan | 13 | 8,441 | 7,494 | build and plan tables, points, unlocks, campaign order | `internal/plandata` (fan-in 27) |
| api/vault, core/vault, lab/vault, ui/vault | files only | 4,177 / 934 / 849 / Dart | | the vault slice in the other lanes | |
| api, core, lab, ship, ops (no areas yet) | 31 / 60 / 48 / 37 / 4 | 49,006 / 52,918 / 56,569 / 29,813 / 1,393 | | as in the lanes plan | |

Lines count the files an area claims, including its files inside other packages (2,521 lines of `cmd/d2bot` belong to `bot/vault`). Every Go package of the bot lane is in exactly one area (test `TestEveryBotPackageHasAnArea`).

What each area leans on and offers (V, same command; references are type-checked uses of a name declared in another file, counted by `tools/areas/symref`):

| Area | References to core | To other bot areas | Used by the hub (bot/loop) | Used by api | Exported names other areas use |
|---|---|---|---|---|---|
| bot/vault | 994 | town 571 (its own files inside `internal/loot` calling loot) | 99 | 885 | 195 |
| bot/quests | 307 | loop 142, town 54, combat 24 | 2,032 | 641 | 332 |
| bot/plan | 234 | town 23 | 424 | 422 | 102 |
| bot/nav | 3,431 | loop 638 (knobs) | 198 | 8 | 39 |
| bot/combat | 3,313 | loop 314, town 79, plan 42 | 1,728 | 238 | 331 |
| bot/town | 7,012 | loop 401, combat 94, vault 73 | 1,169 | 291 | 346 |

### 3.2 Which of these are real communities

Deterministic Louvain modularity on the bot lane's library packages (`areagraph.py cluster`; no randomness, two runs print the same; V), under three settings:

| Setting | Communities | Modularity | Packages in a community whose majority area is their own |
|---|---|---|---|
| hubs with fan-in 12 or more removed (5 packages), weights = symbol references | 9 | 0.542 | 72 of 88 |
| nothing removed | 8 | 0.495 | 70 of 93 |
| fan-in 8 or more removed (12 packages) | 15 | 0.765 | 70 of 81 |

Two communities come out the same every time: **the vault** (`vault`, `vaultkeep`, `vaultcube`, `vaultplace`, `vaulttabs`, `charms`, `ether`, `bulkid` and their data) and **the quests** (`questboard`, `questspec`, `task`, `task/sim`, `talk`, `ops` and their data). Everything else regroups when the setting changes: `internal/bot`, `boss`, `points`, `decide`, `ladder` form one mass; town and loot another; the loadout packages a third. The coordinator's rough check found the same shape (S). So five of the seven areas are drawn by domain and by which hub they serve, and the manifest says so in its comments.

Packages the numbers place elsewhere than the domain does (V, "leans elsewhere" in the map): `boss` (referenced by the hub and by `cmd/bossrun`, hardly by combat), `unlock` (36 references from combat, 1 from plan). Left where the domain puts them; they are the first candidates if an area is closed.

### 3.3 Edges between the areas

Library import edges between bot areas, the hub not counted as importer: **43** (V, listed by `go test ./tools/areas` once an area is closed). By pair: town to vault 5, combat to town 5, town to combat 4 (all four are `resource`), town to plan 4, combat to loop 4, quests to town 4, combat to plan 3, combat to nav 2, quests to combat 2, vault to town 2, and seven single edges.

The area graph is one cycle (V): combat imports town (`merc`, `gear`, `town/panel`) and town imports combat (`resource`); town imports vault and vault imports town (`appetite`, `cubejobs`); plan imports town (`reach` imports `leveler`) and town imports plan. Go allows this because the cycle is between areas, not between packages. It rules out any mechanism that needs areas to be acyclic (section 4, mechanism v).

Shared small packages cause most of it: `plandata` (used by four areas), `resource`, `journal`, `ladder`, `appetite`, `gear`, `merc`, `admit`. A later "bot kit" area for the leaf types would cut the 43 to about half (U: not tried; the list is `areagraph.py map`).

### 3.4 The vault is a slice through every lane

`python3 -I tools/areas/area.py slice vault` (V): 162 files in `bot/vault`, 63 in `api/vault` (`internal/watch/vault*.go`, `etherapi.go`, the shape goldens, the fixture builders), 16 in `ui/vault`, 4 in `core/vault` (`internal/d2dctl/vault_*.go`, the engine verbs), 5 in `lab/vault`.

### 3.5 How work really crosses the areas

Branches merged in 30 days, by slice (Go and Dart files only; V, `areagraph.py slices`):

| Slice | Branches that touch it | Fully inside the slice | At most 2 files outside | Share of their files inside |
|---|---|---|---|---|
| vault | 109 | 22 (20 %) | 48 (44 %) | 49 % |
| quests | 162 | 30 (18 %) | 58 (35 %) | 39 % |
| combat | 224 | 66 (29 %) | 111 (49 %) | 46 % |
| nav | 106 | 37 (34 %) | 51 (48 %) | 40 % |
| town | 189 | 36 (19 %) | 69 (36 %) | 35 % |
| plan | 89 | 17 (19 %) | 32 (35 %) | 29 % |
| loop | 534 | 120 (22 %) | 200 (37 %) | 44 % |

For comparison the bot lane as a whole keeps 615 of 844 branches inside bot plus core (72 %). **So an area is a reading scope and a test scope today, not yet a writing scope.** Claiming more glue files for an area does not change that: giving `bot/quests` the 20 quest files of `internal/bot` and its wire files doubles the branches that touch it (308) and leaves 21 % fully inside (V).

What the branches touch outside their slice is a short list of shared files (V, `areagraph.py hotfiles --slice vault`; production Go files by merged branches in 30 days): `internal/bot/goal.go` 80, `internal/bot/runner.go` 79, `internal/bot/loop.go` 62, `cmd/d2bot/d2dbackend.go` 56, `internal/bot/task.go` 55, `internal/watch/funwire.go` 54, `internal/bot/questboard.go` 52, `internal/combat/fighter.go` 52, `cmd/d2bot/ladder.go` 51, `internal/env/tuning_bot.go` 44. For the vault slice in particular: `internal/env/tuning_loot.go` (15 of its 109 branches), `internal/watch/funwire.go` (14: the `Options` struct that mounts every page), `cmd/d2bot/ladder.go` and `d2dbackend.go` (8 each).

## 4. The mechanisms, evaluated for this repository

One standard-library Go module, about 78 merges a day through a serial queue, 44 unmerged branches active in the last 7 days (V, `areagraph.py movecost`).

| # | Mechanism | What it costs here | What it gives | Verdict |
|---|---|---|---|---|
| i | **Virtual area:** manifest lines, an area file, a test command, import rules with a shrinking allow list | one data file, one instruction file of 28 lines, one Go test that parses imports (0.13 s) | the reading scope, a test loop of 4 to 50 s for six of the seven areas (largest process 183 MB for the vault), edges that cannot grow unseen | **Do it, area by area.** The pilot. |
| ii | **Physical move** of an area's packages into one directory | vault: 75 Go files outside and 56 inside change an import line, 29 docs and scripts and 55 cards name the paths, 3 of 44 active branches edit a touched file. quests: 169 files, 9 branches, and 6 files those branches ADD in the old directories, which git cannot carry along, so the build breaks until each is moved by hand. combat: 197 files, 7 branches, 7 added files (V, `movecost`) | a directory name. The vault packages already share the prefix `internal/vault*` | **Not worth it.** Revisit only together with iv. |
| iii | **Split a giant into sub-packages behind interfaces** | a sub-package needs a one-way cut. In `internal/bot` 112 of 130 files (94 % of lines) are one cycle; without field and method access it is still 70 files (81 %); the best grouping found leaves 65 % of references crossing a line. `Runner` alone is referenced 2,091 times from other files (section 5) | real compile-time separation | **Not now, and not for bot, combat, nav or town at all without a design change to the hub type.** Two candidates exist where the cut is nearly one-way (section 5). |
| iv | **`internal/` directories** so the compiler enforces the boundary | needs ii first. And it only helps for packages nobody outside imports: 12 of the 79 bot library packages are imported only from inside their area; **0 of the 10 vault packages** (`cmd/d2bot`, `internal/watch` and the scenario runner import all of them) (V) | compiler-checked privacy | **No.** The rule test does the same job without moving anything and can express "the api lane may import it, the town area may not", which `internal/` cannot. |
| v | **go.work or several modules** | the area graph is one cycle, so areas cannot be modules until at least the 43 edges are untangled; cross-module changes need `replace` or versions; the project rule is one standard-library module, and the Go documentation advises one module per repository and against committing `go.work` (S, lanes plan) | separate builds | **No.** Would be reconsidered only if a part ships on its own (nothing does). |
| vi | **One registration file per area** in the shared files every feature edits (not in the brief; found by the history) | per file a mechanical move that leaves order and values unchanged; `tuning_vault.go` took 15 moved lines and one test | removes the most common reason a branch leaves its area and the most common merge conflict | **Do it where the history shows a hot shared file:** knob lists first, then the page mounts in `internal/watch/funwire.go` and the backend wiring in `cmd/d2bot/d2dbackend.go` (section 7). The retired-knob files (`internal/env/retired_<knob>.go`) already work this way. |

Per area: all seven get mechanism i in the order of section 7; vi follows the hot-file list; iii only for the two candidates of section 5; ii, iv and v for none.

## 5. The giants: can they be split, and where

`python3 -I tools/areas/areagraph.py cuts <package>` (V). "Cycle" is the largest strongly connected set of files (file A uses a name declared in file B, and so on back to A). "Soft cycle" ignores field and method access, which an interface could carry.

| Package | Files | Lines | Cycle (share of lines) | Soft cycle | Hub type (references from other files) | References crossing the best file grouping |
|---|---|---|---|---|---|---|
| `internal/bot` | 130 | 29,577 | 112 files (94 %) | 70 files (81 %) | `Runner` 2,091 | 65 % |
| `internal/watch` | 122 | 29,762 | 106 files (92 %) | 103 files (91 %) | `Hub` 262 | 32 % |
| `cmd/d2bot` | 114 | 20,653 | 63 files (65 %) | 61 files (65 %) | `runnerRef` 42 | 28 % |
| `internal/combat` | 83 | 16,571 | 74 files (96 %) | 64 files (88 %) | `Fighter` 1,106 | 44 % |
| `internal/town` | 40 | 11,368 | 30 files (85 %) | 16 files (63 %) | `Town` 1,048 | 47 % |
| `internal/nav` | 34 | 9,899 | 24 files (87 %) | 17 files (70 %) | `Navigator` 513 | 68 % |
| `internal/questboard` | 32 | 9,468 | 26 files (90 %) | 24 files (89 %) | `Exec` 193 | 40 % |
| `internal/vaultkeep` | 18 | 7,827 | 15 files (87 %) | 15 files (87 %) | `Keeper` 437 | 52 % |

Reading:

- **`internal/bot`, `combat`, `town`, `nav`: one big type with methods spread over every file.** A file is a chapter of `Runner`, not a unit. Splitting means changing what `Runner` is, which is a design job with behaviour risk, not a mechanical refactor. Inside them the areas claim files by prefix, and the hot-file rule of the owner (one integrator branch per hot file per day) stays the working answer.
- **`internal/watch`: the vault files are a nearly one-way group.** Nine files, 2,722 lines (`vaultapi*.go`, `vaultcache.go`, `vaultcarry.go`, `vaultorders.go`, `tipview.go`): they use the rest of the package 208 times and the rest uses them 8 times. That is the first sub-package candidate in the repository (`internal/watch/vaultpage`), an api-lane card after the ui pilot: export or pass in what the 208 references need (mostly `Hub` helpers), mount it from `funwire.go` through an interface. Not done here: it is in the api lane and the wire goldens must be shown unchanged.
- **`cmd/d2bot` is the composition root and can be thinned.** It imports 101 internal packages from 11 areas; 51 of its 114 files (7,129 lines) are outside the cycle, and its `*wire.go` files already sort by area: vault 9 files and 2,218 lines, town 14 and 3,128, combat 13 and 3,064, quests 5 and 1,282, plan 5 and 999 (V, by which area a file mostly references). The real root is `main.go`, `serve.go`, `d2dbackend.go`, `live.go`, `play.go`, `supervise.go`. A wire file that needs only `options` and its own area can become a package `internal/<area>wire` with one constructor the root calls. Entry criterion: the area is closed and its wire files are outside the cycle (true for the vault's `advisewire.go`, `opsvaultclear.go`; not for `vaultkeep.go`, which reads `runnerRef`).
- **Other mains:** 80 directories under `cmd/` (26 lab, 24 core, 13 ship, 9 bot, 6 api, 2 ops). After `cmd/d2bot` the widest are `tools/uishots` (33 imports, 9 areas), `cmd/d2drill` (28) and `cmd/d2scenario` (20). They are test rigs and viewers; nothing in them blocks an area.

## 6. The pilot: bot/vault

### 6.1 Why the vault and not the quests (decision 03)

| | bot/vault | bot/quests |
|---|---|---|
| Packages it compiles against outside itself (`areagraph.py scope`) | 17 (15 core, 2 small type packages) | 61 (19 core, 18 town, 8 combat, 6 vault, 6 loop ...) |
| Library edges to and from other bot areas | 2 out, 6 in | 8 out, the hub in through 2,032 references |
| Exported names other areas use | 195 | 332 |
| Active branches a change of its paths meets (`movecost`) | 3 of 44 | 9 of 44 |
| Own tests, as CI runs them | 12 s | 50 s |

Both are real communities; the vault is the one whose edges can be written on one screen.

### 6.2 The cards (stacked branches, each green on the one before; none queued)

| # | Task | Card and branch `agent/<card>` | What it adds | Waits on |
|---|---|---|---|---|
| 1 | 74489 | areamap | `tools/areas`: `symref`, `areagraph.py`, `areas.tsv`, the manifest checks, `area.py`; this document; decisions 01 to 05 | |
| 2 | 74490 | areavault-rules | `rules.tsv`, `allow.tsv`, `rules_test.go`: the closed-area import rules | 1 |
| 3 | 74491 | areavault-knobs | `internal/env/tuning_vault.go` (the 15 vault knob registrations, moved; order and values unchanged) and its test | 1 |
| 4 | 74492 | areavault-file | `lanes/bot/vault/CLAUDE.md` and the test that keeps it short and true | 2, 3 |
| 5 | 74493 | areavault-ci | job `area-tests` in `ci.yml` (non-blocking), `tools/areas/ci.sh` | 4 |
| 6 | 74494 | areavault-pilot | `docs/probes/area-pilot-vault-2026-12-14.md`: the baseline and the go or no-go table | 5 |

Every card: one shippable step; a mechanical step (3) apart from the rule steps; acceptance criteria that fail when run on the old layout; rollback is the revert of its merge commit; green checks named with the CI-like command (`D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 ...`).

### 6.3 The rules of a closed area

`tools/areas/rules.tsv` has one line: `bot/vault` may import `core`. `go test ./tools/areas` (0.13 s, parses import lines with `go/parser`, no subprocess) then holds two rules:

1. The area's packages import only themselves, the standard library and core.
2. No library package of another bot area imports the area. Mains and the lanes above (api, lab) are free; the lane rules bind them.

`tools/areas/allow.tsv` lists the 8 edges that break a rule today, each with a reason: 2 out (`advisor` to `cubejobs`, `vaultkeep` to `appetite`: two leaf type packages of town) and 6 in (`loot` to `vault`, `vaultplace`, `data/vault`; `town` to `bulkid`, `charms`; `loadoutwords` to `bulkid`). A new edge fails with the edge, the rule and the three ways out. A line whose edge is gone fails too, so the list only shrinks. The first line to remove is known: `loadoutwords` imports `bulkid` only for `bulkid.Thousands`, a number formatter (V).

Whether this test is blocking from its first day is the owner's call (decision 06). It is written as blocking.

### 6.4 Before and after

| What a vault session has | Before (the bot lane) | After (the area) | Command |
|---|---|---|---|
| Tracked files in scope | 2,898 | 162 | `areagraph.py scope bot/vault` |
| Go lines without tests | 204,145 | 20,659 (16,406 in its own packages) | same |
| Go lines with tests | 382,912 | 35,773 | same |
| Packages its code compiles against | everything `cmd/d2bot` pulls in | 17 outside itself | same |
| Its own test loop, CI-like, one package at a time | no named set; the whole-repo job has a 30-minute limit | 12 s for the 12 packages, about 30 s more for the vault tests of the five big packages | `area.py test bot/vault` |
| Edges to other bot areas | unknown | 8, listed, shrinking | `go test ./tools/areas` |
| Knob file a vault card edits | `tuning_loot.go`, shared with every loot card (15 vault branches in 30 days) | `tuning_vault.go` | `git log -- internal/env/tuning_vault.go` |
| Branches that stay inside the slice | 22 of 109 (20 %); 48 with at most 2 files outside | measured after the pilot cards run (section 8) | `areagraph.py history --area bot/vault` |

Other areas, own tests CI-like on the worker host at nice 19 (V): plan 4 s, vault 12 s, combat 13 s, town 19 s, nav 36 s, quests 50 s, loop 295 s (`internal/bot` and `cmd/d2bot`); 429 s for all 107 packages of the lane, all green without game tables. Six of the seven areas give a verdict in under a minute.

Behaviour is unchanged (V, each run on this branch and on main): `go run ./cmd/effcfg --app` hash d7bdc011c09b (the pin in `release/gates.json`), `--lab` aa50190f7ee0, `go run ./cmd/effcfg --app --check` exit 0, `go run ./cmd/d2scenario setup-golden` "setup golden ok", `go run ./tools/knobdump` byte-identical before and after card 3.

## 7. The other areas: order, entry criteria, what each needs

An area is CLOSED when it has a `rules.tsv` line, an area file and a green allow list. Order by smallest edge count and highest payoff:

| Order | Area | Entry criterion | First work when it opens |
|---|---|---|---|
| 1 | bot/vault | none: the pilot | the six cards above |
| 2 | bot/plan (8,441 lines; compiles against 25 packages) | the vault pilot record says go | close it; its tables are edited by every build card, so the area file is mostly "which table for which change" |
| 3 | bot/nav (17,338 lines; `internal/nav` imports no bot package) | 2 done | close it; move `boss` to nav or allow-list the edge |
| 4 | bot/quests (18,228 lines) | a design card first: the run loop reaches into it through 2,032 references and 20 files of `internal/bot`; decide the surface the loop may use | close it with a long allow list and shrink |
| 5 | bot/town, bot/combat (38,131 and 36,929 lines) | the "bot kit" question answered (`resource`, `gear`, `merc`, `appetite`, `plandata`, `journal`, `ladder` as a shared leaf area), else their allow lists are mostly those edges | close them together: they import each other |
| 6 | bot/loop | last; it is the hub and wires everything | no closed rule; thin `cmd/d2bot` instead (section 5) |
| later | areas inside api (pages), core (engine bridge, saves, input), lab (runner, drills) | the lane exists as a session (lanes plan) and asks for it | the same four files per area |

Registration files (mechanism vi), each its own mechanical card with the hash and golden proof, in hot-file order: the knob lists that carry another area's knobs (`tuning_bot.go` 44 branches, `tuning_loot.go`), the page mounts of `internal/watch/funwire.go` (54; api lane), the backend wiring of `cmd/d2bot/d2dbackend.go` (56) and `ladder.go` (51).

Not worth doing: moving packages into area directories; nesting under `internal/`; a module per area; splitting `internal/bot`, `combat`, `town` or `nav` into sub-packages before `Runner`, `Fighter`, `Town` and `Navigator` are redesigned; an area per package (the 24 small packages the clustering leaves alone are fine inside a domain area).

## 8. How to know it helped

The pilot record (`docs/probes/area-pilot-vault-2026-12-14.md`, card areavault-pilot) holds the baseline. After ten vault cards went through the area (each briefed with the area file), the coordinator fills in:

| # | Measure | Go when |
|---|---|---|
| 1 | Files a vault card touches outside the slice (median; `areagraph.py history --since <start>`) | not above the baseline median |
| 2 | Branches fully inside the slice | above 20 % (the baseline) |
| 3 | New `allow.tsv` lines | 0, or each with an owner-readable reason; at least one line removed |
| 4 | Reds on main caused by a vault card | 0 |
| 5 | A vault worker's reads outside the area (from its report: "files I had to read outside the area") | a short list that the area file then names, or none |
| 6 | Job `area-tests`: ran on every vault merge, verdict agreed with the `test` job | no disagreement |
| 7 | Rule test false alarms (a failure that was not a real new edge) | 0 |

A measure that was not taken counts as no-go. If the answer is no-go the rollback is the revert of cards 2, 4 and 5; cards 1 and 3 are tools, a doc and a file move that stand on their own.

## 9. Decisions

Made here (cards areadec-01 to 05, Done, each with `result:` and `evidence:`):

1. An area is a manifest entry, an area file and a rule test, not a directory.
2. The bot lane has seven areas: loop, combat, nav, town, quests, plan, vault.
3. The pilot area is `bot/vault`.
4. An area name is a slice across lanes; the lane half still binds editing.
5. The big packages are not split into sub-packages now; file groups inside them are claimed by prefix.

For the owner (cards areadec-06 and 07, Proposed):

6. **Is the area import rule blocking from its first day, or a warning during the pilot?** Recommendation: blocking, for this one area.
7. **After the pilot: which area next, and do cards get an area label?** Recommendation: `bot/plan` next; no label family yet.

## 10. Risks and rollback

| Risk | Here |
|---|---|
| The rule test blocks a merge nobody expected | it runs in 0.13 s and names the edge and the ways out; 0 unlisted edges today; decision 06 can soften it |
| The area file goes stale | `TestClosedAreasHaveATrueAreaFile` fails when a path it names is gone or the file passes 60 lines |
| The area manifest and the lane manifest disagree | `TestManifestIsWellFormed` fails on a line that puts a path in another lane; it reads `tools/lanes/lanes.tsv` when card lanemanifest has landed, the draft until then. If lanemanifest copies the draft without the `tuning_vault.go` line the test fails in the queue's whole-repo run (not on main): add the line to `lanes.tsv` |
| `ci.yml` is also edited by card uici | the area job is one separate block above `release`; whichever lands second resolves a textual conflict |
| The knob move changes behaviour | proved not to: knob dump byte-identical, both config hashes and the setup goldens unchanged, and a test pins the order |
| Areas give a false sense of isolation | section 3.5 says it in numbers: four of five branches still leave their slice |
| Rollback | every card is one merge commit; reverting 2, 4, 5 removes the rules, the file and the job; nothing else imports `tools/areas` |

## 11. Not verified, and how to settle each

| Unverified | Settle with |
|---|---|
| That an area file is loaded by a session (nested `CLAUDE.md` imports, or the `CLAUDE.local.md` import of card lanelink extended to areas) | one session started in a worktree whose `CLAUDE.local.md` has the line `@lanes/bot/vault/CLAUDE.md`; `/memory` must list it |
| The job `area-tests` on GitHub (duration, that `continue-on-error` shows as intended) | its first run after card areavault-ci merges; box 4 of that card |
| Memory of the area tests on the 4 GB box | `python3 -I tools/areas/area.py test bot/vault` there; it prints the largest process |
| Whole-repo vet, test and race with this branch | the merge queue's gates; here only the packages touched were run, per package |
| Windows: `symref` reads Linux build tags only; the rule test reads every file | not needed for the rules; a Windows-only import edge is seen by the rule test |
| That fewer branches leave the slice once the area file is in use | the pilot record, section 8 |
| The "bot kit" estimate (43 edges to about half) | `areagraph.py map` after moving the leaf packages in a scratch manifest |
| The sub-package cut of the vault files in `internal/watch` (208 references to carry) | `areagraph.py cuts internal/watch` lists them; a spike card in the api lane |

## 12. Reproduce

```sh
python3 -I tools/areas/areagraph.py map                    # section 3.1
python3 -I tools/areas/areagraph.py cluster                # section 3.2 (--kernel 99, --kernel 8)
python3 -I tools/areas/areagraph.py cuts internal/bot internal/watch cmd/d2bot internal/combat   # section 5
python3 -I tools/areas/areagraph.py history                # section 2 (per area)
python3 -I tools/areas/areagraph.py slices                 # section 3.5
python3 -I tools/areas/areagraph.py hotfiles --slice vault # section 3.5, the shared files
python3 -I tools/areas/areagraph.py movecost bot/vault bot/quests bot/combat   # section 4, mechanism ii
python3 -I tools/areas/areagraph.py scope bot/vault        # section 6.4
python3 -I tools/areas/areagraph.py roots                  # section 5, the mains
python3 -I tools/areas/area.py slice vault                 # section 3.4
python3 -I tools/areas/area.py test bot/vault              # the area's gates
go test ./tools/areas                                      # the manifest, the rules, the area file, the CI job
```

`areagraph.py` needs `go` and `git`; the symbol references take about 7 s to compute and are cached per tree, the merged-branch list about 15 s and is cached per `origin/main`.
