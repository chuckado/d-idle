# Stand-in soaks E and G: h6 Blood Raven stall, code cause and gate options (card h6stall, 2026-12-11)

> status: addendum to `docs/probes/soak-h6-blood-raven-2026-12-11.md` (card h6diag, the main diagnosis; read it first). This page adds the code path behind its defect 2, the per-hour pace of E, the F vs G difference and the gate options for 0.1.7. Read-only: nothing was started, stopped or changed on the worker host or the lab Mac. Tags: V = read in the named run file or source this session (times EST), S = derived from V numbers, U = unverified or inferred. Target: classic 1.14d.

## Answer in four lines

- Cause (V, code + logs): a Blood Raven attempt that ends in the bot's OWN safety town portal or "town trip due" is classified as cancelled from outside. It is refunded, never counts toward the 3 attempts and never raises the wait level. The hero loops: attempt, portal out, buy potions, fall under the 250 gold kit gate, farm gold, attempt again. G ran 8 such attempts from 01:43 to 03:38 and none counted. E took the other exit: two emergency exits (chicken) DID count, raised the wait level to clvl 12, the board parked the quest at 05:43 and closed it at 05:54, and the hero trained elsewhere until h6 at clvl 11.
- Not the harness: the stand-in taps only `/api/playcap/resume`, and Blood Raven "started by itself" in E and G (no quest Start tap needed). Not a merc claim, not Kashya, not the playcap (every sample `parked=false`).
- F vs G: same bundle, bot, config and harness. Only the hero and the map differ (fresh character, new game). F won its one counted fight in 16 s at clvl 9. The merc waiver of G only changes how the harness judges a sample, not what the bot does.
- Recommendation: fix the cancel classification (small, one package) and rerun one stand-in per platform. Do not rerun unchanged. A waiver is honest only if the owner records the defect as known.

## 1. What the hero did (E, Linux)

Pace from `~/.cache/linuxsoak5/run-E/out/samples.log` (V, `progress` lines). Area ids: 1 town, 2 Blood Moor, 3 Cold Plains, 4 Stony Field, 5 Dark Wood, 8 Den of Evil, 9 Cave Level 1, 10 Underground Passage, 13 Cave Level 2, 17 Burial Grounds.

| hour (start 00:00:13) | clvl at end of hour | areas seen in samples | emergency exits / town portals (bot log, V) |
|---|---|---|---|
| h1 | 5 (00:50) | 2, 8, 3 | log rotated out |
| h2 | 7 (01:50) | 9 (Cave L1), 3 | log rotated out (7 chickens 01:54 to 02:00) |
| h3 | 8 (02:50) | 9, 3, 1 | 37 / 13 |
| h4 | 9 (04:00) | 4, 13, 2, 3 | 7 / 1 |
| h5 | 10 (04:40) | 3, 10, 17, 9 | 13 / 5 |
| h6 | 11 (05:41) | 4, 5 | 6 / 6 |

Deaths 0 all run (V). The h4 record-only floor read `clvl 9 < 10` (V verdict NOTE). The bot log covers only 01:54 to 06:01, because rotation dropped the first 1 h 54 min (V `head -c 300 d2bot.log.2`).

Blood Raven timeline (V, `d2bot.log.1`, `d2bot.log`):

- `02:50:55 quest board: Training toward Sisters to the Slaughter: 3 levels to go.` (Andariel readiness; the Burial Grounds chunk was not offered yet.)
- `03:55:54 quest auto-start counting down ... sisters_burial_grounds/blood_raven`, then `03:57:32 quest board: sisters_burial_grounds/blood_raven started by itself`.
- `03:58:41 attempt 1/3 start {"gold":410}`, `03:59:55 attempt 0/3 end(cancelled) secs 74`.
- `04:00:26 quest step skipped ... not ready: gold 40 < 250`.
- `04:03:37 attempt 1/3 start`, `04:05:31 attempt 1/3 end(bot: left the game: ... combat: left the game to survive) waitLevel 10`.
- `04:06:01 step refused ... not ready: clvl 9 < 10`.
- 04:37 to 04:41: three starts, each `end(cancelled)` after 27 to 55 s.
- `04:42:42 attempt 2/3 start {"gold":286}`, `04:43:11 attempt 2/3 end(... left the game to survive) waitLevel 12`.
- `04:43:21 not ready: clvl 10 < 12`; `05:34:27 not ready: clvl 11 < 12`.
- `05:43:36 quest board: parked sisters_burial_grounds/blood_raven ... Still waiting after 60 minutes: Too hard for now: not ready: clvl 11 < 12`.
- `05:53:58 quest board: sisters_burial_grounds/blood_raven parked too long: released, the board moves on`; `05:54:11 journal run ... from parked to closed`.
- `04:59:03 quest board: Training. Sisters to the Slaughter is ready; tap Start when you want it.` That is the Andariel Start (ADR 0036, player-owned). It does not gate Blood Raven.

