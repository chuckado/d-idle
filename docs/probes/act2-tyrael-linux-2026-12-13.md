# Tyrael door patch on Linux: root cause and a line-20261209 build (2026-12-13, card tyraellinux)

> status: finding. Follow-up to docs/probes/act2-tyrael-rerun-2026-12-13.md (Mac lab GREEN 3/3) and the engineflip flip-log (ops repo, docs/fork-rebase-runbook.md section 8: Linux RED 0/3). Every run is a CHEATED setup (SETUP verbs), Unverified, mechanics only; `writes after start: 0`. Linux = the worker host's local lab slots (headless, `nice 19`, one run at a time).

## 1. Root cause: not the engine, the earlier Linux RED did not run the patched binary
- V (same host, same bot tree, same data dir the lab data dir, same class and seed, only the engine binary changed, `drill.act2.duriel.stepexec` Paladin seed 11, one rep each):
  - `d2d.tyraeldoor-20261212-9137b431-linuxbuild` (sha256 ca7558f1...b709, the binary the flip attempt called RED): GREEN, record 14 = 0x292c; the engine log shows `Duriel is dead`, `door 8: mode OP`, 28 ms later `door 8: mode ON`; the bot talks to Tyrael (class 251) and the portal opens.
  - `d2d.line20261209-e882f88b-linuxbuild` (the current default, control): RED, record 14 = 0x0024, `npc class 251 is not in the part of area 73 the hero can walk` (the exact symptom of the flip attempt). A first control rep was BLOCKED (selfcheck: potions) and a second ended with Duriel not killed (0x0000): setup/fight flakes, not the door.
- So the binary built from the patch works on Linux. The earlier "RED 0/3 with the patched binary" was a run that used the default engine (S: the PG wrapper took `d2d.current`, i.e. `PG_D2D_BIN` did not reach the slot; the RED text is identical to the control, and `RUN.txt`/effcfg do not record the real binary, effcfg `engine.pin` only echoes the pin file). Not proved how that one run was launched (U).
- Hypotheses checked: (a) data/MPQ tables: no, same data dir GREEN and RED depending only on the binary; (b) flag or env gating: no, the patch has none, both runs use `--lockstep --lab-verbs`; (c) frame timing: no, door ON 28 ms (12 frames) after death on Linux; (d) a missing dependency commit: no, the patch alone on the 12-08 line works.
- Side finding (bot, U): the step executor still logs `talk_tyrael outcome failed acts 2` after the reward bit is set (already in the M4 rerun doc section 4); not a blocker.

## 2. New binary on the current default line
- Fork branch `didle/tyraeldoor-on-line20261209` = `didle/line-20261209` (e882f88bd) + cherry-pick of 9137b431a (`-x`) = 29e0d5786, clean cherry-pick. Pushed to the fork's private remote the same day; tag `tyraeldoor-line20261209` (the builder script needs a ref without a slash for the artifact name) also pushed.
- Built on the fork builder container (`tools/build-fork.sh tyraeldoor-line20261209 --jobs 3`, about 10 min): `<lab fork bin>/d2d.tyraeldoor-line20261209-29e0d578-linuxbuild`, sha256 788d47d17015a3ebca3c46c8058e5b08513a81facff25eaf6332f05019cb3e6a (19984904 bytes). Contains the 17 CI/portability files the 12-09 line has and the patch. `d2d.current` was NOT touched.

## 3. Drills on it (CHEATED setup, Paladin seed 11)
Binary `d2d.tyraeldoor-line20261209-29e0d578-linuxbuild`, `PG_D2D_BIN` set, local lab slot 0, `-parallel 1`.

| Row | Result |
|---|---|
| drill.act2.duriel.stepexec Paladin 11, -repeat 3 | GREEN 2/3 (gate needs 2). Reps: 0x202c GREEN, 0x0000 RED, 0x292c GREEN. The RED rep never killed Duriel (record 14 0x0000, so the door code is not reached); the same no-kill rep happened once on the unpatched control, so it is a fight flake of this drill on Linux, not the door. |
| drill.act2.sail | GREEN 1/1 |
| town.resupply | GREEN 1/1 |

Not run: combat.point-spell-hits (RED on the current default as well, pre-existing, per the flip log).

## 4. Flip commands (owner decides)
```
ln -sfn d2d.tyraeldoor-line20261209-29e0d578-linuxbuild <lab fork bin>/d2d.current
# rollback
ln -sfn d2d.line20261209-e882f88b-linuxbuild <lab fork bin>/d2d.current
```
To pin one job without flipping: `D2D_LAB_BIN=<file>` for scripts that use tools/lib/d2dbin.sh, `PG_D2D_BIN=<file>` for tools/provingground/run.sh (verify with `readlink /proc/<d2d pid>/exe` while it runs; I did).
