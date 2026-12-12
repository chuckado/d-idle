# Owner brief: cut stable 0.1.7 (2026-12-10, for the morning of 12-11)

> status: superseded for the morning by [v2](cut-0.1.7-owner-brief-v2-2026-12-10.md) (G1 meaning, harness-bug finding, mercs, upstream). Sections 1 to 5 below still hold unless v2 says otherwise.

> status: decision page, docs only, nothing run by the author. Tags: V = read in the named file on origin/main this session, S = derived, U = unverified or estimate. Classic 1.14d. Times EST. Sources: [commands](cut-0.1.7-commands-2026-12-10.md) (CMD), [evidence collection](cut-0.1.7-evidence-collection-2026-12-10.md) (ECOL), [rehearsal](cut-0.1.7-rehearsal-2026-12-10.md), [ADR 0037](../adr/0037-release-gates-and-night-window.md), `release/gates.json` (GJ), [rc vs main diff](../probes/rc-vs-main-engine-diff-2026-12-10.md) (DIFF), [cfgorder/placerwire](../probes/cfgorder-placerwire-andariel-2026-12-10.md) (CFG), [G1 readiness](../probes/andariel-gate-readiness-2026-12-10.md) (G1R), [coordinator handoff](coordinator-handoff-2026-12-10.md) (HO). Live G-state lines live in the coordinator's ready queue (not in the repo); the state below is from CMD/ECOL/HO and may be a few hours old.

Stable 0.1.7 = the 0.1.6 rc contents, only version, seq 8, channel and notes changed (V ADR 0037 item 5). Evidence is bound to bot `1767faa24`, config hash `bfaf8094fdc6`, bundle sha `997cf512...` (Linux), `9860ced3...` (Mac). The gate script reads evidence from the TAG's own tree, so every evidence file must be committed on `release/0.1.7-prep` before the tag (V CMD).

## 1. Gate table

MET = every glob matches a file and every match holds the marker at column 0; PARTIAL = files exist without the marker; MISSING = no file (V GJ note). A `GATE Gn: PARTIAL` line keeps the gate PARTIAL.

| Gate | State at last check | Produced by, when | Marker and pass rule | What PARTIAL would mean |
|---|---|---|---|---|
| G1 Andariel | MISSING (V CMD) | `andyrecert.sh drain` on the worker host, window 00:00 to 08:15; report `andyrecert.py report --ledger ...` writes `docs/probes/andariel-table-e882f88b-*.md`. Night 1 yields about 4 of 10 Sorceress runs, so MET is no earlier than about 08:30 on 12-12 (S ECOL 2, G1R 8) | `^GATE G1: MET`. 10 valid Earned runs per class, at least 8 kills each, engine pin e882f88b, writes after start 0. Paladin and Sorceress only (V ECOL 2) | Fewer than 10 valid runs ("INCOMPLETE") or 7 or fewer kills in a class. No 7-of-10 rule exists (V ECOL 2, G1R 7) |
| G2 Linux soak | PARTIAL (V CMD): rc-bound file is MET, stand-in file absent | rc-bound `linux-soak-0.1.6-rc-bound-2026-12-10.md` done. Stand-in run E: `linuxsoak-gate-evidence.sh` after about 08:15 on 12-11, writes `linux-soak-0.1.6-standin-2026-12-11.md` | `^GATE G2: MET` in BOTH globs (V GJ). Stand-in: 8 h, 48 of 48 samples, clean stop, no TRIPWIRE, clvl at least 14, binding equals the rc (V ECOL 3) | Clvl under 14, a tripwire, or binding lines not equal to the rc. Run E runs main's code, not the rc (S DIFF) |
| G3 Mac soak | MISSING in the tag tree; run C PASS 1-9 (V HO) | `macsoak-gate-evidence.sh` on run C and run F, after F ends 01:37 on 12-11; writes `mac-soak-0.1.6-rc-bound-2026-12-11.md` | `^GATE G3: MET`. C parks cleanly, F a full 8 h run with no tripwire; both bound to sha `9860ced3...` (V ECOL 4) | F not finished at write time, or a binding mismatch. Soaked tarball differing from the notarized dmg means a re-soak (V ECOL 4) |
| G4 Windows smoke | MET (V `windows-smoke-0.1.6-2026-12-10.md`, 30 of 30, 0 deaths) | done | `^GATE G4: MET`. The 8 h Windows soak is not a gate (V ADR 0037 item 2) | not applicable now |
| G5 Update drill | MISSING; stand-in drills PARTIAL by their own headers (V ECOL 5) | You, on a real client; evidence file hand-written from your pasted output (no generator): `update-drill-real-linux-2026-12-11.md` | `^GATE G5: MET`: real 0.1.5 client updates to the new version through the real feed or the draft, data hashes equal, rollback ok | Any assertion misses, or the drill ran against a loopback only |
| G6 Release files | MET (offline tests) | done | no marker needed | n/a |
| G7 Baal unlock | MET (V `baal-unlock-faithful-2026-12-10.md`) | done | `^GATE G7: MET`, synthetic game-faithful saves only | n/a. The restart into Nightmare is NOT verified (B1/B2, held for 0.1.8) |
| G8 Notes | MET (`docs/releases/0.1.7.md`) | done; lines 25, 38, 91 of the draft still say "U: Baal detection not checked" and need the faithful-synthetic wording (V HO) | file exists | n/a |

