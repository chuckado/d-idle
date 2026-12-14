# Whole-project review: direction after the RC and how we work (2026-12-14)

> status: review, card projreview (TASK-74437), docs only. Asked by the owner (scope chosen 2026-12-14: direction after the RC, how we work; deep audit; short memo plus decision list; "nothing is fixed, challenge everything"). Written by an AI agent; the owner decides. Nothing here changes an ADR, the glossary or `docs/decisions.md`; proposed text is in section 2 and appendix B.6.
> Tags: **V** read or run this session (path or command named), **S** secondary (another doc's or agent's claim, not re-checked), **U** inference or judgement, **J** the Diablo II expert agent's veteran judgement. Tree: origin/main `81264f338`. No game, no lab slot, no Mac job was used. One Go check was run: `nice -n 19 go test -p 1 -short ./internal/questspec` (ok).

## 1. Memo

### Verdict

The project builds much faster than it proves, and the gap is now the main risk. The window app is a real release candidate and the queue merges about seventy branches a day, but the thing a first tester will actually do, start a fresh hero and leave it alone, has no passing evidence on the engine we ship:

- On the shipping engine, a fresh hero with zero setup writes has never killed Andariel in a recorded run: 0 kills in 11 Paladin attempts, and six Sorceress heroes that never reached the fight (V `docs/probes/g1-recert-meaning-2026-12-10.md`, `m4-act2-andariel-stall-2026-12-10.md`, `recert-stall-diagnosis-2026-12-11.md`). All 13 earned kills on record were on an older engine. Release gate G1 was waived for 0.1.7 and again for 0.1.8 (V `release/gates.json`, `docs/probes/waiver-G1-0.1.8-2026-12-12.md`).
- Every Act 2 result of 2026-12-13 is a CHEATED lab setup, and the combined review found that those setups hide real failures (every waypoint granted, plain `reach:N` drills) (V `docs/research/act2-combined-review-2026-12-13.md` H1, M3, M4, M7; `docs/probes/act2-integration-2026-12-13.md`).
- 427 cards sit in status Verify, 95 In Progress, 417 Proposed (V, count of `status:` in `backlog/tasks/`).
- In the last seven days the merged branches were about 68 UI, 46 decomp, 26 Act 2 and 27 `w-*` bot branches (V `git log --first-parent --grep='^Merge agent/'`, prefix count). The work that would close the earned gap was a small share.
- I found no record of a person other than the owner playing a build since the one-sentence session note of early November (U: absence of a record, not proof).

The premise "death is inevitable" is sound, and the bot does not yet follow it: the stalled heroes left the game to survive 222 to 790 times per run and died 0 to 4 times (V, same probes). The bot's failure mode today is the stall the owner said was wrong, not death.

### Top 5 recommendations (next two weeks, in this order)

1. **Earned Act 1 on the shipping engine, both classes.** Target: a fresh Paladin and a fresh Sorceress kill Andariel in at least 8 of 10 seeds, zero setup writes, packaged engine. The diagnosis already names the causes: 90 percent of gold spent on Minor potions, the farm picker collapsing to the poorest area, no Rogue hired, save-and-exit as the boss-room reflex. Effort: 4 to 6 behaviour cards and two or three night windows. Kill criterion: under 5 of 10 for either class after three night windows means stop tuning and take decisions 3 and 6 below (the design, not the knobs, is the blocker). The expert's estimate is 5 of 10 plausible in a week, 8 of 10 optimistic (J).
2. **One real tester evening.** The owner plus one or two outside people install the RC and let a fresh hero run for one evening, with a session record (time to first moving hero, taps, parks, deaths, one paragraph of what felt wrong). Needs the owner's notarization step and a first-run check on a clean machine. Effort: two to three agent days plus owner steps. Kill criterion: if a tester needs help to get from download to a moving hero within 15 minutes, all app feature work stops until that path is fixed.
3. **Earned Act 2 to Duriel, started only when item 1 reads 5 of 10 or better.** Fix H1, M3 and M4 of the Act 2 review first, then run from an earned Act 1 save. Kill criterion: no earned hero in Lut Gholein by the middle of week two means Act 2 moves to the following fortnight and item 1 keeps the slot.
4. **The two missing idle pieces: a "while you were away" digest and a visible next unlock.** Both experts' answers and ADR 0036's own parked list point at the same hole. Small (two or three cards) and independent of the bot work. Cut first if items 1 or 2 slip.
5. **Change how we work before the next big day** (section B): a hard cap on coordinator session length, one integrator per hot file, a daily merge budget tied to the Verify column, and model routing by task type. These are cheap and the evidence for each is measured.