Route guard lines (V) block only Monastery and Tower (`no merc, clvl 10 < 15`, `0 mana potions < 1 (caster)`), never Burial Grounds. `needs_gold_farm` fired 56 times in h4 and 39 in h5 (V, kit trips held back on gold).

## 2. Why Blood Raven was not dead at clvl 11

The level floor was met: the attempt started at clvl 8/9 (gate clvl 7 per brief). Three things kept her alive.

1. **Own safety exits count as "cancelled from outside" (the main defect, V code).** In `internal/bot/task.go` (the boss run, around line 778) a safety interrupt cancels the boss context and the run logs `boss run cancelled from outside` with the cause. `brEnd` in `internal/bot/broke.go` treats any `context.Canceled` as `reason = "cancelled"` and does `b.attempts--` (comment: "not the character's failure: a pause or re-plan must not spend the budget"). `attempt.Classify` (`internal/attempt/attempt.go`, line 89) labels it `Void / Harness: cancelled from outside the run`. The logged causes were the bot's own: G `03:15:3x boss run cancelled from outside {"cause":"bot: safety town-portal"}` (mana 2, `cast_failed no_mana`), G `03:00:12 {"cause":"bot: town trip due"}`, G `01:44:4x {"cause":"bot: safety town-portal"}` (V). The cancelled attempt still spends gold: G bought 4 healing potions and a scroll for 223 gold after the first one and then failed `gold 227 < 250` (h6diag doc, V). An emergency exit (chicken, "left the game to survive") does count. So the outcome depends on which safety action fired. That is the difference between E and G.
2. **Counted failures push the level out of reach (E, V code and log).** `brEnd`: `waitLvl = level + min(fails, 2)`. The failure at clvl 9 set 10, the one at clvl 10 set 12. E levelled about one clvl per hour (table above), so clvl 12 was due after h6. The board's 60-minute hold then parked and closed the chunk (05:43, 05:54) and sent the hero to Stony Field / Dark Wood.
3. **The fight itself is marginal at clvl 9 to 11 without a merc (V log, cause U).** G attempts end with the hero out of mana (`combat out of mana: backing off`, `mana 2`) or under the portal line while the adds are up (`hazard:adds` phases, `notes: preset 1/805 not found`). E's chicken exits came at about 21 % life. Kit at the boss: belt `hp=4 mp=2` (G 03:38). Whether more mana potions or a different pull would win is U.

Not a stuck loop in the nav sense: the hero kept killing (E 2666 kills, G 2542; V), and `2-no-stall` passed. It is a decision loop (G) or a level wait that outlasts the checkpoint (E).

## 3. F vs G vs E

| | F (Mac) | G (Mac) | E (Linux) |
|---|---|---|---|
| bundle sha256 | `9860ced3...` | `9860ced3...` | `997cf512...` (Linux build of the same tag) |
| bot commit / cfg | `1767faa24` / `bfaf8094fdc6` | same | same (V `binding at=start`) |
| harness env | `DIDLE_DEV=1 SOAK_TAP_S=1200` | same + `TRIP_MERC_GRACE_S=999999` | `DIDLE_DEV=1 SOAK_TAP_S=1200` (V doc header, samples `tap ok`) |
| hero | Macsoakf, fresh | Macsoakg, fresh | Soakg, fresh |
| first counted attempt | 21:09:28 clvl 9, `end(killed)` in 16 s | none of 8 counted | 04:03 clvl 9, chicken |

