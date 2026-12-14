# Final RC video check: real game picture, H.264 and MJPEG (2026-12-13/14, card rcfinal)

> status: record of one run (card TASK-74435). Tags: V verified (how), U unverified. No app or Go code changed. Baseline: `docs/probes/ui-live-video-2026-12-13.md` (MJPEG 38 to 50 % of a core).

## Build (V, lab Mac, console not locked)
- Source: origin/main at 4e80bdf93 (after uipubclean), clean dir `UI_MAC_DIR=maclab/rcfinal`. `ui/tools/mac.sh check` (pub get --enforce-lockfile, dart format --set-exit-if-changed, analyze, test): exit 0, "All tests passed!" (format passes). Then `mac.sh dmg`: clean pub cache verified (61 packages, lock sha256 8ca3a685...), pods, build, ad hoc sign.
- BUILD stamp: version 0.1.8, commit 4e80bdf936f437bc1025eed81ba7d9d1789fd579, stamp sha256:42f62931...b5cb2.
- dmg: `~/maclab/rcfinal/dist/d.idle-ui-0.1.8.dmg` on the lab Mac, 19,787,997 bytes, sha256 `92cce465f3828c3b807aa7fdfa065d263330449c89dfdb1c7a97ed6791df5c10`. I ran the app from `dist/d.idle-ui.app` (the folder the dmg is made from), not from the mounted dmg (U for the mounted copy).
- Audit `tools/macsign.sh --audit dist/d.idle-ui.app`: 48 items, 48 problems, every one "no-runtime no-timestamp" (the ad hoc, non-hardened test signature; expected, not a release signature). On a copy re-signed `--adhoc-test --hardened`: only "no-timestamp" remains (ad hoc cannot have one), and the hardened copy does NOT start: dyld "Library not loaded: @rpath/Ass.framework/Versions/A/Ass ... code signature" (library validation refuses frameworks with a different ad hoc identity). V. So the release must be Developer ID signed with one team id, or use the one-key fallback in docs/ui-build.md; hardened ad hoc cannot prove it.

## Run setup (V)
Bot on i4 (Booti, Sorceress clvl 12, Rogue Encampment, pre-run `tools/shot.sh i4` read: in town, no panel): `D2_INSTANCE=i4 D2BOT_RUN=rcfinal-20261214 tools/live.sh --bg rcfinal d2bot --attach --ladder --watch --watch-video --watch-video-codec auto|mjpeg --watch-token-file ...`, loopback, token file 0600 (generated on the worker host, copied to a 0600 file on the Mac through a pipe, never argv), no goals, no orders, writes after start: 0 (by construction, no cheat tool run; ledger not diffed, U). Not a gate run. The Mac reached the bot through two ssh forwards. Worker host has ffmpeg with libx264, h264_vaapi (render node present) and others. `/api/config` with `auto`: `video: {h264:true, encoder:"vaapi", container:"fmp4", url:"/stream.h264", fps:25, keyint:12}` (V). With `mjpeg`: no `video` object (V), so the app took its MJPEG path (the app fallback path is therefore tested, V). Not tested: a host with no ffmpeg at all (U; the code path is the same "no video object").