### What to stop (until items 1 to 3 are met)

- New quest chains for Acts 3 to 5 and any third class (the Barbarian 0.1.9 card included).
- More CHEATED Act 2 drills as evidence of progress. They are fine as regression rows.
- Video and codec work: the CPU gate is met (H.264 15.0 percent against the 25 percent gate, V `docs/probes/ui-rc-final-2026-12-14.md`).
- UI polish that is not on the RC blocker list of `docs/ui-rc.md` section 4.
- New queue features beyond the reviewed red-fix lane.
- Verification docs about verification docs (V: `docs/probes/` of 2026-12-11 has a verification, a re-verification, a final verification and a follow-up for single findings).
- Decomp work inside the coordinator's queue (keep it in its own lane, decision 8).
- Pacts and ladder tiers above T3 as design work (J; no player has reached them).

## 2. Decision list (for popups)

| # | Question | Options | Recommendation | Cost or risk |
|---|---|---|---|---|
| 1 | Order of the next two weeks | (a) earned Act 1, tester evening, earned Act 2, digest, process (this memo); (b) keep the current mix; (c) product first, bot second | (a) | Acts 3 to 5 and new classes wait two weeks |
| 2 | Release gate G1 (Andariel, 8 of 10 earned, shipping engine) | (a) hard again from 0.1.9; (b) reduced 5 of 10 for 0.1.9, 8 of 10 after; (c) keep waiving | (b) | (a) may block 0.1.9 for a week or more; (c) ships a hero that stalls in Act 1 |
| 3 | Gear on an untended hero | (a) keep: player only until Baal on Nightmare; (b) a "better piece waiting" alert only; (c) a narrow default rule: plain upgrades of weapon, armor and shield by tier, everything else the player's; (d) auto-equip earned at the end of Act 2 | (b) now, (d) after the tester evening | (c) and (d) amend ADR 0036 and the 2026-11-10 gear decision; staying on (a) risks the tester seeing a stuck hero (J) |
| 4 | Quest auto-start unlock | (a) Baal on Normal (today); (b) Andariel on Normal; (c) after the first quest started by hand | (b) | Less early tapping, one less late reward; amends ADR 0036 |
| 5 | Play-time cap (60 minutes, then park) | (a) keep; (b) raise to 8 to 12 hours; (c) keep the cap but bank the time as safe farming with a digest; (d) a tester A/B of (a) against (b) | (d), default (b) for testers | (b) weakens the check-in; (a) removes the overnight haul that the expert calls the hook (J) |
| 6 | Boss-room reflex in softcore | (a) keep save-and-exit; (b) potion, then town portal, then accept the death; exit only with no potion and no portal | (b) | More deaths per hour, fewer lost attempts; needs the mode-keyed row so hardcore keeps (a) |
| 7 | Freeze list of section 1 | (a) adopt as written; (b) adopt without the UI line; (c) no freeze | (a) | Idle agents: point them at the Verify column |
| 8 | Decomp and upstream lane | (a) own lane, own budget, outside the coordinator's queue and attention; (b) pause two weeks; (c) as today | (a) | 35 upstream PRs merged, 4 open (V `gh pr list`): real value, zero effect on the tester build |
| 9 | Coordinator session length | (a) hard stop at 300 turns or 6 hours, enforced by a hook; (b) soft reminder; (c) as today | (a) | A handoff file every few hours; see B.2 for the measured cost of not doing it |
| 10 | Hot files (`ui/lib/app.dart`, vault and video panels, `internal/bot/goal.go`) | (a) one integrator branch per hot file per day, others send patches to it; (b) split the files first; (c) as today | (a) now, (b) as cards | Slower fan-out on UI days |
| 11 | The 427 cards in Verify | (a) daily merge budget: no new code branch while Verify grows; (b) one sweep that closes them as "merged, not verified live" with a label; (c) leave | (b) once, then (a) | (b) admits the debt in the open; (c) keeps a column nobody reads |
| 12 | First outside tester | name one or two people and a date this week; notarize, or accept the unsigned path with written steps | owner's call | Without a date item 2 does not happen |
| 13 | Model routing | adopt table B.5 | adopt | None measurable; removes the "default" spawns |
| 14 | Red-fix lane (`redfix-ops`) | merge after the reviewer's fixes are re-read by a second reader; or keep the manual merge | merge after a re-read | The first review found a Blocker (V `docs/research/merge-queue-review-2026-12-13.md`); the fixes are reported, not re-reviewed (S) |

