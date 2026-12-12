# 0.1.7 stable cut: waivers, wording and commands (2026-12-11)

> status: owner decision page, docs only; nothing here was run, tagged or edited on the release branch. Companion to [owner brief v2](cut-0.1.7-owner-brief-v2-2026-12-10.md), [morning checklist](morning-0.1.7-checklist-2026-12-11.md), [commands](cut-0.1.7-commands-2026-12-10.md), [h6 diagnosis](../probes/soak-h6-blood-raven-2026-12-11.md) and [h6 stall addendum](../probes/standin-soaks-h6-stall-2026-12-11.md). Tags: V = read in the named file on origin/main this session, S = derived, U = unverified or from the brief (run states of the night are U: no evidence file for them exists on main yet). Classic 1.14d. Times EST. Cards 58800 and 59500 (update).

## 0. What the owner decided and what the rules say

**Update 2026-12-11 (later, after prep3; wins over any older line below).** Owner decisions: G1 is WAIVED with a plain note; the stand-in progression halves of G2 and G3 are WAIVED; G5 stays a HARD gate and the owner runs the update drill on a real client. G3 now has real evidence (V `docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md`, commit c28e7b594 on the release prep branch): run C, rc-bound shipped config, 48 of 48 samples, 9 of 9 criteria PASS, binding bot 1767faa24, config bfaf8094fdc6. The stand-in run D stopped at sample 36 of 48 on the Blood Raven tripwire; that half is waived and the fix goes to 0.1.8. The evidence tool prints `GATE G3: PARTIAL` because it needs both run C and the stand-in, so the file quotes that line as evidence and ends with `GATE G3: WAIVED`; the marker `^GATE G3: (MET|WAIVED)` in `release/gates.json` then reads MET. The separate waiver-G3 stub was removed on prep3, so cite the evidence file, not a waiver-G3 file. Gate table after prep3: G1 MET (WAIVED), G2 MET (WAIVED), G3 MET (real run C evidence, file ends GATE G3: WAIVED), G4 MET, G5 MISSING until the owner's drill, G6-G8 MET. G5 is the only gate still open.

