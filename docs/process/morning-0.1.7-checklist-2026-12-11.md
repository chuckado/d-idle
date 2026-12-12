# Morning checklist, 0.1.7 stable cut (2026-12-11)

> status: current, docs only; nothing here was run by the author. Companion script: `tools/morning.sh` (read-only one-screen status, run it first and between steps). Background: [evidence collection](cut-0.1.7-evidence-collection-2026-12-10.md), [commands](cut-0.1.7-commands-2026-12-10.md), [owner brief v2](cut-0.1.7-owner-brief-v2-2026-12-10.md), [night runbook](night-runbook-2026-12-10.md). Times EST. Tags: V = read in the named file or script this session, S = derived, U = unverified (not run or not shown by any file). Classic 1.14d.

## Where the tools live

The evidence tools (`macsoak-gate-evidence.sh`, `linuxsoak-gate-evidence.sh`, `provingground/andyrecert.py`) are NOT on the release branch (V: absent from `~/code/d2lod-wt/cut017`, whose tree is the 0.1.6 rc). Run them from a checkout of main (before this branch merges, the pinned `~/code/d2lod-wt/main-night` has them, V) and write the output INTO the release worktree. Shorthand used below:

```
M=~/code/d2lod-wt/main-night        # tools (or any current main worktree)
R=~/code/d2lod-wt/cut017            # release/0.1.7-prep, evidence files are committed here
cd $M && tools/morning.sh           # status screen (read-only)
```

## 1. 06:15, Mac run G fetch and G3 evidence

Run G ends 06:09:37 (V mac-soak-runG doc). `tools/morning.sh` shows `finished` and the verdict when it is done.

```
cd $M
MAC_LABRUN_HOST=<mac worker> STANDIN_RUN=G tools/macsoak-gate-evidence.sh --fetch
TRIP_MERC_GRACE_S=999999 tools/macsoak-gate-evidence.sh ~/.cache/g3prep/final/run-C ~/.cache/g3prep/final/run-G \
  > $R/docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md
grep -n '^GATE G3' $R/docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md
```

- V (script read): `--fetch` accepts any single capital letter in `STANDIN_RUN`, so G works; it copies only `~/macsoak-0.1.6/run-C/out` and `run-G/out` from the Mac into `~/.cache/g3prep/final/run-C` and `run-G` (mode 700/600), never the game folders, and writes nothing in a repo. It prints no probe file: the second command does, on stdout (the redirect is yours).
- Merc tripwire waiver (V `docs/probes/mac-soak-runG-2026-12-10.md`): "merc tripwire (item 8) waived by owner decision 2026-12-10: run F aborted at 4 h because the rc bot did not claim the free Rogue after Blood Raven (probable bot gap, 0.1.8/0.1.9); all other checks pass; run G is the same bundle with TRIP_MERC_GRACE_S=999999." Any re-judge must carry `TRIP_MERC_GRACE_S=999999` (the evidence script passes its environment to `macsoak.sh --verdict-only`, V), else criterion 8 reads FAIL. Quote this text in the evidence file's "Things to know" and in `docs/releases/0.1.7.md`.
- Expect `GATE G3: MET` only if C parked cleanly and G ran 48 of 48 samples, clean stop, no `TRIPWIRE:` line, binding equal to sha `9860ced3...`, bot `1767faa24`, cfg `bfaf8094fdc6` (V script defaults equal the run G record). `PARTIAL (reason)` prints the reasons: pace only is waivable with a quote, a binding mismatch or tripwire is not (V brief v2 step 5).
- The script's header says "DRAFT body": check the numbers, add the "Things to know" (waiver, hero Macsoakg, Mac was loaded 9 to 14 on 10 cores at the start), keep the `GATE G3:` line as the script printed it (U: edit nothing in that line).

## 2. 08:15, Linux stand-in soak E evidence

Planned end 08:00:13 (V samples.log: 48 x 600 s). `tools/morning.sh` shows `finished: 48/48`.

```
cd $M
tools/linuxsoak-gate-evidence.sh ~/.cache/linuxsoak5/run-E > $R/docs/probes/linux-soak-0.1.6-standin-2026-12-11.md
grep -n '^GATE G2' $R/docs/probes/linux-soak-0.1.6-standin-2026-12-11.md
```

- V: the script's default binding (sha `997cf512...`, bot `1767faa24`, cfg `bfaf8094fdc6`) equals run E's `binding at=start` line, so no override is needed. MET also needs final clvl at least 14 (h8 floor), 48 of 48 samples, clean stop, no tripwire.
- Say in the file that E ran the night worktree launcher on main code (WT=main-night), not the rc checkout, and that the stability half is the rc-bound run C file (V brief decision 2). `gates.json` G2 lists two globs, so this file is what turns G2 from PARTIAL to MET (V gate-check output).

## 3. 08:30, restart the nightly timers

