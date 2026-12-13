# Live game video transport spike: is MJPEG good enough for the first RC? (2026-12-13)

> status: spike result for the owner. Docs and prototype only; no Go or `ui/` change. Branch `agent/vspike`. Tags: V = measured or read this session (how is said), S = from another repo doc or a fetched page I did not re-run, U = unverified or an estimate. Target is classic 1.14d; nothing here is D2R. Prototype and raw numbers: `docs/research/data/video-spike/`.

## 0. Verdict in five lines

1. Owner rule (coordinator, 2026-12-13): the transport must be able to REACH the game's native full-speed fps. Native is 25 fps (section 1).
2. The MJPEG transport CAN reach 25 fps on the server and over loopback with low CPU (relay 0.7 % of a core, V). It does NOT reach it as shipped: the Flutter policy caps at 10 fps (`VideoPolicy.maxFps`), the x11 capture defaults to 15 fps, and `d2dview` rounds 25 fps down to 20 (section 5). All three are knobs, not design limits.
3. The cost that matters is on the Flutter side: the engine's JPEG decode took about 36 % of a core at 30 fps on the lab Mac mini (S, an earlier spike), so about 30 % at 25 fps (derived). That is foreground-only and no gate covers it (ADR 0038 item 6), but it is the number to watch.
4. H.264 is far smaller on the wire (about 29 times at equal SSIM on my synthetic frames, an upper bound) and costs about the same encode CPU, but it needs a decoder package on the Flutter side that does not exist in the app today, and a Go-side change. It is the post-RC path, not the RC path.
5. RECOMMENDATION: keep MJPEG for the RC, behind the existing `FrameSource` seam, with three knob changes so it can reach 25 fps (section 8). Measure the decode cost on the real app at 25 fps before RC (card for uilive), and prototype the lossless palfeed decoder in Dart as the first post-RC step (no new package), H.264 only if the measured bytes or decode CPU demand it.

## 1. Native full-speed fps (V by reading)

