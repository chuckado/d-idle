# Merge-queue review: Windows gate and FIXRED lane (ops branch `redfix-ops`), 2026-12-13

Independent read of `git diff master...redfix-ops` in the private ops repo (tip `c5e7eead0`; three commits: `617f51025` owner token
`mergeq fix-forward`, `764f476aa` FIXRED lane and `tools/wingate.py`, `c5e7eead0` tests and `docs/mergefast.md`). Read-only: the branch,
the primary ops checkout and the live queue state were not changed. File and line numbers are those of the branch tip.

## Verdict: MERGE AFTER FIXES

The Windows gate is safe to merge as it is (it fails closed on its own errors and costs little), but it would not have caught either
incident that motivated it. The FIXRED lane has one Blocker and three High findings. All four are small changes in `tools/mergeq.py`.
The lane should not go live before B1, H1 and H2 are fixed and the owner has decided H3.

| # | Rank | Finding | Evidence |
|---|------|---------|----------|
| B1 | Blocker | After a FIXRED (or token) merge is pushed, the red hold is gone for every other entry when the red was only on the tip of main | probe P9 |
| H1 | High | No limit per red: a second FIXRED entry merges before the verdict of the first | probes P1, P1b |
| H2 | High | The scope check (`fixred_scope`) can never find a stray file; only its conflict check does anything | reading, probe P2 |
| H3 | High | Any session can add `--fix-red` for any branch; nothing says the branch is a fix or keeps it away from CI and gate files | probes P2, P6 |
| M1 | Medium | The marker never expires and is not bound to the red it was added for | probe P3 |
| M2 | Medium | A FIXRED entry beats the owner's token; a FIXRED entry held by the scope check starves the token and later FIXRED entries | probes P4, P5 |
| M3 | Medium | A nightly race red counts as "main is red"; any FIXRED merge with a green CI then lifts the nightly hold | probe P7 |
| M4 | Medium | The Windows gate compiles and vets only; both incidents were test failures at run time | reading |
| M5 | Medium | Windows gate fail-open edges: skipped without a line when the workflow file is missing, silent fallback to the default package list, env switches without a log line | reading, one parse check |
| M6 | Medium | Windows gate cost is not what the doc says: its import closure is 121 of 283 package directories, it runs three times per entry, and it ignores `MERGE_LOCAL_BUILD_P` | `go list`, reading |
| L1 | Low | The new tests send real phone pushes on a host that has the notify config | reading |
| L2 | Low | Docs inaccuracies in `docs/mergefast.md` (list below) | reading |
| L3 | Low | Small things: stale `FIXRED held` reason, log line every poll for an unusable token, orphaned `go` children on a preflight timeout | reading |

## How it was reviewed

* Full read of the diff and of the surrounding code it depends on (`ci_state`, `red_hold`, `nowait_decision`, `cmd_run`, `preflight`,
  `run_merge`, `judge`, `cmd_retry`, the preflight and gate steps of `tools/merge.sh`, `tools/merge_classify.py`).
* The branch's tests, unchanged, in its worktree:
  `python3 -I tools/tests/test_wingate.py`: Ran 10 tests, OK (0.5 s).
  `python3 -I tools/tests/test_mergeq.py`: Ran 59 tests, OK (60 s).
* Probes P1 to P10: throwaway test classes in a scratch directory that subclass the branch's own `FixRed` fixture (fake `merge.sh`, fake
  `gh`, temporary queue home, phone push switched off). They are not committed anywhere; each is described so it can be rebuilt. A
  finding marked "probe" was observed with the fakes; "reading" means it follows from the code and was not executed.
* The real workflow file of this repo (`.github/workflows/ci.yml` at `origin/main`) for the package parser, and
  `GOOS=windows go list -deps -test` on this repo for the size of the gate's import closure.
