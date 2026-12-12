# 0.1.7 stable cut: owner checklist (2026-12-11)

> status: owner checklist, docs only; nothing here was run, tagged or pushed by the agent that wrote it. Supersedes the order in [final steps](cut-0.1.7-final-steps-2026-12-11.md) and the command lists of [waivers](cut-0.1.7-waivers-2026-12-11.md) and [commands](cut-0.1.7-commands-2026-12-10.md). Drill details: [update-drill-neo.md](update-drill-neo.md). Tags: V = read in the named file or git object this session, U = not run. Cards 62300.

## State (V)

- Stable 0.1.7 = the 0.1.6 rc contents (tag `didle-v0.1.6` = commit `1767faa24`, config hash `bfaf8094fdc6`, published as a pre-release). Owner decisions 2026-12-11: G1 WAIVED with a plain note in the notes; G2 and G3 stand-in halves WAIVED; G5 (update drill on a real client, 0.1.5 to 0.1.6 through the real feed) stays a HARD gate and you run it.
- Release branch `release/0.1.7-prep4` (local, never pushed), tip `81d0b5e5d`. Gate table there: G1 MET (WAIVED), G2 MET (WAIVED), G3 MET (real run C evidence, file ends GATE G3: WAIVED), G4 MET, G5 MISSING until the owner's drill, G6-G8 MET. G3 has real run C evidence (48 of 48 samples, 9 of 9 criteria) in `docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md`, which ends `GATE G3: WAIVED` because the tool prints PARTIAL (it wants the stand-in run too); the gate reads MET.
- Why prep4 (V): `release/0.1.7-prep3` (`c28e7b594`) was rebased onto current main by mistake (1500 commits and 232 cmd/internal files past the tag), so it is not the rc bytes and the soak, G3 and G1 evidence would not describe it. `release/0.1.7-prep2` and `release/0.1.7-prep4` stay on the tag `didle-v0.1.6` (`1767faa24`): `git diff --stat didle-v0.1.6..release/0.1.7-prep4` lists only release.json, CHANGELOG, notes, waiver, gate and evidence files, release tooling and docs, no cmd/ or internal/ file. prep4 = prep2 plus one prose commit that fixes the stale CHANGELOG gate wording. Use prep4 in worktree `cut017d`; prep2 (`cut017`) and prep3 (`cut017c`) are kept but not to be tagged.
- G5 is the only blocker. Everything below is in the fewest steps: drill, one message to an agent, then your gates.

## 1. The drill on the Neo (you, reversible: it only touches the test install)

1. Install 0.1.5 into `~/Library/Application Support/d.idle/bundle`, start it once so a hero exists, quit it.
2. Edit `~/Library/Application Support/d.idle/bundle/data/didle.json` so it has `"update_channel": "rc"`.
3. Check the 0.1.6 rc is published on the real feed as a pre-release (the check finds nothing otherwise). It was published per the 2026-12-11 decision; if you are not sure, look at the release page before step 4.
4. In Terminal, paste this whole block (one go; it writes `~/didle-update-drill.txt` and prints it; do not edit the `@@` lines). It stops once: start d.idle, wait until its page loads, quit it, press Enter. Copied unchanged from `update-drill-neo.md`:

```sh
B="$HOME/Library/Application Support/d.idle/bundle"; D="$B/data"; O="$HOME/didle-update-drill.txt"
sums() { ( cd "$D" && { find save -type f | sort; ls instances/*/active-char didle.json; } | while IFS= read -r f; do shasum "$f"; done ); }
{
echo "@@ platform"; sw_vers 2>/dev/null | tr '\n' ' '; uname -m
echo "@@ version-before"; "$B/didle" --version
echo "@@ channel"; grep update_channel "$D/didle.json"
echo "@@ shasum-before"; sums
echo "@@ check"; "$B/didle" --update --check
echo "@@ update"; printf 'y\n' | "$B/didle" --update
echo "@@ pause"; echo "start d.idle now, wait until its page loads, quit it, then press Enter" >&2; read -r _ < /dev/tty
echo "@@ version-after-update"; "$B/didle" --version
echo "@@ shasum-after-update"; sums
echo "@@ rollback"; "$B/didle" --rollback
echo "@@ version-after-rollback"; "$B/didle" --version
echo "@@ shasum-after-rollback"; sums
echo "done: now send $O" >&2
} 2>&1 | tee "$O"
```

5. Send the contents of `~/didle-update-drill.txt` to the agent (section 2, step A). Optional afterwards: `"$B/didle" --clean-update` deletes the kept 0.1.5 copy.

If the drill shows a problem, stop here and go to section 5.

## 2. After the drill: ordered steps

`R` = the release worktree (`cut017d`, branch `release/0.1.7-prep4`), `M` = a checkout of main (the evidence tool is on main, not on the rc-based release branch; V `morning-0.1.7-checklist-2026-12-11.md` line 7).