Only after the drain and the soak are gone (`tools/agentreap.sh --list` shows no `andyrecert` and no `linuxsoak5w`; the drain kills its own runs at 08:30, V andyrecert.sh header).

```
systemctl --user start d2-pg-nightly.timer d2-nightly-race.timer
systemctl --user is-active d2-pg-nightly.timer d2-nightly-race.timer      # active, active
```

(V night runbook: the timers stay stopped until 08:30 on 12-11.) Do not touch the soak or drain by hand before then; nothing in `tools/morning.sh` stops them.

## 4. The Andariel table (G1)

After 08:30, when no `andyrecert` slot is alive. Each seed folder in `~/.cache/andyrecert/sum` ends with an `rc` line, or `ttl ... not a try` for a run the window cut (delete that folder to retry it another night, V andyrecert.sh header).

```
cd $M
args=(); for l in $(find ~/.cache/andyrecert/sum -name ledger.jsonl); do args+=(--ledger "$l"); done
python3 -I tools/provingground/andyrecert.py report --out ~/.cache/andyrecert/sum "${args[@]}" \
  --engine e882f88b --date 2026-12-11 --write $R/docs/probes/andariel-table-e882f88b-2026-12-11.md
```

- V (andyrecert.py read): MET needs 10 valid runs per class and at least 8 Earned kills each, writes after start 0, engine e882f88b; without a ledger no run reads Earned and the table stays PARTIAL. Tonight is six Sorceress slots (seeds 6110-6115), so a Sorceress MET is not possible tonight and Paladin has not started: expect PARTIAL (S). Never tag on a partial table (V brief v2 step 5); wait for the next night.
- U: where each run's `ledger.jsonl` lands. Earlier runs keep it in the run's `-out` dir; the 6110 folder has none yet at 02:00. If `find` returns nothing, look under `~/.cache/andyrecert/sum/*/out` and `$PG_DIR`-derived paths before reading the table.
- Read each miss before judging: recert rows run without the tapskip fix, so a miss can be harness-shaped (V brief v2 section 1).
- Wording: use the exact MET or PARTIAL text of brief v2 section 1 (Earned, Paladin and Sorceress only); never a bare "GATE G1: MET".

## 5. Evidence docs onto release/0.1.7-prep

Generated files are written straight into `$R/docs/probes` above (steps 1, 2, 4). Docs already committed on main by other agents (probe notes, this checklist) go over by cherry-pick, docs paths only:

```
cd $R && git status --short                       # only the new evidence files
git add docs/probes && git -c user.name=Claude -c user.email=noreply@anthropic.com commit -m "0.1.7: gate evidence from the night of 12-10"
git cherry-pick <main commit of a docs-only evidence file>     # only if one exists on main and is not yet here (U)
git diff --stat didle-v0.1.6..HEAD -- . ':!docs' ':!backlog' ':!CHANGELOG.md'   # workflow, gates.json, release.json, gate scripts only
```

The same evidence files also go to main later in a normal PR (U: nobody has queued it). The release branch is never queued (V commands doc).

## 6. Gate check, then owner decisions

```
cd $R && tools/didle-gate-check.sh didle-v0.1.7      # exit 0 = no MISSING; PARTIAL passes with a warning
go run ./cmd/effcfg --app --check                    # config bfaf8094fdc6
tools/didle-release-meta.sh didle-v0.1.7 --dry-run   # channel=stable prerelease=false seq=8
```

Expected state (V `tools/morning.sh` at 02:05): G4, G6, G7, G8 MET; G1 MISSING; G2 PARTIAL; G3 MISSING; G5 MISSING. G5 is the owner's.

Owner decisions, in order (V brief v2 section 2):

1. G1 wording and, if PARTIAL, read each miss; no 7-of-10 fallback, no waiver (V v1 decision 1). Confirm once that Earned counts.
2. G5: (a) publish the 0.1.6 rc pre-release and run the real 0.1.5 to 0.1.6 update drill on a real client, then write `docs/probes/update-drill-real-<date>.md` with a `GATE G5: MET` line; or (b) waive G5, quoting the decision in the commit message and `docs/releases/0.1.7.md`, and drill after 0.1.7 (rec (a), V v1 decision 5). Fix lines 25, 38, 91 of `docs/releases/0.1.7.md` to the faithful-synthetic Baal wording.
3. G2 and G3 on pace only: waive with a quote or rerun; binding mismatch or tripwire: rerun, do not waive.
4. Go: tag and push exactly as `cut-0.1.7-commands-2026-12-10.md` and brief v2 step 4 list (`git tag didle-v0.1.7 HEAD`, `git push origin release/0.1.7-prep didle-v0.1.7`, approve the `sign` environment, read the draft, Publish, then the normal PR bumping main's `release.json`). Nothing in this checklist tags or pushes.
5. After the tag: say "go" for the post-pin queue (w-tapskip first, then the eight Group 1 branches).

Several MISSING left: no-go this week (V brief v2 step 5). Rerun `tools/morning.sh` after each step; its last line names the next command.
