# Live game video in the d.idle window (2026-12-13, card uilivevideo)

> status: record of one run (card task-74422). Follows `docs/probes/ui-real-bot-2026-12-13.md` (which left the window unchecked). Tags: V verified (how), U unverified. No app or Go code changed.

## Setup
- Game: instance i4, throwaway Booti (Sorceress clvl 12, Rogue Encampment; started by the coordinator, provenance unknown, mechanics only). Pre-run `tools/shot.sh` showed her in town, no panel (V).
- Bot: `D2_INSTANCE=i4 tools/live.sh --bg uilivevideo d2bot --attach --ladder --watch --watch-video --watch-addr 127.0.0.1:8891 --watch-answer-addr 127.0.0.1:8892 --watch-token-file /tmp/uilv/watch.token --run-for 40m`, `D2BOT_RUN=uilivevideo-20261213`. No goals; the bot idled in town. Writes after start: 0 (V by construction: no d2cheat or write tool was run; ledger not diffed, U). Not a gate run. Token file mode 600, loopback only.
- SLIP: a first `live.sh` call without `D2_INSTANCE` resolved my agent name to i0 (the name is not in `tools/instances.conf`). It was killed within seconds, before it could attach (i0 has no game up). Brief writers: pass `D2_INSTANCE=iN` or use a mapped agent name.
- Mac: release build (`UI_MAC_DIR=maclab/uilivevideo ui/tools/mac.sh app`, build 0.1.8 at 5c742bd76, console not locked), token copied to a 0600 file on the Mac through a pipe (never argv), `DIDLE_UI_ADDR=http://127.0.0.1:8891 DIDLE_UI_TOKEN_FILE=... DIDLE_INITIAL_SECTION=live`, ssh forwards (`-L` to the bot, `-R` to the Mac). Window 1280x832.

## Is the real picture visible? V yes
`docs/ui/window-live/live-window-video.png` (full window) and `live-video-box.png` (the box): the real Rogue Encampment, correct 4:3 aspect (box 586 x 440, contain), no tearing or garbage, the game's own "Mana: 60 / 60" and belt readable. The app overlay ("Booti Level 12 Sorceress - Rogue Encampment / Idle") is readable but sits on the game's own bottom bar and covers the life globe and belt (finding 3). The top about 16 px of the picture is a dark band (U: game padding or capture border; the window grab `tools/shot.sh` of the same game was 797x578).
`live-connecting-early.png`: the in-app shot hook fires when the hero arrives, before the first frame, so it shows "Connecting to the game video..." (not a bug: `SHOT_DELAY_MS` is ignored by that path; use `SHOT_FORCE_MS=12000` for a picture).

## Focused and unfocused: what I could and could not do
- `screencapture` (by window id or by rectangle, over ssh) fails on the lab Mac ("could not create image"): no Screen Recording grant for the ssh session. So I could NOT capture the live, focused or unfocused window. The pictures above come from the app's own capture (`SHOT_OUT`, RepaintBoundary) in a separate app process launched the same way. Whether the picture keeps painting while Finder is frontmost is therefore U as a picture; the data side is V (below: bytes keep arriving and the decode cost stays).
- No app hook counts shown or painted frames (release build), and I added none. What I measured, by `ps` cputime, `nettop -p PID` bytes_in and a throwaway `flutter test` probe (not in the repo) that drives the app's own `HttpFrameSource`:

| | Focused (didle_ui activated) | Unfocused (Finder frontmost, window visible) |
|---|---|---|
| Span | 209 s, 24 samples | 209 s, 24 samples |
| CPU of one core (cputime delta) | 38.3 % | 50.4 % |
| RSS | 127 to 148 MB | 124 to 147 MB |
| Stream bytes in | 2.31 MB/s | 2.11 MB/s |
| Frames received/s (bytes / 96 kB) | about 24 (derived) | about 22 (derived) |

- V received frame rate by the app's real source: `HttpFrameSource.open(30)` on the Mac gave 489 frames in 20.0 s = 24.4 fps, median gap 40 ms, first frame after 275 ms, 800x600, 74 kB; `instantiateImageCodec` decoded every sampled frame (20 of 20).
- Decoded and painted per second: NOT measured (no hook, no screen grab). Indirect: CPU stays near 40 % because every frame is decoded (see sample below), so decode runs at roughly the received rate; the cap in `VideoPolicy` is 30.
- Gate (10 % CPU, 250 MB): RSS passes with margin (V). CPU FAILS with video playing: 38 % focused, 50 % unfocused (single 209 s run each; the unfocused figure being higher is unexplained, U, possibly noise or a different render path when not key). The earlier idle gate numbers (0.1 to 0.7 %) are without a feed.
- Where the CPU goes (V, `sample` 8 s of the focused window): about 1660 of about 2000 non-idle samples are libjpeg (`jpeg_idct_islow` 707, `ycc_rgb_convert` 595, `decode_mcu` 290, `decompress_onepass` 68), i.e. software JPEG decode of 25 frames/s of 800x600 on the Flutter io workers; Impeller text and Metal are small. The Dart part parser is not the cost. This matches the spike's estimate (about 30 % of a core).
- End-to-end latency: not measured (no timestamp in the frames, no photo of both screens). Known pieces: first frame 275 ms after connect on loopback-forward; one frame is 40 ms at 25 fps. U for the total.

## Retry and restart (V, in-app shots at fixed times)
- Bot stopped: the window shows the banner "Cannot reach the bot ... The window keeps retrying by itself." and "Bot not reachable. Retrying..." (`retry1-bot-down.png`).
- Bot restarted about 6 s after the second app launch (same token file content, so the old token still worked): the same app process, with no click, was showing the live picture 75 s after launch (`retry2-after-restart.png`): the automatic retry works. The Retry button itself was not clicked (no accessibility grant, U). The game-closed text ("Game video failed. The stream ended.", from the earlier run) was not reproduced: closing the game is not allowed here.

## Findings
1. Playing video costs 38 to 50 % of a core (gate 10 %): software JPEG decode at 24 fps. Options for the owner: lower the app cap (an `fps=12` stream halves it), a smaller or lower-quality stream, or accept the gate only for the video-off state. Decision needed.
2. `screencapture` has no Screen Recording grant over ssh on the lab Mac, so no real focused/unfocused window picture can be taken by agents; a grant (owner step) or an app-side frame counter and a "shot after N s" path that waits for the first frame would fix both gaps. `SHOT_DELAY_MS` is ignored on the default shot path.
3. The info overlay covers the game's HUD (life globe, belt); consider placing it above the picture or hiding it by default.
4. `tools/live.sh` silently falls back to i0 for an unmapped agent name.

## Cleanup
Mac app and my `flutter test` probe file removed, Mac token shredded, ssh forwards and bot job killed (`tools/agentreap.sh uilivevideo`, list empty), `tools/game.sh stop i4` run (i4 stays down; bring back: `tools/game.sh start i4`, `tools/game.sh helper i4`, OOG `start Booti`). Booti was left alive in town with no panel (V by the pre-run shot and the bot only idling; I stopped the game before taking a final shot, so the end state is not re-photographed).
