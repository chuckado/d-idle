# Owner decision brief for the morning of 2026-12-12

> status: current, docs only, nothing run. Written 2026-12-11 evening from the repo docs and the coordinator log. Tags: V = read in the cited doc this session, S = my reading or arithmetic from V facts, U = uncertain or not found. Classic 1.14d. Items are in the order they block work; a recommendation is mine, not a decision. Where a doc was not on main (item 2 switch doc, branch `agent/longrows`) it is marked.

## A. Release path (blocks the 0.1.7 cut and everything queued behind it)

### 1. Neo update drill (gate G5) and the 0.1.7 cut steps
- Question: the 0.1.5 to 0.1.6 update drill on the real Mac is the only open gate; run it, then walk steps A to K.
- Options: (a) run the drill now (one pasted block, reversible, test install only); (b) waive G5 (offered and refused on 2026-12-11, V); (c) cut a second rc instead of a stable 0.1.7.
- Recommendation: (a). Then: A you send the paste, an agent turns it into the G5 evidence; B an agent rewrites the G5 bullet and the "update not run" sentence in `docs/releases/0.1.7.md`; C you read the wording and delete its line-1 `OWNER APPROVES WORDING` comment; D commit; E checks (expect hash `bfaf8094fdc6`, `seq=8`, all eight gates MET); F you tag and push `didle-v0.1.7` (owner only, last easy exit); G optional dry run of the workflow; H you approve the `sign` environment after reading the draft; I you publish (not undoable in effect); J agent builds the main PR for release.json and docs, after I; K you say "go" for the post-pin queue (w-tapskip first).
- Evidence: `docs/process/cut-0.1.7-owner-checklist-2026-12-11.md` sections 1, 2 and 5 (V). I found no drill result reported yet (U: not in the coordinator log).
- If no answer: 0.1.7 is not cut; the 0.1.6 rc stays a pre-release; the post-pin queue (item 10 and the 0.1.8 work) waits.

## B. Evidence nights (block the 0.1.8 Paladin rows and the 0.1.9 measurements)

### 2. Paladin rows longer than the 08:30 window
- Question: the Paladin Andariel row can run 510 wall minutes in the drain window but the owner figure is 600 to 900 per hero; at 600 or more zero heroes finish. Which per-hero time is real is unmeasured on the shipped engine.
- Options (switch built but OFF, needs `ANDY_LONG_RUN=yes` and `ANDY_I_HAVE_OWNER_GO=yes`; doc on branch `agent/longrows`, not on main, V): (1) longer window on a non-gaming day, e.g. until 14:00, fits a hero up to about 590 min; (2) a data card raising the row's `wall_min`, which also needs your statement on spare seeds and "one attempt per version"; (3) fewer slots, no window change (helps load only).
- The recert plan also asks four things (V `paladin-recert-plan-2026-12-11.md` section 5): per-hero time and window; resume across nights (about one dev day) versus longer windows; 3 or 6 slots (3 slots: 4 nights if a hero takes 400 to 500 min; 6 slots: 2 nights, speed about 79 percent); stop rule.
- Recommendation: do not decide the window blind. Run night 1 as a 6-slot Paladin probe (seeds 6100-6105, start-by matched to 510 min), read the real per-hero time at 03:00 and 08:30, then pick option 1 or 2 only if it exceeds 510. Stop rule: pause after 4 finished runs with no kill (leaves at most 6 of 10). Allow spare seeds 6120-6123 for VOID runs only.
- If no answer: night 1 runs under the default window (510 min); if heroes need more it yields zero valid rows and is VOID, not a miss.

### 3. Late-night load cap, 6 vs 8
- Question: the precheck tool allows load1 under 8 before 23:45 and under 6 afterwards; your standing rule is 8 (V `night-final-sheet-2026-12-11.md`: pass `PC_LOAD_MAX=8`). Which applies to the drain?
- Options: cap 8 all night (matches your rule and the 8-run knee on 16 cores); cap 6 after 23:45 (leaves headroom if you game late); cap 6 only when a game process is up.
- Recommendation: 8 all night, with the existing "stop if a game is running" rule, since the knee is 8 concurrent runs and 3 slots plus the soak sit well under it (S).
- If no answer: the tool keeps its own 6 after 23:45 and can show NO-GO at the start of the drain (night-final-sheet says to pass 8; U whether the operator remembers).