* NOT done: the gate's real compile time was not measured. The worker host was over its load budget during the review, so the cold
  `GOOS=windows` compile was not started. The "about 8 s" in the doc is UNVERIFIED by this review.
* Live settings were read (not changed) to see which code paths production uses: code batching is on (`MERGEQ_BATCH_CODE=1`),
  `MERGEQ_NOWAIT_MAX=6`, code no-wait is on by default, and the worker log shows entries ending as `merged: ci pending`.

## Findings

### B1 (Blocker): after the FIXRED merge is pushed, everything else flows before the fix has a verdict

`tools/mergeq.py:1756-1758` sets `ci = "green"` for the FIXRED (or token) entry, `:1797` runs it with `nowait=nowait_it`, and
`:1814-1816` adds its head to `pushed_heads`. On the next loop the tip of main is the FIXRED head with a pending run. `red_hold()`
(`:1390`) only knows reds that are recorded on a merged queue item, an auto-Done head of this worker process, or the nightly file. A
red that exists only as "the run of the tip is red" is not recorded anywhere, so once the tip moves the hold is gone: `ci` is
`pending`, the head is ours, `nowait_decision()` (`:1442`) answers `pending_ok`, and normal entries start.

Scenario (this is the date-based case of 2026-12-11 and 12-13): a dark-launch date check turns the tip red although the item that
pushed that tip was recorded green. A FIXRED entry merges. Before its CI finishes, up to `MERGEQ_NOWAIT_MAX` (6 in production) further
entries, in code batches, merge on top. If the fix did not fix it, main is red with a pile of unrelated merges on it, which is the
state the hold exists to prevent.

Probe P9 (fake `gh`: old head stays red, the FIXRED entry uses the `push` script line so its new head is pending; two normal code
entries queued behind it):

    P9 calls: ['agent/fixred', 'agent/code1', 'agent/code2'] | tip ci: pending
    FIXRED #1 agent/fixred merges while main is red (...): alone, first, every gate still runs
    merging #1 agent/fixred (attempt 1)
    merging #2 agent/code1 (attempt 1)
    merging #3 agent/code2 (attempt 1)

With `MERGEQ_NOWAIT_CODE=0` (probe P10) only the FIXRED entry merges, which confirms the path. This is a regression against the manual
procedure: when the owner ran `merge.sh` by hand the pushed head was not one of the worker's `pushed_heads`, so the queue waited for
its verdict. The owner-token path of `617f51025` has the same defect. `docs/mergefast.md` says "After it merges the normal hold stays
until a green head contains the red head"; that is true only for reds recorded on a queue item.

Fix: when `ff` is true, (1) record the reds it was waved over on the item (for example `over_red: [shas]`) and make `red_hold()` keep
returning them until `_fixed_by()` finds a green head that contains the item's pushed head; (2) run the entry with `nowait=False` and
do not add its head to `pushed_heads`; (3) in `nowait_decision()` never answer `pending_ok` for a head that was pushed over a red.
Test: P9 as a regression test (expect only `agent/fixred`), and the same with the token.

### H1 (High): several FIXRED entries merge in one red, the second before the verdict of the first

`:1739-1742` picks the first eligible `fix_red` entry on every loop while a red is held, and `fixred_take()` (`:1370`) only asks "is
main red now". Nothing counts FIXRED merges per red and nothing waits for the previous one.

Probe P1: two entries added with `--fix-red` during one red, both merged (`calls: ['agent/fixred', 'agent/second']`). Probe P1b: the
first pushes a head whose run is pending, the second merges anyway. "Runs alone and first" is true per merge, but the lane as a whole
lets any number of flagged entries onto a red main one after the other.

Fix: one FIXRED merge in flight. `fixred_take()` returns False (reason `waiting: FIXRED: verdict of #N pending`) while a merged
`over_red` item has no final CI result, and requires the run of the tip itself to be finally red, not pending. A second FIXRED over
the same red heads needs the owner token.

