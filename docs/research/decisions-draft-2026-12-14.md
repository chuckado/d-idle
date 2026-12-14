# Owner decisions 2026-12-13/14: proposed text for the decision record

> status: APPLIED 2026-12-14 (owner popup approved all four parts; card decisions-apply: index lines in docs/decisions.md, ADRs 0039 to 0043 as proposed (A to E), AGENTS.md blocks, stale fixes except rows 6, 10 and the THIRD_PARTY count, which stay open). Original wording follows; the ADR numbers here were placeholders. Agents may not write `docs/adr/*`, `GLOSSARY.md` or `docs/decisions.md`; the owner or coordinator applies sections 1 to 3 and the stale-line fixes of section 4. Source tags: V = read in a repo file or a decision memory (named), U = inference by the drafter. Sources: the decision memories `d2-project-review-decisions-2026-12-14`, `d2-hash-pin-hold-019`, `d2-ui-principles-adoption`, `d2-ui-bundle-id`, `d2-lab-security-decisions-2026-12-13` (verbatim owner popups, V), `docs/research/project-review-2026-12-14.md` section 2 and B.5/B.6 (V), ADR 0036, ADR 0038, `docs/decisions.md` (V).

Naming note (U): the "Current truth" block says "G1 and G2 are retired names (ADR 0013)", yet `release/gates.json:9` defines a release gate `G1` (Andariel earned kill rate, shipping engine). The index lines below say "release gate G1 (`release/gates.json`)" so the two are not confused; the coordinator may rename it.

## 1. Index lines for `docs/decisions.md`

Format copied from the existing dated lines (`- date (owner, ...): text`). Two bullets for the Current truth block are marked CT; the rest go into the dated list.