Questions I could not ask and that change the answers: Who is the first tester and how patient are they? Is 0.1.9 dated? Is a monthly token budget a constraint or only a preference? Was the WebUI's shortfall anything besides video cost and layout (premise P3)?

## 3. Evidence appendix

### A. Direction

**A.1 Earned state (the centre of the verdict).**
- V `docs/probes/andariel-gate-readiness-2026-12-10.md`: best earned rate on any engine, Paladin 9 of 9 and Sorceress 4 of 4; measured on the shipping engine, 0 runs; gate-grade count 0 of 10.
- V `docs/probes/m4-act2-andariel-stall-2026-12-10.md`: two fresh Paladins, clvl 18, no merc, gold 22 and 26, 880 and 990 potions used, 3 and 8 Andariel attempts, her life never under 48 percent, 272 and 222 save-and-exit lines, deaths 4 and 0. Verdict there: a resource spiral.
- V `docs/probes/recert-stall-diagnosis-2026-12-11.md`: six Sorceress heroes ended at clvl 15 to 17 under a clvl 18 gate at 40 to 80 XP per virtual minute; about 90 percent of gold went to Minor potions; 550 to 790 "left the game to survive" lines per seed.
- V `git log --grep`: the gate level default was lowered to 11 on 2026-12-11 (deathrules R4) and the retry rule changed (R5). I found no earned result after those changes (U: absence).
- V ADR 0036 item 7: lab and earned runs put a stand-in in the player's seat (auto-equip by gear score, scripted taps, never parks). So even the earned numbers describe a hero the product's player does not get by default (see C).

**A.2 Act 2.** V `docs/probes/act2-integration-2026-12-13.md`: Paladin 10 of 12 rows green at 3 of 3 or 1 of 1, two at 2 of 3; Sorceress not covered (one row BLOCKED by setup, the rest not run). All CHEATED, Unverified. V the combined review: no Blocker, one High on waypoint hubs that kits with every waypoint cannot show, and the release config hash left behind. V `docs/process/coordinator-handoff-2026-12-11.md`: chain branches for Acts 3, 4 and 5 are merged as code (`w-act3`, `w-act4`, `w-act5`), so "not started" is true only of evidence.

**A.3 The app.** V `docs/probes/ui-rc-final-2026-12-14.md`: built and run on the lab Mac from main, real game picture, H.264 15.0 percent of a core (18.7 with the decoder helper), MJPEG 34.6 percent, RSS under 170 MB. Open: frames painted per second and latency not measured; the focused case not measured (a system dialog was in front); a hardened ad hoc signature makes the app unlaunchable and the Developer ID path is unproven; the overlay covers the game's life globe. V `docs/ui-rc.md`: notarization, licence reading and the font licence text are open; success paths of Sell, Equip, Identify, Repair and quest Start are U.

**A.4 Releases.** V `gh release list`: 0.1.7 Latest (2026-12-12), 0.1.8 pre-release (2026-12-12), 0.1.6 and 0.1.4 pre-release, 0.1.5 draft. V `release/gates.json`: for 0.1.8, G1 waived; G2, G3, G4 "not run for 0.1.8 yet".

