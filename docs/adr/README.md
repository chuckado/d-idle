# Architecture decision records

MADR-style, one file per decision the user made or the project depends on; `docs/decisions.md` is the index (one line each). New record: copy the newest file, next number, never reuse a number, mark superseded ones instead of deleting.

- [0015](0015-goals-acceptance-on-game-exe.md): accepted, amended 2026-11-04 (d2d is the end product, game.exe is the fidelity oracle; see its Amendment section), amended by 0016
- [0016](0016-automation-ladder.md): accepted 2026-11-05 (grill 0005; automation ladder T0 to T5 is the progression and ranks work; amends 0015 items 1, 7 and 10), amended 2026-11-05 (items 13, 14, card cap), amended 2026-11-06 (item 15: one worth unit, several scopes), amended by 0018
- [0017](0017-direction-fun-first-2026-11-07.md): accepted 2026-11-07 (user popups D1 to D5 on the direction review: find the fun first for two weeks, idle game, tester container continues, metacurrency paused, board and docs diet; amends 0015 and 0016 on ranking and gate waves)
- [0018](0018-fun-loop-expedition-ledger-2026-11-07.md): accepted 2026-11-07 (user popups on docs/research/fun-ideas.md: the loop is the Expedition Ledger, Act 1 Codex, optional retire into a Hall of Fame; amends 0016 items 10, 15, 16, 17), amended by 0020 (item 6)
- [0019](0019-pacts-and-unlocks-2026-11-07.md): accepted 2026-11-07 (user popups: Pacts as opt-in challenge rules with meta rewards, information unlocks in a side-panel minimap, a data-driven unlock ladder; builds on 0018, no text change)
- [0020](0020-proving-ground-and-stat-skill-agency.md): accepted 2026-11-19 (user popups on the Fable review: Proving Ground first as merge gate, player spends every stat and skill point, intent arbiter, class order; amends 0018 item 6; Q4, Q5, Q7, Q13 open, 0015 acceptance stands)
- [0021](0021-input-rule-verb-key-click.md): accepted 2026-11-19 (user popup: input rule verb, then hotkey, then verified click; generated hotkey map in the hero save; builds on 0020)
- [0022](0022-hero-knowledge-reads-never-cheat.md): accepted 2026-11-19 (user popup: K1 level layout read verb; reads never make a run CHEATED; builds on 0020)
- [0023](0023-fidelity-by-rule-differentials.md): accepted 2026-11-19 (user popup: per-rule differentials or listed shims replace the A:B verdict; amends 0015)
- [0024](0024-ladder-runewords-in-didle-mode.md): accepted 2026-11-19 (user popup: ladder-only runewords in d.idle mode, vanilla for gates and fidelity; builds on 0020)
- [0025](0025-quest-board-lifecycle-stored-runs.md): accepted 2026-11-21 (user popups: quest board stores runs, accept chain, stop cascade, parks survive restart, one quest at a time; amends board design 1.5)
- [0026](0026-combat-engine-capability-table-and-grammar.md): accepted 2026-11-21 (user popups: one capability table, generated tiers, delivery grammar, reads a player can see; builds on 0020 to 0022)
- [0027](0027-proving-ground-gate-and-night-window.md): accepted 2026-11-21 (user popups: assertion-digest gate, tiers, quotas, ledger, quarantine, standing night window on the second worker host 23:00-07:00 EST; builds on 0020). Amended 2026-11-24: per-package Go work at nice 19 any hour, heavy lab work stays in the window.
- [0028](0028-one-supply-need-town-planner.md): accepted 2026-11-21 (user popups: One supply need, town plan, staged knob town.plan; builds on 0020)
- [0029](0029-vault-gold-payment.md): accepted 2026-11-21 (user popup: the vault gold Reveal pays from the stash gold at once through a ledgered, bounded, idempotent write; amends 0014 for one purpose, never in measured runs) Amended 2026-11-23: vault sales credit the stash gold. Amended 2026-11-28: widened to player-paid management costs (words, vault shop, respec).
- [0030](0030-operator-quest-control.md): accepted 2026-11-23 (user: operator quest control over a local socket, quest verbs only, off by default, audited, rate limited). Amended 2026-11-24: agents may use the owner try-anyway start in the sandbox.
- [0031](0031-synthetic-proof-over-user-look.md): accepted 2026-11-28 (user policy: synthetic proof replaces user-look and owner-go conditions; taste and product owner decisions stay)
- [0032](0032-standalone-app.md): accepted 2026-11-30 (user popups: d.idle ships as a stand-alone app; free Akara respec from plan data)
- [0033](0033-setup-equipped.md): accepted 2026-12-02 (user: SETUP-EQUIPPED run label for fixed gear tiers; amended 2026-12-03: accepted writes counted, tier tied to level, worn set read back)
- [0034](0034-no-live-questions.md): accepted 2026-12-05 (owner: d.idle drops the live player questions; amends 0016 and 0020; fights and chores never wait, six-row sheet plus one dial, softcore and hardcore decide the same), hardcore parity amended by 0035
- [0035](0035-one-system-mode-keyed-variables.md): accepted 2026-12-07 (owner: one difficulty-agnostic routing, plan and executor system; per-mode values of existing variables such as chicken, retreat and potion lines are allowed as data rows keyed by mode; amends 0034 hardcore parity)
- [0039](0039-free-rogue-auto-claim.md): proposed 2026-12-14 (owner popup: the untended hero claims the free Rogue; paid hire and revive stay the player's; amends 0036 item 1)
- [0040](0040-quest-auto-start-at-andariel.md): proposed 2026-12-14 (owner popup: quest auto-start unlocks at the Andariel kill on Normal; amends 0036 item 5)
- [0041](0041-play-time-cap-ab.md): proposed 2026-12-14 (owner popup: play-time cap A/B in the tester evening, 60 minutes against 8 to 12 hours; refines 0036 item 6)
- [0042](0042-softcore-boss-room-reflex.md): proposed 2026-12-14 (owner popup: softcore boss-room reflex potion, portal, then accept the death; mode-keyed, applies 0035)
- [0043](0043-ui-cpu-gate-with-video.md): proposed 2026-12-13 (owner popup: UI CPU gate 10 % without live video, 25 % while it plays; amends 0038 item 6)
- [0044](0044-lanes-first-revision.md): proposed 2026-12-14 (owner decision: work is split by path into session lanes, first revision; the coordinator only manages the board)
