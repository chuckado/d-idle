# Day report, 2026-12-11 (written about 17:00 EST)

One page for the owner. Sources: the coordinator log, main's history since 12-10 evening, the upstream PR list. Items marked (U) I could not confirm; numbers come from the agents' reports, not from a fresh run.

## 1. Shipped today (merged to main)

- Bot fixes: Blood Raven attempts are counted correctly (a town trip no longer refunds the attempt); lean heroes (clvl 13+) may farm areas up to 6 levels below them; the roam-loop freeze is fixed (a farm loop that never advanced the game clock now takes a tick, with a guard after 200 steps); the socket-path fix (long temp paths); the game resumes the last hero; Akara heals first, so the mana top-up shrinks (level 1 of the heal change; no new knob).
- Tooling: stall watchdog on the Andariel runs; soak freeze check; night scripts reworked (3 slots by default, per-night folders, no hard-wired old run); `night-precheck` (GO/WARN/NO-GO table, 20 checks); shell tools now run on macOS; per-hero recert row metrics; probe lines for waypoint and road decisions.
- Flake fixes: lockstep pacing test, Den report wait, SlowViewer test. Whole-repo run earlier showed two load-flaky tests that pass alone.
- Docs: about 40 docs-only branches (release cut docs, owner checklist, XP and monster tables, design notes for farm gates, Barracks and waypoints, quiet-worker options).
- Upstream PRs: #1041 (Baal credit), #1042 (Meshif landing) and #1043 (Gidbinn guardian) merged; #1049 (Radament search) and #1051 (Council flail credit) are open and waiting for the maintainers. Charsi's imbue fix is prepared on a private branch, waiting for an oracle rerun tonight or tomorrow. Nothing is posted without your go.

## 2. Releases

- 0.1.7 (branch prep3, tip c28e7b594, local): G1 waived (your call 09:05), G2 waived, G3 met on real run C evidence (the stand-in run is waived; stand-in soaks failed on a stale merc tripwire), G4 met, G5 missing: you run the update drill on the Mac. G6-G8 met. Not tagged yet. The 0.1.6 pre-release is published.
- 0.1.8: cut as a release candidate, not stable (you, 15:10). G1 evidence = real Andariel rows on the cut bytes, Paladin first, over several nights; no rule change, no save-resume feature. Evidence binds to the main pin, so the rc must be cut from the same bytes as the pin. Config hash stays bfaf8094fdc6. Rc numbering for the later stable is open.
- 0.1.9 (hash-changing stack): lands after the 0.1.8 cut, in plan order. Hash chain from the rehearsal: bfaf8094 -> barb019 3b452674 -> bosscap dd9bc140 -> mercplayer a08d6184 -> mercplayer2 a147ba89 -> capdata faa6848f -> opener1 d22707d3. Conflict probe: clean are w-past30b, w-farmgates2, w-bosscap2; conflicting are w-mercprice, w-mercplayer2 (glancewire.go, a docs file, leveling.go) and w-barb019c (a test file). Only w-dualwield of the held stack is on main. The farm-band data fix and the give-up numbers (6 failures, +2 levels) go here.

## 3. Why heroes stall at clvl 15-17 (6 findings)

- Gold root: about 90% of income buys Minor potions (Akara sells only Minor in Normal), leaving 0-100 gold, so the potion and route guards stay closed (V from logs).
- Potion floor: the road guard named a potion shortfall on 616 of 689 closed picks at clvl 14+; heroes carried 1-2 potions against a floor of 3 (clvl 10-15) then 5 (clvl 16-17).
- Barracks chickens: 196 of 294 road chickens happen at the Barracks (champions there); only 9 of 1,545 minutes were spent in the Catacombs. Nothing in the bot activates waypoints 27, 29 or 32.
- Waypoints: only 3 of 6 heroes got the Inner Cloister waypoint; the no-waypoint reachability check refused 159 Catacombs picks.
- XP rates: Sorceress heroes earned 40-80 XP per virtual minute; clvl 18 needs 344,008 XP and the best two seeds stopped 12.8k and 14.6k short. Catacombs 2-4 and Jail 2 are the only places that reach 50k XP/h (estimate).
- Tapskip (harness only) and the roam loop: tapskip changes only the test harness and costs the harness hero an estimated 15-40% XP while on (U); it never affected a real player. The roam-loop bug froze the game clock in some recoveries (confirmed in a rig, not in the live log).

## 4. Decisions

Made by you today: G1 waived for 0.1.7, G5 stays hard; 0.1.8 as a release candidate with real Paladin rows, no rule change; Flutter for the app (re-confirmed 10:50), idle CPU limit 10%; lean hero rule yes, potions first (no Tome-first); farm band data fix goes to 0.1.9; use the worker host under a load budget (one heavy job at a time, nice 19, stop if you are gaming), move work to other machines where possible; tonight 3 drain slots plus the Linux soak, no Mac drain; Barbarian two-weapon kit, Battle Orders at 24, Frenzy 25; Mercenary player-managed until Andariel; give-up numbers 6/+2.

Still open (my recommended answer, all U):
- Which coordinator session is primary: the original is primary (agreed 16:50).
- Number for the stable after the 0.1.8 rc: next number after the rc (recommend 0.1.8 stable only after real rows pass).
- Hold the resist fix (w-resistpen) until after the rc: keep holding.
- Skip the Gidbinn leg by default: skip.
- Earned versus Verified for 8 of 10 rows: Earned counts, with the label printed honestly.
- Mac M4 timing and a Mac drain: no Mac drain until the scripts port and a Linux-vs-Mac check exists.

## 5. Tonight (EST)

- 22:52 stop the two nightly timers; 23:05 `night-precheck` and rerun the dry runs (all fixes are on main now); 23:30 pin (cfg bfaf8094fdc6, engine e882f88b); 00:00 start the Linux soak and 3 Sorceress drain slots (seeds 6110-6112, nice 19); tapskip arms compare with and without it; 08:30 morning read (`morning.sh`), restart the nightly timers.
- Risks: box load (limit 8; it was 37-39 today and the pin refuses above its limit); no Andariel fight may start if heroes stall again (last night 0 of 6 started one; the Akara, lean and roam fixes are the hope, XP effect unproven); the race run and imbue oracle rerun are still owed; videofpsfix must merge before 22:50; the run deletes snapshots, so a stuck hero cannot be resumed; stop if you are gaming.

## 6. What went wrong, what changed

- Stale briefs: several agent briefs named old run folders and scripts (launch.sh, morning.sh, night.sh defaults), so the dry runs failed. Night scripts were rewritten and the dry runs are rerun at 23:05.
- Queue adds that did not take: 14 docs branches reported "queued in background" but the 2-minute preflight died with the agent. They are now queued one at a time by a serial script; I wait for the merge before saying a card is queued.
- Second coordinator copy: the watchdog restarted a copy at 15:38 and both launched agents. Agreed 16:50: the original stays primary, the copy only runs the docs queue.
- Worker host load: the box was above 37 load while you wanted to game; the budget above (one heavy job, nice 19) now applies, and the quiet-worker option D was chosen.
- Wrong naming claim: an agent said the Monastery areas were named "Courtyard" and the repo "Cloister"; the repo's own data uses the cloister names, "Courtyard" is only the game-file template name. My earlier "correction" was wrong and no edits were made.
