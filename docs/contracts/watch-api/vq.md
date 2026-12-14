# GET /api/vault query parameters

The parameter table (every parameter of `parseVaultQuery` in `internal/watch/vaultapi.go`, with default and range, each
cited to code) lives in `docs/watch-api.md`, section "Vault list query"; `TestDocVaultQueryParams` fails when a
parameter in the code is missing from it. Reply shapes a client may pin are the goldens in
`internal/watch/testdata/contract/` (`vault-tabs-on`, `vault-tabs-off`, `vault-item-*`, `hero-*`, `config-*`,
`events-*`); a reply may add paths, never lose one (`UPDATE_CONTRACT=1` rewrites them, read the diff).

## Event stream resume (contract 1.4)

`GET /api/events` honours `Last-Event-ID` (or `?since=N`): the retained bumps after the cursor are replayed, `hello` gains
`resumed` or `gap`. Rules and tests: `docs/watch.md` ("SSE resume"), `internal/watch/events_resume_test.go`.

## Update status channel (contract 1.5)

`GET /api/update/status` gains `channel` ("stable" or "rc", bundle updater only). Additive. The data directory is NOT
exposed (a home path must not leave the machine); see `docs/watch.md` ("Update status channel").

## Contract 1.6 (additive)

- `GET /api/glance`: `verdict` (`going_well`, `check`, `needs_you`, `unknown`) and `verdictReason` (one sentence). Rule
  (`glanceVerdict`, V `TestGlanceVerdict`): any needs row is `needs_you`; else a warn or bad health light is `check`;
  else at least one known light and all known lights ok is `going_well`; else `unknown`. The five lights and the needs
  rows are unchanged.
- Change topics `return` (an away-log event or a waiting row moved), `automation` (a status or switch moved) and
  `unlocks` (an entry of the ladder opened). They are probed like `vault`, so a gap answer lists them too. Each exists
  only when its source is wired (no ladder: no `unlocks`).
- `GET /api/return?since=<seconds>`: an explicit window of that many seconds back (`hours=` still works, both capped at
  7 days). `/api/return` never counts as a look: only the live page (`/watch?live=`) and `/api/thoughts` touch the visit
  tracker, and only the HTML return page marks the expedition card seen (V `TestReturnSinceIsNoLook`).
- `GET /api/return` gains `deathRecords[]` beside the unchanged `deaths[]` strings (that key stays an array of
  strings, so the structured shape has its own key). Item: `t`, `cause`, and when known `wall`, `monster`, `area`,
  `areaId`, `level` (last level-up event before it), `lastFight` (the fight-feed record within 120 s before:
  `lifePct`, `potions`, `sec`, `damage`, `left`), `potions` (names drunk in that window), `decisions` (up to 5 journal
  lines of the window: `t`, `kind`, `text`). Absent means unknown. Belt contents and the active order or goal at the
  moment of death are not recorded by any event today (U) and are not in the shape yet; a later minor adds them when an
  event carries them. V `TestDeathRecords`.

## UI token handling (additive, card tokenfix)

- `GET /api/hello?n=<nonce>` (nonce 8 to 128 characters, no credentials needed, served by `d2bot --watch` and `d2dview`)
  returns `{"hello":"didle","proof":"<hex>"}` with `proof` = HMAC-SHA256 keyed by the watch token over `hello:<nonce>`.
  It is not in the route list of the gated API; a server without a token does not serve it. The app sends the token
  only after this proof checks out when the address came from the `ui-addr` file or the built-in default; an address set
  in `DIDLE_UI_ADDR` is trusted as given (V `ui/test/token_handshake_test.dart`, `TestHelloGate`).
- The `d2dview` cookie holds `HMAC-SHA256(token, "d2dview-session-v1")` in hex, not the token; it is HttpOnly and
  SameSite=Strict. A cookie that holds the raw token is still accepted (V `TestTokenGateCookieIsDerived`).
- A listener bound to a loopback address with a fixed port refuses a request whose Host is not that port on a loopback
  name (403, DNS rebinding; V `TestHostGate`). A listener on another address is unchanged.

## Contract 1.7: H.264 stream (additive)

Contract version `1.6` -> `1.7`. MJPEG `/stream` and `/shot.jpg` are unchanged and stay the fallback.

- Route: `GET /stream.h264` on the viewer listener, mounted only when the bot serves H.264 (`--watch-video-codec`
  h264 or auto with an encoder found). Behind the same gate as every viewer route; a native client sends
  `Authorization: Bearer <token>` (a `?token=` query is refused with `400`, never read). GET only.
- Query: `fps` (ignored: the stream runs at the server's rate, the game's 25; kept so a client may send it), `wait-key=1`
  (default `1`): the reply starts with the init segment and the first frame is the NEXT keyframe (up to one second of
  startup, no lag behind live). `wait-key=0` sends the current GOP at once (instant start; a player that never drops
  frames stays behind live by the GOP's age). Keyframe interval 12 frames (about 0.5 s at 25 fps).
- Reply: `200`, `Content-Type: video/mp4`, no length (chunked, flushed per fragment), `Cache-Control: no-store`.
  Body is fragmented MP4: `ftyp`+`moov` (empty_moov), then one `moof`+`mdat` per frame (ffmpeg `frag_every_frame`,
  `default_base_moof`), H.264 main profile, no B-frames, no audio. libmpv/media_kit plays it as a live HTTP source
  (`cache=no`, `profile=low-latency`). The connection ends when the encoder dies or the viewer is too slow
  (about 2.5 s behind): reconnect.
- Errors, plain words, `text/plain`: `404 h264 video is not enabled on this bot` (route not mounted: use /stream),
  `501 ffmpeg is not installed or has no H.264 encoder` (the binary vanished after start; at start a forced
  `--watch-video-codec h264` without ffmpeg refuses to start, and `auto` falls back to MJPEG), `503 no game picture yet` (capture could not start or died; the relay restarts on a later request after a backoff of 1 s doubling to 30 s),
  `429 too many viewers` (3 H.264 viewers at most: use MJPEG or retry),
  `401` as everywhere. With `--watch-video-codec auto` and no encoder the route is simply absent (404).
- `GET /api/config` gains `video`: `{"h264":true,"encoder":"videotoolbox|vaapi|libx264","container":"fmp4","url":"/stream.h264","fps":25,"keyint":12}`.
  Absent when H.264 is not served; a client that does not find `video.h264 == true` uses `frameUrl` (MJPEG). `frameUrl`
  keeps pointing at `/stream`.
- Tests: `internal/watch/h264` (fake ffmpeg), `internal/watch/h264wire_test.go`, `cmd/d2bot` `TestWatchVideoCodecChoice`.
