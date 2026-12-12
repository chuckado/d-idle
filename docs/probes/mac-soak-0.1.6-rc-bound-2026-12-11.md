# Mac 8 h soak of the bound 0.1.6 release candidate bundle (M4, 2026-12-11)

> status: Body from tools/macsoak-gate-evidence.sh. Tags: V = verified (how), U = unverified.

## Binding

- expected: bundle sha256 `9860ced38cffd8a9781777bede1fcdaad470b29ae0765015be9a67ffaa5b89fc`, bot commit `1767faa24`, effective config hash `bfaf8094fdc6` (features check ok).
- C: OK. D: OK. (V: the `binding` lines of each samples.log, at start and end.)

## Runs

- C, shipped config (TRIP_SHIPPED=1, no player; the play-time cap parks the hero): 48 of 48 samples, stopped.
- D, stand-in player (DIDLE_DEV=1, SOAK_TAP_S=1200): 36 of 48 samples, planned 48 x 600 s, stopped.

## Verdict lines (macsoak.sh --verdict-only, V)

```
C: verdict 1-no-crash=PASS 2-no-stall=PASS 3-memory=PASS 4-deaths=PASS 5-clean-stop=PASS 6-disk=PASS 7-points-spent=PASS 8-tripwires=PASS 9-config=PASS (deaths max 0, d2d max rss 777232kB, log 13320kB, ran 48 of 48 samples)
D: verdict 1-no-crash=PASS 2-no-stall=PASS 3-memory=PASS 4-deaths=PASS 5-clean-stop=PASS 6-disk=PASS 7-points-spent=PASS 8-tripwires=FAIL(h6: Blood Raven not dead after 21600s (clvl 11);) 9-config=PASS (deaths max 0, d2d max rss 1070240kB, log 21260kB, ran 36 of 48 samples)
```

Owner rule applied to C: the shipped soak passes when the hero parks cleanly; the h4 clvl floor is record-only.

## Gate

Run C (rc-bound, shipped config) PASSED all 9 criteria (48 of 48 samples). The stand-in progression half (run D) is WAIVED by the owner (2026-12-11): the hero stalled at Blood Raven (h6 tripwire, sample 36 of 48); fix in 0.1.8.

Tool output, quoted as evidence and not as the final marker: `GATE G3: PARTIAL (D ended at sample 36 of 48; D hard tripwire fired; D 8-tripwires=FAIL(h6: Blood Raven not dead after 21600s (clvl 11);))`

GATE G3: WAIVED