### H2 (High): the scope check cannot fail on a stray file

`fixred_scope()` (`:1354-1367`) compares the files that differ between `origin/main` and the `git merge-tree` result with the files of
`git diff origin/main...branch`. In a clean three-way merge the result differs from main only where the branch differs from the merge
base, so the first set is always a subset of the second and `extra` is always empty. The only live part is the exit code of
`merge-tree` (a conflict). The branch's own test for this rule (`tools/tests/test_mergeq.py:1063`) builds a conflict, not a stray file,
and its comment says so.

Probe P2: a branch with 40 unrelated Go files, a changed `.github/workflows/ci.yml` and a changed `tools/ci/check.sh` passes the scope
check and merges over the red.

So the doc sentence "the merge result may change no file outside the branch's own files" promises a limit that does not exist. On the
question about renames and generated-file paths: there is nothing to bypass. With default rename detection both diffs agreed in the
one rename case tried (branch renames a file that main rewrote); an asymmetric rename could at worst cause a false hold, not a bypass
(not reproduced). Pass `--no-renames` to both diffs if the check is kept.

Fix: keep the conflict check under an honest name and add a real limit, see H3.

### H3 (High, owner decision): who may use the lane and for what

Before this branch a red main needed the owner's own hand (`merge.sh` in the owner's terminal). `mergeq add --fix-red` needs nothing:
no terminal check, no card key, no token. Probe P6: it is accepted from a process with the agent session variables set and no
terminal. Nothing checks that the branch is a fix. The lane is loud (log and phone push), every gate still runs, and the worker
re-checks "red now" when it picks the entry, so it is not a silent bypass. But the push is a notice after the fact, not an approval,
and its text ("owner-approved fix-forward lane", `:449`) reads as if the owner had approved this entry.

The cheapest way to turn a red main green is to weaken what is red: remove the Windows job or a package from its `go test` line,
delete or skip the failing test, relax `tools/ci/check.sh` or the dark-launch check. A FIXRED branch may do all of that (P2), and the
gate itself reads its package list from the branch's own workflow file, so a narrowed list narrows gate and CI together. The chain
"an agent merge turns main red, an agent writes a fix that relaxes the check, an agent adds it with `--fix-red`" then has no human in
it. The 2026-12-11 fix was exactly a relaxed check, and the owner approved that one by popup.

Should `--fix-red` need the owner token of `617f51025`? Not for every entry: that would bring back the deadlock the owner asked to
remove. Recommended split:

* FIXRED without the token only when all of these hold: a card the branch changes carries `fixes: main-red` (the test already exists
  in `cmd_fix_forward`, `:1331-1337`; reuse it), the entry is bound to the red heads seen at add (M1), one per red (H1), the verdict is
  awaited (B1), and the branch touches no protected path and deletes no `*_test.go`. Protected: `.github/`, `tools/ci/`,
  `tools/darklaunch/`, `tools/contracts/check.py`, `tools/backlog/check.py`, `cmd/leakcheck/`.
* Everything else is held with `waiting: FIXRED needs the owner: mergeq fix-forward <branch>`, and the token lets it through.
* The doc of the token says "add it to the agents' deny list" for `mergeq.sh fix-forward`; that rule is not part of the branch and
  should also cover writing `$MERGEQ_HOME/fix-forward.json` directly (the token is a plain file any process can write).
* UNVERIFIED: whether the auto-mode classifier lets an agent run `mergeq add --fix-red` at all. If it denies it, the denial is final
  (no rewording, no retry) and the owner runs the one line.

### M1 (Medium): the marker never expires and is not bound to a red

`fix_red` is stored on the item (`:439`) and survives `mergeq retry` (`cmd_retry`, `:556`, does not clear it) and the requeue after a
worker crash. The token records `red_heads` and refuses a red the owner did not see (`:1307-1310`); the marker has no such rule.

