# Night rerun of two game.exe oracles (imbue, Council), 2026-12-11

> status: plan, 2026-12-11 (card oraclenight). Docs only: nothing was started, no oracle was run, nothing was pushed or posted when this was written. Tags: V read (read in a file or log of this repo or the fork), U (not run, an estimate or a guess). Hosts are roles ("the worker host" holds the emulator image and the fork checkout; "the builder" is the builder container on the NAS).

`WORKER` and `BUILDER` stand for the labrun aliases of the worker host and the builder (docs/process/lab-routing-2026-12-05.md); `PRIVATE` is the private fork remote (`git remote -v` in the fork checkout). Two reruns, in this order, in the night window only (00:00 to 08:30 EST), one job at a time:

1. Charsi's imbue oracle (fork branch `didle/imbue-pr2`, commits `18f539fa5` oracle and `62f46e63c` fix). Closes the residual risk R1 of [imbue-verification-2026-12-11](../probes/imbue-verification-2026-12-11.md): the verifier compared against the committed game lines, not a fresh game.exe run.
2. The Council oracle follow-up CodeRabbit asked for on PR #1051 (head `didle/council-rounds-pr5`, public fork remote `ghfork`): registry rows plus `e.view` in `tools/emu/council_rounds.py`, with the 211 expect rows byte-identical.

The emulator is upstream's Python and unicorn `tools/emu` (docs/emu-image.md): game.exe's own functions run natively inside a process. There is no Wine and no game window, and no live game is needed for either rerun.

## 0. Gate before every job (V read of the standing rules)

```
labrun hosts                                          # worker host: load < 8, else stop and wait
labrun WORKER -- pgrep -af 'steamapps|Pixels'          # must print nothing (no owner game); if it prints, stop
date                                                  # inside 00:00 to 08:30 EST
```

- One job at a time: never start the next step until the previous has exited and its output is read.
- Every process through `tools/agentrun.sh oraclenight --ttl SECS -- nice -n 19 ionice -c3 CMD...`. Never `pkill`; reap with `tools/agentreap.sh oraclenight` and `tools/agentreap.sh --list` at the end.
- If the owner starts a game or the load passes 8 during a run: let the registered job finish only if it is under a minute, else `tools/agentreap.sh oraclenight`, and rerun the step later. A killed run is void.

## 1. Where each step runs

