# Kolbot-SoloPlay issue tracker: stalls, loops and deaths (card spissues, TASK-2006, register row P002)

> status: current (2026-12-12). Reading note only; no code from the source is copied, everything is paraphrased. The source is GPL-3.0 (V, `gh api repos/blizzhackers/kolbot-SoloPlay`, license field), so it is ideas only. All facts are about the JavaScript bot on 1.14d-era D2BS unless marked.

Tags: V = fetched and read this session with `gh` (issue or PR number given); S = snippet or earlier note; U = unverified.

## 0. What was read and what was not

- V: `gh issue list -R blizzhackers/kolbot-SoloPlay --state all --limit 400` returned 39 issues on 2026-12-12 (13 open). Round 2 read 38 of them (`reading-round2-2026-12-05.md` section 1, S for this note); #136 was filed on the day of this read.
- V: this session re-read bodies and comments of #66, #86, #87, #77, #48, #30, #136 and the merged fix PRs #125 (title, body, diff) and #81 (title, body, file list).
- Not read: attachments (the #86 log file), the other fix commits of the `restructuring` branch (several closed issues were "fixed" by moving branches, with no commit named), and the repository source itself. Fix commits for #66, #56, #64, #26, #31, #50, #34 are not linked from the issues (V: no cross-referenced PR or commit in their timelines), so what the author changed there is U.

## 1. Stall, loop and death classes by cause

| Class | Issues | Cause as reported | Author fix | Reachable by our bot? |
|---|---|---|---|---|
| Event pause never resumed | #94, #72 | On a world event (a boss walking in Hell) the tools thread paused the main script, went to town, then sent the "hunt" order to a script file that no longer existed; the order was dropped without error and the character stood in town until the game timed out (V, PR #125 body) | PR #125 (merged 2026-11-15): when the hunt option is on, add game time and send the order to the running main script without pausing it; the old pause-and-wait stays when the hunt option is off (V, PR #125 diff) | In spirit yes. Not the event itself (offline, no world events), but any state where one component pauses another and a second component must resume it. Fix shape worth copying as a rule: a pause needs an owner and a resume deadline |
| Silent message drop | #94 (root cause) | Message sent to a script that is not running returns false and nothing checks it (V, PR #125 body) | Not generic; fixed by changing the target | Yes as a class: our own command channels must treat "no receiver" as an error, not a no-op |
| Town round trip loop | #86 | Every character goes to town for the merc check and chores, returns by portal, goes again at once; merc alive, inventory not full; restart fixes it for a while (V, #86 body and comments; log attached, not read) | None: open since 2026-03, author asked for logs, no answer after the log (V) | Yes: card 2253 (no-progress watchdog) already covers it. Test: count town visits per N game seconds without a kill, loot or quest step |
| Exception inside the attack step | #66 | Classic Sorceress clvl 18 Normal, an undefined list in the attack code mid-fight on the way to Andariel; bot logs "teleporting to town, new max gametime" and stalls (V, #66 body) | Closed by upgrading to the `restructuring` branch of both repos, no code change named (V, #66 comments) | Yes as a class: an error in the attack step must end in a safe town return, then continue; card 2253 |
| Failed clear then idle | #87 (Act 4 Grand Vizier, party play, Hell-era) | A sorceress fails to clear the vizier, ends the path, teleports somewhere and stands still. Same user had a fix by "catch code" earlier, it came back (V, #87 body, first 600 chars) | Closed the same day by the reporter, no fix named (V) | Weak for us (Act 4, party). The class "clear failed, fall through to idle" is the same as the two rows above |
| Respec or build detection off by one | #136 (filed 2026-12-12, open) | The final-build check for a Javazon requires more than 1 hard point in Plague Javelin, but the skill order only gives the 1 prerequisite point, so the build is never seen as active and the bot falls back to the leveling build (V, #136 body) | Reporter proposes a one-line comparison change; not merged | Yes as a data rule: "build is active" checks must be tested against the build's own skill order (our plan table should have a test that a finished plan satisfies its own completion predicate) |
| Module load order | #75 (closed 2025-06) | `MercData is not defined`: loading build files alphabetically pulled in a file that read the merc module before it was loaded (V, PR #81 body) | PR #81: import the merc module early, by name (V, PR #81 files and body) | No (JS import order); the lesson is only that init order bugs surface as undefined reads |
| Item pickup and stash flood | #56, #64, #34 | Runeword build files made the bot pick up every wand and shield base until stash and inventory were full | Fixed on the `restructuring` branch, commit not linked (S, round 2; U for the change) | Yes: junk-base pickup tied to recipes (round 2 row) |
| Skill choice | #50 | Item-granted Meteor not used on a cold-immune boss in Nightmare (S, round 2) | Design choice, fixed skill values; reporter closed after discussion with 7 comments (V, count) | Yes: card 2254 |
| Mana idle | #31 | Low-level Necromancer waits for 1 mana before casting (S, round 2) | Not described | Yes: card 2254 |
| Hardcore dolls | #35 | Paladins die to exploding dolls in Durance of Hate 2 (S, round 2) | Open | Not for the Act 1 gate |
| Installation, branch, readme, language | #1, #8, #17, #21, #37, #44, #53, #63, #67, #70, #73, #78, #79 | wrong branch, stale copy, missing readme steps, non-English client | Answer: use matching branches, read the FAQ | No: one codebase |
| Not SoloPlay or not a defect | #30 (BO script posted to the wrong repo), #48 (how to lower minimum game time), #77 (high ping error on a WW Barbarian), #76 (death restarts quests, by design), #62 (the `players` command) | | | `players` (#62) is a known single-player drop and XP lever; whether our fork honours it is U |

## 2. Answers to the card questions

1. Which stalls, loops and deaths at clvl 1 to 30? Only one reported clvl 1 to 30 hang: #66 (clvl 18 Normal, a software error). #31 is a pace problem at low level. No issue reports a death to a boss at low level; the tracker is a poor source for what kills a leveling bot (V, whole list scanned by title; S for bodies read in round 2). Death avoidance prior art lives in `death-avoidance-prior-art-2026-12-07.md` instead.
2. What did the author change? The only fix with a readable diff is PR #125 (event pause). Everything else was "use the `restructuring` branch" or no answer (V). The author-side pattern: the main fix for stalls was an architecture change (event handling moved into background workers of the main script), then the leftover race (pause plus a message to a dead script) was fixed by a contributor, not the maintainer.
3. Which of those can our bot reach? Town loops, an exception in the attack step, a pause with no resume, and a silent no-receiver message, all as bug classes; build-completion predicates (#136) as a data test. Not reachable: world events, install, language.

## 3. What this changes in our cards (proposals only)

- Card 2253 (no-progress watchdog): add the pause-owner rule from #94 (any pause by one component has a resume deadline) and a silent-drop check for our own channels. U whether our code has such a pause; needs a read by the card owner.
- Test idea for the plan data owners: every build's "finished" predicate must hold after its own skill order is applied (#136). U whether we have it.
- No new card is created here (brief).

## 4. Proposed register changes (the register itself is not edited by this card)

- P002: read column V for issues (39 of 39, 13 open) and V for fix PRs #125 and #81; still not read: log attachments and the other branch commits. Owner spissues, card TASK-2006 stays. Relevance High stays but note "weak source for deaths".
- New rows found: none outside the repository. The upstream PR #125 author is a contributor (V), not a new source.
- Not read: see section 0.