**A.5 Expert consultations (three, the limit).** Each answer came back in under 25 seconds after one or two file reads, and most claims are J. Read them as a veteran's opinion, not as measurements.
- Progression (J unless marked): Act 1 plus Act 2 to Duriel on a fresh hero is the minimum for a first evening; Act 1 alone is a demo; Act 3 is not needed. Rank: earned runs first, a minimal farm loop second, Act 3 on lab setups only if earned is green by mid week two, a third class refused this fortnight (Barbarian cheapest if forced; Necromancer summoner hardest). A fresh hero that never changes gear is not viable through Act 2; attention is naturally asked at about clvl 15, 20, 25, at the Act 2 merc hire and before Duriel. Fresh Act 1 to Duriel: 6 to 10 hours for a competent human, 10 to 15 for a bot.
- Idle design (J): first evening fun, first week thin, first month a content wall; the hook is the return screen ordered by rarity; the 60 minute park removes the overnight haul; the Baal gates put the whole tester experience in the most manual stretch; deaths are right to accept in Normal, up to about one per hour in Act 2, and three deaths in a row at one boss is where the hero should stop and say why. Cut: Pacts and tiers above T3. Missing: the away digest and a next-unlock chip.
- Andariel stall (J, with V reads of the two probes): top three missing behaviours are XP and gold efficiency (the picker falls to the poorest area), potion economics (too many Minor potions, mana potions on a Paladin, no portal refill), and the free Rogue. Lowering the gate to 11 without fixing the kit trades a level stall for a death loop; gate on belt tier and a living merc, not on level alone. Save-and-exit is the wrong reflex in a boss room for an owner who accepts deaths. Caveat from me (U): this answer also proposed Frozen Orb and Greater Healing potions for a clvl 11 to 18 hero in Act 1 Normal, which I believe are not available there; treat its details as unchecked.