1. - 2026-12-14 (owner, popup, no ADR; [review](project-review-2026-12-14.md) decision 1): two-week order: earned Act 1 on the shipping engine (both classes, 8 of 10, zero setup writes), then one real tester evening, then earned Act 2 to Duriel once Act 1 reads 5 of 10, then the away digest and next-unlock chip, then process changes. (CT: add as a bullet "Order of work, next two weeks".)
2. - 2026-12-14 (owner, popup, no ADR; review decision 2; refines [ADR 0037](../adr/0037-release-gates-and-night-window.md)): release gate G1 (`release/gates.json`, earned Andariel kill rate on the shipping engine) is reduced to 5 of 10 for 0.1.9 and 8 of 10 after.
3. - 2026-12-14 (owner, popup, no ADR; review decision 7): freeze list adopted as written: no new Act 3 to 5 quest chains, no third class (the Barbarian 0.1.9 card included), no more cheated Act 2 drills as progress evidence, no more video or codec work, no non-blocker UI polish, no verification-of-verification docs, decomp out of the coordinator's queue. Idle agents go to the Verify column and earned-Act-1 work.
4. - 2026-12-14 (owner, popup, no ADR; review decision 9): coordinator session cap: hard stop at 300 turns or 6 hours, enforced by a hook, with a handoff file.
5. - 2026-12-14 (owner, popup, no ADR; review decision 3): gear on an untended hero stays as is, the player only ([ADR 0036](../adr/0036-idle-vs-play-balance.md) item 2 and the 2026-11-10 gear decision unchanged); no "better piece waiting" alert and no default rule were chosen.
6. - 2026-12-14 (owner, popup, [ADR 0039 proposed](#adr-b-quest-auto-start-unlock); review decision 4; amends ADR 0036 item 5): quest auto-start unlocks at the Andariel kill on Normal (was Baal on Normal).
7. - 2026-12-14 (owner, popup, [ADR 0040 proposed](#adr-c-play-time-cap-ab); review decision 5; refines ADR 0036 item 6): play-time cap A/B in the tester evening, 60 minutes against 8 to 12 hours; default 8 to 12 hours for testers; the knob stays.
8. - 2026-12-14 (owner, popup, [ADR 0041 proposed](#adr-d-softcore-boss-room-reflex); review decision 6; applies [ADR 0035](../adr/0035-one-system-mode-keyed-variables.md)): softcore boss-room reflex: potion, then town portal, then accept the death; save-and-exit only with neither; keyed by mode, hardcore keeps today's rule.
9. - 2026-12-14 (owner, popup, no ADR; review decision 8): decomp and upstream work is its own lane with its own budget and agents, outside the coordinator's queue and attention.
10. - 2026-12-14 (owner, popup, no ADR; review decision 10): hot files (`ui/lib/app.dart`, `ui/lib/panels/vault.dart`, `ui/lib/panels/video_panel.dart`, `internal/bot/goal.go`): one integrator branch per hot file per day, other agents send patches to it; splitting the files comes later as cards.
11. - 2026-12-14 (owner, popup, no ADR; review decision 11): the 427 cards in Verify get one sweep relabelling them "merged, not verified live", then a daily merge budget tied to the column: no new code branch while Verify grows.
12. - 2026-12-14 (owner, popup, no ADR; review decision 12): the first outside tester is the owner only, for now, with a written session record; no outside tester yet.
13. - 2026-12-14 (owner, popup, no ADR; review decision 13): model routing table B.5 adopted (Haiku searches and mechanical, Sonnet coding, Opus singly for hard design, security and bugs after Sonnet fails twice, Fable narrow independent reviews on the owner's word, no default-model spawns, Opus agents never fan out without asking).
14. - 2026-12-14 (owner, popup, no ADR; review decision 14): red-fix lane (`redfix-ops`, merged 2026-12-13): one more independent Fable read of the final diff.
15. - 2026-12-14 (owner, popup, [ADR 0036 amendment proposed](#adr-a-free-rogue-auto-claim); review decision 15, branch `agent/earned-rogue`): an untended hero claims the free Rogue (Blood Raven reward) automatically; paid hire and revive stay player-managed (`merc.auto` 0); auto-revive stays an earned unlock at the Andariel kill.
16. - 2026-12-13 (owner, popup, [ADR 0042 proposed](#adr-e-ui-cpu-gate-with-video); amends [ADR 0038](../adr/0038-flutter-second-toolchain.md) item 6): UI CPU gate is 10 % of one core without live video and 25 % while the live video plays; RSS 250 MB unchanged; frame-rate cap stays at native 25 fps or more, video keeps playing unfocused.
17. - 2026-12-13 (owner, popup, no ADR; memory `d2-hash-pin-hold-019`): hold the release pin: `release/gates.json` and `tools/night-precheck.sh` stay at config hash bfaf8094fdc6 (the 0.1.8 evidence) until the 0.1.9 cut; main's plan hash is c39c1d973780 after the Act 2 Sanctuary gate; at the cut, re-pin after the Act 2 reruns and a soak. Do not re-pin early, do not revert the gate.
18. - 2026-12-13 (owner, popup, no ADR; memory `d2-ui-bundle-id`): the Flutter app bundle identifier is `com.didle.ui` (no longer provisional). Signing and notarization stay an owner step.
19. - 2026-12-13 (owner, popup, no ADR; memory `d2-ui-principles-adoption`): the eight UI design principles are adopted after the audit ([audit](ui-principles-audit-2026-12-13.md)); cheap audit fixes now (contrast, rarity second cue, bundled fonts, scoped rebuilds); why-line, away, return and unlocks panels after the RC; the watch-only stream/phone layout later as its own card; which rules become CI tripwires is open. DESIGN.md waits for the owner/grill session.
20. - 2026-12-13 (owner, popup, no ADR; same memory): Live view hero is the video first, status line under it.
21. - 2026-12-13 (owner, popups, no ADR; memory `d2-lab-security-decisions-2026-12-13`): lab ssh keys get no passphrases for now (revisit if the agent box leaves the LAN); the lab Mac mini keeps one admin account (known risk, the sandbox is the boundary); the Mac application firewall goes ON (owner runs the command); the MCP keys' `from=` is pinned to the agent box address with a DHCP reservation, so a changed address breaks them until `authorized_keys` is edited.

Drafter note (U): the brief lists "owner token root-owned" as a decision; the five memory files do not state it. Line 21 therefore keeps it as a flagged question, not a fact.

## 2. Draft ADR text

Numbers 0039 to 0042 are placeholders: the coordinator assigns the real ones (U: 0038 is the last on this tree, V `ls docs/adr`). Layout copied from ADR 0036 and 0038 (front matter, Source, Context, Decision Outcome, Consequences). All are `status: proposed`.

### ADR A: Free Rogue auto-claim

```
---
status: proposed
date: 2026-12-14
decision-makers: user
---
# 0036a: The free Rogue is claimed by the untended hero

Source: owner popup 2026-12-14 on the whole-project review, decision 15 (V, memory d2-project-review-decisions-2026-12-14). Amends ADR 0036 item 1's reading as implemented by card mercplayer (2026-12-10).

## Context
- ADR 0036 item 1 lists "the free Rogue from Blood Raven (the game hands her over)" as always automatic (V docs/adr/0036).
- Card mercplayer (owner, 2026-12-10) made the mercenary the player's until Andariel: `release/features.json` feature `merc-care` says the bot does not claim, hire or revive by itself, and `docs/watch-api.md` row `merc_hire` offers "Take her" with `merc.auto` 0 (V).
- The review found the two disagree. The owner chose the ADR 0036 reading for the free Rogue only.

## Decision Outcome
1. An untended hero claims the free Rogue by itself once Blood Raven is dead on Normal and no merc was seen: it is a quest reward the hero plays.
2. Paid mercenary hiring and every revive stay player-managed. `merc.auto` 0 still governs them; `POST /api/merc/revive` keeps working.
3. Auto-revive stays an earned unlock at the first Andariel kill on Normal (hero) or on 3 heroes (account), as today.

## Consequences
- Implementation is on branch agent/earned-rogue (V memory); the `merc_hire` row no longer shows the free Rogue as on offer after Blood Raven (U).
- Docs and `release/features.json` need the stale-line fixes of section 4 of the draft.
- Amends: ADR 0036 item 1 (clarified), the 2026-12-10 mercplayer note.
```

### ADR B: Quest auto-start unlock

```
---
status: proposed
date: 2026-12-14
decision-makers: user
---
# 0036b: Quest auto-start unlocks at the Andariel kill on Normal

Source: owner popup 2026-12-14, review decision 4 (V, memory d2-project-review-decisions-2026-12-14).

## Context
ADR 0036 item 5 earns quest auto-start; the shipped rung is Baal killed on Normal (V docs/automation-unlocks.md:10, release/features.json `auto-quests`). The review judged that rung too late: a hero that stalls in Act 1 never gets it (U).

## Decision Outcome
1. Quest auto-start (`auto_quests`: `quests.autoAll` 1, `quests.autoGapMin` 10, `quests.autoDayCap` 24) unlocks when the hero kills Andariel on Normal. The account scope is the same feat counting 3 heroes, as before.
2. The Act 3 to 4 hop exception (autoStart policy `firstKill`, 2026-12-10) is unchanged.

## Consequences
- Amends the Baal gate of ADR 0036 item 5 for this one automation; auto-equip keeps Baal on Nightmare; vault tidy keeps its placeholder rung.
- Less early tapping, one reward fewer at the tail (V review row 4).
- Code: the rung in `internal/plandata/unlocks-*.json`; data, not a Go literal (AGENTS.md "Build flexibility"). Docs: automation-unlocks.md and features.json (section 4).
```

### ADR C: Play-time cap A/B

```
---
status: proposed
date: 2026-12-14
decision-makers: user
---
# 0036c: Play-time cap, A/B in the tester evening

Source: owner popup 2026-12-14, review decision 5 (V).

## Context
ADR 0036 item 6: one clock from the last player action, 60 minutes, then the hero parks in town. The expert view in the review calls the overnight haul the hook (J in the review); a long cap weakens the check-in.

## Decision Outcome
1. The first tester evening runs an A/B: cap 60 minutes against 8 to 12 hours.
2. The default for testers is 8 to 12 hours.
3. The knob stays; the cap stays a knob, not a constant. Mode-keyed values are allowed (ADR 0035).
4. The 2026-12-10 line that the parked hint names the next quest is unchanged.

## Consequences
- Refines ADR 0036 item 6 and its tuning trigger ("the cap value (1 h) ... tuned from human playtests"): this is that playtest.
- The written session record (decision 12) must say which arm each evening used (U).
- A 60-minute default for non-testers is not decided here (U: the packaged app keeps today's value until the A/B reads).
```

### ADR D: Softcore boss-room reflex

```
---
status: proposed
date: 2026-12-14
decision-makers: user
---
# 0035a: Softcore boss-room reflex: potion, portal, then accept the death

Source: owner popup 2026-12-14, review decision 6 (V). Applies ADR 0035 (one system, mode-keyed variables).

## Context
In a boss room the bot saves and exits when in danger. In softcore that loses the attempt with no gain; death is inevitable and cheap there (memory d2-death-is-inevitable, U cited by the memory's "Related" line).

## Decision Outcome
1. Softcore: at the boss-room danger point drink a potion, then take the town portal, then accept the death. Save-and-exit only when the hero has neither a potion nor a portal.
2. The rule is a mode-keyed row in the existing reflex table. Hardcore keeps the current rule unchanged. No second routing system.

## Consequences
- More deaths per hour, fewer lost attempts (V review row 6).
- Test on two modes (AGENTS.md "Build flexibility"): softcore with and without potion or portal, and hardcore unchanged.
- Docs: docs/bot.md reflex lane (U which section).
```

### ADR E: UI CPU gate with video

```
---
status: proposed
date: 2026-12-13
decision-makers: user
---
# 0038a: UI CPU gate while the live video plays

Source: owner popup 2026-12-13 (V, memory d2-ui-principles-adoption, section "CPU gate decision"). Amends ADR 0038 item 6.

## Context
ADR 0038 item 6 gates idle CPU and unfocused CPU at 10 % of a core. The real-game window run measured the video at 38 % focused and 50 % unfocused (software libjpeg decode), because the 10 % gate predates the video view (V memory).

## Decision Outcome
1. CPU gate is 10 % of one core without live video and 25 % while the live video plays. RSS stays at 250 MB or less.
2. The video frame rate stays at native 25 fps or more; the video keeps playing unfocused.
3. Optimisation continues on branch agent/uivideocpu (scaled JPEG decode, unfocused cost). H.264 hardware decode is a post-RC option (docs/research/video-transport-spike-2026-12-13.md).

## Consequences
- `ui/tools/gates.sh` needs a "video playing" scenario with the 25 % limit (U: today's header says 10 % for both, V ui/tools/gates.sh:5).
- Tension with the freeze list (no more video or codec work): the CPU optimisation is a gate fix for an existing feature, not new codec work (U; owner to confirm).
```

## 3. Proposed AGENTS.md additions

Placement names a heading that exists in AGENTS.md (V). Wording copies existing style.

**3.1 Model routing.** Place a new section `## Model routing` after `## Memory limits`. (docs/agents/rules-short.md already carries a table with a Fable-on-request row; this makes it binding; B.5 adds "no default-model spawns".)

```
## Model routing
- Every launch names its model; no spawn on the default model.
- Haiku: searches, log reads, status, mechanical edits and running a given command.
- Sonnet: implementation, bot fixes, probes, most docs.
- Opus: singly, for merge-risk and security review, hard design, and a bug Sonnet failed twice. Opus agents never fan out without the owner's word.
- Fable: only when the owner asks, for whole-project or narrow independent reviews.
- An expert consultation (d2-sme) lists the files it read; an answer with no reads is tagged J and is not cited as fact.
```

**3.2 Hot-file integrator.** Place under `## Ownership, exclusive resources, tasks`, as a new bullet at its end.

```
- Hot files have one integrator per day: `ui/lib/app.dart`, `ui/lib/panels/vault.dart`, `ui/lib/panels/video_panel.dart`, `internal/bot/goal.go` (list proposed to live in `docs/hotfiles.txt`, which does not exist yet: V `ls docs`). At most one open branch owns a hot file; any other agent whose change touches it puts the change in its report as a patch and the integrator applies it. Splitting these files is a card, not a side effect.
```

**3.3 Freeze list.** Place as a new section `## Freeze (owner, 2026-12-14)` after `## Build flexibility`. Lifted by the owner only.

```
## Freeze (owner, 2026-12-14; lifted only by the owner)
No new Act 3 to 5 quest chains. No third class (the Barbarian 0.1.9 card included). No more cheated Act 2 drills as progress evidence. No more video or codec work (CPU fixes of the existing video view are gate fixes, not codec work). No non-blocker UI polish. No verification-of-verification docs. Decomp and upstream run in their own lane, outside the coordinator's queue. When idle, work the Verify column and the earned Act 1 cards.
```

**3.4 Windows rule.** Place in `## Where you work`, after the Go version bullet.

```
- Windows: a test that asserts Unix file modes, Unix paths or symlink behaviour needs a `runtime.GOOS` guard (skip or branch). Before reporting done, run `GOOS=windows go vet ./cmd/didlebundle ./internal/didleupdate` plus every package those two import (list them with `go list -deps`); a Windows-only vet failure is a red main on the Windows build.
```

**3.5 No `--no-verify`, no pkill/killall.** Existing text (V): AGENTS.md "Cleanup" already says "Never use `pkill`/`killall`, and never `kill` pids you did not start." No rule on `--no-verify` exists in AGENTS.md or `docs/agents/rules-short.md` (V grep: no hit). Proposed bullet for `## Where you work`, next to the commit rules:

```
- Never bypass hooks or checks: no `git commit --no-verify`, no `--no-gpg-sign`, no editing the hook or preflight scripts to pass. A failing hook is a finding for the report.
```

The pkill/killall rule needs no change; if the owner wants one line in the same place, copy: "Never use `pkill`/`killall`; stop only what you started through `tools/agentrun.sh`." (already the meaning of the Cleanup bullet).

**3.6 Earned-evidence rule.** Place under `## The live games`, after the CRUTCH RULE bullet.

```
- EARNED EVIDENCE: a cheated or setup-written lab hero is mechanics evidence only (does X load, does the probe run). A release, a gate reading or a claim of play progress needs an earned run on the shipping engine (zero writes after the start, `writes after start: 0`). A CHEATED row is named a regression test in its result line. A behaviour change to play is Done only with an earned or zero-write run; otherwise its result says "merged, not verified live".
```

**3.7 Session cap handoff note.** Place at the end of `## Where you work`. The cap itself applies to the coordinator; agents need only the handoff duty.

```
- Coordinator sessions stop at 300 turns or 6 hours, whichever comes first (a hook refuses new subagent launches past the limit). The last act of a session is the handoff file: open decisions, running agents with branches, red items. An agent that finds a handoff file reads it first; the file replaces the old session's history.
```

## 4. Stale statements

Checked on origin/main at the time of drafting (V: read each line). Do not edit from this card; each fix belongs to the card that owns the file.

| # | File:line | Says now | Proposed replacement |
|---|---|---|---|
| 1 | `release/features.json:13` (`merc-care`) | title: "the bot does not claim, hire or revive him by itself; after the first Andariel kill ... it claims the free Rogue and revives him" | "Mercenary: the hero claims the free Rogue after Blood Raven by itself; hiring and reviving are yours until the first Andariel kill on Normal (hero) or on 3 heroes (account), after which the bot also revives him within a share of the gold held". Notes: add "owner 2026-12-14, ADR 0036 amendment" |
| 2 | `docs/watch-api.md:35` (row `merc_hire`) | "the free Rogue is on offer (merc.auto 0); action: Take her (`POST /api/merc/claim`)" | "a paid hire is on offer (merc.auto 0); the free Rogue is claimed by the bot after Blood Raven; `POST /api/merc/claim` stays for a player who wants it earlier (U: check the code of branch agent/earned-rogue for what the row still shows)" |
| 3 | `docs/merc-revive.md:23` | "`POST /api/merc/claim {}` ...: the player's order for Kashya's free Rogue; 409 unless Blood Raven is dead on Normal and no merc was seen ... With `merc.auto` 0 the bot revives only on `POST /api/merc/revive`" | Keep the revive half. First half: "the free Rogue is claimed by the bot itself once Blood Raven is dead on Normal (owner 2026-12-14); this route remains for an explicit claim" |
| 4 | `docs/watch.md:82` | "`GET /api/config` carries `contract` ("1.5")" | `contract` ("1.7") (V `internal/watch/apiadd_test.go:42` and `events_resume_test.go:171` assert 1.7). Lines 85 and `docs/watch-api.md:110,112` name 1.5 as the version that ADDED `channel`; that is history, not stale |
| 5 | `docs/ui-rc.md:27` (row 15) | "Gates ...: idle and unfocused CPU <= 10 %, RSS <= 250 MB; DONE V on fixture data" | "idle and unfocused CPU <= 10 % without video, <= 25 % while the live video plays (owner 2026-12-13), RSS <= 250 MB; the video number is measured at 38 % focused and 50 % unfocused before agent/uivideocpu". Status stays PARTLY until the video scenario passes |
| 6 | `ui/tools/gates.sh:5` and ADR 0038 item 6 (and its index line `docs/decisions.md:221`) | CPU gate 10 % for focused and unfocused with no video exception | Proposed ADR E above; the script header follows the card that owns `ui/tools` |
| 7 | `docs/ui-rc.md:22` (row 10) | already "`com.didle.ui`, owner decision 2026-12-13" | no change (V). Only check that `docs/ui-rc.md` has no other "provisional" for the id: grep found none |
| 8 | `release/features.json:11` (`auto-quests` notes) and `docs/automation-unlocks.md:10` | "unlocked by Baal killed on Normal" | "unlocked by Andariel killed on Normal (hero) or on 3 heroes (account)" after ADR B; also check the same rung wording in docs/questboard.md (U: not read) |
| 9 | `THIRD_PARTY.md:16` | "`ui/pubspec.lock` (24 hosted, 2026-12-12)" | the lock now has about 57 hosted entries (V `grep -c hosted ui/pubspec.lock`: 57) and `ui/pubspec.yaml:12-17` pins `media_kit` 1.2.6 and `media_kit_libs_macos_video` 1.1.4 (libmpv and FFmpeg, LGPL build); refresh the count, the "6 runtime packages" claim at line 17 and the native-libs row. The legal reading is the owner's |
| 10 | `docs/ui-rc.md` rows 16 and 20 | row 16 "pub packages ... rows already"; row 20 "Decode and render of a real game picture: U" | refresh together with item 9 and the real-game window run (U: the run result is in the ui reports, not read here) |
| 11 | `release/gates.json:3`, `tools/night-precheck.sh:12` | hash bfaf8094fdc6 | NOT stale: the owner holds the pin to 0.1.9 (index line 17). Do not "fix" the night-precheck mismatch |
| 12 | `docs/knobs.md` | generated | not edited; regenerate if `merc.auto` or `quests.*` descriptions change |

Also (U, not read): `docs/gear-policy.md`, `docs/standalone-quickstart.md` and `docs/questboard.md` may repeat the Baal rung or the "bot does not claim" wording; a `grep -rn "Baal killed on Normal\|does not claim" docs release` by the fixing card finds them.

## 5. Open points for the owner

- Which of ADR A to E become ADR files, and their numbers (A and B amend ADR 0036; D applies 0035; E amends 0038).
- Whether decision 5 (gear) deserves its own index line, since it records "no change" (V: it was a popup answer).
- "Owner token root-owned" (brief) is not in the memory files; supply the text (index line 21).
- The review also asks 12 (first tester) "owner's call" with a date; none recorded.
