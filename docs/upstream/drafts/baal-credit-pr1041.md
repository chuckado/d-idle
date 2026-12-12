# Baal kill credit, upstream PR 1041: CodeRabbit round 1

Branch `didle/baal-credit-pr` on the public fork, PR head commit 18e00ac49, fix commit ca68cfa0d (also on the private fork remote).

| Finding | Verdict | What was done |
| --- | --- | --- |
| Major: `mon_bin` sized `kBaal + 1` but `act5_kill` also reads rows 0x2c0, 0x2c1, 0x2c5 | Valid (V: the reads are at act5.cpp in the Tristram uber loop; the vector had 545 entries) | `mon_bin.resize(0x2c6)`; `test_baal_kill_credit` rebuilt and run on the worker host at nice 19, all rows ok (V) |
| Minor: freeze the oracle answers as `tests/*_cases.inc` with the generator on line 1 | Rejected | The test holds five small expected rows per difficulty; the 264-case oracle run comes from emulator tooling that is not in the upstream repo, so no generator can be named. Revisit if that script is ever upstreamed |

Replies were posted to both CodeRabbit threads (the replies, not the maintainer). Threads are left open for CodeRabbit to resolve.