## C. 0.1.9 content (blocks the stack landing)

### 4. Potion policy A for 0.1.9
- Question: stop portal trips whose only reason is "heal below the resume line" (1,438 of 3,373 visits in the six-seed drain), replacing them with rest or a walk when the hero is not in danger. D3 (potions before the first scroll) stays untouched.
- Options: A fewer heal-only trips; B a belt-plus-pack mana ceiling of 6 plus Akara refill; C leave as is.
- Recommendation: A, preceded by the free Akara heal for mana (lever L1, lowest risk), then A (L2), then the road floor (L3), each Go-only and hash-neutral; B second, C only if A fails the death gate. Reject Tome-earlier (already bought in minutes; you decided potions first on 2026-12-11).
- Evidence: `docs/process/potion-spend-policy-proposal-2026-12-11.md` sections 0, 2, 4 (V); `docs/process/progression-levers-2026-12-11.md` section 3 (V); gold saved estimate about 22,000 per run is U. Risk is deaths: the resume line was added for a reason.
- If no answer: 0.1.9 ships without a potion lever; the clvl 15-17 stall stays.

### 5. Tamoe/Pit row: shorten, or replace by Catacombs/Barracks route work
- Question: the held `tamoe_pit2_late` band (clvl 14-17) is a small gain at best. Keep a shortened version, or spend the effort on the Catacombs and Barracks crossing?
- Options: (a) shorten to clvl 14-16, keep Tamoe and Pit 2, ship dark or on (ship mode is U, ask the coordinator); (b) drop it and do the Barracks design (log first, then one kit-gated crossing, waypoints 27/29/32); (c) both, in that order.
- Recommendation: (c), with (a) as the small data change and (b) as a research card in 0.1.9 and code in 0.2.0. Reasons: the row is about 2x best case over Black Marsh at clvl 14-15 and 3x at 16, not the fix (V `docs/sme/xp-reconcile-2026-12-11.md`); Tamoe itself sits on the guarded road and closes when the road guard closes (V, same doc); Catacombs 1-4 and Jail 2 are 2x to 8x better at clvl 16-18; the Barracks holds 196 of 294 chickens and 10 of 12 road deaths (V `docs/research/barracks-and-waypoints-design-2026-12-11.md`). Nothing is measured on the bot (U): a zero-write Proving Ground row for Tamoe XP/min is missing.
- If no answer: the band waits in the stack; no Barracks work starts.

### 6. Hold or release w-resistpen (resist double-count fix)
- Question: branch `agent/w-resistpen` removes a double count of resists. You said on 2026-12-11 03:20: hold for 0.1.9 with a safety review.
- Options: keep holding for the 0.1.9 evidence nights (current decision); release into 0.1.8 (reverses your decision); release into 0.1.9 now with the review's per-class floors.
- Recommendation: keep the hold. The safety review says MOSTLY SAFE (Normal to Nightmare door unchanged), but the Hell resist gate can never pass at the cap, Hell life floors are placeholders, and the danger model still double counts (V `docs/research/readiness-floors-safety-review-2026-12-11.md`, cited by the coordinator log; I did not re-read the file). Release it with the 0.1.9 stack so one night measures it.
- If no answer: it stays held, as decided.

