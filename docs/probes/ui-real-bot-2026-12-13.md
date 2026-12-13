# d.idle app against a real running bot (2026-12-13, card uireal2)

> status: record of one run. Follows `docs/research/ui-real-bot-smoke-2026-12-13.md` (a Proving Ground bot, no game picture). Tags: V verified (how), U unverified.

## Setup
- Live: instance i4, character Booti (Sorceress clvl 12, Rogue Encampment, started by the coordinator before this run, not created by me; its provenance is not in `docs/probes/test-characters.md` and I did no setup write: treat as unknown, mechanics only). Bot: `tools/live.sh --bg livebot d2bot --attach --ladder --watch --watch-video --watch-addr 127.0.0.1:8891 --watch-answer-addr 127.0.0.1:8892 --watch-token-file <file> --run-for 12m` (no goals: the bot idled in town). Token file mode 600 (V: stat). Loopback only.
- Writes after start: 0 (V by construction: no d2cheat or other write tool was run; the bot only reads memory and the character stayed idle in town; the ledger file was not diffed, U). Not a measured gate run.
- Non-game: Proving Ground `board.sm.stop-cascades` (Paladin, seed 11, CHEATED setup, mechanics only) on the builder via `ui/tools/realbot2.sh` (new, runs the scenario, `botsample.sh`, and a pause/resume post).

## Live data per section (real game bot, i4)
| Section / route | Result |
|---|---|
| Live hero, glance, uptime, history, hero/points, config, commands | V HTTP 200, real data (Booti, area, life/mana, xp, "Idle", need "Sisters' Burial Grounds is ready: Start") |
| Quests | V 200, 13 kB, real board |
| Hero loadout, codex | V 200 (2.7 kB, 743 B) |
| Orders | V 200, empty list, areas offered |
| Alerts | V 200, locked teaser (`open:false`) |
| Journal, log?tab=now | V 200, small (73, 55 B) |
| Vault, Characters | FINDING: `GET /api/vault` and `/api/characters` answer 404 on this `--attach` bot, while the Proving Ground bot served both (V 200 x13 samples). The app's Vault and Characters sections would show their error or empty state against an attach-mode bot (U: window not run, Mac console locked). Cause not investigated (probably routes mounted only by the managed or scenario launcher) |
| Settings updater (`/api/update/*`) | V 404 on both bots: Updates section hidden (known, app-bundle supervisor serves it) |
| Events | V SSE `hello` then `change` events with topics (`glance`) |

## Action: pause then resume
V live (i4): `POST :8892/api/pause {"on":true}` 200 `{"ok":true,"state":"going_home","reason":"waiting for a safe moment to go home"}`, GET shows `going_home`; `{"on":false}` 200 `{"state":"running"}`, GET `running`. Same on the Proving Ground bot. Posted by curl with the bearer token (as `HttpLiveApi.post` does), not by a click in the window (U).

## Live video, /stream at the cap 25 fps (65 s each, x11 source)
| Client | Frames | fps | Gap median / p95 / max | Gaps over 80 ms |
|---|---|---|---|---|
| Python on the worker host, loopback | 1626 | 25.01 (every 10 s window 25.0 to 25.1) | 39.9 / 43.6 / 51.7 ms | 0 |
| Dart on the lab Mac mini through `ssh -R` (headless `dart run`, the same HTTP client family as the app) | 1620 | 25.01 | 40.1 / 44.9 / 53.8 ms | 0 |

V: native 25 fps reached the client with no dropped frames and no stall over 54 ms. Frames average 96 kB (about 2.4 MB/s, about 19 Mbit/s): fine on the LAN, heavy for a slow remote link (finding: quality default 5; a lower `--watch-video-quality` or a lower fps would be needed there). Decode in the Flutter window: U (console locked, see below), so decode time and frames shown per second in the app are not measured; only receipt is.

## Mac and launcher checks
- `ui/tools/mac.sh locked`: console LOCKED, so no window was started (rule: stop, report). Left alone.
- `ui/tools/mac.sh check` on the Mac (non-window): `pub get --enforce-lockfile` ok, `flutter analyze` no issues, `flutter test` +303 ~1 -4. FINDINGS (origin/main 89c21c65e): `dart format --set-exit-if-changed` reformats `test/feed_gold_test.dart`; the four `test/shell_golden_test.dart` cases (expanded, collapsed, narrow, wide) fail on the Mac (not investigated: probably stale pixel refs, `mac.sh sync` was run first).
- Launcher: `go test -p 1 ./cmd/didlebundle` ok (V): argv, env `DIDLE_UI_ADDR` / `DIDLE_UI_TOKEN_FILE`, token copy modes 0600/0700. The packaged launcher against a real window: U.

## Findings to file
1. Attach-mode bot answers 404 for `/api/vault` and `/api/characters`.
2. Mac `flutter test`: 4 shell golden failures; `feed_gold_test.dart` not formatted.
3. 19 Mbit/s video at quality 5.
4. `--goals idle` needs minutes (`idle:N` form is not accepted either); no way to start the bot with an idle goal from the flag text.

## Left unchecked (U)
The Flutter window against a real bot (locked Mac console), decode and render fps, click-through pause/resume, the ladder's `ladder/away-spool` WARN (harmless).

Stopped at the end: bot job killed, `tools/game.sh stop i4` run (i4 stays down; bring back: `game.sh start i4`, `game.sh helper i4`, then OOG `start Booti`). Character left alive in town (screenshot V, no panels).