| # | Step | Who | Reversible? |
|---|---|---|---|
| A | Send the paste to an agent with: "Turn this into the G5 evidence on release/0.1.7-prep4 and update the notes." The agent runs `cd $M && tools/updatedrill-evidence.sh <the paste file> --host macos --date 2026-12-11 --out-dir $R/docs/probes` (V: writes `update-drill-real-<date>-macos.md`, exit 0 only for MET; it masks `token=` links and the home user name). Expected: file ends `GATE G5: MET`. If it says `GATE G5: PARTIAL` with a FAIL list, do not tag (section 5). | you send, agent runs | yes (a file) |
| B | Agent edits `docs/releases/0.1.7.md` in `$R` for the drill result: the G5 bullet in Release gates (now MET, name the drill file, remove "PENDING"), the status line's PENDING wording, and the Known limits sentence "The in-app update between two published releases has not been run on a real machine" (now it has; keep the stand-in note). The agent does not remove the OWNER APPROVES WORDING comment. | agent | yes |
| C | Read the wording in section 3. When you approve, delete line 1 of `$R/docs/releases/0.1.7.md` (the comment `OWNER APPROVES WORDING`). | you | yes |
| D | Commit the evidence and notes: `cd $R && git add docs/probes docs/releases && git commit` (message quotes the 2026-12-11 decision: "owner decision 2026-12-11: stable 0.1.7 ships with a written waiver of G1 and the stand-in halves of G2 and G3; G5 drill run MET"). Agent may do this if you say so. | you or agent | yes (local) |
| E | Checks, all in `$R`. `git status --short` (empty); `go run ./cmd/effcfg --app --check` (expect config `bfaf8094fdc6`); `tools/didle-release-meta.sh didle-v0.1.7 --dry-run` (expect `channel=stable prerelease=false seq=8`); `tools/didle-gate-check.sh didle-v0.1.7` (expect exit 0 and all eight gates MET, G1 and G2 with WAIVED in the title, G5 now MET). | agent or you | yes (read only) |
| F | Tag and push, `$R`: `git tag didle-v0.1.7 HEAD && git push origin release/0.1.7-prep4 didle-v0.1.7`. The tag push starts the didle-release workflow. Owner only (admin bypass of the tag rule). | you | Partly: the tag and branch can be deleted, but the workflow starts at once and a wrong tag is untidy (U). Last easy exit before publishing. |
| G | Optional dry run first: Actions, didle-release, Run workflow, tag `didle-v0.1.7`, dry_run true. | you | yes (nothing is published) |
| H | The workflow stops at the `sign` environment: read the job summary, then approve. Read the draft release: SHA256SUMS, MANIFEST.json.sig, all assets. Reject instead of approving if anything is off. | you | Approving is not undoable (the manifest gets signed) but the result is still a private draft (U). |
| I | Publish the draft release. | you | NO in effect: once public, update checks can see it; unpublishing back to draft does not recall what clients already fetched (U). Final gate. |
| J | Main PR from a normal worktree off origin/main: `release/release.json` to version 0.1.7, seq 8, channel stable; add `docs/releases/0.1.7.md`, the three waiver-or-evidence probe files (`waiver-G1-0.1.7-2026-12-11.md`, `waiver-G2-0.1.7-2026-12-11.md`, `mac-soak-0.1.6-rc-bound-2026-12-11.md`), the `release/gates.json` edits and the drill file. Queue it as a normal branch (the release branch itself is never queued). Do this after I, so main never points at an unpublished release. | agent builds, merge queue merges | yes (revert) |
| K | Say "go" for the post-pin queue: w-tapskip first, then the Group 1 branches, plus the Blood Raven cancel-classification fix as the first 0.1.8 item. | you | n/a |

## 3. Release notes wording to approve (V: `docs/releases/0.1.7.md` on `release/0.1.7-prep4`, line 1 is the `OWNER APPROVES WORDING` comment)

The whole draft is in that file; the parts that carry the waivers are below in full. Everything else in the draft is the 0.1.6 rc description restated for the stable label (see "About this release").

**About this release.** "**This is the stable build of 0.1.6.** The program, the game engine and the data are the 0.1.6 release candidate unchanged; only the version (0.1.7), the update sequence number (8), the channel (stable) and these notes changed."

**Release gates (honest status).**