### 10. Which hash-changing items enter 0.1.9, and the landing order
- Question: pick the members and the order of the stack; each hash-changing item moves `bfaf8094fdc6`.
- Items (V `docs/process/stack-0.1.9-conflict-map-2026-12-11b.md`): Barbarian chain (barb019b/c/d), bosscap2, mercplayer2 and mercprice (merc, player-managed first), past30b with farmgates2 (Gates schema, one-class sorceress/paladin rows, resist gates), bandfix `tamoe_pit2_late` (must land after farmgates2). Conflicts: mercplayer2 and mercprice in `glancewire.go`, `leveling.go` and a docs file; barb019c/d in one test file; resolutions are in the first conflict map. barbarian and past30b both rewrite the `families` map: bandfix's inserts must be re-added into `sorceress` and `barbarian` rows (U, card owner decides).
- Recommendation: order = 0.1.8 cut (hash neutral); Barbarian chain; bosscap2; merc pair; farmgates2/past30b; bandfix only if item 5 chose (a)/(c); w-resistpen last, with its review, so the final hash is measured once. Keep potion levers Go-only so they do not add hash steps. Record the final hash once at the 0.1.9 cut.
- If no answer: the stack is not assembled; 0.1.9 stays a plan.

## D. Upstream PRs

### 7. Imbue PR after the oracle rerun; open PR count
- Question: post the Charsi imbue PR once the game.exe oracle rerun closes risk R1 (the verifier compared against committed game lines, not a fresh run)?
- Options: post after a clean rerun (expect parent 240 of 300 differ, tip 0; V `oracle-rerun-night-2026-12-11.md`); post now on the existing verification; wait.
- Recommendation: wait for the rerun. Fix the draft's "How to re-check" first (`mixed` is not a valid third argument), reorder commits so the wand test sits with the fix, and make the test pin the fix (both mutants currently still pass `test_drops`, V per the imbue verification note quoted in the coordinator log). Open PR count: your limit is 5 not counting #855; open now are #855, #1049 (Radament search), #1051 (Council rounds). So #1049 and #1051 use 2 of 5; imbue would be the third. (#1041, #1042 and #1043 are merged: the coordinator log at 09:58 shows #855 as the only other open PR, V.)
- If no answer: imbue stays a draft; the rerun still runs on a night when the host is free.

## E. Lab hygiene (small, can wait one day)

### 8. Windows key, orphan process, gaming-mode wrapper
- Windows PC ssh key (blocks gate G4 re-smoke, and offloading Go gates from the Linux box): login by key is refused. You fix the login; no agent handles credentials. Without it the Windows smoke for a new bundle cannot be rerun; the existing 0.1.6 smoke (G4 MET) stands.
- Orphan d2d process 80522 on the Mac host: an idle leftover from the earlier M4 relaunch job, 1.8 percent CPU, parent pid 1 (V coordinator log). Option: stop it by pid on your word (frees a slot), or leave it. Recommendation: stop it; it is ours and harmless but stale. If no answer: it idles.
- Gaming-mode wrapper (U: the brief names it, I found only `tools/gaming-mode on|off|status` and the seven drop-ins, applied 2026-12-11): do you want a Steam launch wrapper that turns it on and off around a game, so you never run it by hand? Recommendation: yes, only if the Steam process check is reliable (the coordinator log notes the stream tool's process check is not guarded by it). If no answer: you run `tools/gaming-mode on` yourself, and the precheck warns if the flag is left on at night.

## F. Coordination

### 9. Coordinator primary: original 97e160 or copy 37c7cd
- Question: two coordinator sessions write the same log and launch their own agents (V coordinator log, note at the top). Which is primary?
- Options: keep the copy 37c7cd (active since the 15:38 restart, owns the later agents and the night); revert to the original 97e160 (holds earlier context, was marked "waiting" on an unanswered popup before); retire both and start one fresh session from the handoff doc.
- Recommendation: keep 37c7cd as primary, and have 97e160 do read-only work until it is told to stop, because the copy owns the night steps and the running agents (S); duplicates are avoided only if each reads the last 15 log lines before launching. If you want one clean cut, pick the fresh session after the night, not during it.
- If no answer: both stay active and duplicate launches remain possible (the log note says it already happened).

## What I could not verify
- G5 drill result (none reported), the ship mode of the Tamoe row, the exact spare-seed rule after a data change, the gaming-mode wrapper's intended scope, and every XP or gold estimate (all ESTIMATE in their docs).
