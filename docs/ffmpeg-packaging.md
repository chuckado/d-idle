# ffmpeg for the H.264 live video: how the bot finds it and how the bundle carries it

> status: current, 2026-12-13 (card h264prod-go). Tags: V = verified (test or read this session), S = secondary, U = unverified. Contract: `docs/contracts/watch-api/vq.md` "Contract 1.7". Prototype and measurements: `docs/research/h264-prototype-2026-12-13.md`.

## What the bot does (V: `internal/watch/h264`, `cmd/d2bot/ladder_h264_test.go`)

- Flag `--watch-video-codec mjpeg|h264|auto` (env `D2BOT_WATCH_VIDEO_CODEC`, default `auto`), only with `--watch-video`. `auto`: H.264 when ffmpeg and an H.264 encoder are found, else MJPEG alone (one log line says why). `h264`: the same shortfall is an error at start. `mjpeg`: never builds the relay. `--watch-ffmpeg PATH` (env `D2BOT_FFMPEG`) names the binary.
- Discovery order: explicit path, `bin/ffmpeg[.exe]` or `ffmpeg[.exe]` next to the bot executable (the bundle puts it in `bin/` beside `d2bot`), then `PATH`.
- Encoder choice (`ffmpeg -hide_banner -encoders`): macOS `h264_videotoolbox`; Linux `h264_vaapi` when `/dev/dri/renderD128` exists; else `libx264`. Windows has no hardware branch yet (U: `h264_mf`/nvenc/qsv/amf arguments are untested), so a Windows bundle without libx264 serves MJPEG.
- One shared ffmpeg for all viewers (at most 3), started by the first viewer and stopped 5 s after the last; frames are the d2dview tap's (or x11 capture's) JPEGs on ffmpeg's stdin, so no X display is needed in the bundle. Own process group, killed on bot shutdown (`watch.Serve` context) and on idle; a dead encoder is restarted by the next viewer after a backoff of 1 s, doubling to 30 s (V: tests). No `pkill` anywhere.
- U (live): the real tap -> ffmpeg -> mpv path, VAAPI and VideoToolbox runs, and what ffmpeg does when the tap stalls (a still scene: the fps filter holds the last frame only while new frames arrive).

## Which ffmpeg ships, and the licence consequence (for THIRD_PARTY.md)

ffmpeg is a SEPARATE program the bot starts (`exec`), never linked into it. The GPL-3.0-or-later bot may therefore ship beside any ffmpeg whose licence it can satisfy; the obligations come from that binary:

| Build | Licence of the binary | Encoders | Use |
|---|---|---|---|
| LGPL build (`--enable-version3`, NO `--enable-gpl`, no libx264) | LGPL-3.0-or-later | `h264_videotoolbox` (macOS), `h264_vaapi` (Linux) | preferred: hardware encoders where there is one |
| GPL build with libx264 (`--enable-gpl --enable-libx264 --enable-version3`) | GPL-3.0-or-later (x264 is GPL-2.0-or-later) | adds `libx264` | only where no hardware encoder exists (Windows, a Linux without a render node) |

Consequence: with the LGPL build the bundle carries the LGPL text and an offer of the exact source; with the GPL build the same, under the GPL, which is compatible with this project (GPL-3.0-or-later) because the two programs only talk over a pipe (aggregation, U: owner or counsel to confirm before a public release). Either way `licenses/FFmpeg-LICENSE.txt` ships and `SOURCE.txt` names the source URL of that exact build (`didlepack --ffmpeg-source`). H.264 patent licensing is separate from copyright and is not settled here (U, same open question as the prototype doc, section 6).

Proposed THIRD_PARTY.md row (the card does not edit that file): `ffmpeg (bin/ffmpeg) | LGPL-3.0-or-later (hardware-encoder build) or GPL-3.0-or-later (libx264 build) | separate program, started by the bot for the live H.264 video; source offer in SOURCE.txt | optional`.

## How the bundle carries it (V: `cmd/didlepack/ffmpeg_test.go`)

`didlepack --ffmpeg FILE --ffmpeg-source https://... [--ffmpeg-sha256 HEX]` copies FILE to `bin/ffmpeg` (`bin/ffmpeg.exe` with `--os windows`), checks the sha256 when given, requires `licenses/FFmpeg-LICENSE.txt` in `--licenses` and writes one line into `SOURCE.txt`. Without `--ffmpeg` nothing changes and the bot serves MJPEG. The update swap keeps `bin/` as a whole (V: allow-list is top-level names), so a new bundle replaces ffmpeg with the rest. `tools/macapp.sh` copies and signs everything under `bin/`; a plain Mach-O `bin/ffmpeg` is signed like `bin/d2bot` (U: not run here, the packaging agent checks hardened-runtime signing).

## What the owner or release process provides (NOT done here)

1. Pick the builds and fill `data/ffmpeg/manifest.json` (pinned `url`, `sha256`, `sourceUrl` per platform; an all-empty entry is pending and the test accepts it). No binary is ever committed.
2. Release workflow, a separate coordinator step: download each pinned URL, `sha256sum -c`, put the licence text into the licences folder as `FFmpeg-LICENSE.txt`, and pass `--ffmpeg`, `--ffmpeg-sha256`, `--ffmpeg-source` to `didlepack` (macOS: before `tools/macapp.sh` signs the app).
3. Decide per platform LGPL-only (hardware) versus GPL libx264; add the THIRD_PARTY.md row above.
