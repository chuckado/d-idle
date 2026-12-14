# Merge-queue re-read: Windows gate and FIXRED lane as merged on the ops master, 2026-12-14

> status: research. Second independent read (owner decision 14, 2026-12-14) of the fixes for
> [merge-queue-review-2026-12-13.md](merge-queue-review-2026-12-13.md). Read-only: the ops checkout, the live queue and its worker were not changed.

Scope: `git diff 7cf85e605 a797fe3cb` in the private ops repo (merge commit `a797fe3cb`, branch tip `440072277`): `tools/mergeq.py`,
`tools/wingate.py`, `tools/merge.sh`, `docs/mergefast.md`, `tools/tests`. File and line numbers are those of `a797fe3cb`.

## Verdict: KEEP WITH FIXES

Do not revert. The Blocker of the first review (B1) is fixed and held against every scenario tried. The Windows gate is live in
`merge.sh` and works. The FIXRED lane and the owner token are NOT running yet: the worker process was started before the merge, so it
still runs the old code (N2). That gives a clean point to fix three things before the worker is restarted:

1. N1: the "one FIXRED merge per red" rule does not hold on the normal path (a red verdict that `merge.sh` itself waited for).
2. N3: the owner token is a plain file, and no deny rule for it was found; it is the only thing between an agent and the protected paths.
3. N4 and N5: two bookkeeping bugs (a crash leaves a record that blocks the lane for good; a held merge lock burns the owner token and
   repeats the phone push every poll).

Nothing found is a Blocker: in every scenario each merge still passed all gates and every other entry stayed held.

## How it was read

* Full read of the diff and of the code around it (`cmd_run`, `red_hold`, `nowait_decision`, `resolve_pending`, `recover`, `judge`,
  `run_merge`, the push and CI-wait tail of `merge.sh`).
* The tree of `a797fe3cb` exported with `git archive` into a scratch directory; the tests run there unchanged:
  `python3 -I tools/tests/test_wingate.py`: Ran 19 tests, OK (0.8 s). `python3 -I tools/tests/test_mergeq.py`: Ran 70 tests, OK (90 s).
* Probes P1 to P12: throwaway test methods in the scratch directory that subclass the branch's own `FixRed` fixture (fake `merge.sh`,
  fake `gh`, temporary queue home, phone push off). Not committed anywhere. "probe" = observed with the fakes; "reading" = follows from
  the code, not executed.
* Read-only look at the live state: the start time of the worker process, the gate results of the queue records written after the
  merge, the worker's env file, and three Claude settings files for deny rules.
* One warm run of the gate on the worker host against `origin/main` of this repo (`wingate.py --force`, nice 19, `-p 4`): 12.1 s, all four steps ok.
* NOT done: the cold `GOOS=windows` compile time (the worker host was over its load budget for most of the session); no live FIXRED
  merge; the real `merge.sh` was not executed (its exit-5 path is from reading `tools/merge.sh:781-793`, the probe uses a fake that
  returns the same result); whether the auto-mode classifier lets an agent run `mergeq add --fix-red` stays UNVERIFIED.

## The findings of the first review

