# Stock engine hazards for oracle runs (enginehaz)

> status: research note, offline. Source: `docs/research/priorart/other-bots-and-tools-2026-12-05.md` section 3.7 (d2bsng docs, MIT, read there, not re-read here). Nothing below was run on a game.

Tags: V verified, S secondary, U unverified.

## Hazards

| Hazard | Stock 1.14d game.exe | Our d2d | Wine |
|---|---|---|---|
| Clock rollover: the server step masks `timeGetTime` to 31 bits and compares signed, so the simulation stops after 2^31 ms (about 24.86 days) of clock | S (d2bsng doc, V there; also `GAME_UpdateGamesProgress` masks with `0x7FFFFFFF`, `docs/research/original-game-lockstep.md` section 2) | U: d2d is a reimplementation; not read for the same mask | U: whether `timeGetTime` counts from host boot, from wineserver start or from process start |
| Belt race: a belt drink and a pickup of a potion into the same belt column in one server frame leave an orphan potion; the next drink that moves it halts the client | S (d2bsng doc) | U: not reproduced; needs a live drill on d2d with a scripted drink plus pickup in one frame | not relevant |

## What exists

- `tools/enginehaz/clockcheck.sh` reads the host uptime (or `--ms N`), compares it with 2^31 ms and exits 1 with a WARN inside the margin (default 24 h) and with a FAIL past the boundary. `sh tools/enginehaz/clockcheck.sh --selftest` checks the arithmetic with fake values (V, ran offline).
- The script reads the HOST uptime, which is only a proxy: if Wine's `timeGetTime` starts at wineserver start (U) the real value is lower and the warning is early, never late, as long as the wineserver started after boot.

## Open questions (all U)

1. Wine clock origin. Live check, no code: in the lab prefix call `GetTickCount` through a tiny test exe (or read the game's `dword_6FD45844`, last frame time, with `mem`) twice, compare with `/proc/uptime` and with the wineserver start time.
2. d2d clock mask. Read the d2d server step for a `& 0x7FFFFFFF` compare; a unit test with a fake clock near 2^31 would settle it.
3. d2d belt race. Live drill on a throwaway character: drink and pick up a potion of the same column in one tick.

## Bot side guard (I, not built)

Never issue a ground potion pickup and a belt drink of that kind in the same tick; this is a behaviour change, so it needs its own card.