- Owner popup 2026-12-11 (U: from the brief, no file records it): stable 0.1.7 ships WITH A WRITTEN WAIVER of the stand-in soak progression gates; the fix goes to 0.1.8.
- ADR 0037 (V `docs/adr/0037-release-gates-and-night-window.md`) names no waiver clause. Item 1: the shipped-config 8 h soak passes when the hero parks cleanly; "progression is judged only on the stand-in soak". Item 2: Linux and macOS 8 h soaks and the Andariel table (8 of 10 per class) are hard gates. The only written waiver mechanism is in the commands doc (V): "edit `release/gates.json` on the branch, quote the decision in the commit message and in `docs/releases/0.1.7.md` (Release gates section)". So a waiver is an owner override recorded in those three places, not an ADR change. Do not edit the ADR (agents never do; only the coordinator or the owner's grill session).
- What the gate script does (V `tools/didle-gate-check.sh`): MET = every listed glob matches a file and each match holds the marker line; PARTIAL = files exist without the marker or a glob has no match; MISSING = no file. Exit 1 only when channel is stable and some gate is MISSING; PARTIAL exits 0 with a warning. The release workflow runs the same script and stops on exit 1 (V `.github/workflows/didle-release.yml` line 352). The script has no waiver state.
- Recommended way to record a waiver so the table stays honest (S): add one waiver file per waived gate, `docs/probes/waiver-<gate>-0.1.7-2026-12-11.md`, carrying the quoted decision and the line `GATE <id>: WAIVED`; in `release/gates.json` point that gate's `files` at the waiver file (plus any real evidence files), set `marker` to `^GATE <id>: (MET|WAIVED)` and prefix the title with `WAIVED:`. The script then prints MET for a gate whose own title says WAIVED, and the release notes say the same. Cheaper alternative without a gates.json edit: commit an evidence file with no marker line, which reads PARTIAL and exits 0 (V script logic); it is less visible, so the explicit form is preferred. Either way the owner makes the commit, the agent does not (brief).

## 1. Per gate

| gate | state tonight (U for the night's runs) | waiver needed? | mechanism |
|---|---|---|---|
| G1 Andariel table | MISSING. Six Sorceress runs on engine e882f88b were killed at the window end; their ledgers are Unverified, no valid row; Paladin never started | Yes | waiver file plus gates.json edit (section 2) |
| G2 Linux 8 h soak | PARTIAL. rc-bound run C file is MET (V `docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md` exists); the `linux-soak-0.1.6-standin-*` glob has no file because stand-in E aborted at 6 h on the h6 Blood Raven tripwire | Yes, but only for the stand-in half | narrow `files` to the rc-bound glob (the commands doc offers exactly this) and add a waiver file for the stand-in |
| G3 Mac 8 h soak | DONE on prep3: evidence file `docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md` ends `GATE G3: WAIVED` (tool line PARTIAL quoted above it; gate reads MET). Earlier state: no file. Run C PASS (shipped config, parks cleanly, the ADR 0037 item 1 pass). Stand-in F aborted at 4 h (merc tripwire, already waived 2026-12-10, V `docs/probes/mac-soak-runG-2026-12-10.md`), G aborted at 6 h (h6) | Stand-in half waived (done); C half is real evidence | evidence file above; no separate waiver file |
| G5 update drill, real client | MISSING. The stand-in drill is PARTIAL by its own header (V `docs/probes/update-drill-standin-2026-12-10.md`). The real drill needs the 0.1.6 rc published as a pre-release first and is the owner's | No. Owner decision 2026-12-11: G5 stays a HARD gate | the owner runs the real drill and commits `docs/probes/update-drill-real-<date>.md` with `GATE G5: MET` |

G4, G6, G7, G8: MET (V, brief v2 and gate table). G7 is MET on a synthetic save only (V `docs/probes/baal-unlock-faithful-2026-12-10.md`); that caveat is already in the notes.

### Waiver wording (plain language, for the waiver files, the commit message and the notes)

**G1.** "G1 WAIVED for 0.1.7 by the owner, 2026-12-11. The Andariel table has no valid rows: on engine e882f88b the night's six Sorceress runs were cut off at the end of the lab window and carry no verified ledger, and no Paladin run started. The stable build has therefore not shown an earned Andariel kill. Earlier earned runs on the lab path (not the packaged app) reached her in smaller counts and killed her, but they did not use this exact engine and run setup. The fix and a proper table are planned for 0.1.8."

**G2.** "G2 stand-in half WAIVED for 0.1.7 by the owner, 2026-12-11. The Linux soak of the exact bundle (run C) parked cleanly and is recorded as MET. The stand-in run E, which plays the part of an active player, stopped at 6 hours because the hero had not killed Blood Raven yet (it was at level 11). That is a bot defect, not a crash, a memory or a disk problem. The fix goes to 0.1.8."

**G3.** "G3 stand-in half WAIVED for 0.1.7 by the owner, 2026-12-11. The Mac soak of the shipped bundle (run C, 48 of 48 samples, 9 of 9 checks) parked cleanly. The stand-in run (D) stopped at sample 36 of 48 because the hero had not killed Blood Raven (clvl 11). The fix goes to 0.1.8." (This is the wording now in the evidence file.)

**G5 (NOT waived).** Owner decision 2026-12-11: the owner runs the real update drill before the cut. No waiver wording is needed; if that changes, the earlier draft was: "G5 WAIVED for 0.1.7 by the owner. The update from a real 0.1.5 install to a published release has not been run on a real machine; the offline and stand-in drills passed."

## 2. G1 in depth: is a waiver acceptable?

Facts (V unless marked): G1 is the headline gate of ADR 0037 item 2 ("8 of 10 per class"). The rc and the 0.1.7 code are the same bytes (ADR 0037 item 5), so the table is the only evidence that an earned hero can finish Act 1 on the shipped engine. Recert rows start at a fresh clvl 1 with no kit, so a MET is the strong claim (V brief v2 section 1). The owner chose to run "as is" and word honestly. The two earlier earned Act 2 runs never reached Andariel (a tapper harness bug; V brief v2). Tonight no row is valid (U). The stand-in runs E and G (V h6diag) are a second warning: the rc hero reaches Blood Raven at clvl 9 and fails to kill her in about 12 attempts across runs E (5) and G (7), none killed; run F killed her on its first attempt (V h6diag table). A hero that cannot reliably clear Blood Raven is unlikely to show 8 of 10 Andariel kills without help (S, a judgement, no model behind it).

ADR 0037 does not forbid a waiver, but it names no waiver, and v1 decision 1 said "no 7-of-10 fallback, do not waive" (V brief v2 step 2). Waiving G1 reverses that line; only the owner can, and the quote must say so.

| option | what it means | for | against |
|---|---|---|---|
| (a) Waive G1, ship 0.1.7 stable | The stable label ships with the Andariel claim "not shown" in the notes (wording in section 1 and 3). | Matches the owner's 2026-12-11 decision. The code is the rc unchanged, so nothing new ships; the notes already say progress is not proven; the update path for users on the rc and 0.1.5 gets its stable pointer; the fix is queued for 0.1.8. | A stable build whose headline gate is waived and whose stand-ins failed twice. Stable installs see 0.1.7 as a normal update and may take it as endorsed. The honesty cost sits entirely in the wording; if a user reads only the version number it is overstated. |
| (b) Delay 0.1.7 | Wait for a valid G1 table (and the h6 fix). | Keeps the gate meaning something. | Sorceress alone yields about 4 of 10 valid runs per night (S, v1), so MET is no earlier than the night of 12-12 for Sorceress, and Paladin has not started (U). Several nights, plus a bot change that changes the soaked commit, which breaks ADR 0037 item 5 (evidence bound to 1767faa24 and cfg bfaf8094fdc6 no longer carries over) and sends the cut back through soaks. The decision of 2026-12-11 already chose against this. |
| (c) Ship the same bytes as a second rc (0.1.7-rc, channel rc, prerelease) | Same files, rc label, notes unchanged in substance. | Nothing is claimed that is not shown; the gates stay meaningful; stable users are not moved. | The rc has been out already (0.1.6) and is the build the evidence is about, so a second rc adds no new evidence and spends a version and a sequence number; stable users stay on 0.1.5 with the known update gaps (0.1.5 has no auto-update, 0.1.4 reinstall). Contradicts the owner decision. |

**Recommendation: (a), with conditions.** It is the owner's decision and the risk is the label, not the code. Make it honest: (1) the G1 waiver wording above in `docs/releases/0.1.7.md` Release gates section, the commit message and a waiver file; (2) the Known limits text in section 3, including "no earned Andariel kill has been shown"; (3) keep the Supported classes line (Paladin and Sorceress only). If the owner is uncomfortable with the stable label for a build that has not shown an earned kill, (c) is the honest fallback; (b) is not recommended. This is a judgement (S), not a finding.

## 3. Text for `docs/releases/0.1.7.md`, Known limits and Release gates

Replace the "Release gates (honest status)" bullets for G1, G2, G3, G5 and add the items below to Known limits. The owner or the cut agent pastes them on the release branch; they are drafts.

Release gates section (waived lines):

- G1 Andariel table: WAIVED by the owner on 2026-12-11. No valid table exists for this build. This stable build has not shown an earned Andariel kill; earlier lab-path earned runs (Paladin 9 of 9, Sorceress 4 of 4 and 5 of 5) are not the packaged app. Waiver file: `docs/probes/waiver-G1-0.1.7-2026-12-11.md`.
- G2 Linux soak: the exact bundle parked cleanly (MET, stand-in not claimed); the stand-in half is WAIVED, see Known limits.
- G3 Mac soak: the shipped bundle parked cleanly (run C, 48 of 48 samples, all 9 checks); the stand-in half is WAIVED, see Known limits. Evidence: `docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md`.
- G5 update drill on a real client: a hard gate, run by the owner; PENDING until `docs/probes/update-drill-real-*.md` exists with `GATE G5: MET`. Never claim it before.

Known limits (add):

- **Blood Raven can stop your hero.** In our overnight test runs, a hero played by a stand-in player reached Blood Raven at level 9 and then failed to kill her for hours, in two of three long runs; the third killed her in 16 seconds. When the fight goes badly the hero leaves by town portal and tries again later, but those retries are not counted, so it can loop through potion shopping, a gold shortage and another attempt. Another hero gave up and trained elsewhere until it was too late for our test window. If your hero seems stuck near Blood Raven in the Burial Grounds, it is not frozen: raise its level, stock potions and gold, or help it by hand. Fix planned for 0.1.8. (S: from `docs/probes/soak-h6-blood-raven-2026-12-11.md` and `standin-soaks-h6-stall-2026-12-11.md`.)
- **No earned run has shown an Andariel kill for this build.** The Andariel table (8 of 10 fresh heroes per class) was not completed, and its gate is waived. Heroes that start from nothing and earn everything from play (no starting kit, no gold, no merc) may not reliably reach Andariel yet; the earned runs we ran never got that far (U for the night's rows).
- **Earned heroes are poor.** A fresh hero with no kit buys potions and revives with gold it does not have; our earned runs ran out of gold and stalled in Act 2 because the test player kept redoing an optional quest (a test-harness bug, fixed on a held branch and not in this build; `docs/research/earned-hero-broke-2026-12-10.md`). Expect to tend gold, gear and potions yourself.
- **The free Rogue is not claimed automatically here.** In one Mac stand-in run (F), the hero killed Blood Raven but never took the free Rogue mercenary afterwards, so it played without a merc. The notes above say the free Rogue is automatic; in this build treat it as a claim you may have to make yourself (U: probable bot gap, cause not proven). Mercenary handling is being redesigned (player-managed first; planned after 0.1.8).
- **Unverified gates:** G1 (Andariel table), the stand-in halves of G2 and G3 (progression) are waived, and G5 (real update drill) is a hard gate still pending until the owner's drill. Soaks of this exact bundle show the hero parks cleanly and does not crash; they do not show progression. No Windows 8 h soak exists (a smoke run passed).

Also fix, as v1 decision 7 and the checklist already say: lines 25, 38 and 91 of the release notes to the faithful-synthetic Baal wording. The current Release gates section of the draft (V, release branch tip d82b5d046) still lists G2 as MET "with a stand-in player" at run C; reword so the stand-in is not claimed to pass.

## 4. Commands, in order (from the commands doc, adjusted for waivers)

Nothing here was run. Shorthand: `M=~/code/d2lod-wt/main-night`, `R=~/code/d2lod-wt/cut017d`.

```
# 0. facts first
cd $M && tools/morning.sh                      # read-only status
# 1. Mac C evidence: DONE on prep3 (docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md, ends GATE G3: WAIVED); skip. Historic command:
cd $M && TRIP_MERC_GRACE_S=999999 tools/macsoak-gate-evidence.sh ~/.cache/g3prep/final/run-C ~/.cache/g3prep/final/run-G \
  > $R/docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md       # then read it; if it says PARTIAL because of G, edit nothing in the GATE line
# 2. waiver files (section 1 wording) for G1 and G2 only; G3 has none (the evidence file carries the waiver), on the release branch
cd $R && git status --short                    # only the new files
$EDITOR docs/probes/waiver-G1-0.1.7-2026-12-11.md docs/probes/waiver-G2-0.1.7-2026-12-11.md   # each ends with: GATE <id>: WAIVED
# 3. release/gates.json: G1 and G2 as in section 0; G2 files narrowed to the rc-bound glob + waiver; G3 already points at the evidence file; G5 stays as is
$EDITOR release/gates.json docs/releases/0.1.7.md      # section 3 text; keep config_hash bfaf8094fdc6
git add docs/probes release/gates.json docs/releases/0.1.7.md
git -c user.name=<owner> -c user.email=<owner email> commit    # message QUOTES the decision: "owner decision 2026-12-11: stable 0.1.7 ships with a written waiver of G1 and the stand-in halves of G2 and G3; fix in 0.1.8"
# 4. checks
git diff --stat didle-v0.1.6..HEAD -- . ':!docs' ':!backlog' ':!CHANGELOG.md'     # workflow, gates.json, release.json, gate scripts only
go run ./cmd/effcfg --app --check                       # config bfaf8094fdc6
tools/didle-release-meta.sh didle-v0.1.7 --dry-run      # channel=stable prerelease=false seq=8
tools/didle-gate-check.sh didle-v0.1.7                  # exit 0; the waived gates print MET with WAIVED in the title, or PARTIAL
# 5. G5 (HARD gate, owner decision): publish the 0.1.6 rc pre-release and run the real drill, then add docs/probes/update-drill-real-<date>.md with GATE G5: MET
# 6. tag, push, release (owner only)
git tag didle-v0.1.7 HEAD
git push origin release/0.1.7-prep4 didle-v0.1.7
# optional: Actions, didle-release, Run workflow, tag=didle-v0.1.7, dry_run=true
# approve the `sign` environment after reading the job summary; read the draft (SHA256SUMS, MANIFEST.json.sig, assets); Publish
# 7. normal PR on main: release.json 0.1.7 seq 8 stable, docs/releases/0.1.7.md, the waiver files
# 8. say "go" for the post-pin queue: w-tapskip first, then the eight Group 1 branches in held order, plus the Blood Raven cancel-classification fix (card h6stall option B) as the first 0.1.8 item
```

The release branch is never queued for the merge queue. Steps 3 and 6 are the owner's (waiver, tag, push, sign, publish).

## 5. Decisions for the owner in the morning

1. **G1: confirm option (a)** (waive, ship stable with the wording in section 1), or switch to (c) a second rc. Say so in the commit message.
2. **G5:** decided: hard gate. Publish the 0.1.6 rc pre-release and run the drill on a real 0.1.5 client before the tag.
3. **G2 and G3 stand-in halves:** decided: waived (C counts as the 8 h shipped soak under ADR 0037 item 1; the stand-in runs are waived).
4. **Notes on the merc and the free Rogue:** keep the current "free Rogue after Blood Raven is automatic" line in the agency contract, or replace it with the Known limits text above (rec: replace, since F contradicts it).
5. **0.1.8 first item:** approve the Blood Raven fix (count the bot's own safety exits as failed attempts) as the first branch after the cut.