- The brief names E's engine as main-night `f2da05a42`. The E samples bind bot `1767faa24` (`binding at=start bot=1767faa24f67...`, V). The run files show no `f2da05a42`. Treat E as the rc tag build.
- Merc waiver: `TRIP_MERC_GRACE_S` is read only by the awk tripwire block of `tools/macsoak.sh` (lines 48, 136, 158; V). It is not passed to the app, so it cannot change play.
- Seeds: no seed is registered for these runs; each fresh character gets new maps (U, D2 maps re-roll per game). F's fight lasted 16 s, so its pack layout was probably easy (U, not read).
- So the difference is variance in one fight, plus defect 1 deciding whether a failure counts. It is not config or harness.

## 4. Build, harness or pace?

- **Build (V):** the cancel classification is a bot defect, and the loop it allows has no exit. That alone explains G.
- **Pace (V numbers, judgement S):** about 1 clvl per hour from clvl 7 (E: 7 at 01:50, 11 at 05:41; G: 9 at 01:10, 11 at 03:10). The +2 wait after a second failure costs about 2 h at that pace, longer than h6 leaves. Part of the cause in E.
- **Harness (V):** the tapper does what its header says. The h6 threshold (`TRIP_BR_S=21600`, commit `7da68faf9`, 2026-12-09) had no live derivation (h6diag doc), and it now has one pass (F) in three runs. That is a threshold question, not a harness bug.
- Side note (V): Mac run C's verdict reads `2-no-stall=PASS` although its samples say "The bot is stuck: no progress for 408 min" and `playcap ... parked=true`. The `TRIP_SHIPPED` header says criterion 2 "reads FAIL by design" after the park. Either the header or the stall check is out of date (U which). It does not change C's ADR 0037 verdict (parks cleanly).

## 5. Release gates for stable 0.1.7 (stand-in evidence)

Records (V): C PASS 1-9 (shipped config, parked at about 1 h, judged by the ADR 0037 "parks cleanly" rule: evidence for D only, none on progression). F aborted at about 4 h on the merc tripwire after a kill. G aborted at 6 h on h6. E aborted at 6 h on h6. ADR 0037 judges progression only on the stand-in soak. So, for progression, Mac has 0 of 2 clean stand-ins and Linux 0 of 1.

| option | for | against |
|---|---|---|
| A. Accept run C per "parks cleanly" | It is the owner's rule for the shipped soak, and C meets it. | That rule covers only the shipped soak. ADR 0037 says progression is judged on the stand-in. C carries no progression evidence, so it cannot close the stand-in gate. |
| B. Fix, then rerun one stand-in per platform (recommended) | The defect is small and local: count a safety-cancelled boss attempt as a failure (or at least stop refunding it), and leave real outside cancels (pause, shutdown, re-plan) refunded. Unit-testable with a fake clock in `internal/bot`. The rerun then tests the real build. | It needs a bot change and a new rc bundle, so 0.1.7 moves by one night. A single fight can still lose (F won 1 in 1 counted, E lost 2 in 2), so a rerun may trip h6 again on variance. |
| C. Rerun unchanged with a corrected harness (h6 record-only like h4) | Cheapest, and it tests stability for 8 h. | It hides a real loop (G). The stand-in would then prove nothing about Act 1 progression. The threshold change is a coordinator or owner call (the h4 precedent, soak-gates.md line 206). |
| D. Ship partial with waivers (h6 waived like merc in G) | E and G passed criteria 1 to 7 and 9 for 6 h. | That is two waivers on one stand-in. It is honest only as a recorded known defect for 0.1.8 (h6diag doc, option A). |

Recommendation: B. If the owner wants 0.1.7 without a bot change, take D with the defect written into the release notes, and add the h6 threshold derivation to the follow-up.

## Open (U)

- Whether counting a safety-cancelled attempt is enough. With 3 attempts and +1/+2 waits, E-like pace still reaches clvl 12 only around h7. A fix may also need a better Blood Raven pull (mana kit or add-clearing) to pass h6 reliably.
- Why Mac run C reads `no-stall=PASS` while parked (section 4).
- E's log rotation lost h1 and most of h2. Raise retention before the rerun.