- D2 1.14d game logic runs 25 frames per second, 40 ms per tick: `docs/d2-1.14d-memory.md` line 322 ("D2 runs 25 FPS logic (R)"), and `docs/viewer-fps.md` line 6 ("d2d draws 25 fps in real time"). The viewer requirement written 2026-11-10 is "at least 12.5, as close to 25 as we can get". V (read).
- d2d (the reimplementation) renders at a 60 Hz draw cadence and the frame feed ring is written on every drawn frame; a viewer samples every k-th draw (`docs/video-feed.md` line 228, V read). So the picture can in principle be sampled above 25 fps, but game state changes at 25 Hz: more than 25 fps shows interpolation only (U, I did not check whether d2d interpolates movement between ticks). I use 25 fps as the pass line and report 60 fps ceilings where cheap.
- Lockstep and time-scale runs (`--lockstep`, `--time-scale`, bot at 46x to 62x real time, `docs/d2d-loop.md`): there is no real-time stream to match. Lockstep draws only on request (`docs/d2d-lab6.md`: "10 fps draw cadence, no render except step n render or screenshot", V read), and the existing sampled view says about 1 frame per 100+ virtual ticks in fast mode (`cmd/d2watch/web/app.js` line 189, V read). The owner rule therefore applies to real-time play (the app's normal mode); in fast modes the transport shows sampled frames and nothing can show "every frame" at 50x.

## 2. How the capture works today (V, code read)

| Item | Fact | Source |
|---|---|---|
| Two relays exist | `cmd/d2watch` (dev watcher, `/stream/<id>`, viewer limit) and `internal/watch/video.go` (the bot's own `/stream`, which `ui/` uses) | `ui/lib/state/video_model.dart` header, `cmd/d2watch/stream.go` |
| Source for the app (`internal/watch/video.go`) | `--watch-video-source x11`: persistent `ffmpeg -f x11grab` of the instance's private display, `-c:v mjpeg -q:v 5`, `-framerate 15` default, max 30; or `tap`: d2dview's `/frame` (d2d has no display) | `internal/watch/capture.go` lines 14 to 64, `cmd/d2bot/ladder.go` lines 152 to 155 |
| Who encodes | x11: ffmpeg, once per instance, shared by all viewers. tap: `d2dview` (Go `image/jpeg`, quality 72 default, `-frame-half` option) from the RGBA ring | `cmd/d2dview/main.go` lines 49 to 51 |
| Resolution | 800x600 game frame (d2d RGBA ring; the Flutter model says aspect 4/3 from `docs/probes/video-feed-2026-11-15.md`); the x11 grab is whatever the private display shows (not measured here) | `video_model.dart`, probe doc |
| Relay | latest frame wins per client, per-part write deadline, duplicates withheld up to 1 s, viewers capped (default 3), capture stops 5 s after the last viewer | `internal/watch/video.go` lines 16 to 60, 100 to 160 |
| Client rate cap | `?fps=N` 1 to 30; Flutter sends `maxFps` (10 by default) | `video.go` line 247, `video_model.dart` `VideoPolicy` |
| Flutter decode | `decodeImageFromList` (engine decoder), one decoded image held, newest frame wins | `ui/lib/panels/video_panel.dart` lines 106 to 125 |

Other pieces that already exist and matter later: a lossless delta feed `/stream.pfeed` (`internal/watch/palfeed.go`, V `serve.go` line 57) and `docs/probes/video-feed-2026-11-15.md` with its numbers on real d2d frames (S).

## 3. Method and what is NOT real (read this before the numbers)

- No game was started and no screen captured. I have no recorded d2d frames in the repo (the probe frames stayed on the builder, never committed, S). I wrote a synthetic 800x600 sequence at 25 fps, 400 frames (`genframes.go.txt`): isometric noisy ground that scrolls by whole pixels, a river, a hero, six wandering monsters, spell blobs, a HUD with orbs and belt, and an inventory-like panel; four scenes of 100 frames (idle, walk, fight, panel).
- Calibration: the ground noise amplitude is set so the mean Go JPEG q72 frame is 69 KB, matching the real d2d frames measured earlier (68 to 79 KB at q72, flat across idle, walk and fight; `docs/probes/video-feed-2026-11-15.md`, S). So the JPEG numbers are a reasonable stand-in (JPEG size does not depend on motion). The H.264 numbers are NOT: my ground texture is deterministic per world pixel and the camera moves by whole pixels, so motion compensation finds exact matches. Real frames have lit and animated ground, translucent missiles and monsters in every tile. Treat H.264 sizes as a best case (U); the real lossless delta codec needed about 50 KB per walking frame on real frames (S), which suggests real H.264 would also be several times larger than mine on walking frames.
- Machine: the worker host (16 cores, 64 GB), everything under `nice -n 19`, one run at a time, temp files in `/tmp/vs` deleted at the end. CPU is user+sys of the process (Go: `getrusage`; ffmpeg: shell `time`, minus a 0.21 s baseline for reading 400 PPM files). the worker host's other load was not controlled, so read CPU as +/- 20 %.
- Quality match: SSIM over the whole sequence against the lossless source, all three YUV444 (`ssim` filter, "All" value), not a subjective test.

Reproduce (all from `docs/research/data/video-spike/`):

```
cp genframes.go.txt genframes.go && go run genframes.go -out /tmp/vs/frames -n 100 -noise 10
cp jpegsize.go.txt jpegsize.go && nice -n 19 go run jpegsize.go -dir /tmp/vs/frames -q 35,50,65,72,85,92 -reps 2     # Go image/jpeg, size and CPU
nice -n 19 ./ffcompare.sh /tmp/vs/frames /tmp/vs/enc                                 # ffmpeg mjpeg, x264, VAAPI, NVENC
cp relaybench.go.txt relaybench.go && go run relaybench.go -size 69000 -fps 25 -clients 3 -secs 6                         # relay half only
```

## 4. Numbers

### 4.1 Per-frame size and encode CPU at equal quality (V, synthetic, 400 frames)

| Encoder | per frame | SSIM | encode CPU per frame | CPU at 25 fps (one core) | CPU at 60 fps |
|---|---|---|---|---|---|
| Go `image/jpeg` q72 (d2dview tap path) | 69.1 KB (p95 76.6) | 0.9493 | 11.2 ms | 28 % | 67 % |
| Go `image/jpeg` q65 | 60.3 KB | n/a | 9.4 ms | 24 % | 56 % |
| Go `image/jpeg` q50 | 47.4 KB | n/a | 10.3 ms | 26 % | 62 % |
| ffmpeg mjpeg `-q:v 5` (x11 path default) | 55.9 KB | 0.9496 | 4.9 ms | 12 % | 29 % |
| ffmpeg mjpeg `-q:v 2` | 121 KB | 0.9745 | 5.9 ms | 15 % | 35 % |
| ffmpeg mjpeg `-q:v 8` | 33.7 KB | 0.9264 | 4.0 ms | 10 % | 24 % |
| x264 veryfast zerolatency crf 34 | 2.4 KB | 0.9550 | 6.0 ms (4 threads) | 15 % | 36 % |
| x264 veryfast crf 22 (visually near-lossless) | 5.6 KB | 0.9841 | 5.2 ms | 13 % | 31 % |
| x264 veryfast crf 22, `-threads 1` | 5.4 KB | 0.9843 | 4.9 ms | 12 % | 29 % |
| x264 ultrafast zerolatency crf 24 | 6.0 KB | 0.9830 | 4.0 ms | 10 % | 24 % |
| VAAPI h264 qp 24 (worker-host render node) | 2.9 KB | 0.9613 | 2.5 ms CPU (plus GPU) | 6 % | 15 % |
| NVENC h264 | not measured | | | | no NVIDIA runtime on the worker host (`libcuda.so.1` missing, V) |

Notes: the Go encoder's stdlib output is 24 % larger than ffmpeg's at the same SSIM (no optimised Huffman tables) and 2.3 times slower; the x11 path (ffmpeg) is therefore the cheaper MJPEG source, the tap path (Go) the dearer one. The Go CPU includes garbage collection. Go q72 at 11 ms means a single core tops out near 90 fps; ffmpeg near 200 fps. The `-q:v 5` and q72 rows are at the same SSIM (0.9496 vs 0.9493), so "equal quality" holds between them. x264 rows at SSIM 0.955 (crf 34) are at or above MJPEG quality. SSIM for Go q65/q50/q:v rows marked n/a were not computed.

### 4.2 Wire bytes per second per viewer (V for MJPEG sizes, synthetic for H.264)

Frame sizes: MJPEG sizes do not depend on fps. H.264 frames grow as fps falls (larger motion between frames): measured crf 34, 2.4 KB at 25 fps, 3.4 KB at 12.5 fps, 6.2 KB at 5 fps (V, synthetic).

| fps | MJPEG Go q72 | MJPEG ffmpeg q:v 5 | H.264 x264 crf 34 (equal SSIM, best case) |
|---|---|---|---|
| 5 | 0.35 MB/s (2.8 Mbit/s) | 0.28 MB/s (2.2) | 0.031 MB/s (0.25) |
| 10 | 0.69 MB/s (5.5) | 0.56 MB/s (4.5) | about 0.04 MB/s (0.3, interpolated, U) |
| 15 | 1.04 MB/s (8.3) | 0.84 MB/s (6.7) | about 0.05 MB/s (0.4, interpolated, U) |
| 25 | 1.73 MB/s (13.8) | 1.40 MB/s (11.2) | 0.059 MB/s (0.47) |
| 60 | 4.15 MB/s (33) | 3.35 MB/s (27) | about 0.1 MB/s (0.8, U) |

At 25 fps the real recordings measured 1.78 MB/s for JPEG q72 (S, probe doc) and 1.9 MB/s in the sandbox (S, viewer-fps), which agrees with 1.73 here. Three viewers triple the server-to-viewer bytes (5.1 MB/s, V, section 4.3); the capture and encode are shared and do not triple. 14 Mbit/s is fine on a LAN or loopback (the app and the bot are on the same machine in the normal case, ADR 0032) and heavy over a phone tunnel.

### 4.3 Relay half only (V, `relaybench.go.txt`: same multipart framing as `video.go`, 69 KB parts, loopback)

| Case | Result |
|---|---|
| 1 viewer, paced 25 fps | 24.8 frames/s, 1.7 MB/s, 0.7 % of a core (server and reader in one process) |
| 3 viewers, paced 25 fps each | 24.8 frames/s each, 5.1 MB/s, 1.1 % of a core |
| 1 viewer, unpaced (ceiling) | 24 100 frames/s at 69 KB, 1.66 GB/s, 89 % of a core |

The relay is not the limit at any frame rate that matters. (loopback only; no phone or Wi-Fi measured, U.)

### 4.4 Flutter side (S, an earlier spike on the lab Mac mini; not re-run here)

Source: `docs/research/flutter-four-ideas-spike-2026-12-10.md` (release app, Flutter 3.50.3, 800x600 JPEG, engine decode, `experiments/flutter-ideas/`).

| Feed | CPU of one core | RSS |
|---|---|---|
| 30 fps, 2.7 MB/s, full-size decode | 35.7 % | 125 to 138 MB |
| 30 fps, frames parsed and copied but not decoded | 2.5 % | 115 MB |
| 30 fps decoded at 440 px wide | 30.0 % | 126 MB |
| 10 fps | 13.9 % | 116 MB |
| 5 fps | 6.4 % | 117 MB |

Derived (U, linear in fps): 25 fps is about 30 %, 60 fps about 70 %. So decoding is almost all of the Flutter-side cost: the Dart part (HTTP, part splitting, copy) is 2.5 %. The decode is the engine's own native decoder (libjpeg-turbo is in the app's notice list, `ui/DEPENDENCIES.md` section 3, V read), not Dart code, and it runs off the UI thread; "decoding JPEG in Dart" is not what happens, and a "native decoder" would not be faster than what is already used. The 36 % figure is the cost of a full-size decode plus GPU upload at that rate; the win is in decoding less (`?w=` scaled JPEG, the ask in that doc, would cut bytes and decode in proportion), not in switching decoders. Foreground CPU is not a gate (ADR 0038 item 6, V read) but ADR tripwire T8 says it must be reported (`docs/research/flutter-tripwires-and-gates-2026-12-11.md`), and it has not been measured on the real app with `video_panel.dart` (U).

## 5. Why MJPEG does not reach 25 fps today (V, code and doc read)

| Link | Limit as shipped | Fix (knob) |
|---|---|---|
| Flutter policy | `VideoPolicy.maxFps = 10`, sent as `?fps=10` and enforced again in `VideoModel._onFrame` | set 25, or 30 (owned by `agent/uilive`) |
| x11 capture | `--watch-video-fps` default 15 (`capture.go`), max 30 | run the bot with `D2BOT_WATCH_VIDEO_FPS=25`; x11grab CPU at 25 fps NOT measured (U: no display capture allowed) |
| tap capture (d2d, the normal case) | d2dview picks the smallest whole k so the period is at least the target AND at least 4x the JPEG encode cost; `-fps 25` gives k=3, 20 fps on a 60 Hz draw (`docs/video-feed.md` line 228, V by test there). The sandbox delivered 21.6 fps at 1.9 MB/s with 25 % of its single core (V in `docs/viewer-fps.md` section 6) | `-fps 30` gives k=2, i.e. 30 fps of game-time sampling (more than native, wasteful), or a change in `cmd/d2dview/frames.go` to allow k from a 25 Hz tick; the JPEG cost (11 ms Go) makes 4x back-off 44 ms, which is above 40 ms and is why 25 fps is not reached on one core |
| Server cap | `?fps` 1 to 30 and `MaxVideoFPS` 30 | fine (30 >= 25) |
| Relay | 0.7 % per viewer | fine |
| Flutter decode | about 30 % at 25 fps | acceptable foreground, report it |

## 6. Verdict per transport (can it reach 25 fps with acceptable CPU?)

| Transport | Reach 25 fps? | CPU the worker host (server) | CPU Flutter | Verdict |
|---|---|---|---|---|
| MJPEG, x11 + ffmpeg q:v 5 | Yes with `-watch-video-fps 25` (U: capture CPU unmeasured) | 12 % of a core encode + capture (U) | about 30 % (derived, S) | YES after two knobs |
| MJPEG, tap + Go q72 | Not at 25: 20 fps as built, 21.6 measured; 30 with `-fps 30` | 28 % of a core, 25 % of the sandbox's single core (S); the 4x back-off rule blocks 25 | about 30 % | NO as built, YES with `-fps 30` or a d2dview change |
| Lossless palfeed (`/stream.pfeed`, exists) | Yes, encode 0.5 ms p50, 11 ms p95 (S) | 1 to 4 % | UNMEASURED: needs a Dart decoder (zlib is in `dart:io`, no package) | likely YES, U on the Flutter side; 0.49 to 0.75 MB/s lossless (S) |
| H.264 (x264 or VAAPI) | Yes (150+ fps encode, V) | 10 to 15 % x264, 6 % VAAPI (V, synthetic) | decode in hardware on a decoder package (U) | YES in bytes and CPU; blocked by the missing decoder package and Go work (section 7) |

## 7. Flutter decode packages (against `ui/DEPENDENCIES.md` and ADR 0038)

Today `ui/pubspec.yaml` has no direct runtime dependency but `flutter`; the app registers no plugins; ADR 0038 leaves "a package allow-list with licence per package" as an open item and a lockfile change needs a card (V read). Every package below is therefore a new row in `ui/DEPENDENCIES.md`, `THIRD_PARTY.md`, the notices, and a decision by the owner. Data from the pub.dev API fetched 2026-12-13 (V: version, publish date, platform and licence tags); size and licence of the native parts are U unless noted.

| Package | Version, published | macOS / Windows / Linux | Licence (pub tag) | Fit |
|---|---|---|---|---|
| (none: keep `decodeImageFromList`) | engine built in | all three | engine BSD | zero dependency, 30 % decode at 25 fps (S) |
| `media_kit` + `media_kit_video` + `media_kit_libs_video` | 1.2.6 (2025-12-13), 2.0.1 (2025-12-02), 1.0.7 | yes / yes / yes | MIT (the libmpv and FFmpeg build it bundles has its own terms: the LGPL or GPL choice and bundle size are U, check before use) | plays an H.264 stream over HTTP or a pipe with low-latency options (U on latency numbers); adds a native media stack (tens of MB, U), the heaviest option; last release 12 months ago |
| `flutter_webrtc` | 1.7.0 (2026-11-27) | yes / yes / yes | MIT (libwebrtc BSD, U) | lowest latency and adaptive, but needs a WebRTC peer in Go (Pion, a third-party Go dependency, which AGENTS.md forbids without an ADR, U) plus signalling; the biggest Go and Flutter change |
| `video_player` (+ `video_player_avfoundation`) | 2.14.1 (2026-10-02), 2.12.6 (2026-12-03) | macOS yes; Windows and Linux NO (pub tags: android, ios, macos, web) | BSD-3 | AVPlayer on Mac wants MP4 or HLS: seconds of latency, not a live game view; no Windows or Linux while ADR 0038 plans both |
| `fvp` (video_player backend on libmdk) | 0.40.0 (2026-11-06) | yes / yes / yes | BSD-3 for the Dart code; libmdk is a prebuilt binary with its own licence (U) | fills the Windows and Linux gap of `video_player`; a binary blob of unverified terms |
| own thin plugin (VideoToolbox, Media Foundation, VA-API) | n/a | one per OS | ours | most control, least dependency; 3 platform implementations, so weeks (U) |

No package supports "raw H.264 over our own WebSocket" directly except through `media_kit` (mpv accepts a stream URL) or a custom plugin (U).

## 8. Recommendation

### 8.1 For the first RC: keep MJPEG, behind `FrameSource`

Reasons (all from the numbers above): the relay and the wire are fine at 25 fps on a LAN (0.7 % server CPU, 11 to 14 Mbit/s per viewer); the Flutter-side decode is about 30 % of a core at 25 fps, foreground only, no gate (ADR 0038 item 6); the app keeps its zero-dependency, no-plugin, GPL-simple position (`ui/DEPENDENCIES.md`); and the `FrameSource` seam (`video_model.dart`: `Stream<Uint8List> open(int fps)`) is exactly where a different transport plugs in later. The only RC work is making the cap reach 25 fps and measuring.

### 8.2 Post-RC path (effort and risk; effort figures are my estimates, U)

1. Lossless palfeed in Dart, no package: `FrameSource` emits raw RGBA from a Dart port of the existing delta decoder (`dart:io` `ZLibCodec(raw: true)`, `ui.decodeImageFromPixels`). About 1.5 to 2.5 days. Wire 0.49 to 0.75 MB/s (S), exact pixels, server CPU 1 to 4 %. Risk: Dart decode CPU unmeasured (U; the node and Chromium decoders were 0.6 and 1.2 ms p50, S, so a few ms is plausible), `/stream.pfeed` exists only for the d2d tap path, not x11, and a 0.5 to 0.7 MB key frame per join.
2. Encoded-size lever without a new transport: the `?w=` scaled-JPEG parameter on `/stream` that the earlier Flutter spike asked for (cuts bytes and decode in proportion, 40 to 30 % at 440 px wide, S). About 0.5 day in Go. Risk: low.
3. H.264 only if bytes or decode CPU prove to matter: Go change `-c:v libx264 -tune zerolatency` (or `h264_vaapi` on a GPU host) out of the same ffmpeg process (the x11 path already runs ffmpeg; the tap path needs a rawvideo pipe from the ring), served as fragmented MP4 or MPEG-TS over the existing HTTP route; Flutter side `media_kit` (or `fvp`) after the owner approves the package and its licence. Roughly 4 to 6 days plus the dependency review. Risks: new native dependency in a GPL bundle (ADR 0038 item 8 is already open), a software H.264 decoder or hardware path per OS (U), latency of mpv or AVPlayer buffering (U, must be measured; MJPEG is one frame), and my best-case size numbers.

## 9. Change requests as proposed text (not applied; owners decide)

For `agent/uilive` (Flutter, `ui/`):
> `VideoPolicy.maxFps` default 25 (the game's native logic rate), `?fps=25`; `VideoModel` shows the newest frame at up to 25 per second. Report foreground CPU of the video panel at 25 fps on the lab Mac mini in the card result (ADR 0038 tripwire T8), with decode at full size and at panel width.

For the Go owner of `internal/watch/video.go` and `cmd/d2bot/ladder.go`:
> Document `D2BOT_WATCH_VIDEO_FPS=25` as the setting for a native-rate view; consider making 25 the default for `--watch-video`. Add an optional `?w=<px>` to `/stream` that scales before encode (x11: `-vf scale`; tap: Go resize).

For the owner of `cmd/d2dview/frames.go`:
> Let the sampling divisor reach 25 fps (the 4x encode back-off rule gives k=3, 20 fps, at `-fps 25`), for example by allowing a non-integer cadence against the 25 Hz game tick, or by lowering the Go JPEG cost (the stdlib encoder is 2.3x slower and 24 % larger than ffmpeg's at the same SSIM; a `-frame-half` option exists).

For a later card (post-RC), proposed title: "Dart decoder for `/stream.pfeed` behind `FrameSource` (no new package), measured at 25 fps."

## 10. Open questions

- Real d2d frames at 25 fps through ffmpeg x264 and the Go JPEG encoder: the one measurement that would replace my synthetic H.264 numbers. Needs a card that owns an instance and a recording step (`tools/videofeed/record.py` exists, S).
- x11grab capture CPU at 25 fps on a private display (not measured: no display allowed in this spike).
- Flutter decode at 25 fps on the real `video_panel.dart`, and whether the `RawImage` upload adds to the 36 % figure.
- Whether the owner wants more than 25 fps (d2d draws at 60 Hz, section 1): the MJPEG tap path costs 67 % of a core in Go at 60 fps and 4 MB/s, so it would need H.264 or palfeed.
- Licence and size of the media stack in `media_kit_libs_video` and of libmdk (U).