Probe P3: a FIXRED entry fails its gate, main goes green and later red again for another reason, `mergeq retry 1`: the entry merges
over the new red.

Fix: store `fix_red_heads` (the reds at add) and `fix_red_until` (for example 2 hours) on the item; `fixred_take()` refuses a red that
is not in the set and an expired marker (`waiting: FIXRED expired, add again`); `cmd_retry` clears the marker.

### M2 (Medium): the owner token loses against a FIXRED entry, and a held FIXRED entry starves others

`fixfwd_pick()` (`:1709`) chooses the token's item, then `:1739-1742` replaces it with the first FIXRED entry. Probe P4: token for
`agent/a`, FIXRED on another branch: the FIXRED branch merges first and the token stays unused (after that merge the red heads may
differ from the ones in the token, so it may never be usable). Probe P5: a FIXRED entry that conflicts with main is picked on every
loop and held; a second FIXRED entry and the token's item never get a turn (`calls: []`, token still there).

Fix: at `:1739` keep `it` when a live token names it, and walk the FIXRED candidates until one passes `fixred_scope()` instead of
taking only the first.

### M3 (Medium): the nightly race red counts as "main is red"

`main_is_red()` (`:399`) and `fixred_take()` use `red_hold()`, which includes the nightly record (`:1417-1424`). Probe P7: CI green, a
nightly red recorded: `add --fix-red` is accepted and the entry merges. `red_hold()` then removes the nightly record as soon as a later
green CI head contains its sha, and CI does not run the nightly race. So any entry flagged FIXRED lifts the nightly hold, which the
log line promises to keep "until a green night or `mergeq nightly-clear`". The doc's definition of red does not mention the nightly.
Fix: leave the nightly red out of the FIXRED lane (token or `nightly-clear` only), or say in the doc that it is meant.

Related: the reds of auto-Done heads live in the worker's memory only. `mergeq add` runs in another process, so for such a red it
answers "main is not red" while the worker holds. Then the lane cannot be used and the token is the way.

### M4 (Medium): the Windows gate would not have caught the incidents

