# Verify column sweep, 2026-12-14

> status: current. Owner decision 2026-12-14 (project review, decision 11): admit the Verify debt once, then enforce a daily budget.

Tools: `tools/backlog/verify_sweep.py` (classify, dry run by default) and `tools/backlog/verify_budget.py` (budget advisory). Tests: `python3 -I tools/backlog/test_verify_sweep.py`.

## Classes (first match wins)
- b verified live: `verified: live|Earned|Verified` or a `result:` that says verified live. Stay in Verify as candidates for Done; the sweep lists them and never closes anything.
- a unverified-live: `verify: live` or an acceptance criterion that names a live check (live, sandbox, in-game, canary, soak). `--apply` adds label `unverified-live` and one note line.
- c docs/research only: label `research`, or every `owns:` path under `docs/` or `backlog/`. Listed only; proposed Done (nothing to verify live). The coordinator closes them.
- d merged-not-verified: everything else. `--apply` adds label `merged-not-verified` and one note line.

`--apply` changes no status, result or other field, commits nothing, and is idempotent. It refuses to run until `tools/backlog/check.py` knows the two new modifier labels (they are added in the same branch, with `backlog/config.yml`).

## Dry run on the real backlog (V: `python3 -I tools/backlog/verify_sweep.py` on origin/main, 2026-12-14)
```
Verify cards: 427
  a    50  unverified-live
       TASK-10100 navact25
       TASK-10500 navbridge
       TASK-1083 mercgold
       TASK-1114 fix1b
       TASK-1132 savesafe
       TASK-13800 uilive2
       TASK-1541 bossquest
       TASK-1546 bossadapter
       TASK-1555 uxwins1
       TASK-1575 stagefix
  b    52  verified live (candidates for Done)
       TASK-11070 levelgen
       TASK-1548 linsoak
       TASK-1593 splitrestore
       TASK-1605 sorcheld
       TASK-1611 smithfix
       TASK-1614 earnedpal
       TASK-1654 barbshouts
       TASK-16742 updatepath
       TASK-1750 macapp
       TASK-1790 palexp
  c   134  docs/research only (propose Done)
       TASK-10801 navprior
       TASK-11230 corpseprior
       TASK-11800 hcmodevars
       TASK-11900 deathprior
       TASK-12200 uiaudit
       TASK-12300 cruftA
       TASK-12600 backlogdrift1207
       TASK-13000 decisions1207
       TASK-13200 dlreview1207
       TASK-1519 pr921
  d   191  merged-not-verified
       TASK-10400 navvoid9905
       TASK-10710 navwphop
       TASK-1077 tuningwrite
       TASK-10910 navcorpus
       TASK-11300 navtemplate
       TASK-11400 corpseidea
       TASK-11510 navexec2
       TASK-11742 navtemplate2
       TASK-12100 modeflag
       TASK-12101 bossliterals

```

(Ten sample cards per class above; full list per class: `--list a|b|c|d`.)

## Apply (coordinator or owner, not run by the tool author)
`python3 -I tools/backlog/verify_sweep.py --apply` then `git diff --stat`, `python3 -I tools/backlog/check.py`, commit. Class c: close by hand after a glance (`backlog task edit <n> -s Done`).

## Daily budget
`python3 -I tools/backlog/verify_budget.py` prints the Verify count and how many cards entered and left Verify in the last 24 hours (git log of the `status:` lines on origin/main). It exits 1 when Verify grew and the current branch touches anything outside `docs/`, `backlog/` and `*.md`. Advisory hook for `tools/preflight-local.sh` (owned by another card, so only proposed here), to go before the final `if [ "$fail" = 0 ]` line:

    python3 -I tools/backlog/verify_budget.py || echo "WARN: $(basename "$0"): Verify budget (advisory, not a failure)"