## Real picture (V)
`docs/ui/window-final/live-h264.png` (the app's own capture, 900 px wide, shrunk to 48 colours to fit the size cap): the real Rogue Encampment in the Live box, correct 4:3 aspect, no tearing or garbage, smooth in motion, the game's "Mana: 60 / 60" readable. Finding 1: the app overlay ("Booti Level 12 Sorceress - Rogue Encampment / Idle") still sits over the game's life globe and belt. The picture's top about 16 px is a dark band (U, same as the earlier probe). Smoothness is judged from the stream counters (below), not by watching: no screen recording is possible over ssh (U for "looks smooth").

## Measurements, 162 to 222 s each, same hero and scene (V: `ps` cputime delta of the app process, VTDecoderXPCService cputime delta, `nettop` bytes_in, RSS)
| | H.264 (`auto`, vaapi) | MJPEG (`--watch-video-codec mjpeg`) | Owner gate |
|---|---|---|---|
| App CPU, % of a core | 15.0 | 34.6 | <= 25 while video plays |
| VideoToolbox decoder helper | 3.7 | none | (not in the gate; added for honesty) |
| App plus helper | 18.7 | 34.6 | |
| RSS, MB (min to max) | 141 to 163 (first sample 167) | 126 to 148 | <= 250 |
| Stream rate into the app | 237 kB/s | 2176 kB/s | |
| Samples / span | 18 / 172 s | 23 / 222 s | >= 120 s |
Verdict: H.264 passes the CPU gate (15.0 %, 18.7 % with the helper), RSS passes in both. MJPEG fails 25 % (34.6 %, consistent with the 38 % baseline): H.264 cuts app CPU by 57 % and the network by 9x. The first H.264 samples (25 s after start) show about 167 MB RSS settling to 145 MB (V).
- Frame rate: the server side, V: 12 s of `/stream.h264` from the worker host was 291 fMP4 fragments and `ffprobe -count_frames` 291 frames, Main profile 800x600 (about 24 to 25 fps), 216 kB/s. The app does not cap below it (docs/research/h264-app-2026-12-13.md), the steady 237 kB/s against 216 kB/s of the server stream says it receives all of it. Frames decoded and painted per second by the app: NOT measured (no counter in the release build), so "cap/native >= 25 fps" is S (the app has no cap, the stream is 25 fps), not V in the player.
- Startup to first frame: not measured for H.264 (U). The bot's relay starts ffmpeg on the first viewer.
- Glass-to-glass latency: NOT measured (no timestamp in frames, no way to photograph both screens; screencapture has no Screen Recording grant over ssh). Known: keyint 12 (0.5 s) plus the player's buffer, U in total.

## Focused versus unfocused: not as asked (U)
At the first sample of both runs `lsappinfo front` reported `UserNotificationCenter` as the frontmost application, i.e. a system dialog at the Mac console (U which one; the Mac firewall is on and a "accept incoming connections" prompt for the new binary is the likely cause; the app only connects to loopback). So neither run was "focused" and both are effectively UNFOCUSED with a dialog in front: the numbers above are the not-key case (the window was visible behind or beside the dialog, U exactly). A true focused run needs the dialog dismissed by the owner (or the firewall rule allowed once) and the app frontmost. The coordinator-approved unfocused command was not run: the exact string needed is `osascript -e 'tell application "Finder" to activate'` over ssh to the Mac after the app starts (NOT approved, not run). Dialog-in-front plays video at 15 % is a pessimistic-or-equal case for video keeping playing: the byte counters kept moving the whole time (V), that the picture kept painting is U.

## Retry (V, in-app shots)
- Bot stopped, app started: `docs/ui/window-final/retry-down.png` shows "Cannot reach the bot at http://127.0.0.1:8891 ... The window keeps retrying by itself." and "Bot not reachable. Retrying...".
- Bot (auto codec) restarted about 40 s after that app launched; the same app process, no click, shows the live H.264 picture at 75 s (`retry-after.png`, V). The Retry button itself was not clicked (U).

## Bugs and findings
1. Overlay covers the game's HUD (life globe and belt) in Live (repeat of the earlier finding 3).
2. Hardened ad hoc signing makes the app unlaunchable (dyld library validation); the real Developer ID path is unproven (U, owner step).
3. A system dialog took the Mac console during the run; a focused measurement needs it cleared (owner or coordinator).
4. The release app has no frame counter or timestamp, so cap/native fps and glass-to-glass latency cannot be measured by an agent. A debug env var printing decoded and painted frames per second would close both (app card, not here).
5. No app-side check for ffmpeg exists or is needed; `auto` fell back as documented (`mjpeg` forced; the "no encoder" case itself U).

## Cleanup (V)
Bot job killed, ssh forwards and agentrun records reaped (`tools/agentreap.sh rcfinal`, list shows none of mine), Mac app not running, Mac token removed, hardened test copy removed, worker-host token dir removed, `tools/game.sh stop i4` run (i4 stopped). Booti was only idling in town; no write was made. Not re-photographed after stop. Bring back: `tools/game.sh start i4`, `tools/game.sh helper i4`, OOG `start Booti`. Left on the Mac: `~/maclab/rcfinal` (build, dmg, logs).
