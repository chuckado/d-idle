# Mac stand-in soak run G: start record (merc tripwire waived)

> status: current record for gate G3 evidence (0.1.6 rc bundle). Tags: V = observed on the lab Mac mini this session, U = unverified.

## Waiver

merc tripwire (item 8) waived by owner decision 2026-12-10: run F aborted at 4 h because the rc bot did not claim the free Rogue after Blood Raven (probable bot gap, 0.1.8/0.1.9); all other checks pass; run G is the same bundle with TRIP_MERC_GRACE_S=999999. No harness or bot change; the env knob is the existing one in `tools/macsoak.sh`. Any later re-judging of G (`--verdict-only`, evidence script) must carry the same env or criterion 8 reads FAIL again.

## Run (V)

- Bundle sha256 `9860ced38cffd8a9781777bede1fcdaad470b29ae0765015be9a67ffaa5b89fc` (checked against the tarball before extracting), bot `1767faa24`, cfg `bfaf8094fdc6`, hero Macsoakg Sorceress, `DIDLE_DEV=1 SOAK_TAP_S=1200 TRIP_SHIPPED=0 TRIP_MERC_GRACE_S=999999`.
- Start 2026-12-10 22:09:37 EST (ts 1796958577); planned 48 samples x 600 s; expected end 2026-12-11 06:09:37 EST (8 h).
- Steps as in `mac-soak-runF-abort-2026-12-10.md`: bundle extracted to `~/macsoak-0.1.6/run-G/bundle`, game copy `~/Games/Diablo II soak-G` (MPQs only, no save), `tools-G/macsoak.sh` copied from `tools-F`, `run-G.sh` made from `run-F.sh` by sed (the four edits checked with grep). Run F's `out/` and `home/` untouched; run C untouched.
- Launched on the lab Mac mini only, as labrun detached job `20261210-220935-17f63e-7ec547` (`labrun jobs`, `labrun watch <id>`).
- Disk on the Mac data volume: 11 GiB free before, 9.8 GiB after the game copy and run start. Nothing was cleaned or removed.
- The Mac was loaded (load 9 to 14 on 10 cores) by other work at the start; the h1 (clvl 4) and h8 (clvl 14) floors can be hit by slowness, not by the bot.

## Poll

    ssh <mac worker> 'tail -n 5 ~/macsoak-0.1.6/run-G/out/samples.log | cut -c1-200'

After the end: `MAC_LABRUN_HOST=<mac worker> STANDIN_RUN=G tools/macsoak-gate-evidence.sh --fetch`, then judge with the waiver env above.
