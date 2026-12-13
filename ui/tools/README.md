# ui/tools: UI gates (card TASK-69113)

`ui/tools/gates.sh [--fast]` runs everything on the lab Mac mini (via `mac.sh`, own window only) and prints one table; exit 1 on a HARD fail.

| Gate | Kind | Rule |
|---|---|---|
| static (format, analyze, test, `pub get --enforce-lockfile`) | HARD | `mac.sh check` |
| cpu focused (idle), per section | HARD | <= 10 % of one core (ps cputime delta, 30 s after 60 s settle), for each of live, vault, quests, alerts, journal, hero, characters, orders, settings (the nine shell sections; Progress and Video are parts of live; opened by `DIDLE_INITIAL_SECTION`, no keystrokes) |
| cpu unfocused (Finder active), per section | HARD | <= 10 % |
| rss, per section | HARD | <= 250 MB (peak of the two idle scenarios of that section) |
| cpu active | INFO | tab-key presses into our own window; never fails (needs Accessibility, else it reads as idle) |
| pixel per section | INFO until set | real-window capture (`SHOT_OUT`, RepaintBoundary, `SHOT_SECTION`) vs `docs/research/data/bake-flutter/bake-flutter-live.png` (live) and `gates-<section>.png` (the other eight) |

A hard-gate scenario that did not run counts as FAIL, a whole section included. `--fast` measures live and vault only (15 s settle, 10 s window). Thresholds live in `gates_lib.py`, tested by `python3 -I ui/tools/test_gates.py` (boundary values, missing data, CLI and `tools/ci/ui-gates.sh` exit codes with a seeded failure).

Pixel diff: a pixel differs at level L when its largest |R,G,B| difference is above L (alpha ignored); the table prints the percent over 0, 2 and 10. `gates.conf` holds the tolerance (`pixel_tol_level`, `pixel_max_pct`); it is UNSET (owner decision pending), so the rows are INFO. A size mismatch is reported (FAIL once a tolerance is set).
`gates_cli.py diff NEW REF` prints the percentages. `gates_cli.py bless NEW REF` copies a capture over a reference; humans only, it refuses when `CI` is set and no workflow may call it.

## CI wiring proposal (not enabled)
- `tools/ci/ui-gates.sh` (static steps, needs Flutter; `UI_GATES_MAC=1` runs them on the Mac) is NOT called from `tools/ci/check.sh`.
- Proposal: a separate workflow job, `runs-on` the lab Mac self-hosted runner, `continue-on-error: true`, not a required check, running `ui/tools/gates.sh`; promote to required after two weeks of green runs and the owner's tolerance. Until then main CI is judged by the existing workflow only, so a Mac outage cannot hold the merge queue.
