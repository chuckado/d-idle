# Red-main prevention: two deadlocks on 2026-12-11 and what to change

> status: PROPOSAL (card redprevent). Nothing here is implemented; every item needs an owner or coordinator decision. Author: research agent, 2026-12-11, classic tooling only (no game).

Tags: V = verified this session (command output, log, or file read, cited); S = secondary; U = unverified or inferred. Times are EST (UTC-5); CI timestamps in the GitHub API are UTC.

## a. The two incidents

The merge queue holds ALL items while the CI of origin/main is red (`tools/mergeq.py`, `red_hold()` and the loop at the "CI of main is red" line; V: read in the ops repo). It has no override. A fix is itself a queued item, so it is held too. A red clears only when a later green head of main contains the red head (`_fixed_by`, V). The only way out of a red is therefore a push that does not go through the queue.

### Incident 1: dark-launch `review_by` date gate (19:17 to about 20:28)
- Trigger (V): `data/darklaunch/loot.rulesEngineLate.json` and `respec.planSwitch.json` had `review_by` 2026-12-11. `tools/darklaunch/check.py` fails an open row when `due < date.today()` (check.py, `problems()`, line `if due < today`). The CI runner is UTC, so the row went overdue at 00:00 UTC = 19:00 EST on 12-11. The failing log line: `FAIL darklaunch: loot.rulesEngineLate: review-by 2026-12-11 is past (dark)` (run 48904782404, job `checks`; `test`, `crossbuild`, `test-windows` were green).
- Why preflight did not warn (U, inferred): `preflight-local.sh` and the queue's own gate run `check.py` with the local date. A head box set to the owner timezone sees 12-11 as "today" until 00:00 EST, five hours after the runner flipped. Anything merged between 19:00 and 24:00 EST passed the gate and then failed CI. The queue log shows the first red at 19:28:46 for head 2f7de649a, and a second red for dfd7e4def at 19:33 (V: the queue worker log).
- Deadlock (V): `holding #3015 agent/darkext: CI of main is red` at 19:28. The fix (darkext, `ae9ede2ef` merged 20:16, V: git log) was the held item. It reached main by a path that is not in the log between 19:33 and 20:27 (U: probably a hand-run merge by the owner; the path is undocumented). The queue logged `cleared stale red ... fixed by green f9b841028` at 20:28:09.
- Duration: about 70 minutes red, about 55 of them with the fix held.
- Root cause: a calendar date is an input to a gate and nobody is told before it flips; the review cadence is set by dark rows with `review_by` at most 3 days after `dark_since` (dark-launch.md), so this recurs every few days (66 `review_by` fields in `data/`, V: grep).

### Incident 2: `test-windows` link tests (first red 20:55 EST, queue hold 21:22, still held when this was written)
- Trigger (V): run 48915997526 on head 9826b9850 (extractsec merge), job `test-windows` (`go test -count=1 -p 2 ./internal/didleupdate ./cmd/didlebundle` on `windows-latest`). Failures:
  - `TestExtractSafeFrameworkLinks`: `link "Versions\\Current\\X" err <nil>, want "Versions/Current/X"` (`os.Readlink` returns backslashes on Windows).
  - `TestExtractHostileLinksRefused/file_then_link_of_same_name`: `symlink ..\d2d ...\bin\lnk: Access is denied., want ErrArchive` (creating a symlink needs a privilege the runner does not have, so the error was an OS error and not the expected refusal).
  - Both in `internal/didleupdate/extract_links_test.go`. `cmd/didlebundle` passed.
- Why nothing caught it before merge (V/U): the file calls `os.Symlink` and `os.Readlink` and has no `runtime.GOOS` guard or build tag (grep below). The queue's gates and `preflight-local.sh` run only on Linux/Mac (the lab); the Windows job exists only in ci.yml, which runs after the push (V: ci.yml header: pushes to branches other than main do not trigger it). The code compiles on Windows: this is a RUNTIME failure, so a cross-compile would not have caught it (V: see b1).
- Deadlock (V): `holding #3040 agent/winfix: CI of main is red` at 21:22:37; a second red for ec21ee160 at 21:25. The winfix branch cannot merge until main is green and main cannot go green until winfix merges. Exits today need the owner to push outside the queue (U).
- Related: `c0627fef9` (20:19) already made another test in the same package GOOS-aware for darwin (V: git log). Three tests of one feature (symlink extraction) were fixed one platform at a time.