| # | Status | Where | Scenario tried |
|---|--------|-------|----------------|
| B1 | fixed | `tools/mergeq.py:1858-1862` (verdict awaited, `over_red` recorded), `:1484-1491` (`red_hold` keeps the item's head), `:1548` (an over-red head never no-waits), `:1918-1920` (not added to `pushed_heads`) | The first review's P9 again (the branch's own `test_b1_*`): only the fix merges, the two code entries wait and flow after the green verdict. Also by reading: both no-wait switches off; worker restart while the verdict is pending (`over_red` is in the queue file, and a pending tip that is not ours holds anyway); verdict red through `resolve_pending` (probe P1b: everything held); verdict red through exit 5 (probe P1: tip red, everything held). No way found to get a normal entry past it. |
| H1 | partly | `:1409-1427` | Holds when the verdict arrives through `resolve_pending` (P1b: `a second one needs the owner`). Does NOT hold when `merge.sh` saw the red itself, which is the normal path now: see N1. |
| H2 | fixed, as far as it can be | `:1375-1406` | The stray-file rule (`:1398-1400`) still cannot fire on a clean three-way merge; the doc now says so. The real limits are new: no deleted `*_test.go` (`:1389`, `:1401`) and the protected paths (`:1403`). `--no-renames` on both diffs. The test `test_merge_result_outside_the_branch_files_holds_the_entry` still builds a conflict. |
| H3 | partly | `:409-416` (card key at add), `:1371-1372` (protected), `:1433` (scope at pick) | Protected paths hold at pick, also when the branch gets them through a merge of another branch, a rename, a directory replaced by a symlink or a mode change (probe P12: all four held). Open: the card key is checked at add only and is written by the branch itself (N6); the token that lifts the protection is forgeable (N3); the list has gaps (N7). |
| M1 | fixed | `:444-445`, `:1428-1432`, `:567-568` | The branch's `test_m1_*`; retry clears the marker; a red not seen at add is refused. Small leftovers in N9. |
| M2 | fixed | `:1839-1844`, `:1447-1456` | Token item goes first; a held FIXRED entry no longer starves the next one (branch tests). New side effects: N5 and N9. |
| M3 | fixed for a nightly red alone, partly otherwise | `:399-404`, `:410`, `:1418` | Nightly red alone: `add --fix-red` refused (branch test). Nightly red AND a CI red together (probe P7): the fix merges over the CI red, its green head then removes the nightly record (`:1517-1522`, log `cleared the nightly red`). That clearing rule is older than this change; the lane makes it reachable during a red. |
| M4 | not fixed (accepted, documented) | `tools/wingate.py:168` | Still compile and vet only; `docs/mergefast.md` now says it would not have caught the 2026-12-11 failures. The WARN check was not extended to `os.Symlink` or path-separator compares. |
| L1 | fixed | `tools/tests/test_mergeq.py:129` | The fixture sets `MERGEQ_WATCHDOG_NOTIFY=0`; all probes ran with it and no push was sent. |
| L2 | partly | `docs/mergefast.md:172-184` | Corrected: 121/283, the 8 s claim, the nightly and auto-Done wording, the stray-file note. Still wrong: line 176 "if the verdict is red a second one needs the owner token" (N1); line 184 "a phone push for both (the text says checks passed)" while the push at add still says `owner-approved fix-forward lane` (`tools/mergeq.py:455`); line 172 does not say the TTL is taken from the environment of whoever runs `add`. |

Not asked, for completeness: M5 (fail-open edges) is fixed except two silent narrowings (N9); M6 got `-p` and an honest doc, the gate
still runs three times per entry; L3 is unchanged (the token log line every poll, see N9).

## New findings

| # | Rank | Finding | Evidence |
|---|------|---------|----------|
| N1 | High | "One FIXRED merge per red" is skipped when `merge.sh` reports the red itself (exit 5) or is cut off in the CI wait | probe P1, reading |
| N2 | Medium | The running worker predates the merge: `add --fix-red` and `fix-forward` are accepted and announced, the worker does not know them | live state, read-only |
| N3 | High | The owner token is a plain file any process can write; no deny rule found; a forged token lets a protected-path entry through | probe P5, settings read |
| N4 | Medium | A worker crash or restart during an over-red merge leaves `over_red` on a record without a head: the lane is blocked for good | probe P2 |
| N5 | Medium | The take happens before the merge-lock check: a held lock burns the owner token; a FIXRED entry logs and pushes every poll | probe P11 |
| N6 | Medium | An agent session can use the lane alone; the card key is self-written, add-only, and matches a body line | probes P4, P8 |
| N7 | Medium | Protected list: leakcheck allow list and wrapper, four check scripts and three data files are not on it; tests can be emptied | probe P12, reading |
| N8 | Medium | A gate that fails closed for an environment reason fails every entry in turn instead of holding the queue | reading |
| N9 | Low | Small things (list below) | probes P6, P7, P8, parser check |

### N1 (High): the red verdict that merge.sh waited for does not count

A FIXRED or token merge now always waits for CI (`tools/mergeq.py:1861`). When that run ends red inside the wait, `merge.sh` exits 5
(`tools/merge.sh:793`) and `judge()` records the item as `failed` with `pushed: true` (`tools/mergeq.py:1095-1096`).
`fixred_unresolved()` (`:1409-1411`) only looks at `merged` items, so the red episode has no recorded FIXRED merge.

Probe P1: FIXRED #1 pushes, its CI is red, exit 5: `#1 failed ... CI red after push (the merge is in)`, `over_red` set. A second branch
is added with `--fix-red` (accepted: the tip is red, its card has the key) and merges at once: `FIXRED #2 agent/second merges while
main is red`. No owner, no token. This repeats for a third and a fourth. With the verdict through `resolve_pending` instead (P1b) the
second entry is held as designed, so the rule works only on the rarer path.

Same hole by reading: the `ci-wait` phase budget is 720 s (`:128`) and the wait in `merge.sh` is 48 polls of 15 s plus the `gh` calls
(`tools/merge.sh:50-51`), so a CI run that needs the full wait gets `merge.sh` killed (`:1011-1012`): `failed`, no result, the push is in.

Everything else stays held in both cases (the tip is red or pending and not ours). What is lost is the limit of one unapproved merge
per red. Fix: in `fixred_unresolved()` also count `failed` items with `over_red` whose result says `pushed`, or let `judge()` return
`merged` with `ci: red` for exit 5; raise the `ci-wait` budget above the poll time. Test: P1 as a regression test.

### N2 (Medium): the lane is merged but not running

The worker process on the worker host was started on 2026-12-13 at 09:48 EST; the merge landed at 20:35 EST. The worker keeps the old
`mergeq.py` in memory, while `mergeq add` and `merge.sh` are read from disk on each call. So today:

* The Windows gate IS live: two code merges after 20:35 carry `wingate: ok` in their gate results; no entry has failed on it.
* `mergeq add --fix-red` is accepted, prints `FIXRED (merges alone and first while main is red)` and sends the phone push, but the
  running worker has no lane: the entry is held like any other. `mergeq fix-forward` writes a token the worker never reads.

In the next red both break-glass paths silently do nothing until someone restarts the worker. And the watchdog restarts a dead worker
on its own, which would switch the lane on with N1, N4 and N5 in it. Restart deliberately, after the fixes.

### N3 (High): the owner's part rests on a rule that does not exist

`mergeq fix-forward` checks for a terminal and for agent variables, but the worker only reads `$MERGEQ_HOME/fix-forward.json`
(`:1281-1321`). Probe P5: a FIXRED branch that rewrites `.github/workflows/ci.yml` and `tools/ci/check.sh` is held (`protected
path(s)`); a five-key JSON file written by a plain process is enough, and it merges with the log line `FIX-FORWARD ... by owner`.
`docs/mergefast.md:142` and `:183` name the real guard: a deny rule for `mergeq.sh fix-forward` and for writing the token file. No such
rule was found in the user settings, the project settings or the project's local settings (none mentions the merge tools). The same
holds for `queue.jsonl` itself (`fix_red_heads`, `over_red` are plain fields). Whether the built-in classifier would stop the write is
UNVERIFIED.

Fix, cheapest first: add the deny rules the doc asks for; have the worker ignore a token whose file is not owned and written the way
`cmd_fix_forward` writes it (for example a key from a file outside the agents' reach); log who created the token.

### N4 (Medium): a crash leaves an over-red record that blocks the lane

`over_red` is written before the merge starts (`:1862`). If the worker dies or is restarted during that merge (the CI wait alone is
up to 12 minutes), `recover()` (`:1130-1141`) sets the item to `merged` when the branch is on main, with no result and so no head.
`red_hold()` skips an item without a head (`:1478-1484`), `fixred_unresolved()` does not. Probe P2: after the recovery nothing extra is
held (correct), main goes green and later red again, and a fresh FIXRED entry waits forever with `FIXRED: verdict of #1 pending`. Only
an edit of the queue file or the owner token ends it. Fix: `recover()` clears `over_red` (or fills the head from `origin/main`), and
`fixred_unresolved()` ignores records without a head.

### N5 (Medium): the token is spent before the lock check

`fixfwd_take()` deletes the token and `fixred_take()` logs and pushes (`:1858`) before the worker looks at the merge lock (`:1863`).
Probe P11 with the lock directory present: the owner's token is gone after the first poll and nothing merged; a FIXRED entry wrote
`FIXRED #1 ... merges while main is red` and attempted the phone push on each of 26 polls (one per `MERGEQ_POLL`, 30 s in production).
A stale lock after a crash, or a manual `merge.sh` run, is enough. Fix: check the lock (and `tmp_hold`) before the take.

### N6 (Medium): what "owner oversight" still means for the lane

Answer to the question asked: yes, an agent session can add `--fix-red` alone, and with the worker restarted that entry merges over a
red main with no human step. `cmd_add` has no terminal or session check (probe P8: accepted with the agent variables set and no
terminal). That is the owner's decision of 2026-12-13; these are the parts that are weaker than the doc reads:

* The card key is written by the branch itself, is checked at add only (`:415`; `fixred_check` never calls it) and the pattern
  (`:1330`) matches a line in the card body. Probe P4: after the add the branch removed the key, emptied a `*_test.go` (not deleted)
  and added five unrelated files; it merged. The scope check does run at pick, so protected paths added late are still caught.
* `MERGEQ_FIXRED_TTL` is read in the process that runs `add` (`:445`, `:1368`); P8: a marker good for 31 years.
* The push at add says `owner-approved fix-forward lane` (`:455`).

Fix: re-check the card at pick, anchor the pattern to the frontmatter, compute the expiry in the worker from `added`, correct the text.
If the owner wants a human step back without the deadlock: hold a FIXRED entry until the owner taps an approve action in the push.

### N7 (Medium): protected paths, completeness

The prefix list (`:1371-1372`) covers `.github/`, `tools/ci/` (with its allow lists, baselines and `flaky.txt`), the merge tools and
`release/gates.json`. Checked against what `tools/ci/check.sh`, the workflow and the preflight run in this repo, these are not on it:
`docs/process/leakcheck-allow.txt` and `tools/leakcheck.sh` (probe P12: a branch that rewrites both passes the scope check),
`tools/shims/check.py`, `tools/buildcatalog/check.py`, `tools/backlog/cardstate.py`, `tools/backlog/cards_md.py`,
`data/seeds/check.py`, `data/build-cap-ratchet.json`, `data/darklaunch/` (a real fix may need this one), `go.mod`.
Bypass attempts that failed: merge of another branch, rename, directory symlink, mode change (all held). A symlink that points AT a
protected file passes and changes nothing. A test can still be emptied, skipped or build-tagged away; the deletion rule is a tripwire.
Every normal entry may change all of these while main is green, so the gap only matters during a red. Suggestion: generate the list
from the scripts `check.sh` calls instead of keeping it by hand.

### N8 (Medium): fail closed means fail, not hold

Can the gate deadlock the queue? Not for good, but it can empty it. When the gate cannot work for a reason outside the branch (no `go`
for the worker, an unparsable `test-windows` job on main, a cold compile longer than the 300 s preflight budget), the preflight of
`merge.sh` exits 6 (`tools/merge.sh:435`), which is not transient: every queued entry of a Go repo, docs-only ones included, goes to
`failed` one after the other and needs `mergeq retry`. The fix for a broken workflow file is itself under `.github/` and, if main is red
by then, needs the token. Ways out exist: `MERGE_WINGATE=0` in the worker's env file plus a restart, and `--no-preflight` at add (the switch does not
cover the add check). The queue already has the right pattern for this (`tmp_hold`: hold, do not fail). Suggestion: a distinct exit
code for `FAILED CLOSED` and exit 127, treated as a hold with one push.

Cost on the worker host: warm 12.1 s for the forced run (measured once, load about 5); cold NOT measured. `mergeq add` runs on the
host that has the queue, which is the worker host, not the 4 GB box; the env file sets `MERGE_LOCAL_BUILD_P=4`, so `-p 4`.
`WINGATE_NICE` 15 applies at add; in the worker everything is already at nice 19. Several agents adding at once each start their own
compile; on a preflight timeout the `go` children are not killed (first review L3, unchanged).

### N9 (Low)

* A token whose red heads do not match keeps the worker on its item: no FIXRED entry is picked until the token expires (30 min), and
  the `not used` line is logged on every poll (probe P6: about 30 lines in 3 s of test polling).
* `FIXRED expired, add again` and `add again` for a new red: `add` refuses a branch that is still queued, so it needs a drop first.
* `wingate.py:62-68`: a package written without `./` in the job line is dropped without a word, and a second Windows job
  (`test-windows-arm`) is ignored (parser check on the real workflow file with edits). Renamed job and no package: fail closed, loud.
* `MERGE_WINGATE=0` is printed per merge, not at worker start or in `mergeq status`.
* During the one automatic rerun of a red run the tip counts as pending; a FIXRED entry then runs as a normal priority-1 entry and may
  head a batch. Older behaviour, the same for every entry.

## Order of work suggested

1. Before any worker restart: N1, N4, N5 (three small changes in `tools/mergeq.py`, each with its probe as a test) and the deny rules of N3.
2. Restart the worker deliberately and say so in the ops log; until then tell agents that `--fix-red` and `fix-forward` do nothing.
3. N6 (card at pick, TTL in the worker, push text), N7 (generated list), N8 (hold instead of fail), then N9 and the doc lines of L2.
4. Measure the cold gate once when the worker host is idle; M4 (a gate that runs the tests on Windows) stays a separate card.
