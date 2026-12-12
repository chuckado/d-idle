# Stand-in soaks E (Linux) and G (Mac): why the h6 Blood Raven tripwire fired (card h6diag, 2026-12-11)

> status: current diagnosis for gates G2/G3 of 0.1.7 (0.1.6 rc bundle, bot `1767faa24`, cfg `bfaf8094fdc6`). Read-only: nothing was started, stopped or changed. Tags: V = read in the named run file this session (times EST), S = derived from V numbers, U = unverified or inferred. Target: classic 1.14d.

## Verdict

**(b) a real bot progression defect in the rc, plus an h6 floor that was never checked against a live stand-in run.** Not a harness tap gap and not a load slowdown.

- The stand-in did not stall on a player Start: Blood Raven "started by itself" in both runs (V, below). The hero reached Burial Grounds at clvl 9 in both runs and failed to kill her.
- Load is ruled out: the bot's virtual clock equals wall time, and the unloaded lab Mac (G) failed at the same checkpoint and at the same clvl 11 as the loaded worker-host run (E).
- Where the time went: an emergency-exit loop at the Cave Level 1 entrance (E, about 1.5 h) and a Blood Raven attempt, emergency town portal and gold-gate cycle (G, 2.5 h; E, 2 h). Both are bot behaviour.

## Runs compared

| run | host | mode | result | clvl at 4 h / 6 h | Blood Raven |
|---|---|---|---|---|---|
| E | worker host, night load | stand-in (`DIDLE_DEV=1 SOAK_TAP_S=1200 TRIP_SHIPPED=0`) | abort 06:01 at sample 36, `h6: Blood Raven not dead after 21600s (clvl 11)` | 9 / 11 | started 03:57, 5 attempts, none killed (V) |
| G | lab Mac | stand-in, merc tripwire waived | abort 04:10 at sample 36, same h6 text | 10 / 11 | started 01:42, 7 attempts, none killed (V) |
| F | lab Mac | stand-in | abort by the merc tripwire | 9 at 3 h 32 | killed 21:09:45 on attempt 1, 16 s, clvl 9 (V `end(killed)`) |
| C (Linux, Mac) | both | **shipped** (`TRIP_SHIPPED=1`) | PASS | parked at clvl 5 (Linux) / clvl 4 (Mac) | never attempted |

Sources (V): `~/.cache/linuxsoak5/run-E/out/{samples.log,verdict.txt,d2bot.log*}`, `lab Mac ~/macsoak-0.1.6/run-{C,F,G}/out/*`, `~/.cache/linuxsoak4/run-C/out/samples.log`, `lab Mac ~/macsoak-0.1.6/run.sh` (`if [ $r = C ]; then ... export TRIP_SHIPPED=1`).

**Run C is no comparison.** `TRIP_SHIPPED=1` skips h4, h6, h8, gear and merc, and passes a hero the play-time cap parked (`tools/macsoak.sh` header, V). Both C runs parked after about 1 h (`playcap ... remainingSec=0 parked=true`, V) and logged "The bot is stuck: no progress for 398 min" up to the end. C says nothing about pace. Run F is the only stand-in run that killed Blood Raven, so the rc *can* do it at clvl 9 (V). It does not do it reliably.

## What the harness does (V `tools/macsoak.sh`)

- The stand-in tapper only POSTs `/api/playcap/resume` every `SOAK_TAP_S` (1200 s). It taps no quest Start. In both runs every sample shows `playcap ... parked=false` with `tap ok` every second sample (V), so the cap never parked the hero.
- It did not need a Start tap. E 03:57:32 `quest board: sisters_burial_grounds/blood_raven started by itself`, G 01:42:51 the same line (V). The ADR 0036 player-owned Start does not apply to this stand-in config.
- h6 floor: `TRIP_BR_S=21600`, added by card soaktrip2 (commit `7da68faf9`, 2026-12-09). Its card result reads "synthetic tests pass, not run against a live soak" (V). Its derivation cites the 12-08/12-09 runs, which never attempted Blood Raven (the board was untapped then). So "Blood Raven by 6 h" was a guess (U at the time). E and G are its first live checks, and F is its only pass.

## Load and clock (rules out (a) for pace)

