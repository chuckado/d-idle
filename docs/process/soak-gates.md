# Soak gates: what must be green before an 8 h soak starts

> status: current (card soaktrip, 2026-12-09). Source: `docs/research/setup-failures-fable-review-2026-12-09.md` (root causes C2 "the expensive run is the first test of its own setup" and C3 "verdicts fail open", recommendation 2). Tags: V = read in a named file or log today, S = from another doc, U = unverified.

An 8 h soak is an endurance test. It must never be the first test of the configuration it runs: the three bundle soaks of 12-08/09 (16 soak-hours) and the three of 12-03 ran a hero that could not progress (no plan locked, gear and quests player-gated) and the harness could not say so. The order below puts a check of minutes before a check of hours before the soak.

## The order

1. **effcfg first.** The resolved-config dump (`didle --dry-run --json`, `d2bot --effective-config`, card effcfg) asserts the release preset, engine flags and plan source against `release/features.json` in seconds. Until it lands, the soak harness carries its own short table of required engine flags (`TRIP_FLAGS` in `tools/macsoak.sh`, S: a flag implies its capability in the fork build: `--vault-pay` is `vault.paygold`, `--read-combat` is `read.combat-events`, `--item-verbs` the item verbs; keep it equal to `D2DArgs` in `cmd/didlebundle/plan.go`). When effcfg merges, replace that table with its list.
2. **The accelerated app-preset row.** Scenario `app.preset-fresh-andariel` (`tools/provingground/scenarios/apppreset.json`, seeds 5300 to 5303 in `data/seeds/heldout.d/soaktrip.json`): a fresh Paladin and a fresh Sorceress on the app's own knob preset, default plan, no board taps, no setup write (label Earned), lockstep, expected to kill Andariel. V (review, driver.log of ten runs): a fresh Paladin reaches Andariel in 19 to 41 wall minutes on the lab host; the row's wall budget is 75 minutes. Its `trigger.knobs` equal `dIdleTuning` in `cmd/d2bot/ladder.go`; `TestAppPresetRowKnobsEqualDIdleTuning` fails when they drift. Run it on the lab host (the coordinator starts it):
   ```
   tools/labmac.sh run --host m4 --ttl 5400 run -id app.preset-fresh-andariel -class Paladin -seed 5300 -parallel 1
   tools/labmac.sh run --host m4 --ttl 5400 run -id app.preset-fresh-andariel -class Sorceress -seed 5301 -parallel 1
   ```
   (the same `labmac.sh run ... run -id ROW -class C -seed S` shape as `tools/provingground/levelfresh.sh`; add seeds 5302, 5303 for a 4-seed read.) GREEN = `boss_killed Andariel`, `writes after start: 0`. What the row does NOT prove: the vault knobs and `items.ladderRunewords` are inert in the lab (measured runs force the vault knobs off, `--vault-pay` is refused under lockstep, the lab runner passes no `--ladder-runewords`), and U: whether the quest board starts chunks by itself in a scenario run without `--ladder`; if no quest has started by game minute 30 of the first run the row needs the board harness first.
3. **The soak, with tripwires.** `tools/macsoak.sh` (the Mac and the Linux soak; the Windows script in the ops repo should copy the table) evaluates progression checkpoints in the sampler and aborts the soak at the first miss: `didle stop`, logs copied, `verdict.txt` written with an `ABORTED by tripwire` line, exit 3. A missing input is a FAIL, never UNKNOWN. `--verdict-only DIR` re-judges a folder with the same checkpoints (criterion `8-tripwires`).

