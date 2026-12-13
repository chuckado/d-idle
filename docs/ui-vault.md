# Flutter vault: art and grid (card uivaultart)

> status: current for ui/lib/panels/vault.dart. The reference is the web vault (internal/watch/web/vault.js, vault-logic.js, vault.css).

## Why the window showed plain squares (2026-12-13)

- V (read, tools/uishots/fixtures_phone.go `artFor`): the fixture viewer answers `/watch/art/` and `/api/art` only when the request's
  Referer names a variant (`?fx=phone` or `?fx=vaultart`). The Flutter app sends no Referer, so every art request is a 404 and every
  cell falls back to its glyph. Also V (read): the fixture `vault_grid.json` rows carry no `art`, `at`, `w` or `h` and the reply has no
  `tabs` block, so even a served image had no key to ask for. Cause is (b) plus (d) of the brief, in the fixture server, not in the app.
- V (test `cause check` in ui/test/vault_tabs_test.dart): `HttpArtSource` uses the same base (including the `ui-addr` file) and the
  same bearer token as the API client; the key rule equals `vault-logic.js artKey`. So (a) and (c) are not the cause.
- Real bot (S, read of cmd/d2bot/artwire.go): art exists only when the bot has the game install (`artSource(gameDir, ...)`; without
  it every image is 404 and `/api/art` says `available:false`) and the icons are extracted in the background after start (state
  `extracting`). The old cache remembered a 404 for the whole session; now a miss is retried after 15 s, up to 4 times per cell.
  U: not run against a real bot with a game install.

## What the vault shows now

- Reply has a `tabs` block (loot.vaultTabs on): a tab strip (name, used/cells, "full") and the open tab drawn as cols x rows squares,
  each item at its `at` position over its `w` x `h` footprint (the reply row carries `w`, `h`, `at`), art scaled into the footprint
  (the tint is part of the art key), rarity border, stack count where several records share a place. `?tab=<id>` fetches one tab.
  Currency tabs (gems, runes: `grid:false`) use the list view.
- No `tabs` block: the list view as before, now with art.
- Missing art: the item name on a hatched ground (`NoArt`), not a bare square.
- Keyboard: arrows move to the nearest place in that direction, Home and End, Escape; the tooltip follows after 400 ms.
- Cell size: 24 to 48 px, whatever fits the width (`tokens.json` has no cell size token; U whether one should be added).

## Not done

- Drag to move, the Old vault (shelf) tab and tab rename/reorder stay web-only.
- Fixture viewer (done, same card): `artFor` also serves art to a request with no Referer and an Authorization header (the app). The
  default vault state of the viewer is the last `?vault=` seen, so for the grid with art run `curl '<viewer>/api/vault?vault=tabs-art&limit=1'`
  once before opening the app (modes in tools/uishots/fixtures_vault.go; `tabs-art` has tabs, art, at, w, h).