- The `vtMs` field of the bot journal equals wall epoch milliseconds. E 03:58:21 has `vtMs 1796979501775`, and the run started at ts 1796965213 (00:00:13), so 03:58:21 is 1796979501 (V, S arithmetic). `d2dtrace` prints `"steps": 0, "ticks": 0, "virtual": 0` (V G). No lockstep clock ran, and game time is wall time.
- G ran on the lab Mac, off the worker host's night load, and reached the same clvl 11 and the same h6 FAIL (V). E's per-hour XP (about 13k/h) and kills (about 440/h) match G's (V samples). A relaunch after an emergency exit costs about 4 s (E: 71 relaunches, median 3.6 s, 4.3 min in total; V). The load did not cause the shortfall (S). Whether the worker host's load raised E's damage taken (slower reaction, so more emergency exits) is U. G shows a third as many exits without load (24 against 70; V).

## Where the time went

### E (Linux): a Cave Level 1 emergency-exit loop, then Blood Raven attempts ending in exits

The bot log covers 01:54 to 06:01 only, because rotation lost 00:00 to 01:54 (V `head -1 d2bot.log.2`).

1. **Cave Level 1 loop, about 01:15 to 02:46 (samples show area 9 from 01:20; V).** The objective was `Cave Level 2` ("Level up to 8"). Each cycle went town, Cold Plains waypoint, Cave Level 1. A pack of up to 15 was waiting at the mouth, life went from 94 to 21 in about 7 s, and the bot made an emergency exit (chicken) and bought potions. One full cycle (V):
   - `02:10:25 Entered Cave Level 1 ... life 94/94`
   - `02:10:37 relaunch {"reason":"leave","cause":"combat abort without a chicken decision"}`
   - `02:10:38 safety decision {"action":"chicken","area":9,"life":21,"maxLife":94,"heal":2}`
   - `02:10:56 trip budget: trip done {... "tripsInWindow":11,"windowMin":10,"budget":3 ...}`
   - `02:11:02 Entered Cold Plains` (the next cycle)

   That is 56 emergency exits in area 9 between 01:54:07 and 02:46 (V), and 12 town portals in area 9 in hour 02 (V). The trip budget of 3 per 10 min logs 11 trips and changes nothing (V). The objective stays `Cave Level 2` for 109 ticks in hour 02 (V). Each cycle costs about 60 gold in potions (V `town budget ... spent 60`). Clvl went from 7 at 01:50 to 8 at 02:50 (V samples).
2. **Blood Raven, 03:57 to 04:43, five attempts at clvl 9 to 10 (V).** Two attempts ended `cancelled` (emergency town portal or exit, `boss run cancelled from outside {"cause":"bot: safety town-portal"}` / `safety chicken`). Two ended `left the game to survive`, and each of those raised the wait level: `waitLevel 10`, then `waitLevel 12`. One attempt was refused, `not ready: gold 40 < 250`.
3. **Gated off from 04:43:** `quest step skipped ... not ready: clvl 10 < 12`, then `clvl 11 < 12` at 05:34. The board parked the chunk at 05:43 (`Still waiting after 60 minutes: Too hard for now: not ready: clvl 11 < 12. Training toward it.`). It released and closed it at 05:53 (V). The hero trained in Stony Field and Dark Wood until h6.

Time by area, 01:54 to 06:01 (V `area summary` minutes): Stony Field 29 %, Cold Plains 26 %, town 22.5 %, Dark Wood 6.6 %, Underground Passage 5.6 %, Blood Moor 5.2 %, Burial Grounds 2.3 %. Safety actions: 70 emergency exits and 25 emergency town portals in 4 h (V).

### G (Mac): Blood Raven attempts end in emergency town portals, then the gold gate