**A.6 Prior art (one search, weak).** Offline caps differ: a Melvor Idle changelog names a 12 hour cap (S, https://wiki.melvoridle.com/w/V0.16.2), a third-party guide says 18 hours (S, https://itemlevel.net/is-melvor-idle-online-only/), Clicker Heroes has no cap (S, https://blog.clickerheroes.com/offline-progression-in-clicker-heroes/embed/). None caps at one hour. This supports testing decision 5; it does not settle it.

**A.7 Ranked list with effort and kill criteria.** As in the memo. On decomp against product: the upstream lane is productive on its own terms (A.8) and has no path to the tester's first evening; on the meta layer: only the digest and the unlock chip are worth building before a human has played.

**A.8 Upstream.** V `gh pr list --author @me` on the upstream repo: 35 merged, 4 open, 1 closed; the newest four opened 2026-12-14.

### B. How we work (case study: 2026-12-13, EST day)

**B.1 Throughput and bounces.**
- V queue store (`queue.jsonl`, items finished 2026-12-13 EST): 69 merged, 5 failed and left, 13 dropped by hand; 16 of the 69 were docs-only; median time from add to merged 15 minutes, worst 66. V `git log`: 71 `Merge agent/` commits that day; 223 on 12-10 and 189 on 12-11. The brief's "about 45" undercounts.
- V worker log, entries from #3172 on: 61 merged lines, 11 failed lines (15 percent). Causes: conflicts 4 (`ui/lib/app.dart` twice, `internal/bot/goal.go`, one contract note), gate go-whole 2, gate go-race 1, generated-files step 1 (a standard-library build error, a cache flake by its look, U), preflight merge 1, uncommitted worktree 1, ownscheck 1. The queue store keeps only the last state of an entry, so its "failed" count hides retried bounces.
- V worker log, whole file (no dates in it; ids suggest about three weeks): 2917 merged lines, 508 failed lines. Code conflicts 172, go-whole 117, leakcheck 27, uncommitted worktree 23, go-race 23, docs conflicts 18, game-code hygiene 12, budget timeouts 16. 152 "holding: CI of main is red" lines.
- V worker log: main was red and held the queue in at least five episodes between 12-11 and 12-13, each 30 to 100 minutes by the log clock (dates inferred from entry ids, U). S (coordinator's own words in the session transcript): on 12-13 the fix itself was held by the red it fixed, and the owner merged it by hand.

**B.2 Token cost (V: summed from the `usage` fields of the session transcripts on the head box, main sessions and subagents, de-duplicated by message id; prices not applied, so no money figure: not measurable here).**

| EST day | merges (queue) | main session output / cache-read / turns | subagent output / cache-read / agent files |
|---|---|---|---|
| 12-10 | 223 | 1.55 M / 969 M / 2165 | 7.07 M / 1348 M / 337 |
| 12-11 | 186 | 1.68 M / 1351 M / 2274 | 5.00 M / 1018 M / 303 |
| 12-12 | 83 | 0.96 M / 744 M / 1457 | 2.43 M / 572 M / 229 |
| 12-13 | 69 | 0.48 M / 288 M / 865 | 2.50 M / 590 M / 99 |

- Per merged branch on 12-13: about 43 thousand output tokens, 12.7 million cache-read tokens and 1.4 subagents. On 12-10: about 39 thousand and 10.4 million.
- The coordinator is the largest single reader. On 12-11 the main session re-read about 594 thousand tokens per turn and used more cache-read tokens than all 303 subagents together. A subagent turn re-reads about 137 thousand.
- One coordinator session ran from 2026-11-27 to 2026-12-13: 11,584 turns, 1,998 subagent launches, 5.5 billion cache-read tokens in the main thread alone (V). The approved cadence is a fresh session at about 300 turns or 6 hours (S, the owner's standing note). This is the cheapest large saving in the project.
- Models over that session's subagents (V): Sonnet 1,666, Opus 134, Haiku 112, Fable 97. Opus subagents took 2.07 billion cache-read tokens, 17 percent of the subagent total for 7 percent of the agents.

**B.3 Slips on 12-13.** S (the coordinator's reports in the transcript): one agent committed with `--no-verify`; one ran `pkill` on the lab Mac to clear its own hung probes, and a closing `pkill -n` ended a UI instance; one branch bounced on ownscheck because a test fix touched a file outside its card. The mis-addressed relays and the unverified claim reported as done that the brief mentions: I did not locate them in the transcripts I searched (U).

**B.4 Which gates caught real problems.**
- The 25 percent CPU gate: yes. MJPEG failed it at 34.6 to 50 percent and that drove the H.264 work that passes (V).
- ownscheck and the conflict check: yes, cheaply, before any gate time was spent (V).
- go-race: one real catch on 12-13 (Go files under `docs/` with build constraints that exclude every file), and three ten-minute timeouts in `internal/nav` on 12-12 (V).
- The Windows gate: it compiles and vets only, and the review says it would not have caught either incident that motivated it, both test failures at run time (V `merge-queue-review-2026-12-13.md` M4).
- The contract checks: no bounce on 12-13 traced to them (V worker log); two red mains on 12-12 came from table tests that follow docs (`TestDocNeedsKinds`, `TestRouteTable`) after merges that were individually green (V queue list).
- No gate reads an earned run. Everything above guards the code, nothing guards the claim "a fresh hero gets through Act 1".

**B.5 Value, waste, failure modes (U, from the above).**
- Value: independent docs-and-code slices merge in 15 minutes with machine-checked ownership; the fan-out built an app RC in days.
- Waste: conflicts are a third of all bounces and concentrate on a few files; generated shared files were rewritten in 64 of 69 merges; a long-lived coordinator pays for its own history on every turn; evidence docs multiply (476 probe files, 770 research files) while the Verify column grows.
- Failure modes: green-individually, red-together merges; a hold that blocks its own fix; an expert agent that answers in 20 seconds from memory; "done" meaning merged.
- Proposed routing: Haiku for searches, log reads, status and mechanical edits; Sonnet for implementation and probes; Opus singly for merge-risk and security review and for a bug Sonnet failed twice; Fable only on the owner's word, for whole-project reviews. Never a launch with no model named. An expert consultation must name the files it read or be marked J throughout.

**B.6 Proposed AGENTS.md text (proposal only; not edited by this card).**

    ## Lighter operating procedure (proposed 2026-12-14)
    - Coordinator sessions end at 300 turns or 6 hours, whichever is first, with the handoff file. A hook refuses new subagent launches past the limit.
    - Hot files have one integrator. `docs/hotfiles.txt` lists them (today: ui/lib/app.dart, the vault and video panels, internal/bot/goal.go). At most one open branch may own a hot file; other agents put their change for it in their report as a patch and the integrator applies it.
    - Batch by area: one branch per area per half day, several cards on it. A docs-only result rides on the branch of the code it describes; a docs-only branch needs a reason in the card.
    - Merge budget: when the Verify column grew yesterday, today's first agents work it down (live check, earned run, or an explicit "not verified live, accepted" by the owner) before new code branches start.
    - Evidence ladder: a behaviour change to play is Done only with an earned or zero-write run on the shipping engine. A CHEATED row is a regression test and is named that in the result line.
    - One verification per finding. A second look happens only when the first one was RED or the owner asks.
    - Every launch names its model. Haiku: search, logs, status, mechanical edits. Sonnet: code and probes. Opus: one at a time, for merge-risk or security review, or after two failed Sonnet attempts. Fable: only when the owner says so.
    - A red main is fixed before anything else and the fix lane is the only thing that moves. The agent that turned main red is told and fixes forward or reverts within 30 minutes.
    - A human gate is worth its cost only for: something that leaves the lab (release, upstream, public post), a change to a contract line sourced to an owner decision, and taste. Everything else is a machine gate or no gate.
    - The d2-sme answer lists the files it read; an answer with no reads is tagged J and is not cited as fact.

### C. Premises challenged (separate on purpose; the main thrust above does not depend on this section)

**C.1 "Death is inevitable."** The premise holds up (J: right for Normal Acts 1 and 2). The implementation contradicts it: hundreds of save-and-exits and almost no deaths in the stalled runs (V, A.1). The challenge is to the wording, not the idea: the experts' limit is about one death per hour in Act 2 and three in a row at one boss, after which the right move is to stop, level or gear, and say why (J). "Accept deaths, but never loop a boss silently" is the rule the evidence supports.

**C.2 "Earned automation."** Three pieces of evidence against the current placement, none against the idea.
- The unlocks sit at Baal on Normal and Baal on Nightmare (V ADR 0036). The expert puts Baal on Normal at 15 to 25 hours of play (J). The first tester's whole experience is therefore the most manual stretch with no earned reward in sight.
- A hero whose gear never changes is not viable through Act 2 when the player checks in once or twice a day (J).
- The project's own runs never test that hero: every lab and earned run uses a stand-in that auto-equips and never parks (V ADR 0036 item 7). The pace and survival numbers describe a product with the automation on. Either measure the default hero, or move the default toward what is measured (decisions 3, 4).

**C.3 The 60 minute cap.** It parks the hero in town, so an untended night yields nothing; the hook the expert names is the overnight haul (J). The prior art I found caps at 12 hours or more, or not at all (S, A.6). ADR 0036 itself says the value is to be tuned from human playtests (V), and none has happened. Decision 5.

**C.4 "The native UI was needed."** The evidence I could check supports it on one axis: H.264 in the native window passes the CPU gate that MJPEG fails (V). I could not verify the WebUI's functional shortfall from the repo (U), and the cost is visible: the largest branch family of the week, a second toolchain, and a signing and notarization path that is still unproven (V, A.3). I do not recommend reversing it. I do recommend that no further UI scope is added until a tester has used it (memo item 2).

**C.5 A premise nobody stated: "the lab engine stands in for the shipped engine."** All earned kills are on an older engine; the shipped one has none (V). The owner's waiver says the lab path is good enough evidence. The 12-10 stall says otherwise, or says the economy changed in between; either way it is unexplained (U). Recommendation 1 exists to close this.