## 2. Decisions for you (recommendation each)

1. **G1 7-of-10.** No recorded fallback; ADR 0037 and GJ say 8 of 10 only, and the promote doc lists 7 as "does NOT meet" (V ECOL 2). A 7 writes PARTIAL, so it needs an explicit owner waiver in the commit message and `docs/releases/0.1.7.md`. Rec: do not lower the line after seeing data (V G1R 7: 7 of 10 is within noise of 8). If one class is short, either wait for 0.1.8 or ship the rc only, and never claim the short class in the notes. Also confirm once that the gate counts Earned, not strict Verified (U G1R 2).
2. **Linux stand-in soak (run E) for G2.** Run E uses main-night code, 41 shipped paths differ from the rc (V DIFF). Every difference is comment, text, tooling or code the soak may reach only after Act 1 (Act 3 hop, Arcane pads, vault placer). Rec: accept it as the stand-in progression evidence, but say in the file and in the notes that it ran main, not the rc. The stability half is already carried by rc-bound run C (MET, V). Alternative: reduce the G2 `files` list to the rc-bound glob (CMD allows this as a waiver) and treat E as extra.
3. **rc-bound Linux soak alone (partial) for G2.** Run D (rc, stand-in) was cut at 4 h by a tripwire (clvl 9 vs the h4 floor) and "does not count as an 8 h stand-in" (V rc-bound doc). The h4 floor is record-only by ADR 0037 item 4 (a coordinator choice you may overrule). Rec: C plus E is enough; C alone is thin only if you want progression evidence on the rc bytes.
4. **Mac run F for G3.** F is the stand-in on the rc bundle (replaces aborted D); C already passed on the rc (V HO). Rec: count C plus F; if F is not finished or fails only the progression pace, C alone satisfies the owner rule of 2026-12-10 (parks cleanly) and you may waive F with the quote.
5. **G5 is circular.** 0.1.6 is still a draft, so no real feed has it (V ECOL 5). Choose one: (a) Publish the 0.1.6 rc pre-release now and run the real 0.1.5 to 0.1.6 drill; (b) waive G5 and run the drill after publishing 0.1.7. Rec: (a) if you accept shipping the rc to testers first, since it is also the better test; else (b).
6. **Digest policy.** `ship_digest_blocking` is false: a mismatch only warns (V GJ, owner decision 2026-12-10). The release branch lacks the digest tool; main's digest differs from the rc (96788aa88162 vs 074b695315be, V DIFF). Rec: keep report-only for 0.1.7.
7. **Notes honesty.** Do not claim the bot restarts into Nightmare after Baal (V G7 file). Claim only "Baal kill detected from the save and the Nightmare gate unlocked, verified on game-faithful synthetic saves". Rec: fix lines 25, 38, 91 of the notes before the tag.
8. **What "stable = rc contents" means for evidence.** Evidence run on the rc bytes (G4, G2 run C, G3 runs C and F, G7 tests at the rc) is exact. G1 (Andariel) and G2 run E ran main, with the same config hash but 41 paths differing. The honest claim (V DIFF): "differs from the rc only in files that cannot affect an Andariel kill, with exceptions cfgorder and placerwire", and CFG shows those two are identical on the recert rows (effcfg output byte-identical, vault placer unreachable in a measured run). Not claimable: byte-identical engine, or rc-equivalent soak coverage after Act 1. Rec: accept G1 with that wording.

