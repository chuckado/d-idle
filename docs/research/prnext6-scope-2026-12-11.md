# prnext6 scope: the next d2d PR candidate, 2026-12-11

> status: scope only (card prnext6b), docs only. No oracle was run, no game, no d2d build, nothing posted. Load rule of the day: the worker host is the owner's gaming PC, so only read-only disassembly (a few hundred instructions, nice 19) was done. Tags: V read (disassembly of game.exe 1.14d, read this session), V run (ran), S (an earlier trace of ours, named), I inferred, U unverified.

## 1. Candidates screened (what is already done, so it is not redone)

| Topic from the brief | Status | Where |
|---|---|---|
| XP per kill, level-gap penalty, monster level scaling Act 1 Normal | done: 119,790 of 119,790 grid lines equal; old d2d formula fixed upstream (01337ba3) | xp-gold-trace.md, upstream-pr-candidates-xp.md (S) |
| Gold drops and amounts | done: equal on 100,000 rolls | treasure-trace.md, xp-gold-trace.md D4 (S) |
| Vendor stock generation (counts, quality, ilvl, seed chain) | done: 40,800 store lines + 14,400 hire lines, 0 differ | docs/probes/fid/fid-stock-oracle.md (S) |
| Vendor prices, repair gate | done, merged upstream (#152) | price-trace.md (S) |
| Potion arithmetic (hp/mp/rv, class factor) | done: 40,000 cases, 0 differ | docs/probes/fid/fid-potions.md (S) |
| Stock refresh flags (+0x23, +0x27), hire list once vs every open | open, no differential (U) | fid-stock-oracle.md D1, D2 |
| **Akara (healer) heal: which stats does it refill?** | **open: nobody read FUN_00578d30 against `rules::heal`** | this doc |

## 2. Candidate: a healer's talk refills stamina in game.exe, not in d2d

### Why it was picked
The potion study (docs/probes/potion-open-questions-2026-12-11.md, branch agent/potionq) shows the bot's `heal` chore taking life and mana to full from 12 of 12 checked visits, so mana is not the question; the unread third stat is stamina. It is the same shape as the respawn refill that d2d got wrong and upstream merged (#245, review-revive-refill-opus.md, S): game.exe refills three stats, d2d two. It is the smallest candidate with a V read already in hand.

### Q1. What does game.exe do when you talk to a healer? (V read, this session)
- `FUN_00578e70` (0x578e70): reads the NPC class `[npc+4]` and calls `FUN_00578d30` for exactly 0x94 (148 Akara), 0x201 (513 Malah), 0xb0 (176 Atma), 0xb2 (178 Fara), 0x195 (405 Jamella), 0xff (255 Ormus). V read.
- `FUN_00578d30` (0x578d30) in order (V read, 0x578d4d..0x578dec): for each of life (stat 6, max by `FUN_00625d10`), mana (stat 8, `FUN_00625d60`) and **stamina (stat 0xa, `FUN_00625db0`)**: if the current value (`FUN_00625480`) is below the maximum, set it to the maximum (`FUN_00627260`) and send the stat update (`FUN_00548520`), and note "something changed". Then the cures: states 2 and 1 (poison, freeze) via `FUN_006256b0`/`FUN_006277e0`/`FUN_00626cd0`, curses `FUN_00578c20`, and the merc and pets through the unit walker `FUN_00574de0` with `FUN_00578ca0`; if nothing changed it plays the sound/message `FUN_00553380(npc, 0xa, 0)`. V read for the control flow; the semantic names of the maxima are S: `FUN_00625d10 / 25d60 / 25db0` are max life / mana / stamina (V run in review-revive-refill-opus.md C1, 610 of 610).
- Same list of NPC classes as d2d's `is_healer`: V read both (d2d: `components/rules/rules.cpp:1532` `is_healer`, Akara 148, Atma 176, Fara 178, Ormus 255, Jamella 405, Malah 513).

### Q2. What does d2d do? (V read, fork checkout `components/...`)
- `components/game/world/tick.cpp:805`: on the talk to a healer, `rules::heal(stats)` then `fight.cure(now_ms, false)`.
- `components/rules/rules.cpp:1537` `heal`: life := max(life, kMaxLife), mana := max(mana, kMaxMana). **No stamina line.** The cures (`Fight::cure`, `components/game/fight/setup.cpp:475`, poison, curses, pets, merc) follow FUN_00578d30 already and are not part of the claim.
- Upstream (a stale local clone, 2026-10-30, `rules.hpp:891`) has the same two lines; the current upstream main was not fetched (U): rebase before building.

### Q3. Deviation D1 (V read both sides, tag I for the effect)
After a healer visit d2d leaves stamina where it was; game.exe sets it to the maximum when it was below. Effect on the bot (I, numbers from docs/probes/fid/fid-stamina.md S): running drains 40 raw per 40 ms tick (20 x 2, leather armor) so a Sorceress with about 100 stamina runs about 25 s from full; stamina 0 turns running off (walk 1.875 versus run 2.81 cells/s, 1.5x slower); standing refills `max >> 8` per tick (10 s empty to full), walking half that. So the loss is at most one stamina bar per healer visit, a few seconds of walking at the bot's run policy (off below 8 percent, on from 25 percent): **small, not a progression lever**. Worth a PR only because it is a proven one-line fidelity fix with an existing harness style; the value to the bot is "no change in play, a cleaner parity claim", not XP per hour. Stated plainly so nobody ranks it above the stock refresh or the potion policy.

## 3. Oracle design (stop before running)

Standard: memory d2-pr-proof-standard: oracle starts at the real function entry, state from the game's own path, independent Opus verification before any post.

1. **Game side (V run, emulator, not Wine/Ghidra):** `tools/emu` style script `tools/emu/pn6_heal.py` in the d10_pot.py / review-revive-refill pattern: map game.exe in the upstream emulator (`~/d2d-lab/emu`, image doc docs/emu-image.md), call `FUN_00578d30` natively at its entry (ecx = npc record, edx = player unit, stack arg = the NPC id the first compare uses at 0x578d3c..0x578d41). Hook only the stat plumbing, not the claim: the getters `FUN_00625480` (fed from the case: life, mana, stamina, with the real stat-list shape), the maxima `FUN_00625d10 / 25d60 / 25db0` (fed from the case, as in the revive review), the setter `FUN_00627260` and packet send `FUN_00548520` (recorded), the owner check `FUN_00554d00`, and the merc walker `FUN_00574de0` (no merc, then one). Record every set: (stat, value).
2. **Cases:** about 20,000 random vectors per seed: current life, mana, stamina each below, equal and above the maximum (above matters: game.exe sets only when below, d2d `std::max` keeps a higher value, same result; stamina must be in the grid), maxima 0 to 102,400 raw, with and without item flat and percent modifiers in the maxima list. Seeds 1, 7.
3. **d2d side:** `tools/emu/pn6_heal_test.cpp` built against the fork checkout (the `d10_build.sh` / `d10_stam_test.cpp` recipe): feed the same vector to `rules::heal` (and to `Fight::cure` only if the poison/curse part is claimed, which it is not), print life, mana, stamina after.
4. **Pass/fail:** before the fix `rules::heal` leaves stamina in every case with stamina below max (expected mismatches roughly the share of such cases, well above 0); after adding `stats.values[kStamina] = std::max(..., kMaxStamina)` the diff is 0 in all cases. This is the "mismatches before > 0, after 0" the PR gate needs.
5. **PR shape (upstream rules, AGENTS.md sections 5-6):** one claim, one commit (3 body lines max), new test file `tests/game/test_healer_refill.cpp` (a new `test_*.cpp`, not an edit of `test_game.cpp`), oracle script `tools/emu/` shipped in the PR, template body, rebase not squash, trailer `Agent: Claude Code`, local branch only, never posted without the user's go. Then an Opus verifier with its own harness (as for r1/r2 of the revive refill).

## 4. Effort and where it runs

| Part | Where | Cost |
|---|---|---|
| Write `pn6_heal.py` + `pn6_heal_test.cpp` | docs/scripts on the build host or the head box, no game needed | S to M (half a day; the hooks are copies of the revive refill harness) |
| Build the d2d test | the build host (`labrun`, one job, fork build) | one build, same as `d10_build.sh` |
| Run the oracle | the emulator image is on the worker host disk (`~/d2d-lab/emu`), pure Python/unicorn, no Wine, no Ghidra, about a minute at nice 19 | tiny, but still the worker host: wait for the night window or until the owner is not gaming; or copy the image to the build host first (about 1.6 GB, needs the owner's MPQ-derived files, so ask) |
| Drill (lab d2d, optional) | docs/forkcheats.md: throwaway character, cheat setup stamina to 0 and life/mana low, `interact` Akara, `dump stats` before and after: expect stamina unchanged now, max after the fix (U) | one lab run, not now |

Wine/Ghidra are not needed for this item; the project's decompilation exports used here are the upstream emulator's `disasm.py` image (`docs/emu-image.md`). I used `capstone` from that image's venv for read-only listings.

## 5. Bot findings (described, not changed)

- B1: `internal/town` has no stamina handling (grep of the package: none); `internal/bot/observe.go` only reports stamina in the minute line. So the bot neither relies on nor tries to use a healer's stamina refill; the run policy is in `internal/env` (D2D_RUN_ON / D2D_RUN_OFF, fid-stamina.md B2). No change needed if D1 is fixed: the policy already handles low stamina.
- B2: potion-open-questions-2026-12-11.md section 2 says "Akara restores mana is the classic rule, VERIFIED in the lab build": this doc adds the game.exe side for mana (V read, `FUN_00625d60`), upgrading its "UNVERIFIED in code" to V read. It also corrects the implied list: the healer refills life, mana **and stamina**, not only life and mana.

## 6. What else stays open (next after this one, by value)

1. Stock refresh flags `[record+0x23]` and `[record+0x27]` (fid-stock-oracle.md D2): the writers are `0x5b8b00` (a function of `(unit ecx, delta edx)`: finds the proxy record by `FUN_00543640(ecx, 0x10)`, adds the delta to the counter at `[rec+0x1c]` and sets `[rec+0x27] = 1`, V read at 0x5b8b0d..0x5b8b17) and the inline site at 0x5bbce1..0x5bbce7 (same add-and-flag in a larger function). Hypothesis (I): a counter of gold/value moved with the vendor sets the flag that makes the next open regenerate the stock (a sale or purchase trigger). If true, d2d's "stock never changes after first open" deviates and the bot's repeated Akara/Charsi buys see a different list than the real game. Needs the two callers read first; worth more to the bot than the stamina item. U.
2. Hire list once per NPC (game.exe) vs every open (d2d): fid-stock-oracle.md D1, merc only.

## 7. Matrix cell updates (proposed text)

- Fidelity matrix, vendors/NPC interaction (new row HE01): "Healer talk (FUN_00578e70 -> FUN_00578d30): refills life, mana AND stamina when below max, then cures; NPC list equals d2d's `is_healer`. d2d `rules::heal` refills life and mana only (V read both, prnext6-scope-2026-12-11.md). Differential: designed, not run."
- potion-open-questions-2026-12-11.md section 2: add the V read of FUN_00578d30 for mana and the stamina note (B2).

## 8. Leak and honesty check
No hostnames, addresses, home paths or keys are written here (paths use `~`). Nothing was pushed or posted; no oracle, game or build was started.
