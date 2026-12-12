# 0.1.7 cut: owner final steps (2026-12-11)

> status: owner checklist, docs only; nothing here has been run on the real tag. Companions: [commands](cut-0.1.7-commands-2026-12-10.md). The local release branch is `release/0.1.7-prep4` in `~/code/d2lod-wt/cut017d` (never queued, never pushed by an agent). Tags: V = printed by a dry run on the branch, U = not run.

State on the branch (V, dry run 2026-12-11): G1 MET (WAIVED), G2 MET (WAIVED), G3 MET (real run C evidence, file ends GATE G3: WAIVED), G4 MET, G5 MISSING until the owner's drill, G6-G8 MET. `effcfg --app --check` prints config `bfaf8094fdc6`; `didle-release-meta.sh didle-v0.1.7 --dry-run` prints channel=stable prerelease=false seq=8. Open item: no `mac-soak-0.1.6-*` run C evidence file exists (the local cache holds partial logs only); G3 is MET through the waiver file alone, so fetch run C with `MAC_LABRUN_HOST=<mac worker> tools/macsoak-gate-evidence.sh --fetch` and commit it if you want the C result recorded as a file.

1. Read `docs/releases/0.1.7.md` on the branch and remove the first line (the HTML comment "OWNER APPROVES WORDING") when the wording is approved.
2. Run the real update drill (G5): publish the 0.1.6 rc as a pre-release, update a real 0.1.5 install, then commit `docs/probes/update-drill-real-<date>.md` ending with the line `GATE G5: MET`.
3. Check the branch:
```
cd ~/code/d2lod-wt/cut017d
git status --short                     # empty
git add docs/probes docs/releases && git commit   # the drill file and the approved notes; message quotes the 2026-12-11 waiver decision
go run ./cmd/effcfg --app --check      # config bfaf8094fdc6
tools/didle-release-meta.sh didle-v0.1.7 --dry-run    # stable, prerelease=false, seq=8
tools/didle-gate-check.sh didle-v0.1.7                # must exit 0
```
4. Tag and push (owner only): `git tag didle-v0.1.7 HEAD && git push origin release/0.1.7-prep4 didle-v0.1.7`. The tag push starts the didle-release workflow.
5. Optional dry run first: Actions, didle-release, Run workflow, tag `didle-v0.1.7`, dry_run true.
6. Approve the `sign` environment after reading the job summary; read the draft release (SHA256SUMS, MANIFEST.json.sig, assets).
7. Publish the draft release.
8. Open the main PR from a normal worktree off origin/main: `release/release.json` to version 0.1.7, seq 8, channel stable; add `docs/releases/0.1.7.md`, the three `docs/probes/waiver-G*-0.1.7-2026-12-11.md` files, the `release/gates.json` edits and the drill file. Queue it as a normal branch.
9. Post-cut: say "go" for the post-pin queue (w-tapskip first, then the Group 1 branches, plus the Blood Raven cancel-classification fix as the first 0.1.8 item).