## 3. Your commands (V CMD, section 7 of ECOL; run only after the gate check exits 0 or you have waived)

```
cd ~/code/d2lod-wt/cut017 && git status --short                  # empty
tools/didle-gate-check.sh didle-v0.1.7                           # exit 0 (no MISSING)
go run ./cmd/effcfg --app --check                                # config bfaf8094fdc6
tools/didle-release-meta.sh didle-v0.1.7 --dry-run               # channel=stable prerelease=false seq=8
git tag didle-v0.1.7 HEAD
git push origin release/0.1.7-prep didle-v0.1.7                  # starts the didle-release workflow
# optional: Actions, didle-release, Run workflow, tag=didle-v0.1.7, dry_run=true
# Mac job: approve the `sign` environment after reading the job summary
# read the draft (SHA256SUMS, MANIFEST.json.sig, assets), then Publish
# then a normal PR: main release.json 0.1.7 seq 8 stable + docs/releases/0.1.7.md
```
Mac run: `MAC_LABRUN_HOST=<mac worker> STANDIN_RUN=F tools/macsoak-gate-evidence.sh --fetch` after 01:37 (an agent normally does this). A waiver is a `release/gates.json` edit on the branch with your decision quoted in the commit message and in `docs/releases/0.1.7.md`. The release branch is never queued for the merge queue (V CMD).

## 4. Go / no-go by morning scenario

| Scenario | Action |
|---|---|
| All MET (G1 may need 12-12) | Run section 3 in order; tag only after the check exits 0. |
| One PARTIAL, not G1 (G2 or G3) | Read the reason line. Pace-only shortfall: waive with a quote (decisions 2 to 4) or rerun the soak (8 h, next night). Binding mismatch or tripwire for stability: do not waive; rerun. |
| G1 PARTIAL, both classes at least 8 kills but runs INCOMPLETE | Wait for night 2 (the table needs 10 valid runs; MET about 08:30 on 12-12). Do not tag on a partial table. |
| G1 PARTIAL, a class at 7 or fewer | No fallback exists. Either wait for 0.1.8 (read each miss first: a route bug vs a fight loss, G1R 7), or waive, which defeats the gate; rec: do not waive. |
| G5 MISSING only | Decision 5: Publish 0.1.6 rc and drill now, or waive and drill after publish. |
| Several MISSING at 12-12 | No-go this week; section 5. |

## 5. If you wait for 0.1.8 instead (S, U for exact costs)

- Held branches opener1 (hash 4a71d1a0e2b3) and andyarms (hash 31f25e7f3dc8) change the config hash and invalidate ALL hash-bound evidence (G1 to G5) for any release that includes them (V ADR 0037 item 5, HO). Folding them in means redoing G1, G2, G3, G5 on new bytes: about 2 nights for G1 plus an 8 h soak per OS (S).
- Waiting does not cost the evidence collected for 0.1.6 rc bytes while the rc stays the cut; it only keeps stable unreleased and testers on the rc.
- The rc 0.1.6 stays the latest public build; Group 1 Go-only fixes ride 0.1.8 either way (V HO).