`tools/wingate.py:143` runs `go vet` and `go test -c` for `GOOS=windows`. The 2026-12-11 failures were tests that failed when run
on Windows (no symlink privilege, backslash paths). They compile and vet cleanly. The only part aimed at that class is the WARN for
Unix file modes (`:98-117`), and a WARN never fails. The doc is honest about this ("cannot be executed here, so the gate is compile +
vet"), but the owner should not read "Windows pre-merge gate" as "this red cannot happen again". The existing `crossbuild` CI job
already compiles for other systems after the merge; the new value is the test files and the earlier time.

Options for a real gate, both UNVERIFIED: (a) `ci.yml` already has `workflow_dispatch:`; the queue could push the merged candidate to
a staging ref and run the workflow there before it pushes main, for entries that touch the two packages or their tests (several
minutes per such entry; the worker pushes, agents still do not); (b) run the compiled `.test.exe` under Wine on the gate host, which
would catch path-separator and file-mode assumptions but not privilege differences. Cheap now: extend the WARN to added `os.Symlink`,
`os.Link`, `os.Chmod` and string compares with `/`-joined paths in the tests of those packages.

### M5 (Medium): fail-open edges of the Windows gate

Fails closed (good): `go` missing or failing, `go list` error (`:74`, every package counts as touched), an unreadable diff (`:65`), a
timeout (exit 124), an exception in the script (exit 1), and `run_gate ... || gate_fail` in `tools/merge.sh:706`. A build error in the
gate itself stops the merge.

Fails open:

* `tools/merge.sh:435` and `:706` and the `mergeq add` check (`tools/mergeq.py:270`) run the gate only when
  `.github/workflows/ci.yml` exists in the tree, and print nothing otherwise. A branch that renames the file to `ci.yaml` keeps the
  Windows job and loses the gate. `windows_pkgs()` already handles a missing file with the default list, so drop the three guards.
* `windows_pkgs()` (`:40-55`) falls back to `DEFAULT_PKGS` without a word when it cannot find the job. Checked: a comment after the
  key (`  test-windows: # note`) is enough, and so is another indentation or job name. If the job has gained a third package by then,
  the gate silently checks the old two. Only the line that contains `go test` is read, so packages on a continuation line are lost.
  Fix: print `WARN wingate: using the default package list (<reason>)`, and fail when the file has a `windows-` runner but no package
  list could be read.
* A `./...` in the job's line is passed on as it is: a whole-repo `GOOS=windows` vet and test build on the worker host. Refuse
  patterns with `...`, or cap the list.
* `MERGE_WINGATE=0`, `WINGATE_PKGS` and `WINGATE_GO` (the test hook: `WINGATE_GO=true` makes the gate skip every branch) are read from
  the worker's environment and env file with no log line. This matches the other `MERGE_*` switches, but print one line at worker
  start and in `mergeq status` when the gate is off or overridden. `MERGE_WINGATE=0` does not switch off the `mergeq add` check.
* The gate step at `tools/merge.sh:706` is inside the "code" block, so a workflow-only change (class `other`) is covered only by the
  preflight. That holds today because such an entry is never batched.

Editing `ci.yml` in the branch changes the list the gate uses. That is correct (CI on main will use the same file) and it is the
reason the file belongs on the protected list of H3.

### M6 (Medium): cost and placement of the Windows gate

* `GOOS=windows go list -deps -test ./internal/didleupdate ./cmd/didlebundle` on this repo gives 121 of 283 package directories
  (`cmd/didlebundle` imports most of the bot). So "skipped in well under a second" applies to few Go branches; most code entries run
  the compile. `go list` itself took 0.1 s; memory of `go list` is not a concern.
* It runs three times per entry (`mergeq add`, `merge.sh --preflight`, the gate step), the first two possibly at the same moment. The
  merge-time preflight has a 300 s phase budget (`tools/mergeq.py:128`); a cold `GOOS=windows` compile of that closure after a change
  low in the import graph was NOT measured. If it does not fit, the item fails with `phase preflight exceeded its budget`, which is not
  transient. Measure it cold once; if it is close, keep the gate in the gate step and at `mergeq add` and take it out of the
  merge-time preflight.
* It compiles on the machine the worker runs on, not on the gate host that runs the other Go gates, and it does not use
  `MERGE_LOCAL_BUILD_P` (the local `go build` does, `tools/merge.sh:723`). Add `-p "${MERGE_LOCAL_BUILD_P:-4}"`. The doc's "on the
  4 GB box" does not describe where the worker runs today.

### L1 (Low): the new tests are not hermetic

`cmd_add` and `fixred_take()` call `_push()` (`:449`, `:1386`, also `:1313`), which posts to the phone webhook when the notify config
exists. The fixture's environment (`tools/tests/test_mergeq.py:126`) does not set `MERGEQ_WATCHDOG_NOTIFY=0`, so `FixRed` and
`FixForward` send real "FIXRED merge over red main" pushes on such a host. During this review the config file was absent on the
machine used, so nothing was sent. Fix: set the variable in `MQ_.setUp`.

### L2 (Low): docs accuracy (`docs/mergefast.md`)

* "It still goes through every normal gate (..., CI wait)": with code no-wait on, `merge.sh` gets `MERGE_CI_POLLS=0`
  (`merge_env`, `:895`) and does not wait (B1).
* "the merge result may change no file outside the branch's own files": cannot fail (H2).
* "After it merges the normal hold stays until a green head contains the red head": not for a red that is only on the tip (B1).
* "Refused unless main is red now (its own run red, or a pushed head of ours red ...)": also accepted for a nightly red; refused for
  an auto-Done red the worker holds (M3). During the one automatic rerun of a red run the state is `pending`, so `--fix-red` is refused
  for the first minutes of every red; say so in the refusal text.
* "`MERGE_WINGATE=0` turns it off": not the `mergeq add` check. "about 8 s on the 4 GB box": see M6.
* The help text of `--no-preflight` (`:1946`) does not list the new check; the docstring of `main_is_red()` names two return values,
  there are three.

### L3 (Low): small things

* `:1764` keeps a `waiting: FIXRED held` reason for good, also after main is green and the entry waits for something else.
* `fixfwd_take()` logs "a red head the owner did not see" on every poll for the life of the token (`:1309`).
* On a `mergeq add` preflight timeout only `wingate.py` is killed; its `go` children finish on their own in a worktree that is being
  removed.
* `mergeq add --fix-red` calls `ci_state()`, which can trigger the automatic rerun and rewrite queue records from the CLI process.
  `mergeq status` already does the same, so this is not new.

## Answers to the questions asked

* Red check against the worker: sound. The check at add is a courtesy; the worker re-checks at pick time, so a stale answer cannot
  wave anything through. It asks only "red now", not "which red" (M1).
* An entry that is not a fix: nothing detects it (H3). If its CI stays red, the tip is red and the hold continues, but other entries
  may already have merged (B1) and more FIXRED entries may follow (H1).
* CI `none` or `unknown`: `add` refuses unless a recorded red exists. In the worker a recorded red overrides `unknown`, so a FIXRED
  entry can start while GitHub is unreachable; `merge.sh` then fails at the push or records `pending`. Acceptable.
* Batches: a FIXRED head is never batched (`:1770`, `:1781`) and is never pulled into another batch while the red holds (nothing else
  starts). After the push, batches of normal entries can form (B1).
* Retries and requeue: transient retries keep the marker and re-check the red (good); `retry` of a failed entry keeps it too (M1).
* Main turns green in between: the entry merges as a normal priority-1 entry and may head a batch. Harmless; the list still shows
  `FIXRED`.
* A branch that edits `ci.yml` or the checks: allowed today (H3, M5). The gate code itself lives in the ops repo, out of reach of a
  bot branch.
* Renames and generated paths against the scope rule: nothing to bypass, the rule is empty (H2).
* `MERGE_WINGATE=0` on the worker: silent (M5). Package discovery from a changed or malformed workflow: silent fallback (M5).
* `go list -deps` on a small box: 0.1 s, negligible. The compile is the cost (M6).
* Deadlock: a gate that is broken by the environment fails every Go entry including the fix (closed, by design); the token and the
  switch are the way out, which is one more reason to log the switch. A conflicting FIXRED entry blocks the lane until dropped (M2).

## Missing tests

`tools/tests/test_mergeq.py`: P9 (others stay held until the FIXRED head is green), P1 and P1b (one per red, verdict awaited), P3
(retry in a later red), P4 and P5 (token first; held entry does not starve), P7 (nightly red), main green before the pick, a
transient failure of a FIXRED entry, a docs-only FIXRED entry is not batched, `--fix-red` with CI `unknown`, the push switched off in
the fixture. The stray-file branch of `fixred_scope()` has no test and cannot have one (H2).

`tools/tests/test_wingate.py`: `go list` failure and missing `go` binary fail closed, timeout, fallback to the default list is
reported, a `./...` line, a missing workflow file, an unreadable diff. `tools/merge.sh`: no test runs the two new lines (the fixtures
of `test_merge_batch.py` have no workflow file, so the gate is skipped there).

## Order of work suggested

1. B1, H1, M1 together: one small state change (`over_red` and `fix_red_heads` on the item, `red_hold()` and `fixred_take()` read them).
2. H3 with H2: the card key, the protected paths, the renamed conflict check; owner decides the split.
3. M2, M3, L1 and the doc lines of L2.
4. M5 and M6 can follow after the merge; M4 is a separate card.