- G1 Andariel table: WAIVED by the owner on 2026-12-11. No valid table exists for this build. This stable build has not shown an earned Andariel kill; earlier lab-path earned runs (Paladin 9 of 9, Sorceress 4 of 4 and 5 of 5) are not the packaged app. Waiver file: `docs/probes/waiver-G1-0.1.7-2026-12-11.md`.
- G2 Linux soak: the exact bundle parked cleanly (MET, docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md; it does not show progression). The stand-in half is WAIVED, see Known limits (`docs/probes/waiver-G2-0.1.7-2026-12-11.md`).
- G3 Mac soak: the shipped bundle parked cleanly (run C, no crash, bounded memory, clean stop); the stand-in half is WAIVED, see Known limits (`docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md`).
- G4 Windows smoke, exact bundle: MET (docs/probes/windows-smoke-0.1.6-2026-12-10.md).
- G5 update drill on a real client: PENDING, needs `docs/probes/update-drill-real-*.md` with `GATE G5: MET`; not waived. (Step B changes this bullet to MET after the drill.)
- G7 Baal kill detection: MET on game-faithful synthetic saves (docs/probes/baal-unlock-faithful-2026-12-10.md), not on a real kill.
- G6 offline release tests and G8 these notes: present.

**Known limits (waiver-related items, in full).**

- **Supported classes: Paladin and Sorceress.** The Andariel table covers only those two. Other classes (Amazon, Barbarian, Necromancer, Druid, Assassin) are not tested for this release and may not clear Act 1. No Andariel table exists for this build (gate G1 is waived, see Release gates); the numbers in the 0.1.6 notes stand: lab-path earned runs only (Paladin 9 of 9, Sorceress 4 of 4 and 5 of 5 Andariel kills), not the packaged app.
- **The hero's progress through the acts is not proven by this release.** Tend your hero: gear and quests wait for you.
- **Soak coverage:** the Linux soak of the exact 0.1.6 bundle is recorded with a stand-in player (docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md, V; the hero parks by design, so it shows stability, not progression). The Mac soak of the shipped bundle (run C) parked cleanly; the stand-in Mac runs did not finish (waived, see below).
- **Blood Raven can stop your hero.** In our overnight test runs, a hero played by a stand-in player reached Blood Raven at level 9 and then failed to kill her for hours, in two of three long runs; the third killed her in 16 seconds. When the fight goes badly the hero leaves by town portal and tries again later, but those retries are not counted, so it can loop through potion shopping, a gold shortage and another attempt. Another hero gave up and trained elsewhere until it was too late for our test window. If your hero seems stuck near Blood Raven in the Burial Grounds, it is not frozen: raise its level, stock potions and gold, or help it by hand. Fix planned for 0.1.8.
- **No earned run has shown an Andariel kill for this build.** The Andariel table (8 of 10 fresh heroes per class) was not completed, and its gate is waived. Heroes that start from nothing and earn everything from play (no starting kit, no gold, no merc) may not reliably reach Andariel yet.
- **Earned heroes are poor.** A fresh hero with no kit buys potions and revives with gold it does not have; our earned runs ran out of gold and stalled in Act 2 because the test player kept redoing an optional quest (a test-harness bug, fixed on a held branch and not in this build). Expect to tend gold, gear and potions yourself.
- **The free Rogue is not claimed automatically here.** In one Mac stand-in run the hero killed Blood Raven but never took the free Rogue mercenary afterwards, so it played without a merc. Treat the free Rogue as a claim you may have to make yourself. Mercenary handling is being redesigned (player-managed first).
- **Waived gates:** G1 (Andariel table) and the stand-in halves of G2 and G3 (progression) are waived by the owner (2026-12-11). Soaks of this exact bundle show the hero parks cleanly and does not crash; they do not show progression. No Windows 8 h soak exists (a smoke run passed).
- Baal kill detection is verified on game-faithful synthetic saves only; the bot's restart into Nightmare after Baal does not work yet. The in-app update between two published releases has not been run on a real machine (offline drill: docs/probes/update-drill-0.1.5-to-0.1.6-2026-12-10.md). (Step B rewrites this sentence once the drill file exists.)

Judgement calls to look at (S): the stable label on a build whose headline gate is waived is carried only by this wording; if you want it softer or harder, change the G1 bullet and the "No earned run" bullet, nowhere else.

## 4. Gate table you should see at step E

| gate | expected |
|---|---|
| G1 | MET (title starts WAIVED) |
| G2 | MET (title starts WAIVED) |
| G3 | MET (file ends `GATE G3: WAIVED`) |
| G4, G6, G7, G8 | MET |
| G5 | MET (was MISSING; only the drill moves it) |

Any MISSING makes `didle-gate-check.sh` exit 1 and the workflow refuses a stable tag (V `didle-release.yml`, per the waivers doc).

## 5. If the drill fails

Do not tag. The 0.1.6 rc stays a pre-release and 0.1.7 is not cut; nothing was pushed, so there is nothing to undo on the feed or on main. Send the drill paste and the FAIL list to an agent: if the parser only disagrees on wording of the real client's lines, the parser is adjusted (U: the real wording is from the test harness, not a real run); if the update or rollback really failed, that is a product bug to fix on main, which changes the soaked commit and so needs a new rc (ADR 0037 item 5) rather than a 0.1.7 on the same bytes. The alternative of waiving G5 was offered and refused on 2026-12-11; changing that is your decision, quoted in the commit and the notes.