| Checkpoint | Elapsed | Must hold (all read from `samples.log`) |
|---|---|---|
| m10 | 10 min | plan source `default` or `chosen`; at least 1 `auto-alloc` line (a point was spent); `D2BOT_RUN` not set in the harness env; hero level above 1 and kills at least 30; every flag of `TRIP_FLAGS` on the engine command line |
| h1 | 1 h | clvl at least 4; defence above 6 (the starter value, so something was equipped) |
| merc | any sample | owed only after Blood Raven: once the sampler has seen the kill (`br=`: bot log `blood raven: attempt N/M end(killed)` or `merc: claiming the free rogue`), a merc field still `none` or missing `TRIP_MERC_GRACE_S` (1800 s) later fails. Before Blood Raven a merc of `none` is healthy |
| h6 | 6 h | Blood Raven dead (`br=` set; `TRIP_BR_S` 21600), else the run made no progress |
| h4 | 4 h | clvl at least 10; Cold Plains (area 3) or beyond reached |
| h8 | 8 h | clvl at least 14 (the 12-08 soak stalled at 13) |

Thresholds are one table at the top of `tools/macsoak.sh` (`TRIP_*`, environment overrides). Derivation (V: `docs/probes/linux-soak-0.1.6-2026-12-09.md` minute lines and the 12-09 soak `samples.log`): the stalled run was clvl 5 at minute 46, 6 at 77, 10 at 235 and 13 at 414; the 12-09 default-plan run was clvl 4 at 25, 5 at 50, 6 at 80; kills at minute 10 were 77 to 85. The floors sit one level or more below both runs, so a healthy default-plan Sorceress passes and the 12-08 symptom (no gear, no merc, plateau at 13) fails at hour 1, 6 or 8 (merc: V, the 12-09 soak was clvl 7 on Den of Evil at 2 h 14 with merc none and Blood Raven not yet attempted, so an hour-2 merc check would have aborted a healthy run; the free rogue is a Blood Raven reward claimed from Kashya, d2dwire.go:101 and leveling.go rogueClaimStep wire that claim; only the PAID hire has no window reader, internal/d2dmerc/d2dmerc.go:23) instead of after 8 hours. Paladin uses the same numbers (U: no 1x Paladin soak exists; tune after the first one).

## Two verdict rules (2026-12-10)

- **Shipped-config soak (`TRIP_SHIPPED=1`) passes on a clean park.** The hero parks at the first player-owned wall (`Parked: waiting for you`, the `playcap ... parked=true` sample lines) with no crash, memory, disk or death problem. Progression (clvl, Blood Raven, the h4 and h8 floors) is judged only on the stand-in soak (`DIDLE_DEV=1` with taps, `TRIP_SHIPPED=0`). Source: owner decision 2026-12-10 ("Parks cleanly"). V: `tools/macsoak.sh` header and `tripeval` already implement it.
- **Stand-in h4 clvl floor (10 at 4 h) is record-only.** A miss prints a warning and a `NOTE record-only: h4: ...` on the verdict line; crash, stall, memory, deaths, disk, the h4 area check and the final h8 floor (clvl 14 at 8 h) still FAIL. Source: coordinator choice 2026-12-10 (not an owner decision), reason: two rc builds both reached clvl 9 at 4 h (#2624, #2625). V: `tools/macsoak.sh` on branch `agent/soakh4`, commit 642acb2c7 (read, not run here); until it merges the table above still shows the hard h4 floor.

## Not done here
- Tests: `bash tools/macsoak_test.sh` (synthetic samples, one pass and the fail cases per checkpoint, plus a live-loop abort against a fake bundle).
- The Windows 8 h soak is not a hard gate for the stable release; only the Windows smoke (`tools/winsoak.sh smoke`, release gate G4) is required (owner 2026-12-10).
- The Windows and ops-repo soak scripts are not changed (not in this repo); copy the `TRIP_*` table and `tripeval` from `tools/macsoak.sh`.
- Not run: the app-preset row (needs the lab host) and the tripwires against a real bundle (the field names `auto-alloc: clvl`, `"msg":"zone entry"` with `merc` and `def`, and the engine argv are V on the 12-09 soak's bot.log; the argv grep is U on macOS).

- Baseline note (2026-12-16, coordinator): baselines taken up to 2026-12-16, including the 12-16 earned Andariel drain (deaths 41/37, boss-run 44/36), ran with `items.ladderRunewords` 0. From the merge of ladderrw on, d2d starts get `--ladder-runewords` unless a scenario sets the knob to 0; a comparison across that line must say so.