| Step | Needs | Runs on | Estimate (all U, not measured) |
|---|---|---|---|
| Disassembly or table lookups, `cmp`, `diff`, git worktrees, `structs.tsv` edits, `test_structs` | nothing heavy | the head box or the worker host, light | seconds |
| Emulator: `imbue_oracle.py game / diff / elig`, `council_rounds.py` | the image (`$D2_EMU_DIR`, the user's game files, `game.exe`), the fork checkout's `tools/emu` | the worker host only, native, `nice -n 19 ionice -c3` | game side of 300 jobs: minutes; 1050: tens of minutes; elig 11,862 cases: tens of minutes; Council 211 rows: minutes |
| `drop-dump` build of the parent and of the tip (d2d side) | a C++ toolchain | the builder (`labrun BUILDER --`, main lane, one job; the verifier's four builds took 805 s, so about 3 to 10 min each) | 3 to 10 min each |
| `drop-dump imbue` / `imbuable` runs (d2d side) | the MPQ stack, which only the worker host has | the worker host, light | about 1 s per 300 jobs (verifier, V read) |
| `labrun BUILDER --light` | short probes only | `git status`, `git ls-remote`, `ls` checks on the builder | seconds |

The builder has no game data, so it builds but never runs the oracle. An existing build at `~/d2d-lab/fork/wt-imbue/build/tools/drop-dump/drop-dump` may be at either commit: read `git -C ~/d2d-lab/fork/wt-imbue log -1` before trusting it, and prefer two fresh worktrees named for their commit.

## 2. Imbue rerun

### 2.1 What is compared with what

- Game side: `imbue_oracle.py game FIRST-LAST class` writes one line per job, from game.exe's `FUN_00579d60` (C->S 0x38, Charsi). It does not read the d2d tree, so it is run once.
- Committed expect: `tools/emu/pn5_imbue.expect` on main (300 lines, game.exe's lines for jobs 1 to 300 of the class bases; V read: first line `9e3779b1 ywn c8 e0: ...`). The fork branch carries no expect file. Jobs 1 to 300 are the prefix of jobs 1 to 1050, so the 1050-job output is checked by `head -300`.
- d2d side: `imbue_oracle.py diff FIRST-LAST class` runs `drop-dump imbue` from `$D2_BUILD` and compares line by line. Expected (V read, probes and trace): parent 240 of 300 differ (52 outside the item_singleskill mods), tip 0; at 1050 jobs the parent differs in 816 (653 only in the item_singleskill mods), the tip 0.
- The old text says `diff 1-960 mixed`. The script only knows `class` or a comma list of base codes as its third argument, so `mixed` would be read as one unknown base. The mixed run is `diff 1-960` with no third argument (16 default bases x 60). Fix the draft's "How to re-check" before posting (V read of `imbue_oracle.py` `main`); the draft at af8e05246 no longer calls `mixed`.

### 2.2 Setup (worker host, light)

```
. ~/d2d-lab/emu/env.sh                                       # D2_MPQ_DIR, D2_PATCH_INSTALLER, PY, GAMEEXE
FORK=~/d2d-lab/fork/src
git -C $FORK worktree add ~/d2d-lab/fork/wt-imbue-tip    62f46e63c
git -C $FORK worktree add ~/d2d-lab/fork/wt-imbue-parent 18f539fa5
```

Build `drop-dump` in each (the builder, one job at a time; the worktree must be visible to the builder, else build on the worker host at `nice -n 19 ionice -c3 ninja -j2` in the night window and nothing else running):

```
labrun BUILDER -- sh -c 'cmake -S ~/d2d-lab/fork/wt-imbue-tip -B ~/d2d-lab/fork/wt-imbue-tip/build -G Ninja -DCMAKE_BUILD_TYPE=Release && nice -n 19 ninja -C ~/d2d-lab/fork/wt-imbue-tip/build drop-dump'
```

(the same for the parent). U: whether the builder sees `~/d2d-lab`; the verifier built from `git archive` into the builder, which is the safe route: `git -C $FORK archive 62f46e63c | labrun BUILDER -- tar -x -C /scratch/imbue-tip`, build there, and copy the `drop-dump` binary back to `wt-imbue-tip/build/tools/drop-dump/`. Check the binary: `drop-dump` must accept the `imbue` and `imbuable` modes (`echo | drop-dump imbue` prints nothing and exits 0, V read of the mode list in the commit).

### 2.3 Order, commands, checks

Every command runs from `$FORK/tools/emu` of the tree under test, with `D2_BUILD` pointing at that tree's build, through `agentrun`:

```
EMU_RUN() { tools/agentrun.sh oraclenight --ttl "$1" -- env D2_BUILD=$2/build PYTHONPATH=$2/tools/emu \
  nice -n 19 ionice -c3 $PY $2/tools/emu/imbue_oracle.py "${@:3}"; }
```

(`D2_MPQ_DIR` and `D2_PATCH_INSTALLER` come from `env.sh`; run from the tip tree's `tools/emu`, `cd` into it, because `drops.py` is imported from there.)

| # | Step | Command (tip tree unless stated) | Pass |
|---|---|---|---|
| 1 | Game lines 1 to 300 | `imbue_oracle.py game 1-300 class > g300.txt` | `cmp g300.txt <repo>/tools/emu/pn5_imbue.expect` prints nothing (byte for byte). Failure: stop; the emulator image or game.exe changed; check `emu_setup.sh verify` first |
| 2 | Parent diff 1 to 300 | parent tree: `imbue_oracle.py diff 1-300 class` | last line `300 jobs, 240 mismatches (188 differ only in item_singleskill mods)`; 240 minus 188 is the 52 outside stat 107 (U on the 188: derived from 240 and 52, not printed in any log read) |
| 3 | Tip diff 1 to 300 | tip tree: same | `300 jobs, 0 mismatches` |
| 4 | Eligibility | tip tree: `imbue_oracle.py elig x` | `11862 cases, 0 differ` |
| 5 | Game lines 1 to 1050 | `imbue_oracle.py game 1-1050 class > g1050.txt` | `head -300 g1050.txt \| cmp - <repo>/tools/emu/pn5_imbue.expect` clean; keep `g1050.txt` |
| 6 | Parent diff 1 to 1050 | parent tree | `1050 jobs, 816 mismatches (653 differ only in item_singleskill mods)` |
| 7 | Tip diff 1 to 1050 | tip tree | `1050 jobs, 0 mismatches` |
| 8 | Mixed bases | tip tree: `imbue_oracle.py diff 1-960` (no third argument) | `960 jobs, 0 mismatches` (the parent also gives 0: the mixed bases have no class skills; run it on the parent only if the time is there) |

Steps 5 to 8 repeat the game side of steps 1 to 3 over a longer range: for time, run step 6 and 7 as `diff` (each includes a fresh game side), and skip a separate step 5 unless a game-lines file is wanted for the repo. The number of emulator passes is then: 1 (step 1), 2 and 3 (diff reruns the game side), 4, 6, 7, 8. Do not run two in parallel.

Detect failure:
- exit code non-zero, a Python traceback, `imbue_oracle: ...` or `refused-xxx` lines (a status that is neither 6 nor 7 names the return address of the refusing test, V read of `run`);
- fewer lines than jobs; a mismatch count that differs from the table above by even one is a failure, not noise;
- `data tables failed to load`: the MPQ path is wrong (`echo $D2_MPQ_DIR`);
- a job over its `--ttl` is killed by agentrun: report it as not finished, never as passed;
- the parent giving 0 means the wrong tree or build was used (check `git -C <tree> log -1` and the binary's mtime).

Record each result line, the commit of both trees, `sha256sum $GAMEEXE` against docs/emu-image.md, the date and the load at the start, in a new probe doc `docs/probes/imbue-rerun-<date>.md` (the follow-up card; this card writes none).

### 2.4 After a clean imbue rerun: posting checklist (nothing is posted by an agent)

1. Count the open PRs first: `gh pr list --repo psi29a/d2decomped --author shatteredeagle --state open`. The limit is at most 5 open PRs on psi29a/d2decomped other than #855 (the lockstep PR, not counted; docs/upstream/pr-queue.md). On 2026-12-11 the others open were #1049 and #1051 (2, V run read-only), so the imbue PR can be posted when ready. One open PR per file (upstream AGENTS.md): the imbue touches `rules.cpp`, `item_gen.hpp`, `tests/test_drops.cpp`, `drop-dump.cpp`: check no open PR of ours edits them.
2. Rebase the two commits onto current upstream main (the verifier found it clean at `fb5e7f041`; U now) and rerun `tests/test_drops` there. Verifier change list items 1 to 5 apply first: the wand test moves into the fix commit, `pr_guard.py` passes (the oracle uses `drops.run_ours`, no `subprocess`, no `PN5_DROPDUMP`), the unit test pins the exact top count and a low-level case, the classic branch gets no add, commit bodies at most three lines with an area prefix.
3. Title and body: the draft's section A of docs/upstream/drafts/imbue-staff-mods.md, rebuilt on `.github/pull_request_template.md`: heading "Evidence from game.exe 1.14d", the "How to re-check" with the corrected commands of 2.1, Limits including "expansion game only", the Checklist with what was and was not run, labels `port`, `oracle`, `test` named but not applied, closing line `Agent: Claude Code`. The body claims only the 300 shipped game lines (section A of the draft on `agent/imbuetext2` af8e05246: 240 differ on the parent, 0 at the tip, six mutants fail `test_drops`). The 1050, 960, 11,862 eligibility, igo and drops runs are done locally, not shipped, and no number from them goes in the body. No internal tags (V run, card names), no private hosts, no home paths.
4. Push only to `ghfork` (a branch such as `didle/imbue-pr2`, normal push, never `--force`), and to the private fork remote the same day (AGENTS.md). Open the PR only on the owner's go; the PR is opened from the `ghfork` branch to upstream.
5. After the PR exists, wait 10 minutes, then read CodeRabbit's review (`gh pr view N --repo psi29a/d2decomped --json reviews,comments`). Answer CodeRabbit inline only (`gh api` on the review comment's thread); fix what is valid as a new commit on the same branch (no force-push); never reply to the maintainer or any human: put anything addressed to them in the owner's report instead.

## 3. Council oracle follow-up (PR #1051)

### 3.1 The ask (V read of the PR thread, 2026-12-11)

CodeRabbit's nitpick: `tools/emu/council_rounds.py` writes bare offsets where `e.view` is available (`unit.mode` is registered; line 122 repeats it). Our reply on the thread promised a follow-up once the oracle can be re-run: add registry rows with evidence for the unregistered fields, switch the harness to `e.view`, and show the 211 rows byte-identical.

Registry: `docs/research/re/structs.tsv` (columns `struct offset type name what evidence`; `emu.py` has `view(kind, addr)`, V read; `structs.py` errors on a field not in the table, so every field used needs a row). Registered today: `unit` `type`, `class`, `id`, `mode` (0x10), `data` (0x14), `path`, `inventory` (0x60), `unit_list`, `room_next` (0xe8), `game` `frame` (0xa8), `difficulty`; `item_data` `flags` (0x18) and others, `player_data` only `pet_lists` (0x44).

### 3.2 Rows to add (one per bare offset of the harness, V read of its lines)

| Struct | Offset | Harness use | Name proposed | What (U until the reader is read) |
|---|---|---|---|---|
| `player_data` | 0x10 + 4 x difficulty | line 153: a flags handle per difficulty, the quest bit tests read it | `quest_flags` (3 x u32 at 0x10, 0x14, 0x18; one row each or a note) | the per-difficulty quest flag block handle passed to `FUN_0065c310` / `FUN_0065c360` |
| `player_data` | 0x4c | line 150: callbacks read it, zero means may act | `act_block` (name after reading) | read by `LAB_005bb7b0`: zero lets the player take part |
| `inventory` (new struct) | 0x00 | line 196: header `0x1020304` | `magic` | header test in `FUN_00558110` |
| `inventory` | 0x0c | line 190: head of the item list | `first_item` | list head the carry test walks |
| `inventory` | 0x20 | line 201: the cursor item | `cursor_item` | the item in hand (the carry test counts it) |
| `item_data` | 0x64 | line 188: next item in the list | `next_item` | link of the inventory item list |
| `quest_record` (new) | 0x00 kind, 0x09 open, 0x0a (a), 0x0d flail done, 0x0e cube done, 0x18 data, 0xf4 next | lines 232 to 262 | `kind`, `open`, `act_flag` (name after reading), `flail_done`, `cube_done`, `data`, `next` | the Blackened Temple record the factory `FUN_00545d80` builds |
| `game` | 0x10f4 | line 107: the quest list (head pointer to a list whose first word is the record chain) | `quest_list` | `FUN_00543640` reads it |
| `game` | 0x1120 | line 138, 171: the first player | `first_player` | the player walk `FUN_005537d0` starts there |
| `unit` | 0xe4 | line 167 to 169: next player in the game's player list | `player_next` | the walk's link (0xe8 is `room_next`, a different list: do not mix) |
| `unit` | 0xb8 | line 256: the 4-letter code read back from the item the drop was asked for | only if it is a field of the unit, else leave as a harness read | U |

Every `what` and `evidence` cell: the address of the reading code (`FUN_xxxxxx` and the instruction, `docs/research/re/*.md:line` for a doc that already says it). Read each reader in the disassembly first (capstone over `$GAMEEXE`, or the listing under `docs/research/re/`), and only then write the row: a row whose reader was not read stays tagged U in its `what` and is named in the PR comment. If a name above is only a guess from the harness, rename it from the reader. The table's header comment says rows carry evidence, so a guess is not allowed in as a fact.

### 3.3 Edit and check (worker host for the run, any box for the edit)

```
cd ~/d2d-lab/fork/src && git worktree add ~/d2d-lab/fork/wt-council-follow didle/council-rounds-pr5   # a worktree of the PR branch
cd ~/d2d-lab/fork/wt-council-follow
# 1. add the rows to docs/research/re/structs.tsv (tab separated); 2. convert council_rounds.py to e.view(...)
python3 -m unittest tools/emu/test_structs.py            # (from tools/emu) no unicorn needed: rows well formed, no overlaps of fields it checks
python3 tools/pr_guard.py                                 # 0 FAIL
. ~/d2d-lab/emu/env.sh; cd tools/emu
tools/agentrun.sh oraclenight --ttl 1800 -- nice -n 19 ionice -c3 $PY council_rounds.py --exe $GAMEEXE --expect > /tmp/council_rounds.new   # use a scratch path of your own
cmp /tmp/council_rounds.new council_rounds.expect         # must print nothing: byte for byte, 211 rows
wc -l council_rounds.expect                                # 211
```

The expect file itself must not change (`git status` shows only `structs.tsv` and `council_rounds.py`). If `cmp` differs, a conversion changed a width (`view` writes 4 bytes for `u32`, 1 for `u8`; a bare `e.w32` on a byte field was writing 4): fix the row's type, never regenerate the expect. A single row off means the follow-up is not done and nothing is pushed.

Then, on the same PR branch, a normal new commit: subject `emu: council_rounds uses struct views for the fields it sets`, body at most three lines (what rows were added, that the 211 rows are byte-identical), trailer `Agent: Claude Code`, authored under the owner's noreply identity like the branch's earlier commits (V read of `git log`). Push:

```
git push ghfork didle/council-rounds-pr5          # never --force; a rejected push means someone else moved the branch: stop and report
git push PRIVATE didle/council-rounds-pr5         # the private fork remote, same day (AGENTS.md)
```

Then wait 10 minutes, read the CodeRabbit review, and reply inline only to CodeRabbit's thread (one line: rows added, 211 rows byte-identical, the command). Never reply to the maintainer. The earlier follow-up promise on the thread is then kept; say nothing else.

## 4. Order of the night

1. Gate (section 0). Step 1 of section 2.3 first: it costs minutes and decides whether the image is healthy; stop everything on a mismatch.
2. Builds of the two `drop-dump` binaries on the builder (one at a time), while the worker host is idle.
3. Imbue steps 2 to 4, then 6 to 8. Gate again before each (load, owner game).
4. Council (section 3.3): after the imbue runs, because both use the one emulator process budget; again one job.
5. `tools/agentreap.sh oraclenight`, `tools/agentreap.sh --list` empty, then write the probe doc with the numbers and commit.

If the window closes early: stop at a step boundary and record which steps finished. Imbue steps 1 to 4 alone close R1 for 300 jobs; the 1050 and 960 rows can be run the next night.

## 5. Not done in this card

No oracle, build or push ran. U above: the timings, the builder's view of `~/d2d-lab`, the `188 differ only in item_singleskill` figure, every `what` of a proposed row, and that the rebase is still clean. The imbue draft's `diff 1-960 mixed` was wrong as written (2.1); af8e05246 removes it.