## b. Preflight for Windows-only failures

### b1. Cross-vet and test-compile (cheap, catches build breaks only)
Proposed step in `tools/preflight-local.sh` (and the queue's preflight, `merge.sh --preflight`), only when the diff touches `.go` files:
```sh
export GOOS=windows CGO_ENABLED=0
pkgs="$(windows_ci_pkgs) $(changed_pkgs_that_build_on_windows)"
go vet $pkgs && for p in $pkgs; do go test -c -o /dev/null $p; done
```
- `windows_ci_pkgs`: parse the list from ci.yml, so it never drifts: `grep -A1 'Windows unit tests' .github/workflows/ci.yml | grep -o '\./[a-z/]*'` (U: sketch, not run as such; the two packages today are `./internal/didleupdate ./cmd/didlebundle`).
- `changed_pkgs_that_build_on_windows`: the directories of changed `.go` files, minus a baseline of packages that already fail `GOOS=windows go vet` (see below).
- Measured (V, on a 16-core 64 GB worker host, not the 4-core head box; the head-box figure is U, expect up to about 4x):
  - `GOOS=windows go vet ./internal/didleupdate ./cmd/didlebundle`: 9.7 s wall, 45 s CPU (cold cache).
  - `GOOS=windows go test -c -o /dev/null` for both: 4.2 s wall cold, 0.8 s warm.
  - Five changed packages: 8.2 s wall.
  - Whole repo `GOOS=windows go vet ./...`: 20.0 s wall, 79 s CPU, 283 packages.
  - `GOOS=darwin go vet` of the two Windows packages: 22.5 s wall (the Mac job has no CI counterpart; optional).
- The baseline problem (V): of 283 packages, 17 fail `GOOS=windows go vet` today (cmd/d2drill, d2dsoak, d2game, d2soak, didleapp, doorsprobe, inputcal, navinfer, npcprobe, internal/memfd, sentinel, setup, viewport, tools/macshims/flock and setsid; for example `cmd/didleapp/main.go:147: unknown field Setsid in syscall.SysProcAttr`). They are linux-only packages without build tags. Vetting "every changed package" without a baseline would fail for them: keep a small allowlist file (`tools/ci/windows-skip.txt`, one package per line) or vet only packages that already pass. The baseline is the cost of this item.
- What it catches: a new use of a unix-only API (`syscall.Setsid`, `syscall.Stat_t`, `unix.*`) in a package the Windows job or the shipped Windows bundle builds, and test files that no longer compile there. Value: real but modest. Neither of tonight's reds was a build break.

### b2. Risky-call lint in `_test.go` (catches tonight's class)
A grep gate, scoped to the packages named in the Windows CI job only:
```sh
for f in $(git ls-files $(for p in $windows_ci_pkgs; do echo "$p/*_test.go"; done)); do
  grep -qE 'os\.(Symlink|Readlink|Link|Chmod|Lchown)\(' "$f" || continue
  grep -qE 'runtime\.GOOS|^//go:build|_unix_test|_windows_test|skipWindows' "$f" || echo "WARN windows-risk: $f"
done
```
Extension list (each is a grep; warn, do not fail): `os.Symlink`/`os.Readlink`/`os.Link` (privilege, separators), `os.Chmod` and permission-bit asserts (Windows ignores them), `path` vs `filepath` mixed in one expectation, a hard-coded `"/"` inside a string compared with a `filepath.*` or `os.Readlink` result, `syscall.*` and `/proc`/`/tmp` literals.
- Measured on current main (V, 2,007 `_test.go` files): `os.Symlink|Readlink|Chmod|Lchown|Link` appears 31 times; 11 files contain one and have no GOOS guard. Of those 11, exactly 1 is in a package the Windows job covers: `internal/didleupdate/extract_links_test.go`, the file that failed tonight. The other 10 (`cmd/d2bot`, `d2dreplay`, `d2dsetup`, `d2sign`, `didleapp`, `internal/access`, `launch`, `setup` x2) are in packages that no CI job runs on Windows.
  - Scoped to the Windows-job packages: 1 hit, 1 true positive, 0 false positives (the lint would have flagged the incident file).
  - Repo-wide: 11 hits, 10 of them noise today (91%): do not run it repo-wide. If the Windows job grows, the scope grows with it automatically (the package list comes from ci.yml).
- Too noisy to adopt (V): a permission-literal grep (`0o[0-7]{3}`, `os.Chmod`, `.Perm`) hits 179 lines in the two Windows packages; `path.Join` or `"path"` hits 332. A `want := "a/b"` literal grep hits 0 (the incident compared against fields of a table struct). So only the symlink and chmod family is worth linting.
- Honest limit (V): the lint says "this file is risky on Windows", not "this test fails". The authoritative test is the Windows runner itself, see b3.

### b3. Run the real Windows job before the merge (the only complete answer)
- `ci.yml` does not run on branch pushes other than main (V: header comment) and the queue pushes straight to main. `workflow_dispatch` exists (V: it takes a `feed_test` input), and a dispatch can name a ref, so `gh workflow run ci.yml --ref agent/<name>` would run every job (including `test-windows`) on the branch; there is no input to run only `test-windows` (U: a new `inputs.only_windows` boolean plus `if:` on the other jobs is a ci.yml change, outside this proposal's no-tooling rule).
- Cost: about 2.5 min on a GitHub runner for `test-windows` (V: run 48915997526, job 02:19:45 to 02:22:06 UTC), no lab load.
- Trigger rule (U): the diff touches `internal/didleupdate/`, `cmd/didlebundle/`, `internal/**` imported by them (`go list -deps`), or `.github/workflows/ci.yml`. Docs-only and unrelated Go diffs skip it.
- Alternative (U, weaker): run the cross-compiled test binary under Wine on the lab. Wine does not model the Windows symlink privilege (`Access is denied`), so tonight's second failure could pass there; do not rely on it.

## c. Early warning for dated gates

`check.py` fails on `due < today` (UTC on the runner). Nothing tells anyone before the flip. The check:

```python
# tools/darklaunch/expiring.py (SKETCH, not committed as tooling): dated gates that trip within N hours (UTC)
KEYS = ("review_by", "expires", "expiry", "valid_until", "ratchet_by", "retest_by")
# for each data/**/*.json (darklaunch rows with status dark|trial|enabled only), trip = date + 1 day at 00:00 UTC;
# print "WARN dated-gate: <file> <key>=<date> trips in <h> h (<EST time>)" when trip - now <= 72 h
```
- Measured on current data (V, run 2026-12-12 02:32 UTC = 21:32 EST, 72 h window): 4 hits.
  - `data/darklaunch-cap.json` `ratchet_by` 2026-12-11: already tripped at 19:00 EST (it is a WARN in check.py today, V: the CI log shows `WARN darklaunch: cap ratchet is due`).
  - `data/heroes/k1-doofer-clone.json` and `k2-act2-sorc.json` `expires` 2026-12-12: trip in 21 h (12-12 19:00 EST). U: whether anything but `tools/hero-kit` format validation (`herokit.py` lines 246-247, V) reads `expires`; if nothing does, these are not gates and the WARN is noise. Ask before wiring them.
  - `data/darklaunch/quests.stepExec.json` `review_by` 2026-12-14: trips in 69 h.
- Where to wire it:
  1. WARN line in `tools/ci/check.sh --hygiene-only` (it already prints WARN lines from `docs_hygiene.py` for overdue rows; this one is about the NEXT 72 h). Not a FAIL: CI must not go red because a date is near.
  2. One line in the weekly review (`tools/darklaunch/report.py` is the coordinator's weekly step per dark-launch.md, V): `dated gates in 72 h: N` followed by the list.
  3. Fix the cause of incident 1: have `check.py` use the UTC date, as the runner does (`datetime.now(timezone.utc).date()` instead of `date.today()`), so preflight and CI always agree. After this change a preflight at 18:00 EST warns that the row is a fail at 19:00 EST rather than passing.
- False-positive rate: 1 of 4 is certain noise (the cap ratchet already fires as a WARN); 2 are U (hero `expires`). Restrict to `review_by` and `ratchet_by` first: 2 hits, both real.

## d. Break-glass for the deadlock (design only; the owner decides)

Today a red main holds every item including the one that fixes it (V: incidents 1 and 2). Proposal: `tools/mergeq.sh run --fix-forward <branch>`.

1. Owner-only. The command refuses unless a human at a terminal runs it: it requires `MERGEQ_OWNER=1` in the owner's own shell profile and a typed confirmation (`type the head sha to continue`). The classifier denies agents running `merge.sh` outside the queue (given in the brief; the same rule must deny this subcommand: add it to the deny list, U). An agent cannot set the flag on the owner's behalf.
2. Eligibility, all required: the branch has exactly one queued item; its priority is 1; its card carries `fixes: main-red` (a new custom key: `tools/backlog/check.py` and `new_task.py` must accept it, a tooling change); main's CI is red now (not pending); the item's own preflight and gates pass (they are not skipped).
3. One shot: the command writes a token file in the queue cache dir `{id, branch, red_heads, expires: +30 min}`. The worker's hold test (`if red_hold(...)` and `nowait_decision` in the run loop) treats a red as not-holding for exactly that item id, once; the token is deleted after the merge, success or fail. A second item stays held.
4. Scope guard: the item's diff must touch only files in its card `owns:` (already enforced by `ownscheck`) and, for a docs/data/test-only fix, nothing else. A Go change to non-test files is allowed but logged with a louder line (U: owner call).
5. After the merge the existing logic applies: main stays red (hold continues) until a green head contains the red head, then `cleared stale red` (V: `_fixed_by`). If the fix itself is red, the token is gone and the hold continues.
6. Audit: a log line `FIX-FORWARD #id branch by owner over red <shas>`, a phone push, and an entry in the card result.
- Effort: about 80 lines in `mergeq.py` plus a test in `tools/test_mergefix.py` (M, half a day). Risk: medium. It removes the only guard against compounding reds, so rules 1 to 3 are the whole safety case. If the owner prefers no code: document the hand path that was used tonight (U: unknown) in `docs/merging.md`, and require a log line.
- Alternative (no bypass): a "red class" label. When the red check is `checks`/hygiene date-only, items whose card says `fixes: main-red` and that are docs/data-only may go through the fast docs lane. Smaller, but encodes the cause and does not help incident 2.

## e. Effort, risk, order

| # | Item | Effort | Risk | Catches | Order |
|---|------|--------|------|---------|-------|
| 1 | c.3 UTC date in `check.py` + c WARN in hygiene and weekly review | S (1 to 2 h) | low (a WARN; the UTC change makes local equal CI) | incident 1, every future date gate | first |
| 2 | b2 lint scoped to Windows-job packages, WARN first, FAIL after a week | S (1 h) | low (0 false positives today) | incident 2 class | second |
| 3 | b1 cross-vet and `test -c` with a baseline file | S to M (baseline of 17 packages; +10 s) | low; modest value | build breaks on Windows | third |
| 4 | d break-glass `--fix-forward` | M (half a day) | medium: bypasses the only guard; owner-only | the deadlock itself, both incidents | owner decides; do it before the next red |
| 5 | b3 run the real Windows job on the branch before merge for Windows-relevant diffs | M (ci.yml input plus a queue step) | medium: adds minutes to a queue item and a GitHub dependency | all Windows runtime failures | last |

Rationale: items 1 and 2 would each have prevented one of tonight's reds at near-zero cost. Item 4 is the only item that shortens a red that still happens (a deadlocked queue costs more than the red). Items 3 and 5 are real but their incident-class is rarer or costlier; do 5 only if Windows-bundle churn continues.

## Open questions
- What exactly did the owner do at about 20:16 to land darkext while the queue held? Document it.
- Do hero `expires` dates gate anything?
- Is `date.today()` the only date source in the queue's gate environment (and what is the head box timezone)? The 5 hour skew argument above is inferred.
- Card id: the brief proposed 71300; `new_task.py` assigned 69132 (its allocation, kept).
