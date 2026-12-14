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