- 01:43:42 `blood raven: gate clvl=9 kit=ok {"gold":450}`, attempt 1. The bot found Blood Raven (`boss view: unique ... "name":"Blood Raven" ... lifePct 100`) and fought her adds (`phases: outer-clear,locate,attack,hazard:adds,retreat`). At 01:44:46 `safety decision {"action":"town-portal","life":39,"maxLife":108}` ended it, with Blood Raven at `lifePct 92`. The result was `boss run cancelled from outside {"cause":"bot: safety town-portal"}` and `attempt 0/3 end(cancelled)` (V).
- In town it bought 4 healing potions and a Town Portal scroll for 223 gold, leaving 227 (V `shop: visit ... "spent":223`). The next gate check failed with `blood raven: not ready (gold 227 < 250)`, and the bot went to farm gold (V).
- The pattern repeats: attempts at 02:50, 02:52, 02:58, 03:13, 03:22 and 03:29 all ended `cancelled` after 23 to 154 s. Between them came the gate refusals `gold 18..245 < 250` and `healing potions < 4` / `mana potions < 2 (caster)` (V). The `cancelled` attempts log as `attempt 0/3`, so they never use up the three attempts and never raise the wait level (V). The loop has no exit.
- Clvl 11 from 03:10 (5 h 01 min) to the abort. XP went from 74,337 to 87,402 in the last hour (V samples).
- Time by area, 00:15 to 04:10 (V): town 20 %, Cold Plains 20 %, Stony Field 19 %, Blood Moor 12 % (37 xp/min, gold farming; S), Cave Level 1 11 %, Underground Passage 7.5 %, Burial Grounds 5.4 %. Safety actions: 24 emergency exits and 6 emergency town portals (V).

### Hero state at the boss (both runs, V `zone entry`)

At clvl 9 the hero had life 94 to 108, def 21 to 23, `merc none`, and Charged Bolt / Fire Bolt as the planned skill (`planner shadow ... plan=Charged Bolt/7`). The Burial Grounds adds take the hero below the 40 % town-portal line before Blood Raven takes damage. F won the same fight at clvl 9 in 16 s, so the outcome swings on the pack layout (U: F's layout was not read).

## Defects (bot, rc `1767faa24`)

1. **No back-off after repeated emergency exits at the same spot** (E). The same area entrance was re-entered more than 50 times in about 1.5 h, and the trip budget (`budget 3` per 10 min) was over-run with no effect. Owner: the area-picker / safety guard. The fix is an area cooldown or an objective downgrade after N exits in one area.
2. **A cancelled Blood Raven attempt costs gold but counts as no attempt** (G, and E 03:58). `attempt 0/3 end(cancelled)` never reaches the 3-attempt cap or the wait-level raise. Each cancel spends about 200 gold on potions and a scroll, and the 250-gold kit gate then sends the bot to farm gold. The loop has no exit. Owner: the boss runner / quest board.
3. **Boss fight survival at clvl 9 to 11**: emergency town portal at 39 % life with Blood Raven at 92 % (G). This is combat and kit, not the harness (U on the root cause: adds-clearing or kiting).

## Recommendation for 0.1.7 gates G2/G3

- Do **not** rerun the same rc unchanged and expect a pass. F, E and G show that Blood Raven by 6 h passes about one run in three on this build (S, n = 3).
- Asking the owner for an h6 waiver is honest only as a recorded known defect. Both runs passed criteria 1 to 7 and 9 (stability). The h6 FAIL measures progression, and the progression gap is real. Option A, for the owner to decide: waive h6 for the 0.1.6/0.1.7 stability gate (like the merc waiver for G, `docs/probes/mac-soak-runG-2026-12-10.md`), with defects 1 and 2 filed against 0.1.8. Option B: fix defect 2 (count a cancelled attempt, or stop paying the kit gate in a loop) and defect 1, then rerun one stand-in soak per platform.
- Harness, whichever option: h6 (`TRIP_BR_S`) has one live pass in three. Either make it record-only like h4 (soakh4) or base its value on runs that tapped the board. A tripwire threshold with no live derivation should say U in the `tools/macsoak.sh` header.
- Keep log rotation in mind. E's first 1 h 54 min of bot log is gone (V), so a later diagnosis needs `d2bot.log` retention for the whole soak (more `.N` files or a larger rotation size).

## Open (U)

- Whether the worker host's night load raised E's emergency-exit count (70 in E against 24 in G). A same-seed run in the day window would settle it.
- Why the hero fell to 21 % in 7 s at the Cave Level 1 mouth (15 hostiles, `idleBy anim_lock`). That needs the combat journal of one cycle, which was not read in depth.
- F's Burial Grounds layout against G's (why one attempt won in 16 s).
